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

// LoadAll walks contentDir, parses Markdown entries, resolves wikilinks, and builds index contents.
func LoadAll(contentDir string) ([]Page, error) {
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

	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	for _, page := range pageList {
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
			log.Printf("[WARN] broken wikilink in %s: [[%s]]", page.OutputPath, target)
			return fmt.Sprintf("<span class=\"broken-link\">[[%s]]</span>", target)
		})
		var htmlBuf bytes.Buffer
		if err := mdParser.Convert([]byte(resolvedMarkdown), &htmlBuf); err != nil {
			return nil, fmt.Errorf("%s: markdown rendering failed: %w", page.OutputPath, err)
		}
		page.HTML = template.HTML(htmlBuf.String())
	}

	for _, page := range pageList {
		sortLinksAlphabetically(page.Backlinks)
		sortLinksAlphabetically(page.OutgoingLinks)
	}
	for _, page := range pageList {
		if !page.IsIndex {
			continue
		}
		for _, other := range pageList {
			if other.IsIndex {
				continue
			}
			if page.URL == "/" || other.Section == page.Section {
				page.Articles = append(page.Articles, *other)
			}
		}
		SortArticlesChronologically(page.Articles)
	}
	result := make([]Page, len(pageList))
	for i, p := range pageList {
		result[i] = *p
	}
	return result, nil
}

// SortArticlesChronologically sorts newest-first, with undated pages last.
func SortArticlesChronologically(articles []Page) {
	sort.Slice(articles, func(i, j int) bool {
		date := func(page Page) string {
			if page.Updated != "" { return page.Updated }
			return page.Created
		}
		leftDate, rightDate := date(articles[i]), date(articles[j])
		if leftDate != rightDate {
			if leftDate == "" { return false }
			if rightDate == "" { return true }
			return leftDate > rightDate
		}
		return strings.ToLower(articles[i].Title) < strings.ToLower(articles[j].Title)
	})
}

// LoadFile reads and compiles one Markdown file without cross-page graph resolution.
func LoadFile(filePath, contentDir string) (Page, error) {
	p, err := parseMarkdownFile(filePath, contentDir)
	if err != nil { return Page{}, err }
	var htmlBuf bytes.Buffer
	mdParser := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	if err := mdParser.Convert([]byte(p.RawMarkdown), &htmlBuf); err != nil {
		return Page{}, fmt.Errorf("markdown rendering failed: %w", err)
	}
	p.HTML = template.HTML(htmlBuf.String())
	return *p, nil
}

func parseMarkdownFile(filePath, contentDir string) (*Page, error) {
	data, err := os.ReadFile(filePath)
	if err != nil { return nil, fmt.Errorf("cannot read file: %w", err) }
	frontmatterRaw, bodyRaw, err := splitFrontmatter(string(data))
	if err != nil { return nil, err }
	var page Page
	if err := yaml.Unmarshal([]byte(frontmatterRaw), &page); err != nil {
		return nil, fmt.Errorf("malformed frontmatter YAML: %w", err)
	}
	page.RawMarkdown = bodyRaw
	// Rel both paths from the same absolute, cleaned root. This works for contentDir
	// passed as either "content" or "./content" and normalizes file walkers' paths.
	root, err := filepath.Abs(filepath.Clean(contentDir))
	if err != nil { return nil, fmt.Errorf("failed to resolve content directory: %w", err) }
	absoluteFile, err := filepath.Abs(filepath.Clean(filePath))
	if err != nil { return nil, fmt.Errorf("failed to resolve Markdown path: %w", err) }
	relPath, err := filepath.Rel(root, absoluteFile)
	if err != nil { return nil, fmt.Errorf("failed to determine relative path for %q: %w", filePath, err) }
	computePaths(&page, relPath)
	page.Section = DeriveSectionSlug(relPath)
	if page.URL == "/" { page.Section = "" }
	return &page, nil
}

func splitFrontmatter(content string) (string, string, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", fmt.Errorf("missing opening frontmatter delimiter '---'")
	}
	closingIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" { closingIdx = i; break }
	}
	if closingIdx == -1 { return "", "", fmt.Errorf("missing closing frontmatter delimiter '---'") }
	return strings.Join(lines[1:closingIdx], "\n"), strings.Join(lines[closingIdx+1:], "\n"), nil
}

func computePaths(page *Page, relPath string) {
	dir := filepath.Dir(relPath)
	base := filepath.Base(relPath)
	nameWithoutExt := strings.TrimSuffix(base, filepath.Ext(base))
	isIndex := nameWithoutExt == "_index" || nameWithoutExt == "index"
	page.IsIndex = isIndex
	if dir == "." || dir == "" {
		if isIndex {
			page.Slug, page.URL, page.OutputPath = "index", "/", "index.html"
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
