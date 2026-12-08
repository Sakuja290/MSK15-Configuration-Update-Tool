//go:build windows

package main

import (
	"fmt"
	"io"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")
var getState = k32.NewProc("GetCommState")
var setState = k32.NewProc("SetCommState")
var setTimeout = k32.NewProc("SetCommTimeouts")
var purge = k32.NewProc("PurgeComm")
var queryDevice = k32.NewProc("QueryDosDeviceW")

type dcb struct {
	Length, Baud, Flags                                      uint32
	Reserved, XonLim, XoffLim                                uint16
	ByteSize, Parity, StopBits, Xon, Xoff, Error, EOF, Event byte
	Reserved1                                                uint16
}
type timeouts struct{ Interval, ReadMultiplier, ReadConstant, WriteMultiplier, WriteConstant uint32 }
type serial struct{ h syscall.Handle }

func winOK(p *syscall.LazyProc, args ...uintptr) error {
	r, _, e := p.Call(args...)
	if r == 0 {
		return fmt.Errorf("%s: %v", p.Name, e)
	}
	return nil
}
func openSerial(n string) (*serial, error) {
	p, e := syscall.UTF16PtrFromString(`\\.\` + n)
	if e != nil {
		return nil, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, e
	}
	s := &serial{h}
	fail := func(e error) (*serial, error) { s.Close(); return nil, e }
	d := dcb{Length: uint32(unsafe.Sizeof(dcb{}))}
	defer runtime.KeepAlive(&d)
	if e = winOK(getState, uintptr(h), uintptr(unsafe.Pointer(&d))); e != nil {
		return fail(e)
	}
	d.Baud = 57600
	d.ByteSize = 8
	d.Parity = 0
	d.StopBits = 0
	d.Flags |= 1
	d.Flags &^= 2
	if e = winOK(setState, uintptr(h), uintptr(unsafe.Pointer(&d))); e != nil {
		return fail(e)
	}
	t := timeouts{50, 0, 1000, 0, 1000}
	defer runtime.KeepAlive(&t)
	if e = winOK(setTimeout, uintptr(h), uintptr(unsafe.Pointer(&t))); e != nil {
		return fail(e)
	}
	if e = winOK(purge, uintptr(h), 8); e != nil {
		return fail(e)
	}
	return s, nil
}
func (s *serial) Close() { syscall.CloseHandle(s.h) }
func (s *serial) Write(p []byte) (int, error) {
	var n uint32
	e := syscall.WriteFile(s.h, p, &n, nil)
	return int(n), e
}
func (s *serial) Read(p []byte) (int, error) {
	var n uint32
	start := time.Now()
	for {
		e := syscall.ReadFile(s.h, p, &n, nil)
		if e != nil {
			return int(n), e
		}
		if n != 0 {
			return int(n), nil
		}
		if time.Since(start) >= time.Second {
			return 0, io.ErrUnexpectedEOF
		}
	}
}
func ports() []string {
	var out []string
	for i := 1; i <= 256; i++ {
		n := fmt.Sprintf("COM%d", i)
		p, _ := syscall.UTF16PtrFromString(n)
		b := make([]uint16, 4096)
		r, _, _ := queryDevice.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
		runtime.KeepAlive(p)
		runtime.KeepAlive(b)
		if r != 0 {
			out = append(out, n)
		}
	}
	return out
}

func portPath(n string) string {
	p, e := syscall.UTF16PtrFromString(n)
	if e != nil {
		return ""
	}
	b := make([]uint16, 4096)
	r, _, _ := queryDevice.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	runtime.KeepAlive(p)
	runtime.KeepAlive(b)
	if r == 0 {
		return "Unavailable / Nicht verfügbar"
	}
	return syscall.UTF16ToString(b)
}
func accessPort(n string) error {
	p, e := syscall.UTF16PtrFromString(`\\.\` + n)
	if e != nil {
		return e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return e
	}
	return syscall.CloseHandle(h)
}
