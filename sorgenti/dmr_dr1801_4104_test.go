//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore, slot e contatto dei canali DMR della Baofeng DR-1801UV
// (il contatto si sceglie fra quelli della radio). Con DR1801_ACCPS=«…/DM-1801A6
// Factory setting.accps» si controlla anche il file di fabbrica del costruttore.

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestDr1801Dmr4104(t *testing.T) {
	m := genByID["bf-dr1801uv"]
	if d := m.def(); !d.DmrCols {
		t.Fatal("scheda senza le colonne DMR")
	}
	img := drSynthImage()
	_, lc, ok := (drFam{}).lay(img)
	if !ok {
		t.Fatal("memoria di prova non valida")
	}
	get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
	set := func(i int, c *Chan) {
		t.Helper()
		if err := m.Fam.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	rec := func(i int) []byte { return lc.rec(img, lc.find(img, i)) }
	set(0, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000})
	if c := get(0); c.CC != "" || c.Slot != 0 || c.Contact != "" {
		t.Fatalf("dati DMR su un canale analogico: %+v", c)
	}
	// canale DMR nuovo senza dati: codice colore 1, slot 1, nessun contatto
	set(1, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
	if c := get(1); c.CC != "1" || c.Slot != 1 || c.Contact != "" {
		t.Fatalf("canale DMR nuovo: %+v", c)
	}
	before := append([]byte{}, img...)
	set(1, get(1))
	if !bytes.Equal(before, img) {
		t.Fatalf("la riscrittura cambia la memoria: %s", diffRanges(before, img))
	}
	c := get(1)
	c.CC, c.Slot, c.Contact = "12", 2, "p2221001"
	set(1, c)
	if r := rec(1); r[16] != 12 || r[17] != 2 || binary.LittleEndian.Uint16(r[12:]) != 2 {
		t.Fatalf("riga % X", r[12:18])
	}
	if g := get(1); g.CC != "12" || g.Slot != 2 || g.Contact != "P2221001" {
		t.Fatalf("riletto %+v", g)
	}
	c = get(1)
	c.CC, c.Slot, c.Contact = "", 0, "*"
	set(1, c)
	if g := get(1); g.CC != "12" || g.Slot != 2 || g.Contact != "*" {
		t.Fatalf("chiamata a tutti %+v", g)
	}
	c = get(1)
	c.Contact = "91"
	set(1, c)
	if r := rec(1); binary.LittleEndian.Uint16(r[12:]) != 1 || get(1).Contact != "91" {
		t.Fatalf("gruppo: % X", r[12:18])
	}
	c.Contact = ""
	set(1, c)
	if r := rec(1); binary.LittleEndian.Uint16(r[12:]) != 0 || get(1).Contact != "" {
		t.Fatalf("contatto non tolto: % X", r[12:18])
	}
	// fin qui i contatti non sono cambiati
	ctOff := func() int { l, _ := drParse(img); return l.mods["CT"].off }()
	if !bytes.Equal(img[ctOff:][:4+1024*24], before[ctOff:][:4+1024*24]) {
		t.Fatal("l'elenco dei contatti è cambiato")
	}
	// errori: niente cambia
	before = append(before[:0], img...)
	for _, bad := range []*Chan{
		{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, CC: "16"},
		{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Slot: 3},
		{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "P0"},
	} {
		for _, i := range []int{1, 300} {
			if err := m.Fam.Set(m, img, i, bad); err == nil {
				t.Fatalf("accettato %+v", bad)
			}
			if !bytes.Equal(before, img) {
				t.Fatalf("un errore ha cambiato la memoria (%+v)", bad)
			}
		}
	}
	// il contatto che manca viene aggiunto in coda alla catena (valori scritti a mano)
	c = get(1)
	c.Contact = "222"
	set(1, c)
	ct := img[ctOff:]
	want4 := append([]byte{0, 0, 6, 0, 222, 0, 0, 0x80}, "TG 222"...)
	if ct[0] != 4 || ct[1] != 0 || ct[2] != 1 || ct[3] != 0 || ct[4+2*24] != 4 || ct[4+2*24+1] != 0 ||
		!bytes.Equal(ct[4+3*24:][:len(want4)], want4) || !bytes.Equal(ct[4+3*24+len(want4):][:24-len(want4)], make([]byte, 24-len(want4))) {
		t.Fatalf("contatto aggiunto: testa % X, terza voce % X, quarta % X", ct[:4], ct[4+2*24:][:8], ct[4+3*24:][:24])
	}
	if r := rec(1); binary.LittleEndian.Uint16(r[12:]) != 4 || get(1).Contact != "222" {
		t.Fatalf("canale con il contatto nuovo: % X", r[12:18])
	}
	// fuori dalla catena tutto come prima: le prime due voci e quelle dopo la quarta
	if !bytes.Equal(ct[4:4+2*24], before[ctOff+4:][:2*24]) || !bytes.Equal(ct[4+4*24:4+1024*24], before[ctOff+4+4*24:][:1020*24]) {
		t.Fatal("l'aggiunta ha toccato altre voci")
	}
	// lo stesso contatto non nasce due volte; una privata e la chiamata a tutti già presenti si riusano
	set(2, &Chan{Name: "D2", Rx: 430200000, Tx: 430200000, Dig: true, Contact: "222"})
	set(3, &Chan{Name: "D3", Rx: 430300000, Tx: 430300000, Dig: true, Contact: "P2221001"})
	if ct[0] != 4 || binary.LittleEndian.Uint16(rec(2)[12:]) != 4 || binary.LittleEndian.Uint16(rec(3)[12:]) != 2 {
		t.Fatalf("contatto doppio: %d voci", ct[0])
	}
	// una voce rimasta fuori dalla catena (contatto cancellato dal programma del
	// costruttore, che lascia i byte dov'erano) non conta e viene riusata
	old := ct[4+5*24:][:24]
	copy(old, []byte{0, 0, 3, 0, 9, 0, 0, 0x80, 'V', 'E', 'C'})
	if drBook(img).text(6) != "" {
		t.Fatal("una voce fuori dalla catena risulta un contatto")
	}
	set(4, &Chan{Name: "D4", Rx: 430400000, Tx: 430400000, Dig: true, Contact: "P77"})
	if ct[0] != 5 || ct[4+3*24] != 5 || binary.LittleEndian.Uint16(rec(4)[12:]) != 5 || ct[4+4*24+7] != 0x40 || get(4).Contact != "P77" {
		t.Fatalf("secondo contatto aggiunto: testa % X", ct[:4])
	}
	// catena vuota: il primo contatto diventa la testa
	empty := drSynthImage()
	eo := func() int { l, _ := drParse(empty); return l.mods["CT"].off }()
	for k := 0; k < 4+3*24; k++ {
		empty[eo+k] = 0
	}
	if err := m.Fam.Set(m, empty, 0, &Chan{Name: "E", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "*"}); err != nil {
		t.Fatal(err)
	}
	if e := empty[eo:]; e[0] != 1 || e[2] != 1 || e[4] != 0 || e[4+7] != 0x20 || e[4+4] != 0xFF || e[4+5] != 0xFF || e[4+6] != 0xFF || m.Fam.Get(m, empty, 0).Contact != "*" {
		t.Fatalf("catena vuota: % X", e[:28])
	}
	// catena che gira su sé stessa: i contatti si leggono, non se ne aggiungono
	loop := drSynthImage()
	lo := func() int { l, _ := drParse(loop); return l.mods["CT"].off }()
	loop[lo+4+2*24] = 1
	keep := append([]byte{}, loop...)
	err := m.Fam.Set(m, loop, 0, &Chan{Name: "L", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "5"})
	if err == nil || !strings.Contains(err.Error(), "non aggiunge contatti") || !bytes.Equal(keep, loop) {
		t.Fatalf("catena non valida: %v", err)
	}
	if err := m.Fam.Set(m, loop, 0, &Chan{Name: "L", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "91"}); err != nil {
		t.Fatal(err)
	}
	// una memoria senza il modulo dei contatti: i canali si leggono lo stesso
	if f := os.Getenv("DR1801_ACCPS"); f != "" {
		fab, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		// file di fabbrica: 20 canali DMR con «Contact 1» (gruppo 1), codice colore 0, slot 1
		n := 0
		for i := 0; i < m.Slots; i++ {
			g := m.Fam.Get(m, fab, i)
			if g == nil || !g.Dig {
				continue
			}
			n++
			if g.CC != "0" || g.Slot != 1 || g.Contact != "1" {
				t.Fatalf("file di fabbrica, canale %d: %+v", i+1, g)
			}
			cp := append([]byte{}, fab...)
			if err := m.Fam.Set(m, cp, i, g); err != nil || !bytes.Equal(cp, fab) {
				t.Fatalf("file di fabbrica, canale %d: la riscrittura cambia la memoria (%v)", i+1, err)
			}
		}
		if n != 20 {
			t.Fatalf("file di fabbrica: %d canali DMR invece di 20", n)
		}
		bk := drBook(fab)
		if bk.n != 1024 || bk.text(2) != "2" || bk.text(11) == "" || bk.text(12) != "" {
			t.Fatalf("file di fabbrica: contatti %d %q %q %q", bk.n, bk.text(2), bk.text(11), bk.text(12))
		}
		// aggiunta sul file di fabbrica: la dodicesima voce, agganciata all'undicesima
		l, _ := drParse(fab)
		fo := l.mods["CT"].off
		cp := append([]byte{}, fab...)
		if err := m.Fam.Set(m, cp, 0, &Chan{Name: "N", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, Contact: "2221"}); err != nil {
			t.Fatal(err)
		}
		if f := cp[fo:]; f[0] != 12 || f[2] != 1 || f[4+10*24] != 12 || f[4+11*24] != 0 || f[4+11*24+7] != 0x80 ||
			f[4+11*24+4] != 0xAD || f[4+11*24+5] != 0x08 || !bytes.Equal(cp[fo+4:fo+4+10*24], fab[fo+4:fo+4+10*24]) {
			t.Fatalf("file di fabbrica, aggiunta: % X", f[4+10*24:][:48])
		}
		t.Log("file di fabbrica controllato")
	}
}
