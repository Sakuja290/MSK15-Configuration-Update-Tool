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

// Apply only to the two known reference bodies. Preserve the user-selected list label.
func applyCatalog(a Image) (Image, error) {
	h := fmt.Sprintf("%x", sha256.Sum256(a.data()[52:]))
	if h != "726a4ce14b6357c693c3cf457c23b32b112b5fd22f5fa3a818e733057ddd69f7" && h != "6485aa8099089f8862034c696a97a472c6b49f6752606fb8bff85dd95270ef4f" {
		return a, fmt.Errorf("catalog requires unmodified Germany 4C or Astra T2 reference body")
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
