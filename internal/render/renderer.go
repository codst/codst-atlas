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

func baseURL() string {
	u := strings.TrimRight(os.Getenv("ATLAS_BASE_URL"), "/")
	if u == "" { u = "https://codst.github.io/codst-atlas" }
	return u
}

func basePathFromURL(rawBase string) string {
	parsed, err := url.Parse(rawBase)
	if err != nil { return "" }
	path := strings.TrimRight(parsed.Path, "/")
	if path == "" || path == "/" { return "" }
	return path
}

// normalizePageTags canonicalizes tag slugs in place so article links and archives match.
func normalizePageTags(pages []content.Page) {
	for i := range pages {
		seen := make(map[string]bool)
		tags := make([]string, 0, len(pages[i].Tags))
		for _, tag := range pages[i].Tags {
			var slug strings.Builder
			lastDash := true
			for _, r := range strings.ToLower(strings.TrimSpace(tag)) {
				if unicode.IsLetter(r) || unicode.IsDigit(r) { slug.WriteRune(r); lastDash = false
				} else if !lastDash { slug.WriteByte('-'); lastDash = true }
			}
			normalized := strings.Trim(slug.String(), "-")
			if normalized != "" && !seen[normalized] { seen[normalized] = true; tags = append(tags, normalized) }
		}
		pages[i].Tags = tags
	}
}

var rootRelAttrRe = regexp.MustCompile(`(href|src)="(/[^"]*)"`)

func prefixRootRelativeHTML(raw template.HTML, basePath string) template.HTML {
	if basePath == "" { return raw }
	rewritten := rootRelAttrRe.ReplaceAllStringFunc(string(raw), func(match string) string {
		parts := rootRelAttrRe.FindStringSubmatch(match)
		if len(parts) != 3 { return match }
		attr, target := parts[1], parts[2]
		if strings.HasPrefix(target, "//") || target == basePath || strings.HasPrefix(target, basePath+"/") { return match }
		return fmt.Sprintf(`%s="%s%s"`, attr, basePath, target)
	})
	return template.HTML(rewritten)
}

type sitemapURL struct { Loc string `xml:"loc"`; LastMod string `xml:"lastmod,omitempty"` }
type sitemapURLSet struct { XMLName xml.Name `xml:"urlset"`; NS string `xml:"xmlns,attr"`; URLs []sitemapURL `xml:"url"` }

func generateSitemap(outputDir string, pages []content.Page, tagURLs []string, base string) error {
	urlset := sitemapURLSet{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range pages {
		entry := sitemapURL{Loc: base + p.URL}
		if p.Updated != "" { entry.LastMod = p.Updated } else if p.Created != "" { entry.LastMod = p.Created }
		urlset.URLs = append(urlset.URLs, entry)
	}
	for _, u := range tagURLs { urlset.URLs = append(urlset.URLs, sitemapURL{Loc: base + u}) }
	out, err := os.Create(filepath.Join(outputDir, "sitemap.xml"))
	if err != nil { return fmt.Errorf("failed to create sitemap.xml: %w", err) }
	defer out.Close()
	if _, err := fmt.Fprintf(out, "%s\n", xml.Header); err != nil { return err }
	enc := xml.NewEncoder(out); enc.Indent("", "  ")
	if err := enc.Encode(urlset); err != nil { return fmt.Errorf("failed to encode sitemap.xml: %w", err) }
	return enc.Flush()
}

func generateRobotsTxt(outputDir, base string) error {
	return os.WriteFile(filepath.Join(outputDir, "robots.txt"), []byte(fmt.Sprintf("User-agent: *\nAllow: /\nSitemap: %s/sitemap.xml\n", base)), 0644)
}

func Build(pages []content.Page, templatesDir, staticDir, outputDir string) error {
	if err := os.RemoveAll(outputDir); err != nil { return fmt.Errorf("failed to clean output directory %q: %w", outputDir, err) }
	if err := os.MkdirAll(outputDir, 0755); err != nil { return fmt.Errorf("failed to create output directory %q: %w", outputDir, err) }
	base := baseURL()
	basePath := basePathFromURL(base)
	normalizePageTags(pages)
	pages, sections := ensureSectionIndices(pages)
	for i := range pages {
		pages[i].BaseURL, pages[i].BasePath, pages[i].Sections = base, basePath, sections
		pages[i].HTML = prefixRootRelativeHTML(pages[i].HTML, basePath)
	}

	baseTemplatePath := filepath.Join(templatesDir, "base.html")
	homeTmpl, err := template.ParseFiles(baseTemplatePath, filepath.Join(templatesDir, "home.html"))
	if err != nil { return fmt.Errorf("failed to parse home templates: %w", err) }
	articleTmpl, err := template.ParseFiles(baseTemplatePath, filepath.Join(templatesDir, "article.html"))
	if err != nil { return fmt.Errorf("failed to parse article templates: %w", err) }
	listTmpl, err := template.ParseFiles(baseTemplatePath, filepath.Join(templatesDir, "list.html"))
	if err != nil { return fmt.Errorf("failed to parse list templates: %w", err) }
	searchTmpl, err := template.ParseFiles(baseTemplatePath, filepath.Join(templatesDir, "search.html"))
	if err != nil { return fmt.Errorf("failed to parse search templates: %w", err) }

	for _, page := range pages {
		tmpl := articleTmpl
		if page.URL == "/" { tmpl = homeTmpl } else if page.IsIndex { tmpl = listTmpl }
		if err := renderPage(tmpl, outputDir, page); err != nil { return err }
	}
	tagURLs, err := renderTagArchives(listTmpl, outputDir, pages, base, basePath)
	if err != nil { return fmt.Errorf("failed to render tag archives: %w", err) }
	searchPage := content.Page{Title: "Search CODST ATLAS", Description: "Search the CODST ATLAS archive.", Section: "search", URL: "/search/", OutputPath: filepath.ToSlash(filepath.Join("search", "index.html")), IsIndex: true, BaseURL: base, BasePath: basePath, Sections: sections}
	if err := renderPage(searchTmpl, outputDir, searchPage); err != nil { return err }
	if err := generateSitemap(outputDir, pages, tagURLs, base); err != nil { return fmt.Errorf("failed to generate sitemap.xml: %w", err) }
	if err := generateRobotsTxt(outputDir, base); err != nil { return fmt.Errorf("failed to generate robots.txt: %w", err) }
	if err := copyStaticFiles(staticDir, filepath.Join(outputDir, "static")); err != nil { return fmt.Errorf("failed to copy static assets: %w", err) }
	if err := media.ProcessImages(filepath.Join(staticDir, "images"), filepath.Join(outputDir, "static", "images")); err != nil { return fmt.Errorf("failed to process image assets: %w", err) }
	return nil
}

func ensureSectionIndices(pages []content.Page) ([]content.Page, []content.SectionInfo) {
	sections := content.DiscoverSections(pages)
	existing := make(map[string]bool)
	for i := range pages {
		for _, s := range sections { if strings.EqualFold(pages[i].Section, s.Slug) && pages[i].SectionCode == "" { pages[i].SectionCode = s.Number } }
		if pages[i].IsIndex {
			existing[strings.ToLower(strings.Trim(pages[i].URL, "/"))] = true
			if pages[i].Section != "" { existing[strings.ToLower(pages[i].Section)] = true }
		}
	}
	for _, s := range sections {
		if existing[s.Slug] { continue }
		var articles []content.Page
		for _, p := range pages { if !p.IsIndex && strings.EqualFold(p.Section, s.Slug) { articles = append(articles, p) } }
		content.SortArticlesChronologically(articles)
		pages = append(pages, content.Page{Title: s.Title, Description: s.Description, Section: s.Slug, SectionCode: s.Number, Status: "evergreen", URL: s.URL, OutputPath: filepath.ToSlash(filepath.Join(s.Slug, "index.html")), IsIndex: true, Articles: articles})
	}
	return pages, sections
}

func renderPage(tmpl *template.Template, outputDir string, page content.Page) error {
	destPath := filepath.Join(outputDir, page.OutputPath)
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil { return fmt.Errorf("failed to create directory %q: %w", filepath.Dir(destPath), err) }
	outFile, err := os.Create(destPath)
	if err != nil { return fmt.Errorf("failed to create output file %q: %w", destPath, err) }
	if err := tmpl.ExecuteTemplate(outFile, "base.html", page); err != nil { outFile.Close(); return fmt.Errorf("failed to render template for %q: %w", page.URL, err) }
	return outFile.Close()
}

func renderTagArchives(listTmpl *template.Template, outputDir string, pages []content.Page, base, basePath string) ([]string, error) {
	tagMap := make(map[string][]content.Page)
	for _, p := range pages { for _, tag := range p.Tags { norm := strings.ToLower(strings.TrimSpace(tag)); if norm != "" { tagMap[norm] = append(tagMap[norm], p) } } }
	var tagURLs []string
	for tag, taggedPages := range tagMap {
		sort.Slice(taggedPages, func(i, j int) bool { return strings.ToLower(taggedPages[i].Title) < strings.ToLower(taggedPages[j].Title) })
		u := fmt.Sprintf("/tags/%s/", tag); tagURLs = append(tagURLs, u)
		p := content.Page{Title: fmt.Sprintf("Tag: #%s", tag), Description: fmt.Sprintf("All field notes and archive entries tagged with #%s.", tag), Section: "tags", SectionCode: "TAG", URL: u, OutputPath: filepath.ToSlash(filepath.Join("tags", tag, "index.html")), IsIndex: true, Articles: taggedPages, BaseURL: base, BasePath: basePath}
		if err := renderPage(listTmpl, outputDir, p); err != nil { return nil, err }
	}
	var tagList []content.TagInfo
	for tag, taggedPages := range tagMap { tagList = append(tagList, content.TagInfo{Name: tag, URL: fmt.Sprintf("/tags/%s/", tag), Count: len(taggedPages)}) }
	sort.Slice(tagList, func(i, j int) bool { return tagList[i].Name < tagList[j].Name })
	tagURLs = append(tagURLs, "/tags/")
	master := content.Page{Title: "Topic Index Ledger", Description: "Complete directory of cataloged topics and taxonomy index tags across CODST ATLAS.", Section: "tags", SectionCode: "INDEX", URL: "/tags/", OutputPath: filepath.ToSlash(filepath.Join("tags", "index.html")), IsIndex: true, TagList: tagList, BaseURL: base, BasePath: basePath}
	return tagURLs, renderPage(listTmpl, outputDir, master)
}

func copyStaticFiles(src, dst string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) { return nil }
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil { return err }
		if strings.HasPrefix(d.Name(), ".") { if d.IsDir() { return filepath.SkipDir }; return nil }
		if d.IsDir() && d.Name() == "images" { return filepath.SkipDir }
		rel, err := filepath.Rel(src, path); if err != nil { return err }
		target := filepath.Join(dst, rel)
		if d.IsDir() { return os.MkdirAll(target, 0755) }
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil { return err }
	sourceFile, err := os.Open(src); if err != nil { return err }; defer sourceFile.Close()
	destFile, err := os.Create(dst); if err != nil { return err }; defer destFile.Close()
	_, err = io.Copy(destFile, sourceFile)
	return err
}
