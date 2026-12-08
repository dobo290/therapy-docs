package template

import (
	"reflect"
	"strings"
	"testing"
)

func validForm() (Manifest, Schema) {
	m := Manifest{
		ID:                "demo",
		Name:              "Demo",
		Version:           "1.0.0",
		Profession:        "physiotherapy",
		Language:          "de",
		Licence:           "CC-BY-SA-4.0",
		Author:            "PhysioBase",
		Description:       "A demo form.",
		MinimumAppVersion: "0.27.0",
		ReviewStatus:      "draft",
	}
	s := Schema{Format: Format, Sections: []Section{{
		ID:    "anamnese",
		Title: "Anamnese",
		Parts: []Part{
			{Fields: []Field{
				{Key: "free", Label: "Freitext", Type: "area", Rows: 3},
				{Key: "scale", Label: "Skala", Type: "select", Options: []string{"", "0–10", "0–100"}},
				{Key: "detail", Label: "Details", Type: "area", DependsOn: "scale", DependsValue: "0–10"},
			}},
			{Title: "Tabelle", Table: &Table{
				Key:   "rows",
				Match: []string{"name"},
				Diff:  []string{"value"},
				Cols: []Col{
					{Key: "name", Label: "Name", List: "dl-tests"},
					{Key: "value", Label: "Wert", Type: "number"},
					{Key: "kind", Label: "Art", Type: "select", Options: []string{"", "a", "b"}},
					{Key: "sub", Label: "Unterart", Type: "select", Options: []string{"", "x"}, DependsOnCol: "kind", DependsValue: "a"},
				},
			}},
		},
	}}}
	return m, s
}

func TestCheckValidForm(t *testing.T) {
	m, s := validForm()
	if problems := Check(m, s); HasErrors(problems) {
		t.Fatalf("valid form reports errors: %v", problems)
	}
}

func TestCheckFindings(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Manifest, *Schema)
		want string
	}{
		{
			name: "empty id",
			edit: func(m *Manifest, _ *Schema) { m.ID = "" },
			want: "id is empty",
		},
		{
			name: "id with upper case",
			edit: func(m *Manifest, _ *Schema) { m.ID = "Demo" },
			want: "lower case",
		},
		{
			name: "missing description",
			edit: func(m *Manifest, _ *Schema) { m.Description = "" },
			want: "description is empty",
		},
		{
			name: "bad version",
			edit: func(m *Manifest, _ *Schema) { m.Version = "1.0" },
			want: "MAJOR.MINOR.PATCH",
		},
		{
			name: "unknown review status",
			edit: func(m *Manifest, _ *Schema) { m.ReviewStatus = "released" },
			want: "review_status",
		},
		{
			name: "translation points at itself",
			edit: func(m *Manifest, _ *Schema) { m.TranslationOf = m.ID },
			want: "must not point at the form itself",
		},
		{
			name: "translation with an invalid id",
			edit: func(m *Manifest, _ *Schema) { m.TranslationOf = "Base Form" },
			want: "must be a template id",
		},
		{
			name: "wrong format",
			edit: func(_ *Manifest, s *Schema) { s.Format = "other/1" },
			want: "format",
		},
		{
			name: "no sections",
			edit: func(_ *Manifest, s *Schema) { s.Sections = nil },
			want: "no sections",
		},
		{
			name: "duplicate section id",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections = append(s.Sections, s.Sections[0])
			},
			want: "duplicate section id",
		},
		{
			name: "duplicate field key",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[1].Fields = []Field{{Key: "free", Label: "Nochmal"}}
				s.Sections[0].Parts[1].Table = nil
			},
			want: "duplicate key",
		},
		{
			name: "unknown field type",
			edit: func(_ *Manifest, s *Schema) { s.Sections[0].Parts[0].Fields[0].Type = "slider" },
			want: "unknown type",
		},
		{
			name: "select without options",
			edit: func(_ *Manifest, s *Schema) { s.Sections[0].Parts[0].Fields[1].Options = nil },
			want: "needs at least one option",
		},
		{
			name: "select without empty option",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[0].Fields[1].Options = []string{"0–10"}
			},
			want: "start with the empty option",
		},
		{
			name: "options on a text field",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[0].Fields[0].Options = []string{"", "a"}
			},
			want: `options only apply to type "select"`,
		},
		{
			name: "rows on a text field",
			edit: func(_ *Manifest, s *Schema) { s.Sections[0].Parts[0].Fields[0].Type = "" },
			want: `rows only apply to type "area"`,
		},
		{
			name: "depends on unknown field",
			edit: func(_ *Manifest, s *Schema) { s.Sections[0].Parts[0].Fields[2].DependsOn = "fehlt" },
			want: "unknown field",
		},
		{
			name: "depends without value",
			edit: func(_ *Manifest, s *Schema) { s.Sections[0].Parts[0].Fields[2].DependsValue = "" },
			want: "both a key and a value",
		},
		{
			name: "duplicate column key",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[1].Table.Cols[1].Key = "name"
			},
			want: "duplicate column key",
		},
		{
			name: "depends on unknown column",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[1].Table.Cols[3].DependsOnCol = "fehlt"
			},
			want: "unknown column",
		},
		{
			name: "depends on non-select column",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[1].Table.Cols[3].DependsOnCol = "name"
			},
			want: "not a select",
		},
		{
			name: "match refers to unknown column",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts[1].Table.Match = []string{"fehlt"}
			},
			want: "unknown column",
		},
		{
			name: "empty part",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts = append(s.Sections[0].Parts, Part{Title: "Leer"})
			},
			want: "empty part",
		},
		{
			name: "body part with fields",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts = append(s.Sections[0].Parts, Part{Body: true, Fields: []Field{{Key: "k", Label: "K"}}})
			},
			want: "body chart part",
		},
		{
			name: "two body parts",
			edit: func(_ *Manifest, s *Schema) {
				s.Sections[0].Parts = append(s.Sections[0].Parts, Part{Body: true}, Part{Body: true})
			},
			want: "more than one body",
		},
		{
			name: "symbol without char",
			edit: func(_ *Manifest, s *Schema) {
				s.Symbols = []Symbol{{Key: "pain", Name: "Schmerz"}}
			},
			want: "empty character",
		},
		{
			name: "duplicate symbol",
			edit: func(_ *Manifest, s *Schema) {
				s.Symbols = []Symbol{{Key: "pain", Char: "x", Name: "A"}, {Key: "pain", Char: "y", Name: "B"}}
			},
			want: "duplicate key",
		},
		{
			name: "view with zero size",
			edit: func(_ *Manifest, s *Schema) {
				s.Views = []View{{Name: "Vorne", Image: "/x.png"}}
			},
			want: "width and height",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, s := validForm()
			tc.edit(&m, &s)
			problems := Check(m, s)
			if tc.want == "" {
				if HasErrors(problems) {
					t.Fatalf("expected no error, got %v", problems)
				}
				return
			}
			if !HasErrors(problems) {
				t.Fatalf("expected an error containing %q, got %v", tc.want, problems)
			}
			var found bool
			for _, p := range problems {
				if p.Severity == Error && strings.Contains(p.Message, tc.want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("no error contains %q, got %v", tc.want, problems)
			}
		})
	}
}

func TestCheckDuplicateTableKey(t *testing.T) {
	m, s := validForm()
	second := s.Sections[0].Parts[1]
	second.Title = "Zweite Tabelle"
	s.Sections[0].Parts = append(s.Sections[0].Parts, second)
	if problems := Check(m, s); !HasErrors(problems) {
		t.Fatal("expected a duplicate table key error")
	}
}

func TestCounts(t *testing.T) {
	_, s := validForm()
	sections, fields := Counts(s)
	if sections != 1 || fields != 7 {
		t.Errorf("Counts = %d, %d, want 1, 7", sections, fields)
	}
}

func TestEntry(t *testing.T) {
	m, s := validForm()
	e := Entry("assessments/demo", m, s)
	if e.Path != "assessments/demo" || e.Sections != 1 || e.Fields != 7 || e.ID != m.ID {
		t.Errorf("unexpected entry: %+v", e)
	}
	idx := NewIndex([]IndexEntry{
		{ID: "b"}, {ID: "a"},
	})
	if !reflect.DeepEqual(idx.Templates, []IndexEntry{{ID: "a"}, {ID: "b"}}) {
		t.Errorf("index not sorted: %+v", idx.Templates)
	}
	if idx.Format != IndexFormat {
		t.Errorf("format = %q", idx.Format)
	}
}
