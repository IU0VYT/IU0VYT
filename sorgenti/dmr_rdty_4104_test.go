//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore, slot e contatto dei canali DMR nella famiglia GD-77
// (Baofeng RD-5R, DM-1801) e con il firmware OpenGD77

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

type rdtyDmrCase struct {
	id      string
	img     []byte
	off, n  int
	ogd     bool
	rec     func(i int) []byte
	bothCC  bool
	by23All byte // byte 23 di una chiamata a tutti creata dal programma
	by23    byte // byte 23 di un gruppo creato dal programma
}

func rdtyDmrCases(t *testing.T) []rdtyDmrCase {
	var out []rdtyDmrCase
	for _, id := range []string{"bf-rd5r", "bf-dm1801"} {
		m := genByID[id]
		o := rdtyo(m)
		img := make([]byte, rdtyMemSize)
		copy(img, o.hdr)
		out = append(out, rdtyDmrCase{id: id, img: img, off: o.contOff, n: o.ncont, bothCC: true, by23All: 0xFF,
			rec: func(i int) []byte { return img[rdtyRecOff(i):][:rdtyChSize] }})
	}
	for _, id := range []string{"ogd77", "ogd77-uv380"} {
		img := make([]byte, ogdSize)
		out = append(out, rdtyDmrCase{id: id, img: img, off: ogdCont, n: ogdNCont, ogd: true, by23All: 1, by23: 1,
			rec: func(i int) []byte { return img[ogdRecOff(i):][:rdtyChSize] }})
	}
	return out
}

func TestRdtyDmr4104(t *testing.T) {
	for _, tc := range rdtyDmrCases(t) {
		id, img := tc.id, tc.img
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		if d := m.def(); !d.DmrCols {
			t.Fatalf("%s: scheda senza le colonne DMR", id)
		}
		crec := func(k int) []byte { return img[tc.off+k*rdtyContSize:][:rdtyContSize] }
		// elenco di partenza: voce 1 = gruppo 91, voce 2 = gruppo 92, voce 3 libera
		// (nome FF), voce 4 = privata 2221001, voce 5 di un tipo non previsto, il
		// resto a zero (libero)
		mk := func(k int, typ byte, n uint32, name string) {
			r := crec(k)
			for q := 0; q < 16; q++ {
				r[q] = 0xFF
			}
			copy(r, name)
			dmrPutBCD8(r[16:], n)
			r[20] = typ
		}
		mk(0, 0, 91, "Mondo")
		mk(1, 0, 92, "Europa")
		for q := 0; q < 16; q++ {
			crec(2)[q] = 0xFF
		}
		mk(3, 1, 2221001, "Amico")
		mk(4, 7, 5, "Strano")
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		used := func() int {
			n := 0
			for q := 0; q < tc.n; q++ {
				if b := crec(q)[0]; b != 0 && b != 0xFF {
					n++
				}
			}
			return n
		}
		contacts := func() []byte { return append([]byte{}, img[tc.off:tc.off+tc.n*rdtyContSize]...) }
		// canale analogico: nessun dato DMR
		set(0, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000})
		if c := get(0); c.CC != "" || c.Slot != 0 || c.Contact != "" {
			t.Fatalf("%s: dati DMR su un canale analogico: %+v", id, c)
		}
		// canale DMR nuovo senza dati: codice colore 1, slot 1, nessun contatto
		set(1, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
		if c := get(1); c.CC != "1" || c.Slot != 1 || c.Contact != "" {
			t.Fatalf("%s: canale DMR nuovo: %+v", id, c)
		}
		// riscritto com'è: niente cambia
		before := append([]byte{}, img...)
		set(1, get(1))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria: %s", id, diffRanges(before, img))
		}
		// codice colore 12, slot 2, contatto già presente (gruppo 92 = voce 2)
		c := get(1)
		c.CC, c.Slot, c.Contact = "12", 2, "92"
		cb := contacts()
		set(1, c)
		r := tc.rec(1)
		if r[44] != 12 || tc.bothCC && r[42] != 12 || !tc.bothCC && r[42] != 0 || r[49]>>6&1 != 1 || binary.LittleEndian.Uint16(r[46:]) != 2 {
			t.Fatalf("%s: riga % X", id, r[40:52])
		}
		if !bytes.Equal(cb, contacts()) {
			t.Fatalf("%s: l'elenco dei contatti è cambiato senza motivo", id)
		}
		// vuoti = restano com'erano; contatto nuovo → prima voce libera (la terza)
		c = get(1)
		c.CC, c.Slot, c.Contact = "", 0, "222"
		set(1, c)
		k := crec(2)
		if !bytes.Equal(k[:7], []byte{0x54, 0x47, 0x20, 0x32, 0x32, 0x32, 0xFF}) || !bytes.Equal(k[16:24], []byte{0, 0, 2, 0x22, 0, 0, 0, tc.by23}) ||
			binary.LittleEndian.Uint16(r[46:]) != 3 || r[44] != 12 || r[49]>>6&1 != 1 {
			t.Fatalf("%s: contatto nuovo % X, riga % X", id, k, r[40:52])
		}
		if got := get(1); got.Contact != "222" || got.CC != "12" || got.Slot != 2 {
			t.Fatalf("%s: riletto %+v", id, got)
		}
		// slot riportato a 1
		c = get(1)
		c.Slot = 1
		set(1, c)
		if r[49]>>6&1 != 0 || get(1).Slot != 1 {
			t.Fatalf("%s: lo slot non è tornato a 1", id)
		}
		// privata già presente, chiamata a tutti (nuova), privata nuova scritta in
		// minuscolo e con uno zero davanti, poi due già create
		for i, v := range []string{"P2221001", "*", "p02221234", "*", "222"} {
			set(100+i, &Chan{Name: "DMR", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "3", Slot: 2, Contact: v})
		}
		for i, want := range []string{"P2221001", "*", "P2221234", "*", "222"} {
			if got := get(100 + i); got.Contact != want || got.CC != "3" || got.Slot != 2 {
				t.Fatalf("%s canale %d: %+v", id, 101+i, got)
			}
		}
		if n := used(); n != 7 { // 4 di partenza + 222 + «*» + P2221234
			t.Fatalf("%s: %d contatti usati invece di 7", id, n)
		}
		if a := crec(5); a[20] != 2 || !strings.HasPrefix(string(a[:16]), "All Call\xFF") || !bytes.Equal(a[16:20], []byte{0x16, 0x77, 0x72, 0x15}) || a[23] != tc.by23All {
			t.Fatalf("%s: chiamata a tutti % X", id, a)
		}
		if p := crec(6); p[20] != 1 || !strings.HasPrefix(string(p[:16]), "ID 2221234\xFF") || !bytes.Equal(p[16:20], []byte{0x02, 0x22, 0x12, 0x34}) {
			t.Fatalf("%s: chiamata privata % X", id, p)
		}
		// contatto tolto
		c = get(1)
		c.Contact = ""
		set(1, c)
		if binary.LittleEndian.Uint16(r[46:]) != 0 || get(1).Contact != "" {
			t.Fatalf("%s: il contatto non è stato tolto", id)
		}
		// un riferimento che non si sa mostrare (voce di tipo non previsto) resta com'è
		binary.LittleEndian.PutUint16(r[46:], 5)
		c = get(1)
		if c.Contact != "" {
			t.Fatalf("%s: voce di tipo sconosciuto mostrata come %q", id, c.Contact)
		}
		c.Name = "Rinominato"
		set(1, c)
		if binary.LittleEndian.Uint16(r[46:]) != 5 || get(1).Name != "Rinominato" {
			t.Fatalf("%s: il riferimento sconosciuto è stato cambiato", id)
		}
		// i due codici colore diversi (solo RD-5R / DM-1801): senza cambiare il dato
		// mostrato restano diversi; cambiandolo diventano uguali
		if tc.bothCC {
			r[42], r[44] = 5, 6
			c = get(1)
			if c.CC != "5" {
				t.Fatalf("%s: codice colore mostrato %q", id, c.CC)
			}
			set(1, c)
			if r[42] != 5 || r[44] != 6 {
				t.Fatalf("%s: i due codici colore sono stati toccati: %d %d", id, r[42], r[44])
			}
			c.CC = "7"
			set(1, c)
			if r[42] != 7 || r[44] != 7 {
				t.Fatalf("%s: codici colore %d %d invece di 7 7", id, r[42], r[44])
			}
		}
		// da DMR ad analogico e di nuovo a DMR senza dati: codice colore 1, slot 1, nessun contatto
		c = get(100)
		c.Dig, c.CC, c.Slot, c.Contact = false, "", 0, ""
		set(100, c)
		if g := get(100); g.Dig || g.CC != "" || g.Slot != 0 || g.Contact != "" {
			t.Fatalf("%s: canale tornato analogico: %+v", id, g)
		}
		c = get(100)
		c.Dig = true
		set(100, c)
		if g := get(100); !g.Dig || g.CC != "1" || g.Slot != 1 || g.Contact != "" {
			t.Fatalf("%s: canale tornato DMR: %+v", id, g)
		}
		// errori: niente deve cambiare
		before = append(before[:0], img...)
		for _, bad := range []*Chan{
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, CC: "16"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, CC: "a"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Slot: 3},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "0"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "16777216"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "P"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "+5"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "TG 5"},
		} {
			for _, i := range []int{1, 300} { // un canale DMR che c'è e una riga vuota
				if err := m.Fam.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
				if !bytes.Equal(before, img) {
					t.Fatalf("%s: un errore ha cambiato la memoria (%+v): %s", id, bad, diffRanges(before, img))
				}
			}
		}
		// elenco pieno: il contatto che manca è un errore e niente cambia
		for q := 0; q < tc.n; q++ {
			if b := crec(q)[0]; b == 0 || b == 0xFF {
				mk(q, 0, uint32(1000+q), "Pieno")
			}
		}
		before = append(before[:0], img...)
		err := m.Fam.Set(m, img, 300, &Chan{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "999999"})
		if err == nil || !strings.Contains(err.Error(), "non c'è posto") || !bytes.Equal(before, img) {
			t.Fatalf("%s: elenco pieno: %v", id, err)
		}
		// con l'elenco pieno un contatto che c'è si usa lo stesso
		set(300, &Chan{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "1100"})
		if g := get(300); g.Contact != "1100" {
			t.Fatalf("%s: contatto esistente con l'elenco pieno: %+v", id, g)
		}
	}
}

// la parte comune: testi e forme normali
func TestDmrBook4104(t *testing.T) {
	for _, v := range []struct {
		in, want string
		kind     byte
		n        uint32
		bad      bool
	}{{"", "", 0, 0, false}, {" 222 ", "222", dmrGroup, 222, false}, {"0222", "222", dmrGroup, 222, false}, {"p5", "P5", dmrPrivate, 5, false},
		{"*", "*", dmrAll, dmrMaxID, false}, {"16777215", "16777215", dmrGroup, dmrMaxID, false}, {"16777216", "", 0, 0, true},
		{"0", "", 0, 0, true}, {"P", "", 0, 0, true}, {"-3", "", 0, 0, true}, {"P+3", "", 0, 0, true}, {"**", "", 0, 0, true}, {"2 2", "", 0, 0, true}} {
		kind, n, want, err := dmrCallParse(v.in)
		if (err != nil) != v.bad || kind != v.kind || n != v.n || want != v.want {
			t.Errorf("%q: %d %d %q %v", v.in, kind, n, want, err)
		}
	}
	var b [4]byte
	for _, n := range []uint32{0, 1, 91, 2221234, dmrMaxID, 99999999} {
		dmrPutBCD8(b[:], n)
		if got, ok := dmrBCD8(b[:]); !ok || got != n {
			t.Errorf("BCD %d → % X → %d", n, b, got)
		}
	}
	if _, ok := dmrBCD8([]byte{0x12, 0x3A, 0, 0}); ok {
		t.Error("BCD non valido accettato")
	}
	// un elenco senza creazione: il contatto che manca è un errore che lo dice
	bk := &dmrBook{n: 2, entry: func(k int) (byte, uint32, bool) { return dmrGroup, uint32(k + 1), k == 0 }}
	if c, err := bk.plan("1"); err != nil || c.ref != 1 || c.create != -1 {
		t.Errorf("contatto esistente: %+v %v", c, err)
	}
	if _, err := bk.plan("7"); err == nil || !strings.Contains(err.Error(), "non aggiunge contatti") {
		t.Errorf("senza creazione: %v", err)
	}
}
