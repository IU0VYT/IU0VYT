// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestI18nRuntime482: difetto visto il 23/12/2026 rifacendo l'immagine della
// Home in inglese: nell'elenco delle marche («Baofeng, Bajeton, Abbree, Alinco,
// Ansoko…») compariva uno spazio davanti ad alcune virgole («Baofeng , Bajeton»).
// Dalla 4.80 la forma «larga» dei testi con parti variabili accettava la parte
// variabile attaccata alla parola («Baofeng {0}» con {0} = «,»); ora lo spazio
// può mancare solo quando dopo non c'è più niente. Si controlla in tutte le
// lingue che l'elenco esca senza spazi davanti alla punteggiatura e che i casi
// della 4.50 e della 4.80 (parti variabili vuote) continuino a tradursi.
func TestI18nRuntime482(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non disponibile")
	}
	brands := "Baofeng, Bajeton, Abbree, Alinco, Ansoko…"
	in := []string{
		brands,
		"Canali e frequenze letti e scritti via cavo, file compatibili con CHIRP. Galleria di 846 modelli di 64 marche (" + brands + ") con programmi e manuali ufficiali.",
		"Baofeng,", "Kenwood;", "Alinco:",
		"solo nelle posizioni libere",
		"Scrivi comunque i 3 ponti",
	}
	for _, l := range uiLangs {
		if l == "it" {
			continue
		}
		cmd := exec.Command("node", "verifica/i18n/tr.js", l)
		cmd.Stdin = strings.NewReader(strings.Join(in, "\n") + "\n")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
		if len(got) != len(in) {
			t.Fatalf("%s: %d righe, attese %d", l, len(got), len(in))
		}
		for k, g := range got[:5] {
			for _, bad := range []string{" ,", " ;", " :", " …"} {
				// il francese mette lo spazio davanti ai due punti e al punto e virgola nei suoi testi
				if strings.Contains(g, bad) && !(l == "fr" && k == 1 && bad != " ,") {
					t.Errorf("%s: spazio davanti alla punteggiatura in %q", l, g)
				}
			}
		}
		if got[0] != brands || !strings.Contains(got[1], brands) || got[2] != "Baofeng," {
			t.Errorf("%s: elenco delle marche cambiato: %q / %q / %q", l, got[0], got[1], got[2])
		}
		if got[1] == in[1] || got[5] == in[5] || got[6] == in[6] {
			t.Errorf("%s: testo rimasto in italiano: %q / %q / %q", l, got[1], got[5], got[6])
		}
	}
}
