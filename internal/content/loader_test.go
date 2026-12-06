package content

import (
	"strings"
	"testing"
)

func TestComputePaths(t *testing.T) {
	tests := []struct {
		name           string
		relPath        string
		expectedURL    string
		expectedOutput string
		expectedSlug   string
	}{
		{
			name:           "Root Index",
			relPath:        "_index.md",
			expectedURL:    "/",
			expectedOutput: "index.html",
			expectedSlug:   "index",
		},
		{
			name:           "Section Index",
			relPath:        "computing/_index.md",
			expectedURL:    "/computing/",
			expectedOutput: "computing/index.html",
			expectedSlug:   "computing",
		},
		{
			name:           "Article in Section",
			relPath:        "computing/tcp-handshake.md",
			expectedURL:    "/computing/tcp-handshake/",
			expectedOutput: "computing/tcp-handshake/index.html",
			expectedSlug:   "tcp-handshake",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p Page
			computePaths(&p, tt.relPath)

			if p.URL != tt.expectedURL {
				t.Errorf("URL mismatch for %s: got %q, want %q", tt.relPath, p.URL, tt.expectedURL)
			}
			if p.OutputPath != tt.expectedOutput {
				t.Errorf("OutputPath mismatch for %s: got %q, want %q", tt.relPath, p.OutputPath, tt.expectedOutput)
			}
			if p.Slug != tt.expectedSlug {
				t.Errorf("Slug mismatch for %s: got %q, want %q", tt.relPath, p.Slug, tt.expectedSlug)
			}
		})
	}
}

func TestSplitFrontmatterMissing(t *testing.T) {
	_, _, err := splitFrontmatter("no frontmatter here")
	if err == nil || !strings.Contains(err.Error(), "missing opening frontmatter delimiter") {
		t.Fatalf("expected missing opening delimiter error, got %v", err)
	}

	_, _, err = splitFrontmatter("---\ntitle: test\n")
	if err == nil || !strings.Contains(err.Error(), "missing closing frontmatter delimiter") {
		t.Fatalf("expected missing closing delimiter error, got %v", err)
	}
}

func TestLoadAllRoot(t *testing.T) {
	pages, err := LoadAll("../../content")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	if len(pages) == 0 {
		t.Fatal("expected at least 1 page in content directory, got 0")
	}

	var rootPage *Page
	for i := range pages {
		if pages[i].URL == "/" {
			rootPage = &pages[i]
			break
		}
	}
	if rootPage == nil {
		t.Fatal("expected root index page with URL '/'")
	}

	if rootPage.Title != "CODST ATLAS" {
		t.Errorf("unexpected title: %q", rootPage.Title)
	}
	if rootPage.OutputPath != "index.html" {
		t.Errorf("unexpected OutputPath: %q", rootPage.OutputPath)
	}
	if !strings.Contains(string(rootPage.HTML), "<p>") {
		t.Errorf("expected HTML content wrapped in <p>, got: %s", rootPage.HTML)
	}
}

func TestSortArticlesChronologically(t *testing.T) {
	articles := []Page{
		{Title: "Created", Created: "2025-01-01"},
		{Title: "Updated", Created: "2024-01-01", Updated: "2026-03-01"},
		{Title: "Undated"},
		{Title: "Later created", Created: "2025-02-01"},
	}

	sortArticlesChronologically(articles)

	want := []string{"Updated", "Later created", "Created", "Undated"}
	for i, title := range want {
		if articles[i].Title != title {
			t.Errorf("article %d = %q, want %q", i, articles[i].Title, title)
		}
	}
}
