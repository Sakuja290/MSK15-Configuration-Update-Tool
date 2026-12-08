package main

import (
	"path/filepath"
	"strings"
)

func validSavePath(path, ext string) bool {
	name := strings.ToLower(filepath.Base(path))
	ext = strings.ToLower(ext)
	if !strings.HasSuffix(name, ext) {
		return false
	}
	stem := strings.TrimSuffix(name, ext)
	return stem != "" && !strings.HasSuffix(stem, ".hex") && !strings.HasSuffix(stem, ".msk15draft")
}
