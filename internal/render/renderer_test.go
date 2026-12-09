package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codst/codst-atlas/internal/content"
)

func writeRendererTestTemplates(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil { t.Fatal(err) }
	templates := map[string]string{
		"base.html": `<!doctype html><html><body>{{ template "content" . }}</body></html>`,
		"home.html": `{{ define "content" }}<h1>Home Desk</h1>{{ .HTML }}{{ range .Articles }}<p>Latest: {{ .Title }}</p>{{ end }}{{ range .Sections }}<a href="{{ $.BasePath }}{{ .URL }}">{{ .Slug }}</a>{{ end }}{{ end }}`,
		"article.html": `{{ define "content" }}<h1>{{ .Title }}</h1>{{ .HTML }}{{ range .Tags }}<a href="{{ $.BasePath }}/tags/{{ . }}/">{{ . }}</a>{{ end }}{{ if .Backlinks }}<ul>{{ range .Backlinks }}<li>{{ .Title }}</li>{{ end }}</ul>{{ end }}{{ end }}`,
		"list.html": `{{ define "content" }}<h1>{{ .Title }}</h1>{{ range .Articles }}<p>{{ .Title }}</p>{{ end }}{{ range .TagList }}<p>{{ .Name }}: {{ .Count }}</p>{{ end }}{{ end }}`,
		"search.html": `{{ define "content" }}<h1>Search</h1>{{ end }}`,
	}
	for name, body := range templates { if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil { t.Fatal(err) } }
}

func TestBuild(t *testing.T) {
	t.Setenv("ATLAS_BASE_URL", "https://example.com/codst-atlas")
	root := t.TempDir()
	templatesDir, staticDir, outputDir := filepath.Join(root, "templates"), filepath.Join(root, "static"), filepath.Join(root, "public")
	writeRendererTestTemplates(t, templatesDir)
	if err := os.MkdirAll(staticDir, 0755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(staticDir, "style.css"), []byte("body { color: red; }"), 0644); err != nil { t.Fatal(err) }
	pages := []content.Page{
		{Title: "CODST ATLAS", URL: "/", OutputPath: "index.html", IsIndex: true, HTML: "<p>Opening Note</p>"},
		{Title: "Test Article", URL: "/test/", OutputPath: "test/index.html", Tags: []string{"networking", "protocols"}, HTML: "<p>Hello World</p>", Backlinks: []content.LinkRef{{Title: "Source Page", URL: "/source/"}}},
		{Title: "Test Section Index", URL: "/section/", OutputPath: "section/index.html", Section: "section", IsIndex: true, Articles: []content.Page{{Title: "Test Article", URL: "/test/"}}},
	}
	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil { t.Fatalf("Build failed: %v", err) }
	checks := []struct{ file, text string }{
		{filepath.Join("index.html"), "Home Desk"},
		{filepath.Join("test", "index.html"), "Test Article"},
		{filepath.Join("test", "index.html"), "Source Page"},
		{filepath.Join("section", "index.html"), "Test Section Index"},
		{filepath.Join("tags", "networking", "index.html"), "Tag: #networking"},
		{filepath.Join("tags", "index.html"), "networking: 1"},
		{filepath.Join("search", "index.html"), "Search"},
	}
	for _, check := range checks { data, err := os.ReadFile(filepath.Join(outputDir, check.file)); if err != nil { t.Fatalf("read %s: %v", check.file, err) }; if !strings.Contains(string(data), check.text) { t.Errorf("%s missing %q", check.file, check.text) } }
	sitemap, err := os.ReadFile(filepath.Join(outputDir, "sitemap.xml")); if err != nil { t.Fatal(err) }; if strings.Contains(string(sitemap), "/search/") { t.Errorf("sitemap should omit search route: %s", sitemap) }
	css, err := os.ReadFile(filepath.Join(outputDir, "static", "style.css")); if err != nil { t.Fatal(err) }; if string(css) != "body { color: red; }" { t.Errorf("unexpected CSS: %s", css) }
}

func TestDefaultSectionIndicesGenerated(t *testing.T) {
	t.Setenv("ATLAS_BASE_URL", "https://example.com/codst-atlas")
	root := t.TempDir()
	templatesDir, staticDir, outputDir := filepath.Join(root, "templates"), filepath.Join(root, "static"), filepath.Join(root, "public")
	writeRendererTestTemplates(t, templatesDir)
	if err := os.MkdirAll(staticDir, 0755); err != nil { t.Fatal(err) }
	pages := []content.Page{
		{Title: "Computing Note", URL: "/computing/note/", OutputPath: "computing/note/index.html", Section: "computing"},
		{Title: "Systems Note", URL: "/systems/note/", OutputPath: "systems/note/index.html", Section: "systems"},
	}
	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil { t.Fatalf("Build failed: %v", err) }
	for _, sec := range []string{"computing", "systems"} { if _, err := os.Stat(filepath.Join(outputDir, sec, "index.html")); err != nil { t.Errorf("expected synthesized section index for %q: %v", sec, err) } }
}
