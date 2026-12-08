# MSK 15 Configuration & Update Tool

**Developed by Sakuja290** · Windows native utility · v0.3.0-beta.7

[Deutsch](README.de.md) | [Changelog](CHANGELOG.md) | [Protocol notes](PROTOCOL.md)

Independent, unofficial configuration utility for the legacy Kathrein MSK 15 DVB-S satellite meter. It edits **transponder lists**, not the device firmware. This project is not affiliated with Kathrein.

## Features

- Native Windows executable (Go + Win32); no browser, .NET runtime, Python, or legacy SatMeter.exe required.
- Switch the UI between German and English without restarting.
- Open and save the proprietary 288-record MSK 15 HEX format; validate address sequence and every checksum.
- Edit the 16-character ASCII list label, preview the startup screen, or select the sole preset `GER4C+ SAKUJA290`.
- View all 32 slots; edit existing, understood transponders (display name, frequency, polarization/band, supported symbol rate and FEC). Preserve unknown bytes. Unknown occupied slots are read-only. Empty slots may be initialized from an explicitly selected supported template; clearing or cloning is experimental. Live configuration preview, validation, draft reset and profile-difference preview are available.
- Detect COM1–COM256, program through the original programming cable at 57600 baud, 8N1; show acknowledged record count; stop on invalid or incomplete response.
- Automatically save local copies of the input and outgoing HEX before serial transfer, under the Windows user configuration directory (`Sakuja290/MSK15/Backups`). This is **not** a device readback.

- Resizable/maximizable window (maximize button or F11 to toggle maximize/restore), bold primary actions, Unicode LCD-style preview.

## Try the editor without a manufacturer file

Click **New blank list** or open [Blanko.msk15draft](examples/Blanko.msk15draft), then click **Apply Custom Profile by Sakuja290…**. This fills the 29 catalog slots; three remain empty. Edit the parameters and save a `.msk15draft` file. Applying the profile again replaces changed draft slots after confirmation. The draft is an independent JSON document, not a hardware HEX. Programming is disabled and the original loader cannot import it. To program a device, open a supported original HEX and apply the custom profile locally instead. Unknown control bytes must not be invented.

[Illustrated quick start (beta.6 screenshots)](docs/MSK15_Quickstart_EN.docx) · [German guide](docs/MSK15_Quickstart_DE.docx). In beta.7, the former RC1 button is named **Apply Custom Profile by Sakuja290…**.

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
- On 2026-12-08, beta.4 was tested on Windows 10 21H2 using a physical COM port: 288/288 records acknowledged, normal device restart, custom label, all slots navigable, and reception on all four Astra 19.2°E planes. Beta.6 was also tested on Windows 10 21H2: maximized window, original HEX import, profile application, list label, COM selection and 288/288 acknowledgements. Beta.7 draft mode and renamed controls have automated tests but have not yet been tested on physical Windows hardware. **Public prerelease, not a stable release.**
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

See `transponders.csv` for the December 2026 review: 4 hardware-tested Astra slots, 18 additional database-listed or candidate slots, 7 unverified legacy slots (`-O`), and 3 empty slots. For hardware HEX files, the catalog is only applied to known reference bodies or known previous RC1 outputs. Drafts are handled separately. Reapplying the current profile is a no-op; older RC1 naming variants are migrated to `-O` without changing RF parameters. Unknown custom bodies are protected. The catalog does not guarantee local reception or longevity. The published sources may lag actual changes. The suffix `-O` marks legacy parameters that could not be reliably verified, not necessarily an inactive transponder; satellite names, orbital position and actual band are retained. Apply the profile to a supported original input to generate an updated HEX locally. The device display name is limited to 16 printable ASCII characters; orbital position is part of that name, not a separate hardware field.
