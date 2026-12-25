package app

import "github.com/egoist/mygo/ui"

// follow is fn for a binding of a view, which runs it again as the state
// changes (redraw). The state is plain Go, changed on the main thread.
func follow[T any](s *session, fn func() T) func() T {
	return func() T {
		s.revision.Get()
		return fn()
	}
}

// act is fn for an event handler of a view, whose changes show at once.
func (s *session) act(fn func()) func() {
	return func() {
		fn()
		s.redraw()
	}
}

// edit returns a signal for a widget editing the part of the state that
// get reads, and the widget's OnChange, which stores the new value with
// set. The signal follows the state, also when set does not take the value.
func edit[T comparable](s *session, get func() T, set func(T)) (*ui.Signal[T], func()) {
	sig := ui.NewSignal(get())
	ui.Watch(follow(s, get), func(v, _ T) { sig.Set(v) })
	return sig, func() {
		set(sig.Peek())
		s.redraw()
		sig.Set(get())
	}
}
