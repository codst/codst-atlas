package render

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/codst/codst-atlas/internal/content"
	"github.com/codst/codst-atlas/internal/media"
)

// baseURL returns the canonical site root from the ATLAS_BASE_URL env var,
// trimmed of trailing slashes, defaulting to https://codst.github.io/codst-atlas.
func baseURL() string {
	u := strings.TrimRight(os.Getenv("ATLAS_BASE_URL"), "/")
	if u == "" {
		u = "https://codst.github.io/codst-atlas"
	}
	return u
}

// basePathFromURL extracts the normalized subpath prefix (e.g. "/codst-atlas")
// from the canonical base URL, returning "" when hosted at a domain root.
func basePathFromURL(rawBase string) string {
	parsed, err := url.Parse(rawBase)
	if err != nil {
		return ""
	}
	path := strings.TrimRight(parsed.Path, "/")
	if path == "" || path == "/" {
		return ""
	}
	return path
}

// normalizePageTags canonicalizes tag slugs in place so article links and
// generated tag archive paths use the same value. Duplicate tags are removed.
func normalizePageTags(pages []content.Page) {
	for i := range pages {
		seen := make(map[string]bool)
		tags := make([]string, 0, len(pages[i].Tags))
		for _, tag := range pages[i].Tags {
			var slug strings.Builder
			lastDash := true
			for _, r := range strings.ToLower(strings.TrimSpace(tag)) {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					slug.WriteRune(r)
					lastDash = false
				} else if !lastDash {
					slug.WriteByte('-')
					lastDash = true
				}
			}
			normalized := strings.Trim(slug.String(), "-")
			if normalized != "" && !seen[normalized] {
				seen[normalized] = true
				tags = append(tags, normalized)
			}
		}
		pages[i].Tags = tags
	}
}

var rootRelAttrRe = regexp.MustCompile(`(href|src)="(/[^"]*)"`)

// prefixRootRelativeHTML prepends basePath to root-relative href="/..." and src="/..."
// attributes inside rendered Markdown HTML while leaving external and protocol-relative URLs intact.
func prefixRootRelativeHTML(raw template.HTML, basePath string) template.HTML {
	if basePath == "" {
		return raw
	}
	rewritten := rootRelAttrRe.ReplaceAllStringFunc(string(raw), func(match string) string {
		parts := rootRelAttrRe.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		attr, target := parts[1], parts[2]
		if strings.HasPrefix(target, "//") {
			return match
		}
		if target == basePath || strings.HasPrefix(target, basePath+"/") {
			return match
		}
		return fmt.Sprintf(`%s="%s%s"`, attr, basePath, target)
	})
	return template.HTML(rewritten)
}

// sitemapURL is a single <url> entry inside sitemap.xml.
type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// sitemapURLSet is the root element of sitemap.xml.
type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	NS      string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// generateSitemap writes public/sitemap.xml with entries for every page and tag archive.
func generateSitemap(outputDir string, pages []content.Page, tagURLs []string, base string) error {
	urlset := sitemapURLSet{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}

	for _, p := range pages {
		entry := sitemapURL{Loc: base + p.URL}
		if p.Updated != "" {
			entry.LastMod = p.Updated
		} else if p.Created != "" {
			entry.LastMod = p.Created
		}
		urlset.URLs = append(urlset.URLs, entry)
	}

	for _, u := range tagURLs {
		urlset.URLs = append(urlset.URLs, sitemapURL{Loc: base + u})
	}

	out, err := os.Create(filepath.Join(outputDir, "sitemap.xml"))
	if err != nil {
		return fmt.Errorf("failed to create sitemap.xml: %w", err)
	}
	defer out.Close()

	if _, err := fmt.Fprintf(out, "%s\n", xml.Header); err != nil {
		return err
	}

	enc := xml.NewEncoder(out)
	enc.Indent("", "  ")
	if err := enc.Encode(urlset); err != nil {
		return fmt.Errorf("failed to encode sitemap.xml: %w", err)
	}
	return enc.Flush()
}

// generateRobotsTxt writes public/robots.txt.
func generateRobotsTxt(outputDir, base string) error {
	content := fmt.Sprintf("User-agent: *\nAllow: /\nSitemap: %s/sitemap.xml\n", base)
	return os.WriteFile(filepath.Join(outputDir, "robots.txt"), []byte(content), 0644)
}

type defaultSection struct {
	code        string
	slug        string
	title       string
	description string
}

var defaultSections = []defaultSection{
	{code: "I", slug: "identity", title: "Identity", description: "Personal tenets, philosophical principles, creative setup, and field logbook of Codst."},
	{code: "II", slug: "works", title: "CODST WORKS", description: "Production engineering, physical computing systems, and companion laboratory projects."},
	{code: "III", slug: "computing", title: "Computing", description: "Distributed networks, protocol design, systems architecture, and technical monographs."},
	{code: "IV", slug: "creative", title: "Creative", description: "Auditory explorations, synthesizer patches, typography essays, and aesthetic investigations."},
	{code: "V", slug: "library", title: "Library", description: "Curated bibliography, literary margin notes, critique, and research reading indexes."},
}

// Build renders all content pages, home desk view, default section indices, and tag taxonomy archives
// into static HTML files inside outputDir, copies static assets, and processes media.
func Build(pages []content.Page, templatesDir, staticDir, outputDir string) error {
	// Step 1: Clean and recreate output directory.
	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("failed to clean output directory %q: %w", outputDir, err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory %q: %w", outputDir, err)
	}

	// Step 2: Resolve canonical base URL and subpath prefix, normalize tags,
	// and ensure default section index pages exist.
	base := baseURL()
	basePath := basePathFromURL(base)
	normalizePageTags(pages)
	pages = ensureSectionIndices(pages)

	// Step 3: Inject BaseURL/BasePath and rewrite root-relative HTML links for subpath hosting.
	for i := range pages {
		pages[i].BaseURL = base
		pages[i].BasePath = basePath
		pages[i].HTML = prefixRootRelativeHTML(pages[i].HTML, basePath)
	}

	// Step 4: Parse templates for home, article, list, and search layouts.
	baseTemplatePath := filepath.Join(templatesDir, "base.html")
	homeTemplatePath := filepath.Join(templatesDir, "home.html")
	articleTemplatePath := filepath.Join(templatesDir, "article.html")
	listTemplatePath := filepath.Join(templatesDir, "list.html")
	searchTemplatePath := filepath.Join(templatesDir, "search.html")

	homeTmpl, err := template.ParseFiles(baseTemplatePath, homeTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to parse home templates: %w", err)
	}

	articleTmpl, err := template.ParseFiles(baseTemplatePath, articleTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to parse article templates: %w", err)
	}

	listTmpl, err := template.ParseFiles(baseTemplatePath, listTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to parse list templates: %w", err)
	}

	searchTmpl, err := template.ParseFiles(baseTemplatePath, searchTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to parse search templates: %w", err)
	}

	// Step 5: Render all pages routing / to home.html, section indexes to list.html, and articles to article.html.
	for _, page := range pages {
		var tmpl *template.Template
		if page.URL == "/" {
			tmpl = homeTmpl
		} else if page.IsIndex {
			tmpl = listTmpl
		} else {
			tmpl = articleTmpl
		}

		if err := renderPage(tmpl, outputDir, page); err != nil {
			return err
		}
	}

	// Step 6: Render tag taxonomy archives and collect tag URLs for sitemap.
	tagURLs, err := renderTagArchives(listTmpl, outputDir, pages, base, basePath)
	if err != nil {
		return fmt.Errorf("failed to render tag archives: %w", err)
	}

	searchPage := content.Page{
		Title:       "Search CODST ATLAS",
		Description: "Search the CODST ATLAS archive.",
		Section:     "search",
		URL:         "/search/",
		OutputPath:  filepath.ToSlash(filepath.Join("search", "index.html")),
		IsIndex:     true,
		BaseURL:     base,
		BasePath:    basePath,
	}
	if err := renderPage(searchTmpl, outputDir, searchPage); err != nil {
		return err
	}

	// Step 7: Generate sitemap.xml and robots.txt from content pages only.
	if err := generateSitemap(outputDir, pages, tagURLs, base); err != nil {
		return fmt.Errorf("failed to generate sitemap.xml: %w", err)
	}
	if err := generateRobotsTxt(outputDir, base); err != nil {
		return fmt.Errorf("failed to generate robots.txt: %w", err)
	}

	// Step 8: Copy non-image static assets to outputDir/static.
	destStaticDir := filepath.Join(outputDir, "static")
	if err := copyStaticFiles(staticDir, destStaticDir); err != nil {
		return fmt.Errorf("failed to copy static assets: %w", err)
	}

	// Step 9: Process, resize, and apply Risograph halftoning to all image assets.
	srcImagesDir := filepath.Join(staticDir, "images")
	dstImagesDir := filepath.Join(outputDir, "static", "images")
	if err := media.ProcessImages(srcImagesDir, dstImagesDir); err != nil {
		return fmt.Errorf("failed to process image assets: %w", err)
	}

	return nil
}

// ensureSectionIndices assigns section codes and synthesizes missing section index pages.
func ensureSectionIndices(pages []content.Page) []content.Page {
	existingSectionIndices := make(map[string]bool)

	// Map section codes to existing pages and track existing section indexes
	for i := range pages {
		for _, s := range defaultSections {
			if strings.EqualFold(pages[i].Section, s.slug) {
				if pages[i].SectionCode == "" {
					pages[i].SectionCode = s.code
				}
			}
		}

		if pages[i].IsIndex {
			cleanURL := strings.ToLower(strings.Trim(pages[i].URL, "/"))
			existingSectionIndices[cleanURL] = true
			if pages[i].Section != "" {
				existingSectionIndices[strings.ToLower(pages[i].Section)] = true
			}
		}
	}

	// Synthesize any missing section index pages
	for _, s := range defaultSections {
		if !existingSectionIndices[s.slug] {
			var sectionArticles []content.Page
			for _, p := range pages {
				if !p.IsIndex && strings.EqualFold(p.Section, s.slug) {
					sectionArticles = append(sectionArticles, p)
				}
			}

			sort.Slice(sectionArticles, func(i, j int) bool {
				return strings.ToLower(sectionArticles[i].Title) < strings.ToLower(sectionArticles[j].Title)
			})

			secPage := content.Page{
				Title:       s.title,
				Description: s.description,
				Section:     s.slug,
				SectionCode: s.code,
				Status:      "evergreen",
				URL:         fmt.Sprintf("/%s/", s.slug),
				OutputPath:  filepath.ToSlash(filepath.Join(s.slug, "index.html")),
				IsIndex:     true,
				Articles:    sectionArticles,
			}

			pages = append(pages, secPage)
		}
	}

	return pages
}

// renderPage writes a single Page struct through the given template to disk.
func renderPage(tmpl *template.Template, outputDir string, page content.Page) error {
	destPath := filepath.Join(outputDir, page.OutputPath)
	destDir := filepath.Dir(destPath)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %q: %w", destDir, err)
	}

	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %q: %w", destPath, err)
	}

	if err := tmpl.ExecuteTemplate(outFile, "base.html", page); err != nil {
		outFile.Close()
		return fmt.Errorf("failed to render template for %q: %w", page.URL, err)
	}

	return outFile.Close()
}

// renderTagArchives builds /tags/<tag>/index.html and /tags/index.html.
// It returns the list of tag page URLs for sitemap generation.
func renderTagArchives(listTmpl *template.Template, outputDir string, pages []content.Page, base, basePath string) ([]string, error) {
	tagMap := make(map[string][]content.Page)

	for _, p := range pages {
		for _, tag := range p.Tags {
			normTag := strings.ToLower(strings.TrimSpace(tag))
			if normTag != "" {
				tagMap[normTag] = append(tagMap[normTag], p)
			}
		}
	}

	var tagURLs []string

	// 1. Render individual /tags/<tag>/index.html pages
	for tag, taggedPages := range tagMap {
		sort.Slice(taggedPages, func(i, j int) bool {
			return strings.ToLower(taggedPages[i].Title) < strings.ToLower(taggedPages[j].Title)
		})

		tagURL := fmt.Sprintf("/tags/%s/", tag)
		tagURLs = append(tagURLs, tagURL)

		tagPage := content.Page{
			Title:       fmt.Sprintf("Tag: #%s", tag),
			Description: fmt.Sprintf("All field notes and archive entries tagged with #%s.", tag),
			Section:     "tags",
			SectionCode: "TAG",
			URL:         tagURL,
			OutputPath:  filepath.ToSlash(filepath.Join("tags", tag, "index.html")),
			IsIndex:     true,
			Articles:    taggedPages,
			BaseURL:     base,
			BasePath:   basePath,
		}

		if err := renderPage(listTmpl, outputDir, tagPage); err != nil {
			return nil, err
		}
	}

	// 2. Render master /tags/index.html tag directory
	var tagList []content.TagInfo
	for tag, taggedPages := range tagMap {
		tagList = append(tagList, content.TagInfo{
			Name:  tag,
			URL:   fmt.Sprintf("/tags/%s/", tag),
			Count: len(taggedPages),
		})
	}

	sort.Slice(tagList, func(i, j int) bool {
		return tagList[i].Name < tagList[j].Name
	})

	masterTagsURL := "/tags/"
	tagURLs = append(tagURLs, masterTagsURL)

	masterTagsPage := content.Page{
		Title:       "Topic Index Ledger",
		Description: "Complete directory of cataloged topics and taxonomy index tags across CODST ATLAS.",
		Section:     "tags",
		SectionCode: "INDEX",
		URL:         masterTagsURL,
		OutputPath:  filepath.ToSlash(filepath.Join("tags", "index.html")),
		IsIndex:     true,
		TagList:     tagList,
		BaseURL:     base,
		BasePath:    basePath,
	}

	return tagURLs, renderPage(listTmpl, outputDir, masterTagsPage)
}

// copyStaticFiles recursively copies non-image files from src to dst, skipping hidden files.
func copyStaticFiles(src, dst string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return nil
	}

	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden files/directories (e.g. .gitkeep, .DS_Store)
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip the images/ folder since ProcessImages manages image optimization directly
		if d.IsDir() && d.Name() == "images" {
			return filepath.SkipDir
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dst, relPath)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		return copyFile(path, targetPath)
	})
}

// copyFile copies a single file from src to dst.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	return nil
}
