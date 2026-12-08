package template

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEqualJSON(t *testing.T) {
	equal := []struct{ a, b string }{
		{`{"a":[]}`, `{}`},
		{`{"a":null}`, `{}`},
		{`{"a":{}}`, `{}`},
		{`{"a":[]}`, `{"a":null}`},
		{`{"a":[1,2]}`, `{"a":[1,2]}`},
		{`{"a":0}`, `{"a":0}`},
	}
	for _, tc := range equal {
		ok, err := EqualJSON([]byte(tc.a), []byte(tc.b))
		if err != nil || !ok {
			t.Errorf("EqualJSON(%s, %s) = %v, %v; want true", tc.a, tc.b, ok, err)
		}
	}
	different := []struct{ a, b string }{
		{`{"a":""}`, `{}`},
		{`{"a":[1]}`, `{"a":[2]}`},
		{`{"a":"x"}`, `{"a":"y"}`},
		{`{"a":false}`, `{}`},
	}
	for _, tc := range different {
		ok, err := EqualJSON([]byte(tc.a), []byte(tc.b))
		if err != nil || ok {
			t.Errorf("EqualJSON(%s, %s) = %v, %v; want false", tc.a, tc.b, ok, err)
		}
	}
	if _, err := EqualJSON([]byte(`{`), []byte(`{}`)); err == nil {
		t.Error("EqualJSON accepted broken JSON")
	}
}

func TestMarshalJSON(t *testing.T) {
	data, err := MarshalJSON(Field{Key: "k", Label: "a < b & c"})
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	if want := "{\n  \"Key\": \"k\",\n  \"Label\": \"a < b & c\"\n}\n"; string(data) != want {
		t.Errorf("MarshalJSON = %q, want %q", data, want)
	}
}

func TestWriteFileIfChanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "file.txt")
	wrote, err := WriteFileIfChanged(path, []byte("eins\n"))
	if err != nil || !wrote {
		t.Fatalf("first write = %v, %v", wrote, err)
	}
	wrote, err = WriteFileIfChanged(path, []byte("eins\n"))
	if err != nil || wrote {
		t.Fatalf("second write = %v, %v", wrote, err)
	}
	wrote, err = WriteFileIfChanged(path, []byte("zwei\n"))
	if err != nil || !wrote {
		t.Fatalf("third write = %v, %v", wrote, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "zwei\n" {
		t.Fatalf("content = %q, %v", data, err)
	}
	// A directory in the way must be reported, not silently ignored.
	if _, err := WriteFileIfChanged(dir, []byte("x")); err == nil {
		t.Error("expected an error when the target is a directory")
	}
}

func TestLoadBuiltRejectsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	repo := NewRepo(dir)
	templateDir := filepath.Join(repo.AssessmentsDir(), "demo")
	if err := os.MkdirAll(templateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(templateDir, "manifest.json"), []byte(`{"id":"demo","unexpected":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.LoadBuilt("demo"); err == nil {
		t.Error("LoadBuilt accepted a manifest with an unknown field")
	}
}

func TestNewRepoPaths(t *testing.T) {
	r := NewRepo("/tmp/repo")
	source, manifest, schema := r.Paths("demo")
	if source != "/tmp/repo/assessments/demo/source.md" ||
		manifest != "/tmp/repo/assessments/demo/manifest.json" ||
		schema != "/tmp/repo/assessments/demo/schema.json" {
		t.Errorf("Paths = %q, %q, %q", source, manifest, schema)
	}
	if !reflect.DeepEqual(r.RelPath("demo"), "assessments/demo") {
		t.Errorf("RelPath = %q", r.RelPath("demo"))
	}
}
