# Version 1.2.0 — Cross-platform desktop edition

> **Use at your own risk / Nutzung auf eigene Gefahr.** No warranty or liability to the extent permitted by law; mandatory statutory liability remains unaffected. / Keine Garantie, Gewährleistung oder Haftung, soweit gesetzlich zulässig; zwingende gesetzliche Haftung bleibt unberührt. [Full disclaimer / Vollständiger Haftungshinweis](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/blob/main/DISCLAIMER.md).

## English
- Windows x86/x64, Linux x64/ARM64, macOS Intel/Apple Silicon.
- Linux and macOS use a Tk desktop frontend and the existing Go HEX engine, without a browser or external manufacturer HEX.
- 32 slots, live preview, German/English, profile, HEX export, serial port selection, local safety copies and diagnostics.
- Linux GUI smoke test and simulated serial transfer, bad ACK and timeout tests passed locally. Physical serial programming on Linux and macOS remains unverified. Windows hardware testing applies to earlier versions with the same protocol.
- macOS bundles are not Developer ID signed/notarized; Windows binaries remain unsigned. Linux packages depend on compatible system libraries.
- See DESKTOP.md for installation and connection instructions. Existing Windows illustrated guides remain applicable to the Windows workflow.

## Deutsch
- Windows x86/x64, Linux x64/ARM64, macOS Intel/Apple Silicon.
- Linux und macOS mit Tk-Desktop-Oberfläche und bestehendem Go-HEX-Kern, ohne Browser oder externe Hersteller-HEX.
- 32 Plätze, Live-Vorschau, Deutsch/Englisch, Custom Profil, HEX-Export, Portauswahl, Sicherung und Diagnose.
- Linux-Oberfläche sowie simulierte Übertragung, falsche Bestätigung und Timeout lokal getestet. Physische Geräteprogrammierung unter Linux/macOS noch offen. Der Windows-Gerätetest betrifft frühere Versionen mit demselben Protokoll.
- macOS-App nicht mit Developer ID signiert/notarisiert, Windows-EXEs weiterhin unsigniert. Linux benötigt kompatible Systembibliotheken.
- Installation und Anschluss siehe DESKTOP.md. Die bebilderte Windows-Anleitung bleibt für Windows gültig.

## Community testing / Community-Tests

Physical Linux/macOS programming is not yet confirmed. Please report successful and failed tests with the [hardware compatibility template](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=hardware_test.md). / Praktische Linux-/macOS-Gerätetests sind noch nicht bestätigt. Bitte erfolgreiche und fehlgeschlagene Tests mit der verlinkten Vorlage melden.
