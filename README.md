# MSK 15 Configuration & Update Tool

**Developed by Sakuja290** · Windows native utility · v1.0.1

[Deutsch](README.de.md) | [Changelog](CHANGELOG.md) | [Protocol notes](PROTOCOL.md)

Independent, unofficial configuration utility for the legacy Kathrein MSK 15 DVB-S satellite meter. It edits **transponder lists**, not the device firmware. This project is not affiliated with Kathrein.

## Start without a HEX file

1. Select **Blank list** to open 32 empty slots, directly in the application.
2. **Apply Custom Profile by Sakuja290…** loads the included catalog after confirmation, replacing draft slots.
3. Edit names, frequencies, bands, symbol rates and FEC with a live preview.
4. **Save…** stores a `.msk15draft` without manufacturer data. Reopen it with **Open file…**.
5. **HEX basis…** merges populated draft slots into a recognized Germany 4C, Astra T2 or previous RC1 file. Empty draft slots preserve the basis entries. If a target is empty in the basis, leave that slot empty in the draft, merge, then explicitly initialize it from a known template in HEX mode; a draft cannot be transferred directly.

Drafts are not device HEX files. Programming stays disabled until a compatible basis is selected.

[Illustrated quickstart (beta 6, older button names)](docs/MSK15_Quickstart_EN.docx) · [Downloads](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/releases)

## Features

- Native Windows executable (Go + Win32); no browser, .NET runtime, Python, or legacy SatMeter.exe required.
- Switch the UI between German and English without restarting.
- Open and save the proprietary 288-record MSK 15 HEX format; validate address sequence and every checksum.
- Edit the 16-character ASCII list label, preview the startup screen, or select the sole preset `GER4C+ SAKUJA290`.
- View all 32 slots; edit existing, understood transponders (display name, frequency, polarization/band, supported symbol rate and FEC). Preserve unknown bytes. Unknown occupied slots are read-only. Empty slots may be initialized from an explicitly selected supported template; clearing or cloning is experimental. Live configuration preview, validation, draft reset and profile-difference preview are available.
- Detect COM1–COM256, program through the original programming cable at 57600 baud, 8N1; show acknowledged record count; stop on invalid or incomplete response.
- Automatically save local copies of the input and outgoing HEX before serial transfer, under the Windows user configuration directory (`Sakuja290/MSK15/Backups`). This is **not** a device readback.

- Resizable/maximizable window (maximize button or F11 to toggle maximize/restore), bold primary actions, Unicode LCD-style preview.

## Illustrated quickstart

[English (DOCX)](docs/MSK15_Quickstart_EN.docx) · [Deutsch (DOCX)](docs/MSK15_Quickstart_DE.docx). Screenshots show beta.6; the profile button is now called **Apply Custom Profile by Sakuja290…**.

## Cable and connection

See [RS-232 cable documentation](CABLE.md) for standard PC pin numbering and the limits of the verified MSK 15 wiring.

## First use

1. Keep a known-good original HEX file and a working recovery method. The tool does not include manufacturer files.
2. Start the EXE, open your known-good HEX, select a label and save a new HEX. For the first direct transfer, change **only the list label**, keeping known-good transponders intact.
3. Switch off the MSK 15, connect the correct programming cable; verify that its display reads `Programmierung` (programming). Do not use a raw TTL cable unless its electrical compatibility is established.
4. Close any other program using the COM port, refresh ports, choose the correct port, and select **Program MSK 15**. Confirm the programming warning. Do not disconnect while transferring.
5. After 288/288 responses are acknowledged, disconnect the cable and verify boot, the new label, and reception on all four Astra planes. An acknowledged transfer is not proof of persistent storage or RF operation.
6. If the transfer fails, stop and retain the known-good file; restore using the established programming method if possible. Recovery is not guaranteed. Keep the known-good legacy loader privately as a recovery fallback.

## Testing and limitations

- The original Germany 3 V, Germany 4C, and hardware-tested Germany 5A T2 HEX files were used locally for byte-exact round-trip tests. They are **not distributed** with this repository.
- Automated tests cover checksums, address validation, label changes, and simulated serial acknowledgements, including negative ACK, mismatched echo, short reply and short write.
- On 2026-12-08, beta.4 was tested on Windows 10 21H2 using a physical COM port: 288/288 records acknowledged, normal device restart, custom label, all slots navigable, and reception on all four Astra 19.2°E planes. Beta.6 was tested on Windows 10 21H2 with profile application and 288/288 acknowledged records. Version 1.0.0 is the first regular public release. The draft workflow is covered by automated tests; its Windows UI and device transfer after merging still require practical acceptance testing.
- No firmware update, DVB-S2 support, device memory readback, online transponder service, or arbitrary symbol-rate encoding. UI commands and application messages are bilingual; some Windows/driver diagnostics may appear in the system language.
- There is no digital code-signing certificate. Windows SmartScreen may warn about the unsigned executable.

## Build and test

Requires Go 1.23 or newer. No third-party Go libraries.

```powershell
go test ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o MSK15.exe .
```

Cross-compile on Linux/macOS:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-H windowsgui -s -w' -o MSK15.exe .
```

Optional reference-file tests: place your own `Germany 3 V.hex`, `Germany4C.Hex` and `Germany5A_Astra_TEST2.Hex` in a directory and set `MSK15_FIXTURE_DIR` to that directory before running `go test -v ./...`. Synthetic tests run without any private files. GitHub Actions builds x64 and x86 EXEs from source and attaches them as workflow artifacts.

## Source and distribution

The source implements the observed file structure and serial behavior independently. No Kathrein executables, firmware, PDFs, or proprietary HEX images are bundled. Do not commit these files without permission. See `LICENSE` for the proposed MIT license for the independently written code.

## Multisatellite catalog

See `transponders.csv` for the December 2026 review: 4 hardware-tested Astra slots, 18 additional database-listed or candidate slots, 7 unverified legacy slots (`-O`), and 3 empty slots. The catalog is only applied to known reference bodies or known previous RC1 outputs. Reapplying the current profile is a no-op; older RC1 naming variants are migrated to `-O` without changing RF parameters. Unknown custom bodies are protected. The catalog does not guarantee local reception or longevity. The published sources may lag actual changes. The suffix `-O` marks legacy parameters that could not be reliably verified, not necessarily an inactive transponder; satellite names, orbital position and actual band are retained. Apply the profile to a supported original input to generate an updated HEX locally. The device display name is limited to 16 printable ASCII characters; orbital position is part of that name, not a separate hardware field.

## Saving files

Save in draft mode now asks whether to export a programmable HEX (requires a recognized basis) or save an editable `.msk15draft`. Compound extensions such as `.hex.msk15draft` are rejected. Standalone hardware HEX generation is not included yet.
