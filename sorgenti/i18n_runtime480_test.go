// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.80: testi che restavano in italiano nelle altre lingue (visti nelle schermate del
// manuale in inglese): parole da sole dentro una frase composta («1 tentativo»,
// «Regione: tutte ▾», «8 ponti»), parte variabile vuota in coda al primo pezzo («solo
// nelle posizioni libere»), spazio perso prima di una parentesi, frasi con il punto
// messo dal testo che le contiene. I testi sono quelli che l'interfaccia mette nei
// singoli elementi della pagina.

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestI18nRuntime480(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non disponibile")
	}
	// testo italiano -> traduzione inglese attesa
	cases := [][2]string{
		{"Radioamatoriale — trovata in 3 s dopo 1 tentativo.", "Amateur radio — found in 3 s after 1 attempt."},
		{"Radioamatoriale — trovata in 12 s dopo 4 tentativi.", "Amateur radio — found in 12 s after 4 attempts."},
		{"Regione: tutte ▾", "Region: all ▾"},
		{"Provincia: tutte ▾", "Province: all ▾"},
		{"Rete: tutte ▾", "Network: all ▾"},
		{"Bande", "Bands"},
		{"canali", "channels"},
		{"7 canali", "7 channels"},
		{"1 canale", "1 channel"},
		{"1 canale scritto nella Bajeton BJ-9000", "1 channel written to the Bajeton BJ-9000"},
		{"2 canali scritti nella Bajeton BJ-9000", "2 channels written to the Bajeton BJ-9000"},
		{"solo nelle posizioni libere", "only in the free positions"},
		{"solo nelle posizioni libere (se la zona si riempie si prosegue nelle zone successive)", "only in the free positions (if the zone fills up it continues in the following zones)"},
		{"1 ponte", "1 repeater"},
		{"8 ponti", "8 repeaters"},
		{"7 ponti sono compatibili.", "7 repeaters are compatible."},
		{"1 ponte è compatibile.", "1 repeater is compatible."},
		{"ponte solo digitale (DMR): la radio è solo analogica", "digital-only repeater (DMR): the radio is analog only"},
		{"Invia solo i 7 compatibili", "Send only the 7 compatible ones"},
		{"Invia solo il ponte utilizzabile", "Send only the usable repeater"},
		{"Scrivi comunque i 3 ponti", "Write the 3 repeaters anyway"},
		{"Hai scelto: Bajeton BJ-8300 (8300)", "You chose: Bajeton BJ-8300 (8300)"},
		{"Insieme ai canali vengono scritte anche le impostazioni generali contenute nel file aperto (menu, VFO, DTMF…). Per non cambiarle, prima leggi la radio (o apri il file salvato da essa) e poi modifica i canali.",
			"Together with the channels, the general settings contained in the open file are also written (menus, VFO, DTMF…). To keep them unchanged, first read the radio (or open the file saved from it) and then edit the channels."},
		{"? Aiuto", "? Help"},
	}
	var in []string
	for _, c := range cases {
		in = append(in, c[0])
	}
	left := regexp.MustCompile(`(?i)\b(tentativ[oi]|tutte|canal[ei]|pont[ei]|scritt[oi]|nella|posizioni|libere|sono|compatibil[ei]|utilizzabil[ei]|solo|scelto|trovata|dopo|aiuto)\b`)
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
		for i, g := range got {
			// «solo», «sono»… sono parole anche di altre lingue (spagnolo, portoghese): il
			// controllo delle parole vale per le lingue in cui non esistono
			if l != "es" && l != "pt" && left.MatchString(g) {
				t.Errorf("%s: resta dell'italiano in %q", l, g)
			}
			if g == in[i] && in[i] != "Bande" {
				t.Errorf("%s: non tradotto %q", l, g)
			}
			if strings.Contains(g, "  ") || strings.HasSuffix(g, " ") {
				t.Errorf("%s: spazi doppi o in coda in %q", l, g)
			}
			if l == "en" && g != cases[i][1] {
				t.Errorf("en: %q, atteso %q", g, cases[i][1])
			}
		}
	}
}
