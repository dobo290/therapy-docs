# Contributing

## What belongs here

This repository holds **complete assessment forms** (Befundbogen) for
PhysioBase: the document a therapist works through with one patient, from the
referral to the treatment plan.

It does **not** hold the individual tests, questionnaires and outcome measures
of PhysioBase's knowledge base. A form may contain a table where those values are
recorded; the instruments themselves are maintained in the application.

## Content rules

- **Original content only.** Write the form yourself, or use material that is
  clearly free. Do not copy forms, items or scoring rules from copyrighted or
  licence-protected instruments, and do not reproduce licensed questionnaires.
  Naming an instrument the therapist may use is fine; reproducing it is not.
- **No McKenzie/MDT material.** The concept is protected; do not submit its
  forms or its classification algorithm.
- **No patient data.** Examples, placeholders and test fixtures must be invented.
- **English first.** Documentation, commit messages and review notes are
  English, and new forms are written in English. A form declares its content
  language in the manifest; editions in other languages are translations of the
  English form (see below).
- **No diagnosis, no billing.** The form records what the therapist found and
  plans. Decision support and billing belong to the application, not to a
  template.
- **No medical claims in the description.** The catalogue text says what the form
  contains, not what it achieves.

By contributing content you agree to publish it under **CC BY-SA 4.0**. The code
of the compiler is **AGPL-3.0-only**; see `LICENSE`.

## Adding a form

1. Copy an existing template as a starting point:

   ```sh
   cp -r assessments/occupational-therapy-icf assessments/my-form
   ```

2. Set the front matter: a new `id`, `name`, `version: 0.1.0`,
   `review_status: draft`. The `id` must equal the directory name.
3. Write the form. `docs/format.md` documents the syntax. Keep the structure
   close to the existing forms: context and referral first, screening, history,
   examination, ICF problem analysis and goals, plan, prognosis, notes.
4. Compile and check:

   ```sh
   make build
   make check
   ```

   `make check` also re-compiles every other form and compares it with the
   committed JSON. Never edit `manifest.json`, `schema.json` or `index.json` by
   hand; `make build` writes them.
5. Commit `source.md` and the generated files together. A commit that changes
   only the JSON or only the source fails CI.

## Adding a translation

Keep the English form as the base and add an edition that changes only the
texts:

1. Copy the base form to `assessments/<base>-<lang>` and set `id`, `name`,
   `language` and `translation_of: <base>` in the front matter.
2. Translate the section and part titles, the labels, the placeholders, the
   text of the options and the manifest `description`. Do **not** translate
   keys; rename nothing, reorder nothing, add no fields.
3. `depends` values are option texts, so translate them too and make sure they
   match the translated option.
4. Run `make check`. It compares the translation with its base form and reports
   every structural difference.

The same rule applies when a form changes: a translation must follow, otherwise
CI fails. That is intentional — a translation that silently loses a field is
worse than a red build.

## Review

`review_status` records the clinical review, not the technical one:

| Status | Meaning |
|---|---|
| `draft` | written, not yet read by a clinician |
| `in-review` | a clinician is reviewing the wording and the structure |
| `reviewed` | a clinician has approved the form |
| `not-reviewed` | carried over unchanged from an existing source |

A review looks at three things: does the form follow a plausible clinical
workflow, is every field understandable without the author, and is nothing in it
protected by a licence. Technical checks (`make check`, tests) are not a clinical
review and never change this field.

## Code

The compiler is small and has no dependencies outside the standard library.

```sh
make test     # go test ./...
make check    # vet, tests, template check
make fmt      # gofmt -l -w .
```

CI uses `gofumpt` (stricter than `gofmt`) and `golangci-lint`; run

```sh
go run mvdan.cc/gofumpt@latest -l -extra .
```

before pushing. Keep commits in the imperative, English, and separate content
changes from code changes.
