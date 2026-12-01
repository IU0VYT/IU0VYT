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

// 4.48 (decisione di Daniele del 24/11/2026): nei driver in cui il confronto con la
// password era solo del programma (la radio dà comunque il blocco che la contiene) una
// password già presente non ferma più né la lettura né la scrittura, e resta com'è.
// RT-13, RT-830 / RT-850, RT-69 GPS, RT-4D / RT-6D / RT-1000 Pro e la famiglia T17 PMR
// hanno la prova dentro la prova del loro driver; qui la Bajeton DM-5000 (password nei
// byte 0-11 del blocco 8, il primo dell'immagine).
func TestDM5000Password448(t *testing.T) {
	m := genByID["bj-dm5000"]
	if m == nil {
		t.Fatal("bj-dm5000: modello assente")
	}
	radio := bytes.Repeat([]byte{0xFF}, dm5kSize())
	pw := []byte("123456\x00\x00\x00\x00\x00\x00")
	copy(radio, pw)
	pwThrough447(t, m, m.Fam.(dm5kFam).emu(m, radio), 0, pw, func(mem []byte) {
		if err := m.Fam.Set(m, mem, 0, &Chan{Rx: 446006250, Tx: 446006250, Narrow: true, Scan: true, Name: "PROVA"}); err != nil {
			t.Fatal(err)
		}
	})
}
