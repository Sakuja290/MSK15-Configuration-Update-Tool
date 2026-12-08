# Changelog / Änderungshistorie

## 0.3.0-beta.7 — 2026-12-08

- Custom Profile by Sakuja290 naming, blank list and independent `.msk15draft` import/export, guarded against serial programming. / Neuer Profilname, Blanko-Liste und eigenes Entwurfsformat, gegen Geräteprogrammierung gesperrt.
- Illustrated DE/EN quick starts, cable wiring, beta.6 Windows test results. / Bebilderte DE/EN-Kurzanleitungen, Kabelbelegung, Windows-Test der Beta.6.
- Existing hardware HEX and serial protocol unchanged. / Geräte-HEX und serielles Protokoll unverändert.

## 0.3.0-beta.6 — 2026-12-08

- Recognize known RC1 outputs, migrate older naming variants to `-O`, and report an already current profile without error. Unknown custom bodies remain protected. / Bekannte RC1-Ausgaben erkennen, ältere Namen auf `-O` umstellen und bereits aktuelles Profil ohne Fehler melden. Individuell veränderte Listen bleiben geschützt.
- No changes to the serial protocol or reception parameters of known RC1 lists. / Keine Änderung des seriellen Protokolls oder der Empfangsparameter bekannter RC1-Listen.

## 0.3.0-beta.5 — 2026-12-08

- Beta.4 physical transfer confirmed: Windows 10 21H2, physical COM port, 288/288 ACKs, reboot, label, slot navigation and four Astra planes. / Praktischer Gerätetest der Beta.4 bestanden.
- Sole preset `GER4C+ SAKUJA290`; short `-O` suffix for unverified legacy records, retain position and actual band. / Einzige Vorlage, kurze Altkennzeichnung, Orbitalposition und Empfangsebene erhalten.
- Resizable/maximizable window, F11 maximize/restore, bold primary buttons and Unicode monospace previews. / Maximierbares Fenster, F11, markante Hauptbuttons und Unicode-Vorschau.
- Bilingual cable notes and SHA-256 release checksums. / Zweisprachige Kabelhinweise und SHA-256-Prüfsummen.
- Serial protocol unchanged. New UI and legacy names still need acceptance testing. / Serielles Protokoll unverändert; neue Oberfläche und Namen noch abzunehmen.

## 0.3.0-beta.4 — 2026-12-08

- Retain one standard label preset; free text remains available. / Nur eine Standardvorlage; freie Eingabe bleibt möglich.

## 0.3.0-beta.3 — 2026-12-08

- Live selected-slot preview with validity, RF/IF frequency, band, SR and FEC; green LCD-style configuration preview; no simulated reception readings. / Live-Platzvorschau mit Gültigkeit, HF/ZF, Ebene, SR und FEC; LCD-artige Konfigurationsvorschau ohne erfundene Messwerte.
- Clone a known slot into a free slot, clear supported slots, reset unapplied edits; hardware validation of new slots outstanding. / Bekannte Vorlage in freien Platz kopieren, unterstützte Plätze leeren und Entwurf zurücksetzen; Hardwaretest offen.
- Preview profile changes before acceptance and show selected port / transfer progress. / Profiländerungen vor Übernahme anzeigen, COM-Port und Übertragungsfortschritt darstellen.

## 0.3.0-beta.2 — 2026-12-08

- Persist language and COM port, port access test, TX/RX diagnostic log, GitHub releases link. / Sprache und COM-Port speichern, Portzugriff testen, TX/RX-Protokoll, Link zu GitHub-Releases.
- Experimental multisatellite catalog with provenance and OLD markers. / Experimenteller Satellitenkatalog mit Quellen und OLD-Markierungen.

## 0.3.0-beta.1 — 2026-12-08

- Native Windows GUI replacing the HTML editor. / Native Windows-Oberfläche statt HTML-Editor.
- German and English interface, live list-label preview and personal presets. / Deutsche und englische Oberfläche, Live-Vorschau und persönliche Vorlagen.
- Proprietary HEX import/export and supported transponder editing. / HEX-Import und -Export, Bearbeitung unterstützter Transponder.
- Experimental direct COM transfer, strict acknowledgement handling, progress and local safety copies. / Experimentelle direkte COM-Übertragung, Antwortprüfung, Fortschritt und lokale Sicherheitskopien.
- Source tests and GitHub Actions build for Windows x64/x86. / Quellcode-Tests und GitHub-Actions-Build für Windows x64/x86.
- Direct hardware upload and Windows GUI validation outstanding. / Direkte Übertragung und Windows-Oberfläche noch praktisch zu testen.
