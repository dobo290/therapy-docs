---
id: speech-therapy-icf-de
name: "Logopädischer Befund (ICF-orientiert)"
version: 0.1.0
profession: speech-language-pathology
language: de
translation_of: speech-therapy-icf
licence: CC-BY-SA-4.0
author: PhysioBase
description: "ICF-oriented speech and language therapy assessment: referral and context, history, red and yellow flags, communication and participation, language system, speech, voice, orofacial function, swallowing, outcome measures, plan and prognosis, with optional paediatric, neurogenic and fluency sections."
homepage: "https://github.com/dobo290/therapy-docs"
minimum_app_version: 0.27.0
review_status: draft
tags: icf, speech-therapy, language, voice, swallowing
---

# Logopädischer Befund (ICF-orientiert)

## Patientendaten und Auftrag {#patient}

### {part}

- Zuweisungsdiagnose {#diag}
- Beginn der Auffälligkeit {#onset}
- Zuweisende Stelle {#referrer ph="z. B. Hausarzt, HNO, Klinik, Schule"}
- Auftrag und Fragestellung {#order type="area" ph="z. B. Abklärung der Verständlichkeit, Stimmbelastung im Beruf, Schluckfähigkeit" rows=3 wide}
- Verordnete Menge und Frequenz {#prescription ph="z. B. 10 × 45 min"}
- Kostenträger {#funding}
- Hauptsprache und Mehrsprachigkeit {#languages ph="z. B. Deutsch als Zweitsprache, Erstsprache Türkisch"}
- Bezugspersonen {#caregivers ph="Name, Rolle, Erreichbarkeit"}
- Kontraindikationen {#contra type="area"}
- Medikamente und Dosierung {#meds type="area"}
- Aufklärung und Einwilligung erfolgt {#consent type="check"}

## Anamnese {#anamnese}

### {part}

- Anliegen der Patientin/des Patienten {#concern type="area" rows=3 wide}
- Beginn, Verlauf und Auslöser {#course type="area"}
- Bisherige Diagnostik und Therapie {#history type="area"}
- Hörstatus {#hearing type="area" ph="z. B. Hörtest unauffällig, Hörgerät links, Cochlea-Implantat"}
- Kommunikationssituation im Alltag {#dailyCommunication type="area" ph="Wer spricht mit wem, in welchen Situationen, was gelingt, was nicht?" rows=3 wide}
- Auswirkungen auf Beruf, Schule und Sozialleben {#impact type="area"}
- Beobachtungen der Bezugspersonen {#observer type="area"}
- Erwartungen an die Therapie {#expectations type="area" wide}

## Screening: Red & Yellow Flags {#screening}

### Red Flags (Hinweise auf ernste Probleme)

- Heiserkeit länger als drei Wochen ohne Abklärung {#rf_hoarse type="check"}
- Schluckstörung mit Husten oder Aspirationsverdacht {#rf_aspiration type="check"}
- Akute Atemnot oder Stridor {#rf_airway type="check"}
- Ungewollter Gewichtsverlust {#rf_weight type="check"}
- Progrediente neurologische Ausfälle {#rf_neuro type="check"}
- Plötzlicher Hörverlust {#rf_hearing type="check"}
- Suizidalität oder Selbstgefährdung {#rf_suicide type="check"}
- Hinweise auf Vernachlässigung oder Gewalt {#rf_safety type="check"}
- Bewertung und Vorgehen {#rf_action type="area" ph="z. B. keine Red Flags · HNO-Vorstellung am … · Rücksprache mit …" wide}

### Yellow / Blue Flags (Risiko für Chronifizierung und Teilhabeverlust)

- Geringe Krankheitseinsicht oder Motivation {#yf_insight type="check"}
- Angst vor dem Sprechen, Scham {#yf_shame type="check"}
- Soziale Isolation oder Rückzug {#yf_social type="check"}
- Hoher Leidensdruck {#yf_distress type="check"}
- Zugangsprobleme (Weg, Zeit, Betreuung) {#yf_access type="check"}
- Fehlende Unterstützung im Umfeld {#yf_support type="check"}
- Bewertung und Vorgehen {#yf_action type="area" ph="z. B. Aufklärung, Anbindung an … , Dolmetscher" wide}

## ICF – Problemanalyse und Ziele {#icf}

### {part}

- Körperfunktionen und -strukturen {#icfBody type="area"}
- Aktivitäten {#icfActivity type="area"}
- Partizipation {#icfPart type="area"}
- Förderliche Umweltfaktoren {#envPos type="area"}
- Hemmende Umweltfaktoren {#envNeg type="area"}
- Personbezogene Faktoren {#personal type="area"}
- Hauptziel der Patientin/des Patienten {#goalClient type="area" wide}
- SMART-Ziel {#goalSmart type="area" wide}
- Zielvereinbarung {#goalAgreement type="area" wide}

### Ziele und Verlauf {table="goals"}

- Ziel {#goal ph="z. B. im Gespräch verständlich bleiben" match}
- ICF-Code {#code ph="z. B. d350"}
- Messmethode {#measure ph="z. B. Beobachtung, Skala, Sprachprobe"}
- Ausgangswert {#baseline ph="z. B. 4 von 10"}
- Aktuell {#current ph="z. B. 6 von 10" diff}
- Zielwert {#target ph="z. B. 8 von 10"}
- Erreicht am {#reached type="date"}

## Kommunikation und Sprache im Alltag {#kommunikation}

### {part}

- Spontansprache {#spontaneous type="area" ph="Flüssigkeit, Umfang, Wortschatz, Satzbau, Auffälligkeiten" rows=3 wide}
- Kommunikationsverhalten und Pragmatik {#pragmatics type="area" ph="Blickkontakt, Turn-Taking, Themeninitiative"}
- Verständlichkeit im Alltag {#intelligibility type="area"}
- Kommunikationspartner und Strategien {#partners type="area"}
- Unterstützte Kommunikation {#aac type="area" ph="z. B. Talker, Kommunikationstafel, Gebärden"}

## Sprachsystem {#sprache}

### Sprachverständnis und Sprachproduktion

- Wortverständnis {#wordComprehension type="area"}
- Satzverständnis {#sentenceComprehension type="area"}
- Wortfindung und Lexikon {#wordFinding type="area"}
- Semantik {#semantics type="area"}
- Morphologie und Syntax {#grammar type="area"}
- Phonologie und Phonematik {#phonology type="area"}
- Lesen {#reading type="area"}
- Schreiben {#writing type="area"}
- Auffällige Beispiele {#languageExamples type="area" ph="Äußerungen im Original notieren" wide}

## Sprechen {#sprechen}

### {part}

- Artikulation und Phonetik {#articulation type="area"}
- Redefluss (Stottern, Poltern) {#fluency type="area"}
- Sprechapraxie {#apraxia type="area"}
- Dysarthrie und Sprechmotorik {#dysarthria type="area"}
- Sprechtempo und Prosodie {#prosody type="area"}
- Verständlichkeit beim freien Sprechen {#speechIntelligibility type="area"}
- Stimmeinsatz und Sprechanstrengung {#effort type="area"}

## Stimme {#stimme}

### {part}

- Stimmklang {#voiceQuality type="area" ph="z. B. rau, behaucht, gepresst, instabil"}
- Sprechstimmlage {#pitch ph="z. B. tief, normal, zu hoch"}
- Stimmumfang und Belastbarkeit {#voiceRange type="area"}
- Atmung und Atemstütze {#breathing type="area"}
- Hörbarkeit und Lautstärke {#loudness type="area"}
- Stimmhygiene und berufliche Belastung {#voiceHygiene type="area"}
- HNO- oder phoniatrischer Befund {#entFindings type="area" ph="z. B. Stroboskopie: …"}

## Orofazialer Bereich {#orofazial}

### {part}

- Lippen {#lips type="area"}
- Zunge {#tongue type="area"}
- Gaumen und Rachen {#palate type="area"}
- Gebiss und Zahnersatz {#teeth}
- Tonus und Willkürbewegungen {#orofacialTone type="area"}
- Speichelfluss {#saliva}
- Mundschluss und Atmung {#mouthClosure}

## Schlucken {#schlucken}

### {part}

- Klinische Schluckuntersuchung {#swallowExam type="area" rows=3 wide}
- Kostform und Konsistenz {#swallowDiet ph="z. B. fest, weich, passiert, Flüssigkeit angedickt"}
- Aspirationsrisiko {#aspirationRisk type="select" options="niedrig, mittel, hoch"}
- Maßnahmen bei hohem Risiko {#aspirationAction type="area" ph="z. B. Konsistenz anpassen, Lagerung, Absaugung, ärztliche Rücksprache" wide depends="aspirationRisk=hoch"}
- Sondierung oder PEG {#tube}
- Empfehlungen {#swallowPlan type="area" wide}

### Warnzeichen bei der Nahrungsaufnahme

- Husten oder Würgen beim Essen {#sw_cough type="check"}
- Stimmveränderung nach dem Schlucken {#sw_voice type="check"}
- Näselnde Sprache nach dem Schlucken {#sw_nasal type="check"}
- Häufiges Räuspern oder Globusgefühl {#sw_throat type="check"}
- Verlängerte Essensdauer oder Erschöpfung {#sw_endurance type="check"}
- Ungewollter Gewichtsverlust {#sw_weight type="check"}

## Verlaufsmessungen {#measures}

### {part}

- Ausgangswert und Verlauf {#measuresNote type="area" ph="Werte in die Tabelle; hier Beobachtungen und Rahmenbedingungen" wide}

### Verlaufsmessungen (PROMs und Sprachproben) {table="measures"}

- Instrument oder Verfahren {#tool ph="z. B. Sprachprobe, Verständlichkeitsskala" match}
- Wert {#value ph="z. B. 4" diff}
- Skala oder Einheit {#unit ph="z. B. 0–10, Punkte, Sekunden"}
- Datum {#date type="date"}
- Bemerkung {#note}

## Therapieplan {#plan}

### {part}

- Schwerpunkte und Ziele {#planFocus type="area" wide}
- Methoden und Vorgehen {#planMethods type="area" wide}
- Übungen und Heimprogramm {#planHome type="area"}
- Beratung, Edukation und Angehörigenarbeit {#planEducation type="area"}
- Unterstützte Kommunikation und Hilfsmittel {#planAac type="area"}
- Frequenz, Setting und Dauer {#planSetting ph="z. B. 1 ×/Woche, 45 min, Hausbesuch"}
- Zusammenarbeit und Schnittstellen {#planNetwork type="area" ph="z. B. HNO, Neurologie, Pädiatrie, Ergotherapie, Schule, Kita"}
- Re-Assessment geplant {#planReassess ph="z. B. nach 8 Einheiten: Sprachprobe und Verständlichkeit"}

## Prognose {#prognosis}

### {part}

- Prognose mit Begründung {#prognosis type="area" rows=4 wide}

## Fachbereich: Kindersprache {#kindersprache specialty}

### {part}

- Sprachentwicklungsstand {#childLanguage type="area"}
- Meilensteine {#childMilestones type="area"}
- Wortschatz {#childVocabulary type="area"}
- Grammatik {#childGrammar type="area"}
- Aussprache {#childSpeech type="area"}
- Hörvermögen und Hörtestung {#childHearing type="area"}
- Spiel- und Interaktionsverhalten {#childPlay type="area"}
- Elternarbeit und Beratung {#childParents type="area"}

## Fachbereich: Neurogene Kommunikationsstörungen {#neuro specialty}

### {part}

- Spontansprache und Kommunikationsfähigkeit {#aphasiaSpontaneous type="area"}
- Nachsprechen {#aphasiaRepetition type="area"}
- Benennen {#aphasiaNaming type="area"}
- Sprachverständnis {#aphasiaComprehension type="area"}
- Lesen und Schreiben {#aphasiaWritten type="area"}
- Kommunikationsstrategien {#aphasiaStrategies type="area"}
- Fazialisparese {#neuroFacial type="area"}
- Hilfsmittel und Unterstützte Kommunikation {#neuroAac type="area"}

## Fachbereich: Redefluss {#fluency specialty}

### {part}

- Kernsymptome und Begleitsymptome {#stutterCore type="area"}
- Sprechangst und Vermeidungsverhalten {#stutterFear type="area"}
- Situationen und Auslöser {#stutterSituations type="area"}
- Kommunikationsfähigkeit im Alltag {#stutterDaily type="area"}

## Zusätzliche Notizen {#notes}

### {part}

- Notizen {#notes type="area" rows=4 wide}
