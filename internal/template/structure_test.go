package template

import (
	"strings"
	"testing"
)

// translateTexts returns a copy of the schema with all human-readable texts
// replaced, as a translation would do. Keys and structural values stay.
func translateTexts(s Schema) Schema {
	out := Schema{Format: s.Format}
	for _, sec := range s.Sections {
		ts := sec
		ts.Title = "EN " + sec.Title
		ts.Parts = nil
		for _, part := range sec.Parts {
			tp := part
			tp.Title = "EN " + part.Title
			tp.Fields = nil
			for _, f := range part.Fields {
				tf := f
				tf.Label = "EN " + f.Label
				tf.Placeholder = "EN " + f.Placeholder
				if len(f.Options) > 0 {
					tf.Options = make([]string, len(f.Options))
					for i, o := range f.Options {
						tf.Options[i] = "EN " + o
					}
				}
				tp.Fields = append(tp.Fields, tf)
			}
			if part.Table != nil {
				tt := *part.Table
				tt.Cols = nil
				for _, c := range part.Table.Cols {
					tc := c
					tc.Label = "EN " + c.Label
					tc.Placeholder = "EN " + c.Placeholder
					if len(c.Options) > 0 {
						tc.Options = make([]string, len(c.Options))
						for i, o := range c.Options {
							tc.Options[i] = "EN " + o
						}
					}
					tt.Cols = append(tt.Cols, tc)
				}
				tp.Table = &tt
			}
			ts.Parts = append(ts.Parts, tp)
		}
		out.Sections = append(out.Sections, ts)
	}
	for _, sym := range s.Symbols {
		tsym := sym
		tsym.Name = "EN " + sym.Name
		out.Symbols = append(out.Symbols, tsym)
	}
	for _, v := range s.Views {
		tv := v
		tv.Name = "EN " + v.Name
		out.Views = append(out.Views, tv)
	}
	return out
}

func structureSchema() Schema {
	return Schema{
		Format: Format, Sections: []Section{{
			ID:        "anamnese",
			Title:     "Anamnese",
			Specialty: true,
			Parts: []Part{
				{Title: "Kopf", Collapsible: true, Fields: []Field{
					{Key: "free", Label: "Freitext", Type: "area", Rows: 3, Wide: true, Placeholder: "z. B. …"},
					{Key: "scale", Label: "Skala", Type: "select", Options: []string{"", "a", "b"}},
					{Key: "detail", Label: "Details", Type: "area", DependsOn: "scale", DependsValue: "a"},
				}},
				{Title: "Tabelle", Table: &Table{
					Key:   "rows",
					Match: []string{"name"},
					Diff:  []string{"value"},
					Cols: []Col{
						{Key: "name", Label: "Name", List: "dl-tests"},
						{Key: "value", Label: "Wert", Type: "number"},
						{Key: "kind", Label: "Art", Type: "select", Options: []string{"", "x", "y"}},
						{Key: "sub", Label: "Unterart", Type: "select", Options: []string{"", "z"}, DependsOnCol: "kind", DependsValue: "x"},
					},
				}},
			},
		}}, Symbols: []Symbol{{Key: "pain", Char: "⚡", Name: "Schmerz"}},
		Views: []View{{Name: "Vorne", Image: "/front.png", W: 100, H: 200}},
	}
}

func TestCompareStructureEqual(t *testing.T) {
	base := structureSchema()
	translation := translateTexts(base)
	if diffs := CompareStructure(base, translation); len(diffs) != 0 {
		t.Fatalf("translated text produced structural differences: %v", diffs)
	}
	if diffs := CompareStructure(base, base); len(diffs) != 0 {
		t.Fatalf("comparing a form with itself produced differences: %v", diffs)
	}
}

func TestCompareStructureDifferences(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Schema)
		want string
	}{
		{"field key", func(s *Schema) { s.Sections[0].Parts[0].Fields[0].Key = "other" }, "key"},
		{"field type", func(s *Schema) { s.Sections[0].Parts[0].Fields[0].Type = "" }, "type"},
		{"rows", func(s *Schema) { s.Sections[0].Parts[0].Fields[0].Rows = 5 }, "rows"},
		{"wide", func(s *Schema) { s.Sections[0].Parts[0].Fields[0].Wide = false }, "wide"},
		{"options count", func(s *Schema) { s.Sections[0].Parts[0].Fields[1].Options = []string{"", "a"} }, "options"},
		{"depends", func(s *Schema) { s.Sections[0].Parts[0].Fields[2].DependsOn = "other" }, "depends"},
		{"section id", func(s *Schema) { s.Sections[0].ID = "other" }, "id"},
		{"specialty", func(s *Schema) { s.Sections[0].Specialty = false }, "specialty"},
		{"fields count", func(s *Schema) { s.Sections[0].Parts[0].Fields = s.Sections[0].Parts[0].Fields[:1] }, "fields"},
		{"part count", func(s *Schema) { s.Sections[0].Parts = s.Sections[0].Parts[:1] }, "parts"},
		{"table key", func(s *Schema) { s.Sections[0].Parts[1].Table.Key = "other" }, "key"},
		{"table match", func(s *Schema) { s.Sections[0].Parts[1].Table.Match = nil }, "match"},
		{"column key", func(s *Schema) { s.Sections[0].Parts[1].Table.Cols[0].Key = "other" }, "column"},
		{"column type", func(s *Schema) { s.Sections[0].Parts[1].Table.Cols[1].Type = "" }, "type"},
		{"symbol char", func(s *Schema) { s.Symbols[0].Char = "x" }, "symbol"},
		{"view size", func(s *Schema) { s.Views[0].W = 101 }, "view"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := structureSchema()
			translation := translateTexts(base)
			tc.edit(&translation)
			diffs := CompareStructure(base, translation)
			if len(diffs) == 0 {
				t.Fatalf("no difference reported")
			}
			joined := strings.Join(diffs, "\n")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("differences do not mention %q:\n%s", tc.want, joined)
			}
			t.Log(diffs)
		})
	}
}
