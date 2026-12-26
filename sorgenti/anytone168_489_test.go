//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import "testing"

// 4.89: palmare AnyTone AT-D168UV (famiglia atFam, fatti da qdmr). La scheda
// esiste, non si scambia con le altre della famiglia, ha le sue tre potenze
// (la quarta, «turbo», resta com'è) e fra le impostazioni solo le quattro voci
// che stanno fuori dalle impostazioni generali.
func TestAnytone168Scheda489(t *testing.T) {
	const id = "at-d168uv"
	m := genByID[id]
	if m == nil {
		t.Fatal("scheda assente")
	}
	o := ato(m)
	if !o.lim || o.mob || o.x6 || o.ident != "D168UV" {
		t.Fatalf("opzioni sbagliate: %+v", *o)
	}
	if len(m.Powers) != 3 || m.Powers[0].Watts != 2.5 || m.Powers[1].Watts != 1 || m.Powers[2].Watts != 0.2 {
		t.Fatalf("potenze %v", m.Powers)
	}
	img := atSynthImage(m)
	n := 0
	for _, x := range genModels {
		if _, ok := x.Fam.(atFam); !ok {
			continue
		}
		n++
		if x.Fam.Match(x, img) != (x.ID == id) {
			t.Fatalf("la memoria della AT-D168UV è presa per una %s (o non per sé)", x.ID)
		}
		if x.ID != id && m.Fam.Match(m, atSynthImage(x)) {
			t.Fatalf("la memoria della %s è presa per una AT-D168UV", x.ID)
		}
	}
	if n != 8 {
		t.Fatalf("schede della famiglia: %d", n)
	}
	tb := settingsFor(id, img)
	if !settingsAvailable(id) || tb == nil || len(tb.Settings) != 4 {
		t.Fatal("impostazioni: attese le quattro voci fuori dalle impostazioni generali")
	}
	for i := range tb.Settings {
		for _, f := range tb.Settings[i].Enc.Fields {
			if off := int(f[0].(float64)); off >= atOffSettings && off < atOffSettings+0x640 {
				t.Fatalf("la voce %s sta nelle impostazioni generali (0x%X)", tb.Settings[i].Key, off)
			}
		}
	}
	// potenze: alta = 2, media = 1, bassa = 0 nel canale; «turbo» (3) si legge
	// «alta» e non cambia se il livello resta quello
	c := &Chan{Rx: 433500000, Tx: 433500000, Name: "PROVA", Power: 0}
	if err := m.Fam.Set(m, img, 0, c); err != nil {
		t.Fatal(err)
	}
	rec := img[atRegions[1].off:]
	for pw, code := range []byte{2, 1, 0} {
		c.Power = pw
		if err := m.Fam.Set(m, img, 0, c); err != nil {
			t.Fatal(err)
		}
		if rec[8]>>2&3 != code {
			t.Fatalf("potenza %d scritta %d, attesa %d", pw, rec[8]>>2&3, code)
		}
		if g := m.Fam.Get(m, img, 0); g == nil || g.Power != pw {
			t.Fatalf("potenza %d riletta %v", pw, g)
		}
	}
	rec[8] |= 3 << 2
	g := m.Fam.Get(m, img, 0)
	if g == nil || g.Power != 0 {
		t.Fatalf("turbo letta %v", g)
	}
	g.Name = "ALTRO"
	if err := m.Fam.Set(m, img, 0, g); err != nil || rec[8]>>2&3 != 3 {
		t.Fatalf("la potenza turbo è stata cambiata (%d, %v)", rec[8]>>2&3, err)
	}
	// il bit in più del canale della D168UV (byte 34, bit 3 per qdmr) resta com'è
	rec[34] |= 1 << 3
	g.Name = "TERZO"
	if err := m.Fam.Set(m, img, 0, g); err != nil || rec[34]>>3&1 != 1 {
		t.Fatalf("il bit 3 del byte 34 è stato cambiato (%v)", err)
	}
	if catByDriver489(id) == "" {
		t.Fatal("voce di catalogo assente")
	}
}

func catByDriver489(id string) string {
	for _, it := range catalog {
		for _, d := range it.Drivers {
			if d == id {
				return it.ID
			}
		}
	}
	return ""
}
