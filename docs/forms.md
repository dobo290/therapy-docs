# The forms in this repository

A short description of every form: who it is for, what it covers, and how far the
clinical review has come. The machine-readable metadata lives in each manifest
and in `index.json`; this page is the human-readable overview.

A form is the **whole assessment document for one patient** — from the referral
to the treatment plan. It is not an outcome measure: forms may contain a table
where test values are recorded, but the tests themselves belong to PhysioBase's
knowledge base.

## `physiotherapy-icf` — Physiotherapeutischer Befund (ICF-orientiert)

- **Language:** German · **Profession:** physiotherapy · **Version:** 1.0.0
- **Review status:** not-reviewed (carried over from the application)
- **Scope:** the form built into PhysioBase. 19 sections, 146 fields including
  table columns.
- **Contents:** patient data and medical context; red and yellow flags; history
  with a timeline; pain (NRS, mechanism, subtypes) and a body chart with stamps
  and freehand drawings; inspection; psychosocial history; hypothesis after the
  history; physical examination (range of motion, muscle strength, circumference,
  specific tests, outcome measures, gait, sensibility, neurology, safety tests);
  dynamic questionnaires; ICF problem analysis with goals and PSFS; prognosis;
  treatment plan; free notes. Optional specialty sections: surgery/orthopaedics,
  obstetrics, gynaecology/urology, internal medicine, neurology, paediatrics.
- **Use when:** the practice works with the form PhysioBase has always provided.
- **Note:** an English edition is a welcome contribution; the keys are stable, so
  a translation only changes the texts (see `CONTRIBUTING.md`).

## `occupational-therapy-icf` — Occupational Therapy Assessment (ICF-oriented)

- **Language:** English (German edition: `occupational-therapy-icf-de`) ·
  **Profession:** occupational-therapy · **Version:** 0.1.0
- **Review status:** draft (no clinical review yet)
- **Scope:** 15 sections, 124 fields including table columns.
- **Contents:** referral and context; red and yellow flags; occupational profile
  (daily routine, roles, meaningful occupations, priorities); ICF problem
  analysis with a goal table; activity analysis (self-care, household, mobility,
  work, leisure, social) with independence ratings; physical and sensorimotor
  examination (inspection, range of motion, strength, tone, coordination,
  balance, fine motor skills, hand function, sensation); cognition, perception and
  action planning; environment, equipment and adaptation; outcome measures;
  treatment plan; prognosis. Optional specialty sections: hand therapy,
  paediatrics, mental health and work.
- **Use when:** an occupational therapist needs a form in the ICF structure with
  occupations at the centre and participation as the target.
- **Special:** the goal table and the activity table mark the values that change
  over time (`current`, `independence`), so two assessments can be compared
  directly.

## `speech-therapy-icf` — Speech and Language Therapy Assessment (ICF-oriented)

- **Language:** English (German edition: `speech-therapy-icf-de`) ·
  **Profession:** speech-language-pathology · **Version:** 0.1.0
- **Review status:** draft (no clinical review yet)
- **Scope:** 17 sections, 134 fields including table columns.
- **Contents:** referral and context; history; red and yellow flags (including
  hoarseness, aspiration, airway); ICF problem analysis with a goal table;
  communication and language in daily life; language system (comprehension,
  word finding, semantics, morphology/syntax, phonology, reading, writing);
  speech (articulation, fluency, apraxia, dysarthria, prosody, intelligibility,
  vocal effort); voice (quality, pitch, range, breathing, loudness, vocal
  hygiene, ENT findings); orofacial area; swallowing with a clinical examination,
  aspiration risk and warning signs; outcome measures; treatment plan; prognosis.
  Optional specialty sections: child language, neurogenic communication disorders,
  fluency.
- **Use when:** a speech and language therapist (logopaedics) documents assessment
  and planning for language, speech, voice or swallowing, with participation in
  everyday communication as the target.
- **Note on the name:** *Logopädie* is the German name of the profession and its
  training; internationally the field is *speech-language pathology* (US, Canada,
  Australia), *speech and language therapy* (UK, Ireland, New Zealand) or
  *logopedics* (Europe, IALP).

## Choosing a form

PhysioBase sets one form as the practice default. In the patient's assessment
list, “+ Erstbefund” starts that default, the picker next to it starts any other
installed form, and “Re-Befund” on a row copies that assessment (same form, same
values) for the next examination.

The forms are installed in PhysioBase's admin area, either from the two JSON
files of a form or from the folder URL of this repository. A form can be replaced
by a newer version; assessments keep the form they were written with.

## Adding a form

See `CONTRIBUTING.md`. In short: copy the folder of an existing form, set a new
`id`, write the Markdown source, run `make build` and `make check`, and commit
the source and the generated files together.
