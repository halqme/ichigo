package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadText(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tests := []struct {
		name    string
		path    string
		want    string
		wantErr bool
	}{
		{name: "text", path: write("ok.md", []byte("# 見出し\n\nHello")), want: "# 見出し\n\nHello"},
		{name: "at the size limit", path: write("limit.txt", []byte(strings.Repeat("a", maxOpenFileSize))), want: strings.Repeat("a", maxOpenFileSize)},
		{name: "too large", path: write("large.txt", []byte(strings.Repeat("a", maxOpenFileSize+1))), wantErr: true},
		{name: "invalid UTF-8", path: write("binary.txt", []byte{0xff, 0xfe, 'a'}), wantErr: true},
		{name: "missing file", path: filepath.Join(dir, "missing.md"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readText(tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("text has %d bytes, want %d", len(got), len(tt.want))
			}
		})
	}
}
