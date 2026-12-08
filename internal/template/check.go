package template

import (
	"fmt"
	"regexp"
)

// Severity separates hard errors from hints.
type Severity int

const (
	Error Severity = iota
	Warning
)

// Problem is one finding of Check.
type Problem struct {
	Severity Severity
	Message  string
}

func (p Problem) String() string {
	prefix := "error"
	if p.Severity == Warning {
		prefix = "warning"
	}
	return prefix + ": " + p.Message
}

// HasErrors reports whether any problem is an error.
func HasErrors(problems []Problem) bool {
	for _, p := range problems {
		if p.Severity == Error {
			return true
		}
	}
	return false
}

var (
	keyPattern       = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)
	sectionIDPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	versionPattern   = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

var (
	fieldTypes = []string{"", "area", "select", "check", "nrs"}
	colTypes   = []string{"", "number", "date", "select"}
	statuses   = []string{"draft", "in-review", "reviewed", "not-reviewed"}
)

// Check validates a manifest and its compiled schema. The rules are the contract
// PhysioBase relies on: unique keys, known types, depends targets that exist.
func Check(m Manifest, s Schema) []Problem {
	var out []Problem
	add := func(format string, args ...any) {
		out = append(out, Problem{Severity: Error, Message: fmt.Sprintf(format, args...)})
	}

	if m.ID == "" {
		add("manifest: id is empty")
	} else if !sectionIDPattern.MatchString(m.ID) {
		add("manifest: id %q must be lower case, ASCII and use dashes", m.ID)
	}
	for _, f := range []struct {
		name  string
		value string
	}{
		{"name", m.Name},
		{"profession", m.Profession},
		{"language", m.Language},
		{"licence", m.Licence},
		{"author", m.Author},
		{"description", m.Description},
		{"minimum_app_version", m.MinimumAppVersion},
		{"review_status", m.ReviewStatus},
	} {
		if f.value == "" {
			add("manifest: %s is empty", f.name)
		}
	}
	if m.Version == "" {
		add("manifest: version is empty")
	} else if !versionPattern.MatchString(m.Version) {
		add("manifest: version %q is not MAJOR.MINOR.PATCH", m.Version)
	}
	if m.ReviewStatus != "" && !contains(statuses, m.ReviewStatus) {
		add("manifest: review_status %q is not one of %v", m.ReviewStatus, statuses)
	}
	if m.TranslationOf != "" {
		if !sectionIDPattern.MatchString(m.TranslationOf) {
			add("manifest: translation_of %q must be a template id", m.TranslationOf)
		}
		if m.TranslationOf == m.ID {
			add("manifest: translation_of must not point at the form itself")
		}
	}

	if s.Format != Format {
		add("schema: format %q, expected %q", s.Format, Format)
	}
	if len(s.Sections) == 0 {
		add("schema: no sections")
	}

	fieldKeys := map[string]bool{}
	tableKeys := map[string]bool{}
	sectionIDs := map[string]bool{}
	type dependency struct{ where, target string }
	var fieldDeps []dependency

	for _, sec := range s.Sections {
		where := fmt.Sprintf("section %q", sec.ID)
		if sec.ID == "" {
			add("section without an id")
		} else if !sectionIDPattern.MatchString(sec.ID) {
			add("%s: id must be lower case and use dashes", where)
		} else if sectionIDs[sec.ID] {
			add("%s: duplicate section id", where)
		}
		sectionIDs[sec.ID] = true
		if sec.Title == "" {
			add("%s: title is empty", where)
		}
		if len(sec.Parts) == 0 {
			add("%s: no parts", where)
		}

		bodies, questionnaires := 0, 0
		for i, part := range sec.Parts {
			pw := fmt.Sprintf("%s, part %d", where, i+1)
			if part.Title != "" {
				pw += fmt.Sprintf(" (%q)", part.Title)
			}
			if part.Body {
				bodies++
			}
			if part.Questionnaires {
				questionnaires++
			}
			if part.Body && (len(part.Fields) > 0 || part.Table != nil || part.Questionnaires) {
				add("%s: a body chart part holds nothing else", pw)
			}
			if part.Questionnaires && (len(part.Fields) > 0 || part.Table != nil || part.Body) {
				add("%s: a questionnaires part holds nothing else", pw)
			}
			if !part.Body && !part.Questionnaires && part.Table == nil && len(part.Fields) == 0 {
				add("%s: empty part", pw)
			}

			for _, f := range part.Fields {
				fw := fmt.Sprintf("%s, field %q", pw, f.Key)
				if f.Key == "" {
					add("%s: empty key", pw)
				} else if !keyPattern.MatchString(f.Key) {
					add("%s: key may not contain spaces or special characters", fw)
				} else if fieldKeys[f.Key] {
					add("%s: duplicate key in this form", fw)
				}
				fieldKeys[f.Key] = true
				if !contains(fieldTypes, f.Type) {
					add("%s: unknown type %q", fw, f.Type)
				}
				if f.Rows < 0 {
					add("%s: negative rows", fw)
				}
				if f.Rows > 0 && f.Type != "area" {
					add("%s: rows only apply to type \"area\"", fw)
				}
				if f.Type == "select" {
					if len(realOptions(f.Options)) == 0 {
						add("%s: a select needs at least one option", fw)
					}
					if len(f.Options) > 0 && f.Options[0] != "" {
						add("%s: select options must start with the empty option", fw)
					}
					for _, opt := range realOptions(f.Options) {
						if opt == "" {
							add("%s: empty option inside the list", fw)
						}
					}
				} else if len(f.Options) > 0 {
					add("%s: options only apply to type \"select\"", fw)
				}
				if f.Type == "select" && f.Placeholder != "" {
					add("%s: a select has no placeholder", fw)
				}
				if (f.DependsOn == "") != (f.DependsValue == "") {
					add("%s: depends needs both a key and a value", fw)
				}
				if f.DependsOn != "" {
					// Targets may appear later in the form; checked after the loop.
					fieldDeps = append(fieldDeps, dependency{where: fw, target: f.DependsOn})
				}
			}

			if part.Table == nil {
				continue
			}
			t := part.Table
			tw := fmt.Sprintf("%s, table %q", pw, t.Key)
			if t.Key == "" {
				add("%s: empty table key", pw)
			} else if !keyPattern.MatchString(t.Key) {
				add("%s: key may not contain spaces or special characters", tw)
			} else if tableKeys[t.Key] {
				add("%s: duplicate table key in this form", tw)
			}
			tableKeys[t.Key] = true
			if len(t.Cols) == 0 {
				add("%s: no columns", tw)
			}

			colKeys := map[string]bool{}
			for _, c := range t.Cols {
				cw := fmt.Sprintf("%s, column %q", tw, c.Key)
				if c.Key == "" {
					add("%s: empty key", tw)
				} else if !keyPattern.MatchString(c.Key) {
					add("%s: key may not contain spaces or special characters", cw)
				} else if colKeys[c.Key] {
					add("%s: duplicate column key", cw)
				}
				colKeys[c.Key] = true
				if c.Label == "" {
					add("%s: empty label", cw)
				}
				if !contains(colTypes, c.Type) {
					add("%s: unknown type %q", cw, c.Type)
				}
				if c.Type == "select" {
					if len(realOptions(c.Options)) == 0 {
						add("%s: a select needs at least one option", cw)
					}
					if len(c.Options) > 0 && c.Options[0] != "" {
						add("%s: select options must start with the empty option", cw)
					}
				} else if len(c.Options) > 0 {
					add("%s: options only apply to type \"select\"", cw)
				}
				if (c.DependsOnCol == "") != (c.DependsValue == "") {
					add("%s: depends needs both a column and a value", cw)
				}
			}
			for _, c := range t.Cols {
				if c.DependsOnCol == "" {
					continue
				}
				cw := fmt.Sprintf("%s, column %q", tw, c.Key)
				if !colKeys[c.DependsOnCol] {
					add("%s: depends on unknown column %q", cw, c.DependsOnCol)
					continue
				}
				dep, ok := col(t, c.DependsOnCol)
				if ok && dep.Type != "select" {
					add("%s: depends on column %q, which is not a select", cw, c.DependsOnCol)
				}
			}
			for _, name := range append(append([]string{}, t.Match...), t.Diff...) {
				if !colKeys[name] {
					add("%s: refers to unknown column %q", tw, name)
				}
			}
			for _, name := range t.Match {
				count := 0
				for _, x := range t.Match {
					if x == name {
						count++
					}
				}
				if count > 1 {
					add("%s: match lists column %q twice", tw, name)
				}
			}
			for _, name := range t.Diff {
				count := 0
				for _, x := range t.Diff {
					if x == name {
						count++
					}
				}
				if count > 1 {
					add("%s: diff lists column %q twice", tw, name)
				}
			}
		}
		if bodies > 1 {
			add("%s: more than one body chart part", where)
		}
		if questionnaires > 1 {
			add("%s: more than one questionnaires part", where)
		}
	}

	for _, dep := range fieldDeps {
		if !fieldKeys[dep.target] {
			add("%s: depends on unknown field %q", dep.where, dep.target)
			continue
		}
		if target, ok := fieldByKey(s, dep.target); ok && target.Type != "select" && target.Type != "check" {
			add("%s: depends on field %q, which is neither a select nor a check", dep.where, dep.target)
		}
	}

	symbolKeys := map[string]bool{}
	for _, sym := range s.Symbols {
		if sym.Key == "" {
			add("symbol %q: empty key", sym.Name)
		} else if symbolKeys[sym.Key] {
			add("symbol %q: duplicate key", sym.Key)
		}
		symbolKeys[sym.Key] = true
		if sym.Char == "" {
			add("symbol %q: empty character", sym.Key)
		}
		if sym.Name == "" {
			add("symbol %q: empty name", sym.Key)
		}
	}

	viewNames := map[string]bool{}
	for _, v := range s.Views {
		if v.Name == "" {
			add("view: empty name")
		} else if viewNames[v.Name] {
			add("view %q: duplicate name", v.Name)
		}
		viewNames[v.Name] = true
		if v.Image == "" {
			add("view %q: empty image", v.Name)
		}
		if v.W <= 0 || v.H <= 0 {
			add("view %q: width and height must be positive", v.Name)
		}
	}
	return out
}

func fieldByKey(s Schema, key string) (Field, bool) {
	for _, sec := range s.Sections {
		for _, part := range sec.Parts {
			for _, f := range part.Fields {
				if f.Key == key {
					return f, true
				}
			}
		}
	}
	return Field{}, false
}

func col(t *Table, key string) (Col, bool) {
	for _, c := range t.Cols {
		if c.Key == key {
			return c, true
		}
	}
	return Col{}, false
}
