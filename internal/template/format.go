package template

import (
	"fmt"
	"strings"
)

// Format is the value of the compiled schema's "format" field. A reader must
// refuse a file that does not carry this exact string.
const Format = "physiobase-befund/1"

// IndexFormat is the same marker for the catalogue.
const IndexFormat = "physiobase-befund-index/1"

// attr is one token of an attribute block: a bare flag or a name with a value.
type attr struct {
	Name     string
	Value    string
	ValueSet bool
}

// parseAttrs splits the inside of a `{…}` block into tokens. Values are either
// double quoted (with \" and \\ escapes) or run up to the next whitespace.
func parseAttrs(s string) ([]attr, error) {
	var out []attr
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '=' {
			i++
		}
		name := s[start:i]
		if name == "" {
			return nil, fmt.Errorf("empty attribute name")
		}
		a := attr{Name: name}
		if i < len(s) && s[i] == '=' {
			i++
			if i >= len(s) {
				return nil, fmt.Errorf("attribute %q has no value", name)
			}
			if s[i] == '"' {
				i++
				var b strings.Builder
				closed := false
				for ; i < len(s); i++ {
					switch c := s[i]; {
					case c == '\\' && i+1 < len(s):
						i++
						b.WriteByte(s[i])
					case c == '"':
						i++
						closed = true
					default:
						b.WriteByte(c)
					}
					if closed {
						break
					}
				}
				if !closed {
					return nil, fmt.Errorf("attribute %q: unterminated quoted value", name)
				}
				a.Value = b.String()
			} else {
				vs := i
				for i < len(s) && s[i] != ' ' && s[i] != '\t' {
					i++
				}
				a.Value = s[vs:i]
			}
			a.ValueSet = true
		}
		out = append(out, a)
	}
	return out, nil
}

// attrSet is a parsed attribute block with a lookup for the key attribute.
type attrSet struct {
	flags map[string]bool
	vals  map[string]string
	names []string
	key   string
}

// newAttrSet parses the content of an attribute block. The key attribute is
// spelled `#key` (also used as `#id` for sections).
func newAttrSet(content string) (*attrSet, error) {
	tokens, err := parseAttrs(content)
	if err != nil {
		return nil, err
	}
	as := &attrSet{flags: map[string]bool{}, vals: map[string]string{}}
	for _, a := range tokens {
		if _, seen := as.vals[a.Name]; seen {
			return nil, fmt.Errorf("attribute %q given twice", a.Name)
		}
		if as.flags[a.Name] {
			return nil, fmt.Errorf("attribute %q given twice", a.Name)
		}
		as.names = append(as.names, a.Name)
		if a.ValueSet {
			as.vals[a.Name] = a.Value
			continue
		}
		as.flags[a.Name] = true
		if !strings.HasPrefix(a.Name, "#") {
			continue
		}
		if as.key != "" {
			return nil, fmt.Errorf("only one key attribute is allowed")
		}
		as.key = strings.TrimPrefix(a.Name, "#")
		if as.key == "" {
			return nil, fmt.Errorf("empty key attribute")
		}
	}
	return as, nil
}

// allow rejects unknown attributes and attributes of the wrong kind. The key
// attribute is always allowed and ignored here.
func (as *attrSet) allow(flagNames, valueNames []string) error {
	okFlag := func(n string) bool { return contains(flagNames, n) }
	okValue := func(n string) bool { return contains(valueNames, n) }
	for _, n := range as.names {
		if strings.HasPrefix(n, "#") {
			continue
		}
		if as.flags[n] && !okFlag(n) {
			return fmt.Errorf("unknown attribute %q", n)
		}
		if _, isValue := as.vals[n]; isValue && !okValue(n) {
			return fmt.Errorf("unknown attribute %q", n)
		}
	}
	return nil
}

func (as *attrSet) flag(name string) bool { return as.flags[name] }

func (as *attrSet) value(name string) string { return as.vals[name] }

func (as *attrSet) hasValue(name string) bool {
	_, ok := as.vals[name]
	return ok
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// splitAttrBlock separates trailing `{…}` attributes from the text before them.
// The block must end the line; a space (or nothing) precedes the opening brace.
func splitAttrBlock(s string) (text, content string, ok bool) {
	s = strings.TrimRight(s, " \t")
	if !strings.HasSuffix(s, "}") {
		return s, "", false
	}
	i := strings.LastIndex(s, "{")
	if i < 0 {
		return s, "", false
	}
	if i > 0 && s[i-1] != ' ' && s[i-1] != '\t' {
		return s, "", false
	}
	inner := s[i+1 : len(s)-1]
	if strings.ContainsAny(inner, "{}") {
		return s, "", false
	}
	return strings.TrimSpace(s[:i]), strings.TrimSpace(inner), true
}

// heading splits an ATX heading into level and text. ok is false when the line
// is not a heading at all.
func heading(line string) (level int, rest string, ok bool) {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n < 1 || n > 6 {
		return 0, "", false
	}
	if n < len(line) && line[n] != ' ' && line[n] != '\t' {
		return 0, "", false
	}
	return n, strings.TrimSpace(line[n:]), true
}

// headingText splits heading text from its attribute block.
func headingText(rest string) (text string, as *attrSet, err error) {
	text, content, ok := splitAttrBlock(rest)
	as = &attrSet{flags: map[string]bool{}, vals: map[string]string{}}
	if !ok {
		return strings.TrimSpace(text), as, nil
	}
	as, err = newAttrSet(content)
	if err != nil {
		return "", nil, err
	}
	return strings.TrimSpace(text), as, nil
}

var umlauts = strings.NewReplacer(
	"ä", "ae", "ö", "oe", "ü", "ue",
	"Ä", "Ae", "Ö", "Oe", "Ü", "Ue",
	"ß", "ss",
)

// Slug turns a title into a lower-case, ASCII-only identifier. Used for keys
// that the source does not spell out.
func Slug(s string) string {
	s = umlauts.Replace(s)
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + 32)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// splitOptions splits a comma separated option list. Whitespace is trimmed and
// empty entries are dropped.
func splitOptions(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitDepends reads `field=value`.
func splitDepends(v string) (key, value string, err error) {
	key, value, found := strings.Cut(v, "=")
	if !found || key == "" || value == "" {
		return "", "", fmt.Errorf("expected \"key=value\", got %q", v)
	}
	return key, value, nil
}

// quoteParam escapes a value for a double-quoted attribute.
func quoteParam(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// attrWriter collects attributes for one line.
type attrWriter struct {
	parts []string
}

func (w *attrWriter) key(k string) {
	if k != "" {
		w.parts = append(w.parts, "#"+k)
	}
}

func (w *attrWriter) flag(name string, set bool) {
	if set {
		w.parts = append(w.parts, name)
	}
}

func (w *attrWriter) str(name, value string) {
	if value != "" {
		w.parts = append(w.parts, name+`="`+quoteParam(value)+`"`)
	}
}

func (w *attrWriter) num(name string, n int) {
	if n != 0 {
		w.parts = append(w.parts, fmt.Sprintf("%s=%d", name, n))
	}
}

func (w *attrWriter) String() string {
	if len(w.parts) == 0 {
		return ""
	}
	return " {" + strings.Join(w.parts, " ") + "}"
}
