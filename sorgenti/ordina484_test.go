// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.84: il menu «Ordina» della scheda di una radio offriva solo frequenza, nome
// e tono, anche nelle radio che per ogni canale tengono zona, locatore o banchi
// (segnalazione di Daniele del 24/12/2026, scheda RT-950 Pro con Ferrite). Ora
// ha una voce per ogni dato del canale che la radio tiene davvero.

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// la prova vera è in Node (verifica/ordina/ordina.js); senza Node si salta
func TestOrdinaCanali484(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non disponibile")
	}
	out, err := exec.Command("node", "verifica/ordina/ordina.js").CombinedOutput()
	if err != nil || !strings.HasSuffix(strings.TrimSpace(string(out)), "OK") {
		t.Fatalf("ordinamento dei canali: %v\n%s", err, out)
	}
}

// il menu si costruisce dall'elenco comune e non ha più le tre voci fisse
func TestOrdinaMenu484(t *testing.T) {
	b, err := os.ReadFile("ui/radio.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "chanSortKinds(d).map(") {
		t.Fatal("ui/radio.js: il menu «Ordina» non usa chanSortKinds")
	}
	if strings.Contains(s, "this.sort('tone')") {
		t.Fatal("ui/radio.js: sono rimaste le voci fisse del menu «Ordina»")
	}
	u, err := os.ReadFile("ui/util.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"'czone'", "'loc'", "'banks'", "'mode'", "'power'", "'narrow'", "'scan'", "'rxTone'", "'tx'"} {
		if strings.Count(string(u), "key: "+k) != 1 || !strings.Contains(string(u), "case "+k+":") {
			t.Errorf("ui/util.js: la chiave %s manca nel menu o nel confronto", k)
		}
	}
}
