# The source format

Every form is one Markdown file, `assessments/<id>/source.md`. `befundbuild build`
compiles it into `manifest.json` and `schema.json`; `befundbuild check` verifies
that both directions agree. The source is the only file to edit by hand.

The file has three parts:

```markdown
---
id: demo
name: "Demo"
…
---

# Demo

## Anamnese {#anamnese}

### {part}

- Einleitende Frage(n) {#anaIntro type="area" rows=4 wide}
```

## 1. Front matter

The file starts with `---`, a list of `key: value` lines and a closing `---`.
These keys become the manifest:

| Key | Required | Meaning |
|---|---|---|
| `id` | yes | catalogue id, lower case ASCII with dashes, equals the directory name |
| `name` | yes | display name of the form |
| `version` | yes | `MAJOR.MINOR.PATCH` |
| `profession` | yes | `physiotherapy`, `occupational-therapy`, `speech-therapy` … |
| `language` | yes | language of the **content**, e.g. `en` or `de` |
| `translation_of` | no | id of the form this one translates (see §7) |
| `licence` | yes | `CC-BY-SA-4.0` for this repository |
| `author` | yes | who wrote the form |
| `description` | yes | one or two English sentences for the catalogue |
| `homepage` | no | URL of the form or the project |
| `minimum_app_version` | yes | oldest PhysioBase version that can render the form |
| `review_status` | yes | `draft`, `in-review`, `reviewed` or `not-reviewed` |
| `tags` | no | comma separated, lower case |

Values are plain text. A value that contains `:`, `#`, `"`, `\`, or that starts
or ends with a space, must be written in double quotes; `\"` and `\\` are the
only escapes. There are no multi-line values.

## 2. Title

`# Name` is decorative and must equal the manifest `name`; the parser rejects a
mismatch. Sections start at `##`.

## 3. Headings

Headings carry their metadata in a trailing `{…}` block:

| Line | Meaning |
|---|---|
| `## Anamnese {#anamnese}` | section; `#id` is required in the repository templates and is derived from the title when missing |
| `## Chirurgie {#ortho specialty}` | section that is collapsed until it holds data |
| `### Zeitlicher Verlauf` | part with a title |
| `### {part}` | part without a title |
| `### Umfangmessung {collapsible}` | collapsed part |
| `### Schmerz {table="pain"}` | part that holds a table named `pain` |
| `### Körperschema {body}` | the body chart |
| `### Fragebögen {questionnaires}` | the dynamic questionnaires of the knowledge base |
| `#### Felder` | the following definitions are fields (only needed in a table part) |
| `#### Spalten` | the following definitions are table columns |

A part may hold both fields and a table; write the fields first, then
`#### Spalten`. Without a block heading, definitions belong to the part: columns
in a table part, fields otherwise.

## 4. Definitions

Every field and every table column is one list item:

```markdown
- Label {#key type="area" ph="Placeholder" rows=4 wide depends="other=value"}
```

The label is everything before the trailing `{…}`. It may be empty
(`- {#hypAfterAnam type="area"}`) when the part title or the placeholder
already explains the field. The block must be at the end of the line; a label
that itself ends with a brace block would be read as attributes.

| Attribute | Applies to | Meaning |
|---|---|---|
| `#key` | fields, columns, sections, symbols | identifier; derived from the label (see below) when missing |
| `type="…"` | fields, columns | field: `area`, `select`, `check`, `nrs`; default text. column: `number`, `date`, `select`; default text. `text` is accepted as an alias for the default |
| `ph="…"` | fields, columns | placeholder, never on a select |
| `rows=N` | fields | height of a text area, only with `type="area"` |
| `options="a, b, c"` | fields, columns | choices of a select; comma separated, no commas inside a choice |
| `wide` | fields | full width in the layout |
| `depends="key=value"` | fields, columns | show only when the named field (column) has this value |
| `match` | columns | rows of two forms are matched by this column |
| `diff` | columns | this column is compared between two forms |
| `list="dl-tests"` | columns | suggestions from a datalist of the application (not available to external forms) |
| `char="⚡"` | symbols | the character that is stamped on the body chart |
| `image="…"`, `w=N`, `h=N` | views | image of a body chart view and its coordinate size |

### Derived keys

Without `#key`, the key is the label in lower case ASCII: umlauts are
transliterated (`ä`→`ae`), everything else becomes a dash
(`Größe der Wohnung` → `groesse-der-wohnung`). Write keys explicitly in a form
that is shared: the key is what PhysioBase stores, so changing a label must not
change a key. All keys of a form must be unique.

## 5. Symbols and views (body chart)

Two reserved sections at the end, both optional:

```markdown
## Zeichen für das Körperschema {symbols}

- Schmerz {#pain char="⚡"}

## Ansichten des Körperschemas {views}

- Vorne {image="/static/body/body-front.png" w=1000 h=3093}
```

In `{symbols}` the label is the name and `char` the stamp. In `{views}` the
label is the name; `w`/`h` are the image size and serve as SVG `viewBox`.
Their headings are not sections of the form.

## 6. Normalisation

The compiler keeps the source close to the JSON but normalises three details, so
that a generated file and a hand-written one always agree:

1. `type="text"` becomes the empty type, the default of the application.
2. Every select starts with the empty option (the "not chosen" row). The source
   lists only real options; `options="a, b"` compiles to `["", "a", "b"]`. A
   select therefore needs at least one real option.
3. Empty values are omitted from the JSON (no `"Placeholder": ""`, no empty
   arrays). `befundbuild check` compares by value, so this never shows up as a
   difference — but a file reformatted by an editor or an older dump with
   explicit empty values is flagged as out of date.

## 7. Translations

A translation is a separate template, not a variant inside one file. It keeps
every key, type, table and option count of its base form and changes only the
texts:

```markdown
---
id: speech-therapy-icf-de
name: "Logopädischer Befund (ICF-orientiert)"
language: de
translation_of: speech-therapy-icf
…
---
```

Rules:

- the id is free but conventionally `<base>-<lang>`
- `translation_of` names the base form in the same repository
- keys, section ids, part order, field types, `rows`, `wide`, `depends` targets,
  table keys, `match`/`diff`, `list` and the number of options must be identical
- labels, section and part titles, placeholders, option texts and the manifest
  `name`/`description` are translated
- `depends` **values** are option texts, so they are translated too — the
  compiler checks that each one exists within its own form

`befundbuild check` compares every translation with its base form and fails on
any structural difference. That keeps translations interchangeable: the same
record can be rendered in every language that has an edition.

## 8. Rules checked by `befundbuild check`

- manifest: all required keys present, `id` matches the directory, version and
  review status known
- schema: format marker `physiobase-form/1`, at least one section, unique
  section ids, unique field keys across the whole form, unique table keys,
  unique column keys per table
- fields: known types, `rows` only on areas, `options` only on selects,
  `depends` names an existing field of type select or check
- columns: known types, `options` only on selects, `depends` names an existing
  select column of the same table, `match`/`diff` name existing columns
- parts: not empty; `body` and `questionnaires` parts contain nothing else and
  appear at most once per section
- symbols and views: keys and names present, image size positive
- generated files: `manifest.json`, `schema.json` and `index.json` are byte for
  byte what the compiler writes

## 9. Round trip

`Write` and `Parse` are inverse: loading a compiled schema, writing it as
Markdown and parsing it again yields the same value. A test enforces this for
every template in the repository (`go test ./...`), and `physiotherapy-icf`
exists
partly to prove it against a large, real form.

## 10. Limits

- one file per form, no includes
- no multi-line values in the front matter
- labels and placeholders may contain anything except a trailing `{…}` block
- options are comma separated, so an option cannot contain a comma
- no conditional sections, no calculated fields; conditions exist only as
  `depends` between one field and one value
