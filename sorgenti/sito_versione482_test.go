// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSitoVersione482: i dati strutturati del sito (JSON-LD di docs/index.html
// e delle pagine tradotte, quando sono state generate) e i numeri di versione di riserva della pagina
// portano la versione del programma e la data della compilazione di
// versione.txt. Fino alla 4.81 erano rimasti alla 3.9.2: i motori di ricerca e
// le anteprime leggono quelli. Senza la cartella docs (pacchetto del programma)
// la prova si salta.
func TestSitoVersione482(t *testing.T) {
	pages, _ := filepath.Glob("../docs/*/index.html")
	pages = append([]string{"../docs/index.html"}, pages...)
	if _, err := os.Stat(pages[0]); err != nil {
		t.Skip("docs assente: ", err)
	}
	day := ""
	if b, err := os.ReadFile("../versione.txt"); err == nil {
		if m := regexp.MustCompile(`(?m)^compilazione=(\d{4}-\d{2}-\d{2})`).FindSubmatch(b); m != nil {
			day = string(m[1])
		}
	}
	if day == "" {
		t.Fatal("versione.txt senza la data di compilazione")
	}
	reVer := regexp.MustCompile(`"softwareVersion":\s*"([^"]*)"`)
	reDay := regexp.MustCompile(`"dateModified":\s*"([^"]*)"`)
	reJs := regexp.MustCompile(`class="[^"]*\bjs-ver\b[^"]*">([^<]*)<`)
	for _, p := range pages {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if m := reVer.FindStringSubmatch(s); m == nil || m[1] != appVersion {
			t.Errorf("%s: softwareVersion %v, attesa %s", p, m, appVersion)
		}
		if m := reDay.FindStringSubmatch(s); m == nil || m[1] != day {
			t.Errorf("%s: dateModified %v, attesa %s", p, m, day)
		}
		js := reJs.FindAllStringSubmatch(s, -1)
		if len(js) < 2 {
			t.Errorf("%s: numeri di versione di riserva trovati: %d", p, len(js))
		}
		for _, m := range js {
			if strings.TrimSpace(m[1]) != appVersion {
				t.Errorf("%s: versione di riserva %q, attesa %s", p, m[1], appVersion)
			}
		}
	}
}
