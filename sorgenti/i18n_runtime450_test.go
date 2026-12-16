// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.50: testi con le ultime parti variabili vuote (segnalazione di un utente del
// 30/11/2026: «No radio recognised after 175 attempts (0 s). La radio non ha
// risposto a nessun protocollo.»). In nessuna lingua deve restare dell'italiano.

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestI18nRuntime450(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non disponibile")
	}
	in := []string{
		"Nessuna radio riconosciuta dopo 175 tentativi (0 s). La radio non ha risposto a nessun protocollo.",
		"Nessuna radio riconosciuta dopo 12 tentativi (40 s). La radio ha risposto, ma con nessuno dei protocolli la lettura è andata a buon fine: vedi i dettagli. Se è spenta, accendila e ripeti la ricerca; se è accesa, spegnila e riaccendila.",
	}
	wantEn := "No radio recognised after 175 attempts (0 s). The radio did not respond to any protocol."
	left := regexp.MustCompile(`(?i)\b(nessuna|nessun|radio non|risposto|tentativi|protocollo|protocolli|lettura|accendila|spegnila)\b`)
	for _, l := range uiLangs {
		if l == "it" {
			continue
		}
		cmd := exec.Command("node", "verifica/i18n/tr.js", "ui", l)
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
			if left.MatchString(g) {
				t.Errorf("%s: resta dell'italiano in %q", l, g)
			}
			if strings.Contains(g, "  ") || strings.HasSuffix(g, " ") {
				t.Errorf("%s: spazi doppi o in coda in %q", l, g)
			}
			if l == "en" && i == 0 && g != wantEn {
				t.Errorf("en: %q, atteso %q", g, wantEn)
			}
		}
	}
}
