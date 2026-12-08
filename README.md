# MSK 15 Configuration & Update Tool

**Developed by Sakuja290** · Windows / Linux / macOS · v1.2.0

[Deutsch](README.de.md) | [Changelog](CHANGELOG.md) | [Protocol notes](PROTOCOL.md)

Independent, unofficial configuration utility for the legacy Kathrein MSK 15 DVB-S satellite meter. It edits **transponder lists**, not the device firmware. This project is not affiliated with Kathrein.

> [!WARNING]
> **Use at your own risk.** The software is provided free of charge, as is, without warranties or guarantees to the extent permitted by law. Use, especially programming the meter and building or modifying programming cables, is at your own risk. Sakuja290 and contributors disclaim liability for direct and indirect damages, including device damage, data loss, incorrect configurations, loss of reception and consequential damages, to the extent permitted by law. Liability for intentional misconduct, gross negligence, culpably caused death or personal injury, and any other mandatory statutory liability remains unaffected. Before programming, users are responsible for checking hardware and cable compatibility, configuration and a suitable recovery method. Successful recovery or error-free operation is not guaranteed. See [Disclaimer](DISCLAIMER.md).

## Start without a HEX file

1. Select **Blank list** to open 32 empty slots, directly in the application.
2. **Apply Custom Profile by Sakuja290…** loads the included catalog after confirmation.
3. Edit names, frequencies, bands, supported symbol rates and FEC with a live preview. Select **Apply** for each edit.
4. **Save…** generates a real `.hex` locally. No original file or portal registration is required. Existing `.msk15draft` files can still be opened and exported as HEX. Compound extensions are rejected.
5. Select the COM port and **Program MSK 15…**. The app generates the device image before transfer. At least one transponder must be present. Empty lists may be saved but not programmed from this app.

**HEX basis…** is optional: merge populated editor slots into a recognized legacy file while retaining its unknown bytes. Generated files reopen in the flexible editor only if regeneration is byte-identical; other compatible HEX files retain their original bytes.

[Illustrated Windows quickstart (v1.1.0)](docs/MSK15_Quickstart_EN.docx) · [Downloads](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/releases)

## Features

- Native Windows executable (Go + Win32); no browser, .NET runtime, Python, or legacy SatMeter.exe required.
- Switch the UI between German and English without restarting.
- Open and save the proprietary 288-record MSK 15 HEX format; validate address sequence and every checksum.
- Edit the 16-character ASCII list label, preview the startup screen, or select the sole preset `GER4C+ SAKUJA290`.
- View all 32 slots; edit existing, understood transponders (display name, frequency, polarization/band, supported symbol rate and FEC). Preserve unknown bytes. Unknown occupied slots are read-only. Empty slots may be initialized from an explicitly selected supported template; clearing or cloning is experimental. Live configuration preview, validation, draft reset and profile-difference preview are available.
- Detect COM1–COM256, program through the original programming cable at 57600 baud, 8N1; show acknowledged record count; stop on invalid or incomplete response.
- Automatically save local copies of the outgoing HEX and the input HEX when present before serial transfer, under the Windows user configuration directory (`Sakuja290/MSK15/Backups`). This is **not** a device readback.

- Resizable/maximizable window (maximize button or F11 to toggle maximize/restore), bold primary actions, Unicode LCD-style preview.

## Cable and connection

See [RS-232 cable documentation](CABLE.md) for standard PC pin numbering and the limits of the verified MSK 15 wiring.

## First use

1. Keep a known-good HEX and recovery method if available. The tool does not include original manufacturer files.
2. Start the EXE, create a blank list and apply the Custom Profile. Save a HEX and review the parameters before programming. You can also import your own known-good HEX.
3. Switch off the MSK 15, connect the correct programming cable; verify that its display reads `Programmierung` (programming). Do not use a raw TTL cable unless its electrical compatibility is established.
4. Close any other program using the COM port, refresh ports, choose the correct port, and select **Program MSK 15**. Confirm the programming warning. Do not disconnect while transferring.
5. After 288/288 responses are acknowledged, disconnect the cable and verify boot, the new label, and reception on all four Astra planes. An acknowledged transfer is not proof of persistent storage or RF operation.
6. If the transfer fails, stop and retain the known-good file; restore using the established programming method if possible. Recovery is not guaranteed. Keep the known-good legacy loader privately as a recovery fallback.

## Testing and limitations

- The original Germany 3 V, Germany 4C, and hardware-tested Germany 5A T2 HEX files were used locally for byte-exact round-trip tests. They are **not distributed** with this repository.
- Automated tests cover checksums, address validation, label changes, and simulated serial acknowledgements, including negative ACK, mismatched echo, short reply and short write.
- On 2026-12-08, beta.4 was tested on Windows 10 21H2 using a physical COM port: 288/288 records acknowledged, normal device restart, custom label, all slots navigable, and reception on all four Astra 19.2°E planes. Beta.6 was tested on Windows 10 21H2 with profile application and 288/288 acknowledged records. The independently generated profile was successfully programmed and reception checked by the developer on 2026-12-08. Version 1.1.0 regenerates that exact test image; the integrated Windows UI and arbitrary custom combinations still require practical acceptance testing.
- No firmware update, DVB-S2 support, device memory readback, online transponder service, or arbitrary symbol-rate encoding. UI commands and application messages are bilingual; some Windows/driver diagnostics may appear in the system language.
- There is no digital code-signing certificate. Windows SmartScreen may warn about the unsigned executable.

## Build and test (Windows)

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

The source implements the observed file structure and serial behavior independently. No Kathrein executables, firmware, PDFs, or original HEX images are bundled. The generator uses limited observed functional interoperability constants; their exact semantics are not fully established. See PROTOCOL.md. No legal clearance by Kathrein is claimed. Do not commit these files without permission. See `LICENSE` for the proposed MIT license for the independently written code.

## Multisatellite catalog

See `transponders.csv` for the December 2026 review: 4 hardware-tested Astra slots, 18 additional database-listed or candidate slots, 7 unverified legacy slots (`-O`), and 3 empty slots. The catalog can be applied directly to a generated list or to known reference bodies and previous RC1 outputs. Reapplying the current profile is a no-op; older RC1 naming variants are migrated to `-O` without changing RF parameters. Unknown custom bodies are protected. The catalog does not guarantee local reception or longevity. The published sources may lag actual changes. The suffix `-O` marks legacy parameters that could not be reliably verified, not necessarily an inactive transponder; satellite names, orbital position and actual band are retained. Generate the profile locally without an original input, or update a supported original input. The device display name is limited to 16 printable ASCII characters; orbital position is part of that name, not a separate hardware field.

## Linux and macOS

Version 1.2.0 adds a standalone Tk desktop frontend with the same Go HEX core. Linux x64/ARM64 and macOS Intel/Apple Silicon are build targets. Linux GUI and pseudoterminal serial tests passed locally; physical MSK 15 transfers on Linux/macOS remain unverified. The macOS application is not notarized. See [installation and serial ports](docs/DESKTOP.md). The illustrated Windows guides still cover the tested Windows workflow.

## Community hardware testing

Windows has been tested on a physical MSK 15. Linux and macOS are available for community validation; physical serial programming on these platforms is not yet confirmed. Please report successful tests as well as problems using the [hardware compatibility report](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=hardware_test.md) or [bug report](https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/issues/new?template=bug_report.md). Include OS/version, architecture, adapter chipset, port, acknowledged records, restart and reception results. Redact personal data from logs and screenshots. Keep a known recovery method before programming.
