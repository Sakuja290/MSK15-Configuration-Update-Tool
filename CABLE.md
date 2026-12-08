# Programming cable / Programmierkabel

## PC side / PC-Seite: RS-232 DE-9 (DTE)

Standard pin numbers, not a visual count of the wires. / Genormte Pinnummern, nicht die optische Zählung der Adern.

View of a **male PC connector mating face**, wide row on top (the female mating face is mirrored):

```text
    _______________________
   \  1   2   3   4   5  /
    \   6   7   8   9   /
     -------------------
```

| Pin | Signal | Direction (PC) / Richtung (PC) |
|---|---|---|
| 2 | RXD | Input / Eingang |
| 3 | TXD | Output / Ausgang |
| 5 | GND | Signal ground / Signalmasse |

## MSK 15 side / Geräteseite

Tested cable / Erprobtes Kabel: modified Cisco 72-3383-01. The DE-9 end remains unchanged. / Umgebautes Cisco 72-3383-01, DE-9-Seite unverändert.

| PC DE-9 | Original Cisco RJ45 | Wire / Ader | Modified RJ45 / Umbau | PC signal |
|---|---|---|---|---|
| 5 | 4 | Orange | 3 | GND |
| 3 | 6 | Green / Grün | 4 | TXD |
| 2 | 3 | Red / Rot | 5 | RXD |

RJ45 contacts counted from left to right with contacts facing the viewer and latch behind, as shown in the illustrated guide. The mapping is derived from the Cisco pinout and the photographed, working modification; not individually continuity-tested. Cisco notes that wire colors can vary. Verify the original pin numbers and check the mapping before connecting a replacement. Never connect to Ethernet or use a TTL adapter. / RJ45-Kontakte von links nach rechts, Kontaktseite zum Betrachter, Rastnase hinten. Die Zuordnung folgt der Cisco-Belegung und dem fotografierten, funktionierenden Umbau; keine einzelne Durchgangsmessung. Aderfarben können laut Cisco variieren. Vor Anschluss eines Nachbaus die ursprünglichen Pinnummern und die Zuordnung prüfen. Nicht mit Ethernet oder TTL verbinden.

[Illustrated guide DE](docs/MSK15_Quickstart_DE.docx) · [Illustrated guide EN](docs/MSK15_Quickstart_EN.docx)

## Configuration / Konfiguration

57600 baud, 8N1. The application preserves the existing driver control-line settings. Three-wire operation is confirmed with the tested cable and physical COM port; USB adapters have not been tested. / 57600 Baud, 8N1. Vorhandene Steuerleitungseinstellungen des Treibers bleiben erhalten. Dreiadriger Betrieb mit dem erprobten Kabel und physischem COM-Port bestätigt; USB-Adapter noch nicht geprüft.

Sources / Quellen:
- [Kathrein MSK 15 manual (serial connection, not a full pin mapping)](https://www.manualslib.de/manual/49569/Kathrein-Msk-15.html)
- [Standard PC DE-9 RS-232 signals](https://allpinouts.org/pinouts/connectors/serial/rs-232-pc-serial-de-9/)
- Hardware test report, 2026-12-08 (Windows 10 21H2).

- [Cisco document 212061: wire colors, cable 72-3383-01](https://www.cisco.com/c/en/us/support/docs/collaboration-endpoints/unified-ip-phone-7900-series/212061-How-To-Make-A-Cisco-IP-Phone-Console-Cab.html)
- [Cisco console cable pinouts](https://www.cisco.com/en/US/docs/cable/cmts/ubr10012/installation/guide/u10k_cbl.html)
