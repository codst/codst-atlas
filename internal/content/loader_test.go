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

	SortArticlesChronologically(articles)

	want := []string{"Updated", "Later created", "Created", "Undated"}
	for i, title := range want {
		if articles[i].Title != title {
			t.Errorf("article %d = %q, want %q", i, articles[i].Title, title)
		}
	}
}

func TestDeriveSectionSlug(t *testing.T) {
	tests := []struct {
		name    string
		relPath string
		want    string
	}{
		{name: "Root file defaults to general", relPath: "my-note.md", want: "general"},
		{name: "Root index defaults to general", relPath: "_index.md", want: "general"},
		{name: "Top-level folder", relPath: "computing/my-note.md", want: "computing"},
		{name: "Nested folder uses top-level folder", relPath: "computing/subtopic/my-note.md", want: "computing"},
		{name: "Folder name is slugified", relPath: "CODST_Works/note.md", want: "codst-works"},
		{name: "Section index file", relPath: "systems/_index.md", want: "systems"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeriveSectionSlug(tt.relPath); got != tt.want {
				t.Errorf("DeriveSectionSlug(%q) = %q, want %q", tt.relPath, got, tt.want)
			}
		})
	}
}

func TestLoadAllAssignsSectionsFromFolders(t *testing.T) {
	pages, err := LoadAll("../../content")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	sections := make(map[string]bool)
	for _, p := range pages {
		if p.URL == "/" {
			if p.Section != "" {
				t.Errorf("root index should have an empty section, got %q", p.Section)
			}
			continue
		}
		if p.Section == "" {
			t.Errorf("page %q has an empty section", p.URL)
		}
		sections[p.Section] = true
	}

	for _, want := range []string{"computing", "creative", "identity", "library", "works"} {
		if !sections[want] {
			t.Errorf("expected section %q to be discovered from content folders", want)
		}
	}
}

func TestDiscoverSections(t *testing.T) {
	pages := []Page{
		{Title: "A", Section: "systems"},
		{Title: "B", Section: "computing"},
		{Title: "C", Section: "computing"},
		{Title: "Root", Section: "", IsIndex: true},
		{Title: "Index", Section: "computing", IsIndex: true},
	}

	got := DiscoverSections(pages)
	if len(got) != 2 {
		t.Fatalf("expected 2 sections, got %d: %+v", len(got), got)
	}

	if got[0].Slug != "computing" || got[1].Slug != "systems" {
		t.Errorf("sections not sorted alphabetically: %q, %q", got[0].Slug, got[1].Slug)
	}
	if got[0].Count != 2 || got[1].Count != 1 {
		t.Errorf("unexpected counts: %d, %d", got[0].Count, got[1].Count)
	}
	if got[0].Number != "01" || got[1].Number != "02" {
		t.Errorf("unexpected section numbers: %q, %q", got[0].Number, got[1].Number)
	}
	if got[0].URL != "/computing/" || got[1].URL != "/systems/" {
		t.Errorf("unexpected section URLs: %q, %q", got[0].URL, got[1].URL)
	}
	if got[0].Title != "Computing" {
		t.Errorf("unexpected section title: %q", got[0].Title)
	}
}
