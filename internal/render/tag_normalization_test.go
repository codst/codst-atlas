package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codst/codst-atlas/internal/content"
)

func TestBuildNormalizesTagsForArticleLinksAndArchives(t *testing.T) {
	t.Setenv("ATLAS_BASE_URL", "https://example.com/codst-atlas")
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

	templates := map[string]string{
		"base.html":    `<!doctype html><html><body>{{ template "content" . }}</body></html>`,
		"home.html":    `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`,
		"article.html": `{{ define "content" }}<h1>{{ .Title }}</h1><ul>{{ range .Tags }}<li><a href="{{ $.BasePath }}/tags/{{ . }}/">#{{ . }}</a></li>{{ end }}</ul>{{ end }}`,
		"list.html":    `{{ define "content" }}<h1>{{ .Title }}</h1>{{ range .Articles }}<p>{{ .Title }}</p>{{ end }}{{ end }}`,
		"search.html":  `{{ define "content" }}<h1>Search</h1>{{ end }}`,
	}
	for name, body := range templates {
		if err := os.WriteFile(filepath.Join(templatesDir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}

	pages := []content.Page{
		{Title: "CODST ATLAS", URL: "/", OutputPath: "index.html", IsIndex: true},
		{
			Title:      "Tag Audit Note",
			URL:        "/systems/tag-audit-note/",
			OutputPath: "systems/tag-audit-note/index.html",
			Section:    "systems",
			Tags:       []string{"Go", " System Design ", "GO"},
		},
	}
	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	article, err := os.ReadFile(filepath.Join(outputDir, "systems", "tag-audit-note", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	articleHTML := string(article)
	for _, want := range []string{
		`href="/codst-atlas/tags/go/">#go</a>`,
		`href="/codst-atlas/tags/system-design/">#system-design</a>`,
	} {
		if !strings.Contains(articleHTML, want) {
			t.Errorf("article tag links missing %q in:\n%s", want, articleHTML)
		}
	}
	if strings.Contains(articleHTML, "/tags/Go/") || strings.Contains(articleHTML, "/tags/ System Design /") {
		t.Errorf("article contains unnormalized tag URL: %s", articleHTML)
	}

	for _, tag := range []string{"go", "system-design"} {
		archivePath := filepath.Join(outputDir, "tags", tag, "index.html")
		archive, err := os.ReadFile(archivePath)
		if err != nil {
			t.Fatalf("missing generated tag archive %q: %v", archivePath, err)
		}
		if got := strings.Count(string(archive), "Tag Audit Note"); got != 1 {
			t.Errorf("archive %q contains article %d times, want exactly once", tag, got)
		}
	}
}
