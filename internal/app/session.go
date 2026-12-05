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

	"ichigo/internal/plamo"
	"ichigo/internal/translation"

	"ichigo/internal/config"
)

const (
	autoTranslateDelay = 500 * time.Millisecond
	// outputInterval bounds how often a streaming translation is sent to
	// the page.
	outputInterval = 50 * time.Millisecond
	// cacheSize bounds the finished translations kept to show again.
	cacheSize = 100
)

// session is the app's state: the text, its translation and the settings.
// The native view and the page show it; only the main thread touches it.
type session struct {
	// win is the main window, page its web view of the text and its
	// translation; the settings, presets included, have a window of their
	// own, showing the pane of settingsTab.
	win         *mygo.Window
	page        *mygo.WebView
	settingsWin *mygo.Window
	settingsTab settingsTab
	store       *config.Store

	settings config.Settings
	// glossary and context are the active preset's, being edited: the
	// glossary keeps rows not yet filled in.
	glossary []plamo.Term
	context  string
	input    string
	// typedSeq numbers the last text the page sent, to drop older ones.
	typedSeq int

	// cache keeps finished translations, to show again without a request.
	cache       *translation.Cache
	translation string
	// cached is set while the translation shown is a stored one.
	cached bool
	// stale is set while the translation is the previous one, shown until
	// the new one starts.
	stale   bool
	running *run
	meta    string
	err     string
	timer   *time.Timer

	status serverStatus

	// presetName is the name of the active preset being typed, which
	// applies as the field loses the focus or Enter is pressed.
	presetName  string
	nameField   ui.Handle
	nameFocused bool
	// serverURL is the server URL being typed in the settings.
	serverURL string
}

type run struct {
	key      translation.Key
	cancel   context.CancelFunc
	started  time.Time
	lastSent time.Time
	// text is the translation streamed so far.
	text strings.Builder
}

type serverStatus struct {
	checking bool
	ok       bool
	// text is short, for the toolbar; detail says more.
	text   string
	detail string
	models []string
}

func newSession(store *config.Store) *session {
	s := &session{store: store, settings: store.Get(), cache: translation.NewCache(cacheSize)}
	s.loadPreset()
	return s
}

// windows returns the app's open windows.
func (s *session) windows() []*mygo.Window {
	var ws []*mygo.Window
	for _, w := range []*mygo.Window{s.win, s.settingsWin} {
		if w != nil {
			ws = append(ws, w)
		}
	}
	return ws
}

// redraw draws every window again, as each shows part of the state.
func (s *session) redraw() {
	for _, w := range s.windows() {
		w.Invalidate()
	}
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
	return Output{Text: s.translation, Preview: s.settings.Preview, Streaming: s.running != nil, Stale: s.stale}
}

func (s *session) sendOutput() {
	if s.win != nil {
		OutputChanged.Emit(s.win, s.output())
	}
}

// typed takes the text the user typed in the page, unless a later text
// arrived first.
func (s *session) typed(seq int, text string) {
	if seq <= s.typedSeq {
		return
	}
	s.typedSeq = seq
	s.input = text
	s.scheduleTranslate()
	s.redraw()
}

// replaceInput changes the text from the native side, telling the page.
func (s *session) replaceInput(text string) {
	s.input = text
	if s.win != nil {
		InputReplaced.Emit(s.win, text)
	}
}

// showText shows the main window with text in place of the input, and
// translates it.
func (s *session) showText(text string) {
	s.showMain()
	s.replaceInput(text)
	s.translate()
	s.redraw()
}

// scheduleTranslate translates once the user pauses, if they want that.
func (s *session) scheduleTranslate() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if !s.settings.AutoTranslate {
		return
	}
	var t *time.Timer
	t = time.AfterFunc(autoTranslateDelay, func() {
		s.update(func() {
			if s.timer == t {
				s.translate()
			}
		})
	})
	s.timer = t
}

// translate starts translating the input, stopping a translation running.
// A translation finished before under the same conditions shows at once,
// without a request.
func (s *session) translate() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.running != nil {
		s.running.cancel()
		s.running = nil
	}
	s.err, s.cached = "", false
	if strings.TrimSpace(s.input) == "" {
		s.translation, s.stale, s.meta = "", false, ""
		s.sendOutput()
		return
	}
	settings, text := s.settings, s.input
	req := translation.NewRequest(settings, text)
	key := req.Key()
	if e, ok := s.cache.Get(key); ok {
		s.translation, s.stale, s.cached = e.Text, false, true
		s.meta = shortModel(e.Model) + " · 前回の訳"
		s.sendOutput()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{key: key, cancel: cancel, started: time.Now()}
	s.running, s.stale, s.meta = r, true, "翻訳中…"
	s.sendOutput()

	go func() {
		model, err := translateText(ctx, settings, text, req.Options, func(piece string) error {
			var current bool
			mygo.RunOnMain(func() {
				if current = s.running == r; current {
					s.addPiece(r, piece)
				}
			})
			if !current {
				return context.Canceled
			}
			return nil
		})
		s.update(func() { s.finish(r, model, err) })
		cancel()
	}()
}

// finish ends r, translated by model, unless it was stopped or another
// run replaced it. Only a translation finished without an error is
// stored.
func (s *session) finish(r *run, model string, err error) {
	if s.running != r {
		return
	}
	s.running, s.stale = nil, false
	if err != nil {
		s.meta, s.err = "", err.Error()
	} else {
		s.translation = r.text.String()
		s.cache.Add(r.key, translation.Entry{Text: s.translation, Model: model})
		s.meta = shortModel(model) + " · " + formatSeconds(time.Since(r.started))
	}
	s.sendOutput()
}

// retranslate translates the input again, forgetting the translation
// stored under the same conditions.
func (s *session) retranslate() {
	s.cache.Remove(translation.NewRequest(s.settings, s.input).Key())
	s.translate()
}

func (s *session) addPiece(r *run, piece string) {
	if s.stale {
		s.translation, s.stale = "", false
	}
	r.text.WriteString(piece)
	s.translation += piece
	if time.Since(r.lastSent) >= outputInterval {
		r.lastSent = time.Now()
		s.sendOutput()
	}
}

func (s *session) stop() {
	if s.running == nil {
		return
	}
	s.running.cancel()
	s.running, s.stale, s.meta = nil, false, "停止"
	s.sendOutput()
}

func (s *session) clear() {
	s.replaceInput("")
	s.translate()
}

// swap translates the translation back, swapping the languages.
func (s *session) swap() {
	if s.running != nil {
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
	if s.translation != "" {
		s.replaceInput(s.translation)
	}
	s.translate()
}

// save stores the settings, reporting a failure.
func (s *session) save(next config.Settings) bool {
	stored, err := s.store.Set(next)
	if err != nil {
		s.err = err.Error()
		return false
	}
	s.settings = stored
	s.redraw()
	return true
}

// changeSettings saves next and translates again with it.
func (s *session) changeSettings(next config.Settings) {
	if s.save(next) {
		s.translate()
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
		s.scheduleTranslate()
	}
}

// switchPreset saves next, whose active preset differs, and translates
// with it.
func (s *session) switchPreset(next config.Settings) {
	if !s.save(next) {
		return
	}
	s.loadPreset()
	if strings.TrimSpace(s.input) != "" {
		s.translate()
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
				s.err = err.Error()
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
			s.update(func() { s.err = "書き出せません: " + err.Error() })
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
	if strings.TrimSpace(s.input) != "" {
		s.translate()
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

// translateText translates text with the server and model of settings,
// and returns the model it used.
func translateText(ctx context.Context, settings config.Settings, text string, opt plamo.Options, emit func(string) error) (string, error) {
	c, err := plamo.NewClient(settings.ServerURL, nil)
	if err != nil {
		return "", err
	}
	model := settings.Model
	if model == "" {
		ids, err := c.Models(ctx)
		if err != nil {
			return "", err
		}
		var ok bool
		if model, ok = plamo.PickModel(ids); !ok {
			return "", errors.New("PlaMo Translate モデルが見つかりません")
		}
	}
	return model, c.TranslateDocument(ctx, model, text, opt, emit)
}
