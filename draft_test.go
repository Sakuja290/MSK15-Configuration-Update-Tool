package main

import (
	"bytes"
	"os"
	"testing"
)

func TestDraft(t *testing.T) {
	a := newDraft()
	for i := 0; i < 32; i++ {
		if !a.tp(i).Empty {
			t.Fatal("not blank", i)
		}
	}
	raw, e := a.documentData()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = parse(raw); e == nil {
		t.Fatal("legacy parser accepted draft")
	}
	b, e := parseDocument(raw)
	if e != nil || b != a {
		t.Fatal("draft roundtrip", e)
	}
	b, e = applyCatalog(a)
	if e != nil {
		t.Fatal(e)
	}
	if !b.isDraft() {
		t.Fatal("draft marker lost")
	}
	for i := 0; i < 29; i++ {
		if b.tp(i).Locked {
			t.Fatal("locked", i)
		}
	}
	for i := 29; i < 32; i++ {
		if !b.tp(i).Empty {
			t.Fatal("not blank", i)
		}
	}
	if b.tp(0).Freq != "11244" || b.tp(9).Name != "Tuerksat42eVH-O" {
		t.Fatal("wrong profile")
	}
	if c, e := applyCatalog(b); e != nil || c != b {
		t.Fatal("not idempotent", e)
	}
	t0 := b.tp(0)
	t0.Freq = "11245"
	if e = b.edit(0, t0); e != nil {
		t.Fatal(e)
	}
	if e = b.setLabel("Custom draft"); e != nil {
		t.Fatal(e)
	}
	if e = b.cloneSlot(29, 0); e != nil {
		t.Fatal(e)
	}
	raw, e = b.documentData()
	if e != nil {
		t.Fatal(e)
	}
	if c, e := parseDocument(raw); e != nil || c != b {
		t.Fatal("edited roundtrip", e)
	}
	if _, e = parseDocument(b.data()); e == nil {
		t.Fatal("raw marker accepted")
	}
	m := &mockPort{}
	if e = transfer(b, m, nil); e == nil || m.writes != 0 {
		t.Fatal("draft sent")
	}
	if bytes.Contains(raw, []byte("FFFFFFFF")) {
		t.Fatal("raw bytes leaked")
	}
	if p := os.Getenv("MSK15_WRITE_DRAFT"); p != "" {
		raw, e = a.documentData()
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(p, raw, 0644); e != nil {
			t.Fatal(e)
		}
	}
}
