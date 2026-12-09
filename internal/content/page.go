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

// SectionInfo describes a dynamically discovered content section.
type SectionInfo struct {
	Slug        string `yaml:"-"`
	Title       string `yaml:"-"`
	Description string `yaml:"-"`
	URL         string `yaml:"-"`
	Number      string `yaml:"-"`
	Count       int    `yaml:"-"`
}

// Page represents a wiki/archive entry, graph relationships, and rendered output.
type Page struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Section     string   `yaml:"section"`
	Tags        []string `yaml:"tags"`
	Status      string   `yaml:"status"`
	Created     string   `yaml:"created"`
	Updated     string   `yaml:"updated"`

	Slug        string        `yaml:"-"`
	URL         string        `yaml:"-"`
	OutputPath  string        `yaml:"-"`
	RawMarkdown string        `yaml:"-"`
	HTML        template.HTML `yaml:"-"`
	IsIndex     bool          `yaml:"-"`
	SectionCode string        `yaml:"-"`

	OutgoingLinks []LinkRef `yaml:"-"`
	Backlinks     []LinkRef `yaml:"-"`
	Articles      []Page    `yaml:"-"`
	TagList       []TagInfo `yaml:"-"`
	Sections      []SectionInfo `yaml:"-"`
	BaseURL       string `yaml:"-"`
	BasePath      string `yaml:"-"`
}
