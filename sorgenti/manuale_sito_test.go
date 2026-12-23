// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// TestManualiCollegamenti (4.80): i manuali utente in PDF sono allegati alle release
// stabili (non stanno nel repository). Sito e README devono portare all'indirizzo fisso
// dell'ultima release stabile, lo stesso usato dal programma: manuale italiano per
// l'italiano, inglese per tutte le altre lingue. Nel repository non devono esserci PDF
// dei manuali. Gira anche su Windows; se la cartella principale non c'è (sorgenti
// copiati da soli) la prova si salta.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManualiCollegamenti(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "docs", "index.html")); err != nil {
		t.Skip("cartella del sito non presente (sorgenti copiati da soli)")
	}
	it, en := manualURL("it"), manualURL("en")
	need := func(p, want, not string) {
		b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(p)))
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s: manca il collegamento a %s", p, want)
		}
		if strings.Contains(string(b), not) {
			t.Errorf("%s: c'è il collegamento al manuale dell'altra lingua (%s)", p, not)
		}
	}
	need("docs/index.html", it, en)
	need("README.it.md", it, en)
	need("README.md", en, it)
	need("sito/lang/it.tsv", it, en)
	for _, l := range uiLangs {
		if l == "it" {
			continue
		}
		need("lingue/"+l+"/README.md", en, it)
		need("sito/lang/"+l+".tsv", en, it)
	}
	// i PDF non vanno nel repository: pesano circa 10 MB a ogni versione
	if m, _ := filepath.Glob(filepath.Join("..", "docs", "manuale", "*", "*.pdf")); len(m) > 0 {
		t.Errorf("manuali in PDF nel repository (%v): vanno allegati alla release stabile", m)
	}
}
