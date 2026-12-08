package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerator(t *testing.T) {
	d := blankDraft()
	a, e := generateHEX(d)
	if e != nil {
		t.Fatal(e)
	}
	if programmableImage(a) == nil {
		t.Fatal("empty list programmable")
	}
	if v, ok := generatedDraft(a); !ok || v != d {
		t.Fatal("blank roundtrip")
	}
	d, e = draftCatalog(d)
	if e != nil {
		t.Fatal(e)
	}
	d.Label = "SAKUJA290 TEST"
	a, e = generateHEX(d)
	if e != nil {
		t.Fatal(e)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(a.data())); got != refGeneratorSHA {
		t.Fatal("reference mismatch", got)
	}
	if v, ok := generatedDraft(a); !ok || v != d {
		t.Fatal("profile roundtrip")
	}
	if e := programmableImage(a); e != nil {
		t.Fatal(e)
	}
	m := &mockPort{}
	if e := transfer(a, m, nil); e != nil || m.writes != 288 {
		t.Fatal("generated transfer simulation", e, m.writes)
	}
	d.Slots[31] = d.Slots[0]
	d.Slots[31].Name = "Custom HL"
	d.Slots[0] = TP{}
	a, e = generateHEX(d)
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := generatedDraft(a); !ok || v != d {
		t.Fatal("custom roundtrip")
	}
	p := prefix(3) + "0102030405060708  "
	a[3] = p + sum(p)
	if _, ok := generatedDraft(a); ok {
		t.Fatal("unknown bytes discarded")
	}
	d.Slots[31].Freq = "99999"
	if _, e = generateHEX(d); e == nil {
		t.Fatal("invalid frequency accepted")
	}
}
func TestGeneratorPrivateReference(t *testing.T) {
	dir := os.Getenv("MSK15_FIXTURE_DIR")
	if dir == "" {
		t.Skip("optional private reference")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "Germany4C.Hex"))
	if e != nil {
		t.Fatal(e)
	}
	a, e := parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	a, e = applyCatalog(a)
	if e != nil {
		t.Fatal(e)
	}
	d, e := draftCatalog(blankDraft())
	if e != nil {
		t.Fatal(e)
	}
	if e = a.setLabel(d.Label); e != nil {
		t.Fatal(e)
	}
	b, e := generateHEX(d)
	if e != nil || a != b {
		t.Fatal("catalog differs from original-based output", e)
	}
}
func TestSavePath(t *testing.T) {
	for _, c := range []struct {
		p  string
		ok bool
	}{{"custom.hex", true}, {"custom.HEX", true}, {"custom.hex.hex", false}, {"custom.msk15draft.hex", false}, {"custom.msk15draft", false}, {".hex", false}} {
		if validSavePath(c.p, ".hex") != c.ok {
			t.Fatal(c.p)
		}
	}
}

const refGeneratorSHA = "32c9217e9aafdcd86caad1964cc3ee9954e3f29c20c16760a7ab8d0a2e19fb20"
