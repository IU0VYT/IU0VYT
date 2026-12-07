//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "testing"

func TestJT220M452(t *testing.T) {
	m := genByID["jet-jt220m"]
	f := m.Fam.(alincoFam)
	img := make([]byte, 8192)
	copy(img[0x60:], "2009")
	if !f.Match(m, img) || f.Match(genByID["al-dr235t"], img) {
		t.Fatal("riconoscimento dell'immagine")
	}
	// DCS: la tabella della JT220M ha lo 017 in testa
	for code, idx := range map[string]byte{"D017N": 0, "D023N": 1, "D754N": 104} {
		if err := f.Set(m, img, 3, &Chan{Rx: 223500000, Tx: 221900000, TxTone: code, RxTone: code}); err != nil {
			t.Fatal(code, err)
		}
		r := f.rec(3).Raw(img)
		if c := f.Get(m, img, 3); c == nil || c.TxTone != code || r[14] != idx || r[15] != idx {
			t.Fatalf("%s: indice %d, riletto %+v", code, r[14], c)
		}
	}
	// le altre Alinco non hanno lo 017
	o := genByID["al-dr235t"]
	oi := make([]byte, 4096)
	if err := o.Fam.Set(o, oi, 3, &Chan{Rx: 223500000, Tx: 223500000, TxTone: "D017N", RxTone: "D017N"}); err == nil {
		t.Error("DR-235T: accettato il DCS 017")
	}
	// un canale con la frequenza ma senza il bit «usato» c'è lo stesso; cancellato, sparisce
	f.setUsed(m, img, 3, false)
	if f.Get(m, img, 3) == nil {
		t.Error("canale senza il bit: non letto")
	}
	if err := f.Set(m, img, 3, nil); err != nil || f.Get(m, img, 3) != nil {
		t.Error("canale cancellato ancora presente")
	}
}

// Yaesu FT-8800: il lato destro comincia al canale 513 (indice 512), a 0x2948
func TestFT8800Lati452(t *testing.T) {
	m := genByID["ys-ft8800"]
	f := m.Fam.(ftxFam)
	img := make([]byte, 22217)
	copy(img, "AH018")
	c := &Chan{Rx: 433500000, Tx: 431900000, TxTone: "88.5", Narrow: true, Scan: true, Name: "RU20", Power: 3}
	if err := f.Set(m, img, 512, c); err != nil {
		t.Fatal(err)
	}
	if img[0x2948]&0x80 == 0 || img[0x0948]&0x80 != 0 {
		t.Fatalf("canale 513 scritto nel posto sbagliato (% X / % X)", img[0x0948:0x094C], img[0x2948:0x294C])
	}
	if g := f.Get(m, img, 512); g == nil || *g != *c {
		t.Fatalf("riletto %+v", g)
	}
	if f.Get(m, img, 0) != nil || f.Get(m, img, 1023) != nil {
		t.Error("canali vuoti letti come presenti")
	}
	// spostamento: il record porta con sé il salto in scansione
	c.Scan = false
	if err := f.Set(m, img, 512, c); err != nil {
		t.Fatal(err)
	}
	f.PutRec(m, img, 700, f.Rec(m, img, 512))
	if g := f.Get(m, img, 700); g == nil || g.Scan || g.Name != "RU20" {
		t.Errorf("canale spostato: %+v", g)
	}
}
