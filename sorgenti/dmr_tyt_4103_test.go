//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.103: codice colore, slot e contatto dei canali DMR nelle due famiglie TYT

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func tytDmrTestImg(m *genModel) ([]byte, tytCont, func(img []byte, i int) []byte) {
	if _, ok := m.Fam.(md380Fam); ok {
		return md380Fam{}.blankImg(m), tytContMD, md380Rec
	}
	return make([]byte, tytMemSize), tytContUV, tytRec
}

func TestTytDmr4103(t *testing.T) {
	ids := []string{"bf-dm1701", "tyt-mduv380", "tyt-mduv390", "tyt-md2017", "tyt-md9600",
		"tyt-md380", "tyt-md390", "zt-d900", "zt-dp880", "rtl-rt27d"}
	for _, id := range ids {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		if d := m.def(); !d.DmrCols {
			t.Fatalf("%s: scheda senza le colonne DMR", id)
		}
		img, ct, rec := tytDmrTestImg(m)
		// elenco della radio simulata: voce 1 = gruppo 91, voce 2 = gruppo 92, voce 3
		// cancellata (FF FF FF FF e zeri), voce 4 = privata 2221001, voce 5 di un tipo non previsto
		mk := func(k int, kind byte, n uint32, name string) {
			r := ct.rec(img, k)
			r[0], r[1], r[2], r[3] = byte(n), byte(n>>8), byte(n>>16), kind|0xC0
			tytPutStr(r[4:], 16, name)
		}
		mk(0, 1, 91, "Mondo")
		mk(1, 1, 92, "Europa")
		copy(ct.rec(img, 2), []byte{0xFF, 0xFF, 0xFF, 0xFF})
		mk(3, 2, 2221001, "Amico")
		mk(4, 7, 5, "Strano")
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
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
			t.Fatalf("%s: la riscrittura cambia la memoria", id)
		}
		// codice colore 12, slot 2, contatto già presente (gruppo 92 = voce 2)
		c := get(1)
		c.CC, c.Slot, c.Contact = "12", 2, "92"
		set(1, c)
		r := rec(img, 1)
		if r[1]>>4 != 12 || r[1]>>2&3 != 2 || binary.LittleEndian.Uint16(r[6:]) != 2 {
			t.Fatalf("%s: byte 1 = %02X, contatto %d", id, r[1], binary.LittleEndian.Uint16(r[6:]))
		}
		if !bytes.Equal(before[ct.off:ct.off+ct.n*tytContSize], img[ct.off:ct.off+ct.n*tytContSize]) {
			t.Fatalf("%s: l'elenco dei contatti è cambiato senza motivo", id)
		}
		// vuoti = restano com'erano; contatto nuovo → prima voce libera (la terza)
		c = get(1)
		c.CC, c.Slot, c.Contact = "", 0, "222"
		set(1, c)
		k := ct.rec(img, 2)
		if k[0] != 222 || k[1] != 0 || k[2] != 0 || k[3] != 0xC1 || tytStr(k[4:], 16) != "TG 222" ||
			binary.LittleEndian.Uint16(r[6:]) != 3 || r[1]>>4 != 12 || r[1]>>2&3 != 2 {
			t.Fatalf("%s: contatto nuovo % X, riga % X", id, k[:12], r[:8])
		}
		if got := get(1); got.Contact != "222" || got.CC != "12" || got.Slot != 2 {
			t.Fatalf("%s: riletto %+v", id, got)
		}
		// privata già presente, chiamata a tutti (nuova), privata nuova scritta in minuscolo e con uno zero davanti
		for i, v := range []string{"P2221001", "*", "p02221234", "*", "222"} {
			set(100+i, &Chan{Name: "DMR", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "3", Slot: 2, Contact: v})
		}
		for i, want := range []string{"P2221001", "*", "P2221234", "*", "222"} {
			if got := get(100 + i); got.Contact != want || got.CC != "3" || got.Slot != 2 {
				t.Fatalf("%s canale %d: %+v", id, 101+i, got)
			}
		}
		used := 0
		for q := 0; q < ct.n; q++ {
			if tytContUsed(ct.rec(img, q)) {
				used++
			}
		}
		if used != 7 { // 4 di partenza + 222 + «*» + P2221234
			t.Fatalf("%s: %d contatti usati invece di 7", id, used)
		}
		if a := ct.rec(img, 5); a[3] != 0xC3 || tytStr(a[4:], 16) != "All Call" || a[0] != 0xFF || a[1] != 0xFF || a[2] != 0xFF {
			t.Fatalf("%s: chiamata a tutti % X", id, a[:12])
		}
		if p := ct.rec(img, 6); p[3] != 0xC2 || tytStr(p[4:], 16) != "ID 2221234" {
			t.Fatalf("%s: chiamata privata % X", id, p[:12])
		}
		// contatto tolto
		c = get(1)
		c.Contact = ""
		set(1, c)
		if binary.LittleEndian.Uint16(r[6:]) != 0 || get(1).Contact != "" {
			t.Fatalf("%s: il contatto non è stato tolto", id)
		}
		// un riferimento che non si sa mostrare (voce di tipo non previsto) resta com'è
		binary.LittleEndian.PutUint16(r[6:], 5)
		c = get(1)
		if c.Contact != "" {
			t.Fatalf("%s: voce di tipo sconosciuto mostrata come %q", id, c.Contact)
		}
		c.Name = "Rinominato"
		set(1, c)
		if binary.LittleEndian.Uint16(r[6:]) != 5 {
			t.Fatalf("%s: il riferimento sconosciuto è stato cambiato", id)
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
			for _, i := range []int{1, 500} {
				if err := m.Fam.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
			}
		}
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: un errore ha cambiato la memoria", id)
		}
		// elenco pieno: il contatto nuovo viene rifiutato, quello che c'è già no
		for q := 0; q < ct.n; q++ {
			if !tytContUsed(ct.rec(img, q)) {
				mk(q, 1, uint32(100000+q), "Pieno")
			}
		}
		before = append(before[:0], img...)
		err := m.Fam.Set(m, img, 600, &Chan{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "9"})
		if err == nil || !strings.Contains(err.Error(), "non c'è posto") || !bytes.Equal(before, img) {
			t.Fatalf("%s: elenco pieno: %v", id, err)
		}
		set(600, &Chan{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "92"})
		// da DMR ad analogico: i dati spariscono; da analogico a DMR: codice colore 1, slot 1
		c = get(100)
		c.Dig, c.CC, c.Slot, c.Contact = false, "", 0, ""
		set(100, c)
		if g := get(100); g.Dig || g.CC != "" || g.Slot != 0 || g.Contact != "" {
			t.Fatalf("%s: da DMR ad analogico: %+v", id, g)
		}
		c = get(100)
		c.Dig = true
		set(100, c)
		if g := get(100); !g.Dig || g.CC != "1" || g.Slot != 1 || g.Contact != "" {
			t.Fatalf("%s: da analogico a DMR: %+v", id, g)
		}
		// un canale analogico che nella radio ha altri valori in quei byte (li lascia il
		// programma del costruttore): diventando DMR non li eredita
		c = get(0)
		rec(img, 0)[1] = rec(img, 0)[1]&0x03 | 9<<4 | 2<<2
		binary.LittleEndian.PutUint16(rec(img, 0)[6:], 2)
		if g := get(0); g.hasDmr() {
			t.Fatalf("%s: dati DMR mostrati su un canale analogico: %+v", id, g)
		}
		c.Dig, c.Narrow, c.TxTone, c.RxTone = true, true, "", ""
		set(0, c)
		if g := get(0); !g.Dig || g.CC != "1" || g.Slot != 1 || g.Contact != "" {
			t.Fatalf("%s: da analogico (con resti) a DMR: %+v", id, g)
		}
		c.CC, c.Slot, c.Contact = "7", 2, "91"
		rec(img, 0)[0] = rec(img, 0)[0]&^3 | 1 // di nuovo analogico nella radio
		set(0, c)
		if g := get(0); g.CC != "7" || g.Slot != 2 || g.Contact != "91" {
			t.Fatalf("%s: da analogico a DMR con i dati: %+v", id, g)
		}
	}
}

// i dati DMR passano dalla scrittura generale (genWrite) e tornano uguali
func TestTytDmrScrittura4103(t *testing.T) {
	for _, id := range []string{"bf-dm1701", "tyt-md380"} {
		m := genByID[id]
		img, ct, _ := tytDmrTestImg(m)
		chs := make([]*Chan, m.Slots)
		chs[0] = &Chan{Name: "FM", Rx: 145500000, Tx: 145500000, CC: "5", Slot: 2, Contact: "7"} // analogico: i dati si ignorano
		chs[1] = &Chan{Name: "DMR 1", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true, CC: "4", Slot: 2, Contact: "2222"}
		chs[2] = &Chan{Name: "DMR 2", Rx: 430200000, Tx: 435200000, Narrow: true, Dig: true, CC: "4", Slot: 1, Contact: "2222"}
		var rep Report
		out, err := genWrite(m, img, chs, &rep)
		if err != nil {
			t.Fatal(id, err)
		}
		back := make([]*Chan, m.Slots)
		for i := range back {
			back[i] = genGet(m, out, i)
		}
		if back[0].hasDmr() || back[1].CC != "4" || back[1].Slot != 2 || back[1].Contact != "2222" || back[2].Slot != 1 || back[2].Contact != "2222" {
			t.Fatalf("%s: %+v %+v %+v", id, back[0], back[1], back[2])
		}
		used := 0
		for q := 0; q < ct.n; q++ {
			if tytContUsed(ct.rec(out, q)) {
				used++
			}
		}
		if used != 1 {
			t.Fatalf("%s: %d contatti creati invece di 1", id, used)
		}
		// scritta due volte: la memoria non cambia più
		out2, err := genWrite(m, out, back, &rep)
		if err != nil || !bytes.Equal(out, out2) {
			t.Fatalf("%s: seconda scrittura diversa (%v)", id, err)
		}
	}
}
