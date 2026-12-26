//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"testing"
)

// 4.89: password di programmazione delle Retevis RT68D, RT668D, P4 e P64 fra
// le impostazioni (dati 28-35 del blocco 2, byte 8 «attiva»).
func TestRT68DPassword489(t *testing.T) {
	at := rt68dOff[2]
	for _, id := range []string{"rt-rt68d", "rt-rt668d", "rt-p4", "rt-p64"} {
		m := genByID[id]
		f := m.Fam.(rt68dFam)
		img := rt68dRadio487(t)
		img[at+rt68dPwFlag] = rt68dPwOff
		tb := settingsFor(id, img)
		if tb == nil {
			t.Fatal(id, "nessuna tabella")
		}
		d := &tb.Settings[len(tb.Settings)-1]
		if d.Key != "progpw" || d.Group != "Password" || d.MaxLen != 8 {
			t.Fatalf("%s: ultima voce %s (%s, %d)", id, d.Key, d.Group, d.MaxLen)
		}
		if got, err := readSetting(d, img); err != nil || got != "" {
			t.Fatalf("%s: password di fabbrica %q (%v)", id, got, err)
		}
		// si scrive, il byte «attiva» segue il testo, il resto non cambia
		mod := append([]byte{}, img...)
		if err := writeSetting(d, mod, "1234"); err != nil {
			t.Fatal(err)
		}
		f.afterSettings(mod)
		if string(mod[at+28:at+36]) != "1234\xFF\xFF\xFF\xFF" || mod[at+8] != rt68dPwOn {
			t.Fatalf("%s: password scritta % X, attiva %02X", id, mod[at+28:at+36], mod[at+8])
		}
		if got, _ := readSetting(d, mod); got != "1234" {
			t.Fatalf("%s: riletta %q", id, got)
		}
		chk := append([]byte{}, mod...)
		copy(chk[at+28:], img[at+28:at+36])
		chk[at+8] = img[at+8]
		if !bytes.Equal(chk, img) {
			t.Fatalf("%s: cambiati byte fuori dalla password", id)
		}
		// otto cifre, poi tolta: torna come di fabbrica
		if err := writeSetting(d, mod, "00000009"); err != nil || string(mod[at+28:at+36]) != "00000009" {
			t.Fatalf("%s: otto cifre: %v", id, err)
		}
		if err := writeSetting(d, mod, ""); err != nil {
			t.Fatal(err)
		}
		f.afterSettings(mod)
		if !bytes.Equal(mod, img) {
			t.Fatalf("%s: tolta la password la memoria non torna com'era", id)
		}
		// una password attiva letta dalla radio resta attiva dopo un'altra modifica
		copy(mod[at+28:], "77")
		mod[at+8] = rt68dPwOn
		ref := append([]byte{}, mod...)
		if err := writeSetting(&tb.Settings[0], mod, "3"); err != nil {
			t.Fatal(err)
		}
		f.afterSettings(mod)
		ref[at+68] = 3
		if !bytes.Equal(mod, ref) {
			t.Fatalf("%s: la modifica dello squelch ha toccato la password", id)
		}
		for _, bad := range []string{"12a4", "123456789", "12 34"} {
			x := append([]byte{}, img...)
			if err := writeSetting(d, x, bad); err == nil {
				t.Errorf("%s: password %q accettata", id, bad)
			}
		}
		// scheda nuova, mai letta: niente tabella e nessun byte toccato
		blank := f.blankImg(m)
		ref = append([]byte{}, blank...)
		if f.afterSettings(blank); !bytes.Equal(blank, ref) || settingsFor(id, blank) != nil {
			t.Fatalf("%s: scheda nuova toccata", id)
		}
	}
}
