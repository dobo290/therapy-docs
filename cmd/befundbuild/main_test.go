package main

import (
	"os"
	"path/filepath"
	"testing"

	"forge.gpl-nas.de/physiobase-befundbogen/internal/template"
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
