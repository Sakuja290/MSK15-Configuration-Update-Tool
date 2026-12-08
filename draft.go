package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Drafts are deliberately NOT hardware HEX files. Only documented fields are saved.
const draftFormat = "MSK15-DRAFT-1"
const draftMarker = "44524146542D4F4E" // DRAFT-ON; never copied to a real device image

type draftFile struct {
	Format string `json:"format"`
	Label  string `json:"label"`
	Slots  [32]TP `json:"slots"`
}

func newDraft() Image {
	var a Image
	for i := range a {
		p := prefix(i) + "FFFFFFFFFFFFFFFF"
		if i < 32 {
			p += "  "
		}
		a[i] = p + sum(p)
	}
	p := prefix(2) + draftMarker + "  "
	a[2] = p + sum(p)
	_ = a.setLabel(defaultLabel)
	return a
}
func (a Image) isDraft() bool { return len(a[2]) == 24 && a[2][4:20] == draftMarker }

func (a *Image) setDraftSlot(i int, t TP) error {
	if !a.isDraft() || i < 0 || i >= 32 {
		return fmt.Errorf("not a draft slot")
	}
	if t.Empty {
		return nil
	}
	band, ok := bands[t.Band]
	rate, rok := rates[t.Rate]
	f, fok := fecs[t.FEC]
	n, e := strconv.Atoi(t.Freq)
	if !validName(t.Name) || !ok || !rok || !fok || e != nil || n < 10700 || n > 12750 || (n < 11700) != strings.HasSuffix(t.Band, "L") {
		return fmt.Errorf("invalid draft parameters")
	}
	// Internal preview only. Unspecified bytes are FF, not claimed device parameters.
	b := a.block(i)
	copy(b[:16], padded(t.Name))
	copy(b[25:29], dec(rate))
	b[34] = f
	put16(b, 36, n)
	put16(b, 38, band.lo)
	b[42] = band.code
	for j := 0; j < 8; j++ {
		k := 32 + i*8 + j
		p := prefix(k) + enc(b[j*8:j*8+8])
		a[k] = p + sum(p)
	}
	return nil
}
func (a Image) documentData() ([]byte, error) {
	if !a.isDraft() {
		return a.data(), nil
	}
	d := draftFile{Format: draftFormat, Label: a.label()}
	for i := range d.Slots {
		d.Slots[i] = a.tp(i)
	}
	return json.MarshalIndent(d, "", "  ")
}
func parseDocument(raw []byte) (Image, error) {
	if !strings.HasPrefix(strings.TrimSpace(string(raw)), "{") {
		a, e := parse(raw)
		if e == nil && a.isDraft() {
			return Image{}, fmt.Errorf("raw draft image is not a hardware HEX")
		}
		return a, e
	}
	var d draftFile
	if e := json.Unmarshal(raw, &d); e != nil {
		return Image{}, e
	}
	if d.Format != draftFormat {
		return Image{}, fmt.Errorf("unknown draft format")
	}
	a := newDraft()
	if e := a.setLabel(d.Label); e != nil {
		return Image{}, e
	}
	for i, t := range d.Slots {
		if e := a.setDraftSlot(i, t); e != nil {
			return Image{}, fmt.Errorf("slot %d: %w", i+1, e)
		}
	}
	return a, nil
}

func applyDraftCatalog(a Image) (Image, error) {
	b := newDraft()
	if e := b.setLabel(a.label()); e != nil {
		return a, e
	}
	rows, e := csv.NewReader(strings.NewReader(catalog)).ReadAll()
	if e != nil {
		return a, e
	}
	names := map[string]string{"19.2E": "Astra 19.2e", "13E": "Hotbird 13e", "42E": "Tuerksat 42e", "39E": "HellasSat 39e", "28.2E": "Astra 28.2e", "23.5E": "Astra 23.5e", "16E": "Eutelsat 16e", "10E": "Eutelsat 10e", "9E": "Eutelsat 9e", "7E": "Eutelsat 7e", "4.8E": "Astra 4.8e", "0.8W": "Thor 0.8w", "30W": "Hispasat 30w"}
	for _, r := range rows[1:] {
		if r[7] == "empty" {
			continue
		}
		i, e := strconv.Atoi(r[0])
		if e != nil || i < 1 || i > 32 {
			return a, fmt.Errorf("invalid catalog slot")
		}
		n := names[r[1]] + " " + r[4]
		if r[7] == "legacy-unverified" {
			n, e = legacyName(n, r[4])
			if e != nil {
				return a, e
			}
		}
		if e = b.setDraftSlot(i-1, TP{Name: n, Band: r[4], Freq: r[3], Rate: r[5], FEC: r[6]}); e != nil {
			return a, e
		}
	}
	return b, nil
}
