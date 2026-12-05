package app

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"unicode/utf8"

	"github.com/egoist/mygo"

	"ichigo/internal/history"
)

// maxOpenFileSize is the largest file the app opens, in bytes.
const maxOpenFileSize = 1 << 20

// openFile reads the text file at path in the background, and shows its
// text in the main window once the app is ready: a file the app is launched
// with arrives before that.
func (s *session) openFile(path string) {
	go func() {
		text, err := readText(path)
		if err != nil {
			log.Printf("cannot open %s: %v", path, err)
			return
		}
		mygo.App.WhenReady(func() { s.showText(text, history.File) })
	}()
}

// readText returns the text of the UTF-8 file at path. It refuses a file
// larger than maxOpenFileSize, and one that is not UTF-8.
func readText(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	// Read one byte past the limit, so a file that grew since its size was
	// checked is still refused.
	data, err := io.ReadAll(io.LimitReader(f, maxOpenFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxOpenFileSize {
		return "", fmt.Errorf("larger than %d bytes", maxOpenFileSize)
	}
	if !utf8.Valid(data) {
		return "", errors.New("not UTF-8 text")
	}
	return string(data), nil
}
