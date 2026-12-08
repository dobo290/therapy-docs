package template

import "sort"

// Counts returns the number of sections and of fields plus table columns.
func Counts(s Schema) (sections, fields int) {
	for _, sec := range s.Sections {
		for _, part := range sec.Parts {
			fields += len(part.Fields)
			if part.Table != nil {
				fields += len(part.Table.Cols)
			}
		}
	}
	return len(s.Sections), fields
}

// Entry turns a manifest and its compiled schema into one catalogue row. path is
// the directory inside the repository, for example "assessments/occupational-therapy-icf".
func Entry(path string, m Manifest, s Schema) IndexEntry {
	sections, fields := Counts(s)
	return IndexEntry{
		ID:            m.ID,
		Name:          m.Name,
		Version:       m.Version,
		Profession:    m.Profession,
		Language:      m.Language,
		TranslationOf: m.TranslationOf,
		Licence:       m.Licence,
		Author:        m.Author,
		Description:   m.Description,
		ReviewStatus:  m.ReviewStatus,
		Tags:          m.Tags,
		Path:          path,
		Sections:      sections,
		Fields:        fields,
	}
}

// NewIndex sorts the entries by id and wraps them into the catalogue format.
func NewIndex(entries []IndexEntry) Index {
	sorted := append([]IndexEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	return Index{Format: IndexFormat, Templates: sorted}
}
