package content

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// LoadAll executes a two-pass compilation pipeline:
// Pass 1: Traverses contentDir, parses frontmatter and paths, and indexes pages.
// Pass 2: Resolves bidirectional wikilinks, deduplicates backlinks, and converts Markdown to HTML.
func LoadAll(contentDir string) ([]Page, error) {
	// ==========================================
	// PASS 1: Discovery, Frontmatter & Indexing
	// ==========================================
	var pageList []*Page
	lookup := make(map[string]*Page)

	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}

		p, err := parseMarkdownFile(path, contentDir)
		if err != nil {
			return fmt.Errorf("failed to parse %q: %w", path, err)
		}

		pageList = append(pageList, p)
		addLookupKeys(lookup, p)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk content directory %q: %w", contentDir, err)
	}

	// ==========================================
	// PASS 2: Wikilink Resolution & HTML Render
	// ==========================================
	// Instantiate Goldmark with unsafe HTML enabled so <span class="broken-link"> passes through.
	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))

	for _, page := range pageList {
		// Resolve wikilinks in raw markdown
		resolvedMarkdown := replaceWikilinks(page.RawMarkdown, func(target, alias, rawMatch string) string {
			targetPage := findInLookup(lookup, target)
			if targetPage != nil {
				label := target
				if alias != "" {
					label = alias
				}

				addOutgoingLink(page, targetPage)
				addBacklink(targetPage, page)

				return fmt.Sprintf("[%s](%s)", label, targetPage.URL)
			}

			// Broken link encountered: log warning and render span
			log.Printf("[WARN] broken wikilink in %s: [[%s]]", page.OutputPath, target)
			return fmt.Sprintf("<span class=\"broken-link\">[[%s]]</span>", target)
		})

		// Convert resolved markdown into HTML
		var htmlBuf bytes.Buffer
		if err := mdParser.Convert([]byte(resolvedMarkdown), &htmlBuf); err != nil {
			return nil, fmt.Errorf("%s: markdown rendering failed: %w", page.OutputPath, err)
		}

		page.HTML = template.HTML(htmlBuf.String())
	}

	// Sort backlinks and outgoing links alphabetically across all pages
	for _, page := range pageList {
		sortLinksAlphabetically(page.Backlinks)
		sortLinksAlphabetically(page.OutgoingLinks)
	}

	// Build taxonomy & section hierarchy for index pages
	for _, page := range pageList {
		if !page.IsIndex {
			continue
		}

		if page.URL == "/" {
			// Root index: lists all standalone articles across the entire wiki
			for _, other := range pageList {
				if !other.IsIndex {
					page.Articles = append(page.Articles, *other)
				}
			}
		} else {
			// Section index: lists all articles belonging to this section
			for _, other := range pageList {
				if !other.IsIndex && other.Section == page.Section {
					page.Articles = append(page.Articles, *other)
				}
			}
		}

		// Home lists every entry and section indexes list their own entries,
		// both newest first.
		SortArticlesChronologically(page.Articles)
	}

	// Dereference pointers into the final []Page slice
	result := make([]Page, len(pageList))
	for i, p := range pageList {
		result[i] = *p
	}

	return result, nil
}

// SortArticlesChronologically orders pages newest first using Updated, then
// Created, pushing undated pages to the end; ties break alphabetically by title.
func SortArticlesChronologically(articles []Page) {
	sort.Slice(articles, func(i, j int) bool {
		date := func(page Page) string {
			if page.Updated != "" {
				return page.Updated
			}
			return page.Created
		}
		leftDate, rightDate := date(articles[i]), date(articles[j])
		if leftDate != rightDate {
			if leftDate == "" {
				return false
			}
			if rightDate == "" {
				return true
			}
			return leftDate > rightDate
		}
		return strings.ToLower(articles[i].Title) < strings.ToLower(articles[j].Title)
	})
}

// LoadFile reads and compiles a single Markdown file without cross-page graph resolution.
func LoadFile(filePath, contentDir string) (Page, error) {
	p, err := parseMarkdownFile(filePath, contentDir)
	if err != nil {
		return Page{}, err
	}

	var htmlBuf bytes.Buffer
	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	if err := mdParser.Convert([]byte(p.RawMarkdown), &htmlBuf); err != nil {
		return Page{}, fmt.Errorf("markdown rendering failed: %w", err)
	}
	p.HTML = template.HTML(htmlBuf.String())

	return *p, nil
}

// parseMarkdownFile reads the file, parses frontmatter, and sets initial paths and flags.
func parseMarkdownFile(filePath, contentDir string) (*Page, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %w", err)
	}

	frontmatterRaw, bodyRaw, err := splitFrontmatter(string(data))
	if err != nil {
		return nil, err
	}

	var page Page
	if err := yaml.Unmarshal([]byte(frontmatterRaw), &page); err != nil {
		return nil, fmt.Errorf("malformed frontmatter YAML: %w", err)
	}

	page.RawMarkdown = bodyRaw

	relPath, err := filepath.Rel(contentDir, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to determine relative path for %q: %w", filePath, err)
	}

	computePaths(&page, relPath)
	page.Section = DeriveSectionSlug(relPath)
	if page.URL == "/" {
		page.Section = ""
	}
	return &page, nil
}

// splitFrontmatter separates the YAML frontmatter block from the Markdown body.
func splitFrontmatter(content string) (string, string, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", fmt.Errorf("missing opening frontmatter delimiter '---'")
	}

	closingIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closingIdx = i
			break
		}
	}

	if closingIdx == -1 {
		return "", "", fmt.Errorf("missing closing frontmatter delimiter '---'")
	}

	frontmatter := strings.Join(lines[1:closingIdx], "\n")
	body := strings.Join(lines[closingIdx+1:], "\n")

	return frontmatter, body, nil
}

// computePaths derives canonical URL, static OutputPath, Slug, and IsIndex.
func computePaths(page *Page, relPath string) {
	dir := filepath.Dir(relPath)
	base := filepath.Base(relPath)
	nameWithoutExt := strings.TrimSuffix(base, filepath.Ext(base))

	isIndex := (nameWithoutExt == "_index" || nameWithoutExt == "index")
	page.IsIndex = isIndex

	if dir == "." || dir == "" {
		if isIndex {
			page.Slug = "index"
			page.URL = "/"
			page.OutputPath = "index.html"
		} else {
			page.Slug = nameWithoutExt
			page.URL = "/" + nameWithoutExt + "/"
			page.OutputPath = filepath.ToSlash(filepath.Join(nameWithoutExt, "index.html"))
		}
		return
	}

	dirSlash := filepath.ToSlash(dir)
	if isIndex {
		page.Slug = filepath.Base(dir)
		page.URL = "/" + dirSlash + "/"
		page.OutputPath = filepath.ToSlash(filepath.Join(dirSlash, "index.html"))
	} else {
		page.Slug = nameWithoutExt
		page.URL = "/" + dirSlash + "/" + nameWithoutExt + "/"
		page.OutputPath = filepath.ToSlash(filepath.Join(dirSlash, nameWithoutExt, "index.html"))
	}
}
