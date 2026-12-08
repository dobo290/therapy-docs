# Next steps — Befundbogen repository

Working state as of 08.12.2026. Delete this file once the repository is published
and the first forms are reviewed.

## Scope (settled)

This repository holds **complete assessment forms** (Befundbogen) for PhysioBase:
one Markdown source per form, compiled to JSON. It does **not** hold the tests,
questionnaires and outcome measures of the knowledge base — a form only has a
table where such values are recorded.

## What exists

```
assessments/physio-standard/   built-in form of PhysioBase (19 sections, 146 fields incl. columns)
assessments/ergo-icf/          occupational therapy, ICF-oriented (new, 15 sections)
assessments/logo-icf/          speech and language therapy, ICF-oriented (new, 17 sections)
cmd/befundbuild                build / export / check
internal/template              parser, writer, validator, repo layout, catalogue
docs/format.md                 format specification
schema/                        JSON Schema for manifest, compiled form and catalogue
```

- Format marker `physiobase-befund/1`, catalogue marker
  `physiobase-befund-index/1`.
- Round trip proven: `physio-standard` is exported from the PhysioBase schema,
  compiled back and compared; a test does this for every template. The compiled
  schema of `physio-standard` is semantically identical to a fresh dump of
  `internal/befund/schema.go` in PhysioBase (checked 08.12.2026).
- Generated files (`manifest.json`, `schema.json`, `index.json`) are committed and
  verified byte for byte by `befundbuild check`.
- CI for all three forges, `make check`, golangci-lint and gofumpt clean.

## Open points

1. **Repository name** — `physiobase-befundbogen` is used provisionally (module
   path `forge.gpl-nas.de/physiobase-befundbogen`, directory renamed). Confirm
   before creating the remotes; the name ends up in every clone URL.
2. **"Logotherapie" vs "Logopädie"** — the new form is written as
   *Logopädischer Befund* (speech and language therapy). If logotherapy in the
   sense of Viktor Frankl was meant, the form needs different content.
3. **Clinical review** — `ergo-icf` and `logo-icf` are `draft`; wording, workflow
   and completeness need a clinician. Do not set `reviewed` without one.
4. **PhysioBase side** — the application cannot load external forms yet. It needs
   a loader for `physiobase-befund/1` plus import from file, URL and git, and the
   roadmap entry for the template registry. Development there is still paused.
5. **Remotes** — Forge, GitHub and GitLab (as decided), plus the GitHub release
   page and wiki are not created.
6. Optional: a third example form in another language; optional help text per
   field (`help="…"`) — that needs a new key in the compiled JSON and support in
   PhysioBase before it can be added.

## Regenerating the built-in form

`assessments/physio-standard/schema.json` is generated from `source.md`. If the
form in PhysioBase changes, change `source.md` (or re-export from the schema) and
run `go run ./cmd/befundbuild build`.
