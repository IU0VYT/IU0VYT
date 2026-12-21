//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
)

// OpenGD77 (4.71): posizione del ponte nel canale. Byte attesi calcolati a mano
// dalla descrizione di qdmr: segno nel bit 23, gradi nei bit 15-22,
// decimillesimi nei bit 0-14; latitudine in 0x1A, 0x1C, 0x1D, longitudine in
// 0x1E, 0x1F, 0x24; bit 3 del byte 0x26 = «ha una posizione».
func TestOgd77Posizione471(t *testing.T) {
	for _, id := range []string{"ogd77", "ogd77-uv380"} {
		m := genByID[id]
		f := m.Fam.(ogdFam)
		if !m.def().ChanLoc {
			t.Fatalf("%s: colonna del locatore non offerta", id)
		}
		img := ogdTestImg()
		c := &Chan{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0", Scan: true, Loc: "41.8958, -74.006"}
		if err := f.Set(m, img, 0, c); err != nil {
			t.Fatal(err)
		}
		r := img[0x3780+16:][:56]
		// 41,8958 → 41<<15 | 8958 = 0x14A2FE; -74,0060 → 1<<23 | 74<<15 | 60 = 0xA5003C
		if r[0x1A] != 0xFE || r[0x1C] != 0xA2 || r[0x1D] != 0x14 || r[0x1E] != 0x3C || r[0x1F] != 0x00 || r[0x24] != 0xA5 || r[0x26]&8 == 0 {
			t.Fatalf("%s: byte della posizione: % X", id, r[0x1A:0x27])
		}
		if r[0x1B] != 0 || r[0x19] != 9 {
			t.Fatalf("%s: toccati i byte vicini: % X", id, r[0x19:0x1C])
		}
		if g := f.Get(m, img, 0); g == nil || g.Loc != "41.8958, -74.0060" {
			t.Fatalf("%s: riletto %+v", id, g)
		}
		// un locatore: si rilegge uguale, e riscrivere il canale letto non cambia i byte
		c.Loc = "jn61fv"
		if err := f.Set(m, img, 0, c); err != nil {
			t.Fatal(err)
		}
		g := f.Get(m, img, 0)
		if g.Loc != "JN61FV" {
			t.Fatalf("%s: locatore riletto %q", id, g.Loc)
		}
		before := append([]byte{}, r...)
		if err := f.Set(m, img, 0, g); err != nil || !bytes.Equal(before, r) {
			t.Fatalf("%s: riscrittura non identica (%v)", id, err)
		}
		// tutti i quadratini d'Italia e dintorni tornano uguali alla risoluzione della radio
		for sx := 0; sx < 10; sx++ {
			for u := 0; u < 24; u++ {
				loc := string([]byte{'J', "MN"[sx%2], byte('0' + sx), byte('0' + (sx+u)%10), byte('A' + u), byte('A' + (u*7)%24)})
				c.Loc = loc
				if err := f.Set(m, img, 0, c); err != nil || f.Get(m, img, 0).Loc != loc {
					t.Fatalf("%s: %s → %q (%v)", id, loc, f.Get(m, img, 0).Loc, err)
				}
			}
		}
		// testo sbagliato: errore, canale com'era
		bad := *c
		bad.Name, bad.Loc = "ALTRO", "ROMA"
		if err := f.Set(m, img, 0, &bad); err == nil || f.Get(m, img, 0).Name != "R0" {
			t.Fatalf("%s: posizione sbagliata accettata", id)
		}
		// tolta: resta solo il bit spento
		c.Loc = ""
		if err := f.Set(m, img, 0, c); err != nil || r[0x26]&8 != 0 || f.Get(m, img, 0).Loc != "" {
			t.Fatalf("%s: posizione non tolta", id)
		}
	}
}
