package reader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadHTMLAndMarkdown(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"HTML", map[string]string{"index.html": "<section>**raw** &amp; unchanged</section>\n"}, "<section>**raw** &amp; unchanged</section>\n"},
		{"Markdown", map[string]string{"index.md": "**bold**"}, "<p><strong>bold</strong></p>\n"},
		{"Markdown takes precedence", map[string]string{"index.md": "**bold**", "index.html": "ignored"}, "<p><strong>bold</strong></p>\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.files[MetadataFileName] = `{"title":"Example","date":"2026-Dec-29"}`
			for name, content := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			story, err := NewReader().read(dir)
			if err != nil {
				t.Fatal(err)
			}
			if string(story.Content) != tt.want {
				t.Errorf("Content = %q, want %q", story.Content, tt.want)
			}
		})
	}
}
