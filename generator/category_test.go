package generator

import (
	"html/template"
	"os"
	"path/filepath"
	"testing"

	"go.roman.zone/publisher/reader"
)

func TestCategoryPages(t *testing.T) {
	stories := []reader.Story{
		{Name: "new", Category: "Travel Notes"},
		{Name: "private", Category: "Travel Notes", Status: reader.StatusUnlisted},
		{Name: "other", Category: "Travel/Notes"},
		{Name: "old", Category: "Travel Notes"},
		{Name: "none"},
		{Name: "hidden", Category: "Secret", Status: reader.StatusUnlisted},
	}
	out := t.TempDir()
	generateAll(&stories, &WebsiteGeneratorConfig{
		OutputDir: out,
		IndexTemplate: template.Must(template.New("base").Parse(
			`{{.Title}}|{{range .Stories}}{{.Path}}:{{.CategoryPath}} {{end}}`)),
		DetailsTemplate: template.Must(template.New("base").Parse(`{{.Name}}`)),
	})

	// The two categories share a slug, but must have separate listings.
	for file, want := range map[string]string{
		"index.html":                     "|new:categories/travel-notes other:categories/travel-notes-2 old:categories/travel-notes none: ",
		"categories/travel-notes.html":   "Travel Notes|new:categories/travel-notes old:categories/travel-notes ",
		"categories/travel-notes-2.html": "Travel/Notes|other:categories/travel-notes-2 ",
		"private.html":                   "private",
	} {
		got, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
	files, err := os.ReadDir(filepath.Join(out, "categories"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("expected only the two public categories, got %v", files)
	}
}
