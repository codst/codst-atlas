package render

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codst/codst-atlas/internal/content"
)

func TestBuild(t *testing.T) {
	tempDir := t.TempDir()
	templatesDir := filepath.Join(tempDir, "templates")
	staticDir := filepath.Join(tempDir, "static")
	outputDir := filepath.Join(tempDir, "public")

	if err := os.MkdirAll(templatesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(staticDir, 0755); err != nil {
		t.Fatal(err)
	}

	baseHTML := `<!DOCTYPE html><html><body>{{ template "content" . }}</body></html>`
	homeHTML := `{{ define "content" }}<h1>Home Desk</h1>{{ .HTML }}{{ end }}`
	articleHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ .HTML }}{{ if .Backlinks }}<ul>{{ range .Backlinks }}<li>{{ .Title }}</li>{{ end }}</ul>{{ end }}{{ end }}`
	listHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ if .Articles }}<ul>{{ range .Articles }}<li>{{ .Title }}</li>{{ end }}</ul>{{ end }}{{ if .TagList }}<ul>{{ range .TagList }}<li>{{ .Name }}: {{ .Count }}</li>{{ end }}</ul>{{ end }}{{ end }}`
	searchHTML := `{{ define "content" }}<h1>Search</h1>{{ end }}`

	if err := os.WriteFile(filepath.Join(templatesDir, "base.html"), []byte(baseHTML), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(templatesDir, "home.html"), []byte(homeHTML), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(templatesDir, "article.html"), []byte(articleHTML), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(templatesDir, "list.html"), []byte(listHTML), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(templatesDir, "search.html"), []byte(searchHTML), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "style.css"), []byte("body { color: red; }"), 0644); err != nil {
		t.Fatal(err)
	}

	pages := []content.Page{
		{
			Title:      "CODST ATLAS",
			URL:        "/",
			OutputPath: "index.html",
			IsIndex:    true,
			HTML:       template.HTML("<p>Opening Note</p>"),
		},
		{
			Title:      "Test Article",
			URL:        "/test/",
			OutputPath: "test/index.html",
			Tags:       []string{"networking", "protocols"},
			HTML:       template.HTML("<p>Hello World</p>"),
			Backlinks: []content.LinkRef{
				{Title: "Source Page", URL: "/source/"},
			},
		},
		{
			Title:      "Test Section Index",
			URL:        "/section/",
			OutputPath: "section/index.html",
			IsIndex:    true,
			Articles: []content.Page{
				{Title: "Test Article", URL: "/test/"},
			},
		},
	}

	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// 1. Verify home.html rendered for root /
	homeOutHTML, err := os.ReadFile(filepath.Join(outputDir, "index.html"))
	if err != nil {
		t.Fatalf("failed to read generated home HTML: %v", err)
	}
	if !strings.Contains(string(homeOutHTML), "<h1>Home Desk</h1>") {
		t.Errorf("missing Home Desk in rendered root index: %s", string(homeOutHTML))
	}

	// 2. Verify standard article render + backlink
	outHTML, err := os.ReadFile(filepath.Join(outputDir, "test", "index.html"))
	if err != nil {
		t.Fatalf("failed to read generated HTML: %v", err)
	}
	if !strings.Contains(string(outHTML), "<h1>Test Article</h1>") {
		t.Errorf("missing title in rendered output: %s", string(outHTML))
	}
	if !strings.Contains(string(outHTML), "<li>Source Page</li>") {
		t.Errorf("missing backlink in rendered output: %s", string(outHTML))
	}

	// 3. Verify section index render
	sectionHTML, err := os.ReadFile(filepath.Join(outputDir, "section", "index.html"))
	if err != nil {
		t.Fatalf("failed to read section index HTML: %v", err)
	}
	if !strings.Contains(string(sectionHTML), "<h1>Test Section Index</h1>") {
		t.Errorf("missing section title: %s", string(sectionHTML))
	}

	// 4. Verify automatic /tags/networking/index.html
	tagHTML, err := os.ReadFile(filepath.Join(outputDir, "tags", "networking", "index.html"))
	if err != nil {
		t.Fatalf("failed to read tag archive HTML: %v", err)
	}
	if !strings.Contains(string(tagHTML), "Tag: #networking") {
		t.Errorf("missing tag title in tag archive: %s", string(tagHTML))
	}

	// 5. Verify master /tags/index.html
	masterTagHTML, err := os.ReadFile(filepath.Join(outputDir, "tags", "index.html"))
	if err != nil {
		t.Fatalf("failed to read master tags HTML: %v", err)
	}
	if !strings.Contains(string(masterTagHTML), "networking: 1") {
		t.Errorf("missing tag count in master tags index: %s", string(masterTagHTML))
	}

	// 6. Verify the dedicated search page is rendered outside of the sitemap.
	searchPageHTML, err := os.ReadFile(filepath.Join(outputDir, "search", "index.html"))
	if err != nil {
		t.Fatalf("failed to read generated search HTML: %v", err)
	}
	if !strings.Contains(string(searchPageHTML), "<h1>Search</h1>") {
		t.Errorf("missing search page content: %s", string(searchPageHTML))
	}
	sitemapHTML, err := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	if err != nil {
		t.Fatalf("failed to read generated sitemap: %v", err)
	}
	if strings.Contains(string(sitemapHTML), "/search/") {
		t.Errorf("sitemap should not include the search route: %s", string(sitemapHTML))
	}

	// 7. Verify static asset copy
	outCSS, err := os.ReadFile(filepath.Join(outputDir, "static", "style.css"))
	if err != nil {
		t.Fatalf("failed to read copied CSS: %v", err)
	}
	if string(outCSS) != "body { color: red; }" {
		t.Errorf("unexpected CSS content: %s", string(outCSS))
	}
}

func TestDefaultSectionIndicesGenerated(t *testing.T) {
	tempDir := t.TempDir()
	templatesDir := filepath.Join(tempDir, "templates")
	staticDir := filepath.Join(tempDir, "static")
	outputDir := filepath.Join(tempDir, "public")

	os.MkdirAll(templatesDir, 0755)
	os.MkdirAll(staticDir, 0755)

	baseHTML := `<!DOCTYPE html><html><body>{{ template "content" . }}</body></html>`
	homeHTML := `{{ define "content" }}<h1>Home Desk</h1>{{ end }}`
	articleHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`
	listHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`
	searchHTML := `{{ define "content" }}<h1>Search</h1>{{ end }}`

	os.WriteFile(filepath.Join(templatesDir, "base.html"), []byte(baseHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "home.html"), []byte(homeHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "article.html"), []byte(articleHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "list.html"), []byte(listHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "search.html"), []byte(searchHTML), 0644)

	// Build with pages from two content folders and no _index.md files:
	// a section index must be synthesized for each discovered folder.
	pages := []content.Page{
		{
			Title:      "Computing Note",
			URL:        "/computing/note/",
			OutputPath: "computing/note/index.html",
			Section:    "computing",
		},
		{
			Title:      "Systems Note",
			URL:        "/systems/note/",
			OutputPath: "systems/note/index.html",
			Section:    "systems",
		},
	}

	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	expectedSections := []string{"computing", "systems"}
	for _, sec := range expectedSections {
		indexPath := filepath.Join(outputDir, sec, "index.html")
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			t.Errorf("expected synthesized section index at %q, but file does not exist", indexPath)
		}
	}
}
