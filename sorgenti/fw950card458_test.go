//go:build !windows

package main

// 4.58: Radtel RT-950 Pro, ogni scheda (originale, nicFW950, Ferrite) gestisce
// il proprio firmware: il file dice di quale firmware si tratta e le tre
// schede hanno tutte l'aggiornamento del firmware.

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRT950Flavor458(t *testing.T) {
	for _, c := range []struct{ known, name, want string }{
		{"", "RT_950Pro_V0.29_260617.BTF", "orig"},
		{"", "BJ9000_V0.29_260617.BTF", "orig"},
		{"", "nicfw950_v6.01.02.btf", "nicfw"},
		{"", "NICFW-950 beta.btf", "nicfw"},
		{"", "firmware.btf", ""},
		{"", "ferrite-0.9.btf", "ferrite"},
		{"", "rt950pro_flash_backup_restore.btf", "service"},
		{"", "recovery.btf", "service"},
		{"", "rt950pro_diagnostic3_airband.btf", "service"},
		// l'elenco dei file conosciuti vale più del nome
		{fwKnownKDH2["09495c8c172f7e38936c3ceea4d2b729ac8258e10103fa7b305a2591c4b3f217"], "RT_950Pro_V0.29.BTF", "nicfw"},
		{fwKnownKDH2["356df1517915f54f16667ae32d871ec1f0d8d315a8ad261a5ba60b4d9ecce424"], "nicfw950.btf", "service"},
		{fwKnownKDH2["e0365a5faa3ba01a9db4771523b08a7e27fa4037c69f10f01bcbe8d93d821048"], "x.btf", "service"},
		{fwKnownKDH2["05ada1ba704f9b4cbd5f2964a75dfbf56814f815f1c3b4cf0ad9448ee9e25046"], "nicfw950.btf", "service"},
		{fwKnownKDH2["33109a62b4c803800a0aef2ea81df246c274838fb46d41ea90111c9f9ade227e"], "nicfw.btf", "orig"},
		{fwKnownKDH2["53226024c9b4a782c85556a120afa5e690c132a85bf4048e59d2d193e5eaf272"], "x.btf", "orig"},
	} {
		if c.known == "" && c.want != "" && c.name == "x.btf" {
			t.Fatal("impronta sparita dall'elenco dei file conosciuti")
		}
		if got := rt950Flavor(c.known, c.name); got != c.want {
			t.Errorf("%q / %q: %q, atteso %q", c.known, c.name, got, c.want)
		}
	}
	// tutti i file conosciuti della RT-950 Pro hanno un tipo
	for h, k := range fwKnownKDH2 {
		if len(k) > 11 && k[:11] == "RT-950 Pro," && rt950Flavor(k, "") == "" {
			t.Errorf("file conosciuto senza tipo: %s %s", h[:8], k)
		}
	}
	// analisi del file: il tipo arriva nella scheda; la RT-950 senza «Pro» non ne ha
	b := fakeBJ9000(300000)
	for name, want := range map[string]string{"RT_950Pro_V0.29_260617.BTF": "orig", "nicfw950_v6.00.19d.btf": "nicfw", "sconosciuto.btf": ""} {
		i := analyzeBJ9000(name, "", b).Info
		if !i.Valid || i.Flavor != want || !slices.Contains(i.Models, "rtl-rt950pro-nicfw") || !slices.Contains(i.Models, "rtl-rt950pro-ferrite") || !slices.Contains(i.Models, "bj-9000") {
			t.Errorf("%s: %+v", name, i)
		}
	}
	// la copia di sicurezza letta dalla scheda nicFW950 o Ferrite non chiede la conferma scritta «altra radio»
	img := analyzeBJ9000("nicfw950_v6.00.19d.btf", "", b)
	for _, m := range []string{"rtl-rt950pro-nicfw", "rtl-rt950pro-ferrite", "bj-9000", "bj-9000-960"} {
		if fwOtherModel(&fwStartReq{Model: m}, img) {
			t.Errorf("%s trattata come un'altra radio", m)
		}
	}
	if !fwOtherModel(&fwStartReq{Model: "rtl-rt950"}, img) {
		t.Error("RT-950 senza «Pro» non distinta")
	}
	nb := append([]byte{}, b...)
	copy(nb[992:], "BT-9000     ")
	if i := analyzeBJ9000("nicfw950.btf", "", nb).Info; i.Flavor != "" || !slices.Equal(i.Models, []string{"rtl-rt950"}) {
		t.Errorf("RT-950 senza «Pro»: %+v", i)
	}
	// file .ffw: è Ferrite
	f, pub := ffwTestBase().make(t)
	ff, err := ffwParse(f, pub)
	if err != nil {
		t.Fatal(err)
	}
	fi := &analyzeBJ9000("firmware.btf", "", ff.BTF).Info
	ffwDescribe(fi, ff)
	if fi.Flavor != "ferrite" {
		t.Errorf("file .ffw: tipo %q", fi.Flavor)
	}
	// file per la prova dell'interfaccia
	if d := os.Getenv("IU0VYT_SCRIVI_FW458"); d != "" {
		for _, n := range []string{"RT_950Pro_V0.29_260617.BTF", "nicfw950_v6.00.19d.btf", "sconosciuto.btf", "rt950pro_flash_backup_restore.btf"} {
			_ = os.WriteFile(filepath.Join(d, n), b, 0o644)
		}
		_ = os.WriteFile(filepath.Join(d, "ferrite.ffw"), f, 0o644)
	}
}

// le tre schede della RT-950 Pro hanno ognuna il suo firmware, con driver diversi
func TestRT950Cards458(t *testing.T) {
	seen := map[string]string{}
	for _, c := range catalog {
		switch c.ID {
		case "rtl-rt-950-pro", "rtl-rt-950-pro-nicfw", "rtl-rt-950-pro-ferrite":
			if c.FW != "bj9000" || len(c.Drivers) == 0 {
				t.Errorf("%s: firmware %q, driver %v", c.ID, c.FW, c.Drivers)
				continue
			}
			if o, dup := seen[c.Drivers[0]]; dup {
				t.Errorf("%s e %s hanno lo stesso driver principale", c.ID, o)
			}
			seen[c.Drivers[0]] = c.ID
		}
	}
	if len(seen) != 3 {
		t.Fatalf("schede trovate: %v", seen)
	}
}
