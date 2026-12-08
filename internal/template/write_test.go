package template

import (
	"bytes"
	"reflect"
	"testing"
)

// TestRepoTemplatesRoundTrip loads every template in this repository, writes it
// back to Markdown and parses the result again. The generated schema must survive
// the trip unchanged: that is the guarantee the format gives contributors.
func TestRepoTemplatesRoundTrip(t *testing.T) {
	repo := NewRepo("../..")
	ids, err := repo.Dirs()
	if err != nil {
		t.Fatalf("Dirs: %v", err)
	}
	if len(ids) == 0 {
		t.Fatal("no templates found")
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			source, err := repo.LoadSource(id)
			if err != nil {
				t.Fatalf("LoadSource: %v", err)
			}
			built, err := repo.LoadBuilt(id)
			if err != nil {
				t.Fatalf("LoadBuilt: %v", err)
			}

			// The committed JSON must be what the source compiles to.
			for _, item := range []struct {
				what string
				a, b any
			}{
				{"manifest", source.Manifest, built.Manifest},
				{"schema", source.Schema, built.Schema},
			} {
				a, err := MarshalJSON(item.a)
				if err != nil {
					t.Fatalf("MarshalJSON: %v", err)
				}
				b, err := MarshalJSON(item.b)
				if err != nil {
					t.Fatalf("MarshalJSON: %v", err)
				}
				equal, err := EqualJSON(a, b)
				if err != nil {
					t.Fatalf("EqualJSON: %v", err)
				}
				if !equal {
					t.Errorf("%s.json does not match source.md", item.what)
				}
			}

			var buf bytes.Buffer
			if err := Write(&buf, source.Manifest, source.Schema); err != nil {
				t.Fatalf("Write: %v", err)
			}
			m2, s2, err := Parse(buf.Bytes())
			if err != nil {
				t.Fatalf("Parse(Write): %v", err)
			}
			if !reflect.DeepEqual(source.Manifest, m2) {
				t.Errorf("manifest changed on the round trip")
			}
			if !reflect.DeepEqual(source.Schema, s2) {
				t.Errorf("schema changed on the round trip")
			}

			var again bytes.Buffer
			if err := Write(&again, m2, s2); err != nil {
				t.Fatalf("Write: %v", err)
			}
			if !bytes.Equal(buf.Bytes(), again.Bytes()) {
				t.Errorf("writing the same template twice differs")
			}

			if problems := Check(source.Manifest, source.Schema); HasErrors(problems) {
				for _, p := range problems {
					t.Errorf("check: %s", p)
				}
			}
		})
	}
}

func TestWriteMinimal(t *testing.T) {
	m := Manifest{
		ID:                "demo",
		Name:              "Demo",
		Version:           "1.0.0",
		Profession:        "physiotherapy",
		Language:          "de",
		Licence:           "CC-BY-SA-4.0",
		Author:            "PhysioBase",
		Description:       "A demo.",
		MinimumAppVersion: "0.27.0",
		ReviewStatus:      "draft",
	}
	s := Schema{Format: Format, Sections: []Section{{
		ID:    "anamnese",
		Title: "Anamnese",
		Parts: []Part{{Fields: []Field{{Key: "free", Label: "Freitext", Type: "area"}}}},
	}}}

	var buf bytes.Buffer
	if err := Write(&buf, m, s); err != nil {
		t.Fatalf("Write: %v", err)
	}
	want := `---
id: demo
name: Demo
version: 1.0.0
profession: physiotherapy
language: de
licence: CC-BY-SA-4.0
author: PhysioBase
description: "A demo."
minimum_app_version: 0.27.0
review_status: draft
---

# Demo

## Anamnese {#anamnese}

### {part}

- Freitext {#free type="area"}
`
	if got := buf.String(); got != want {
		t.Errorf("golden mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}
