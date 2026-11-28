package render

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/codst/codst-atlas/internal/content"
	"github.com/codst/codst-atlas/internal/media"
)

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

	// Step 2: Ensure default section index pages exist so primary navigation never 404s.
	pages = ensureSectionIndices(pages)

	// Step 3: Parse templates for home, article, and list layouts.
	baseTemplatePath := filepath.Join(templatesDir, "base.html")
	homeTemplatePath := filepath.Join(templatesDir, "home.html")
	articleTemplatePath := filepath.Join(templatesDir, "article.html")
	listTemplatePath := filepath.Join(templatesDir, "list.html")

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

	// Step 4: Render all pages routing / to home.html, section indexes to list.html, and articles to article.html.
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

	// Step 5: Render tag taxonomy archives.
	if err := renderTagArchives(listTmpl, outputDir, pages); err != nil {
		return fmt.Errorf("failed to render tag archives: %w", err)
	}

	// Step 6: Copy non-image static assets to outputDir/static.
	destStaticDir := filepath.Join(outputDir, "static")
	if err := copyStaticFiles(staticDir, destStaticDir); err != nil {
		return fmt.Errorf("failed to copy static assets: %w", err)
	}

	// Step 7: Process, resize, and apply Risograph halftoning to all image assets.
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
func renderTagArchives(listTmpl *template.Template, outputDir string, pages []content.Page) error {
	tagMap := make(map[string][]content.Page)

	for _, p := range pages {
		for _, tag := range p.Tags {
			normTag := strings.ToLower(strings.TrimSpace(tag))
			if normTag != "" {
				tagMap[normTag] = append(tagMap[normTag], p)
			}
		}
	}

	// 1. Render individual /tags/<tag>/index.html pages
	for tag, taggedPages := range tagMap {
		sort.Slice(taggedPages, func(i, j int) bool {
			return strings.ToLower(taggedPages[i].Title) < strings.ToLower(taggedPages[j].Title)
		})

		tagPage := content.Page{
			Title:       fmt.Sprintf("Tag: #%s", tag),
			Description: fmt.Sprintf("All field notes and archive entries tagged with #%s.", tag),
			Section:     "tags",
			SectionCode: "TAG",
			URL:         fmt.Sprintf("/tags/%s/", tag),
			OutputPath:  filepath.ToSlash(filepath.Join("tags", tag, "index.html")),
			IsIndex:     true,
			Articles:    taggedPages,
		}

		if err := renderPage(listTmpl, outputDir, tagPage); err != nil {
			return err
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

	masterTagsPage := content.Page{
		Title:       "Topic Index Ledger",
		Description: "Complete directory of cataloged topics and taxonomy index tags across CODST ATLAS.",
		Section:     "tags",
		SectionCode: "INDEX",
		URL:         "/tags/",
		OutputPath:  filepath.ToSlash(filepath.Join("tags", "index.html")),
		IsIndex:     true,
		TagList:     tagList,
	}

	return renderPage(listTmpl, outputDir, masterTagsPage)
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
