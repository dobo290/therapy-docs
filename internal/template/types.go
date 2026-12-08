// Package template implements the assessment template format: a plain Markdown
// source file per form, compiled to the JSON that PhysioBase consumes.
//
// The Markdown file is the source of truth; the JSON next to it is generated. That
// keeps the format writable by clinicians (a text document, diffable in git) while
// the application only ever reads JSON.
package template

// Field is one input in a part. The JSON keys are what PhysioBase reads, so they
// keep their historical names.
type Field struct {
	Key          string   `json:"Key"`
	Label        string   `json:"Label"`
	Placeholder  string   `json:"Placeholder,omitempty"`
	Type         string   `json:"Type,omitempty"` // "", "area", "select", "check", "nrs"
	Rows         int      `json:"Rows,omitempty"`
	Options      []string `json:"Options,omitempty"`
	Wide         bool     `json:"Wide,omitempty"`
	DependsOn    string   `json:"DependsOn,omitempty"`
	DependsValue string   `json:"DependsValue,omitempty"`
}

// Col is one column of a table part.
type Col struct {
	Key          string   `json:"Key"`
	Label        string   `json:"Label"`
	Placeholder  string   `json:"Placeholder,omitempty"`
	Type         string   `json:"Type,omitempty"` // "", "number", "date", "select"
	Options      []string `json:"Options,omitempty"`
	List         string   `json:"List,omitempty"`
	DependsOnCol string   `json:"DependsOnCol,omitempty"`
	DependsValue string   `json:"DependsValue,omitempty"`
}

// Table is the tabular part of a section.
type Table struct {
	Key   string   `json:"Key"`
	Cols  []Col    `json:"Cols"`
	Match []string `json:"Match,omitempty"`
	Diff  []string `json:"Diff,omitempty"`
}

// Part is a block inside a section: a field grid, a table or the body chart.
type Part struct {
	Title          string  `json:"Title,omitempty"`
	Collapsible    bool    `json:"Collapsible,omitempty"`
	Fields         []Field `json:"Fields,omitempty"`
	Table          *Table  `json:"Table,omitempty"`
	Body           bool    `json:"Body,omitempty"`
	Questionnaires bool    `json:"Questionnaires,omitempty"`
}

// Section groups parts; specialties are collapsed unless they hold data.
type Section struct {
	ID        string `json:"ID"`
	Title     string `json:"Title"`
	Specialty bool   `json:"Specialty,omitempty"`
	Parts     []Part `json:"Parts"`
}

// Symbol is a body-chart stamp.
type Symbol struct {
	Key  string `json:"Key"`
	Char string `json:"Char"`
	Name string `json:"Name"`
}

// View is one drawing of the body chart.
type View struct {
	Name  string `json:"Name"`
	Image string `json:"Image"`
	W     int    `json:"W"`
	H     int    `json:"H"`
}

// Schema is the compiled form that PhysioBase loads.
type Schema struct {
	Format   string    `json:"format"`
	Sections []Section `json:"sections"`
	Symbols  []Symbol  `json:"symbols,omitempty"`
	Views    []View    `json:"views,omitempty"`
}

// Manifest describes a template package.
type Manifest struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Version           string   `json:"version"`
	Profession        string   `json:"profession"`
	Language          string   `json:"language"`
	TranslationOf     string   `json:"translation_of,omitempty"`
	Licence           string   `json:"licence"`
	Author            string   `json:"author"`
	Description       string   `json:"description"`
	Homepage          string   `json:"homepage,omitempty"`
	MinimumAppVersion string   `json:"minimum_app_version"`
	ReviewStatus      string   `json:"review_status"` // draft, in-review, reviewed
	Tags              []string `json:"tags,omitempty"`
}

// Index is the catalogue that lists every template in the repository.
type Index struct {
	Format    string       `json:"format"`
	Templates []IndexEntry `json:"templates"`
}

// IndexEntry is one row of the catalogue.
type IndexEntry struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	Profession    string   `json:"profession"`
	Language      string   `json:"language"`
	TranslationOf string   `json:"translation_of,omitempty"`
	Licence       string   `json:"licence"`
	Author        string   `json:"author"`
	Description   string   `json:"description"`
	ReviewStatus  string   `json:"review_status"`
	Tags          []string `json:"tags,omitempty"`
	Path          string   `json:"path"`
	Sections      int      `json:"sections"`
	Fields        int      `json:"fields"`
}
