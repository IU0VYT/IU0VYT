//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// le liste D-STAR lette dal programma sono quelle che mostra CHIRP (get_settings)
const id31ListsPy = `
import builtins, json, logging, sys
builtins._ = lambda s: s
logging.disable(logging.CRITICAL)
sys.path.insert(0, sys.argv[1])
from chirp import directory
import chirp.drivers.id31, chirp.drivers.id51, chirp.drivers.id51plus
r = [c for c in directory.DRV_TO_RADIO.values() if c.__name__ == sys.argv[2]][0](sys.argv[3])
out = {}
for top in r.get_settings():
    for g in top:
        out[g.get_name()] = [str(e.value) for e in g]
print(json.dumps(out))
`

func TestID31ListeComeChirp477(t *testing.T) {
	// senza immagine: solo le sei righe MYCALL vuote e la nota
	if tb := settingsFor("ic-id51plus", nil); tb == nil || len(tb.Settings) != 7 {
		t.Fatalf("tabella senza immagine: %+v", tb)
	}
	if got := id31CallText(id31Call("IU0VYT B")); got != "IU0VYT B" {
		t.Fatalf("nominativo impacchettato: %q", got)
	}
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("serve CHIRP_DIR")
	}
	for kind, f := range map[string][2]string{"ic-id31": {"ID31Radio", "Icom_ID-31A.img"}, "ic-id51": {"ID51Radio", "Icom_ID-51.img"},
		"ic-id51plus": {"ID51PLUSRadio", "Icom_ID-51_Plus.img"}, "ic-id51plus2": {"ID51PLUS2Radio", "Icom_ID-51_Plus2.img"}} {
		path := filepath.Join(dir, "tests", "images", f[1])
		img, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := exec.Command("python3", "-c", id31ListsPy, dir, f[0], path).Output()
		if err != nil {
			t.Fatalf("%s: CHIRP: %v", kind, err)
		}
		var want map[string][]string
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		ur, rpt, my, ok := id31CallLists(kind, img)
		if !ok {
			t.Fatalf("%s: liste non lette", kind)
		}
		full := 0
		for name, got := range map[string][]string{"urcall_list": ur, "repeater_call_list": rpt, "mycall_list": my} {
			w := want[name]
			if len(w) != len(got) {
				t.Errorf("%s %s: %d voci, CHIRP ne ha %d", kind, name, len(got), len(w))
				continue
			}
			for i := range w {
				if trimR(w[i]) != got[i] {
					t.Errorf("%s %s[%d]: %q, CHIRP %q", kind, name, i, got[i], w[i])
					break
				}
				if got[i] != "" {
					full++
				}
			}
		}
		// la finestra: nota + 6 MYCALL + le sole righe piene delle altre due liste
		tb := settingsFor(kind, img)
		myFull := 0
		for _, c := range my {
			if c != "" {
				myFull++
			}
		}
		if n := 1 + 6 + full - myFull; len(tb.Settings) != n {
			t.Errorf("%s: %d voci nella finestra, attese %d", kind, len(tb.Settings), n)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			if d.Type != "info" {
				t.Errorf("%s %s: non è di sola lettura", kind, d.Key)
			}
			if err := writeSetting(d, img, "X"); err == nil {
				t.Errorf("%s %s: scrittura accettata", kind, d.Key)
			}
		}
		t.Log(kind, strconv.Itoa(len(tb.Settings)), "voci")
	}
}

func trimR(s string) string {
	for len(s) > 0 && s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	return s
}
