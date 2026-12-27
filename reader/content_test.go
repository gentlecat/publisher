package reader

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadContent(t *testing.T) {
	dir := t.TempDir()
	if _, err := readContent(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing content: got %v, want a file not found error", err)
	}
	for name, body := range map[string]string{"index.md": "**Markdown**", "index.html": "HTML"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := readContent(dir); err != nil || got != "<p><strong>Markdown</strong></p>\n" {
		t.Errorf("readContent() with both sources = %q, %v, want rendered Markdown", got, err)
	}
}
