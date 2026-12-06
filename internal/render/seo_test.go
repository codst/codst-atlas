package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codst/codst-atlas/internal/content"
)

// seoTestPages returns a minimal set of pages covering home, section index, article, and tag.
func seoTestPages() []content.Page {
	return []content.Page{
		{
			Title:      "CODST ATLAS",
			URL:        "/",
			OutputPath: "index.html",
			IsIndex:    true,
		},
		{
			Title:       "Computing Monograph",
			Description: "A deep dive into distributed systems.",
			URL:         "/computing/my-article/",
			OutputPath:  "computing/my-article/index.html",
			Section:     "computing",
			Tags:        []string{"systems"},
			Created:     "2025-01-15",
			Updated:     "2025-06-01",
		},
		{
			Title:      "Computing",
			URL:        "/computing/",
			OutputPath: "computing/index.html",
			Section:    "computing",
			IsIndex:    true,
			Articles:   []content.Page{{Title: "Computing Monograph", URL: "/computing/my-article/"}},
		},
	}
}

// buildSEOSite runs Build with minimal stub templates and returns the output directory.
func buildSEOSite(t *testing.T, baseURL string) string {
	t.Helper()

	tempDir := t.TempDir()
	templatesDir := filepath.Join(tempDir, "templates")
	staticDir := filepath.Join(tempDir, "static")
	outputDir := filepath.Join(tempDir, "public")

	os.MkdirAll(templatesDir, 0755)
	os.MkdirAll(staticDir, 0755)

	baseHTML := `<!DOCTYPE html><html><head>{{ if .BaseURL }}<meta property="og:url" content="{{ .BaseURL }}{{ .URL }}">{{ end }}<link rel="stylesheet" href="{{ .BasePath }}/static/style.css"></head><body><a href="{{ .BasePath }}/">Home</a>{{ template "content" . }}</body></html>`
	homeHTML := `{{ define "content" }}<h1>Home</h1>{{ end }}`
	articleHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ .HTML }}{{ end }}`
	listHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`
	searchHTML := `{{ define "content" }}<section data-pagefind-src="{{ .BasePath }}/pagefind/pagefind.js"><h1>Search</h1></section>{{ end }}`

	os.WriteFile(filepath.Join(templatesDir, "base.html"), []byte(baseHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "home.html"), []byte(homeHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "article.html"), []byte(articleHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "list.html"), []byte(listHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "search.html"), []byte(searchHTML), 0644)

	if baseURL != "" {
		t.Setenv("ATLAS_BASE_URL", baseURL)
	} else {
		os.Unsetenv("ATLAS_BASE_URL")
	}

	if err := Build(seoTestPages(), templatesDir, staticDir, outputDir); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	return outputDir
}

// ─── sitemap.xml tests ────────────────────────────────────────────────────────

func TestSitemapXMLExists(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	if _, err := os.Stat(filepath.Join(outputDir, "sitemap.xml")); os.IsNotExist(err) {
		t.Fatal("sitemap.xml was not generated")
	}
}

func TestSitemapXMLHasValidDeclaration(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if !strings.Contains(body, `<?xml version="1.0" encoding="UTF-8"`) {
		t.Errorf("sitemap.xml missing XML declaration, got:\n%s", body)
	}
	if !strings.Contains(body, `xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"`) {
		t.Errorf("sitemap.xml missing sitemap namespace, got:\n%s", body)
	}
}

func TestSitemapXMLContainsHomeURL(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if !strings.Contains(body, "<loc>https://example.com/</loc>") {
		t.Errorf("sitemap.xml missing home URL entry, got:\n%s", body)
	}
}

func TestSitemapXMLContainsArticleURL(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if !strings.Contains(body, "<loc>https://example.com/computing/my-article/</loc>") {
		t.Errorf("sitemap.xml missing article URL, got:\n%s", body)
	}
}

func TestSitemapXMLContainsLastmod(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	// Article has Updated="2025-06-01" so lastmod should use that value.
	if !strings.Contains(body, "<lastmod>2025-06-01</lastmod>") {
		t.Errorf("sitemap.xml missing lastmod from Updated field, got:\n%s", body)
	}
}

func TestSitemapXMLContainsTagURL(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if !strings.Contains(body, "<loc>https://example.com/tags/systems/</loc>") {
		t.Errorf("sitemap.xml missing tag URL, got:\n%s", body)
	}
}

func TestSitemapXMLDefaultBaseURL(t *testing.T) {
	outputDir := buildSEOSite(t, "") // no env var → default
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if !strings.Contains(body, "https://codst.github.io/codst-atlas") {
		t.Errorf("sitemap.xml should use default base URL, got:\n%s", body)
	}
}

func TestSitemapXMLNoTrailingSlashInBase(t *testing.T) {
	// Even if the env var has a trailing slash, URLs must not be doubled.
	outputDir := buildSEOSite(t, "https://example.com/")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "sitemap.xml"))
	body := string(raw)

	if strings.Contains(body, "example.com//") {
		t.Errorf("sitemap.xml has doubled slashes from trailing-slash env var, got:\n%s", body)
	}
}

// ─── robots.txt tests ─────────────────────────────────────────────────────────

func TestRobotsTxtExists(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	if _, err := os.Stat(filepath.Join(outputDir, "robots.txt")); os.IsNotExist(err) {
		t.Fatal("robots.txt was not generated")
	}
}

func TestRobotsTxtContent(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "robots.txt"))
	body := string(raw)

	if !strings.Contains(body, "User-agent: *") {
		t.Errorf("robots.txt missing 'User-agent: *', got:\n%s", body)
	}
	if !strings.Contains(body, "Allow: /") {
		t.Errorf("robots.txt missing 'Allow: /', got:\n%s", body)
	}
	if !strings.Contains(body, "Sitemap: https://example.com/sitemap.xml") {
		t.Errorf("robots.txt missing Sitemap declaration, got:\n%s", body)
	}
}

func TestRobotsTxtDefaultBaseURL(t *testing.T) {
	outputDir := buildSEOSite(t, "")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "robots.txt"))
	body := string(raw)

	if !strings.Contains(body, "Sitemap: https://codst.github.io/codst-atlas/sitemap.xml") {
		t.Errorf("robots.txt should use default base URL, got:\n%s", body)
	}
}

// ─── BaseURL and BasePath template injection tests ────────────────────────────

func TestBaseURLInjectedIntoTemplates(t *testing.T) {
	outputDir := buildSEOSite(t, "https://example.com")
	raw, _ := os.ReadFile(filepath.Join(outputDir, "computing", "my-article", "index.html"))
	body := string(raw)

	if !strings.Contains(body, "https://example.com/computing/my-article/") {
		t.Errorf("rendered article HTML missing BaseURL-prefixed canonical URL, got:\n%s", body)
	}
	if !strings.Contains(body, `href="/static/style.css"`) {
		t.Errorf("root-hosted site should keep /static/style.css without subpath prefix, got:\n%s", body)
	}
}

func TestSubpathPrefixForGitHubPages(t *testing.T) {
	tempDir := t.TempDir()
	templatesDir := filepath.Join(tempDir, "templates")
	staticDir := filepath.Join(tempDir, "static")
	outputDir := filepath.Join(tempDir, "public")

	os.MkdirAll(templatesDir, 0755)
	os.MkdirAll(staticDir, 0755)

	baseHTML := `<!DOCTYPE html><html><head><link rel="canonical" href="{{ .BaseURL }}{{ .URL }}"><link rel="stylesheet" href="{{ .BasePath }}/static/style.css"></head><body><a href="{{ .BasePath }}/">Home</a>{{ template "content" . }}</body></html>`
	homeHTML := `{{ define "content" }}<h1>Home</h1>{{ end }}`
	articleHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ .HTML }}{{ end }}`
	listHTML := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`
	searchHTML := `{{ define "content" }}<section data-pagefind-src="{{ .BasePath }}/pagefind/pagefind.js"><h1>Search</h1></section>{{ end }}`

	os.WriteFile(filepath.Join(templatesDir, "base.html"), []byte(baseHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "home.html"), []byte(homeHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "article.html"), []byte(articleHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "list.html"), []byte(listHTML), 0644)
	os.WriteFile(filepath.Join(templatesDir, "search.html"), []byte(searchHTML), 0644)

	t.Setenv("ATLAS_BASE_URL", "https://codst.github.io/codst-atlas/")

	pages := seoTestPages()
	pages[1].HTML = `<p>See <a href="/identity/now/">now</a> and <a href="https://example.com">ext</a> and <a href="//cdn.example.com/a.js">proto</a>.</p>`

	if err := Build(pages, templatesDir, staticDir, outputDir); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	articleOut, err := os.ReadFile(filepath.Join(outputDir, "computing", "my-article", "index.html"))
	if err != nil {
		t.Fatalf("failed to read article HTML: %v", err)
	}
	articleBody := string(articleOut)

	checks := []string{
		`<link rel="canonical" href="https://codst.github.io/codst-atlas/computing/my-article/">`,
		`href="/codst-atlas/static/style.css"`,
		`href="/codst-atlas/"`,
		`href="/codst-atlas/identity/now/"`,
		`href="https://example.com"`,
		`href="//cdn.example.com/a.js"`,
	}
	for _, want := range checks {
		if !strings.Contains(articleBody, want) {
			t.Errorf("article HTML missing %q\nGot:\n%s", want, articleBody)
		}
	}

	searchOut, err := os.ReadFile(filepath.Join(outputDir, "search", "index.html"))
	if err != nil {
		t.Fatalf("failed to read search HTML: %v", err)
	}
	if !strings.Contains(string(searchOut), `data-pagefind-src="/codst-atlas/pagefind/pagefind.js"`) {
		t.Errorf("search HTML missing subpath Pagefind data attribute, got:\n%s", string(searchOut))
	}
}
