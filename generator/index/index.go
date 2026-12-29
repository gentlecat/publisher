package index

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"html/template"
	"log"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.roman.zone/publisher/reader"
	"go.roman.zone/publisher/writer"
)

type listItem struct {
	Path         string
	CategoryPath string
	Story        *reader.Story
}

type pageData struct {
	Title   string
	Stories []listItem
}

// GenerateIndexPage renders the index page of the website which lists all the stories.
func GenerateIndexPage(stories *[]reader.Story, tpl *template.Template, outputDir string) {
	fmt.Println("> Generating the index page...")
	defer fmt.Println("  Finished generating the index page!")

	var items []listItem
	for i := range *stories {
		story := &(*stories)[i]
		items = append(items, listItem{Path: story.Name, Story: story})
	}
	writeListing(tpl, path.Join(outputDir, "index.html"), pageData{Stories: items})
}

// GenerateListings renders the index and a page for each category of listed stories.
func GenerateListings(stories *[]reader.Story, tpl *template.Template, outputDir string) {
	fmt.Println("> Generating the index and category pages...")
	defer fmt.Println("  Finished generating the index and category pages!")

	type categoryPage struct {
		path  string
		items []listItem
	}
	directory := categoryDirectory(*stories)
	categories := make(map[string]*categoryPage)
	var items []listItem
	for i := range *stories {
		story := &(*stories)[i]
		if !story.IsListed() {
			continue
		}

		item := listItem{Path: story.Name, Story: story}
		name := strings.TrimSpace(story.Category)
		if name != "" {
			page, ok := categories[name]
			if !ok {
				page = &categoryPage{path: path.Join(directory, categoryFileName(name))}
				categories[name] = page
			}
			item.CategoryPath = page.path
			page.items = append(page.items, item)
		}
		items = append(items, item)
	}

	for _, name := range slices.Sorted(maps.Keys(categories)) {
		page := categories[name]
		writeListing(tpl, path.Join(outputDir, page.path), pageData{Title: name, Stories: page.items})
	}
	writeListing(tpl, path.Join(outputDir, "index.html"), pageData{Stories: items})
}

func writeListing(tpl *template.Template, filePath string, data pageData) {
	var templateOutput bytes.Buffer
	if err := tpl.ExecuteTemplate(&templateOutput, "base", data); err != nil {
		log.Fatalf("Failed to render listing %s: %v", filePath, err)
	}
	writer.WriteFile(filePath, templateOutput.Bytes())
}

func categoryDirectory(stories []reader.Story) string {
	// Stories have an asset directory of their own at the root of the site.
	// Choose a separate directory even when a story is named "categories".
	storyNames := make(map[string]bool, len(stories))
	for _, story := range stories {
		storyNames[strings.ToLower(story.Name)] = true
	}
	directory := "categories"
	for i := 2; storyNames[directory]; i++ {
		directory = fmt.Sprintf("categories-%d", i)
	}
	return directory
}

var slugWords = regexp.MustCompile("[a-z0-9]+")

func categoryFileName(name string) string {
	slug := strings.Join(slugWords.FindAllString(strings.ToLower(name), -1), "-")
	if slug == "" {
		slug = "category"
	}
	if len(slug) > 48 {
		slug = strings.TrimRight(slug[:48], "-")
	}
	// Include a stable suffix because different labels can have the same slug.
	digest := sha256.Sum256([]byte(name))
	return fmt.Sprintf("%s-%x.html", slug, digest[:8])
}
