package main

import (
	"bytes"
	"fmt"
	"strconv"
)

// Build the observed configuration format from editable fields, not from an
// embedded manufacturer image. The opaque interoperability constants below
// are limited to the values observed in compatible lists. Their semantics
// are not fully established; the catalog output was tested on a physical MSK 15.
func generateHEX(d Draft) (Image, error) {
	var a Image
	if e := d.validate(); e != nil {
		return a, e
	}
	header := bytes.Repeat([]byte{0xff}, 256)
	copy(header[:16], padded(d.Label))
	header[16] = 6
	for i, n := range []int{9750, 10000, 10500, 10750, 11250, 11300} {
		put16(header, 224+i*2, n)
	}
	clear(header[236:])
	for i := 0; i < 32; i++ {
		p := prefix(i) + enc(header[i*8:i*8+8]) + "  "
		a[i] = p + sum(p)
	}
	for i, t := range d.Slots {
		b := bytes.Repeat([]byte{0xff}, 64)
		if t != (TP{}) {
			copy(b[:16], padded(t.Name))
			copy(b[16:25], []byte{0xa5, 0xf8, 0x50, 0x72, 0x53, 0x96, 0xd6, 0x31, 0x14})
			// Preserve the observed position-specific variant for reference parity.
			switch i + 1 {
			case 6, 8, 15, 19:
				b[23] = 0xf1
			}
			copy(b[25:29], dec(rates[t.Rate]))
			copy(b[29:34], []byte{30, 20, 15, 9, 5})
			b[34] = fecs[t.FEC]
			b[35] = 25
			n, _ := strconv.Atoi(t.Freq)
			band := bands[t.Band]
			put16(b, 36, n)
			put16(b, 38, band.lo)
			b[40], b[41], b[42] = 8, 186, band.code
		}
		for j := 0; j < 8; j++ {
			k := 32 + i*8 + j
			p := prefix(k) + enc(b[j*8:j*8+8])
			a[k] = p + sum(p)
		}
	}
	return parse(a.data())
}

// Reopen a generated image in the flexible editor only if regeneration is
// byte-identical. Unknown imported bytes must never be silently discarded.
func generatedDraft(a Image) (Draft, bool) {
	d := blankDraft()
	d.Label = a.label()
	for i := range d.Slots {
		t := a.tp(i)
		if t.Empty {
			continue
		}
		if t.Locked {
			return Draft{}, false
		}
		d.Slots[i] = t
	}
	b, e := generateHEX(d)
	return d, e == nil && a == b
}
func programmableImage(a Image) error {
	for i := 0; i < 32; i++ {
		if !a.tp(i).Empty {
			return nil
		}
	}
	return fmt.Errorf("empty list: add at least one transponder before programming")
}
