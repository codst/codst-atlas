package content

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// DefaultSectionSlug is the section assigned to Markdown files directly in content/.
const DefaultSectionSlug = "general"

// SlugifySection turns a folder name into a lowercase URL-safe slug.
func SlugifySection(name string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// SectionTitle derives a human-readable title from a section slug.
func SectionTitle(slug string) string {
	words := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	var b strings.Builder
	for i, word := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		runes := []rune(word)
		if len(runes) == 0 {
			continue
		}
		b.WriteRune(unicode.ToUpper(runes[0]))
		b.WriteString(string(runes[1:]))
	}
	return b.String()
}

// DeriveSectionSlug determines a page's section from its path relative to content/.
// Nested files belong to their first-level folder; root-level notes use "general".
func DeriveSectionSlug(relPath string) string {
	dir := filepath.Dir(filepath.ToSlash(relPath))
	if dir == "." || dir == "" {
		return DefaultSectionSlug
	}
	topLevel := strings.SplitN(dir, "/", 2)[0]
	if slug := SlugifySection(topLevel); slug != "" {
		return slug
	}
	return DefaultSectionSlug
}

// DiscoverSections groups loaded content pages by section, excluding index pages.
func DiscoverSections(pages []Page) []SectionInfo {
	counts := make(map[string]int)
	for _, p := range pages {
		if !p.IsIndex && p.Section != "" {
			counts[p.Section]++
		}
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
			Slug: slug, Title: title,
			Description: fmt.Sprintf("Every entry filed under %s.", title),
			URL: fmt.Sprintf("/%s/", slug), Number: fmt.Sprintf("%02d", i+1), Count: counts[slug],
		})
	}
	return sections
}
