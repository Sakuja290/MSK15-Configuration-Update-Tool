# MSK 15 Configuration & Update Tool

**Developed by Sakuja290** · Windows / Linux / macOS · v1.2.0

[English](README.md) | [Änderungshistorie](CHANGELOG.md) | [Protokoll](PROTOCOL.md)

Inoffizielles, eigenständiges Konfigurationsprogramm für das Kathrein MSK 15. Es aktualisiert **Transponderlisten**, nicht die Gerätefirmware. Keine Verbindung zum Hersteller Kathrein.

> [!WARNING]
> **Nutzung auf eigene Gefahr.** Die Software wird kostenlos und ohne Garantie oder Gewährleistung bereitgestellt, soweit gesetzlich zulässig. Die Nutzung, insbesondere die Programmierung des Messgeräts und der Nachbau oder Umbau von Programmierkabeln, erfolgt auf eigene Gefahr. Sakuja290 und die Mitwirkenden haften nicht für unmittelbare oder mittelbare Schäden, insbesondere Geräteschäden, Datenverlust, Fehlkonfigurationen, Empfangsausfälle oder Folgeschäden, soweit ein Haftungsausschluss gesetzlich zulässig ist. Unberührt bleiben insbesondere die Haftung für Vorsatz und grobe Fahrlässigkeit, für schuldhaft verursachte Schäden an Leben, Körper oder Gesundheit sowie sonstige zwingende gesetzliche Haftung. Vor der Programmierung sind die Kompatibilität der Hardware und des Kabels, die Konfiguration und eine geeignete Wiederherstellungsmöglichkeit eigenverantwortlich zu prüfen. Eine erfolgreiche Wiederherstellung oder fehlerfreie Funktion wird nicht garantiert. Siehe [Haftungshinweis](DISCLAIMER.md).

## Ohne HEX-Datei starten

1. **Blankoliste** öffnet 32 freie Plätze direkt in der App.
2. **Custom Profil by Sakuja290 anwenden…** lädt den integrierten Katalog nach Bestätigung.
3. Namen, Frequenzen, Empfangsebene, Symbolrate und FEC bearbeiten und mit **Übernehmen** bestätigen. Die Vorschau wird sofort aktualisiert.
4. **Speichern…** erzeugt lokal eine echte `.hex`. Keine Originaldatei oder Portalregistrierung erforderlich. Alte `.msk15draft`-Dateien lassen sich öffnen und als HEX speichern. Doppelte Endungen werden abgewiesen.
5. COM-Port auswählen und **MSK 15 programmieren…**. Das Geräteformat wird vor dem Senden erzeugt. Mindestens ein Transponder ist erforderlich. Komplett leere Listen lassen sich speichern, aber nicht aus der App programmieren.

**HEX-Basis…** ist optional: belegte Entwurfsplätze auf eine bekannte Altdatei übernehmen und deren unbekannte Bytes erhalten. Generierte HEX-Dateien werden nur bei bytegenauer Regenerierbarkeit im flexiblen Editor geöffnet; sonst bleiben die vorhandenen Bytes erhalten.

[Bebilderte Windows-Anleitung (v1.1.0)](docs/MSK15_Quickstart_DE.docx) · [Downloads](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/releases)

## Funktionen

- Native Windows-EXE (Go + Win32), ohne Browser, .NET-Laufzeit, Python oder SatMeter.exe.
- Deutsch/Englisch direkt umschaltbar, ohne Neustart.
- HEX-Import und -Export im proprietären Format (288 Datensätze), Prüfung der Adressen und sämtlicher Prüfsummen.
- Frei editierbarer Listenname mit 1–16 ASCII-Zeichen, Startbildschirm-Vorschau, einzige Standardvorlage `GER4C+ SAKUJA290`.
- Anzeige aller 32 Speicherplätze, Bearbeitung belegter und eindeutig dekodierbarer Einträge (Name, Frequenz, Empfangsebene, Symbolrate, FEC). Unbekannte Bytes bleiben erhalten; nicht dekodierbare belegte Plätze bleiben gesperrt. Freie Plätze können experimentell aus einem ausdrücklich ausgewählten bekannten Datensatz angelegt werden; belegte unterstützte Plätze lassen sich leeren. Live-Konfigurationsvorschau, Prüfung, Entwurf zurücksetzen und Profil-Differenzvorschau sind verfügbar.
- Automatische COM-Port-Erkennung (COM1–COM256), direkte Programmierung über das passende Datenkabel mit 57600 Baud / 8N1. Fortschritt anhand bestätigter Datensätze; Abbruch bei fehlender oder fehlerhafter Antwort.
- Automatische lokale Sicherheitskopien der Ausgabedatei und, falls vorhanden, Eingabe-HEX vor jeder Übertragung im Benutzer-Konfigurationsordner (`Sakuja290/MSK15/Backups`). Kein Auslesen des Gerätespeichers.

- Skalierbares, maximierbares Fenster (Maximieren oder F11 für Maximieren/Wiederherstellen), fett hervorgehobene Hauptaktionen und Unicode-LCD-Vorschau.

## Kabel und Anschluss

Siehe [RS-232-Kabeldokumentation](CABLE.md) für die Standard-PC-Pinbelegung und den Stand der verifizierten Gerätebelegung.

## Erste Verwendung

1. Falls vorhanden, funktionierende HEX-Datei und Wiederherstellungsmöglichkeit bereithalten. Originaldateien des Herstellers sind nicht enthalten.
2. EXE öffnen, Blankoliste erstellen und Custom Profil anwenden. HEX speichern und Parameter vor der Programmierung prüfen. Alternativ eine eigene funktionierende HEX laden.
3. MSK 15 ausschalten, passendes Programmierkabel anschließen, Anzeige `Programmierung` kontrollieren. Kein TTL-Kabel ohne nachgewiesene elektrische Kompatibilität verwenden.
4. Andere Anwendungen am COM-Port schließen, Ports aktualisieren, korrekten Port auswählen und **MSK 15 programmieren** wählen. Warnung bestätigen. Kabel während der Übertragung nicht trennen.
5. Nach 288/288 bestätigten Datensätzen Kabel entfernen, Gerätestart, Listenname und Empfang auf allen vier Astra-Ebenen kontrollieren. Die Bestätigung ersetzt keinen dauerhaften Speicher- und Empfangstest.
6. Bei Fehler abbrechen und bekannte funktionierende Liste bereithalten; wenn möglich mit der erprobten Programmiermethode wiederherstellen. Wiederherstellung ist nicht garantiert. Die bekannte Originalsoftware als Rückfalloption privat aufbewahren.

## Teststatus und Grenzen

- Germany 3 V, Germany 4C und die am Gerät empfangsseitig erprobte Germany 5A T2 wurden lokal bytegenau importiert und exportiert. Diese Dateien sind **nicht Teil des Repositorys**.
- Automatisierte Tests prüfen Prüfsummen, Adressen, Versionsänderungen und simulierte COM-Bestätigungen einschließlich Fehlerfällen.
- Beta.4 wurde am 08.12.2026 unter Windows 10 21H2 an einem physischen COM-Port praktisch getestet: 288/288 Datensätze bestätigt, regulärer Gerätestart, individueller Listenname, alle Speicherplätze durchschaltbar und Empfang auf allen vier Astra-19,2°-Ebenen. Beta.6 wurde unter Windows 10 21H2 mit Profilanwendung und 288/288 bestätigten Datensätzen getestet. Die eigenständig erzeugte Profildatei wurde am 08.12.2026 vom Entwickler erfolgreich programmiert und empfangsseitig geprüft. Version 1.1.0 erzeugt dieselbe Testdatei bytegenau; die integrierte Windows-Oberfläche und beliebige eigene Kombinationen sind noch praktisch abzunehmen.
- Keine Firmwareaktualisierung, kein DVB-S2, kein Gerätespeicher-Auslesen, kein Online-Transponderdienst und keine beliebige Symbolratenkodierung. Einige Betriebssystem- oder Treiberdiagnosen können in der Systemsprache erscheinen.
- EXE nicht digital signiert; Windows SmartScreen kann eine Warnung ausgeben.

## Erstellung und Tests

Go 1.23 oder neuer; keine externen Go-Bibliotheken.

```powershell
go test ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o MSK15.exe .
```

Linux/macOS-Cross-Build und optionale lokale Originaldatei-Tests siehe [englische README](README.md). GitHub Actions baut Windows x64 und x86 und stellt die EXE als Workflow-Artefakt bereit.

## Veröffentlichung

Eigenständige Implementierung des beobachteten Dateiformats und seriellen Verhaltens. Der Generator verwendet begrenzte beobachtete technische Kompatibilitätskonstanten; deren genaue Bedeutung ist nicht vollständig geklärt (PROTOCOL.md). Eine rechtliche Freigabe durch Kathrein wird nicht behauptet. Keine Kathrein-EXE, Firmware, PDFs oder Original-HEX-Dateien im Repository veröffentlichen, sofern keine entsprechende Erlaubnis vorliegt. Für den selbst erstellten Quellcode wird die MIT-Lizenz vorgeschlagen (siehe `LICENSE`).

## Satellitenkatalog

`transponders.csv` enthält die Prüfung vom Dezember 2026: 4 praktisch getestete Astra-Plätze, 18 weitere gelistete bzw. vorgeschlagene Plätze, 7 ungeprüfte Altpositionen (`-O`) und 3 freie Plätze. Das Profil ist direkt auf generierte Listen sowie bekannte Referenzdateien und frühere RC1-Ausgaben anwendbar. Erneutes Anwenden ist ohne Änderungen möglich; frühere RC1-Namensvarianten werden ohne Änderung der Empfangsparameter auf `-O` umgestellt. Unbekannte individuelle Änderungen bleiben geschützt. `-O` kennzeichnet nicht zuverlässig bestätigte Altparameter, nicht zwingend abgeschaltete Transponder. Satellitenname, Orbitalposition und tatsächliche Empfangsebene bleiben erhalten. Das Profil erzeugt auch ohne Ausgangsdatei lokal die aktualisierte HEX. Datenbankeinträge können veraltet sein; örtlicher Empfang und langfristige Verfügbarkeit sind nicht garantiert. Die Orbitalposition ist Teil des maximal 16 ASCII-Zeichen langen Anzeigenamens, kein separat bestätigtes Gerätefeld.

## Linux und macOS

Version 1.2.0 ergänzt eine eigenständige Desktop-Oberfläche mit Tk und demselben Go-HEX-Kern. Linux x64/ARM64 und macOS Intel/Apple Silicon sind als Zielplattformen eingerichtet. Die Linux-Oberfläche und die serielle Kommunikation über Pseudoterminals wurden lokal getestet; echte Geräteübertragung unter Linux/macOS steht noch aus. Die macOS-App ist nicht notarisiert. Siehe [Installation und serielle Schnittstellen](docs/DESKTOP.md). Die bebilderte Windows-Anleitung zeigt weiterhin den erprobten Windows-Ablauf.

## Hardwaretests durch die Community

Windows wurde an einem echten MSK 15 erprobt. Für Linux und macOS sind praktische Gerätetests durch die Community willkommen; die physische Übertragung auf diesen Plattformen ist noch nicht bestätigt. Bitte erfolgreiche Tests ebenso wie Fehler über den [Hardware-Testbericht](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=hardware_test.md) oder [Fehlerbericht](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=bug_report.md) melden. Betriebssystem, Architektur, Adapter-Chipsatz, Port, bestätigte Datensätze, Neustart und Empfang angeben. Persönliche Daten aus Protokollen und Bildern entfernen. Vor der Programmierung eine bekannte Wiederherstellungsmöglichkeit bereithalten.
