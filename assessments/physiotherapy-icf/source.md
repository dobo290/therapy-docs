---
id: physiotherapy-icf
name: "Physiotherapeutischer Befund (ICF-orientiert)"
version: 1.0.0
profession: physiotherapy
language: de
licence: CC-BY-SA-4.0
author: PhysioBase
description: "The assessment form built into PhysioBase: patient data, red and yellow flags, history, inspection, physical examination, ICF problem analysis, prognosis and treatment plan, with optional specialty sections and a body chart."
homepage: "https://github.com/dobo290/therapy-docs"
minimum_app_version: 0.27.0
review_status: not-reviewed
tags: icf, screening, body-chart, outcome-measures
---

# Physiotherapeutischer Befund (ICF-orientiert)

## Patientendaten {#patient}

### {part}

- Ärztl. Diagnose {#diag}
- Datum der Schädigung/Erkrankung/OP {#onset}
- Nebendiagnosen {#coDiag type="area"}
- Medikamente und Dosierung {#meds type="area"}
- Kontraindikationen {#contra type="area"}
- Belastbarkeit (ärztl. Vorgaben/Grenze) {#loadLimit type="area"}
- Hinweise aus der Pflege {#nursing type="area"}
- Hilfsmittel {#tools type="area"}
- Erste Hypothese/erwartbare Probleme {#firstHyp type="area" wide}

## Screening: Red & Yellow Flags {#screening}

### Red Flags (Hinweise auf ernste Pathologie)

- Krebserkrankung in der Vorgeschichte {#rf_cancer type="check"}
- Ungewollter Gewichtsverlust {#rf_weight type="check"}
- Fieber, Infektzeichen, Immunsuppression {#rf_fever type="check"}
- Ruhe-/Nachtschmerz ohne Bewegungsbezug {#rf_night type="check"}
- Relevantes Trauma / Osteoporose, Kortison (Fraktur?) {#rf_trauma type="check"}
- Reithosenanästhesie, Blasen-/Mastdarmstörung {#rf_cauda type="check"}
- Progrediente neurologische Ausfälle {#rf_neuro type="check"}
- Hinweise auf TVT/LE, kardiovaskuläre Ursache {#rf_vasc type="check"}
- Allgemeines Krankheitsgefühl, systemische Symptome {#rf_unwell type="check"}
- Bewertung & Vorgehen {#rf_action type="area" ph="z. B. keine Red Flags · Arzt am … informiert · Behandlung nur nach Abklärung" wide}

### Yellow / Blue Flags (Chronifizierungsrisiko)

- Angst-Vermeidungsverhalten {#yf_fear type="check"}
- Katastrophisieren {#yf_cata type="check"}
- Depressive/pessimistische Symptomatik {#yf_mood type="check"}
- Geringe Erwartung an Besserung, passive Bewältigung {#yf_expect type="check"}
- Arbeitsplatzprobleme, Konflikte, fehlende Unterstützung (Blue Flags) {#yf_work type="check"}
- Screening-Instrument & Ergebnis {#screen_tool ph="z. B. STarT Back: mittleres Risiko · Örebro-Kurzform: 52" wide}
- Bewertung & Vorgehen {#yf_action type="area" ph="z. B. Aufklärung, graduated activity, Verhaltenstherapie-Anbindung – Termin …" wide}

## Anamnese {#anamnese}

### {part}

- Einleitende Frage(n) {#anaIntro type="area" ph="Was führt Sie zu mir? …" rows=5 wide}

### Zeitlicher Verlauf {table="timeline"}

- Datum {#date type="date"}
- Ereignis {#title}
- Kurzbeschreibung {#note}

### Körperschema {body}

### Schmerz {table="pain"}

#### Felder

- NRS gesamt – aktuell (0–10) {#pain_now type="nrs"}
- NRS gesamt – beste 24 h {#pain_best type="nrs"}
- NRS gesamt – schlimmste 24 h {#pain_worst type="nrs"}

#### Spalten

- Lokalisation {#lok ph="z. B. vorderes Knie links"}
- NRS (0–10) {#nrs type="number" ph="0–10" diff}
- Schmerzmechanismus {#mech type="select" options="nozizeptiv, neurogen, zentral generiert"}
- Subtyp (nur nozizeptiv) {#sub type="select" options="mechanisch, hypoxisch, entzündlich" depends="mech=nozizeptiv"}

### {part}

- 24h-Verlauf {#24h type="area"}
- Provokation {#provo type="area"}
- Linderung {#lind}
- Schwere/Irritierbarkeit {#S/I}
- NAS nach Situation, Qualität etc. {#nas type="area"}
- Alltägliche Belastung (Beruf, Sport, Hobby, Tätigkeit) {#anaLoad type="area"}
- Umweltfaktoren – positiv {#envPos type="area"}
- Umweltfaktoren – negativ {#envNeg type="area"}

### Allgemeiner Eindruck, Orientierung, Psyche, Kognition, Adhärenz {collapsible}

- Psyche {#psyche}
- Kognition {#cognition}
- Compliance/Adhärenz/Sonstiges {#adh type="area" wide}

## Inspektion {#inspektion}

### {part}

- Inspektionsbefund (Alignment, Haut, Ödeme, Narben, Atmung etc.) {#inspection type="area" wide}
- Subjektive Wahrnehmung (Suggestiv) {#insp_subj type="area" ph="Eindruck aus den Schilderungen der Patientin/des Patienten und aus der Inspektion – was legen Bericht und Bild nahe? Bewusst subjektiv, getrennt vom objektiven Befund" wide}

## Psychosoziale Anamnese {#bps}

### {part}

- Familie/soziales Netz {#bps_family type="area"}
- Wohn-/Lebenssituation {#bps_home type="area"}
- Beruf/Arbeitsbelastung {#bps_work type="area"}
- Freizeit/Aktivität {#bps_leisure type="area"}
- Körperliche Aktivität {#bps_activity type="area" ph="Art, Min./Woche moderat/intensiv, Krafttraining?"}
- Schlaf {#bps_sleep type="area"}
- Vorstellungen & Erwartungen des Patienten {#bps_expect type="area" ph="Eigene Erklärung der Beschwerden, erwarteter Verlauf, Wunsch an die Behandlung" wide}

## Hypothese nach Anamnese {#hyp-anam}

### {part}

-  {#hypAfterAnam type="area" rows=4 wide}

## Körperliche Untersuchung – Basis {#exam}

### ROM (Neutral-Null) {table="rom"}

- Gelenk {#joint ph="z. B. Knie re" match}
- Bewegung {#move ph="Flex/Ext" match}
- Aktiv {#act ph="0-0-130" diff}
- Passiv {#pass diff}
- Endgefühl {#end ph="z. B. elastisch" diff}

### MFP (Muskelkraftprüfung) {table="mfp"}

#### Felder

- Allgemein {#mfp-allgemein ph="z. B. Seitenvergleich, Ermüdung" wide}

#### Spalten

- Muskel / Gruppe {#muscle ph="z. B. Quadrizeps" match}
- rechts (0–5) {#right ph="z. B. 4+" diff}
- links (0–5) {#left ph="z. B. 4" diff}

### Umfangmessung {table="circ" collapsible}

- Messpunkt {#point ph="z. B. 10 cm unter Patella" match}
- rechts (cm) {#right diff}
- links (cm) {#left diff}

### Spezifische Tests {table="tests"}

- Test {#test ph="z. B. Lachman" list="dl-tests" match}
- Seite {#side type="select" options="re, li, bds, –" match}
- Ergebnis {#result type="select" options="positiv, negativ, fraglich" diff}
- Bemerkung {#note ph="z. B. Schmerz reproduziert, Endgefühl"}

### Assessments & PROMs (Messwerte für den Verlauf) {table="measures"}

- Instrument {#tool ph="z. B. ODI, TUG" list="dl-measures" match}
- Wert {#value ph="z. B. 34" diff}
- Einheit / Max. {#unit ph="z. B. % · s · /80"}
- Bemerkung {#note}

### Ganganalyse {collapsible}

-  {#gait type="area" ph="Gangphase, Spurbreite, Armpendel, Ausweichmechanismen …" wide}

### Tests/Assessments {collapsible}

-  {#assess type="area" ph="Durchführung, Auffälligkeiten (Werte bitte in die Tabelle oben)" wide}

### Sensibilität/Wahrnehmung {collapsible}

-  {#sens type="area" ph="Reflextests, Dermatome …" wide}

### Neurologische Untersuchung {collapsible}

- Sensibilität nach Dermatomen {#neuro_derm type="area"}
- Kennmuskeln/Myotome {#neuro_myo type="area"}
- Reflexe (MER, Babinski) {#neuro_reflex type="area"}
- Neurodynamik (SLR, Slump, ULNT, PKB) {#neuro_dyn type="area"}

### Sicherheitstests {collapsible}

-  {#safetyNeuro type="area" ph="z. B. Instabilitätstests HWS, vaskuläre Tests" wide}

## Fragebögen {#frageboegen}

### {questionnaires part}

## Chirurgie/Orthopädie {#ortho specialty}

### {part}

- Gelenktest/Provokation {#or_jointProv type="area"}
- Muskellänge – Details {#or_len type="area"}

## Gynäkologie – Geburtshilfe {#gyn-geb specialty}

### {part}

- Schwangerschaften (Gravida) {#gg_gravida}
- Geburten (Para) {#gg_para}
- Schwangerschaftsverlauf {#gg_pregCourse type="area"}
- Auffälligkeiten in der Schwangerschaft {#gg_pregFindings type="area"}
- Geburtsmodus {#gg_mode}
- Geburtsverlauf {#gg_birthCourse type="area"}
- Gebärposition {#gg_position}
- Komplikationen {#gg_comp type="area"}

### Angaben zum Kind {collapsible}

- APGAR {#gg_apgar}
- Name/Geschlecht {#gg_child}
- Größe/Gewicht/KU {#gg_stats}

### {part}

- Beckenbodenbefund {#gg_pelvic type="area"}
- Bauchbefund {#gg_abdomen type="area"}

## Gynäkologie/Urologie {#gyn-uro specialty}

### {part}

- Beckenbodenbefund {#gu_pelvic type="area"}
- Bauchbefund {#gu_abdomen type="area"}

## Innere Medizin {#innere specialty}

### {part}

- Puls (Messpunkt) {#im_pulse_point}
- Frequenz Ruhe/Belastung/nachher {#im_pulse_freqs ph="z. B. 68 / 102 / 80"}
- Pulsrhythmus {#im_pulse_rhythm type="select" options="regelmäßig, unregelmäßig"}
- Pulsfüllung {#im_pulse_fill}
- RR (Ruhe/Belastung/nachher) {#im_rr ph="z. B. 120/70 / …"}
- Beeinflussende Medikamente {#im_meds}
- Atemdiagramm (CSV/CSL/CAL/CAV | ARL/MI/ME) {#im_breath type="area" wide}

### Thrombosedruckpunkte (positiv)

- Payr {#im_payr type="check"}
- Homans {#im_homann type="check"}
- Adduktoren {#im_adduct type="check"}
- Meyer {#im_meyer type="check"}
- Bisgaard {#im_bisgard type="check"}

## Neurologie {#neuro specialty}

### {part}

- Muskeltonus (Spastik, Klonus, Rigor, Tremor, Akinese, FoG, Ataxie) {#ne_tone type="area" wide}
- Sensibilität (Seitenvergleich) {#ne_sens type="area"}
- Propriozeption (UEX/OEX) {#ne_prop type="area"}
- Romberg/Einbeinstand {#ne_balance type="area"}
- Holding/Placing/Mirroring {#ne_reflex type="area"}

## Pädiatrie {#paedo specialty}

### {part}

- Atmung (Sekret, Husten, Atemgeräusche, Atelektasen …) {#pa_breath type="area"}
- Vitalfunktionen (Herzfrequenz, Puls, RR) {#pa_vitals type="area"}
- Muskeltonus {#pa_tone type="area"}
- Feinmotorik {#pa_fine type="area"}
- GMFCS {#pa_gmfcs}
- MACS {#pa_mac}
- ADL/Selbstständigkeit {#pa_adl type="area"}
- Bewegungsanalyse {#pa_move type="area"}
- Situations-/Spielverhalten {#pa_play type="area"}
- Assessments {#pa_assess type="area"}

## Hypothese nach körperlicher Untersuchung {#hyp-exam}

### {part}

- Arbeitshypothese {#hypAfterExam type="area" ph="Was spricht dafür (Anamnese, Tests, Messwerte)?" rows=4 wide}
- Differenzialdiagnosen {#ddx type="area" ph="Alternative Erklärungen – und was dagegen spricht" wide}

## ICF – Hauptproblem und Problemanalyse {#icf}

### {part}

- Partizipationsebene {#icf_part type="area"}
- Aktivitätsebene {#icf_activity type="area"}
- Funktions- und Strukturebene {#icf_body type="area" wide}
- Patienten-/Angehörigenziel {#goal_patient type="area"}
- PT-Ziel (SMART) {#goal_pt type="area"}
- Zielvereinbarung {#goal_agreement type="area" wide}

### PSFS – Patientenspezifische Funktionsskala (0 = nicht möglich, 10 = wie vor dem Problem) {table="psfs"}

- Aktivität (vom Patienten genannt) {#activity ph="z. B. Treppe steigen 2 Stockwerke" match}
- 0–10 {#score type="number" diff}

## Prognose mit Begründung {#prognosis}

### {part}

-  {#prognosis type="area" rows=4 wide}

## Therapieplan {#plan}

### {part}

- Plan (Methoden, Frequenz, Edukation, Heimprogramm, Hilfsmittel) {#plan type="area" rows=5 wide}
- Begründung / Evidenz {#plan_evidence type="area" ph="Leitlinie, Studienlage, Protokoll aus der Wissensdatenbank" wide}
- Re-Assessment geplant {#plan_reassess ph="z. B. nach 6 Behandlungen: NRS, PSFS, ODI"}
- Aufklärung über Befund, Prognose und Plan erfolgt; Einwilligung liegt vor {#consent type="check"}

## Zusätzliche Notizen {#zusatz}

### {part}

-  {#zusatz type="area" rows=4 wide}

## Zeichen für das Körperschema {symbols}

- Schmerz {#pain char="⚡︎"}

- Schwellung {#swelling char="(( ))"}

- Fraktur {#fracture char="#"}

- Druckschmerz {#tender char="×"}

- Läsion {#lesion char="●"}

- Ausstrahlung {#radiating char="→"}

- Sensibilitätsstörung {#sensory char="≈"}

## Ansichten des Körperschemas {views}

- Vorne {image="/static/body/body-front.png" w=1000 h=3093}

- Hinten {image="/static/body/body-back.png" w=1000 h=2905}

- Seitlich {image="/static/body/body-side.png" w=814 h=3999}
