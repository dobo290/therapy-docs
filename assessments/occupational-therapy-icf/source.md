---
id: occupational-therapy-icf
name: "Occupational Therapy Assessment (ICF-oriented)"
version: 0.1.0
profession: occupational-therapy
language: en
licence: CC-BY-SA-4.0
author: PhysioBase
description: "ICF-oriented occupational therapy assessment: referral and context, red and yellow flags, occupational profile, activity analysis, body functions, cognition and perception, environment and equipment, outcome measures, goals, treatment plan and prognosis, with optional specialty sections."
homepage: "https://github.com/dobo290/therapy-docs"
minimum_app_version: 0.27.0
review_status: draft
tags: icf, occupational-therapy, activities-of-daily-living, environment, goals
---

# Occupational Therapy Assessment (ICF-oriented)

## Patient data and referral {#patient}

### {part}

- Referral diagnosis {#diag}
- Date of injury, illness or surgery {#onset}
- Referring party {#referrer ph="e.g. general practitioner, hospital, payer"}
- Referral question {#order type="area" rows=3 ph="e.g. assess independence in daily life, advise on equipment, fitness for work" wide}
- Prescribed units and frequency {#prescription ph="e.g. 10 × 45 min"}
- Payer {#funding}
- Contraindications {#contra type="area"}
- Medication and dosage {#meds type="area"}
- Current equipment {#aidsCurrent type="area"}
- Information given and consent obtained {#consent type="check"}

## Screening: red and yellow flags {#screening}

### Red flags (signs of serious problems)

- Unintended weight loss {#rf_weight type="check"}
- Fever, signs of infection, immunosuppression {#rf_fever type="check"}
- Night pain at rest without relation to activity {#rf_night type="check"}
- Progressive neurological deficits {#rf_neuro type="check"}
- Recent fall or clear fall risk {#rf_fall type="check"}
- Signs of neglect, violence or self-harm {#rf_safety type="check"}
- Cardiopulmonary warning signs {#rf_cardio type="check"}
- Assessment and action {#rf_action type="area" ph="e.g. no red flags · discussed with … on …" wide}

### Yellow / blue flags (risk of chronification and loss of participation)

- Depressive symptoms, lack of drive {#yf_mood type="check"}
- Fear of activity, avoidance behaviour {#yf_fear type="check"}
- Catastrophising, low self-efficacy {#yf_cata type="check"}
- Social isolation {#yf_social type="check"}
- Caregiver overload {#yf_care type="check"}
- Financial or legal distress {#yf_finance type="check"}
- Screening instrument and result {#screen_tool ph="e.g. PHQ-9 (total 12), Örebro short form 48" wide}
- Assessment and action {#yf_action type="area" ph="e.g. education, graded activity, referral to …" wide}

## Occupational profile {#bet-anamnese}

### {part}

- Current daily routine {#dayRoutine type="area" rows=4 ph="From morning to evening, including breaks, support and peaks of load" wide}
- Roles and obligations {#roles type="area" ph="e.g. mother, employee, carer, volunteer"}
- Meaningful occupations {#meaningful type="area" ph="What matters to the person? What should be possible again?"}
- Client's priorities {#priorities type="area" wide}
- Daily life before the illness {#before type="area"}
- Previous therapy and experience {#therapyHistory type="area"}
- Support from family and friends {#support type="area"}
- Burden of symptoms (NRS 0–10) {#nrsNow type="nrs"}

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

- Occupation or goal {#goal ph="e.g. dress upper body independently" match}
- ICF code {#code ph="e.g. d540"}
- Method of measurement {#measure ph="e.g. observation, goal attainment scaling"}
- Baseline {#baseline ph="e.g. 3 of 10"}
- Current {#current ph="e.g. 6 of 10" diff}
- Target {#target ph="e.g. 8 of 10"}
- Reached on {#reached type="date"}

## Activity analysis {#activities}

### Activities of daily living {table="activities"}

- Activity {#activity ph="e.g. dress upper body" match}
- Area {#area type="select" options="Self-care, Household, Mobility, Work/Education, Leisure/Play, Social"}
- Independence {#independence type="select" options="independent, partly independent, assistance required, not possible" diff}
- Equipment or adaptation {#aids ph="e.g. shower stool, extended handle"}
- Note {#note ph="e.g. needs a break after 5 minutes"}

### {part}

- Observed performance {#performance type="area" rows=3 ph="Motor, planning and sensory aspects – what works, where does it break down?" wide}
- Endurance, load and pacing {#endurance type="area"}
- Safety in daily life {#safety type="area" ph="e.g. fall risk, stove, medication, routes outside"}

## Physical and sensorimotor examination {#body}

### Inspection {collapsible}

- Inspection findings {#inspection type="area" ph="posture, skin, oedema, scars, breathing, abnormalities" wide}

### Range of motion {table="rom" collapsible}

- Joint {#joint ph="e.g. right shoulder" match}
- Movement {#move ph="flexion/abduction" match}
- Active {#act ph="e.g. 0-0-120" diff}
- Passive {#pass diff}
- End feel {#end ph="e.g. elastic"}
- Pain {#pain type="select" options="none, at end range, during movement"}

### Muscle strength {table="strength" collapsible}

- Muscle group {#muscle ph="e.g. quadriceps" match}
- Right (0–5) {#right ph="e.g. 4+" diff}
- Left (0–5) {#left ph="e.g. 4" diff}

### Tone, coordination and balance {collapsible}

- Muscle tone {#tone type="area" ph="e.g. normal, increased, decreased, fluctuating"}
- Coordination {#coordination type="area"}
- Balance and transfer {#balance type="area" ph="e.g. standing, bed–wheelchair transfer, stairs"}
- Gross motor skills {#grossMotor type="area"}

### Fine motor skills, hand function and sensation {collapsible}

- Fine motor skills {#fineMotor type="area" ph="e.g. pincer grip, force grading, speed"}
- Hand function {#handFunction type="area"}
- Sensation and perception {#sensation type="area"}
- Pain and paraesthesia {#painQuality type="area"}

## Cognition, perception and action planning {#cognition}

### {part}

- Attention and concentration {#attention}
- Memory and orientation {#memory}
- Executive functions and action planning {#executive}
- Visuospatial performance {#spatial}
- Body awareness and body schema {#bodyImage}
- Unilateral neglect {#neglect}
- Apraxia {#apraxia}
- Perception (vision, hearing, touch) {#perception}
- Communication and interaction {#communication ph="speech, aids, augmentative communication – cooperate with speech therapy when needed"}
- Everyday observations {#cognitionDaily type="area" wide}

## Environment, equipment and adaptation {#environment}

### {part}

- Home and accessibility {#homeAccess type="area" ph="stairs, door widths, bathroom, kitchen, thresholds" wide}
- Workplace and work processes {#workplace type="area"}
- Equipment needed {#aidsNeed type="area"}
- Home adaptation {#adaptation type="area"}
- Support and care {#careSupport type="area"}
- Payer and funding {#fundingAids}
- Mobility outside and road safety {#mobilityOutside type="area"}

## Outcome measures {#measures}

### {part}

- Baseline and course {#measuresNote type="area" ph="Values go into the table; observations and conditions here" wide}

### Outcome measures (PROMs and observation) {table="measures"}

- Instrument or procedure {#tool ph="e.g. goal attainment scaling, daily log" match}
- Value {#value ph="e.g. 4" diff}
- Scale or unit {#unit ph="e.g. 0–10, minutes, points"}
- Date {#date type="date"}
- Note {#note}

## Treatment plan {#plan}

### {part}

- Focus and goals {#planFocus type="area" wide}
- Occupation-based interventions {#planInterventions type="area" wide}
- Adapting activity and environment {#planAdaptation type="area"}
- Equipment and adaptations {#planAids type="area"}
- Education, counselling and work with relatives {#planEducation type="area"}
- Home programme and self-management {#planHome type="area"}
- Frequency, setting and duration {#planSetting ph="e.g. 1 ×/week, 45 min, home visit"}
- Collaboration and interfaces {#planNetwork type="area" ph="e.g. physician, nursing, employer, speech therapy, psychiatry"}
- Re-assessment planned {#planReassess ph="e.g. after 6 sessions: goals and daily log"}

## Prognosis {#prognosis}

### {part}

- Prognosis with reasons {#prognosis type="area" rows=4 wide}

## Specialty: hand therapy {#hand specialty}

### {part}

- Splinting {#handSplint type="area"}
- Scar and oedema {#handScar type="area"}
- Sensation and hand function {#handSens type="area"}
- Joint protection and graded loading {#handLoad type="area"}

## Specialty: paediatrics {#paed specialty}

### {part}

- Development and milestones {#paedDevelopment type="area"}
- Play and interaction {#paedPlay type="area"}
- Fine motor and graphomotor skills {#paedFine type="area"}
- School and daily life {#paedSchool type="area"}
- Work with parents and counselling {#paedParents type="area"}

## Specialty: mental health and work {#psy specialty}

### {part}

- Mental state in daily life {#psyState type="area" ph="drive, affect, tension, resilience"}
- Daily structure and rhythm {#psyRoutine type="area"}
- Self-perception and perception by others {#psyPerception type="area"}
- Work ability and work trial {#psyWork type="area"}
- Participation and social contacts {#psySocial type="area"}

## Additional notes {#notes}

### {part}

- Notes {#notes type="area" rows=4 wide}
