//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var dlg = syscall.NewLazyDLL("comdlg32.dll")

func api(d *syscall.LazyDLL, n string, args ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(args...)
	return r
}
func u(n string, args ...uintptr) uintptr { return api(user, n, args...) }

// Keep UTF-16 buffers alive across indirect Win32 calls. Only the UI thread uses w.
var textKeep [128]*uint16
var textIndex int

func w(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	textKeep[textIndex] = p
	textIndex = (textIndex + 1) % len(textKeep)
	return uintptr(unsafe.Pointer(p))
}
func msg(h uintptr, m uint32, wp, lp uintptr) uintptr {
	return u("SendMessageW", h, uintptr(m), wp, lp)
}
func set(h uintptr, s string) { u("SetWindowTextW", h, w(s)) }
func get(h uintptr) string {
	n := u("GetWindowTextLengthW", h)
	if n > 4096 {
		n = 4096
	}
	b := make([]uint16, n+1)
	u("GetWindowTextW", h, uintptr(unsafe.Pointer(&b[0])), n+1)
	runtime.KeepAlive(b)
	return syscall.UTF16ToString(b)
}
func enabled(h uintptr, b bool) {
	var x uintptr
	if b {
		x = 1
	}
	u("EnableWindow", h, x)
}
func add(h uintptr, s string)    { msg(h, 0x180, 0, w(s)) }
func choice(h uintptr, s string) { msg(h, 0x14A, ^uintptr(0), w(s)) }
func comboSelect(h uintptr, s string) {
	if s != "" {
		msg(h, 0x14D, ^uintptr(0), w(s))
	}
}
func tr(en, de string) string {
	if german {
		return de
	}
	return en
}

const (
	idLang     = 100
	idOpen     = 101
	idSave     = 102
	idList     = 103
	idPreset1  = 104
	idApply    = 106
	idRefresh  = 107
	idSend     = 108
	idPort     = 109
	idLabel    = 110
	idName     = 111
	idBand     = 112
	idFreq     = 113
	idRate     = 114
	idFec      = 115
	idTest     = 116
	idLogs     = 117
	idProfile  = 118
	idInfo     = 119
	idReleases = 120
	idTemplate = 121
	idClone    = 122
	idClear    = 123
	idReset    = 124
	idBlank    = 125
	idBase     = 126
)

var mainH, instance uintptr
var controls = map[int]uintptr{}
var labelControls []struct {
	h      uintptr
	en, de string
}
var german = true
var savedSettings settings
var source Image
var draftMode bool
var draft Draft
var originalRaw []byte
var snapshotPath string
var charCount uintptr
var loaded, busy bool
var active = -1
var sourcePath string
var status, preview, bar uintptr
var currentDone int
var resultMu sync.Mutex
var transferErr error
var font, boldFont, previewFont uintptr

type childLayout struct {
	h                   uintptr
	x, y, width, height int
	id                  int
	class               string
}

var layout []childLayout

// Keep controls readable at their designed size and allocate extra room to the list and previews.
func resizeUI(width, height int) {
	dx, dy := width-970, height-710
	if dx < 0 {
		dx = 0
	}
	if dy < 0 {
		dy = 0
	}
	for _, c := range layout {
		x, y, w, h := c.x, c.y, c.width, c.height
		if c.x >= 686 {
			x += dx
		} else if c.id == idList || c.h == slotPreview || c.h == status || c.h == bar || c.h == portPreview || (c.x == 16 && c.width >= 638) {
			w += dx
		}
		if c.y >= 544 || (c.x == 16 && c.y >= 421) {
			y += dy
		}
		if c.id == idList {
			h += dy
		}
		u("MoveWindow", c.h, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
	}
}

func makeFont(face string, height, weight int) uintptr {
	return api(gdi, "CreateFontW", uintptr(int32(-height)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, w(face))
}

var slotPreview, portPreview, lcdBrush uintptr
var updating bool

func control(class, text string, x, y, ww, hh int, style uintptr, id int) uintptr {
	h := u("CreateWindowExW", 0, w(class), w(text), 0x50000000|style, uintptr(x), uintptr(y), uintptr(ww), uintptr(hh), mainH, uintptr(id), instance, 0)
	msg(h, 0x30, font, 1)
	layout = append(layout, childLayout{h, x, y, ww, hh, id, class})
	if id != 0 {
		controls[id] = h
	}
	return h
}
func label(en, de string, x, y, ww, hh int) {
	h := control("STATIC", tr(en, de), x, y, ww, hh, 0, 0)
	labelControls = append(labelControls, struct {
		h      uintptr
		en, de string
	}{h, en, de})
}
func btn(id int, en, de string, x, y, ww int) {
	style := uintptr(0x10000)
	if id == idSend {
		style |= 1
	} // default-button border
	h := control("BUTTON", tr(en, de), x, y, ww, 30, style, id)
	switch id {
	case idOpen, idSave, idProfile, idApply, idSend, idBlank, idBase:
		if boldFont != 0 {
			msg(h, 0x30, boldFont, 1)
		}
	}
	labelControls = append(labelControls, struct {
		h      uintptr
		en, de string
	}{h, en, de})
}
func combo(id, x, y, ww int, items []string) {
	h := control("COMBOBOX", "", x, y, ww, 220, 0x10000|0x200000|3, id)
	for _, v := range items {
		choice(h, v)
	}
}
func edit(id, x, y, ww int) { control("EDIT", "", x, y, ww, 27, 0x10000|0x800000|0x80, id) }
func statusText(s string)   { set(status, s) }
func alert(s string)        { u("MessageBoxW", mainH, w(s), w("MSK 15 Configuration & Update Tool"), 0x30) }
func confirm(s string) bool {
	return u("MessageBoxW", mainH, w(s), w("MSK 15 Configuration & Update Tool"), 0x34|0x100) == 6
}
func note(en, de string, e error) {
	s := tr(en, de)
	if e != nil {
		detail := e.Error()
		if german {
			detail = strings.NewReplacer("expected 288 records, got", "288 Datensätze erwartet, erhalten:", "invalid record", "ungültiger Datensatz", " / checksum", " / Prüfsumme", "invalid header record", "ungültiger Header-Datensatz", "invalid hex record", "ungültiger HEX-Datensatz", "name: 1–16 printable ASCII characters", "Name: 1–16 druckbare ASCII-Zeichen", "invalid name, frequency/band, symbol rate or FEC", "ungültiger Name, Frequenz/Empfangsebene, Symbolrate oder FEC", "record ", "Datensatz ", "write failed", "Schreiben fehlgeschlagen", "unexpected response", "unerwartete Antwort", "response:", "Antwort:", "unexpected EOF", "Antwort unvollständig", "slot locked", "Speicherplatz gesperrt").Replace(detail)
		}
		s += "\r\n" + detail
	}
	statusText(s)
	alert(s)
}
func refreshPorts() {
	prev := get(controls[idPort])
	if prev == "" {
		prev = savedSettings.Port
	}
	msg(controls[idPort], 0x14B, 0, 0)
	for _, p := range ports() {
		choice(controls[idPort], p)
	}
	if prev != "" {
		comboSelect(controls[idPort], prev)
	}
	if get(controls[idPort]) == "" {
		msg(controls[idPort], 0x14E, 0, 0)
	}
}
func updatePreview() {
	if charCount == 0 || preview == 0 {
		return
	}
	s := get(controls[idLabel])
	set(charCount, fmt.Sprintf("%d / 16 %s", len(s), tr("characters", "Zeichen")))
	set(preview, fmt.Sprintf("Kathrein MSK15\r\n(c)2003 VMSK1501\r\n%s\r\n%s", s, tr("Battery      --%", "Batterie     --%")))
}
func updateSlotPreview() {
	if updating || slotPreview == 0 || !loaded || active < 0 {
		return
	}
	t := uiTP(active)
	if t.Empty && !draftMode {
		detail := tr("Select a template and clone to edit.", "Vorlage auswählen und kopieren.")
		template := get(controls[idTemplate])
		if len(template) >= 2 {
			if i, e := strconv.Atoi(template[:2]); e == nil && i >= 1 && i <= 32 {
				v := uiTP(i - 1)
				detail = fmt.Sprintf("%s: %s\r\n%s MHz %s | SR %s | FEC %s", tr("Template", "Vorlage"), v.Name, v.Freq, v.Band, v.Rate, v.FEC)
			}
		}
		set(slotPreview, fmt.Sprintf("%02d | %s\r\n%s", active+1, tr("Empty slot", "Freier Speicherplatz"), detail))
		return
	}
	if t.Locked {
		set(slotPreview, fmt.Sprintf("%02d | %s\r\n%s", active+1, t.Name, tr("Unsupported record; preserved.", "Unbekannter Datensatz; bleibt erhalten.")))
		return
	}
	v := formTP()
	var err error
	if draftMode {
		if v != (TP{}) {
			err = validateDraftTP(v)
		}
	} else {
		a := source
		err = a.edit(active, v)
	}
	state := tr("Valid configuration (not an RF test)", "Gültige Konfiguration (kein Empfangstest)")
	if err != nil {
		state = tr("INVALID: check name, frequency/band, SR and FEC", "UNGÜLTIG: Name, Frequenz/Ebene, SR und FEC prüfen")
	} else if v != t {
		state = tr("Valid • pending edit", "Gültig • Änderung noch nicht übernommen")
	}
	ifText := "--"
	if err == nil && v != (TP{}) {
		n, _ := strconv.Atoi(v.Freq)
		ifText = strconv.Itoa(n - bands[v.Band].lo)
	}
	if draftMode {
		state += tr(" | draft only", " | nur Entwurf")
		if v == (TP{}) {
			set(slotPreview, fmt.Sprintf("%02d | %s", active+1, tr("Empty draft slot – enter parameters", "Freier Entwurfsplatz – Parameter eingeben")))
			return
		}
	}
	set(slotPreview, fmt.Sprintf("%02d | %s\r\n%s MHz  %s  DVB-S/QPSK\r\nSR %s kSym/s  FEC %s  IF %s MHz\r\n%s", active+1, v.Name, v.Freq, v.Band, v.Rate, v.FEC, ifText, state))
}
func updatePortPreview() {
	if portPreview != 0 {
		if draftMode {
			set(portPreview, tr("Draft only – HEX basis required", "Nur Entwurf – HEX-Basis erforderlich"))
			return
		}
		set(portPreview, get(controls[idPort])+" | 57600 / 8N1 | "+tr("not connected", "nicht verbunden"))
	}
}
func fillTemplates() {
	h := controls[idTemplate]
	msg(h, 0x14B, 0, 0)
	if loaded {
		for i := 0; i < 32; i++ {
			t := uiTP(i)
			if !t.Locked {
				choice(h, fmt.Sprintf("%02d %s", i+1, t.Name))
			}
		}
		msg(h, 0x14E, 0, 0)
	}
}
func uiTP(i int) TP {
	if draftMode {
		return draft.tp(i)
	}
	return source.tp(i)
}
func applyLabel() error {
	v := get(controls[idLabel])
	if draftMode {
		if !validName(v) {
			return fmt.Errorf("name: 1–16 printable ASCII characters")
		}
		draft.Label = v
		return nil
	}
	return source.setLabel(v)
}
func formTP() TP {
	return TP{Name: get(controls[idName]), Band: get(controls[idBand]), Freq: get(controls[idFreq]), Rate: get(controls[idRate]), FEC: get(controls[idFec])}
}
func applySlot() error {
	if active < 0 {
		return nil
	}
	if draftMode {
		return draft.edit(active, formTP())
	}
	t := uiTP(active)
	if t.Locked {
		return nil
	}
	return source.edit(active, formTP())
}
func applyAll() error {
	if !loaded {
		return fmt.Errorf("no file")
	}
	a := source
	oldDraft := draft
	if e := applyLabel(); e != nil {
		return e
	}
	if e := applySlot(); e != nil {
		source = a
		draft = oldDraft
		return e
	}
	return nil
}
func drawList() {
	h := controls[idList]
	msg(h, 0x184, 0, 0)
	if !loaded {
		return
	}
	for i := 0; i < 32; i++ {
		t := uiTP(i)
		s := fmt.Sprintf("%02d    %s    %s    %s    %s    %s", i+1, t.Name, t.Band, t.Freq, t.Rate, t.FEC)
		if t.Empty {
			s = fmt.Sprintf("%02d    %s", i+1, tr("Empty", "Frei"))
		} else if t.Locked {
			s += tr("  [locked]", "  [gesperrt]")
		}
		add(h, s)
	}
	if active >= 0 {
		msg(h, 0x186, uintptr(active), 0)
	}
	fillTemplates()
}
func showSlot(i int) {
	updating = true
	defer func() { updating = false; updateSlotPreview() }()
	active = i
	if i < 0 || i > 31 {
		return
	}
	t := uiTP(i)
	set(controls[idName], t.Name)
	set(controls[idFreq], t.Freq)
	for id, v := range map[int]string{idBand: t.Band, idRate: t.Rate, idFec: t.FEC} {
		msg(controls[id], 0x14E, ^uintptr(0), 0)
		comboSelect(controls[id], v)
	}
	for _, id := range []int{idName, idFreq, idBand, idRate, idFec, idApply} {
		enabled(controls[id], !t.Locked && !busy)
	}
	enabled(controls[idTemplate], t.Empty && !busy && !draftMode)
	enabled(controls[idClone], t.Empty && !busy && !draftMode)
	enabled(controls[idClear], !t.Locked && !busy)
	enabled(controls[idReset], !t.Locked && !busy)
}
func switchSlot() {
	if !loaded || busy {
		return
	}
	i := int(msg(controls[idList], 0x188, 0, 0))
	if i < 0 || i > 31 || i == active {
		return
	}
	if e := applySlot(); e != nil {
		note("Invalid transponder edit.", "Ungültige Transponderdaten.", e)
		msg(controls[idList], 0x186, uintptr(active), 0)
		return
	}
	active = i
	drawList()
	showSlot(i)
}
func refreshControls() {
	for _, id := range []int{idTemplate, idClone, idClear, idReset} {
		enabled(controls[id], false)
	}
	if loaded && !busy && active >= 0 {
		t := uiTP(active)
		enabled(controls[idTemplate], t.Empty && !draftMode)
		enabled(controls[idClone], t.Empty && !draftMode)
		enabled(controls[idClear], !t.Locked)
		enabled(controls[idReset], !t.Locked)
	}
	for _, id := range []int{idOpen, idBlank, idLang, idRefresh, idPort, idTest, idLogs, idInfo, idReleases} {
		enabled(controls[id], !busy)
	}
	for _, id := range []int{idSave, idList, idPreset1, idLabel, idProfile} {
		enabled(controls[id], loaded && !busy)
	}
	enabled(controls[idSend], loaded && !busy && !draftMode)
	enabled(controls[idBase], loaded && !busy && draftMode)
	for _, id := range []int{idName, idFreq, idBand, idRate, idFec, idApply} {
		enabled(controls[id], loaded && !busy && active >= 0 && !uiTP(active).Locked)
	}
}

// Win32 OPENFILENAMEW; pointer fields naturally aligned for 32/64-bit.
type ofn struct {
	Size                                             uint32
	Owner, Instance, Filter, CustomFilter            uintptr
	MaxCustom, FilterIndex                           uint32
	File                                             uintptr
	MaxFile                                          uint32
	FileTitle                                        uintptr
	MaxFileTitle                                     uint32
	InitialDir, Title                                uintptr
	Flags                                            uint32
	FileOffset, FileExtension                        uint16
	DefaultExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                               uint32
}

func fileDialog(save bool, def, kind string) string {
	buf := make([]uint16, 32768)
	copy(buf, syscall.StringToUTF16(def))
	filter := []uint16{}
	filters := []string{"MSK 15 HEX (*.hex)", "*.hex"}
	ext := "hex"
	if kind == "draft" {
		filters = []string{tr("MSK 15 draft (*.msk15draft)", "MSK 15 Entwurf (*.msk15draft)"), "*.msk15draft"}
		ext = "msk15draft"
	} else if kind == "any" {
		filters = []string{tr("MSK 15 files (*.hex;*.msk15draft)", "MSK 15 Dateien (*.hex;*.msk15draft)"), "*.hex;*.msk15draft", "MSK 15 HEX (*.hex)", "*.hex", tr("MSK 15 draft (*.msk15draft)", "MSK 15 Entwurf (*.msk15draft)"), "*.msk15draft"}
	}
	for _, s := range append(filters, "") {
		filter = append(filter, syscall.StringToUTF16(s)...)
	}
	f := ofn{Owner: mainH, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), DefaultExt: w(ext), Flags: 0x80000 | 0x8 | 0x4}
	f.Size = uint32(unsafe.Sizeof(f))
	proc := "GetOpenFileNameW"
	if save {
		proc = "GetSaveFileNameW"
		f.Flags |= 2
	} else {
		f.Flags |= 0x1000
	}
	r := api(dlg, proc, uintptr(unsafe.Pointer(&f)))
	runtime.KeepAlive(buf)
	runtime.KeepAlive(filter)
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
func loadFile() {
	if loaded && !confirm(tr("Replace current unsaved edits?", "Aktuelle ungespeicherte Änderungen verwerfen?")) {
		return
	}
	p := fileDialog(false, "", "any")
	if p == "" {
		return
	}
	b, e := os.ReadFile(p)
	if e != nil {
		note("Open failed.", "Öffnen fehlgeschlagen.", e)
		return
	}
	if strings.EqualFold(filepath.Ext(p), ".msk15draft") {
		d, e := parseDraft(b)
		if e != nil {
			note("Invalid draft.", "Ungültiger Entwurf.", e)
			return
		}
		showDraft(d, p)
		return
	}
	a, e := parse(b)
	if e != nil {
		note("Invalid MSK 15 file.", "Ungültige MSK-15-Datei.", e)
		return
	}
	draftMode = false
	source = a
	originalRaw = append([]byte(nil), b...)
	sourcePath = p
	loaded = true
	active = 0
	set(controls[idLabel], a.label())
	drawList()
	showSlot(0)
	updatePreview()
	refreshControls()
	updatePortPreview()
	statusText(tr("Loaded: ", "Geladen: ") + filepath.Base(p) + tr(" | 288/288 checksums OK", " | 288/288 Prüfsummen OK"))
}
func showDraft(d Draft, p string) {
	draftMode = true
	draft = d
	source = Image{}
	originalRaw = nil
	sourcePath = p
	loaded = true
	active = 0
	set(controls[idLabel], d.Label)
	drawList()
	showSlot(0)
	updatePreview()
	refreshControls()
	updatePortPreview()
	msg(bar, 0x402, 0, 0)
	statusText(tr("Draft mode: no manufacturer data. Choose a compatible HEX basis before programming.", "Entwurfsmodus: keine Herstellerdaten. Vor Programmierung kompatible HEX-Basis wählen."))
}
func newBlank() {
	if loaded && !confirm(tr("Replace current list with a blank draft?", "Aktuelle Liste durch einen leeren Entwurf ersetzen?")) {
		return
	}
	showDraft(blankDraft(), "")
}
func chooseBasis() {
	if !draftMode {
		return
	}
	if e := applyAll(); e != nil {
		note("Invalid draft.", "Ungültiger Entwurf.", e)
		return
	}
	p := fileDialog(false, "", "hex")
	if p == "" {
		return
	}
	raw, e := os.ReadFile(p)
	if e != nil {
		note("Open failed.", "Öffnen fehlgeschlagen.", e)
		return
	}
	a, e := parse(raw)
	if e != nil {
		note("Invalid HEX.", "Ungültige HEX.", e)
		return
	}
	b, e := mergeDraft(a, draft)
	if e != nil {
		note("Basis rejected. Draft unchanged.", "HEX-Basis abgelehnt. Entwurf unverändert.", e)
		return
	}
	if !confirm(tr("Apply draft to the known HEX basis? Empty draft slots retain their basis entries. No device write.", "Entwurf auf bekannte HEX-Basis anwenden? Leere Entwurfsplätze behalten die Einträge der Basis. Keine Geräteübertragung.")) {
		return
	}
	draftMode = false
	source = b
	originalRaw = append([]byte(nil), raw...)
	sourcePath = p
	set(controls[idLabel], b.label())
	drawList()
	showSlot(active)
	updatePreview()
	refreshControls()
	updatePortPreview()
	statusText(tr("HEX basis applied. Review and save a new HEX before programming.", "HEX-Basis übernommen. Prüfen und vor Programmierung als neue HEX speichern."))
}
func saveFile() {
	if e := applyAll(); e != nil {
		note("Invalid edits.", "Ungültige Änderungen.", e)
		return
	}
	if draftMode {
		answer := u("MessageBoxW", mainH, w(tr("Save as programmable HEX?\r\n\r\nYes: select a compatible HEX basis and export HEX.\r\nNo: save editable draft (.msk15draft).\r\nCancel: keep editing.", "Als programmierbare HEX speichern?\r\n\r\nJa: kompatible HEX-Basis wählen und HEX speichern.\r\nNein: bearbeitbaren Entwurf (.msk15draft) speichern.\r\nAbbrechen: weiter bearbeiten.")), w("MSK 15 Configuration & Update Tool"), 0x123)
		if answer == 6 {
			chooseBasis()
			if !draftMode { saveFile() }
			return
		}
		if answer != 7 { return }
		p := fileDialog(true, "MSK15_custom.msk15draft", "draft")
		if p == "" {
			return
		}
		if !validSavePath(p, ".msk15draft") {
			alert(tr("Use a single .msk15draft extension, without .hex.", "Nur die Endung .msk15draft verwenden, ohne .hex."))
			return
		}
		raw, e := draft.data()
		if e == nil {
			e = os.WriteFile(p, raw, 0600)
		}
		if e != nil {
			note("Save failed.", "Speichern fehlgeschlagen.", e)
			return
		}
		drawList()
		statusText(tr("Draft saved: ", "Entwurf gespeichert: ") + p)
		return
	}
	p := fileDialog(true, "MSK15_custom.hex", "hex")
	if p == "" {
		return
	}
	if !validSavePath(p, ".hex") {
		alert(tr("Use a single .hex extension.", "Nur die Endung .hex verwenden."))
		return
	}
	if strings.EqualFold(p, sourcePath) {
		alert(tr("Choose a new file to protect the original.", "Zum Schutz des Originals eine neue Datei wählen."))
		return
	}
	if e := os.WriteFile(p, source.data(), 0644); e != nil {
		note("Save failed.", "Speichern fehlgeschlagen.", e)
		return
	}
	drawList()
	statusText(tr("Saved: ", "Gespeichert: ") + p)
}
func startTransfer() {
	if draftMode {
		alert(tr("A draft cannot be programmed. Choose a compatible HEX basis first.", "Ein Entwurf kann nicht programmiert werden. Zuerst kompatible HEX-Basis wählen."))
		return
	}
	if busy {
		return
	}
	if e := applyAll(); e != nil {
		note("Invalid edits.", "Ungültige Änderungen.", e)
		return
	}
	p := get(controls[idPort])
	if p == "" {
		alert(tr("Select a COM port.", "COM-Port auswählen."))
		return
	}
	if !confirm(tr("Direct transfer tested on one MSK 15 under Windows 10 21H2. Keep the original HEX and a recovery method. Switch off the MSK 15 and connect its programming cable; display must show programming. Do not disconnect during transfer. Proceed on ", "Direkte Übertragung an einem MSK 15 unter Windows 10 21H2 erprobt. Original-HEX und Wiederherstellungsmöglichkeit bereithalten. MSK 15 ausschalten und Programmierkabel anschließen; Display muss Programmierung zeigen. Während der Übertragung nicht trennen. Fortfahren auf ") + p + "?") {
		return
	}
	a := source
	base, e := os.UserConfigDir()
	if e == nil {
		base = filepath.Join(base, "Sakuja290", "MSK15", "Backups")
		e = os.MkdirAll(base, 0700)
	}
	if e == nil {
		snapshotPath, e = os.MkdirTemp(base, "transfer-")
	}
	if e == nil {
		e = os.WriteFile(filepath.Join(snapshotPath, "input.hex"), originalRaw, 0600)
	}
	if e == nil {
		e = os.WriteFile(filepath.Join(snapshotPath, "outgoing.hex"), a.data(), 0600)
	}
	if e != nil {
		note("Could not save local safety copies; no data was sent.", "Sicherheitskopien konnten nicht gespeichert werden; keine Daten übertragen.", e)
		return
	}
	currentDone = 0
	busy = true
	refreshControls()
	msg(bar, 0x402, 0, 0)
	statusText(tr("Opening COM port…", "COM-Port wird geöffnet…"))
	go func() {
		log, e := os.Create(filepath.Join(snapshotPath, "serial.log"))
		if e == nil {
			defer log.Close()
			fmt.Fprintf(log, "MSK15 %s | %s | 57600 8N1\n", version, p)
			s, err := openSerial(p)
			e = err
			if e == nil {
				e = transfer(a, tracePort{s, log}, func(i int) { u("PostMessageW", mainH, 0x8001, uintptr(i), 0) })
				s.Close()
			}
			fmt.Fprintf(log, "Result: %v\n", e)
			log.Close()
		}
		resultMu.Lock()
		transferErr = e
		resultMu.Unlock()
		u("PostMessageW", mainH, 0x8002, 0, 0)
	}()
}
func language() {
	german = !german
	rememberSettings()
	for _, l := range labelControls {
		set(l.h, tr(l.en, l.de))
	}
	drawList()
	updatePreview()
	updateSlotPreview()
	updatePortPreview()
	if draftMode {
		statusText(tr("Draft only – compatible HEX basis required.", "Nur Entwurf – kompatible HEX-Basis erforderlich."))
	} else {
		statusText(tr("Language: English", "Sprache: Deutsch"))
	}
}
func rememberSettings() {
	savedSettings = settings{German: german, Port: get(controls[idPort])}
	if e := saveSettings(savedSettings); e != nil {
		statusText(tr("Could not save preferences.", "Einstellungen konnten nicht gespeichert werden."))
	}
}
func openExternal(p string) {
	r := api(syscall.NewLazyDLL("shell32.dll"), "ShellExecuteW", mainH, w("open"), w(p), 0, 0, 1)
	if r <= 32 {
		alert(tr("Could not open target.", "Ziel konnte nicht geöffnet werden."))
	}
}
func testPort() {
	p := get(controls[idPort])
	if p == "" {
		alert(tr("Select a COM port.", "COM-Port auswählen."))
		return
	}
	if !confirm(tr("Test exclusive port access without sending data? Opening a port may change control lines; this is not a meter handshake.", "Exklusiven Portzugriff ohne Datenübertragung testen? Öffnen kann Steuerleitungen ändern; kein Geräte-Handshake.")) {
		return
	}
	e := accessPort(p)
	if e != nil {
		note("Port unavailable.", "Port nicht verfügbar.", e)
	} else {
		alert(tr("Port can be opened. Meter identity and communication not verified.", "Port lässt sich öffnen. Geräteidentität und Kommunikation nicht geprüft."))
	}
}
func createUI() {
	font = api(gdi, "GetStockObject", 17)
	boldFont = makeFont("Segoe UI", 14, 700)
	previewFont = makeFont("Consolas", 16, 400)
	label("MSK 15 Configuration & Update Tool  |  v"+version+"  |  Developed by Sakuja290", "MSK 15 Configuration & Update Tool  |  v"+version+"  |  Developed by Sakuja290", 16, 12, 930, 26)
	btn(idLang, "Deutsch / German", "English / Englisch", 824, 42, 130)
	btn(idOpen, "Open file…", "Datei öffnen…", 16, 42, 130)
	btn(idBlank, "Blank list", "Blankoliste", 154, 42, 116)
	btn(idSave, "Save…", "Speichern…", 278, 42, 120)
	btn(idProfile, "Apply Custom Profile by Sakuja290…", "Custom Profil by Sakuja290 anwenden…", 406, 42, 277)
	btn(idReleases, "GitHub releases", "GitHub-Releases", 691, 42, 125)
	label("List label (1–16 ASCII characters)", "Listenname (1–16 ASCII-Zeichen)", 16, 86, 320, 22)
	edit(idLabel, 16, 112, 290)
	msg(controls[idLabel], 0xC5, 16, 0)
	btn(idPreset1, defaultLabel, defaultLabel, 320, 110, 240)
	btn(idBase, "HEX basis…", "HEX-Basis…", 568, 110, 110)
	preview = control("STATIC", "", 686, 83, 268, 88, 0x1000, 0)
	charCount = control("STATIC", "", 320, 140, 250, 20, 0, 0)
	updatePreview()
	label("Transponders / slots (DVB-S)", "Transponder / Speicherplätze (DVB-S)", 16, 153, 640, 22)
	control("LISTBOX", "", 16, 180, 638, 235, 0x10000|0x800000|0x200000|1, idList)
	label("Edit selected slot", "Gewählten Platz bearbeiten", 686, 178, 268, 22)
	label("Display name", "Anzeigename", 686, 207, 268, 20)
	edit(idName, 686, 230, 268)
	msg(controls[idName], 0xC5, 16, 0)
	label("Band", "Ebene", 686, 264, 110, 20)
	label("Frequency (MHz)", "Frequenz (MHz)", 820, 264, 134, 20)
	combo(idBand, 686, 287, 125, []string{"HL", "HH", "VL", "VH"})
	edit(idFreq, 820, 287, 134)
	label("Symbol rate (kSym/s)", "Symbolrate (kSym/s)", 686, 321, 190, 20)
	combo(idRate, 686, 344, 268, []string{"9259", "11852", "20000", "21600", "22000", "24444", "27500", "28000", "30000"})
	label("FEC", "FEC", 686, 378, 268, 20)
	combo(idFec, 686, 401, 268, []string{"2/3", "3/4", "5/6", "7/8"})
	btn(idApply, "Apply", "Übernehmen", 686, 443, 130)
	btn(idReset, "Reset draft", "Entwurf zurück", 824, 443, 130)
	combo(idTemplate, 686, 480, 268, nil)
	btn(idClone, "Clone to empty", "Vorlage kopieren", 686, 511, 130)
	btn(idClear, "Clear slot", "Platz leeren", 824, 511, 130)
	label("Live slot preview / configuration", "Live-Vorschau / Konfiguration", 16, 421, 638, 20)
	slotPreview = control("STATIC", "", 16, 443, 638, 90, 0x1000, 0)
	if previewFont != 0 {
		msg(slotPreview, 0x30, previewFont, 1)
		msg(preview, 0x30, previewFont, 1)
	}
	lcdBrush = api(gdi, "CreateSolidBrush", 0x0052CEA5)

	label("Direct COM transfer / 57600 8N1", "Direkte COM-Übertragung / 57600 8N1", 16, 544, 700, 25)
	combo(idPort, 16, 574, 138, nil)
	btn(idRefresh, "Refresh ports", "Ports aktualisieren", 164, 572, 165)
	btn(idSend, "Program MSK 15…", "MSK 15 programmieren…", 340, 572, 220)
	btn(idTest, "Test port…", "Port testen…", 16, 610, 140)
	btn(idInfo, "Port details", "Portdetails", 164, 610, 165)
	btn(idLogs, "Open logs folder", "Protokollordner", 340, 610, 220)
	bar = control("msctls_progress32", "", 574, 574, 380, 25, 0, 0)
	msg(bar, 0x406, 0, 288)
	portPreview = control("STATIC", "", 574, 610, 380, 30, 0, 0)
	status = control("STATIC", "", 16, 648, 938, 50, 0, 0)
	statusText(tr("Open a HEX file or start with a blank list.", "HEX-Datei öffnen oder mit Blankoliste beginnen."))
	refreshPorts()
	updatePortPreview()
	refreshControls()
}
func wnd(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x24: // WM_GETMINMAXINFO: prevent the fixed baseline from being clipped by shrinking.
		if lp != 0 {
			p := (*[10]int32)(unsafe.Pointer(lp))
			p[6], p[7] = 990, 760
			return 0
		}
	case 0x5: // WM_SIZE
		if wp != 1 && len(layout) > 0 {
			resizeUI(int(lp&0xffff), int((lp>>16)&0xffff))
		}
		return 0
	case 0x138:
		if lcdBrush != 0 && (lp == preview || lp == slotPreview) {
			api(gdi, "SetTextColor", wp, 0x00214c34)
			api(gdi, "SetBkColor", wp, 0x0052CEA5)
			return lcdBrush
		}
	case 0x111:
		id := int(wp & 0xffff)
		code := int(wp>>16) & 0xffff
		if busy {
			return 0
		}
		switch id {
		case idOpen:
			loadFile()
		case idBlank:
			newBlank()
		case idBase:
			chooseBasis()
		case idSave:
			saveFile()
		case idLang:
			language()
		case idList:
			if code == 1 {
				switchSlot()
			}
		case idName, idFreq:
			if code == 0x300 {
				updateSlotPreview()
			}
		case idBand, idRate, idFec, idTemplate:
			if code == 1 {
				updateSlotPreview()
			}
		case idReset:
			showSlot(active)
		case idClone:
			if draftMode {
				break
			}
			t := get(controls[idTemplate])
			if len(t) < 2 {
				break
			}
			i, e := strconv.Atoi(t[:2])
			if e != nil {
				break
			}
			if !confirm(tr("Experimental: clone known control bytes into an unused slot? Hardware test required.", "Experimentell: bekannte Steuerbytes in freien Platz kopieren? Hardwaretest erforderlich.")) {
				break
			}
			if e = source.cloneSlot(active, i-1); e != nil {
				note("Clone failed.", "Kopieren fehlgeschlagen.", e)
			} else {
				drawList()
				showSlot(active)
				statusText(tr("Template cloned; edit and save.", "Vorlage kopiert; bearbeiten und speichern."))
			}
		case idClear:
			if confirm(tr("Clear selected slot in local list? No device write.", "Gewählten Platz in lokaler Liste leeren? Keine Geräteübertragung.")) {
				var e error
				if draftMode {
					e = draft.edit(active, TP{})
				} else {
					e = source.clearSlot(active)
				}
				if e != nil {
					note("Clear failed.", "Leeren fehlgeschlagen.", e)
				} else {
					drawList()
					showSlot(active)
				}
			}
		case idLabel:
			if code == 0x300 {
				updatePreview()
			}
		case idPreset1:
			set(controls[idLabel], defaultLabel)
			updatePreview()
		case idApply:
			if e := applySlot(); e != nil {
				note("Invalid edit.", "Ungültige Änderung.", e)
			} else {
				drawList()
				updateSlotPreview()
				statusText(tr("Slot applied.", "Speicherplatz übernommen."))
			}
		case idRefresh:
			refreshPorts()
			updatePortPreview()
		case idPort:
			if code == 1 {
				rememberSettings()
				updatePortPreview()
			}
		case idProfile:
			if draftMode {
				if e := applyAll(); e != nil {
					note("Invalid draft.", "Ungültiger Entwurf.", e)
					break
				}
				b, e := draftCatalog(draft)
				if e != nil {
					note("Profile failed.", "Profil fehlgeschlagen.", e)
					break
				}
				if b == draft {
					alert(tr("Custom profile is already current.", "Custom Profil ist bereits aktuell."))
					break
				}
				var changes []string
				for i := 0; i < 32; i++ {
					if draft.Slots[i] != b.Slots[i] {
						changes = append(changes, fmt.Sprintf("%02d: %s %s → %s %s (%s)", i+1, draft.Slots[i].Freq, draft.Slots[i].Band, b.Slots[i].Freq, b.Slots[i].Band, b.Slots[i].Name))
					}
				}
				if confirm(tr("Replace draft slots with Custom Profile? No device write.\r\n", "Entwurfsplätze durch Custom Profil ersetzen? Keine Geräteübertragung.\r\n") + strings.Join(changes, "\r\n")) {
					draft = b
					drawList()
					showSlot(active)
					statusText(tr("Custom profile loaded in draft; HEX basis required for programming.", "Custom Profil im Entwurf geladen; HEX-Basis zur Programmierung erforderlich."))
				}
				break
			}
			if e := applyAll(); e != nil {
				note("Invalid edits.", "Ungültige Änderungen.", e)
				break
			}
			b, e := applyCatalog(source)
			if e != nil {
				note("Profile not applied. Open Germany 4C, Astra T2 or a known RC1 file. Custom edits are protected.", "Profil nicht angewendet. Germany 4C, Astra T2 oder eine bekannte RC1-Datei öffnen. Eigene Änderungen bleiben geschützt.", nil)
				break
			}
			if b == source {
				statusText(tr("Custom profile is already current. No changes.", "Custom Profil ist bereits aktuell. Keine Änderungen."))
				alert(tr("Custom profile is already current. No changes.", "Custom Profil ist bereits aktuell. Keine Änderungen."))
				break
			}
			var changes []string
			for i := 0; i < 32; i++ {
				old, new := uiTP(i), b.tp(i)
				if old != new {
					changes = append(changes, fmt.Sprintf("%02d: %s %s → %s %s (%s)", i+1, old.Freq, old.Band, new.Freq, new.Band, new.Name))
				}
			}
			if !confirm(tr("Apply Custom Profile by Sakuja290? No device write.\r\n", "Custom Profil by Sakuja290 übernehmen? Keine Geräteübertragung.\r\n") + strings.Join(changes, "\r\n")) {
				break
			}
			source = b
			drawList()
			showSlot(active)
			statusText(tr("Profile applied. Save as a new HEX; hardware test required.", "Profil übernommen. Als neue HEX speichern; Hardwaretest erforderlich."))
		case idTest:
			testPort()
		case idInfo:
			p := get(controls[idPort])
			alert(p + "\r\n" + portPath(p))
		case idLogs:
			d, e := os.UserConfigDir()
			if e == nil {
				d = filepath.Join(d, "Sakuja290", "MSK15", "Backups")
				e = os.MkdirAll(d, 0700)
			}
			if e != nil {
				note("Cannot open logs.", "Protokolle nicht verfügbar.", e)
			} else {
				openExternal(d)
			}
		case idReleases:
			openExternal("https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/releases")
		case idSend:
			startTransfer()
		}
		return 0
	case 0x8001:
		currentDone = int(wp)
		msg(bar, 0x402, wp, 0)
		statusText(fmt.Sprintf("%s %d / 288", tr("Acknowledged:", "Bestätigt:"), wp))
		set(portPreview, fmt.Sprintf("%s | TX/RX %d/288", get(controls[idPort]), wp))
		return 0
	case 0x8002:
		busy = false
		updatePortPreview()
		refreshControls()
		resultMu.Lock()
		e := transferErr
		resultMu.Unlock()
		if e != nil {
			note("Transfer stopped. Device may be partially programmed.\r\nBackup: "+snapshotPath, "Übertragung abgebrochen. Gerät kann teilweise programmiert sein.\r\nSicherung: "+snapshotPath, e)
		} else {
			note("288/288 records acknowledged. Disconnect cable and verify device startup and reception.\r\nBackup: "+snapshotPath, "288/288 Datensätze bestätigt. Kabel abziehen, Gerätestart und Empfang prüfen.\r\nSicherung: "+snapshotPath, nil)
		}
		return 0
	case 0x10:
		if busy {
			alert(tr("Transfer active. Do not disconnect.", "Übertragung läuft. Nicht trennen."))
			return 0
		}
		u("DestroyWindow", h)
		return 0
	case 2:
		if boldFont != 0 {
			api(gdi, "DeleteObject", boldFont)
		}
		if previewFont != 0 {
			api(gdi, "DeleteObject", previewFont)
		}
		if lcdBrush != 0 {
			api(gdi, "DeleteObject", lcdBrush)
		}
		u("PostQuitMessage", 0)
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wp, lp)
}

type wc struct {
	Style                                           uint32
	Proc                                            uintptr
	ClsExtra, WndExtra                              int32
	Instance, Icon, Cursor, Background, Menu, Class uintptr
}
type winMsg struct {
	H       uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

func main() {
	runtime.LockOSThread()
	savedSettings = readSettings()
	german = savedSettings.German
	instance = api(k32, "GetModuleHandleW", 0)
	cc := syscall.NewLazyDLL("comctl32.dll")
	api(cc, "InitCommonControls")
	class := syscall.StringToUTF16("MSK15NativeWindow")
	c := wc{Proc: syscall.NewCallback(wnd), Instance: instance, Cursor: u("LoadCursorW", 0, 32512), Background: 16, Class: uintptr(unsafe.Pointer(&class[0]))}
	if u("RegisterClassW", uintptr(unsafe.Pointer(&c))) == 0 {
		return
	}
	mainH = u("CreateWindowExW", 0, c.Class, w("MSK 15 Configuration & Update Tool – Sakuja290"), 0x00CF0000, 0x80000000, 0x80000000, 990, 760, 0, 0, instance, 0)
	if mainH == 0 {
		return
	}
	createUI()
	u("ShowWindow", mainH, 5)
	u("UpdateWindow", mainH)
	var m winMsg
	for {
		r := int32(u("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if r <= 0 {
			break
		}
		if m.Message == 0x100 && m.W == 0x7A { // F11: maximize or restore
			if u("IsZoomed", mainH) != 0 {
				u("ShowWindow", mainH, 9)
			} else {
				u("ShowWindow", mainH, 3)
			}
			continue
		}
		u("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		u("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	runtime.KeepAlive(class)
}
