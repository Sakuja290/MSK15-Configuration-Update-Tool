# MSK 15 protocol / Protokoll

Experimental interoperability notes inferred from static analysis of a privately supplied legacy loader and local reference HEX lists. No manufacturer program code or reference images are included. / Experimentelle Interoperabilitätsnotizen aus statischer Analyse eines privat bereitgestellten Ladeprogramms und lokaler Referenzlisten. Keine Herstellerprogramme oder Referenzdateien enthalten.

## File / Datei

- 288 ASCII records / ASCII-Datensätze, 24 characters each, CRLF on disk.
- First 32 records / Erste 32 Datensätze: 4 hexadecimal address characters (`D800` through `D8F8`), 16 hex data characters, 2 spaces, 2 hex checksum characters.
- Remaining 256 records / Weitere 256 Datensätze: `W` + 5 hex address characters + 16 hex data characters + 2 hex checksum characters. 32 logical slots, 8 records per slot.
- Checksum / Prüfsumme: XOR of the first 22 ASCII bytes, subtract from 256 modulo 256, format as two uppercase hex characters.
- List label / Listenname: first 16 decoded data bytes (two header records). Printable ASCII, space padded.
- Slot fields / Speicherplatzfelder: 16-byte name; symbol rate encoding at 25–28; FEC byte at 34; big-endian RF frequency at 36–37; big-endian LO frequency at 38–39; observed band/polarization code at 42. Unknown bytes preserved.
- Supported symbol rate encodings are a conservative observed set, not a general formula. / Symbolratenkodierung nur für beobachtete Werte; keine allgemeine Formel behauptet.

## Serial write / Serielle Übertragung

- Correct original-compatible programming cable required. / Passendes Programmierkabel erforderlich.
- 57600 baud, 8 data bits, no parity, 1 stop bit; existing driver flow/control-line flags largely preserved, as in the original loader. / 57600 Baud, 8N1, vorhandene Treiber-Handshake-/Steuerleitungsflags weitgehend beibehalten.
- Send one frame: `0x02` (STX), the 24-character record without CRLF, `0x03` (ETX), total 26 bytes.
- The loader expects a 26-byte response with first byte `0x06` (ACK) and equality of bytes at zero-based indices 2 through 22 inclusive with the outgoing frame. Our implementation requires the full response and those exact checks. The response trailer is not independently understood and is not guessed.
- Wait for a valid response before sending the next frame. Stop at first timeout, malformed response or short write; no automatic retry and no claim of success on partial transfer.
- No readback command or end-to-end memory verification has been established. / Kein Auslesebefehl und keine unabhängige Verifikation des Gerätespeichers ermittelt.
- Mocked tests alone do not prove physical operation. Beta.4 was successfully tested on one physical MSK 15 on 2026-12-08; no change to the protocol in beta.5. / Simulierte Tests allein ersetzen keinen Gerätetest. Beta.4 wurde am 08.12.2026 an einem MSK 15 erfolgreich erprobt; das Protokoll bleibt in Beta.5 unverändert. See [CABLE.md](CABLE.md).

## Standalone generator / Eigenständiger Generator

Version 1.1.0 builds the 288 records from user/editor data, erased-byte fill, observed header values and a small set of observed record constants (including two variants at byte 23). No original HEX is embedded or read during generation. The original meaning of all constants has not been established. A regression test compares the SHA-256 of the generated catalog with the exact independently generated test file that the developer programmed successfully on 2026-12-08; optional private fixture tests compare the full original-based and generated images. Arbitrary custom combinations and the new UI are not fully hardware-tested.

Version 1.1.0 erzeugt die 288 Datensätze aus den Eingabefeldern, Füllbytes und beobachteten Header-/Datensatzkonstanten (einschließlich zweier Varianten an Byte 23). Keine Original-HEX wird eingebettet oder eingelesen. Die Bedeutung aller Konstanten ist nicht abschließend geklärt. Der Regressionstest prüft den SHA-256 der am 08.12.2026 erfolgreich am Gerät getesteten Generator-Datei; ein optionaler privater Referenztest vergleicht die vollständigen Bilder. Eigene Kombinationen und die neue Oberfläche sind noch nicht vollständig am Gerät erprobt.
