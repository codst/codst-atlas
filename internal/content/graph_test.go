package content

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

func TestWikilinkResolutionAndAliases(t *testing.T) {
	pageA := &Page{
		Title:       "Page A",
		Slug:        "page-a",
		URL:         "/computing/page-a/",
		OutputPath:  "computing/page-a/index.html",
		Section:     "computing",
		RawMarkdown: "Reference to [[Page B]] and with alias [[Page B|Custom Alias B]].",
	}

	pageB := &Page{
		Title:       "Page B",
		Slug:        "page-b",
		URL:         "/computing/page-b/",
		OutputPath:  "computing/page-b/index.html",
		Section:     "computing",
		RawMarkdown: "Welcome to Page B.",
	}

	lookup := make(map[string]*Page)
	addLookupKeys(lookup, pageA)
	addLookupKeys(lookup, pageB)

	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))

	resolved := replaceWikilinks(pageA.RawMarkdown, func(target, alias, rawMatch string) string {
		targetPage := findInLookup(lookup, target)
		if targetPage != nil {
			label := target
			if alias != "" {
				label = alias
			}
			addOutgoingLink(pageA, targetPage)
			addBacklink(targetPage, pageA)
			return "[" + label + "](" + targetPage.URL + ")"
		}
		return "<span class=\"broken-link\">[[" + target + "]]</span>"
	})

	var buf bytes.Buffer
	if err := mdParser.Convert([]byte(resolved), &buf); err != nil {
		t.Fatalf("goldmark convert failed: %v", err)
	}
	pageA.HTML = template.HTML(buf.String())

	// Verify links in rendered HTML
	if !strings.Contains(string(pageA.HTML), `<a href="/computing/page-b/">Page B</a>`) {
		t.Errorf("expected standard wikilink, got: %s", pageA.HTML)
	}
	if !strings.Contains(string(pageA.HTML), `<a href="/computing/page-b/">Custom Alias B</a>`) {
		t.Errorf("expected aliased wikilink, got: %s", pageA.HTML)
	}

	// Verify OutgoingLinks on pageA (deduplicated)
	if len(pageA.OutgoingLinks) != 1 {
		t.Fatalf("expected 1 outgoing link, got %d", len(pageA.OutgoingLinks))
	}
	if pageA.OutgoingLinks[0].URL != "/computing/page-b/" {
		t.Errorf("unexpected outgoing link URL: %s", pageA.OutgoingLinks[0].URL)
	}

	// Verify Backlinks on pageB
	if len(pageB.Backlinks) != 1 {
		t.Fatalf("expected 1 backlink on Page B, got %d", len(pageB.Backlinks))
	}
	if pageB.Backlinks[0].Title != "Page A" || pageB.Backlinks[0].URL != "/computing/page-a/" {
		t.Errorf("unexpected backlink on Page B: %+v", pageB.Backlinks[0])
	}
}

func TestBacklinkDeduplication(t *testing.T) {
	pageA := &Page{
		Title: "Page A",
		URL:   "/page-a/",
	}
	pageB := &Page{
		Title: "Page B",
		URL:   "/page-b/",
	}

	// Link from A to B multiple times
	addBacklink(pageB, pageA)
	addBacklink(pageB, pageA)
	addBacklink(pageB, pageA)

	if len(pageB.Backlinks) != 1 {
		t.Fatalf("expected exactly 1 backlink after duplicates, got %d", len(pageB.Backlinks))
	}
}

func TestCodeBlockIgnoring(t *testing.T) {
	raw := `Here is normal text with [[Real Link]].

` + "```go" + `
// This [[Code Link]] should NOT be converted
fmt.Println("[[Also Not Link]]")
` + "```" + `

And an inline code snippet ` + "`[[Inline Not Link]]`" + ` should also be preserved.`

	pageReal := &Page{
		Title: "Real Link",
		Slug:  "real-link",
		URL:   "/real-link/",
	}

	lookup := make(map[string]*Page)
	addLookupKeys(lookup, pageReal)

	resolved := replaceWikilinks(raw, func(target, alias, rawMatch string) string {
		targetPage := findInLookup(lookup, target)
		if targetPage != nil {
			return "[" + target + "](" + targetPage.URL + ")"
		}
		return "<span class=\"broken-link\">[[" + target + "]]</span>"
	})

	if !strings.Contains(resolved, "[Real Link](/real-link/)") {
		t.Errorf("expected Real Link to be converted: %s", resolved)
	}

	// Code block wikilinks should remain untouched
	if !strings.Contains(resolved, "[[Code Link]]") {
		t.Errorf("expected [[Code Link]] inside fence to remain untouched: %s", resolved)
	}
	if !strings.Contains(resolved, "[[Also Not Link]]") {
		t.Errorf("expected [[Also Not Link]] inside fence to remain untouched: %s", resolved)
	}

	// Inline code snippet should remain untouched
	if !strings.Contains(resolved, "`[[Inline Not Link]]`") {
		t.Errorf("expected `[[Inline Not Link]]` to remain untouched: %s", resolved)
	}
}

func TestBrokenLinkHandling(t *testing.T) {
	raw := "This mentions [[NonExistent Note]] which does not exist."

	lookup := make(map[string]*Page) // empty lookup

	resolved := replaceWikilinks(raw, func(target, alias, rawMatch string) string {
		targetPage := findInLookup(lookup, target)
		if targetPage != nil {
			return "[" + target + "](" + targetPage.URL + ")"
		}
		return "<span class=\"broken-link\">[[" + target + "]]</span>"
	})

	expected := `This mentions <span class="broken-link">[[NonExistent Note]]</span> which does not exist.`
	if resolved != expected {
		t.Errorf("broken link replacement mismatch: got %q, want %q", resolved, expected)
	}

	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	var buf bytes.Buffer
	if err := mdParser.Convert([]byte(resolved), &buf); err != nil {
		t.Fatalf("goldmark failed to convert broken link markup: %v", err)
	}

	if !strings.Contains(buf.String(), `<span class="broken-link">[[NonExistent Note]]</span>`) {
		t.Errorf("expected safe broken-link span in HTML output, got: %s", buf.String())
	}
}

func TestLoadAllEndToEndWithGraph(t *testing.T) {
	tempDir := t.TempDir()

	doc1 := `---
title: "Article One"
section: "computing"
tags: ["go", "architecture"]
status: "seed"
created: 2026-11-28
updated: 2026-11-28
---
Article One links to [[Article Two]] and [[Missing Article]].`

	doc2 := `---
title: "Article Two"
section: "computing"
tags: ["go"]
status: "evergreen"
created: 2026-11-28
updated: 2026-11-28
---
Article Two links back to [[Article One|The First Article]].`

	indexDoc := `---
title: "Computing Index"
section: "computing"
tags: ["index"]
status: "evergreen"
created: 2026-11-28
updated: 2026-11-28
---
Welcome to computing.`

	os.MkdirAll(filepath.Join(tempDir, "computing"), 0755)
	os.WriteFile(filepath.Join(tempDir, "computing", "one.md"), []byte(doc1), 0644)
	os.WriteFile(filepath.Join(tempDir, "computing", "two.md"), []byte(doc2), 0644)
	os.WriteFile(filepath.Join(tempDir, "computing", "_index.md"), []byte(indexDoc), 0644)

	pages, err := LoadAll(tempDir)
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	var p1, p2, idx *Page
	for i := range pages {
		switch pages[i].Title {
		case "Article One":
			p1 = &pages[i]
		case "Article Two":
			p2 = &pages[i]
		case "Computing Index":
			idx = &pages[i]
		}
	}

	if p1 == nil || p2 == nil || idx == nil {
		t.Fatalf("missing expected pages from LoadAll")
	}

	// Verify bidirectional links
	if len(p1.OutgoingLinks) != 1 || p1.OutgoingLinks[0].Title != "Article Two" {
		t.Errorf("p1 outgoing link mismatch: %+v", p1.OutgoingLinks)
	}
	if len(p2.Backlinks) != 1 || p2.Backlinks[0].Title != "Article One" {
		t.Errorf("p2 backlink mismatch: %+v", p2.Backlinks)
	}

	if len(p2.OutgoingLinks) != 1 || p2.OutgoingLinks[0].Title != "Article One" {
		t.Errorf("p2 outgoing link mismatch: %+v", p2.OutgoingLinks)
	}
	if len(p1.Backlinks) != 1 || p1.Backlinks[0].Title != "Article Two" {
		t.Errorf("p1 backlink mismatch: %+v", p1.Backlinks)
	}

	// Verify broken link markup on p1
	if !strings.Contains(string(p1.HTML), `<span class="broken-link">[[Missing Article]]</span>`) {
		t.Errorf("expected broken link span on p1, got: %s", p1.HTML)
	}

	// Verify section index aggregated articles
	if len(idx.Articles) != 2 {
		t.Errorf("expected 2 articles in Computing Index, got %d", len(idx.Articles))
	}
}
