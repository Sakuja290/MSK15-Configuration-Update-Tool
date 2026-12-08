# MSK 15 Desktop – Linux & macOS / Version 1.2.0

> [!WARNING]
> **Use at your own risk / Nutzung auf eigene Gefahr.** No warranty or liability to the extent permitted by law; mandatory statutory liability remains unaffected. / Keine Garantie, Gewährleistung oder Haftung, soweit gesetzlich zulässig; zwingende gesetzliche Haftung bleibt unberührt. See / Siehe [Disclaimer](../DISCLAIMER.md).

## Deutsch

### Installation
- Linux: passendes `MSK15-linux-amd64.tar.gz` (Intel/AMD) oder `MSK15-linux-arm64.tar.gz` entpacken. Im Ordner `MSK15` die Datei `MSK15` starten (`./MSK15`). Der gesamte Ordner muss erhalten bleiben. Ein grafischer Desktop und zu Ubuntu 22.04 kompatible Systembibliotheken sind erforderlich. Andere Distributionen wurden nicht einzeln erprobt.
- macOS: passende ZIP für Intel (`macos-amd64`) oder Apple Silicon (`macos-arm64`) entpacken. `MSK15.app` in Programme verschieben und öffnen. Die App besitzt keine Apple-Developer-ID-Notarisierung. Gatekeeper kann daher warnen oder den Start verhindern. Die Systemsicherheit nicht global deaktivieren; Quelle und SHA-256 prüfen.
- Die fertig gepackten Anwendungen enthalten Python/Tk und den Go-HEX-Kern; keine Original-HEX oder separate Python-Installation erforderlich. Bei einem Start aus dem Quellcode wird Python 3 mit Tk benötigt (Ubuntu/Debian: `python3-tk`), sowie Go 1.23 zum Bauen des Kerns.

### Bedienung
Blankoliste → Custom Profil by Sakuja290 anwenden → bei Bedarf Plätze bearbeiten und übernehmen → HEX speichern → Port wählen → MSK 15 programmieren. Die Vorschau zeigt Konfigurationswerte, keine echten Empfangsmessungen. Bestehende HEX- und alte Entwurfsdateien lassen sich öffnen; unbekannte Gerätebytes werden bei importierten Listen erhalten. Eine komplett leere Liste kann nicht programmiert werden.

### Serielle Schnittstelle
57600 Baud, 8N1. Linux: `/dev/ttyS0`, `/dev/ttyUSB0`, `/dev/ttyACM0`, bevorzugt bei USB auch `/dev/serial/by-id/…`. macOS: `/dev/cu.usbserial-…` oder `/dev/cu.usbmodem…`. Bei fehlenden Rechten unter Debian/Ubuntu die Mitgliedschaft in `dialout` prüfen (`id`, `ls -l /dev/ttyUSB0`); ggf. `sudo usermod -aG dialout "$USER"` und neu anmelden. Nicht als root starten. Adaptertreiber können erforderlich sein. Es wird ein echter RS232-kompatibler Adapter und das passende MSK-15-Programmierkabel benötigt, kein TTL- oder Ethernet-Anschluss. Siehe [CABLE.md](../CABLE.md).

Vor dem Schreiben das ausgeschaltete Gerät anschließen und Anzeige „Programmierung“ kontrollieren. Port testen prüft nur das Öffnen des Ports. Kabel während des Schreibens nicht trennen. Nach 288/288 Bestätigungen abziehen, Gerät starten und Empfang prüfen. Sicherungen enthalten die Eingabe (falls vorhanden) und Ausgabedatei, kein Auslesen des Gerätespeichers. Physische Übertragung auf Linux/macOS noch nicht bestätigt; eine funktionierende Wiederherstellungsmöglichkeit bereithalten.

## English

### Installation
- Linux: extract `MSK15-linux-amd64.tar.gz` (Intel/AMD) or `MSK15-linux-arm64.tar.gz`. Launch `MSK15` inside the `MSK15` directory (`./MSK15`). Keep the entire folder. A graphical desktop and Ubuntu 22.04-compatible system libraries are needed; individual distributions have not been verified.
- macOS: extract the appropriate Intel (`macos-amd64`) or Apple Silicon (`macos-arm64`) ZIP. Move `MSK15.app` to Applications and open it. No Apple Developer ID notarization is provided; Gatekeeper may warn or block launch. Do not globally disable system security; verify the source and SHA-256.
- Packaged applications include Python/Tk and the Go HEX core. No original HEX or separate Python installation is needed. Running from source requires Python 3 with Tk (Ubuntu/Debian: `python3-tk`) and Go 1.23 to build the core.

### Workflow
Blank list → Apply Custom Profile by Sakuja290 → optionally edit and apply slots → Save HEX → select port → Program MSK 15. Preview shows configuration, not actual RF measurements. Existing HEX and old draft files can be opened; undocumented bytes in imported files are preserved. Completely empty lists cannot be programmed.

### Serial connection
57600 baud, 8N1. Linux: `/dev/ttyS0`, `/dev/ttyUSB0`, `/dev/ttyACM0`, or preferably `/dev/serial/by-id/…` for USB. macOS: `/dev/cu.usbserial-…` or `/dev/cu.usbmodem…`. On Debian/Ubuntu check `dialout` membership (`id`, `ls -l /dev/ttyUSB0`); if necessary, `sudo usermod -aG dialout "$USER"` and sign out/in. Do not run as root. Adapter drivers may be required. Use a proper RS232-compatible adapter and the matching MSK 15 programming cable, not TTL or Ethernet. See [CABLE.md](../CABLE.md).

Connect the powered-off instrument and verify its programming display before sending. Test port checks access only. Do not disconnect during transfer. After 288/288 acknowledgements, disconnect, restart and verify reception. Backups contain input (if available) and output files, not a memory readback. Physical Linux/macOS transfer remains unverified; keep a known recovery method.

## Build from source / Aus Quellcode starten

```sh
CGO_ENABLED=0 go build -o desktop/msk15-core .
cd desktop
python3 -m unittest -v test_desktop
python3 app.py
```

Linux GUI smoke test: `xvfb-run -a python3 smoke_gui.py`.

## Community reports / Community-Testberichte

[Hardware compatibility report / Hardware-Testbericht](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=hardware_test.md) · [Bug report / Fehlerbericht](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=bug_report.md)

Successful physical transfers are welcome, too. / Auch erfolgreiche praktische Übertragungen bitte melden.
