package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

//go:embed transponders.csv
var catalog string

// Exact body fingerprints exclude only the editable 16-character list label.
// Known historical RC1 outputs can be upgraded without touching reception data.
const currentRC1 = "7370942eafad30e880a98ec2ccda9193b0b8e63c60b2d9e65d52426d349d9f58"

func upgradeRC1Names(a Image) (Image, error) {
	b := a
	for i, n := range map[int]string{10: "Tuerksat42eVH-O", 17: "Eutelsat16eHL-O", 18: "Eutelsat16eHL-O", 19: "Eutelsat10eHL-O", 22: "Eutelsat 7e HL-O", 28: "Hispasat30wHH-O", 29: "Hispasat30wVH-O"} {
		t := b.tp(i - 1)
		t.Name = n
		if e := b.edit(i-1, t); e != nil {
			return a, e
		}
	}
	if fmt.Sprintf("%x", sha256.Sum256(b.data()[52:])) != currentRC1 {
		return a, fmt.Errorf("unexpected RC1 migration result")
	}
	return b, nil
}

// Apply only to known reference or prior RC1 bodies. Preserve the user-selected list label.
func applyCatalog(a Image) (Image, error) {
	if a.isDraft() {
		return applyDraftCatalog(a)
	}
	h := fmt.Sprintf("%x", sha256.Sum256(a.data()[52:]))
	switch h {
	case currentRC1:
		return a, nil
	case "70e87daad5c5eaaa661ccfa41bca361b8be203afda31a93b5978dfc4e3be13fe", "7fb854aba9ee14e931e6fe07c4cfcd21f380ac2a79dd88fdfd9ab49af306a948", "5f92a674dac77160a1311c16d283a018f6736f180bc2360215e31aa45933d50c":
		return upgradeRC1Names(a)
	case "726a4ce14b6357c693c3cf457c23b32b112b5fd22f5fa3a818e733057ddd69f7", "6485aa8099089f8862034c696a97a472c6b49f6752606fb8bff85dd95270ef4f":
		// Known unmodified base; continue with catalog.
	default:
		return a, fmt.Errorf("catalog requires Germany 4C, Astra T2 or a known RC1 profile; custom edits are protected")
	}
	rows, e := csv.NewReader(strings.NewReader(catalog)).ReadAll()
	if e != nil {
		return a, e
	}
	b := a
	for _, r := range rows[1:] {
		i, e := strconv.Atoi(r[0])
		if e != nil || i < 1 || i > 32 {
			return a, fmt.Errorf("invalid catalog slot")
		}
		if r[7] == "empty" {
			continue
		}
		t := b.tp(i - 1)
		if t.Locked {
			return a, fmt.Errorf("slot %d locked", i)
		}
		switch r[7] {
		case "legacy-unverified":
			t.Name, e = legacyName(t.Name, t.Band)
			if e != nil {
				return a, fmt.Errorf("slot %d: %w", i, e)
			}
		case "hardware-tested", "candidate", "listed":
			t.Freq = r[3]
			t.Band = r[4]
			t.Rate = r[5]
			t.FEC = r[6]
			if n, ok := map[int]string{11: "HellasSat 39e VH", 13: "Astra 28.2e HL", 14: "Astra 28.2e VL", 24: "Astra 4.8e HH"}[i]; ok {
				t.Name = n
			}
		default:
			return a, fmt.Errorf("unknown catalog status")
		}
		if e = b.edit(i-1, t); e != nil {
			return a, fmt.Errorf("slot %d: %w", i, e)
		}
	}
	return b, nil
}

// Retain the satellite, orbital position and actual band, removing whitespace only as needed.
// A mismatch between the original label and decoded band (slot 18) is corrected.
func legacyName(original, band string) (string, error) {
	n := strings.TrimSpace(original)
	if len(n) >= 2 && (strings.HasSuffix(n, "HL") || strings.HasSuffix(n, "HH") || strings.HasSuffix(n, "VL") || strings.HasSuffix(n, "VH")) {
		n = n[:len(n)-2] + band
	}
	if validName(n + "-O") {
		return n + "-O", nil
	}
	n = strings.ReplaceAll(n, " ", "") + "-O"
	if !validName(n) {
		return "", fmt.Errorf("legacy name does not fit display")
	}
	return n, nil
}
