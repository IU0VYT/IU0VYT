// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"os"
	"strings"
	"testing"
)

// TestHiramFfw463 (con IU0VYT_HIRAM_FFW = file hiram-tx.ffw scaricato da
// hiramfirmware.org; il file non è nel deposito): il file vero di Hiram passa
// tutti i controlli come firmware derivato senza firma, con le sue parti.
func TestHiramFfw463(t *testing.T) {
	path := os.Getenv("IU0VYT_HIRAM_FFW")
	if path == "" {
		t.Skip("IU0VYT_HIRAM_FFW non impostata")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := ffwParse(data, "")
	if err != nil {
		t.Fatal(err)
	}
	if !f.Unsigned || len(f.BTF) == 0 || len(f.Parts) == 0 {
		t.Fatalf("file di Hiram: senza firma %v, firmware %d byte, parti %d", f.Unsigned, len(f.BTF), len(f.Parts))
	}
	img := analyzeBJ9000("firmware.btf", "prova", f.BTF)
	ffwDescribe(&img.Info, f)
	if !img.Info.Valid || img.Info.Flavor != "ferrite" || !img.Info.Warnings || !strings.Contains(img.Info.Known, "derivato") {
		t.Fatalf("analisi: valido %v, tipo %q, %s", img.Info.Valid, img.Info.Flavor, img.Info.Known)
	}
	t.Logf("%s; parti %d; firmware %d byte", img.Info.Known, len(f.Parts), len(f.BTF))
}
