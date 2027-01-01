package main

import (
	"io/fs"
	"strings"
)

var bios = map[string][]string{
	"PS":     {"PSXONPSP660.bin", "scph101.bin", "scph7001.bin", "scph5501.bin", "scph1001.bin"},
	"PCECD":  {"syscard3.pce"},
	"SEGACD": {"bios_CD_U.bin", "bios_CD_E.bin", "bios_CD_J.bin"},
}

func missing(card fs.FS, system string) string {
	for _, name := range bios[system] {
		if f, e := fs.Stat(card, "BIOS/"+name); e == nil && f.Mode().IsRegular() && f.Size() > 0 {
			return ""
		}
	}
	return strings.Join(bios[system], ", ")
}
