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

**EN:** The working programming cable reported in the beta.4 test has three conductors, visually counted as positions 3, 4 and 5 from the left. Connector orientation and end-to-end pin mapping have not been established. This observation is NOT a wiring diagram. Before building a replacement, verify each conductor end-to-end on a disconnected original cable with a continuity tester, identify connector view and molded pin numbers, and confirm whether there are active components. Do not connect a generic Ethernet, TTL or console cable or assume that visual positions 3/4/5 equal DE-9 pin numbers. Use a known compatible RS-232 programming cable.

**DE:** Das beim Beta.4-Test funktionierende Programmierkabel hat laut Anwender drei Adern, optisch von links als Positionen 3, 4 und 5 gezählt. Steckeransicht und Zuordnung zwischen beiden Kabelenden sind noch nicht verifiziert. Diese Beobachtung ist KEIN Verdrahtungsplan. Vor dem Nachbau jede Ader am beidseitig abgesteckten Originalkabel per Durchgangsprüfung zuordnen, Steckeransicht und eingeprägte Pinnummern dokumentieren sowie mögliche aktive Bauteile prüfen. Kein beliebiges Ethernet-, TTL- oder Konsolenkabel anschließen. Optische Positionen 3/4/5 sind nicht automatisch DE-9-Pins 3/4/5. Ein bekannt kompatibles RS-232-Programmierkabel verwenden.

## Configuration / Konfiguration

57600 baud, 8N1. The application preserves the existing driver control-line settings. Three-wire operation is confirmed with the tested cable and physical COM port; USB adapters have not been tested. / 57600 Baud, 8N1. Vorhandene Steuerleitungseinstellungen des Treibers bleiben erhalten. Dreiadriger Betrieb mit dem erprobten Kabel und physischem COM-Port bestätigt; USB-Adapter noch nicht geprüft.

Sources / Quellen:
- [Kathrein MSK 15 manual (serial connection, not a full pin mapping)](https://www.manualslib.de/manual/49569/Kathrein-Msk-15.html)
- [Standard PC DE-9 RS-232 signals](https://allpinouts.org/pinouts/connectors/serial/rs-232-pc-serial-de-9/)
- Hardware test report, 2026-12-08 (Windows 10 21H2).
