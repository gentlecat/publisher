package index

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"go.roman.zone/publisher/reader"
	"go.roman.zone/publisher/writer"
)

type listItem struct {
	Path         string
	CategoryPath string
	Story        *reader.Story
}

// GenerateIndexPage renders the main listing and one listing per category.
func GenerateIndexPage(stories *[]reader.Story, tpl *template.Template, outputDir string) {
	fmt.Println("> Generating the index page...")
	defer fmt.Println("  Finished generating the index page!")

	var items []*listItem
	categories := make(map[string][]*listItem)
	for i := range *stories {
		s := &(*stories)[i]
		item := &listItem{Path: s.Name, Story: s}
		items = append(items, item)
		if name := strings.TrimSpace(s.Category); name != "" {
			categories[name] = append(categories[name], item)
		}
	}

	// Resolve slug collisions in name order, independent of publication dates.
	used := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(categories)) {
		slug := categorySlug(name)
		p := slug
		for n := 2; used[p]; n++ {
			p = fmt.Sprintf("%s-%d", slug, n)
		}
		used[p] = true
		categoryPath := path.Join("categories", p)
		for _, item := range categories[name] {
			item.CategoryPath = categoryPath
		}
		render(tpl, path.Join(outputDir, categoryPath+".html"), name, categories[name])
	}
	render(tpl, path.Join(outputDir, "index.html"), "", items)
}

// A category is a display name. Keep its words in a single path component.
func categorySlug(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	slug := strings.Join(words, "-")
	if !filepath.IsLocal(slug) {
		return "category"
	}
	return slug
}

func render(tpl *template.Template, filename, title string, items []*listItem) {
	var templateOutput bytes.Buffer
	data := struct {
		Title   string
		Stories []*listItem
	}{title, items}
	if err := tpl.ExecuteTemplate(&templateOutput, "base", data); err != nil {
		log.Fatalf("Failed to render %s: %v", filename, err)
	}

	writer.WriteFile(filename, templateOutput.Bytes())
}
