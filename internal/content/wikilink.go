package content

import (
	"path/filepath"
	"sort"
	"strings"
)

// replaceWikilinks scans markdown content and resolves [[Target]] and [[Target|Alias]] links.
// It ignores links inside fenced code blocks and inline code spans.
func replaceWikilinks(content string, resolveFn func(target, alias, rawMatch string) string) string {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	resultLines := make([]string, 0, len(lines))

	var inFence bool
	var fenceChar byte
	var fenceLen int

	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")

		if !inFence {
			// Check for start of fenced code block (e.g. ``` or ~~~)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = true
				fenceChar = trimmed[0]
				cnt := 0
				for cnt < len(trimmed) && trimmed[cnt] == fenceChar {
					cnt++
				}
				fenceLen = cnt
				resultLines = append(resultLines, line)
				continue
			}

			// Process normal line outside fenced code blocks
			processed := processLineWikilinks(line, resolveFn)
			resultLines = append(resultLines, processed)
		} else {
			// Inside fenced code block: check for matching closing fence
			if len(trimmed) >= fenceLen && trimmed[0] == fenceChar {
				cnt := 0
				for cnt < len(trimmed) && trimmed[cnt] == fenceChar {
					cnt++
				}
				if cnt >= fenceLen && strings.TrimSpace(trimmed[cnt:]) == "" {
					inFence = false
				}
			}
			resultLines = append(resultLines, line)
		}
	}

	return strings.Join(resultLines, "\n")
}

// processLineWikilinks parses a single line outside fenced code blocks,
// ignoring inline code spans (`...`).
func processLineWikilinks(line string, resolveFn func(target, alias, rawMatch string) string) string {
	var sb strings.Builder
	n := len(line)
	i := 0

	for i < n {
		// 1. Skip inline code spans
		if line[i] == '`' {
			start := i
			for i < n && line[i] == '`' {
				i++
			}
			backtickSeq := line[start:i]

			// Find matching closing backticks
			closeIdx := strings.Index(line[i:], backtickSeq)
			if closeIdx != -1 {
				end := i + closeIdx + len(backtickSeq)
				sb.WriteString(line[start:end])
				i = end
				continue
			} else {
				// No closing backtick on this line; emit as literal text
				sb.WriteString(backtickSeq)
				continue
			}
		}

		// 2. Identify wikilinks [[Target]] or [[Target|Alias]]
		if i+1 < n && line[i] == '[' && line[i+1] == '[' {
			closeIdx := strings.Index(line[i+2:], "]]")
			if closeIdx != -1 {
				rawInner := line[i+2 : i+2+closeIdx]
				// Must not contain unclosed nested brackets or line breaks
				if !strings.Contains(rawInner, "[") && !strings.Contains(rawInner, "]") {
					fullMatch := line[i : i+2+closeIdx+2]
					parts := strings.SplitN(rawInner, "|", 2)
					target := strings.TrimSpace(parts[0])
					alias := ""
					if len(parts) == 2 {
						alias = strings.TrimSpace(parts[1])
					}

					if target != "" {
						replacement := resolveFn(target, alias, fullMatch)
						sb.WriteString(replacement)
						i = i + 2 + closeIdx + 2
						continue
					}
				}
			}
		}

		sb.WriteByte(line[i])
		i++
	}

	return sb.String()
}

// addLookupKeys registers multiple normalized keys for a page to enable intuitive wikilinking.
func addLookupKeys(lookup map[string]*Page, p *Page) {
	// Normalize Title
	if p.Title != "" {
		titleKey := normalizeKey(p.Title)
		lookup[titleKey] = p
		lookup[strings.ReplaceAll(titleKey, "-", " ")] = p
		lookup[strings.ReplaceAll(titleKey, " ", "-")] = p
	}

	// Normalize Slug
	if p.Slug != "" {
		slugKey := normalizeKey(p.Slug)
		lookup[slugKey] = p
		lookup[strings.ReplaceAll(slugKey, "-", " ")] = p
		lookup[strings.ReplaceAll(slugKey, " ", "-")] = p
	}

	// Canonical trimmed URL (e.g. "computing/tcp-handshake")
	urlKey := strings.ToLower(strings.Trim(p.URL, "/"))
	if urlKey != "" {
		lookup[urlKey] = p
	}
}

// findInLookup finds a page matching the target across normalized variants.
func findInLookup(lookup map[string]*Page, target string) *Page {
	key := normalizeKey(target)
	if p, ok := lookup[key]; ok {
		return p
	}

	// Strip section folder path if given (e.g., "computing/tcp-handshake" -> "tcp-handshake")
	base := filepath.Base(key)
	if p, ok := lookup[base]; ok {
		return p
	}

	// Alternate space/hyphen representations
	spaceKey := strings.ReplaceAll(key, "-", " ")
	if p, ok := lookup[spaceKey]; ok {
		return p
	}

	hyphenKey := strings.ReplaceAll(key, " ", "-")
	if p, ok := lookup[hyphenKey]; ok {
		return p
	}

	return nil
}

// normalizeKey trims whitespace and converts to lower case.
func normalizeKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// addBacklink appends source as a backlink on target, preventing duplicate entries.
func addBacklink(target *Page, source *Page) {
	for _, bl := range target.Backlinks {
		if bl.URL == source.URL {
			return
		}
	}
	target.Backlinks = append(target.Backlinks, LinkRef{
		Title:   source.Title,
		URL:     source.URL,
		Section: source.Section,
	})
}

// addOutgoingLink appends target as an outgoing link on source, preventing duplicate entries.
func addOutgoingLink(source *Page, target *Page) {
	for _, out := range source.OutgoingLinks {
		if out.URL == target.URL {
			return
		}
	}
	source.OutgoingLinks = append(source.OutgoingLinks, LinkRef{
		Title:   target.Title,
		URL:     target.URL,
		Section: target.Section,
	})
}

// sortLinksAlphabetically sorts LinkRef slices by Title.
func sortLinksAlphabetically(links []LinkRef) {
	sort.Slice(links, func(i, j int) bool {
		return strings.ToLower(links[i].Title) < strings.ToLower(links[j].Title)
	})
}
