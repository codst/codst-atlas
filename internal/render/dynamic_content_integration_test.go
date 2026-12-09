package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codst/codst-atlas/internal/content"
)

// TestBuildDiscoversNewContentFolder exercises the production loader and complete renderer
// with a new section that has no _index.md file.
func TestBuildDiscoversNewContentFolder(t *testing.T) {
	t.Setenv("ATLAS_BASE_URL", "https://codst.github.io/codst-atlas")
	root := t.TempDir()
	contentDir := filepath.Join(root, "content")
	staticDir := filepath.Join(root, "static")
	outputDir := filepath.Join(root, "public")
	newSection := filepath.Join(contentDir, "systems-notes")
	if err := os.MkdirAll(newSection, 0755); err != nil { t.Fatal(err) }
	if err := os.MkdirAll(filepath.Join(contentDir, "computing"), 0755); err != nil { t.Fatal(err) }
	if err := os.MkdirAll(staticDir, 0755); err != nil { t.Fatal(err) }
	writeContent := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0644); err != nil { t.Fatal(err) }
	}
	writeContent(filepath.Join(contentDir, "_index.md"), "---\ntitle: Atlas\ndescription: Home\n---\nWelcome.\n")
	writeContent(filepath.Join(contentDir, "computing", "existing-note.md"), "---\ntitle: Existing Computing Note\ncreated: '2025-01-01'\n---\nExisting content.\n")
	writeContent(filepath.Join(newSection, "plain-note.md"), "---\ntitle: Newly Added Systems Note\ncreated: '2026-01-02'\n---\nA plain Markdown file in a new section.\n")

	// Pass the absolute temp path directly; prefixing ./ to an absolute path
	// creates a malformed relative path and makes WalkDir fail.
	pages, err := content.LoadAll(contentDir)
	if err != nil { t.Fatalf("LoadAll: %v", err) }
	if err := Build(pages, filepath.Join("..", "..", "templates"), staticDir, outputDir); err != nil { t.Fatalf("Build: %v", err) }

	sectionHTML, err := os.ReadFile(filepath.Join(outputDir, "systems-notes", "index.html"))
	if err != nil { t.Fatalf("section index was not generated: %v", err) }
	if !strings.Contains(string(sectionHTML), "Newly Added Systems Note") { t.Errorf("section index omits new note: %s", sectionHTML) }

	homeHTML, err := os.ReadFile(filepath.Join(outputDir, "index.html"))
	if err != nil { t.Fatal(err) }
	home := string(homeHTML)
	if !strings.Contains(home, `href="/codst-atlas/systems-notes/"`) { t.Errorf("home navigation omits BasePath-prefixed new section: %s", home) }
	if !strings.Contains(home, "Newly Added Systems Note") { t.Errorf("Latest Entries omits new note: %s", home) }
}
