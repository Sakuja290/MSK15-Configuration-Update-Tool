package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// A Draft contains only independent catalog/editor fields, never device control bytes.
const draftFormat = "sakuja290-msk15-draft-v1"

type Draft struct {
	Format string `json:"format"`
	Label  string `json:"label"`
	Slots  [32]TP `json:"slots"`
}

func blankDraft() Draft { return Draft{Format: draftFormat, Label: defaultLabel} }
func (d Draft) tp(i int) TP {
	t := d.Slots[i]
	if t == (TP{}) {
		t.Empty = true
	}
	return t
}
func validateDraftTP(t TP) error {
	n, e := strconv.Atoi(t.Freq)
	_, bok := bands[t.Band]
	_, rok := rates[t.Rate]
	_, fok := fecs[t.FEC]
	if t.Empty || t.Locked || !validName(t.Name) || e != nil || !bok || !rok || !fok || n < 10700 || n > 12750 || (n < 11700) != strings.HasSuffix(t.Band, "L") {
		return fmt.Errorf("invalid name, frequency/band, symbol rate or FEC")
	}
	return nil
}
func (d *Draft) edit(i int, t TP) error {
	if i < 0 || i >= 32 {
		return fmt.Errorf("invalid slot")
	}
	if t == (TP{}) {
		d.Slots[i] = t
		return nil
	}
	if e := validateDraftTP(t); e != nil {
		return e
	}
	d.Slots[i] = t
	return nil
}
func (d Draft) validate() error {
	if d.Format != draftFormat || !validName(d.Label) {
		return fmt.Errorf("invalid draft format or label")
	}
	for i, t := range d.Slots {
		if t != (TP{}) {
			if e := validateDraftTP(t); e != nil {
				return fmt.Errorf("slot %d: %w", i+1, e)
			}
		}
	}
	return nil
}
func parseDraft(raw []byte) (Draft, error) {
	var wire struct {
		Format string `json:"format"`
		Label  string `json:"label"`
		Slots  []TP   `json:"slots"`
	}
	var d Draft
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&wire); e != nil {
		return d, e
	}
	if len(wire.Slots) != 32 {
		return d, fmt.Errorf("expected 32 draft slots")
	}
	if wire.Format != draftFormat && wire.Format != "MSK15-DRAFT-1" {
		return d, fmt.Errorf("unknown draft format")
	}
	d = blankDraft()
	d.Label = wire.Label
	for i, t := range wire.Slots {
		if wire.Format == "MSK15-DRAFT-1" && t.Empty {
			if t.Name != "" || t.Freq != "" || t.Band != "" || t.Rate != "" || t.FEC != "" {
				return Draft{}, fmt.Errorf("invalid empty legacy slot")
			}
			t = TP{}
		}
		d.Slots[i] = t
	}
	return d, d.validate()
}
func (d Draft) data() ([]byte, error) {
	if e := d.validate(); e != nil {
		return nil, e
	}
	return json.MarshalIndent(d, "", "  ")
}
func draftCatalog(d Draft) (Draft, error) {
	if e := d.validate(); e != nil {
		return d, e
	}
	b := blankDraft()
	b.Label = d.Label
	names := []string{"Astra 19.2e HL", "Astra 19.2e HH", "Astra 19.2e VL", "Astra 19.2e VH", "Hotbird 13e HL", "Hotbird 13e HH", "Hotbird 13e VL", "Hotbird 13e VH", "Tuerksat 42e VL", "Tuerksat42eVH-O", "HellasSat 39e VH", "HellasSat 39e VH", "Astra 28.2e HL", "Astra 28.2e VL", "Astra 23.5e HH", "Astra 23.5e VH", "Eutelsat16eHL-O", "Eutelsat16eHL-O", "Eutelsat10eHL-O", "Eutelsat 9e HH", "Eutelsat 9e VH", "Eutelsat 7e HL-O", "Eutelsat 7e VL", "Astra 4.8e HH", "Astra 4.9e VH", "Thor 0,8w HH", "Thor 0,8w VH", "Hispasat30wHH-O", "Hispasat30wVH-O"}
	rows, e := csv.NewReader(strings.NewReader(catalog)).ReadAll()
	if e != nil {
		return d, e
	}
	for _, r := range rows[1:] {
		i, e := strconv.Atoi(r[0])
		if e != nil || i < 1 || i > 32 {
			return d, fmt.Errorf("invalid catalog slot")
		}
		if r[7] == "empty" {
			continue
		}
		if i > len(names) {
			return d, fmt.Errorf("invalid catalog name")
		}
		if e = b.edit(i-1, TP{Name: names[i-1], Band: r[4], Freq: r[3], Rate: r[5], FEC: r[6]}); e != nil {
			return d, e
		}
	}
	return b, nil
}

// Only a recognized real HEX base is accepted. Keep its header and all undocumented bytes.
// Empty draft slots do not erase base entries. New device slots require explicit cloning in HEX mode.
func mergeDraft(a Image, d Draft) (Image, error) {
	if e := d.validate(); e != nil {
		return a, e
	}
	if _, e := applyCatalog(a); e != nil {
		return a, e
	}
	b := a
	if e := b.setLabel(d.Label); e != nil {
		return a, e
	}
	for i, t := range d.Slots {
		if t == (TP{}) {
			continue
		}
		if b.tp(i).Locked {
			return a, fmt.Errorf("slot %d requires an occupied compatible HEX slot; leave it empty in the draft, then clone it in HEX mode after merging", i+1)
		}
		if e := b.edit(i, t); e != nil {
			return a, e
		}
	}
	return b, nil
}
