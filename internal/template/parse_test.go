package template

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

const demoSource = `---
id: demo
name: "Demo (ICF)"
version: 0.1.0
profession: demo
language: de
translation_of: base
licence: CC-BY-SA-4.0
author: "Test, Author"
description: "A small form: with colon, comma and \"quote\""
homepage: "https://example.org/x"
minimum_app_version: 0.27.0
review_status: draft
tags: icf, demo
---

# Demo (ICF)

## Anamnese {#anamnese}

### {part}

- Freitext {#free type="area" ph="z. B. \"zitiert\"" rows=4 wide}

### Ziele {table="goals" collapsible}

#### Felder

- Hinweis {#hint ph="…"}

#### Spalten

- Ziel {#goal match}
- Ausgang {#baseline type="number" diff}
- Skala {#scale type="select" options="0–10, 0–100"}
- Untergruppe {#sub type="select" options="a, b" depends="scale=0–10"}

### Körperschema {body}

## Fachbereich {#special specialty}

### Fragebögen {questionnaires}

## Zeichen für das Körperschema {symbols}

- Schmerz {#pain char="⚡︎"}

## Ansichten des Körperschemas {views}

- Vorne {image="/static/body/body-front.png" w=1000 h=3093}
`

func TestParseDemoSource(t *testing.T) {
	m, s, err := Parse([]byte(demoSource))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	wantManifest := Manifest{
		ID:                "demo",
		Name:              "Demo (ICF)",
		Version:           "0.1.0",
		Profession:        "demo",
		Language:          "de",
		TranslationOf:     "base",
		Licence:           "CC-BY-SA-4.0",
		Author:            "Test, Author",
		Description:       `A small form: with colon, comma and "quote"`,
		Homepage:          "https://example.org/x",
		MinimumAppVersion: "0.27.0",
		ReviewStatus:      "draft",
		Tags:              []string{"icf", "demo"},
	}
	if !reflect.DeepEqual(m, wantManifest) {
		t.Errorf("manifest\n got %#v\nwant %#v", m, wantManifest)
	}

	wantSchema := Schema{
		Format: Format,
		Sections: []Section{
			{
				ID:    "anamnese",
				Title: "Anamnese",
				Parts: []Part{{
					Fields: []Field{{
						Key:         "free",
						Label:       "Freitext",
						Placeholder: `z. B. "zitiert"`,
						Type:        "area",
						Rows:        4,
						Wide:        true,
					}},
				}},
			},
			{
				ID:        "special",
				Title:     "Fachbereich",
				Parts:     []Part{{Title: "Fragebögen", Questionnaires: true}},
				Specialty: true,
			},
		},
	}
	// The second section carries a table part and two chart parts; spell them out
	// where they belong.
	wantSchema.Sections = append([]Section{}, wantSchema.Sections...)
	wantSchema.Sections[0].Parts = append(wantSchema.Sections[0].Parts, Part{
		Title:       "Ziele",
		Collapsible: true,
		Fields:      []Field{{Key: "hint", Label: "Hinweis", Placeholder: "…"}},
		Table: &Table{
			Key: "goals",
			Cols: []Col{
				{Key: "goal", Label: "Ziel"},
				{Key: "baseline", Label: "Ausgang", Type: "number"},
				{Key: "scale", Label: "Skala", Type: "select", Options: []string{"", "0–10", "0–100"}},
				{Key: "sub", Label: "Untergruppe", Type: "select", Options: []string{"", "a", "b"}, DependsOnCol: "scale", DependsValue: "0–10"},
			},
			Match: []string{"goal"},
			Diff:  []string{"baseline"},
		},
	}, Part{Title: "Körperschema", Body: true})
	wantSchema.Symbols = []Symbol{{Key: "pain", Char: "⚡︎", Name: "Schmerz"}}
	wantSchema.Views = []View{{Name: "Vorne", Image: "/static/body/body-front.png", W: 1000, H: 3093}}

	if !reflect.DeepEqual(s, wantSchema) {
		t.Errorf("schema\n got %#v\nwant %#v", s, wantSchema)
	}
}

// TestWriteRoundTrip checks that Write and Parse are inverse to each other.
func TestWriteRoundTrip(t *testing.T) {
	m, s, err := Parse([]byte(demoSource))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var first bytes.Buffer
	if err := Write(&first, m, s); err != nil {
		t.Fatalf("Write: %v", err)
	}
	m2, s2, err := Parse(first.Bytes())
	if err != nil {
		t.Fatalf("Parse(Write): %v", err)
	}
	if !reflect.DeepEqual(m, m2) {
		t.Errorf("manifest changed\n got %#v\nwant %#v", m2, m)
	}
	if !reflect.DeepEqual(s, s2) {
		t.Errorf("schema changed\n got %#v\nwant %#v", s2, s)
	}
	var second bytes.Buffer
	if err := Write(&second, m2, s2); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Errorf("writing twice differs:\nfirst:\n%s\nsecond:\n%s", first.String(), second.String())
	}
}

func TestParseDerivesKeys(t *testing.T) {
	src := `## Anamnese {#anamnese}

### {part}

- Größe der Wohnung
- Größe der Wohnung {#size2}
`
	_, s, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := []string{s.Sections[0].Parts[0].Fields[0].Key, s.Sections[0].Parts[0].Fields[1].Key}
	want := []string{"groesse-der-wohnung", "size2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("keys = %v, want %v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "unknown front matter key",
			src:  "---\nid: x\nkolor: rot\n---\n",
			want: `unknown front matter key "kolor"`,
		},
		{
			name: "unclosed front matter",
			src:  "---\nid: x\n",
			want: "no closing",
		},
		{
			name: "unterminated quote in attributes",
			src:  "## A {#a}\n\n### {part}\n\n- Text {#t ph=\"offen}\n",
			want: "unterminated quoted value",
		},
		{
			name: "untitled part without flag",
			src:  "## A {#a}\n\n### \n\n- Text {#t}\n",
			want: `add the "part" flag`,
		},
		{
			name: "part flag on titled part",
			src:  "## A {#a}\n\n### Titel {part}\n\n- Text {#t}\n",
			want: `only for untitled parts`,
		},
		{
			name: "definition outside a part",
			src:  "## A {#a}\n\n- Text {#t}\n",
			want: "belongs to a part",
		},
		{
			name: "unknown attribute",
			src:  "## A {#a}\n\n### {part}\n\n- Text {#t color=\"rot\"}\n",
			want: `unknown attribute "color"`,
		},
		{
			name: "columns in a field part",
			src:  "## A {#a}\n\n### {part}\n\n#### Spalten\n\n- Spalte {#s}\n",
			want: "only allowed in a table part",
		},
		{
			name: "heading too deep",
			src:  "##### Tief\n",
			want: "heading level 5",
		},
		{
			name: "part without section",
			src:  "### {part}\n\n- Text {#t}\n",
			want: "needs a section",
		},
		{
			name: "bad depends",
			src:  "## A {#a}\n\n### {part}\n\n- Text {#t depends=\"ohne\"}\n",
			want: `expected "key=value"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := Parse([]byte(tc.src))
			if err == nil {
				t.Fatalf("expected an error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err, tc.want)
			}
		})
	}
}
