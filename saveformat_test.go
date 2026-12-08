package main

import "testing"

func TestSavePath(t *testing.T) {
 for _, c := range []struct{path, ext string; ok bool}{
 {"custom.hex",".hex",true},
 {"custom.HEX",".hex",true},
 {"custom.msk15draft",".msk15draft",true},
 {"custom.hex.msk15draft",".msk15draft",false},
 {"custom.msk15draft.hex",".hex",false},
 {"custom.hex.hex",".hex",false},
 {"custom.hex",".msk15draft",false},
 {"custom.msk15draft",".hex",false},
 {".hex",".hex",false},
 } { if validSavePath(c.path,c.ext)!=c.ok { t.Errorf("wrong result for %q / %q",c.path,c.ext) } }
}
