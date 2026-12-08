package template

import (
	"fmt"
	"slices"
)

// CompareStructure lists the structural differences between a form and its
// translation. Keys, types, rows, widths, tables and dependencies must match;
// labels, titles, placeholders and the text of options may differ.
func CompareStructure(base, translation Schema) []string {
	var out []string
	add := func(format string, args ...any) {
		out = append(out, fmt.Sprintf(format, args...))
	}

	if len(base.Sections) != len(translation.Sections) {
		add("sections: %d vs %d", len(base.Sections), len(translation.Sections))
	}
	for i := 0; i < len(base.Sections) && i < len(translation.Sections); i++ {
		b, t := base.Sections[i], translation.Sections[i]
		where := fmt.Sprintf("section %d (%s)", i+1, b.ID)
		if b.ID != t.ID {
			add("%s: id %q vs %q", where, b.ID, t.ID)
		}
		if b.Specialty != t.Specialty {
			add("%s: specialty flag differs", where)
		}
		if len(b.Parts) != len(t.Parts) {
			add("%s: %d vs %d parts", where, len(b.Parts), len(t.Parts))
		}
		for j := 0; j < len(b.Parts) && j < len(t.Parts); j++ {
			comparePart(add, fmt.Sprintf("%s, part %d", where, j+1), b.Parts[j], t.Parts[j])
		}
	}

	if len(base.Symbols) != len(translation.Symbols) {
		add("symbols: %d vs %d", len(base.Symbols), len(translation.Symbols))
	}
	for i := 0; i < len(base.Symbols) && i < len(translation.Symbols); i++ {
		if base.Symbols[i].Key != translation.Symbols[i].Key || base.Symbols[i].Char != translation.Symbols[i].Char {
			add("symbol %d: %q %q vs %q %q", i+1,
				base.Symbols[i].Key, base.Symbols[i].Char,
				translation.Symbols[i].Key, translation.Symbols[i].Char)
		}
	}

	if len(base.Views) != len(translation.Views) {
		add("views: %d vs %d", len(base.Views), len(translation.Views))
	}
	for i := 0; i < len(base.Views) && i < len(translation.Views); i++ {
		b, t := base.Views[i], translation.Views[i]
		if b.Image != t.Image || b.W != t.W || b.H != t.H {
			add("view %d (%s): image or size differs", i+1, b.Name)
		}
	}
	return out
}

func comparePart(add func(string, ...any), where string, b, t Part) {
	if b.Collapsible != t.Collapsible {
		add("%s: collapsible flag differs", where)
	}
	if b.Body != t.Body {
		add("%s: body flag differs", where)
	}
	if b.Questionnaires != t.Questionnaires {
		add("%s: questionnaires flag differs", where)
	}
	if (b.Table == nil) != (t.Table == nil) {
		add("%s: one side has a table, the other does not", where)
	}
	if b.Table != nil && t.Table != nil {
		compareTable(add, where+", table", *b.Table, *t.Table)
	}

	if len(b.Fields) != len(t.Fields) {
		add("%s: %d vs %d fields", where, len(b.Fields), len(t.Fields))
	}
	for k := 0; k < len(b.Fields) && k < len(t.Fields); k++ {
		compareField(add, fmt.Sprintf("%s, field %d (%s)", where, k+1, b.Fields[k].Key), b.Fields[k], t.Fields[k])
	}
}

func compareField(add func(string, ...any), where string, b, t Field) {
	if b.Key != t.Key {
		add("%s: key %q vs %q", where, b.Key, t.Key)
	}
	if b.Type != t.Type {
		add("%s: type %q vs %q", where, b.Type, t.Type)
	}
	if b.Rows != t.Rows {
		add("%s: rows %d vs %d", where, b.Rows, t.Rows)
	}
	if b.Wide != t.Wide {
		add("%s: wide flag differs", where)
	}
	if b.DependsOn != t.DependsOn {
		add("%s: depends on %q vs %q", where, b.DependsOn, t.DependsOn)
	}
	if (b.DependsValue == "") != (t.DependsValue == "") {
		add("%s: one side has no depends value", where)
	}
	if len(b.Options) != len(t.Options) {
		add("%s: %d vs %d options", where, len(b.Options), len(t.Options))
	}
}

func compareTable(add func(string, ...any), where string, b, t Table) {
	if b.Key != t.Key {
		add("%s: key %q vs %q", where, b.Key, t.Key)
	}
	if !slices.Equal(b.Match, t.Match) {
		add("%s: match %v vs %v", where, b.Match, t.Match)
	}
	if !slices.Equal(b.Diff, t.Diff) {
		add("%s: diff %v vs %v", where, b.Diff, t.Diff)
	}
	if len(b.Cols) != len(t.Cols) {
		add("%s: %d vs %d columns", where, len(b.Cols), len(t.Cols))
	}
	for i := 0; i < len(b.Cols) && i < len(t.Cols); i++ {
		cw := fmt.Sprintf("%s, column %d (%s)", where, i+1, b.Cols[i].Key)
		bc, tc := b.Cols[i], t.Cols[i]
		if bc.Key != tc.Key {
			add("%s: key %q vs %q", cw, bc.Key, tc.Key)
		}
		if bc.Type != tc.Type {
			add("%s: type %q vs %q", cw, bc.Type, tc.Type)
		}
		if bc.List != tc.List {
			add("%s: list %q vs %q", cw, bc.List, tc.List)
		}
		if bc.DependsOnCol != tc.DependsOnCol {
			add("%s: depends on %q vs %q", cw, bc.DependsOnCol, tc.DependsOnCol)
		}
		if (bc.DependsValue == "") != (tc.DependsValue == "") {
			add("%s: one side has no depends value", cw)
		}
		if len(bc.Options) != len(tc.Options) {
			add("%s: %d vs %d options", cw, len(bc.Options), len(tc.Options))
		}
	}
}
