// Command befundbuild compiles the Markdown sources of the assessment forms into
// the JSON that PhysioBase loads, and checks that the generated files are
// current.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"

	"forge.gpl-nas.de/therapy-docs/internal/template"
)

const usage = `usage: befundbuild <command> [flags] [root]

Commands:
  build   compile every assessments/<id>/source.md to manifest.json, schema.json
          and the catalogue index.json
  export  write source.md from an existing manifest.json and schema.json
          (bootstrap only; -force overwrites)
  check   verify sources, generated files and the catalogue; exits non-zero on
          the first failing template

The default root is the current directory.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "befundbuild: "+err.Error())
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		return errors.New("no command given")
	}
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	force := fs.Bool("force", false, "overwrite an existing source.md (export only)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: befundbuild %s [root]", cmd)
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	repo := template.NewRepo(root)

	switch cmd {
	case "build":
		return build(repo)
	case "export":
		return export(repo, *force)
	case "check":
		return check(repo)
	case "help":
		fmt.Println(usage)
		return nil
	default:
		fmt.Fprintln(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func build(r template.Repo) error {
	ids, err := r.Dirs()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("no templates found in %s", r.AssessmentsDir())
	}
	entries := make([]template.IndexEntry, 0, len(ids))
	for _, id := range ids {
		t, err := r.LoadSource(id)
		if err != nil {
			return err
		}
		if t.Manifest.ID != id {
			return fmt.Errorf("%s: manifest id %q does not match the directory name", id, t.Manifest.ID)
		}
		problems := template.Check(t.Manifest, t.Schema)
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "%s: %s\n", id, p)
		}
		if template.HasErrors(problems) {
			return fmt.Errorf("%s: validation failed, nothing written", id)
		}
		manifestData, err := template.MarshalJSON(t.Manifest)
		if err != nil {
			return err
		}
		schemaData, err := template.MarshalJSON(t.Schema)
		if err != nil {
			return err
		}
		_, manifestPath, schemaPath := r.Paths(id)
		changed, err := template.WriteFileIfChanged(manifestPath, manifestData)
		if err != nil {
			return err
		}
		schemaChanged, err := template.WriteFileIfChanged(schemaPath, schemaData)
		if err != nil {
			return err
		}
		sections, fields := template.Counts(t.Schema)
		fmt.Printf("build  %-18s %2d sections, %3d fields  %s\n", id, sections, fields, changedLabel(changed || schemaChanged))
		entries = append(entries, template.Entry(r.RelPath(id), t.Manifest, t.Schema))
	}
	idx := template.NewIndex(entries)
	indexData, err := template.MarshalJSON(idx)
	if err != nil {
		return err
	}
	changed, err := template.WriteFileIfChanged(r.IndexPath(), indexData)
	if err != nil {
		return err
	}
	fmt.Printf("build  %-18s %2d templates           %s\n", "index.json", len(entries), changedLabel(changed))
	return nil
}

func export(r template.Repo, force bool) error {
	ids, err := r.Dirs()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("no templates found in %s", r.AssessmentsDir())
	}
	for _, id := range ids {
		sourcePath, _, _ := r.Paths(id)
		//nolint:gosec // sourcePath is built from the repository root the caller passed.
		if _, err := os.Stat(sourcePath); err == nil && !force {
			return fmt.Errorf("%s already exists, use -force to overwrite", sourcePath)
		}
		t, err := r.LoadBuilt(id)
		if err != nil {
			return err
		}
		if t.Manifest.ID != id {
			return fmt.Errorf("%s: manifest id %q does not match the directory name", id, t.Manifest.ID)
		}
		problems := template.Check(t.Manifest, t.Schema)
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "%s: %s\n", id, p)
		}
		if template.HasErrors(problems) {
			return fmt.Errorf("%s: validation failed, nothing written", id)
		}
		var buf bytes.Buffer
		if err := template.Write(&buf, t.Manifest, t.Schema); err != nil {
			return err
		}
		changed, err := template.WriteFileIfChanged(sourcePath, buf.Bytes())
		if err != nil {
			return err
		}
		fmt.Printf("export %-18s %s\n", id, changedLabel(changed))
	}
	return nil
}

func check(r template.Repo) error {
	ids, err := r.Dirs()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("no templates found in %s", r.AssessmentsDir())
	}
	failed := 0
	fail := func(format string, args ...any) {
		failed++
		fmt.Printf("FAIL   %s\n", fmt.Sprintf(format, args...))
	}

	sources := make(map[string]template.Template, len(ids))
	for _, id := range ids {
		t, err := r.LoadSource(id)
		if err != nil {
			fail("%s: %v", id, err)
			continue
		}
		sources[id] = t
		if t.Manifest.ID != id {
			fail("%s: manifest id %q does not match the directory name", id, t.Manifest.ID)
		}
		for _, p := range template.Check(t.Manifest, t.Schema) {
			if p.Severity == template.Error {
				fail("%s: %s", id, p)
			} else {
				fmt.Printf("warn   %s: %s\n", id, p)
			}
		}
	}

	// Translations must keep the structure of their base form.
	for _, id := range ids {
		t, ok := sources[id]
		if !ok || t.Manifest.TranslationOf == "" {
			continue
		}
		base, ok := sources[t.Manifest.TranslationOf]
		if !ok {
			fail("%s: translation of %q, which is not a template in this repository", id, t.Manifest.TranslationOf)
			continue
		}
		if base.Manifest.Language == t.Manifest.Language {
			fmt.Printf("warn   %s: translation and base form both declare language %q\n", id, base.Manifest.Language)
		}
		for _, diff := range template.CompareStructure(base.Schema, t.Schema) {
			fail("%s: translation of %s differs: %s", id, base.ID, diff)
		}
	}

	for _, id := range ids {
		t, ok := sources[id]
		if !ok {
			continue
		}
		built, err := r.LoadBuilt(id)
		if err != nil {
			fail("%s: %v (run befundbuild build)", id, err)
			continue
		}
		if err := verifyBuilt(r, id, t, built); err != nil {
			fail("%s: %v (run befundbuild build)", id, err)
		}
		sections, fields := template.Counts(t.Schema)
		fmt.Printf("ok     %-26s %2d sections, %3d fields\n", id, sections, fields)
	}

	idx, err := r.BuildIndex()
	if err != nil {
		fail("catalogue: %v", err)
	} else if err := verifyGenerated(r.IndexPath(), idx); err != nil {
		fail("%v (run befundbuild build)", err)
	} else {
		fmt.Printf("ok     %-26s %2d templates\n", "index.json", len(idx.Templates))
	}

	if failed > 0 {
		return fmt.Errorf("%d problem(s) found", failed)
	}
	return nil
}

func verifyBuilt(r template.Repo, id string, source, built template.Template) error {
	_, manifestPath, schemaPath := r.Paths(id)
	for _, item := range []struct {
		what string
		path string
		got  any
		want any
	}{
		{"manifest.json", manifestPath, built.Manifest, source.Manifest},
		{"schema.json", schemaPath, built.Schema, source.Schema},
	} {
		gotData, err := template.MarshalJSON(item.got)
		if err != nil {
			return err
		}
		wantData, err := template.MarshalJSON(item.want)
		if err != nil {
			return err
		}
		equal, err := template.EqualJSON(gotData, wantData)
		if err != nil {
			return err
		}
		if !equal {
			return fmt.Errorf("%s does not match source.md", item.what)
		}
		if err := sameFormatting(item.path, wantData); err != nil {
			return err
		}
	}
	return nil
}

func verifyGenerated(path string, v any) error {
	data, err := template.MarshalJSON(v)
	if err != nil {
		return err
	}
	return sameFormatting(path, data)
}

// sameFormatting reports whether the file holds exactly the generated bytes.
func sameFormatting(path string, want []byte) error {
	//nolint:gosec // path is a file of the repository the caller passed.
	got, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("%s is out of date", path)
	}
	return nil
}

func changedLabel(changed bool) string {
	if changed {
		return "written"
	}
	return "unchanged"
}
