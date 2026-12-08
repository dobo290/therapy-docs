package template

import (
	"reflect"
	"testing"
)

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Ärztl. Diagnose":         "aerztl-diagnose",
		"Größe der Wohnung":       "groesse-der-wohnung",
		"Schmerz (NRS 0–10)":      "schmerz-nrs-0-10",
		"  viele   Leerzeichen  ": "viele-leerzeichen",
		"Übergang":                "uebergang",
		"Straße":                  "strasse",
		"":                        "",
		"---":                     "",
		"ICF":                     "icf",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseAttrs(t *testing.T) {
	got, err := parseAttrs(`#key type="area" ph="z. B. \"zitiert\" \\ Text" rows=4 wide`)
	if err != nil {
		t.Fatalf("parseAttrs: %v", err)
	}
	want := []attr{
		{Name: "#key"},
		{Name: "type", Value: "area", ValueSet: true},
		{Name: "ph", Value: `z. B. "zitiert" \ Text`, ValueSet: true},
		{Name: "rows", Value: "4", ValueSet: true},
		{Name: "wide"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseAttrs\n got %#v\nwant %#v", got, want)
	}

	for _, broken := range []string{`a=`, `a="offen`, `=x`, `a="x" a="y"`} {
		if _, err := newAttrSet(broken); err == nil {
			t.Errorf("newAttrSet(%q) accepted invalid input", broken)
		}
	}
}

func TestSplitAttrBlock(t *testing.T) {
	cases := []struct {
		in         string
		text, attr string
		ok         bool
	}{
		{"Titel {#id}", "Titel", "#id", true},
		{"{#id}", "", "#id", true},
		{"Titel", "Titel", "", false},
		// A trailing block is always read as attributes; a label that ends with
		// braces would need to be written differently (see docs/format.md).
		{"Kopf {vorn}", "Kopf", "vorn", true},
		{"Titel {#id fiber=1}", "Titel", "#id fiber=1", true},
		{"Titel  {#id}  ", "Titel", "#id", true},
		{"a {b} c}", "a {b} c}", "", false},
	}
	for _, tc := range cases {
		text, attr, ok := splitAttrBlock(tc.in)
		if text != tc.text || attr != tc.attr || ok != tc.ok {
			t.Errorf("splitAttrBlock(%q) = %q, %q, %v; want %q, %q, %v", tc.in, text, attr, ok, tc.text, tc.attr, tc.ok)
		}
	}
}

func TestHeading(t *testing.T) {
	cases := []struct {
		in    string
		level int
		rest  string
		ok    bool
	}{
		{"# Titel", 1, "Titel", true},
		{"## A {#a}", 2, "A {#a}", true},
		{"###", 3, "", true},
		{"#hashtag", 0, "", false},
		{"####### sieben", 0, "", false},
		{"Text", 0, "", false},
	}
	for _, tc := range cases {
		level, rest, ok := heading(tc.in)
		if level != tc.level || rest != tc.rest || ok != tc.ok {
			t.Errorf("heading(%q) = %d, %q, %v; want %d, %q, %v", tc.in, level, rest, ok, tc.level, tc.rest, tc.ok)
		}
	}
}

func TestAttrWriter(t *testing.T) {
	var a attrWriter
	a.key("diag")
	a.str("ph", `mit "Zitat"`)
	a.num("rows", 4)
	a.flag("wide", true)
	if got, want := a.String(), ` {#diag ph="mit \"Zitat\"" rows=4 wide}`; got != want {
		t.Errorf("attrWriter = %q, want %q", got, want)
	}
	var empty attrWriter
	if got := empty.String(); got != "" {
		t.Errorf("empty attrWriter = %q", got)
	}
}

func TestOptionsAndDepends(t *testing.T) {
	if got, want := splitOptions(""), ([]string)(nil); !reflect.DeepEqual(got, want) {
		t.Errorf("splitOptions(%q) = %v", "", got)
	}
	if got, want := splitOptions("a, b ,, c"), []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("splitOptions = %v", got)
	}
	if got, want := withEmptyOption([]string{"a"}), []string{"", "a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("withEmptyOption = %v", got)
	}
	if got, want := realOptions([]string{"", "a"}), []string{"a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("realOptions = %v", got)
	}

	key, value, err := splitDepends("scale=0–10")
	if err != nil || key != "scale" || value != "0–10" {
		t.Errorf("splitDepends = %q, %q, %v", key, value, err)
	}
	for _, broken := range []string{"ohne", "=x", "x="} {
		if _, _, err := splitDepends(broken); err == nil {
			t.Errorf("splitDepends(%q) accepted", broken)
		}
	}
}

func TestScalarTrailingSpace(t *testing.T) {
	if got, want := scalar("xxx "), `"xxx "`; got != want {
		t.Errorf("scalar = %q, want %q", got, want)
	}
}

func TestScalar(t *testing.T) {
	cases := map[string]string{
		"physio-standard":       "physio-standard",
		"0.27.0":                "0.27.0",
		"CC-BY-SA-4.0":          "CC-BY-SA-4.0",
		"Demo":                  "Demo",
		"":                      `""`,
		"Mit Leerzeichen":       `"Mit Leerzeichen"`,
		`Mit "Zitat"`:           `"Mit \"Zitat\""`,
		"A: B":                  `"A: B"`,
		"https://example.org/x": `"https://example.org/x"`,
		"Ärztlicher Befund":     `"Ärztlicher Befund"`,
	}
	for in, want := range cases {
		if got := scalar(in); got != want {
			t.Errorf("scalar(%q) = %q, want %q", in, got, want)
		}
	}
}
