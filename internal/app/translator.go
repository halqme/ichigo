package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"ichigo/internal/config"
	"ichigo/internal/history"
	"ichigo/internal/plamo"
	"ichigo/internal/translation"
)

const (
	autoTranslateDelay = 500 * time.Millisecond
	// outputInterval bounds how often a streaming translation is shown.
	outputInterval = 50 * time.Millisecond
	// cacheSize bounds the finished translations kept to show again.
	cacheSize = 100
)

// translator is a text and its translation as one window shows them: the
// main window has one, the quick panel another, and both translate with the settings and the cache of
// the session, which every translator shares. Only the main thread
// touches it.
type translator struct {
	input string
	// from is where the input came from.
	from   history.Origin
	output string
	// cached is set while the translation shown is a stored one.
	cached bool
	// stale is set while the output is the previous translation, shown
	// until the new one starts.
	stale   bool
	running *run
	meta    string
	err     string
	timer   *time.Timer

	settings *config.Settings
	cache    *translation.Cache
	// changed shows the translation again: as it starts, stops and ends,
	// and at most every outputInterval while it streams.
	changed func()
	// keep is given each translation that finishes without an error, and
	// is not stopped or replaced first: the text and conditions of req,
	// whose text came from from, translated into text by model.
	keep func(req translation.Request, text, model string, from history.Origin)
	// onMain runs fn on the main thread and waits for it to return.
	onMain func(fn func())
}

// run is a translation running on the server.
type run struct {
	// t is the translator the run streams into; moveTo changes it.
	t        *translator
	req      translation.Request
	from     history.Origin
	cancel   context.CancelFunc
	started  time.Time
	lastSent time.Time
	// text is the translation streamed so far.
	text strings.Builder
}

func newTranslator(settings *config.Settings, cache *translation.Cache, changed func()) *translator {
	return &translator{
		from: history.Main, settings: settings, cache: cache, changed: changed,
		keep: func(translation.Request, string, string, history.Origin) {}, onMain: mygo.RunOnMain,
	}
}

// schedule translates once the user pauses typing, if they want that.
func (t *translator) schedule() {
	t.stopTimer()
	if !t.settings.AutoTranslate {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(autoTranslateDelay, func() {
		t.onMain(func() {
			if t.timer == timer {
				t.translate()
			}
		})
	})
	t.timer = timer
}

func (t *translator) stopTimer() {
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
}

// translate starts translating the input with the settings, stopping a
// translation running. Every translation starts here. A translation
// finished before under the same conditions shows at once, without a
// request.
func (t *translator) translate() {
	t.stopTimer()
	if t.running != nil {
		t.running.cancel()
		t.running = nil
	}
	t.err, t.cached = "", false
	if strings.TrimSpace(t.input) == "" {
		t.output, t.stale, t.meta = "", false, ""
		t.changed()
		return
	}
	settings, text, onMain := *t.settings, t.input, t.onMain
	req := translation.NewRequest(settings, text)
	key := req.Key()
	if e, ok := t.cache.Get(key); ok {
		t.output, t.stale, t.cached = e.Text, false, true
		t.meta = shortModel(e.Model) + " · 前回の訳"
		t.changed()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{t: t, req: req, from: t.from, cancel: cancel, started: time.Now()}
	t.running, t.stale, t.meta = r, true, "翻訳中…"
	t.changed()

	go func() {
		defer cancel()
		model, err := translateText(ctx, settings, text, req.Options, func(piece string) error {
			var current bool
			onMain(func() {
				if current = r.t.running == r; current {
					r.t.addPiece(r, piece)
				}
			})
			if !current {
				return context.Canceled
			}
			return nil
		})
		onMain(func() { r.t.finish(r, model, err) })
	}()
}

// finish ends r, translated by model, unless it was stopped or another
// run replaced it. Only a translation finished without an error is
// stored, and kept.
func (t *translator) finish(r *run, model string, err error) {
	if t.running != r {
		return
	}
	t.running, t.stale = nil, false
	if err != nil {
		t.meta, t.err = "", err.Error()
	} else {
		t.output = r.text.String()
		t.cache.Add(r.req.Key(), translation.Entry{Text: t.output, Model: model})
		t.keep(r.req, t.output, model, r.from)
		t.meta = shortModel(model) + " · " + formatSeconds(time.Since(r.started))
	}
	t.changed()
}

// retranslate translates the input again, forgetting the translation
// stored under the same conditions.
func (t *translator) retranslate() {
	t.cache.Remove(translation.NewRequest(*t.settings, t.input).Key())
	t.translate()
}

func (t *translator) addPiece(r *run, piece string) {
	if t.stale {
		t.output, t.stale = "", false
	}
	r.text.WriteString(piece)
	t.output += piece
	if time.Since(r.lastSent) >= outputInterval {
		r.lastSent = time.Now()
		t.changed()
	}
}

// stop stops the translation running.
func (t *translator) stop() {
	if t.running == nil {
		return
	}
	t.running.cancel()
	t.running, t.stale, t.meta = nil, false, "停止"
	t.changed()
}

// moveTo hands the text and its translation over to dst, with the
// translation running, which goes on in dst, or about to run. t keeps its
// text, no longer translating.
func (t *translator) moveTo(dst *translator) {
	scheduled := t.timer != nil
	t.stopTimer()
	if dst.running != nil {
		dst.running.cancel()
	}
	dst.input, dst.from = t.input, t.from
	dst.output, dst.cached, dst.stale, dst.meta, dst.err = t.output, t.cached, t.stale, t.meta, t.err
	dst.running, t.running = t.running, nil
	if dst.running != nil {
		dst.running.t = dst
	}
	if scheduled {
		dst.schedule()
	} else {
		dst.stopTimer()
	}
	dst.changed()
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
