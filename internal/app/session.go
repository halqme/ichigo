package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"ichigo/internal/history"
	"ichigo/internal/plamo"
	"ichigo/internal/selection"
	"ichigo/internal/translation"

	"ichigo/internal/config"
)

// session is the app's state: the settings, and the text of the main
// window and its translation. The native view and the page show it; only
// the main thread touches it.
type session struct {
	// revision changes as the state does, for the views to follow.
	revision ui.Signal[int]
	// win is the main window, page its web view of the text and its
	// translation; the settings, presets included, have a window of their
	// own, showing the pane of settingsTab.
	win         *mygo.Window
	page        *mygo.WebView
	settingsWin *mygo.Window
	settingsTab settingsTab
	historyWin  historyWindow
	// tray is the menu bar icon, hidden while the app is in the Dock; nil
	// if it could not be made.
	tray     *mygo.Tray
	trayIcon []byte
	store    *config.Store

	settings config.Settings
	// glossary and context are the active preset's, being edited: the
	// glossary keeps rows not yet filled in.
	glossary []plamo.Term
	context  string
	// main is the text of the main window and its translation; its err
	// also says what failed in the settings.
	main  *translator
	quick *quickPanel
	// selection reads what translateSelection translates, and shows tells
	// what came of it.
	selection selectionReader
	shows     selectionShows
	notice    *noticePanel
	// typedSeq numbers the last text the page sent, to drop older ones.
	typedSeq int
	// cache keeps finished translations, to show again without a request:
	// those of every translator.
	cache   *translation.Cache
	history *history.Store

	status serverStatus

	// presetName is the name of the active preset being typed, which
	// applies as the field loses the focus or Enter is pressed.
	presetName string
	// menuBarErr and loginErr are why changing where the app shows and
	// opening it at login failed; openAtLogin is as the settings opened.
	menuBarErr  string
	loginErr    string
	openAtLogin bool
	// serverURL is the server URL being typed in the settings.
	serverURL string

	recording    string
	shortcutErrs map[string]string
}

type serverStatus struct {
	checking bool
	ok       bool
	// text is short, for the toolbar; detail says more.
	text   string
	detail string
	models []string
}

func newSession(store *config.Store, hist *history.Store) *session {
	s := &session{
		store: store, settings: store.Get(), cache: translation.NewCache(cacheSize), history: hist,
		shortcutErrs: map[string]string{},
	}
	s.main = newTranslator(&s.settings, s.cache, s.mainChanged)
	s.main.onFinished = s.record
	s.quick = newQuickPanel(s)
	s.selection, s.shows, s.notice = selection.Reader{}, windowShows{s}, &noticePanel{}
	s.loadPreset()
	s.cacheHistory()
	return s
}

// redraw shows the state as it is now in every window: what the views
// bind with follow.
func (s *session) redraw() {
	if s.historyWin.stale {
		s.findHistory()
	}
	s.revision.Update(func(n int) int { return n + 1 })
}

// update changes the state from another goroutine, on the main thread.
func (s *session) update(fn func()) {
	mygo.RunOnMain(func() {
		fn()
		s.redraw()
	})
}

// Output is the translation as the page shows it.
type Output struct {
	Text      string `json:"text"`
	Preview   bool   `json:"preview"`
	Streaming bool   `json:"streaming"`
	// Stale is set while the previous translation shows, dimmed.
	Stale bool `json:"stale"`
}

func (s *session) output() Output {
	m := s.main
	return Output{Text: m.output, Preview: s.settings.Preview, Streaming: m.running != nil, Stale: m.stale}
}

func (s *session) sendOutput() {
	if s.win != nil {
		OutputChanged.Emit(s.win, s.output())
	}
}

// mainChanged shows the main window's translation again: on the page, and
// in the footer, which tells whether it runs.
func (s *session) mainChanged() {
	if s.win != nil {
		s.sendOutput()
	}
	s.redraw()
}

// typed takes the text the user typed in the page, unless a later text
// arrived first.
func (s *session) typed(seq int, text string) {
	if seq <= s.typedSeq {
		return
	}
	s.typedSeq = seq
	s.main.input, s.main.from = text, history.Main
	s.main.schedule()
	s.redraw()
}

// replaceInput changes the text from the native side, telling the page.
func (s *session) replaceInput(text string) {
	s.main.input = text
	if s.win != nil {
		InputReplaced.Emit(s.win, text)
	}
}

func (s *session) showText(text string, from history.Origin) {
	s.showMain()
	s.replaceInput(text)
	s.main.from = from
	s.main.translate()
	s.redraw()
}

func (s *session) clear() {
	s.replaceInput("")
	s.main.translate()
}

// swap translates the translation back, swapping the languages.
func (s *session) swap() {
	if s.main.running != nil {
		return
	}
	if s.settings.TargetLang != "auto" {
		next := s.settings
		from := next.TargetLang
		if from == "ja-easy" {
			from = "ja"
		}
		to := next.SourceLang
		if to == "" {
			to = map[bool]string{true: "ja", false: "en"}[from == "en"]
		}
		next.SourceLang, next.TargetLang = from, to
		if !s.save(next) {
			return
		}
	}
	if s.main.output != "" {
		s.replaceInput(s.main.output)
		s.main.from = history.Main
	}
	s.main.translate()
}

// save stores the settings, reporting a failure.
func (s *session) save(next config.Settings) bool {
	stored, err := s.store.Set(next)
	if err != nil {
		s.main.err = err.Error()
		return false
	}
	s.settings = stored
	s.redraw()
	return true
}

// changeSettings saves next and translates again with it.
func (s *session) changeSettings(next config.Settings) {
	if s.save(next) {
		s.main.translate()
	}
}

func (s *session) setPreview(on bool) {
	next := s.settings
	next.Preview = on
	if s.save(next) {
		s.sendOutput()
	}
}

// loadPreset starts editing the active preset.
func (s *session) loadPreset() {
	p := s.settings.ActivePreset()
	s.glossary, s.context, s.presetName = slices.Clone(p.Glossary), p.Context, p.Name
}

// presetEdited saves the glossary and context being edited into the
// active preset.
func (s *session) presetEdited() {
	p := config.Preset{Name: s.settings.Preset, Glossary: s.glossary, Context: s.context}
	if s.save(s.settings.WithPreset(p)) {
		s.main.schedule()
	}
}

// switchPreset saves next, whose active preset differs, and translates
// with it.
func (s *session) switchPreset(next config.Settings) {
	if !s.save(next) {
		return
	}
	s.loadPreset()
	if strings.TrimSpace(s.main.input) != "" {
		s.main.translate()
	}
}

func (s *session) choosePreset(name string) {
	s.renamePreset()
	next := s.settings
	next.Preset = name
	s.switchPreset(next)
}

func (s *session) newPreset() {
	s.renamePreset()
	s.switchPreset(s.settings.AddPreset(config.Preset{Name: "新しいプリセット"}))
}

func (s *session) duplicatePreset() {
	s.renamePreset()
	p := s.settings.ActivePreset()
	p.Glossary = slices.Clone(p.Glossary)
	s.switchPreset(s.settings.AddPreset(p))
}

func (s *session) deletePreset() {
	s.switchPreset(s.settings.DeletePreset())
}

// renamePreset renames the active preset to the name typed, or shows its
// name again when the one typed is empty or cannot be saved.
func (s *session) renamePreset() {
	if s.presetName != s.settings.Preset {
		s.save(s.settings.RenamePreset(s.presetName))
	}
	s.presetName = s.settings.Preset
}

var presetFilters = []mygo.FileFilter{
	{Name: "プリセット (JSON)", Extensions: []string{"json"}},
	{Name: "用語集 (CSV, TSV)", Extensions: []string{"csv", "tsv", "txt"}},
}

// importPresets reads presets from files the user picks, adding them.
func (s *session) importPresets() {
	win := s.settingsWin
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: "読み込む", Multiple: true, Filters: presetFilters,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		var read []config.Preset
		var errs []error
		for _, path := range paths {
			p, err := config.ReadPreset(path)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(path), err))
				continue
			}
			read = append(read, p)
		}
		s.update(func() {
			next := s.settings
			for _, p := range read {
				next = next.AddPreset(p)
			}
			if len(read) > 0 {
				s.switchPreset(next)
			}
			if err := errors.Join(errs...); err != nil {
				s.main.err = err.Error()
			}
		})
	}()
}

// exportPreset writes the active preset to a file the user picks.
func (s *session) exportPreset() {
	win, p := s.settingsWin, s.settings.ActivePreset()
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent: win, Title: "書き出す", DefaultPath: p.Name + ".json", Filters: presetFilters,
		})
		if err != nil || path == "" {
			return
		}
		if err := config.WritePreset(path, p); err != nil {
			s.update(func() { s.main.err = "書き出せません: " + err.Error() })
		}
	}()
}

// checkServer shows whether the saved server answers with a model to use.
func (s *session) checkServer() {
	s.status = serverStatus{checking: true, text: "確認中…"}
	settings := s.settings
	go func() {
		st, err := checkServer(context.Background(), settings.ServerURL)
		s.update(func() {
			if s.settings.ServerURL != settings.ServerURL || s.settings.Model != settings.Model {
				return // checked again since
			}
			model := settings.Model
			if model == "" {
				model = st.Translator
			}
			switch {
			case err != nil:
				s.status = serverStatus{text: "未接続", detail: settings.ServerURL + " に接続できません"}
			case model == "":
				s.status = serverStatus{text: "モデルなし", detail: "PlaMo Translate モデルが見つかりません", models: st.Models}
			case !slices.Contains(st.Models, model):
				s.status = serverStatus{text: "モデルなし", detail: model + " が見つかりません", models: st.Models}
			default:
				s.status = serverStatus{ok: true, text: shortModel(model), detail: "接続済み · " + shortModel(model), models: st.Models}
			}
		})
	}()
}

// useServer saves next, whose server, model or other settings changed,
// checks the server and translates again with it.
func (s *session) useServer(next config.Settings) {
	stored, err := s.store.Set(next)
	if err != nil {
		s.status = serverStatus{text: "未接続", detail: err.Error()}
		return
	}
	s.settings, s.serverURL = stored, stored.ServerURL
	s.checkServer()
	if strings.TrimSpace(s.main.input) != "" {
		s.main.translate()
	}
}

// ServerStatus describes a server.
type ServerStatus struct {
	// Models are the ids of the server's models.
	Models []string
	// Translator is the PlaMo Translate model among them, "" when there is
	// none.
	Translator string
}

func checkServer(ctx context.Context, serverURL string) (ServerStatus, error) {
	c, err := plamo.NewClient(serverURL, nil)
	if err != nil {
		return ServerStatus{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ids, err := c.Models(ctx)
	if err != nil {
		return ServerStatus{}, err
	}
	pick, _ := plamo.PickModel(ids)
	return ServerStatus{Models: ids, Translator: pick}, nil
}
