# Therapy Docs

Source files for complete patient assessment forms that PhysioBase can load.
Each form is written as Markdown, compiled to JSON, and listed in `index.json`.

A form is the **whole document for one patient** — referral, screening, history,
examination, ICF problem analysis, goals, plan and prognosis. It is not the
individual tests and outcome measures from PhysioBase's knowledge base. A form
may contain a table where such values are recorded; the instruments themselves
live in the application.

The repository is language-neutral: every form declares its `language`, and a
form can be translated by adding an edition that keeps the same keys. The
primary editions here are English, with German editions of the two new forms.

## Templates

| ID | Form | Language | Profession | Version | Review status |
|---|---|---|---|---|---|
| `physiotherapy-icf` | Physiotherapeutischer Befund (ICF-orientiert) | de | physiotherapy | 1.0.0 | not-reviewed |
| `occupational-therapy-icf` | Occupational Therapy Assessment (ICF-oriented) | en | occupational-therapy | 0.1.0 | draft |
| `occupational-therapy-icf-de` | Ergotherapeutischer Befund (ICF-orientiert) | de | occupational-therapy | 0.1.0 | draft |
| `speech-therapy-icf` | Speech and Language Therapy Assessment (ICF-oriented) | en | speech-therapy | 0.1.0 | draft |
| `speech-therapy-icf-de` | Logopädischer Befund (ICF-orientiert) | de | speech-therapy | 0.1.0 | draft |

`index.json` is generated from the manifests, so it is always up to date.
`docs/forms.md` describes every form: who it is for, what it covers and how far
its clinical review has come. `physiotherapy-icf` is the form built into
PhysioBase (German); an English edition is a welcome contribution.

## Build and check

The compiler needs Go 1.27 or newer and no third-party dependencies:

```sh
go run ./cmd/befundbuild build   # source.md -> manifest.json, schema.json, index.json
go run ./cmd/befundbuild check   # validate sources and prove that the JSON is current
```

`check` fails when a generated file no longer matches its source, when a field
key is duplicated, when a `depends` points nowhere, when a translation has a
different structure than its base form, or when a manifest field is missing.
Both commands are also available through `make build` and `make check`.

## Layout

```
assessments/<id>/source.md       the form (source of truth, Markdown)
assessments/<id>/manifest.json   generated: id, name, version, language, licence, tags …
assessments/<id>/schema.json     generated: sections, fields, tables, symbols, views
index.json                       generated: catalogue of all templates
cmd/befundbuild                  the compiler
internal/template                parser, writer, validator, repository layout
docs/format.md                   the file format in detail
schema/                          JSON Schema for the generated files
```

## Writing a form

A form is a text file a clinician can read. The smallest useful example:

```markdown
---
id: minimal
name: "Minimal Assessment"
version: 0.1.0
profession: physiotherapy
language: en
licence: CC-BY-SA-4.0
author: "Your Name"
description: "A minimal example."
minimum_app_version: 0.27.0
review_status: draft
---

# Minimal Assessment

## History {#history}

### {part}

- Opening question(s) {#anaIntro type="area" rows=4 wide}

## Treatment plan {#plan}

### {part}

- Plan {#plan type="area" rows=4 wide}
```

`### {part}` marks a part without a title. Field definitions are list items:
label, then an attribute block with the key (`#anaIntro`), the type, a
placeholder, the height of a text area and so on. Tables are declared as parts
with `table=` and their columns are definitions of the same shape.
`docs/format.md` documents every attribute.

### Translations

A translation is a form of its own with the same keys and structure, a different
`language`, and `translation_of` pointing at the base form:

```markdown
---
id: minimal-de
name: "Minimaler Befund"
language: de
translation_of: minimal
…
---
```

Only labels, titles, placeholders and the text of options change. `check`
compares the two structures and fails when a key, type, table or option count
differs — so data stays interchangeable between languages.

Run `make build` and `make check` before committing. `CONTRIBUTING.md` describes
the content rules: original content only, no copyrighted or licensed forms, no
McKenzie/MDT material.

## Licences

- The **content** under `assessments/` is licensed under
  [CC BY-SA 4.0](LICENSES/CC-BY-SA-4.0.txt). Each manifest states the licence of
  its form.
- The **code** (compiler, tests, build configuration) is licensed under
  [AGPL-3.0-only](LICENSES/AGPL-3.0-only.txt).

See `LICENSE` for the exact split.

## Status

Forms are reviewed in three steps, recorded in `review_status`:
`draft` → `in-review` → `reviewed`. `not-reviewed` is used for content that was
carried over from elsewhere without a clinical review.

PhysioBase itself is in early development. It plans to install forms from a
file, a URL or a git repository; until then the compiled JSON is the transfer
format.
