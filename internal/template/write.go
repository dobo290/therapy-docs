package template

import (
	"fmt"
	"io"
	"strings"
)

// Write renders a manifest and a compiled schema as source.md. Write(Parse(x)) is
// the identity on a parsed document (see the round-trip test), so the writer is
// the reference for the format.
func Write(w io.Writer, m Manifest, s Schema) error {
	var b strings.Builder
	b.WriteString("---\n")
	writeScalar(&b, "id", m.ID)
	writeScalar(&b, "name", m.Name)
	writeScalar(&b, "version", m.Version)
	writeScalar(&b, "profession", m.Profession)
	writeScalar(&b, "language", m.Language)
	if m.TranslationOf != "" {
		writeScalar(&b, "translation_of", m.TranslationOf)
	}
	writeScalar(&b, "licence", m.Licence)
	writeScalar(&b, "author", m.Author)
	writeScalar(&b, "description", m.Description)
	if m.Homepage != "" {
		writeScalar(&b, "homepage", m.Homepage)
	}
	writeScalar(&b, "minimum_app_version", m.MinimumAppVersion)
	writeScalar(&b, "review_status", m.ReviewStatus)
	if len(m.Tags) > 0 {
		b.WriteString("tags: " + strings.Join(m.Tags, ", ") + "\n")
	}
	b.WriteString("---\n")

	if m.Name != "" {
		fmt.Fprintf(&b, "\n# %s\n", m.Name)
	}

	for _, sec := range s.Sections {
		writeSection(&b, sec)
	}
	if len(s.Symbols) > 0 {
		b.WriteString("\n## Zeichen für das Körperschema {symbols}\n")
		for _, sym := range s.Symbols {
			var a attrWriter
			a.key(sym.Key)
			a.str("char", sym.Char)
			fmt.Fprintf(&b, "\n- %s%s\n", sym.Name, a.String())
		}
	}
	if len(s.Views) > 0 {
		b.WriteString("\n## Ansichten des Körperschemas {views}\n")
		for _, v := range s.Views {
			var a attrWriter
			a.str("image", v.Image)
			a.num("w", v.W)
			a.num("h", v.H)
			fmt.Fprintf(&b, "\n- %s%s\n", v.Name, a.String())
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

func writeScalar(b *strings.Builder, key, value string) {
	fmt.Fprintf(b, "%s: %s\n", key, scalar(value))
}

// scalar quotes a front matter value when it would not survive as a plain
// scalar. Quoting is the safe default; simple identifiers stay readable.
func scalar(s string) string {
	simple := s != ""
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '_' || r == '-' || r == '@' || r == '/':
		default:
			simple = false
		}
	}
	if simple {
		return s
	}
	return `"` + quoteParam(s) + `"`
}

func writeSection(b *strings.Builder, s Section) {
	var a attrWriter
	a.key(s.ID)
	a.flag("specialty", s.Specialty)
	fmt.Fprintf(b, "\n%s%s\n", headingLine("##", s.Title), a.String())
	for _, part := range s.Parts {
		writePart(b, part)
	}
}

func writePart(b *strings.Builder, p Part) {
	var a attrWriter
	if p.Table != nil {
		a.str("table", p.Table.Key)
	}
	a.flag("body", p.Body)
	a.flag("questionnaires", p.Questionnaires)
	a.flag("collapsible", p.Collapsible)
	if p.Title == "" {
		a.flag("part", true)
	}
	fmt.Fprintf(b, "\n%s%s\n", headingLine("###", p.Title), a.String())

	if len(p.Fields) > 0 {
		if p.Table != nil {
			b.WriteString("\n#### Felder\n")
		}
		b.WriteString("\n")
		for _, f := range p.Fields {
			writeField(b, f)
		}
	}
	if p.Table != nil {
		if len(p.Fields) > 0 {
			b.WriteString("\n#### Spalten\n")
		}
		b.WriteString("\n")
		writeTableColumns(b, *p.Table)
	}
}

// headingLine keeps a single space between the hashes and the attributes when
// the heading text is empty.
func headingLine(hashes, text string) string {
	if text == "" {
		return hashes
	}
	return hashes + " " + text
}

func writeField(b *strings.Builder, f Field) {
	var a attrWriter
	a.key(f.Key)
	a.str("type", f.Type)
	a.str("ph", f.Placeholder)
	a.num("rows", f.Rows)
	if len(f.Options) > 0 {
		a.str("options", strings.Join(realOptions(f.Options), ", "))
	}
	a.flag("wide", f.Wide)
	if f.DependsOn != "" {
		a.str("depends", f.DependsOn+"="+f.DependsValue)
	}
	fmt.Fprintf(b, "- %s%s\n", f.Label, a.String())
}

func writeTableColumns(b *strings.Builder, t Table) {
	for _, c := range t.Cols {
		var a attrWriter
		a.key(c.Key)
		a.str("type", c.Type)
		a.str("ph", c.Placeholder)
		if len(c.Options) > 0 {
			a.str("options", strings.Join(realOptions(c.Options), ", "))
		}
		a.str("list", c.List)
		if c.DependsOnCol != "" {
			a.str("depends", c.DependsOnCol+"="+c.DependsValue)
		}
		a.flag("match", contains(t.Match, c.Key))
		a.flag("diff", contains(t.Diff, c.Key))
		fmt.Fprintf(b, "- %s%s\n", c.Label, a.String())
	}
}

// realOptions drops the implicit empty option that every select carries.
func realOptions(options []string) []string {
	if len(options) > 0 && options[0] == "" {
		return options[1:]
	}
	return options
}
