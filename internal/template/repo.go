package template

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Repo is a checked-out template repository. The layout is fixed:
//
//	assessments/<id>/source.md      source of truth
//	assessments/<id>/manifest.json  generated
//	assessments/<id>/schema.json    generated
//	index.json                      generated
type Repo struct {
	Root string
}

// Template is one template together with its metadata.
type Template struct {
	ID       string
	Dir      string
	Manifest Manifest
	Schema   Schema
}

// NewRepo returns a repository rooted at root.
func NewRepo(root string) Repo { return Repo{Root: root} }

// AssessmentsDir is where the templates live.
func (r Repo) AssessmentsDir() string { return filepath.Join(r.Root, "assessments") }

// Dirs lists the template directories by name, sorted.
func (r Repo) Dirs() ([]string, error) {
	entries, err := os.ReadDir(r.AssessmentsDir())
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", r.AssessmentsDir(), err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out, nil
}

// Paths returns the three files of one template.
func (r Repo) Paths(id string) (source, manifest, schema string) {
	dir := filepath.Join(r.AssessmentsDir(), id)
	return filepath.Join(dir, "source.md"), filepath.Join(dir, "manifest.json"), filepath.Join(dir, "schema.json")
}

// IndexPath is the generated catalogue at the repository root.
func (r Repo) IndexPath() string { return filepath.Join(r.Root, "index.json") }

// RelPath is the path of a template as it appears in the catalogue.
func (r Repo) RelPath(id string) string { return "assessments/" + id }

// LoadSource parses assessments/<id>/source.md.
func (r Repo) LoadSource(id string) (Template, error) {
	sourcePath, _, _ := r.Paths(id)
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return Template{}, err
	}
	m, s, err := Parse(data)
	if err != nil {
		return Template{}, fmt.Errorf("%s: %w", sourcePath, err)
	}
	return Template{ID: id, Dir: filepath.Dir(sourcePath), Manifest: m, Schema: s}, nil
}

// LoadBuilt reads the generated manifest.json and schema.json of a template. It
// refuses unknown fields so a stale generator cannot silently drop data.
func (r Repo) LoadBuilt(id string) (Template, error) {
	_, manifestPath, schemaPath := r.Paths(id)
	var m Manifest
	if err := decodeFile(manifestPath, &m); err != nil {
		return Template{}, err
	}
	var s Schema
	if err := decodeFile(schemaPath, &s); err != nil {
		return Template{}, err
	}
	return Template{ID: id, Dir: filepath.Dir(manifestPath), Manifest: m, Schema: s}, nil
}

// LoadIndex reads index.json.
func (r Repo) LoadIndex() (Index, error) {
	var idx Index
	if err := decodeFile(r.IndexPath(), &idx); err != nil {
		return Index{}, err
	}
	return idx, nil
}

// BuildIndex reads every manifest and generated schema and assembles the
// catalogue.
func (r Repo) BuildIndex() (Index, error) {
	ids, err := r.Dirs()
	if err != nil {
		return Index{}, err
	}
	entries := make([]IndexEntry, 0, len(ids))
	for _, id := range ids {
		t, err := r.LoadBuilt(id)
		if err != nil {
			return Index{}, err
		}
		entries = append(entries, Entry(r.RelPath(id), t.Manifest, t.Schema))
	}
	return NewIndex(entries), nil
}

func decodeFile(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// WriteFileIfChanged writes data unless the file already holds exactly that
// content, and reports whether it wrote.
func WriteFileIfChanged(path string, data []byte) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return false, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	// Generated files are meant to be read and committed; the modes match what
	// git stores (0644) and what a checkout creates (0755).
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // repository files, no secrets
		return false, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil { //nolint:gosec // repository files, no secrets
		return false, err
	}
	return true, nil
}
