package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDraft(t *testing.T) {
	d := blankDraft()
	for i := 0; i < 32; i++ {
		if !d.tp(i).Empty {
			t.Fatal(i)
		}
	}
	b, e := draftCatalog(d)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 29; i++ {
		if b.tp(i).Empty {
			t.Fatal(i)
		}
	}
	for i := 29; i < 32; i++ {
		if !b.tp(i).Empty {
			t.Fatal(i)
		}
	}
	if b.tp(0).Freq != "11244" || b.tp(9).Name != "Tuerksat42eVH-O" {
		t.Fatal("wrong profile")
	}
	if c, e := draftCatalog(b); e != nil || c != b {
		t.Fatal("not idempotent", e)
	}
	v := b.tp(0)
	v.Freq = "11245"
	if e = b.edit(0, v); e != nil {
		t.Fatal(e)
	}
	if e = b.edit(29, v); e != nil {
		t.Fatal(e)
	}
	b.Label = "Custom draft"
	raw, e := b.data()
	if e != nil {
		t.Fatal(e)
	}
	if c, e := parseDraft(raw); e != nil || c != b {
		t.Fatal("roundtrip", e)
	}
	if _, e = parse(raw); e == nil {
		t.Fatal("draft parsed as HEX")
	}
	if _, e = mergeDraft(synthetic(), b); e == nil {
		t.Fatal("unknown base accepted")
	}
	if bytes.Contains(raw, []byte("FFFFFFFF")) {
		t.Fatal("raw bytes leaked")
	}
	v.Freq = "12799"
	if b.edit(0, v) == nil {
		t.Fatal("bad frequency accepted")
	}
}
func TestDraftMerge(t *testing.T) {
	dir := os.Getenv("MSK15_FIXTURE_DIR")
	if dir == "" {
		t.Skip("private fixtures")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "Germany4C.Hex"))
	if e != nil {
		t.Fatal(e)
	}
	a, e := parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	d, e := draftCatalog(blankDraft())
	if e != nil {
		t.Fatal(e)
	}
	b, e := mergeDraft(a, d)
	if e != nil {
		t.Fatal(e)
	}
	expected, e := applyCatalog(a)
	if e != nil {
		t.Fatal(e)
	}
	if e = expected.setLabel(d.Label); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 32; i++ {
		if b.tp(i) != expected.tp(i) {
			t.Errorf("slot %d: %+v != %+v", i+1, b.tp(i), expected.tp(i))
		}
	}
	if _, e = parse(b.data()); e != nil {
		t.Fatal(e)
	}
	if b != expected {
		t.Fatal("binary output differs")
	}
	d.Slots[29] = d.Slots[0]
	if c, e := mergeDraft(a, d); e == nil || c != a {
		t.Fatal("empty slot must be rejected")
	}
	if _, e = mergeDraft(a, blankDraft()); e != nil {
		t.Fatal(e)
	}
}

func TestLegacyDraft(t *testing.T) {
	d := blankDraft()
	legacy := d
	legacy.Format = "MSK15-DRAFT-1"
	for i := range legacy.Slots {
		legacy.Slots[i] = TP{Empty: true, Locked: true}
	}
	raw, e := json.Marshal(legacy)
	if e != nil {
		t.Fatal(e)
	}
	got, e := parseDraft(raw)
	if e != nil || got != d {
		t.Fatal("legacy conversion", e)
	}
	a := synthetic()
	p := prefix(2) + "44524146542D4F4E" + "  "
	a[2] = p + sum(p)
	if _, e = parse(a.data()); e == nil {
		t.Fatal("raw draft accepted")
	}
	m := &mockPort{}
	if e = transfer(a, m, nil); e == nil || m.writes != 0 {
		t.Fatal("raw draft transferred")
	}
}
