# PhysioBase Befundbogen

Source files for complete patient assessment forms (German: *Befundbogen*) that
PhysioBase can load. Each form is written as Markdown, compiled to JSON, and
listed in `index.json`.

A Befundbogen is the **whole form for one patient**: referral, screening,
history, examination, ICF problem analysis, goals, plan and prognosis. It is not
the individual tests and outcome measures from PhysioBase's knowledge base. A
form may contain a table for outcome measures, but that table is only a place to
record values — the tests themselves live in the knowledge base.

## Templates

| ID | Form | Profession | Version | Review status |
|---|---|---|---|---|
| `physio-standard` | Physiotherapeutischer Befund (ICF-orientiert) | physiotherapy | 1.0.0 | not-reviewed |
| `ergo-icf` | Ergotherapeutischer Befund (ICF-orientiert) | occupational-therapy | 0.1.0 | draft |
| `logo-icf` | Logopädischer Befund (ICF-orientiert) | speech-therapy | 0.1.0 | draft |

`index.json` is generated from the manifests, so it is always up to date.

## Build and check

The compiler needs Go 1.27 or newer and no third-party dependencies:

```sh
go run ./cmd/befundbuild build   # source.md -> manifest.json, schema.json, index.json
go run ./cmd/befundbuild check   # validate sources and prove that the JSON is current
```

`check` fails when a generated file no longer matches its source, when a field
key is duplicated, when a `depends` points nowhere, or when a manifest field is
missing. Both commands are also available through `make build` and `make check`.

## Layout

```
assessments/<id>/source.md       the form (source of truth, Markdown)
assessments/<id>/manifest.json   generated: id, name, version, licence, tags …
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
name: "Minimaler Befund"
version: 0.1.0
profession: physiotherapy
language: de
licence: CC-BY-SA-4.0
author: "Your Name"
description: "A minimal example."
minimum_app_version: 0.27.0
review_status: draft
---

# Minimaler Befund

## Anamnese {#anamnese}

### {part}

- Einleitende Frage(n) {#anaIntro type="area" rows=4 wide}

## Therapieplan {#plan}

### {part}

- Plan {#plan type="area" rows=4 wide}
```

`### {part}` marks a part without a title. Field definitions are list items:
label, then an attribute block with the key (`#anaIntro`), the type, a
placeholder, the height of a text area and so on. Tables are declared as parts
with `table=` and their columns are definitions of the same shape.
`docs/format.md` documents every attribute.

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

PhysioBase itself is in early development. It plans to install templates from a
file, a URL or a git repository; until then the compiled JSON is the transfer
format.
