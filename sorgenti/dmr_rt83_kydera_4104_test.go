//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore e slot dei canali DMR (senza la colonna «Contatto») per
// Retevis RT83 e per la famiglia Kydera (Retevis RT73, Radioddity DB25-D)

import (
	"bytes"
	"strings"
	"testing"
)

func TestRT83Dmr4104(t *testing.T) {
	m := genByID["rt-rt83"]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	if d := m.def(); !d.DmrCols || d.DmrCont != "" {
		t.Fatalf("scheda: colonne DMR %v, contatto %q", d.DmrCols, d.DmrCont)
	}
	img := rt83SynthImage()
	get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
	set := func(i int, c *Chan) {
		t.Helper()
		if err := m.Fam.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	// canale 1 della memoria di prova: digitale, byte 31 = 04 → codice colore 1, slot 1
	c := get(0)
	if c == nil || !c.Dig || c.CC != "1" || c.Slot != 1 || c.Contact != "" {
		t.Fatalf("canale 1: %+v", c)
	}
	if a := get(1); a.Dig || a.CC != "" || a.Slot != 0 {
		t.Fatalf("canale analogico: %+v", a)
	}
	before := append([]byte{}, img...)
	set(0, c)
	if !bytes.Equal(before, img) {
		t.Fatalf("la riscrittura cambia la memoria: %s", diffRanges(before, img))
	}
	r := rt83Ch(img, 0, 0)
	r[31] |= 0x03 // i due bit della scansione non si devono toccare
	c = get(0)
	c.CC, c.Slot = "12", 2
	set(0, c)
	if r[31] != 0x40|12<<2|0x03 || r[28] != 1 {
		t.Fatalf("byte 31 = %02X, byte 28 = %02X", r[31], r[28])
	}
	if g := get(0); g.CC != "12" || g.Slot != 2 || g.Contact != "" {
		t.Fatalf("riletto %+v", g)
	}
	// vuoti = restano
	c = get(0)
	c.CC, c.Slot = "", 0
	set(0, c)
	if g := get(0); g.CC != "12" || g.Slot != 2 {
		t.Fatalf("i dati vuoti hanno cambiato il canale: %+v", g)
	}
	c.CC, c.Slot = "0", 1
	set(0, c)
	if r[31] != 0x03 {
		t.Fatalf("codice colore 0, slot 1: byte 31 = %02X", r[31])
	}
	c.CC, c.Slot = "12", 2
	set(0, c)
	// canale DMR nuovo senza dati: prende quelli del primo canale digitale (12 e 2)
	set(5, &Chan{Name: "NUOVO", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true})
	if g := get(5); g == nil || !g.Dig || g.CC != "12" || g.Slot != 2 {
		t.Fatalf("canale DMR nuovo: %+v", g)
	}
	// e con i dati: i suoi
	set(6, &Chan{Name: "NUOVO2", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, CC: "3", Slot: 1})
	if g := get(6); g == nil || g.CC != "3" || g.Slot != 1 {
		t.Fatalf("canale DMR nuovo con i dati: %+v", g)
	}
	// errori: niente cambia (né il canale né l'elenco della zona)
	before = append(before[:0], img...)
	for _, bad := range []*Chan{
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, CC: "16"},
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, CC: "x"},
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Slot: 3},
	} {
		for _, i := range []int{0, 9} {
			if err := m.Fam.Set(m, img, i, bad); err == nil {
				t.Fatalf("accettato %+v", bad)
			}
			if !bytes.Equal(before, img) {
				t.Fatalf("un errore ha cambiato la memoria (%+v): %s", bad, diffRanges(before, img))
			}
		}
	}
	// scrittura completa dalla scheda: il contatto scritto per sbaglio non conta
	chs := genChans(m, img)
	chs[0].Contact = "91"
	chs[0].CC = "7"
	out, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	if g := m.Fam.Get(m, out, 0); g.CC != "7" || g.Slot != 2 {
		t.Fatalf("dopo la scrittura dalla scheda: %+v", g)
	}
}

// Retevis RT83: colonna «Contatto». L'elenco parte da quello dei file di fabbrica
// del costruttore (def.dat): una voce, contatto n. 1, gruppo 1, nome «GCall»
// (byte 01 04 47 43 61 6C 6C 00 00 00 00 00 01 00 00)
func TestRT83Contatto4104(t *testing.T) {
	m := genByID["rt-rt83"]
	img := rt83SynthImage()
	ct := img[rt83ContOff:][:rt83Contacts*15]
	for k := range ct {
		ct[k] = 0
	}
	copy(ct, []byte{0x01, 0x04, 0x47, 0x43, 0x61, 0x6C, 0x6C, 0, 0, 0, 0, 0, 0x01, 0, 0})
	get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
	set := func(i int, c *Chan) {
		t.Helper()
		if err := m.Fam.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	// il canale 1 della memoria di prova è digitale con il byte 28 = 1: gruppo 1
	c := get(0)
	if c == nil || !c.Dig || c.Contact != "1" {
		t.Fatalf("canale 1: %+v", c)
	}
	before := append([]byte{}, img...)
	set(0, c)
	if !bytes.Equal(before, img) {
		t.Fatalf("la riscrittura cambia la memoria: %s", diffRanges(before, img))
	}
	// contatto vuoto = resta
	c.Contact = ""
	set(0, c)
	if !bytes.Equal(before, img) {
		t.Fatal("il contatto vuoto cambia la memoria")
	}
	// contatti nuovi: numero 2 e 3, nelle posizioni seguenti; nome «TG n» / «ID n» se sta in 9 caratteri
	c.Contact = "2227"
	set(0, c)
	r := rt83Ch(img, 0, 0)
	want2 := append(append([]byte{0x02, 0x04}, "TG 2227\x00\x00\x00"...), 0xB3, 0x08, 0x00)
	if !bytes.Equal(ct[15:30], want2) || r[28] != 2 || get(0).Contact != "2227" {
		t.Fatalf("contatto aggiunto % X invece di % X (byte 28 = %d)", ct[15:30], want2, r[28])
	}
	set(5, &Chan{Name: "NUOVO", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "P1234567"})
	want3 := append(append([]byte{0x03, 0x05}, "1234567\x00\x00\x00"...), 0x87, 0xD6, 0x12)
	if !bytes.Equal(ct[30:45], want3) || get(5).Contact != "P1234567" {
		t.Fatalf("privata aggiunta % X invece di % X", ct[30:45], want3)
	}
	set(6, &Chan{Name: "NUOVO2", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "*"})
	if !bytes.Equal(ct[45:60], append(append([]byte{0x04, 0x06}, "All Call\x00\x00"...), 0xFF, 0xFF, 0xFF)) || get(6).Contact != "*" {
		t.Fatalf("chiamata a tutti % X", ct[45:60])
	}
	// i contatti che ci sono si riusano; la prima voce e quelle dopo la quarta sono rimaste com'erano
	set(7, &Chan{Name: "NUOVO3", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "2227"})
	set(8, &Chan{Name: "NUOVO4", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "1"})
	if get(7).Contact != "2227" || get(8).Contact != "1" || !bytes.Equal(ct[:15], before[rt83ContOff:][:15]) ||
		!bytes.Equal(ct[60:], before[rt83ContOff+60:][:rt83Contacts*15-60]) {
		t.Fatal("contatti riusati o voci toccate")
	}
	// un canale DMR nuovo senza contatto prende quello del primo canale digitale della radio
	set(9, &Chan{Name: "NUOVO5", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true})
	if get(9).Contact != "2227" {
		t.Fatalf("canale nuovo senza contatto: %q", get(9).Contact)
	}
	// errori: niente cambia
	before = append(before[:0], img...)
	for _, bad := range []*Chan{
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Contact: "P0"},
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Contact: "16776416"}, // oltre il massimo del programma
		{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Contact: "P16777215"},
	} {
		for _, i := range []int{0, 12} {
			if err := m.Fam.Set(m, img, i, bad); err == nil {
				t.Fatalf("accettato %+v", bad)
			}
			if !bytes.Equal(before, img) {
				t.Fatalf("un errore ha cambiato la memoria (%+v): %s", bad, diffRanges(before, img))
			}
		}
	}
	// un numero di contatto già usato da una voce di tipo analogico non si riassegna;
	// un contatto cancellato lascia libero il suo numero solo se era il più alto
	alt := append([]byte{}, img...)
	ac := alt[rt83ContOff:]
	copy(ac[60:75], append(append([]byte{0x09, 0x02}, "Analogico"...), 0, 0x05, 0, 0))
	if err := m.Fam.Set(m, alt, 0, &Chan{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "77"}); err != nil {
		t.Fatal(err)
	}
	if ac[75] != 10 || ac[76] != 4 || ac[75+12] != 77 || rt83Ch(alt, 0, 0)[28] != 10 {
		t.Fatalf("numero dopo il più alto in uso: % X", ac[75:90])
	}
	// elenco con un buco (voce valida dopo un posto vuoto): si legge, non si aggiunge
	hole := append([]byte{}, img...)
	copy(hole[rt83ContOff+8*15:], []byte{0x08, 0x04, 'D', 'o', 'p', 'o', 0, 0, 0, 0, 0, 0, 0x05, 0, 0})
	keep := append([]byte{}, hole...)
	err := m.Fam.Set(m, hole, 0, &Chan{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "P999"})
	if err == nil || !strings.Contains(err.Error(), "non aggiunge contatti") || !bytes.Equal(keep, hole) {
		t.Fatalf("elenco con un buco: %v", err)
	}
	if err := m.Fam.Set(m, hole, 0, &Chan{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "5"}); err != nil || rt83Ch(hole, 0, 0)[28] != 8 {
		t.Fatalf("contatto dopo il buco: %v", err)
	}
	// 255 numeri usati: non c'è posto
	full := append([]byte{}, img...)
	copy(full[rt83ContOff+60:], []byte{0xFF, 0x04, 'U', 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x06, 0, 0})
	keep = append(keep[:0], full...)
	err = m.Fam.Set(m, full, 0, &Chan{Name: "X", Rx: 433000000, Tx: 433000000, Dig: true, Narrow: true, Contact: "P999"})
	if err == nil || !strings.Contains(err.Error(), "non c'è posto") || !bytes.Equal(keep, full) {
		t.Fatalf("numeri finiti: %v", err)
	}
}

func TestKdrDmr4104(t *testing.T) {
	for _, id := range []string{"kyd-rt73"} {
		m := genByID[id]
		if d := m.def(); !d.DmrCols || d.DmrCont != "" {
			t.Fatalf("%s: colonne DMR %v, contatto %q", id, d.DmrCols, d.DmrCont)
		}
		img := kdrImg(kdrFactory())
		mem := kdrMem(img)
		l, _ := kdrCheck(mem)
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		// canale 3 «DMR UHF»: byte 20 = 61 (slot in ricezione 2), 21 = 41, 29 = 10 (codice colore 1, slot 1 in trasmissione)
		r := kdrRow(mem, l, 2)
		c := get(2)
		// contatto: il numero 3 dell'elenco della radio simulata è la chiamata a tutti
		if !c.Dig || c.CC != "1" || c.Slot != 1 || c.Contact != "*" {
			t.Fatalf("canale DMR: %+v", c)
		}
		if a := get(0); a.Dig || a.CC != "" || a.Slot != 0 {
			t.Fatalf("canale analogico: %+v", a)
		}
		// riscritto com'è (o rinominato): i byte dei due versi restano diversi come sono
		before := append([]byte{}, img...)
		if err := m.Fam.Set(m, img, 2, c); err != nil || !bytes.Equal(before, img) {
			t.Fatalf("la riscrittura cambia la memoria (%v)", err)
		}
		c.Name = "DMR NUOVO"
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		if r[20] != 0x61 || r[21] != 0x41 || r[29] != 0x10 || r[30] != 3 {
			t.Fatalf("dopo il nome: % X", r[20:31])
		}
		// codice colore 12 e slot 2: nei due versi; il resto dei byte resta
		c = get(2)
		c.CC, c.Slot = "12", 2
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		if r[20] != 0x61 || r[21] != 0x4C || r[29] != 0xC2 || r[30] != 3 {
			t.Fatalf("codice colore 12, slot 2: % X", r[20:31])
		}
		if g := get(2); g.CC != "12" || g.Slot != 2 {
			t.Fatalf("riletto %+v", g)
		}
		// slot 1: tutti e due i versi
		c = get(2)
		c.Slot = 1
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		if r[20] != 0x60 || r[29] != 0xC0 {
			t.Fatalf("slot 1: % X", r[20:31])
		}
		// vuoti = restano; errori = niente cambia
		c = get(2)
		c.CC, c.Slot = "", 0
		before = append(before[:0], img...)
		if err := m.Fam.Set(m, img, 2, c); err != nil || !bytes.Equal(before, img) {
			t.Fatalf("dati vuoti: %v", err)
		}
		for _, bad := range []struct {
			cc   string
			slot int
		}{{"16", 1}, {"-1", 1}, {"1", 3}} {
			c = get(2)
			c.CC, c.Slot = bad.cc, bad.slot
			if err := m.Fam.Set(m, img, 2, c); err == nil || !bytes.Equal(before, img) {
				t.Fatalf("accettato %+v (%v)", bad, err)
			}
			if err := m.Fam.(kdrFam).LockedImg(m, img, 2, get(2), c); err == nil {
				t.Fatalf("il controllo prima della scrittura accetta %+v", bad)
			}
		}
	}
	// la RB22 resta in sola lettura ma mostra gli stessi dati
	if d := genByID["kyd-rb22"].def(); !d.DmrCols || d.DmrCont != "" {
		t.Fatal("RB22: colonne DMR mancanti")
	}
}
