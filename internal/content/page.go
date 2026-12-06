package content

import "html/template"

// LinkRef represents a typed reference to another page in the knowledge graph.
type LinkRef struct {
	Title   string `yaml:"-"`
	URL     string `yaml:"-"`
	Section string `yaml:"-"`
}

// TagInfo holds metadata and page count for a tag index entry.
type TagInfo struct {
	Name  string `yaml:"-"`
	URL   string `yaml:"-"`
	Count int    `yaml:"-"`
}

// Page represents a single wiki/archive entry, encapsulating frontmatter metadata,
// graph relationships, and rendered HTML output.
type Page struct {
	// YAML Frontmatter Fields
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Section     string   `yaml:"section"`
	Tags        []string `yaml:"tags"`
	Status      string   `yaml:"status"`
	Created     string   `yaml:"created"`
	Updated     string   `yaml:"updated"`

	// Computed Architectural Fields
	Slug        string        `yaml:"-"`
	URL         string        `yaml:"-"`
	OutputPath  string        `yaml:"-"`
	RawMarkdown string        `yaml:"-"`
	HTML        template.HTML `yaml:"-"`
	IsIndex     bool          `yaml:"-"`
	SectionCode string        `yaml:"-"`

	// Graph Relationships
	OutgoingLinks []LinkRef `yaml:"-"`
	Backlinks     []LinkRef `yaml:"-"`

	// Taxonomy and Section Hierarchy (used for list and index views)
	Articles []Page    `yaml:"-"`
	TagList  []TagInfo `yaml:"-"`

	// SEO / Template Context (injected by renderer, not from YAML)
	BaseURL  string `yaml:"-"`
	BasePath string `yaml:"-"`
}
