// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.48: italiano rimasto nelle altre lingue (segnalazioni di VA7XHB e K4EET,
// 11/2026: «Type nella radios — Baofeng UV-5R», «Identificazione: the radio does
// not answer», «Lettura… 90%»). La traduzione a runtime (ui/i18n.js) perdeva i
// testi con un simbolo davanti, con la percentuale in coda e i titoli «testo —
// nome della radio». La prova usa Node; senza Node si salta.

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestI18nRuntime448(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non disponibile")
	}
	in := []string{
		"📻 Scrivi nella radio — Baofeng UV-5R",
		"📻 Leggi dalla radio — Baofeng UV-5R III",
		"📻 Leggi dalla radio — Bajeton BJ-9000 (firmware fino a 0.23: 960 canali)",
		"❌ Identificazione: la radio non risponde",
		"Lettura… 90%",
		"Scrittura… 12%",
		"⏹ Operazione annullata. Se la radio è rimasta in modalità programmazione, spegnila e riaccendila.",
		"❌ il file non contiene canali",
		"Scrittura: attendo che la radio sia di nuovo pronta…",
	}
	want := map[string][]string{"en": {
		"📻 Write to radio — Baofeng UV-5R",
		"📻 Read from radio — Baofeng UV-5R III",
		"📻 Read from radio — Bajeton BJ-9000 (firmware up to 0.23: 960 channels)",
		"❌ Identification: the radio does not answer",
		"Reading… 90%",
		"Writing… 12%",
		"⏹ Operation cancelled. If the radio has remained in programming mode, switch it off and on again.",
		"❌ the file contains no channels",
		"Writing: waiting for the radio to be ready again…",
	}}
	// parole italiane che non devono restare in nessuna lingua
	left := regexp.MustCompile(`(?i)\b(nella|dalla|scrivi|leggi|lettura|scrittura|identificazione|risponde|canali|attendo|spegnila)\b`)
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
		var got []string
		sc := bufio.NewScanner(strings.NewReader(string(out)))
		for sc.Scan() {
			got = append(got, sc.Text())
		}
		if len(got) != len(in) {
			t.Fatalf("%s: %d righe, attese %d", l, len(got), len(in))
		}
		for i, g := range got {
			if left.MatchString(g) {
				t.Errorf("%s: resta dell'italiano in «%s» (da «%s»)", l, g, in[i])
			}
			if w := want[l]; w != nil && g != w[i] {
				t.Errorf("%s: «%s» → «%s», atteso «%s»", l, in[i], g, w[i])
			}
		}
	}
}

// nessuna traduzione lunga può essere uguale al testo italiano (4.48: una nota
// delle impostazioni era rimasta in italiano in tutte le lingue)
func TestTraduzioniNonItaliane448(t *testing.T) {
	it := readLangTSV448(t, "it")
	words := regexp.MustCompile(`\b(della|sulla|senza|oppure|anche|quando|viene|nella|dalla|canali|scrittura|lettura)\b`)
	for _, l := range uiLangs {
		if l == "it" {
			continue
		}
		for k, v := range readLangTSV448(t, l) {
			if v == it[k] && len(v) > 40 && words.MatchString(v) {
				t.Errorf("%s: %s è rimasto in italiano: %.80s", l, k, v)
			}
		}
	}
}

func readLangTSV448(t *testing.T, l string) map[string]string {
	t.Helper()
	b, err := os.ReadFile("ui/lang/" + l + ".tsv")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.IndexByte(line, '\t'); i == 8 {
			m[line[:8]] = strings.TrimRight(line[9:], "\r")
		}
	}
	return m
}
