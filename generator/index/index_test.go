package index

import (
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.roman.zone/publisher/reader"
)

func TestGenerateListings(t *testing.T) {
	tpl, err := template.ParseFiles(
		"../../example-content/templates/base.html",
		"../../example-content/templates/index.html",
	)
	if err != nil {
		t.Fatal(err)
	}
	stories := []reader.Story{
		{Name: "new", Title: "New story", Category: "Go / HTML <notes>"},
		{Name: "old", Title: "Old story", Category: " Go / HTML <notes> "},
		{Name: "other", Title: "Another category", Category: "Go + HTML <notes>"},
		{Name: "categories", Title: "Unlisted story", Category: "Go / HTML <notes>", Status: reader.StatusUnlisted},
		{Name: "categories-2", Title: "Other unlisted story", Category: "Unlisted-only category", Status: reader.StatusUnlisted},
		{Name: "plain", Title: "Uncategorized story"},
	}
	outputDir := t.TempDir()
	GenerateListings(&stories, tpl, outputDir)

	index := readPage(t, outputDir, "index.html")
	for _, title := range []string{"New story", "Old story", "Another category", "Uncategorized story"} {
		if !strings.Contains(index, title) {
			t.Errorf("index is missing %q", title)
		}
	}
	if strings.Contains(index, "Unlisted story") || strings.Contains(index, "Unlisted-only category") {
		t.Error("index lists an unlisted story")
	}
	categoryLink := regexp.MustCompile(`class="category" href="/([^"]+)"`)
	links := categoryLink.FindAllStringSubmatch(index, -1)
	if len(links) != 3 {
		t.Fatalf("got %d category links, want 3", len(links))
	}
	first, second, other := links[0][1], links[1][1], links[2][1]
	if first != second || first == other {
		t.Fatalf("category paths = %q, %q, %q; first two should match", first, second, other)
	}
	for _, link := range []string{first, other} {
		if !strings.HasPrefix(link, "categories-3/") {
			t.Errorf("category link %q overlaps a story asset directory", link)
		}
	}
	page := readPage(t, outputDir, first)
	newPosition := strings.Index(page, "New story")
	oldPosition := strings.Index(page, "Old story")
	if newPosition < 0 || oldPosition < newPosition {
		t.Errorf("category page did not preserve story order")
	}
	if !strings.Contains(page, "Go / HTML &lt;notes&gt;") {
		t.Error("category heading is missing or contains unescaped markup")
	}
	for _, title := range []string{"Unlisted story", "Another category", "Uncategorized story"} {
		if strings.Contains(page, title) {
			t.Errorf("category page contains %q", title)
		}
	}
	if otherPage := readPage(t, outputDir, other); !strings.Contains(otherPage, "Another category") {
		t.Error("second category link does not open its own listing")
	}
}

func readPage(t *testing.T, outputDir, relativePath string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(outputDir, filepath.FromSlash(relativePath)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
