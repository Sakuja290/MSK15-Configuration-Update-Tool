package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func synthetic() Image {
	var a Image
	for i := range a {
		p := prefix(i) + "FFFFFFFFFFFFFFFF"
		if i < 32 {
			p += "  "
		}
		a[i] = p + sum(p)
	}
	_ = a.setLabel("Synthetic test")
	return a
}
func TestLabel(t *testing.T) {
	a := synthetic()
	for _, s := range []string{"GER 4C+Sakuja290", "GER4C+HERMANN"} {
		b := a
		if e := b.setLabel(s); e != nil {
			t.Fatal(e)
		}
		if b.label() != s {
			t.Fatal(b.label())
		}
		if _, e := parse(b.data()); e != nil {
			t.Fatal(e)
		}
		for i := 2; i < 288; i++ {
			if a[i] != b[i] {
				t.Fatal("changed other data")
			}
		}
	}
	for _, s := range []string{"", "12345678901234567", "Ä"} {
		if a.setLabel(s) == nil {
			t.Fatal("accepted invalid name")
		}
	}
}
func TestParse(t *testing.T) {
	a := synthetic()
	if b, e := parse(a.data()); e != nil || b != a {
		t.Fatal(e)
	}
	b := a
	b[4] = b[4][:22] + "00"
	if _, e := parse(b.data()); e == nil {
		t.Fatal("accepted corrupt data")
	}
	b = a
	b[1] = a[0]
	if _, e := parse(b.data()); e == nil {
		t.Fatal("accepted wrong address")
	}
}

type mockPort struct {
	writes       int
	reply        []byte
	fail         int
	truncate     bool
	mismatch     bool
	partialWrite bool
}

func (m *mockPort) Write(p []byte) (int, error) {
	m.writes++
	if len(p) != 26 || p[0] != 2 || p[25] != 3 {
		return 0, io.ErrUnexpectedEOF
	}
	m.reply = append([]byte(nil), p...)
	m.reply[0] = 6
	if m.writes == m.fail {
		if m.partialWrite {
			return 10, nil
		}
		if m.truncate {
			m.reply = m.reply[:3]
		} else if m.mismatch {
			m.reply[5] ^= 1
		} else {
			m.reply[0] = 0x15
		}
	}
	return len(p), nil
}
func (m *mockPort) Read(p []byte) (int, error) {
	if len(m.reply) == 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > 7 {
		n = 7
	}
	if n > len(m.reply) {
		n = len(m.reply)
	}
	copy(p, m.reply[:n])
	m.reply = m.reply[n:]
	return n, nil
}
func TestTransfer(t *testing.T) {
	a := synthetic()
	m := &mockPort{}
	last := 0
	if e := transfer(a, m, func(i int) { last = i }); e != nil || m.writes != 288 || last != 288 {
		t.Fatalf("%v writes=%d done=%d", e, m.writes, last)
	}
	for _, p := range []*mockPort{{fail: 3}, {fail: 3, truncate: true}, {fail: 3, mismatch: true}, {fail: 3, partialWrite: true}} {
		last = 0
		if e := transfer(a, p, func(i int) { last = i }); e == nil || p.writes != 3 || last != 2 {
			t.Fatalf("failed to abort: %v", e)
		}
	}
}
func TestRealFiles(t *testing.T) {
	dir := os.Getenv("MSK15_FIXTURE_DIR")
	if dir == "" {
		t.Skip("optional local reference files not distributed")
	}
	for _, file := range []string{"Germany 3 V.hex", "Germany4C.Hex", "Germany5A_Astra_TEST2.Hex"} {
		raw, e := os.ReadFile(filepath.Join(dir, file))
		if e != nil {
			t.Fatal(e)
		}
		a, e := parse(raw)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(raw, a.data()) {
			t.Fatal("roundtrip mismatch", file)
		}
		b := a
		for i := 0; i < 32; i++ {
			v := a.tp(i)
			if v.Locked {
				continue
			}
			if e = b.edit(i, v); e != nil {
				t.Fatal(e)
			}
		}
		if a != b {
			t.Fatal("unchanged transponder changed bytes")
		}
		b = a
		v := b.tp(0)
		v.Name = "TEST HL"
		if e = b.edit(0, v); e != nil {
			t.Fatal(e)
		}
		if b.tp(0) != v {
			t.Fatal("edit decode mismatch")
		}
		for i := range a {
			if i < 32 || i >= 40 {
				if a[i] != b[i] {
					t.Fatal("changed wrong slot")
				}
			}
		}
		if _, e = parse(b.data()); e != nil {
			t.Fatal(e)
		}
		t.Log(file, a.label(), a.tp(0))
	}
}

func TestCloneAndClear(t *testing.T) {
	a := synthetic()
	b := make([]byte, 64)
	copy(b[:16], padded("Test HL"))
	copy(b[25:29], dec(rates["22000"]))
	b[34] = 8
	put16(b, 36, 11244)
	put16(b, 38, 9750)
	b[42] = 0x64
	for j := 0; j < 8; j++ {
		k := 32 + j
		p := prefix(k) + enc(b[j*8:j*8+8])
		a[k] = p + sum(p)
	}
	original := a
	if e := a.cloneSlot(31, 0); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a.block(31), a.block(0)) {
		t.Fatal("clone data mismatch")
	}
	v := a.tp(31)
	v.Name = "Custom 13e VH"
	v.Band = "VH"
	v.Freq = "11881"
	v.Rate = "27500"
	v.FEC = "3/4"
	if e := a.edit(31, v); e != nil || a.tp(31) != v {
		t.Fatal(e)
	}
	if _, e := parse(a.data()); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 280; i++ {
		if a[i] != original[i] {
			t.Fatal("unexpected modification", i)
		}
	}
	if e := a.cloneSlot(31, 0); e == nil {
		t.Fatal("overwrote populated slot")
	}
	if e := a.clearSlot(31); e != nil || a != original {
		t.Fatal("clear failed", e)
	}
}
