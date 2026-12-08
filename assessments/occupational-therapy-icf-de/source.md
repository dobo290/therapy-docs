---
id: occupational-therapy-icf-de
name: "Ergotherapeutischer Befund (ICF-orientiert)"
version: 0.1.0
profession: occupational-therapy
language: de
translation_of: occupational-therapy-icf
licence: CC-BY-SA-4.0
author: PhysioBase
description: "ICF-oriented occupational therapy assessment: referral and context, red and yellow flags, occupational profile, activity analysis, body functions, cognition and perception, environment and aids, outcome measures, goals, treatment plan and prognosis, with optional specialty sections."
homepage: "https://github.com/dobo290/therapy-docs"
minimum_app_version: 0.27.0
review_status: draft
tags: icf, occupational-therapy, activities-of-daily-living, environment, goals
---

# Ergotherapeutischer Befund (ICF-orientiert)

## Patientendaten und Auftrag {#patient}

### {part}

- Zuweisungsdiagnose {#diag}
- Datum der Schädigung/Erkrankung/OP {#onset}
- Zuweisende Stelle {#referrer ph="z. B. Hausarzt, Klinik, Kostenträger"}
- Auftrag und Fragestellung {#order type="area" ph="z. B. Abklärung der Selbstständigkeit im Alltag, Hilfsmittelberatung, Arbeitsfähigkeit" rows=3 wide}
- Verordnete Menge und Frequenz {#prescription ph="z. B. 10 × 45 min"}
- Kostenträger {#funding}
- Kontraindikationen {#contra type="area"}
- Medikamente und Dosierung {#meds type="area"}
- Aktuelle Hilfsmittel {#aidsCurrent type="area"}
- Aufklärung und Einwilligung erfolgt {#consent type="check"}

## Screening: Red & Yellow Flags {#screening}

### Red Flags (Hinweise auf ernste Probleme)

- Ungewollter Gewichtsverlust {#rf_weight type="check"}
- Fieber, Infektzeichen, Immunsuppression {#rf_fever type="check"}
- Nächtlicher Ruheschmerz ohne Belastungsbezug {#rf_night type="check"}
- Progrediente neurologische Ausfälle {#rf_neuro type="check"}
- Sturzereignis oder deutliches Sturzrisiko {#rf_fall type="check"}
- Hinweise auf Vernachlässigung, Gewalt oder Selbstgefährdung {#rf_safety type="check"}
- Kardiopulmonale Warnzeichen {#rf_cardio type="check"}
- Bewertung und Vorgehen {#rf_action type="area" ph="z. B. keine Red Flags · Rücksprache mit … am …" wide}

### Yellow / Blue Flags (Risiko für Chronifizierung und Teilhabeverlust)

- Depressive Symptomatik, Antriebslosigkeit {#yf_mood type="check"}
- Angst vor Betätigung, Vermeidungsverhalten {#yf_fear type="check"}
- Katastrophisieren, geringe Selbstwirksamkeit {#yf_cata type="check"}
- Soziale Isolation {#yf_social type="check"}
- Überforderung von Angehörigen {#yf_care type="check"}
- Finanzielle oder rechtliche Not {#yf_finance type="check"}
- Screening-Instrument und Ergebnis {#screen_tool ph="z. B. PHQ-9 (Summe 12), Örebro-Kurzform 48" wide}
- Bewertung und Vorgehen {#yf_action type="area" ph="z. B. Aufklärung, Aktivitätsaufbau, Anbindung an …" wide}

## Betätigungsanamnese {#bet-anamnese}

### {part}

- Aktueller Tagesablauf {#dayRoutine type="area" ph="Von morgens bis abends, mit Pausen, Unterstützung und Belastungsspitzen" rows=4 wide}
- Rollen und Verpflichtungen {#roles type="area" ph="z. B. Mutter, Angestellte, pflegende Angehörige, Ehrenamt"}
- Bedeutsame Betätigungen {#meaningful type="area" ph="Was ist der Person wichtig? Was soll wieder möglich sein?"}
- Prioritäten der Patientin/des Patienten {#priorities type="area" wide}
- Alltag vor der Erkrankung {#before type="area"}
- Bisherige Therapien und Erfahrungen {#therapyHistory type="area"}
- Unterstützung durch Angehörige {#support type="area"}
- Belastung durch die Beschwerden (NRS 0–10) {#nrsNow type="nrs"}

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

- Betätigung oder Ziel {#goal ph="z. B. Anziehen Oberkörper selbstständig" match}
- ICF-Code {#code ph="z. B. d540"}
- Messmethode {#measure ph="z. B. Beobachtung, Zielerreichungsskala"}
- Ausgangswert {#baseline ph="z. B. 3 von 10"}
- Aktuell {#current ph="z. B. 6 von 10" diff}
- Zielwert {#target ph="z. B. 8 von 10"}
- Erreicht am {#reached type="date"}

## Betätigungsanalyse {#activities}

### Aktivitäten des täglichen Lebens {table="activities"}

- Aktivität {#activity ph="z. B. Anziehen Oberkörper" match}
- Bereich {#area type="select" options="Selbstversorgung, Haushalt, Mobilität, Arbeit/Ausbildung, Freizeit/Spiel, Soziales"}
- Selbstständigkeit {#independence type="select" options="selbstständig, teilweise selbstständig, Übernahme erforderlich, nicht möglich" diff}
- Hilfsmittel oder Anpassung {#aids ph="z. B. Duschhocker, verlängerter Griff"}
- Bemerkung {#note ph="z. B. benötigt Pause nach 5 Minuten"}

### {part}

- Beobachtete Handlungsausführung {#performance type="area" ph="Motorisch, planerisch, sensorisch – was gelingt, was bricht ab?" rows=3 wide}
- Ausdauer, Belastung und Pausenmanagement {#endurance type="area"}
- Sicherheit im Alltag {#safety type="area" ph="z. B. Sturzrisiko, Herd, Medikamente, Wege außer Haus"}

## Körperliche und sensomotorische Befunderhebung {#body}

### Inspektion {collapsible}

- Inspektionsbefund {#inspection type="area" ph="Haltung, Haut, Ödeme, Narben, Atmung, Auffälligkeiten" wide}

### Bewegungsausmaß {table="rom" collapsible}

- Gelenk {#joint ph="z. B. Schulter rechts" match}
- Bewegung {#move ph="Flex/Abduktion" match}
- Aktiv {#act ph="z. B. 0-0-120" diff}
- Passiv {#pass diff}
- Endgefühl {#end ph="z. B. elastisch"}
- Schmerz {#pain type="select" options="nein, bei Endstellung, während der Bewegung"}

### Muskelkraft {table="strength" collapsible}

- Muskelgruppe {#muscle ph="z. B. Quadrizeps" match}
- Rechts (0–5) {#right ph="z. B. 4+" diff}
- Links (0–5) {#left ph="z. B. 4" diff}

### Tonus, Koordination und Gleichgewicht {collapsible}

- Muskeltonus {#tone type="area" ph="z. B. normal, erhöht, erniedrigt, wechselnd"}
- Koordination {#coordination type="area"}
- Gleichgewicht und Transfer {#balance type="area" ph="z. B. Stand, Transfer Bett–Rollstuhl, Treppe"}
- Grobmotorik {#grossMotor type="area"}

### Feinmotorik, Handfunktion und Sensibilität {collapsible}

- Feinmotorik {#fineMotor type="area" ph="z. B. Pinzettengriff, Kraftdosierung, Geschwindigkeit"}
- Handfunktion {#handFunction type="area"}
- Sensibilität und Wahrnehmung {#sensation type="area"}
- Schmerz und Missempfindung {#painQuality type="area"}

## Kognition, Wahrnehmung und Handlungsplanung {#cognition}

### {part}

- Aufmerksamkeit und Konzentration {#attention}
- Gedächtnis und Orientierung {#memory}
- Exekutive Funktionen und Handlungsplanung {#executive}
- Räumlich-konstruktive Leistungen {#spatial}
- Körperwahrnehmung und Körperschema {#bodyImage}
- Halbseitenvernachlässigung (Neglect) {#neglect}
- Apraxie {#apraxia}
- Wahrnehmung (Sehen, Hören, Tasten) {#perception}
- Kommunikation und Interaktion {#communication ph="Sprache, Hilfsmittel, Unterstützte Kommunikation – bei Bedarf Zusammenarbeit mit Logopädie"}
- Auffälligkeiten im Alltag {#cognitionDaily type="area" wide}

## Umwelt, Hilfsmittel und Anpassung {#environment}

### {part}

- Wohnung und Zugänglichkeit {#homeAccess type="area" ph="Treppen, Türbreiten, Bad, Küche, Schwellen" wide}
- Arbeitsplatz und Arbeitsabläufe {#workplace type="area"}
- Hilfsmittelbedarf {#aidsNeed type="area"}
- Wohnraumanpassung {#adaptation type="area"}
- Unterstützung und Pflege {#careSupport type="area"}
- Kostenträger und Finanzierung {#fundingAids}
- Mobilität außer Haus und Verkehrssicherheit {#mobilityOutside type="area"}

## Verlaufsmessungen {#measures}

### {part}

- Ausgangswert und Verlauf {#measuresNote type="area" ph="Werte in die Tabelle; hier Beobachtungen und Rahmenbedingungen" wide}

### Verlaufsmessungen (PROMs und Beobachtung) {table="measures"}

- Instrument oder Verfahren {#tool ph="z. B. Zielerreichungsskala, Tagesprotokoll" match}
- Wert {#value ph="z. B. 4" diff}
- Skala oder Einheit {#unit ph="z. B. 0–10, Minuten, Punkte"}
- Datum {#date type="date"}
- Bemerkung {#note}

## Therapieplan {#plan}

### {part}

- Schwerpunkte und Ziele {#planFocus type="area" wide}
- Betätigungsorientierte Interventionen {#planInterventions type="area" wide}
- Adaption von Tätigkeit und Umfeld {#planAdaptation type="area"}
- Hilfsmittel und Anpassungen {#planAids type="area"}
- Edukation, Beratung und Angehörigenarbeit {#planEducation type="area"}
- Heimprogramm und Selbstmanagement {#planHome type="area"}
- Frequenz, Setting und Dauer {#planSetting ph="z. B. 1 ×/Woche, 45 min, Hausbesuch"}
- Zusammenarbeit und Schnittstellen {#planNetwork type="area" ph="z. B. Arzt, Pflege, Arbeitgeber, Logopädie, Psychiatrie"}
- Re-Assessment geplant {#planReassess ph="z. B. nach 6 Einheiten: Zielerreichung und Tagesprotokoll"}

## Prognose {#prognosis}

### {part}

- Prognose mit Begründung {#prognosis type="area" rows=4 wide}

## Fachbereich: Handtherapie {#hand specialty}

### {part}

- Schienenversorgung {#handSplint type="area"}
- Narben und Ödem {#handScar type="area"}
- Sensibilität und Handfunktion {#handSens type="area"}
- Gelenkschutz und Belastungsaufbau {#handLoad type="area"}

## Fachbereich: Pädiatrie {#paed specialty}

### {part}

- Entwicklung und Meilensteine {#paedDevelopment type="area"}
- Spiel und Interaktion {#paedPlay type="area"}
- Feinmotorik und Graphomotorik {#paedFine type="area"}
- Schule und Alltag {#paedSchool type="area"}
- Elternarbeit und Beratung {#paedParents type="area"}

## Fachbereich: Psychiatrie und Arbeit {#psy specialty}

### {part}

- Psychischer Befund im Alltag {#psyState type="area" ph="Antrieb, Affekt, Spannung, Belastbarkeit"}
- Tagesstruktur und Rhythmisierung {#psyRoutine type="area"}
- Selbst- und Fremdwahrnehmung {#psyPerception type="area"}
- Arbeitsfähigkeit und Belastungserprobung {#psyWork type="area"}
- Teilhabe und soziale Kontakte {#psySocial type="area"}

## Zusätzliche Notizen {#notes}

### {part}

- Notizen {#notes type="area" rows=4 wide}
