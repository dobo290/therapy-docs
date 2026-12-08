package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"forge.gpl-nas.de/therapy-docs/internal/template"
)

const testSource = `---
id: demo
name: Demo
version: 1.0.0
profession: physiotherapy
language: de
licence: CC-BY-SA-4.0
author: PhysioBase
description: "A demo form."
minimum_app_version: 0.27.0
review_status: draft
---

# Demo

## Anamnese {#anamnese}

### {part}

- Freitext {#free type="area"}
- Skala {#scale type="select" options="0–10, 0–100"}
`

func TestBuildCheckExport(t *testing.T) {
	dir := t.TempDir()
	repo := template.NewRepo(dir)
	sourcePath, manifestPath, schemaPath := repo.Paths("demo")
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourcePath, []byte(testSource), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"build", dir}); err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, path := range []string{manifestPath, schemaPath, repo.IndexPath()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("build did not write %s: %v", path, err)
		}
	}
	if err := run([]string{"check", dir}); err != nil {
		t.Fatalf("check after build: %v", err)
	}

	// A changed source makes check fail until the generated files follow.
	if err := os.WriteFile(sourcePath, []byte(testSource+"- Zweite Zeile {#second}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"check", dir}); err == nil {
		t.Fatal("check accepted a stale schema.json")
	}
	if err := run([]string{"build", dir}); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if err := run([]string{"check", dir}); err != nil {
		t.Fatalf("check after rebuild: %v", err)
	}

	// Validation stops a build before anything is written.
	if err := os.WriteFile(sourcePath, []byte("---\nid: demo\n---\n\n## A {#a}\n\n### {part}\n\n- X {#x type=\"slider\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", dir}); err == nil {
		t.Fatal("build accepted an invalid source")
	}
	if err := os.WriteFile(sourcePath, []byte(testSource), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", dir}); err != nil {
		t.Fatalf("build: %v", err)
	}

	// export refuses to clobber a source it did not create.
	if err := run([]string{"export", dir}); err == nil {
		t.Fatal("export overwrote an existing source.md")
	}
	if err := run([]string{"export", "-force", dir}); err != nil {
		t.Fatalf("export -force: %v", err)
	}
	if err := os.Remove(sourcePath); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"export", dir}); err != nil {
		t.Fatalf("export after removing source.md: %v", err)
	}
	if err := run([]string{"check", dir}); err != nil {
		t.Fatalf("check after export: %v", err)
	}
}

func TestUnknownCommand(t *testing.T) {
	if err := run([]string{"frobnicate"}); err == nil {
		t.Fatal("accepted an unknown command")
	}
	if err := run(nil); err == nil {
		t.Fatal("accepted an empty command line")
	}
}

const baseSource = `---
id: base
name: Base
version: 1.0.0
profession: physiotherapy
language: en
licence: CC-BY-SA-4.0
author: PhysioBase
description: "A base form."
minimum_app_version: 0.27.0
review_status: draft
---

# Base

## Anamnesis {#anamnesis}

### {part}

- Free text {#free type="area"}
- Scale {#scale type="select" options="low, high"}
`

const translationSource = `---
id: base-de
name: Basis
version: 1.0.0
profession: physiotherapy
language: de
translation_of: base
licence: CC-BY-SA-4.0
author: PhysioBase
description: "Eine Übersetzung."
minimum_app_version: 0.27.0
review_status: draft
---

# Basis

## Anamnese {#anamnesis}

### {part}

- Freitext {#free type="area"}
- Skala {#scale type="select" options="niedrig, hoch"}
`

func writeTemplate(t *testing.T, repo template.Repo, id, source string) {
	t.Helper()
	sourcePath, _, _ := repo.Paths(id)
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTranslationCheck(t *testing.T) {
	dir := t.TempDir()
	repo := template.NewRepo(dir)
	writeTemplate(t, repo, "base", baseSource)
	writeTemplate(t, repo, "base-de", translationSource)

	if err := run([]string{"build", dir}); err != nil {
		t.Fatalf("build: %v", err)
	}
	if err := run([]string{"check", dir}); err != nil {
		t.Fatalf("check with a matching translation: %v", err)
	}

	// A translated key breaks the structure.
	broken := strings.Replace(translationSource, "{#free", "{#frei", 1)
	if err := os.WriteFile(filepath.Join(dir, "assessments", "base-de", "source.md"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"check", dir}); err == nil {
		t.Fatal("check accepted a translation with a different key")
	}

	// A translation of an unknown form is reported.
	if err := os.WriteFile(filepath.Join(dir, "assessments", "base-de", "source.md"), []byte(strings.Replace(translationSource, "translation_of: base", "translation_of: missing", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"check", dir}); err == nil {
		t.Fatal("check accepted a translation of a form that does not exist")
	}
}
