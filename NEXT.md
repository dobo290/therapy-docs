# Next steps — therapy-docs

Working state as of 08.12.2026. Delete this file once the repository is published
and the first forms are reviewed.

## Scope (settled)

This repository holds **complete assessment forms** for PhysioBase: one Markdown
source per form, compiled to JSON. It does **not** hold the tests, questionnaires
and outcome measures of the knowledge base — a form only has a table where such
values are recorded.

The repository is language-neutral: each form declares its language, and a
translation is an edition with the same keys and structure. English is the
primary language; German editions of the two new forms exist because the
application is German-first today.

## What exists

| ID | Language | Sections / fields |
|---|---|---|
| `physiotherapy-icf` | de | 19 / 146 |
| `occupational-therapy-icf` | en | 15 / 124 |
| `occupational-therapy-icf-de` | de | 15 / 124 |
| `speech-therapy-icf` | en | 17 / 134 |
| `speech-therapy-icf-de` | de | 17 / 134 |

- Compiler `cmd/befundbuild` (`build`, `export`, `check`), parser, writer,
  validator, catalogue, repository layout.
- `docs/forms.md` describes every form (purpose, contents, review status); the
  speech therapy forms declare `profession: speech-language-pathology`.
- Format marker `physiobase-form/1`, catalogue marker
  `physiobase-form-index/1`.
- Round trip proven: `physiotherapy-icf` is exported from the PhysioBase schema,
  compiled back and compared; a test does this for every template. Its compiled
  schema is semantically identical to a fresh dump of
  `internal/befund/schema.go` (checked 08.12.2026).
- Translations are verified structurally against their base form by
  `befundbuild check`.
- Generated files (`manifest.json`, `schema.json`, `index.json`) are committed and
  verified byte for byte.
- CI for all three forges; golangci-lint and gofumpt clean, tests green.

## Open points

1. **Repository name** — `therapy-docs` (module
   `forge.gpl-nas.de/therapy-docs`). Confirm before creating the remotes; the
   name ends up in every clone URL.
2. **Remotes** — Forge, GitHub and GitLab, plus release page and wiki.
3. **Clinical review** — the four new editions are `draft`; wording, workflow and
   completeness need a clinician. Do not set `reviewed` without one.
4. **English edition of `physiotherapy-icf`** — the built-in form is German only;
   an English translation would follow the same pattern (`-en` suffix).
5. **PhysioBase side** — the application cannot load external forms yet. It needs
   a loader for `physiobase-form/1`, import from file, URL and git, and a way to
   choose the edition matching the interface language or the user's setting.
6. Optional: more professions and specialty sections; help text per field
   (`help="…"`), which needs a new key in the compiled JSON and support in the
   application first.

## Regenerating the built-in form

`assessments/physiotherapy-icf/schema.json` is generated from `source.md`. If the
form in PhysioBase changes, change `source.md` and run
`go run ./cmd/befundbuild build`.
