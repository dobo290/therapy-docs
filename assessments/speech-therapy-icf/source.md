---
id: speech-therapy-icf
name: "Speech and Language Therapy Assessment (ICF-oriented)"
version: 0.1.0
profession: speech-language-pathology
language: en
licence: CC-BY-SA-4.0
author: PhysioBase
description: "ICF-oriented speech and language therapy assessment: referral and context, history, red and yellow flags, communication and participation, language system, speech, voice, orofacial function, swallowing, outcome measures, plan and prognosis, with optional paediatric, neurogenic and fluency sections."
homepage: "https://github.com/dobo290/therapy-docs"
minimum_app_version: 0.27.0
review_status: draft
tags: icf, speech-therapy, language, voice, swallowing
---

# Speech and Language Therapy Assessment (ICF-oriented)

## Patient data and referral {#patient}

### {part}

- Referral diagnosis {#diag}
- Onset of the problem {#onset}
- Referring party {#referrer ph="e.g. general practitioner, ENT, hospital, school"}
- Referral question {#order type="area" rows=3 ph="e.g. assess intelligibility, vocal load at work, swallowing safety" wide}
- Prescribed units and frequency {#prescription ph="e.g. 10 × 45 min"}
- Payer {#funding}
- Main language and multilingualism {#languages ph="e.g. English as a second language, first language Turkish"}
- Contact persons {#caregivers ph="name, role, availability"}
- Contraindications {#contra type="area"}
- Medication and dosage {#meds type="area"}
- Information given and consent obtained {#consent type="check"}

## History {#anamnese}

### {part}

- Client's concern {#concern type="area" rows=3 wide}
- Onset, course and trigger {#course type="area"}
- Previous diagnostics and therapy {#history type="area"}
- Hearing status {#hearing type="area" ph="e.g. hearing test normal, hearing aid on the left, cochlear implant"}
- Communication in daily life {#dailyCommunication type="area" rows=3 ph="Who speaks with whom, in which situations, what works, what does not?" wide}
- Impact on work, school and social life {#impact type="area"}
- Observations of contact persons {#observer type="area"}
- Expectations of therapy {#expectations type="area" wide}

## Screening: red and yellow flags {#screening}

### Red flags (signs of serious problems)

- Hoarseness for more than three weeks without examination {#rf_hoarse type="check"}
- Swallowing problem with coughing or suspected aspiration {#rf_aspiration type="check"}
- Acute shortness of breath or stridor {#rf_airway type="check"}
- Unintended weight loss {#rf_weight type="check"}
- Progressive neurological deficits {#rf_neuro type="check"}
- Sudden hearing loss {#rf_hearing type="check"}
- Suicidality or self-harm {#rf_suicide type="check"}
- Signs of neglect or violence {#rf_safety type="check"}
- Assessment and action {#rf_action type="area" ph="e.g. no red flags · ENT referral on … · discussed with …" wide}

### Yellow / blue flags (risk of chronification and loss of participation)

- Limited insight or motivation {#yf_insight type="check"}
- Fear of speaking, shame {#yf_shame type="check"}
- Social isolation or withdrawal {#yf_social type="check"}
- High level of distress {#yf_distress type="check"}
- Access problems (travel, time, care) {#yf_access type="check"}
- Lack of support in the environment {#yf_support type="check"}
- Assessment and action {#yf_action type="area" ph="e.g. education, referral to …, interpreter" wide}

## ICF – problem analysis and goals {#icf}

### {part}

- Body functions and structures {#icfBody type="area"}
- Activities {#icfActivity type="area"}
- Participation {#icfPart type="area"}
- Facilitating environmental factors {#envPos type="area"}
- Hindering environmental factors {#envNeg type="area"}
- Personal factors {#personal type="area"}
- Client's main goal {#goalClient type="area" wide}
- SMART goal {#goalSmart type="area" wide}
- Goal agreement {#goalAgreement type="area" wide}

### Goals and course {table="goals"}

- Goal {#goal ph="e.g. stay intelligible in conversation" match}
- ICF code {#code ph="e.g. d350"}
- Method of measurement {#measure ph="e.g. observation, rating scale, speech sample"}
- Baseline {#baseline ph="e.g. 4 of 10"}
- Current {#current ph="e.g. 6 of 10" diff}
- Target {#target ph="e.g. 8 of 10"}
- Reached on {#reached type="date"}

## Communication and language in daily life {#kommunikation}

### {part}

- Spontaneous speech {#spontaneous type="area" rows=3 ph="fluency, length, vocabulary, sentence structure, abnormalities" wide}
- Communication behaviour and pragmatics {#pragmatics type="area" ph="eye contact, turn taking, initiating topics"}
- Intelligibility in daily life {#intelligibility type="area"}
- Communication partners and strategies {#partners type="area"}
- Augmentative and alternative communication {#aac type="area" ph="e.g. speech-generating device, communication board, signs"}

## Language system {#sprache}

### Comprehension and production

- Word comprehension {#wordComprehension type="area"}
- Sentence comprehension {#sentenceComprehension type="area"}
- Word finding and lexicon {#wordFinding type="area"}
- Semantics {#semantics type="area"}
- Morphology and syntax {#grammar type="area"}
- Phonology and phonemics {#phonology type="area"}
- Reading {#reading type="area"}
- Writing {#writing type="area"}
- Notable examples {#languageExamples type="area" ph="write utterances verbatim" wide}

## Speech {#sprechen}

### {part}

- Articulation and phonetics {#articulation type="area"}
- Fluency (stuttering, cluttering) {#fluency type="area"}
- Speech apraxia {#apraxia type="area"}
- Dysarthria and speech motor control {#dysarthria type="area"}
- Speech rate and prosody {#prosody type="area"}
- Intelligibility in spontaneous speech {#speechIntelligibility type="area"}
- Vocal effort and speaking effort {#effort type="area"}

## Voice {#stimme}

### {part}

- Voice quality {#voiceQuality type="area" ph="e.g. rough, breathy, pressed, unstable"}
- Speaking pitch {#pitch ph="e.g. low, normal, too high"}
- Voice range and stamina {#voiceRange type="area"}
- Breathing and breath support {#breathing type="area"}
- Audibility and loudness {#loudness type="area"}
- Vocal hygiene and occupational load {#voiceHygiene type="area"}
- ENT or phoniatric findings {#entFindings type="area" ph="e.g. stroboscopy: …"}

## Orofacial area {#orofazial}

### {part}

- Lips {#lips type="area"}
- Tongue {#tongue type="area"}
- Palate and pharynx {#palate type="area"}
- Teeth and dentures {#teeth}
- Tone and voluntary movements {#orofacialTone type="area"}
- Saliva {#saliva}
- Lip closure and breathing {#mouthClosure}

## Swallowing {#schlucken}

### {part}

- Clinical swallowing examination {#swallowExam type="area" rows=3 wide}
- Diet and consistency {#swallowDiet ph="e.g. solid, soft, puréed, thickened fluids"}
- Aspiration risk {#aspirationRisk type="select" options="low, moderate, high"}
- Measures for high risk {#aspirationAction type="area" depends="aspirationRisk=high" ph="e.g. adapt consistency, positioning, suction, medical advice" wide}
- Tube feeding or PEG {#tube}
- Recommendations {#swallowPlan type="area" wide}

### Warning signs during meals

- Coughing or choking while eating {#sw_cough type="check"}
- Change of voice after swallowing {#sw_voice type="check"}
- Nasal speech after swallowing {#sw_nasal type="check"}
- Frequent throat clearing or globus sensation {#sw_throat type="check"}
- Prolonged mealtimes or fatigue {#sw_endurance type="check"}
- Unintended weight loss {#sw_weight type="check"}

## Outcome measures {#measures}

### {part}

- Baseline and course {#measuresNote type="area" ph="Values go into the table; observations and conditions here" wide}

### Outcome measures (PROMs and speech samples) {table="measures"}

- Instrument or procedure {#tool ph="e.g. speech sample, intelligibility rating" match}
- Value {#value ph="e.g. 4" diff}
- Scale or unit {#unit ph="e.g. 0–10, points, seconds"}
- Date {#date type="date"}
- Note {#note}

## Treatment plan {#plan}

### {part}

- Focus and goals {#planFocus type="area" wide}
- Methods and approach {#planMethods type="area" wide}
- Exercises and home programme {#planHome type="area"}
- Education, counselling and work with relatives {#planEducation type="area"}
- Augmentative communication and equipment {#planAac type="area"}
- Frequency, setting and duration {#planSetting ph="e.g. 1 ×/week, 45 min, home visit"}
- Collaboration and interfaces {#planNetwork type="area" ph="e.g. ENT, neurology, paediatrics, occupational therapy, school, day care"}
- Re-assessment planned {#planReassess ph="e.g. after 8 sessions: speech sample and intelligibility"}

## Prognosis {#prognosis}

### {part}

- Prognosis with reasons {#prognosis type="area" rows=4 wide}

## Specialty: child language {#kindersprache specialty}

### {part}

- Language development status {#childLanguage type="area"}
- Milestones {#childMilestones type="area"}
- Vocabulary {#childVocabulary type="area"}
- Grammar {#childGrammar type="area"}
- Pronunciation {#childSpeech type="area"}
- Hearing and hearing tests {#childHearing type="area"}
- Play and interaction behaviour {#childPlay type="area"}
- Work with parents and counselling {#childParents type="area"}

## Specialty: neurogenic communication disorders {#neuro specialty}

### {part}

- Spontaneous speech and communication {#aphasiaSpontaneous type="area"}
- Repetition {#aphasiaRepetition type="area"}
- Naming {#aphasiaNaming type="area"}
- Comprehension {#aphasiaComprehension type="area"}
- Reading and writing {#aphasiaWritten type="area"}
- Communication strategies {#aphasiaStrategies type="area"}
- Facial palsy {#neuroFacial type="area"}
- Augmentative communication and equipment {#neuroAac type="area"}

## Specialty: fluency {#fluency specialty}

### {part}

- Core and accompanying symptoms {#stutterCore type="area"}
- Speech anxiety and avoidance {#stutterFear type="area"}
- Situations and triggers {#stutterSituations type="area"}
- Communication in daily life {#stutterDaily type="area"}

## Additional notes {#notes}

### {part}

- Notes {#notes type="area" rows=4 wide}
