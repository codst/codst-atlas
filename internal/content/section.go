package content

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// DefaultSectionSlug is the section assigned to Markdown files that sit
// directly in the root of content/ rather than inside a subfolder.
const DefaultSectionSlug = "general"

// SlugifySection normalizes a folder name into a lowercase URL slug,
// collapsing separators into single hyphens and trimming the edges.
func SlugifySection(name string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// SectionTitle formats a section slug into a display title,
// e.g. "codst-works" becomes "Codst Works".
func SectionTitle(slug string) string {
	words := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	var b strings.Builder
	for i, word := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		runes := []rune(word)
		b.WriteRune(unicode.ToUpper(runes[0]))
		b.WriteString(string(runes[1:]))
	}
	return b.String()
}

// DeriveSectionSlug determines a page's section from its path relative to
// content/: the top-level folder name, slugified. Files in the root of
// content/ fall back to DefaultSectionSlug.
func DeriveSectionSlug(relPath string) string {
	dir := filepath.Dir(filepath.ToSlash(relPath))
	if dir == "." || dir == "" {
		return DefaultSectionSlug
	}
	topLevel := strings.SplitN(dir, "/", 2)[0]
	slug := SlugifySection(topLevel)
	if slug == "" {
		return DefaultSectionSlug
	}
	return slug
}

// DiscoverSections groups non-index pages by their section slug and returns
// one SectionInfo per discovered section, sorted alphabetically. Pages with
// an empty Section (e.g. the root index) are ignored.
func DiscoverSections(pages []Page) []SectionInfo {
	counts := make(map[string]int)
	for _, p := range pages {
		if p.IsIndex || p.Section == "" {
			continue
		}
		counts[p.Section]++
	}

	slugs := make([]string, 0, len(counts))
	for slug := range counts {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)

	sections := make([]SectionInfo, 0, len(slugs))
	for i, slug := range slugs {
		title := SectionTitle(slug)
		sections = append(sections, SectionInfo{
			Slug:        slug,
			Title:       title,
			Description: fmt.Sprintf("Every entry filed under %s.", title),
			URL:         fmt.Sprintf("/%s/", slug),
			Number:      fmt.Sprintf("%02d", i+1),
			Count:       counts[slug],
		})
	}
	return sections
}
