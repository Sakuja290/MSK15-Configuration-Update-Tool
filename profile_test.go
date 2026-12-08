package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfile(t *testing.T) {
	if _, e := applyCatalog(synthetic()); e == nil {
		t.Fatal("unknown base accepted")
	}
	d := os.Getenv("MSK15_FIXTURE_DIR")
	if d == "" {
		t.Skip("optional local reference files")
	}
	for _, f := range []string{"Germany4C.Hex", "Germany5A_Astra_TEST2.Hex"} {
		raw, e := os.ReadFile(filepath.Join(d, f))
		if e != nil {
			t.Fatal(e)
		}
		a, e := parse(raw)
		if e != nil {
			t.Fatal(e)
		}
		b, e := applyCatalog(a)
		if e != nil {
			t.Fatal(e)
		}
		if c, err := applyCatalog(b); err != nil || c != b {
			t.Fatal("profile must be idempotent", err)
		}
		if b.label() != a.label() {
			t.Fatal("label changed")
		}
		if _, e = parse(b.data()); e != nil {
			t.Fatal(e)
		}
		for _, i := range []int{9, 16, 17, 18, 21, 27, 28} {
			if !strings.HasSuffix(b.tp(i).Name, "-O") || !bytes.Equal(b.block(i)[16:], a.block(i)[16:]) {
				t.Fatal("legacy altered", i)
			}
		}
		if f == "Germany5A_Astra_TEST2.Hex" {
			for i := 32; i < 64; i++ {
				if a[i] != b[i] {
					t.Fatal("tested Astra changed")
				}
			}
		}
		for i := 264; i < 288; i++ {
			if a[i] != b[i] {
				t.Fatal("empty changed")
			}
		}
		if e = b.setLabel(defaultLabel); e != nil {
			t.Fatal(e)
		}
		if f == "Germany5A_Astra_TEST2.Hex" {
			if p := os.Getenv("MSK15_EXPECTED_PROFILE"); p != "" {
				r, e := os.ReadFile(p)
				if e != nil || !bytes.Equal(r, b.data()) {
					t.Fatal("profile output mismatch", e)
				}
			}
		}
	}
}
func TestTrace(t *testing.T) {
	m := &mockPort{}
	var b bytes.Buffer
	if e := transfer(synthetic(), tracePort{m, &b}, nil); e != nil {
		t.Fatal(e)
	}
	if strings.Count(b.String(), " TX ") != 288 || !strings.Contains(b.String(), " RX ") {
		t.Fatal("incomplete trace")
	}
}

func TestLegacyName(t *testing.T) {
	for _, c := range []struct{ in, band, want string }{
		{"Tuerksat 42e VH", "VH", "Tuerksat42eVH-O"},
		{"Eutelsat 16e HL", "HL", "Eutelsat16eHL-O"},
		{"Eutelsat 16e HH", "HL", "Eutelsat16eHL-O"},
		{"Eutelsat 7e HL", "HL", "Eutelsat 7e HL-O"},
		{"Hispasat 30w VH", "VH", "Hispasat30wVH-O"},
	} {
		got, e := legacyName(c.in, c.band)
		if e != nil || got != c.want {
			t.Fatalf("%q: %q, %v; want %q", c.in, got, e, c.want)
		}
	}
}

func TestKnownRC1Migration(t *testing.T) {
	d := os.Getenv("MSK15_FIXTURE_DIR")
	if d == "" {
		t.Skip("optional local reference files")
	}
	for _, f := range []string{"GER4C_Sakuja290_RC1_TEST.hex", "GER4C_Sakuja290_RC1_OLD.hex", "GER4C_Sakuja290_RC1_Named.hex", "GER4C_SAKUJA290_RC1_O.hex"} {
		raw, e := os.ReadFile(filepath.Join(d, f))
		if os.IsNotExist(e) {
			t.Log("optional fixture absent:", f)
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		a, e := parse(raw)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.setLabel("Custom test"); e != nil {
			t.Fatal(e)
		}
		b, e := applyCatalog(a)
		if e != nil {
			t.Fatal(f, e)
		}
		if b.label() != a.label() {
			t.Fatal("label changed")
		}
		for i := 0; i < 32; i++ {
			if !bytes.Equal(a.block(i)[16:], b.block(i)[16:]) {
				t.Fatal("RF parameters changed", i)
			}
		}
		if c, e := applyCatalog(b); e != nil || c != b {
			t.Fatal("not idempotent", e)
		}
		if _, e := parse(b.data()); e != nil {
			t.Fatal(e)
		}
		v := b.tp(0)
		v.Freq = "11245"
		if e = b.edit(0, v); e != nil {
			t.Fatal(e)
		}
		if _, e := applyCatalog(b); e == nil {
			t.Fatal("custom RF edit accepted")
		}
	}
}
