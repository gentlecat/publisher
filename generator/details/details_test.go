package details

import (
	"html/template"
	"os"
	"path/filepath"
	"testing"

	"go.roman.zone/publisher/reader"
)

func TestHTMLStory(t *testing.T) {
	storiesDir := t.TempDir()
	bundle := filepath.Join(storiesDir, "story")
	if err := os.MkdirAll(filepath.Join(bundle, "demo"), 0755); err != nil {
		t.Fatal(err)
	}
	const content = "<section>**literal** &amp; <em>HTML</em></section>"
	for name, body := range map[string]string{
		"metadata.json":   `{"title":"Story","date":"2000-Jan-12"}`,
		"index.html":      content,
		"demo/index.html": "nested asset",
	} {
		if err := os.WriteFile(filepath.Join(bundle, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	stories, err := reader.NewReader().ReadAll(storiesDir)
	if err != nil || len(*stories) != 1 {
		t.Fatalf("ReadAll() = %v, %v, want one story", stories, err)
	}
	out := t.TempDir()
	tpl := template.Must(template.New("base").Parse("<main>{{.Content}}</main>"))
	GenerateDetailsPages(stories, tpl, out)
	for name, want := range map[string]string{
		"story.html":            "<main>" + content + "</main>",
		"story/demo/index.html": "nested asset",
	} {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "story", "index.html")); !os.IsNotExist(err) {
		t.Errorf("source HTML should not be copied as an asset, got %v", err)
	}
}
