package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type tracePort struct {
	port io.ReadWriter
	log  io.Writer
}

func (t tracePort) Write(p []byte) (int, error) {
	n, e := t.port.Write(p)
	fmt.Fprintf(t.log, "%s TX %d/%d %X error=%v\n", time.Now().Format(time.RFC3339Nano), n, len(p), p[:n], e)
	return n, e
}
func (t tracePort) Read(p []byte) (int, error) {
	n, e := t.port.Read(p)
	fmt.Fprintf(t.log, "%s RX %d %X error=%v\n", time.Now().Format(time.RFC3339Nano), n, p[:n], e)
	return n, e
}

type settings struct {
	German bool
	Port   string
}

func configPath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(d, "Sakuja290", "MSK15", "settings.json")
}
func readSettings() settings {
	s := settings{German: true}
	b, e := os.ReadFile(configPath())
	if e == nil {
		if json.Unmarshal(b, &s) != nil {
			return settings{German: true}
		}
	}
	return s
}
func saveSettings(s settings) error {
	p := configPath()
	if p == "" {
		return fmt.Errorf("configuration directory unavailable")
	}
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	return os.WriteFile(p, b, 0600)
}
