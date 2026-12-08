# MSK 15 Configuration & Update Tool

**Developed by Sakuja290** · Native Windows-Anwendung · v0.3.0-beta.3

[English](README.md) | [Änderungshistorie](CHANGELOG.md) | [Protokoll](PROTOCOL.md)

Inoffizielles, eigenständiges Konfigurationsprogramm für das Kathrein MSK 15. Es aktualisiert **Transponderlisten**, nicht die Gerätefirmware. Keine Verbindung zum Hersteller Kathrein.

## Funktionen

- Native Windows-EXE (Go + Win32), ohne Browser, .NET-Laufzeit, Python oder SatMeter.exe.
- Deutsch/Englisch direkt umschaltbar, ohne Neustart.
- HEX-Import und -Export im proprietären Format (288 Datensätze), Prüfung der Adressen und sämtlicher Prüfsummen.
- Frei editierbarer Listenname mit 1–16 ASCII-Zeichen, Startbildschirm-Vorschau, Vorlagen `GER 4C+Sakuja290` und `GER4C+HERMANN`.
- Anzeige aller 32 Speicherplätze, Bearbeitung belegter und eindeutig dekodierbarer Einträge (Name, Frequenz, Empfangsebene, Symbolrate, FEC). Unbekannte Bytes bleiben erhalten; nicht dekodierbare belegte Plätze bleiben gesperrt. Freie Plätze können experimentell aus einem ausdrücklich ausgewählten bekannten Datensatz angelegt werden; belegte unterstützte Plätze lassen sich leeren. Live-Konfigurationsvorschau, Prüfung, Entwurf zurücksetzen und Profil-Differenzvorschau sind verfügbar.
- Automatische COM-Port-Erkennung (COM1–COM256), direkte Programmierung über das passende Datenkabel mit 57600 Baud / 8N1. Fortschritt anhand bestätigter Datensätze; Abbruch bei fehlender oder fehlerhafter Antwort.
- Automatische lokale Sicherheitskopien von Eingabe- und Ausgabedatei vor jeder Übertragung im Benutzer-Konfigurationsordner (`Sakuja290/MSK15/Backups`). Kein Auslesen des Gerätespeichers.

## Erste Verwendung

1. Funktionierende Original-HEX-Datei und Wiederherstellungsmöglichkeit bereithalten. Herstellerdateien sind nicht enthalten.
2. EXE öffnen, eine bekannte HEX-Datei laden, Listenname ändern und neue HEX speichern. Beim ersten direkten Test **ausschließlich die Versionskennung ändern** und die bereits erprobten Empfangsparameter beibehalten.
3. MSK 15 ausschalten, passendes Programmierkabel anschließen, Anzeige `Programmierung` kontrollieren. Kein TTL-Kabel ohne nachgewiesene elektrische Kompatibilität verwenden.
4. Andere Anwendungen am COM-Port schließen, Ports aktualisieren, korrekten Port auswählen und **MSK 15 programmieren** wählen. Warnung bestätigen. Kabel während der Übertragung nicht trennen.
5. Nach 288/288 bestätigten Datensätzen Kabel entfernen, Gerätestart, Listenname und Empfang auf allen vier Astra-Ebenen kontrollieren. Die Bestätigung ersetzt keinen dauerhaften Speicher- und Empfangstest.
6. Bei Fehler abbrechen und bekannte funktionierende Liste bereithalten; wenn möglich mit der erprobten Programmiermethode wiederherstellen. Wiederherstellung ist nicht garantiert. Bis zum erfolgreichen Gerätetest der neuen Übertragung sollte die bekannte Originalsoftware privat als Rückfalloption aufbewahrt werden.

## Teststatus und Grenzen

- Germany 3 V, Germany 4C und die am Gerät empfangsseitig erprobte Germany 5A T2 wurden lokal bytegenau importiert und exportiert. Diese Dateien sind **nicht Teil des Repositorys**.
- Automatisierte Tests prüfen Prüfsummen, Adressen, Versionsänderungen und simulierte COM-Bestätigungen einschließlich Fehlerfällen.
- Windows-EXE erfolgreich cross-kompiliert; GUI und direkte Übertragung wurden noch nicht unter Windows oder am physischen MSK 15 getestet. **Betaversion, kein Stable Release.**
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

Eigenständige Implementierung des beobachteten Dateiformats und seriellen Verhaltens. Keine Kathrein-EXE, Firmware, PDFs oder Original-HEX-Dateien im Repository veröffentlichen, sofern keine entsprechende Erlaubnis vorliegt. Für den selbst erstellten Quellcode wird die MIT-Lizenz vorgeschlagen (siehe `LICENSE`).

## Satellitenkatalog

`transponders.csv` enthält die Prüfung vom Dezember 2026: 4 praktisch getestete Astra-Plätze, 18 weitere gelistete bzw. vorgeschlagene Plätze, 7 ungeprüfte Altpositionen (OLD) und 3 freie Plätze. Das Profil wird nur auf bekannte Referenzdateien angewendet. Datenbankeinträge können veraltet sein; örtlicher Empfang und langfristige Verfügbarkeit sind nicht garantiert. Die Orbitalposition ist Teil des maximal 16 ASCII-Zeichen langen Anzeigenamens, kein separat bestätigtes Gerätefeld.
