// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
)

// i 24 byte delle impostazioni nei file di fabbrica del costruttore (RA89G; la
// RA89R ha gli stessi tranne il secondo, che è delle funzioni dei tasti)
const ra89gFab484 = "9673000200000000220003002590000401014000D61C0B00"

func ra89gRadio484(t *testing.T, id string) []byte {
	t.Helper()
	m := genByID[id]
	img := m.Fam.(ra89gFam).blankImg(m)
	b, err := hex.DecodeString(ra89gFab484)
	if err != nil || len(b) != ra89gSetLen {
		t.Fatal("riga di fabbrica sbagliata")
	}
	copy(img[ra89gSetAt:], b)
	return img
}

// 4.84: impostazioni di RA89G e RA89R: valori di fabbrica, ogni scelta scritta e
// riletta, nessun bit toccato fuori da quelli della voce
func TestRA89GImpostazioni484(t *testing.T) {
	fab := map[string]struct {
		val  string
		off  int
		mask byte
		n    int
	}{
		"squelch": {"5", 12, 0x1F, 10}, "beep": {"true", 13, 0x80, 2}, "tot": {"0", 14, 0x1F, 10}, "apo": {"0", 14, 0xE0, 4},
		"tail": {"1", 15, 0x1C, 5}, "roger": {"0", 15, 0xC0, 2}, "backlight": {"1", 16, 0x07, 8}, "display": {"0", 16, 0x30, 3},
		"scanmode": {"0", 16, 0xC0, 3}, "brightness": {"6", 20, 0x0F, 7}, "dualwatch": {"true", 20, 0x10, 2},
		"autolock": {"false", 20, 0x20, 2}, "voice": {"true", 20, 0x80, 2}, "voxsw": {"false", 21, 0x80, 2},
		"save": {"2", 22, 0x0C, 4}, "micgain": {"3", 10, 0x07, 8},
	}
	for _, id := range []string{"rt-ra89g", "rt-ra89r"} {
		m := genByID[id]
		blank := m.Fam.(ra89gFam).blankImg(m)
		if settingsFor(id, blank) != nil || !ra89gFresh(blank) || !settingsAvailable(id) {
			t.Fatalf("%s: impostazioni offerte in una scheda nuova, o non dichiarate", id)
		}
		img := ra89gRadio484(t, id)
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != len(fab) {
			t.Fatalf("%s: tabella delle impostazioni: %v", id, tb)
		}
		var all [ra89gSetLen]byte
		for i := range tb.Settings {
			d := &tb.Settings[i]
			w, ok := fab[d.Key]
			if !ok {
				t.Fatalf("voce non prevista: %s", d.Key)
			}
			if all[w.off]&w.mask != 0 {
				t.Errorf("%s: bit già usati da un'altra voce", d.Key)
			}
			all[w.off] |= w.mask
			if got, err := readSetting(d, img); err != nil || got != w.val {
				t.Errorf("%s %s: valore di fabbrica %q (%v), atteso %q", id, d.Key, got, err, w.val)
			}
			if d.Type == "list" && (len(d.Options) != w.n || len(d.ItOpts) != w.n) {
				t.Errorf("%s: %d scelte, attese %d", d.Key, len(d.Options), w.n)
			}
			vals := []string{"true", "false"}
			if d.Type == "list" {
				vals = d.Options
			}
			for _, v := range vals {
				mod := append([]byte{}, img...)
				if err := writeSetting(d, mod, v); err != nil {
					t.Fatalf("%s = %s: %v", d.Key, v, err)
				}
				if got, _ := readSetting(d, mod); got != v {
					t.Errorf("%s: scritto %s, riletto %s", d.Key, v, got)
				}
				mod[ra89gSetAt+w.off] = mod[ra89gSetAt+w.off]&^w.mask | img[ra89gSetAt+w.off]&w.mask
				if !bytes.Equal(mod, img) {
					t.Errorf("%s = %s: cambiati byte fuori dai bit della voce: %s", d.Key, v, diffRanges(img, mod))
				}
			}
		}
		// bit che nessuna voce tocca: tasti (0-1), luci e tempi del menu (2-3), canale
		// scelto (4), Bluetooth (7-9), schermate (12-13, 18), livello e ritardo del
		// VOX (21), blocco e allarme (22), meteo e segnalazione (23), caselle
		want := [ra89gSetLen]byte{10: 0x07, 12: 0x1F, 13: 0x80, 14: 0xFF, 15: 0xDC, 16: 0xF7, 20: 0xBF, 21: 0x80, 22: 0x0C}
		if all != want {
			t.Errorf("%s: bit coperti dalle voci: % X", id, all)
		}
	}
}

// 4.84, controprova con i file di fabbrica del costruttore (RA89G_ICF e
// RA89R_ICF = percorsi dei file .icf predefiniti; non sono nel pacchetto): ogni
// voce offerta ha nel file un valore che è fra le sue scelte
func TestRA89GImpostazioniFabbrica484(t *testing.T) {
	for id, env := range map[string]string{"rt-ra89g": "RA89G_ICF", "rt-ra89r": "RA89R_ICF"} {
		p := os.Getenv(env)
		if p == "" {
			t.Skip("servono RA89G_ICF e RA89R_ICF")
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		img := bytes.Repeat([]byte{0xFF}, ra89gSize)
		lines := strings.FieldsFunc(string(raw), func(r rune) bool { return r == '\r' || r == '\n' })
		for _, l := range lines[3:] {
			if len(l) < 6 {
				continue
			}
			a, e1 := strconv.ParseUint(l[:4], 16, 32)
			n, e2 := strconv.ParseUint(l[4:6], 16, 32)
			if e1 != nil || e2 != nil || len(l) < 6+2*int(n) || int(a)+int(n) > len(img) {
				continue
			}
			d, err := hex.DecodeString(l[6 : 6+2*int(n)])
			if err != nil {
				continue
			}
			copy(img[a:], d)
		}
		tb := settingsFor(id, img)
		if tb == nil {
			t.Fatalf("%s: memoria di fabbrica presa per una scheda nuova", id)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			v, err := readSetting(d, img)
			if err != nil {
				t.Errorf("%s, %s: %v", id, d.Key, err)
				continue
			}
			ok := v == "true" || v == "false"
			for _, o := range d.Options {
				ok = ok || o == v
			}
			if !ok || (d.Type == "list") == (v == "true" || v == "false") {
				t.Errorf("%s, %s: valore di fabbrica %q fuori dalle scelte", id, d.Key, v)
			}
			t.Logf("%s %s = %s", id, d.Key, v)
		}
	}
}
