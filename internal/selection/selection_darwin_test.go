//go:build darwin && !ios

package selection

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/plugins/permissionflow"
)

func TestStringsComeBackWhole(t *testing.T) {
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"", "fox", "素早い茶色の狐。", "🦊 é\nline two\ttab"} {
		s := cfStringCreateWithCString(0, want, kCFStringEncodingUTF8)
		if got := goString(s); got != want {
			t.Errorf("goString = %q, want %q", got, want)
		}
		cfRelease(s)
	}
}

// The front app is whatever the machine shows, so this only checks that a
// read with the permission answers as the API says.
func TestReadingTheFrontApp(t *testing.T) {
	if st, err := permissionflow.Check(permissionflow.Accessibility); err != nil || st != permissionflow.Granted {
		t.Skip("the Accessibility permission is not granted to the process running the tests")
	}
	text, err := Reader{}.SelectedText()
	if errors.Is(err, ErrNotTrusted) {
		t.Fatal("trusted, yet the API is disabled")
	}
	t.Logf("selected %q, %v", text, err)
}
