package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const version = "0.3.0-beta.8"
const defaultLabel = "GER4C+ SAKUJA290"

type Image [288]string

func sum(s string) string {
	var x byte
	for i := range s {
		x ^= s[i]
	}
	return fmt.Sprintf("%02X", byte(0-x))
}
func prefix(i int) string {
	if i < 32 {
		return fmt.Sprintf("%04X", 0xD800+i*8)
	}
	return fmt.Sprintf("W%05X", 0xA0900+((i-32)/32)*0x2000+((i-32)%32)*8)
}
func parse(raw []byte) (Image, error) {
	var a Image
	s := strings.ReplaceAll(string(raw), "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	l := strings.Split(s, "\n")
	if len(l) != 288 {
		return a, fmt.Errorf("expected 288 records, got %d", len(l))
	}
	for i, v := range l {
		p := prefix(i)
		if len(v) != 24 || !strings.HasPrefix(v, p) || sum(v[:22]) != v[22:] {
			return a, fmt.Errorf("invalid record %d / checksum", i+1)
		}
		d := v[len(p):22]
		if i < 32 {
			if d[16:] != "  " {
				return a, fmt.Errorf("invalid header record %d", i+1)
			}
			d = d[:16]
		}
		if _, e := hex.DecodeString(d); e != nil || d != strings.ToUpper(d) {
			return a, fmt.Errorf("invalid hex record %d", i+1)
		}
		a[i] = v
	}
	if a[2][4:20] == "44524146542D4F4E" {
		return Image{}, fmt.Errorf("raw draft image is not a hardware HEX")
	}
	return a, nil
}
func (a Image) data() []byte { return []byte(strings.Join(a[:], "\r\n") + "\r\n") }
func dec(s string) []byte    { b, _ := hex.DecodeString(s); return b }
func enc(b []byte) string    { return strings.ToUpper(hex.EncodeToString(b)) }
func name(b []byte) string   { return strings.TrimRight(string(b), " \x00") }
func validName(s string) bool {
	if len(s) < 1 || len(s) > 16 {
		return false
	}
	for i := range s {
		if s[i] < 32 || s[i] > 126 {
			return false
		}
	}
	return true
}
func padded(s string) []byte  { return []byte(s + strings.Repeat(" ", 16-len(s))) }
func (a Image) label() string { return name(append(dec(a[0][4:20]), dec(a[1][4:20])...)) }
func (a *Image) setLabel(s string) error {
	if !validName(s) {
		return fmt.Errorf("name: 1–16 printable ASCII characters")
	}
	if s == a.label() {
		return nil
	}
	b := padded(s)
	for i := 0; i < 2; i++ {
		p := prefix(i) + enc(b[i*8:i*8+8]) + "  "
		a[i] = p + sum(p)
	}
	return nil
}

var rates = map[string]string{"22000": "40000000", "27500": "50000000", "30000": "57D04500", "24444": "47101C00", "9259": "1A60EF00", "11852": "22807A00", "20000": "3A802E00", "28000": "51507400", "21600": "3E10D600"}
var fecs = map[string]byte{"2/3": 2, "3/4": 4, "5/6": 8, "7/8": 16}

type Band struct {
	lo   int
	code byte
}

var bands = map[string]Band{"VL": {9750, 0x24}, "HL": {9750, 0x64}, "VH": {10600, 0xA4}, "HH": {10600, 0xE4}}

func get16(b []byte, i int) int { return int(b[i])*256 + int(b[i+1]) }
func put16(b []byte, i, n int)  { b[i] = byte(n >> 8); b[i+1] = byte(n) }
func (a Image) block(i int) []byte {
	b := make([]byte, 0, 64)
	for j := 0; j < 8; j++ {
		b = append(b, dec(a[32+i*8+j][6:22])...)
	}
	return b
}

type TP struct {
	Name, Band, Freq, Rate, FEC string
	Empty, Locked               bool
}

func (a Image) tp(i int) TP {
	b := a.block(i)
	if bytes.Equal(b, bytes.Repeat([]byte{255}, 64)) {
		return TP{Empty: true, Locked: true}
	}
	t := TP{Name: name(b[:16]), Freq: strconv.Itoa(get16(b, 36))}
	for k, v := range rates {
		if enc(b[25:29]) == v {
			t.Rate = k
		}
	}
	for k, v := range fecs {
		if b[34] == v {
			t.FEC = k
		}
	}
	for k, v := range bands {
		if get16(b, 38) == v.lo && b[42] == v.code {
			t.Band = k
		}
	}
	t.Locked = t.Band == "" || t.Rate == "" || t.FEC == ""
	return t
}
func (a *Image) edit(i int, t TP) error {
	if i < 0 || i >= 32 {
		return fmt.Errorf("invalid slot")
	}
	old := a.tp(i)
	if old.Locked {
		return fmt.Errorf("slot locked")
	}
	if t == old {
		return nil
	}
	band, ok := bands[t.Band]
	r, rok := rates[t.Rate]
	f, fok := fecs[t.FEC]
	n, e := strconv.Atoi(t.Freq)
	if !validName(t.Name) || !ok || !rok || !fok || e != nil || n < 10700 || n > 12750 || (n < 11700) != strings.HasSuffix(t.Band, "L") {
		return fmt.Errorf("invalid name, frequency/band, symbol rate or FEC")
	}
	b := a.block(i)
	if t.Name != old.Name {
		copy(b[:16], padded(t.Name))
	}
	copy(b[25:29], dec(r))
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

// Copy a known record without inventing undocumented control bytes.
func (a *Image) cloneSlot(dst, src int) error {
	if dst < 0 || dst >= 32 || src < 0 || src >= 32 || dst == src {
		return fmt.Errorf("invalid slot")
	}
	if !a.tp(dst).Empty || a.tp(src).Locked {
		return fmt.Errorf("requires empty destination and supported template")
	}
	b := a.block(src)
	for j := 0; j < 8; j++ {
		k := 32 + dst*8 + j
		p := prefix(k) + enc(b[j*8:j*8+8])
		a[k] = p + sum(p)
	}
	return nil
}
func (a *Image) clearSlot(i int) error {
	if i < 0 || i >= 32 || a.tp(i).Locked {
		return fmt.Errorf("slot locked")
	}
	for j := 0; j < 8; j++ {
		k := 32 + i*8 + j
		p := prefix(k) + "FFFFFFFFFFFFFFFF"
		a[k] = p + sum(p)
	}
	return nil
}
func frame(line string) []byte { return []byte("\x02" + line + "\x03") }

// The legacy loader accepts ACK (0x06) followed by a response whose bytes 2..22 echo the request.
// Require the entire 26-byte response. Do not assume its unverified trailer format.
func checkReply(tx, rx []byte) bool {
	return len(tx) == 26 && len(rx) == 26 && rx[0] == 6 && bytes.Equal(rx[2:23], tx[2:23])
}
func transfer(a Image, port io.ReadWriter, progress func(int)) error {
	if _, e := parse(a.data()); e != nil {
		return e
	}
	for i, line := range a {
		tx := frame(line)
		n, e := port.Write(tx)
		if e != nil || n != len(tx) {
			return fmt.Errorf("record %d: write failed (%d bytes): %v", i+1, n, e)
		}
		rx := make([]byte, 26)
		if _, e = io.ReadFull(port, rx); e != nil {
			return fmt.Errorf("record %d: response: %w", i+1, e)
		}
		if !checkReply(tx, rx) {
			return fmt.Errorf("record %d: unexpected response %X", i+1, rx)
		}
		if progress != nil {
			progress(i + 1)
		}
	}
	return nil
}
