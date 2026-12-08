package template

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse reads a source.md: a small key/value front matter followed by the form
// itself. The front matter becomes the manifest, the body the compiled schema.
//
// The grammar is described in docs/format.md; the writer here is the reference
// implementation of the other direction.
func Parse(data []byte) (Manifest, Schema, error) {
	p := &parser{schema: Schema{Format: Format}}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	i := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		if err := p.frontMatter(lines, &i); err != nil {
			return Manifest{}, Schema{}, err
		}
	}
	for ; i < len(lines); i++ {
		p.line = i + 1
		line := strings.TrimRight(lines[i], " \t")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if err := p.parseLine(line); err != nil {
			return Manifest{}, Schema{}, fmt.Errorf("line %d: %w", p.line, err)
		}
	}
	p.endSection()
	if p.title != "" && p.manifest.Name != "" && p.title != p.manifest.Name {
		return Manifest{}, Schema{}, fmt.Errorf("the document title %q does not match the manifest name %q", p.title, p.manifest.Name)
	}
	return p.manifest, p.schema, nil
}

type fileMode int

const (
	fileTemplate fileMode = iota
	fileSymbols
	fileViews
)

type blockMode int

const (
	blockDefault blockMode = iota
	blockFields
	blockCols
)

type parser struct {
	line     int
	manifest Manifest
	schema   Schema
	mode     fileMode
	section  *Section
	part     *Part
	block    blockMode
	title    string
}

// frontMatter consumes the leading `---` block and advances i past it.
func (p *parser) frontMatter(lines []string, i *int) error {
	p.line = 1
	*i = 1
	for ; *i < len(lines); *i++ {
		p.line = *i + 1
		line := strings.TrimRight(lines[*i], " \t")
		if strings.TrimSpace(line) == "---" {
			*i++
			return nil
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, found := strings.Cut(line, ":")
		if !found {
			return fmt.Errorf("line %d: front matter expects \"key: value\", got %q", p.line, line)
		}
		key = strings.TrimSpace(key)
		value, err := scalarValue(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("line %d: %s: %w", p.line, key, err)
		}
		if err := p.setManifestField(key, value); err != nil {
			return fmt.Errorf("line %d: %w", p.line, err)
		}
	}
	return fmt.Errorf("line 1: front matter has no closing \"---\"")
}

func scalarValue(v string) (string, error) {
	if v == "" {
		return "", nil
	}
	if !strings.HasPrefix(v, `"`) {
		return v, nil
	}
	var b strings.Builder
	closed := false
	for i := 1; i < len(v); i++ {
		switch c := v[i]; {
		case c == '\\' && i+1 < len(v):
			i++
			b.WriteByte(v[i])
		case c == '"':
			closed = true
			i++
		default:
			b.WriteByte(c)
		}
		if closed {
			if i != len(v) {
				return "", fmt.Errorf("unexpected text after closing quote")
			}
			return b.String(), nil
		}
	}
	return "", fmt.Errorf("unterminated quoted value")
}

func (p *parser) setManifestField(key, value string) error {
	switch key {
	case "id":
		p.manifest.ID = value
	case "name":
		p.manifest.Name = value
	case "version":
		p.manifest.Version = value
	case "profession":
		p.manifest.Profession = value
	case "language":
		p.manifest.Language = value
	case "translation_of":
		p.manifest.TranslationOf = value
	case "licence":
		p.manifest.Licence = value
	case "author":
		p.manifest.Author = value
	case "description":
		p.manifest.Description = value
	case "homepage":
		p.manifest.Homepage = value
	case "minimum_app_version":
		p.manifest.MinimumAppVersion = value
	case "review_status":
		p.manifest.ReviewStatus = value
	case "tags":
		p.manifest.Tags = splitTagList(value)
	default:
		return fmt.Errorf("unknown front matter key %q", key)
	}
	return nil
}

func splitTagList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// parseLine dispatches one non-empty source line.
func (p *parser) parseLine(line string) error {
	if level, rest, ok := heading(line); ok {
		return p.heading(level, rest)
	}
	if rest, ok := listItem(line); ok {
		return p.definition(rest)
	}
	return fmt.Errorf("cannot read %q (expected a heading or a \"- \" definition)", shorten(line))
}

func listItem(line string) (string, bool) {
	for _, prefix := range []string{"- ", "* "} {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			return rest, true
		}
	}
	return "", false
}

func (p *parser) heading(level int, rest string) error {
	text, as, err := headingText(rest)
	if err != nil {
		return err
	}
	switch level {
	case 1:
		if len(as.names) > 0 {
			return fmt.Errorf("the document title takes no attributes")
		}
		p.title = text
		return nil
	case 2:
		return p.sectionHeading(text, as)
	case 3:
		return p.partHeading(text, as)
	case 4:
		return p.blockHeading(text, as)
	default:
		return fmt.Errorf("heading level %d is not part of the format", level)
	}
}

func (p *parser) sectionHeading(text string, as *attrSet) error {
	p.block = blockDefault
	if as.flag("symbols") {
		if err := as.allow([]string{"symbols"}, nil); err != nil {
			return err
		}
		if as.key != "" {
			return fmt.Errorf("a %q section takes no key", "symbols")
		}
		p.mode = fileSymbols
		p.endSection()
		return nil
	}
	if as.flag("views") {
		if err := as.allow([]string{"views"}, nil); err != nil {
			return err
		}
		if as.key != "" {
			return fmt.Errorf("a %q section takes no key", "views")
		}
		p.mode = fileViews
		p.endSection()
		return nil
	}
	if err := as.allow([]string{"specialty"}, nil); err != nil {
		return err
	}
	if text == "" {
		return fmt.Errorf("section without a title")
	}
	id := as.key
	if id == "" {
		id = Slug(text)
	}
	if id == "" {
		return fmt.Errorf("section %q: cannot derive an id, write {#id}", text)
	}
	p.mode = fileTemplate
	p.endSection()
	p.section = &Section{ID: id, Title: text, Specialty: as.flag("specialty")}
	return nil
}

func (p *parser) partHeading(text string, as *attrSet) error {
	if p.mode != fileTemplate {
		return fmt.Errorf("a part cannot appear in a symbols or views section")
	}
	if p.section == nil {
		return fmt.Errorf("a part needs a section (## …) first")
	}
	if err := as.allow([]string{"body", "questionnaires", "collapsible", "part"}, []string{"table"}); err != nil {
		return err
	}
	if text == "" && !as.flag("part") {
		return fmt.Errorf("untitled part: add the \"part\" flag")
	}
	if text != "" && as.flag("part") {
		return fmt.Errorf("the \"part\" flag is only for untitled parts")
	}
	p.endPart()
	p.part = &Part{
		Title:          text,
		Collapsible:    as.flag("collapsible"),
		Body:           as.flag("body"),
		Questionnaires: as.flag("questionnaires"),
	}
	if key := as.value("table"); key != "" {
		p.part.Table = &Table{Key: key}
	}
	p.block = blockDefault
	return nil
}

// endPart appends the current part to its section. The parser holds pointers
// to parts, so they must not live inside a slice that can reallocate.
func (p *parser) endPart() {
	if p.part == nil {
		return
	}
	if p.section != nil {
		p.section.Parts = append(p.section.Parts, *p.part)
	}
	p.part = nil
}

// endSection appends the current section to the schema.
func (p *parser) endSection() {
	p.endPart()
	if p.section != nil {
		p.schema.Sections = append(p.schema.Sections, *p.section)
	}
	p.section = nil
}

func (p *parser) blockHeading(text string, as *attrSet) error {
	if p.mode != fileTemplate {
		return fmt.Errorf("%q is not allowed in a symbols or views section", text)
	}
	if p.part == nil {
		return fmt.Errorf("%q needs a part (### …) first", text)
	}
	if len(as.names) > 0 {
		return fmt.Errorf("%q takes no attributes", text)
	}
	switch strings.ToLower(text) {
	case "felder", "fields":
		p.block = blockFields
	case "spalten", "columns":
		if p.part.Table == nil {
			return fmt.Errorf("%q is only allowed in a table part", text)
		}
		p.block = blockCols
	default:
		return fmt.Errorf("unknown block %q (use \"Felder\" or \"Spalten\")", text)
	}
	return nil
}

func (p *parser) definition(rest string) error {
	text, content, ok := splitAttrBlock(rest)
	as := &attrSet{flags: map[string]bool{}, vals: map[string]string{}}
	if ok {
		var err error
		if as, err = newAttrSet(content); err != nil {
			return err
		}
	}
	switch p.mode {
	case fileSymbols:
		return p.symbol(text, as)
	case fileViews:
		return p.view(text, as)
	}
	if p.part == nil {
		return fmt.Errorf("definition %q belongs to a part (### …)", shorten(text))
	}
	if p.part.Table != nil && p.block != blockFields {
		return p.column(text, as)
	}
	return p.field(text, as)
}

func (p *parser) symbol(text string, as *attrSet) error {
	if err := as.allow(nil, []string{"char"}); err != nil {
		return err
	}
	sym := Symbol{Key: as.key, Char: as.value("char"), Name: text}
	if sym.Key == "" {
		sym.Key = Slug(text)
	}
	p.schema.Symbols = append(p.schema.Symbols, sym)
	return nil
}

func (p *parser) view(text string, as *attrSet) error {
	if err := as.allow(nil, []string{"image", "w", "h"}); err != nil {
		return err
	}
	if as.key != "" {
		return fmt.Errorf("a view takes no key")
	}
	v := View{Name: text, Image: as.value("image")}
	if raw := as.value("w"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("view %q: w: %w", text, err)
		}
		v.W = n
	}
	if raw := as.value("h"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("view %q: h: %w", text, err)
		}
		v.H = n
	}
	p.schema.Views = append(p.schema.Views, v)
	return nil
}

func (p *parser) field(text string, as *attrSet) error {
	if err := as.allow([]string{"wide"}, []string{"type", "ph", "rows", "options", "depends"}); err != nil {
		return err
	}
	f := Field{Label: text, Key: as.key, Type: normaliseType(as.value("type")), Placeholder: as.value("ph"), Wide: as.flag("wide")}
	if f.Key == "" {
		f.Key = Slug(f.Label)
	}
	if f.Key == "" {
		return fmt.Errorf("field %q: no key and no usable label", shorten(f.Label))
	}
	if raw := as.value("rows"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("field %q: rows: %w", f.Key, err)
		}
		f.Rows = n
	}
	if as.hasValue("options") {
		f.Options = withEmptyOption(splitOptions(as.value("options")))
	}
	if v := as.value("depends"); v != "" {
		key, value, err := splitDepends(v)
		if err != nil {
			return fmt.Errorf("field %q: %w", f.Key, err)
		}
		f.DependsOn, f.DependsValue = key, value
	}
	p.part.Fields = append(p.part.Fields, f)
	return nil
}

func (p *parser) column(text string, as *attrSet) error {
	if err := as.allow([]string{"match", "diff"}, []string{"type", "ph", "options", "list", "depends"}); err != nil {
		return err
	}
	c := Col{Label: text, Key: as.key, Type: normaliseType(as.value("type")), Placeholder: as.value("ph"), List: as.value("list")}
	if c.Key == "" {
		c.Key = Slug(c.Label)
	}
	if c.Key == "" {
		return fmt.Errorf("column %q: no key and no usable label", shorten(c.Label))
	}
	if as.hasValue("options") {
		c.Options = withEmptyOption(splitOptions(as.value("options")))
	}
	if v := as.value("depends"); v != "" {
		key, value, err := splitDepends(v)
		if err != nil {
			return fmt.Errorf("column %q: %w", c.Key, err)
		}
		c.DependsOnCol, c.DependsValue = key, value
	}
	t := p.part.Table
	t.Cols = append(t.Cols, c)
	if as.flag("match") {
		t.Match = append(t.Match, c.Key)
	}
	if as.flag("diff") {
		t.Diff = append(t.Diff, c.Key)
	}
	return nil
}

// normaliseType folds the alias "text" onto the empty default that PhysioBase
// uses.
func normaliseType(t string) string {
	if t == "text" {
		return ""
	}
	return t
}

// withEmptyOption keeps the implicit "not chosen" option first. Every select
// gets it, so the source lists only real options.
func withEmptyOption(options []string) []string {
	if len(options) == 0 {
		return nil
	}
	if options[0] == "" {
		return options
	}
	return append([]string{""}, options...)
}

func shorten(s string) string {
	const max = 40
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
