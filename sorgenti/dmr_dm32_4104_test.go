//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore, slot e contatto dei canali DMR della Baofeng DM-32UV (il
// contatto si sceglie fra quelli della radio); colonne DMR nell'esportazione in
// tabella; contatto dei canali copiati da un'altra radio

import (
	"bytes"
	"strings"
	"testing"
)

func TestDm32Dmr4104(t *testing.T) {
	n := 0
	for _, m := range genModels {
		f, ok := m.Fam.(dm32Fam)
		if !ok {
			continue
		}
		n++
		id := m.ID
		if d := m.def(); !d.DmrCols || d.DmrCont != "" {
			t.Fatalf("%s: colonne DMR %v, contatto %q", id, d.DmrCols, d.DmrCont)
		}
		img := bytes.Repeat([]byte{0xFF}, len(dm32Tags)*dm32Page)
		for i, tag := range dm32Tags { // ogni pagina con la sua etichetta, vuota
			pg := img[i*dm32Page:][:dm32Page]
			for k := range pg[:dm32Page-1] {
				pg[k] = 0
			}
			pg[dm32Page-1] = tag
		}
		// contatti: indice con tutte le voci libere tranne 1 (gruppo 91), 2 (privata
		// 2221001), 4 (a tutti), 171 (gruppo 222, sulla seconda pagina), 5 (tipo non previsto)
		idx := dm32PageOf(img, 0x0B)
		for k := 0; k < 100; k++ {
			idx[0x10+k] = 0xFF
		}
		mk := func(k int, typ byte, num uint32) {
			idx[0x10+(k-1)/8] &^= 1 << (uint(k-1) % 8)
			r := dm32PageOf(img, byte(0x44+(k-1)/170))[((k-1)%170)*24:][:24]
			copy(r[2:], "Voce")
			r[0x13], r[0x14], r[0x15], r[0x16] = byte(num), byte(num>>8), byte(num>>16), typ
		}
		mk(1, 4, 91)
		mk(2, 3, 2221001)
		mk(4, 5, 16777215)
		mk(171, 4, 222)
		mk(5, 9, 7)
		get := func(i int) *Chan { return f.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := f.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		set(0, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000})
		if c := get(0); c == nil || c.Dig || c.CC != "" || c.Slot != 0 || c.Contact != "" {
			t.Fatalf("%s: canale analogico: %+v", id, c)
		}
		// canale DMR nuovo senza dati: codice colore 1, slot 1, nessun contatto
		set(1, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
		if c := get(1); c == nil || !c.Dig || c.CC != "1" || c.Slot != 1 || c.Contact != "" {
			t.Fatalf("%s: canale DMR nuovo: %+v", id, c)
		}
		before := append([]byte{}, img...)
		set(1, get(1))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria: %s", id, diffRanges(before, img))
		}
		for _, v := range []struct {
			cc   string
			slot int
			ct   string
			ref  int
		}{{"12", 2, "p2221001", 2}, {"", 0, "*", 4}, {"0", 1, "222", 171}, {"", 0, "91", 1}, {"", 0, "", 0}} {
			c := get(1)
			wantCC, wantSlot := c.CC, c.Slot
			if v.cc != "" {
				c.CC, wantCC = v.cc, v.cc
			}
			if v.slot != 0 {
				c.Slot, wantSlot = v.slot, v.slot
			}
			c.Contact = v.ct
			set(1, c)
			g := get(1)
			if g.CC != wantCC || g.Slot != wantSlot || g.Contact != strings.ToUpper(v.ct) || dm32TxContact(img, 2) != v.ref {
				t.Fatalf("%s: %+v → %+v (riferimento %d)", id, v, g, dm32TxContact(img, 2))
			}
		}
		// i contatti e il loro indice non cambiano mai
		for _, tag := range []byte{0x0B, 0x44, 0x45, 0x46, 0x47, 0x48} {
			o := dm32Slot(tag)
			if !bytes.Equal(img[o:o+dm32Page], before[o:o+dm32Page]) {
				t.Fatalf("%s: pagina dei contatti %02X cambiata", id, tag)
			}
		}
		// riferimento a una voce di tipo non previsto: resta com'è
		dm32UpdateTxContact(img, 2, 5, true)
		c := get(1)
		if c.Contact != "" {
			t.Fatalf("%s: voce di tipo sconosciuto mostrata come %q", id, c.Contact)
		}
		c.Name = "Rinominato"
		set(1, c)
		if dm32TxContact(img, 2) != 5 {
			t.Fatalf("%s: il riferimento sconosciuto è stato cambiato", id)
		}
		// errori: niente cambia
		before = append(before[:0], img...)
		for _, bad := range []*Chan{
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Narrow: true, CC: "16", Contact: "333"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Narrow: true, Slot: 3, Contact: "333"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Narrow: true, Contact: "P0"},
		} {
			for _, i := range []int{1, 2} {
				if err := f.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
				if !bytes.Equal(before, img) {
					t.Fatalf("%s: un errore ha cambiato la memoria (%+v): %s", id, bad, diffRanges(before, img))
				}
			}
		}
		// un contatto che manca viene aggiunto nella prima voce libera (la 3) e
		// l'indice viene rifatto. Valori attesi calcolati a mano:
		//   voci usate 1, 2, 3, 4, 5, 171 → 6; gruppi (1, 3, 171) → 3; a tutti (4) → 1
		//   tabella di bit: byte 0 = E0 (voci 1-5), byte 21 = FB (voce 171)
		//   per nome («TG 333» prima di «Voce»): 3, 1, 2, 4, 5, 171
		//   per numero (7, 91, 222, 333, 2221001, 16777215): 5, 1, 171, 3, 2, 4
		//   tipo nei 4 bit alti: gruppo 4, privata 3, a tutti 5; la voce 5 (tipo non previsto) conta come 3
		c = get(1)
		c.Contact = "333"
		set(1, c)
		if g := get(1); g.Contact != "333" || dm32TxContact(img, 2) != 3 {
			t.Fatalf("%s: contatto nuovo: %+v, riferimento %d", id, g, dm32TxContact(img, 2))
		}
		rec := dm32PageOf(img, 0x44)[2*24:][:24]
		wantRec := append([]byte{0, 0}, "TG 333"...)
		wantRec = append(wantRec, make([]byte, 11)...)
		wantRec = append(wantRec, 0x4D, 0x01, 0x00, 0x04, 0x00) // 333 = 014Dh, gruppo
		if !bytes.Equal(rec, wantRec) {
			t.Fatalf("%s: voce nuova % X\n  attesa % X", id, rec, wantRec)
		}
		idx = dm32PageOf(img, 0x0B)
		if !bytes.Equal(idx[:5], []byte{6, 0, 3, 0, 1}) || idx[0x10] != 0xE0 || idx[0x10+21] != 0xFB || idx[dm32Page-1] != 0x0B {
			t.Fatalf("%s: contatori % X, bit %02X %02X", id, idx[:5], idx[0x10], idx[0x10+21])
		}
		for k := 0; k < 100; k++ {
			if k != 0 && k != 21 && idx[0x10+k] != 0xFF {
				t.Fatalf("%s: tabella di bit, byte %d = %02X", id, k, idx[0x10+k])
			}
		}
		byName := []byte{0x03, 0x40, 0x01, 0x40, 0x02, 0x30, 0x04, 0x50, 0x05, 0x30, 0xAB, 0x40, 0xFF, 0xFF}
		byNum := []byte{0x05, 0x30, 0x01, 0x40, 0xAB, 0x40, 0x03, 0x40, 0x02, 0x30, 0x04, 0x50, 0xFF, 0xFF}
		if !bytes.Equal(idx[0x100:0x100+14], byName) || !bytes.Equal(idx[0x740:0x740+14], byNum) {
			t.Fatalf("%s: elenchi ordinati\n  per nome   % X\n  per numero % X", id, idx[0x100:0x100+14], idx[0x740:0x740+14])
		}
		// lo stesso contatto chiesto di nuovo non si raddoppia; una privata nuova va nella voce 6
		c = get(2)
		if c == nil {
			c = &Chan{Name: "DUE", Rx: 430200000, Tx: 430200000, Narrow: true, Dig: true}
		}
		c.Contact = "333"
		set(2, c)
		c.Contact = "p7654321"
		set(2, c)
		if dm32TxContact(img, 3) != 6 || idx[0] != 7 || idx[2] != 3 || get(2).Contact != "P7654321" {
			t.Fatalf("%s: seconda aggiunta: riferimento %d, voci %d, gruppi %d", id, dm32TxContact(img, 3), idx[0], idx[2])
		}
		// indice mai scritto (pagina tutta FF): si parte da zero
		img2 := bytes.Repeat([]byte{0xFF}, len(dm32Tags)*dm32Page)
		dm32AddContact(img2, 0, dmrAll, dmrMaxID, []byte("All Call"))
		i2 := dm32PageOf(img2, 0x0B)
		if !bytes.Equal(i2[:5], []byte{1, 0, 0, 0, 1}) || i2[0x10] != 0xFE || !bytes.Equal(i2[0x100:0x104], []byte{0x01, 0x50, 0xFF, 0xFF}) ||
			!bytes.Equal(i2[0x740:0x744], []byte{0x01, 0x50, 0xFF, 0xFF}) || i2[5] != 0 || i2[dm32Page-1] != 0x0B || dm32PageOf(img2, 0x44)[dm32Page-1] != 0x44 {
			t.Fatalf("%s: indice nato da zero: % X", id, i2[:0x12])
		}
	}
	if n == 0 {
		t.Fatal("nessuna scheda DM-32UV")
	}
}

// colonne DMR nell'esportazione in tabella: ci sono solo se servono
func TestChanSheetDmr4104(t *testing.T) {
	chs := []*Chan{
		{Name: "FM", Rx: 145500000, Tx: 145500000},
		{Name: "DMR", Rx: 430100000, Tx: 435100000, Dig: true, CC: "3", Slot: 2, Contact: "222"},
		{Name: "DMR2", Rx: 430100000, Tx: 435100000, Dig: true},
	}
	sh := chanSheet("tyt-md380", chs, []int{0, 1, 2})
	h := sh.Rows[0]
	if n := len(h); h[n-3].S != "Codice colore" || h[n-2].S != "Slot" || h[n-1].S != "Contatto" {
		t.Fatalf("intestazione: %+v", h)
	}
	for k, want := range [][3]string{{"", "", ""}, {"3", "2", "222"}, {"", "", ""}} {
		r := sh.Rows[k+1]
		if n := len(r); len(r) != len(h) || r[n-3].S != want[0] || r[n-2].S != want[1] || r[n-1].S != want[2] {
			t.Fatalf("riga %d: %+v", k+1, r)
		}
	}
	// senza dati DMR fra i canali scelti le colonne non compaiono
	sh2 := chanSheet("tyt-md380", chs, []int{0, 2})
	if len(sh2.Rows[0]) != len(h)-3 {
		t.Fatalf("colonne DMR senza dati: %d colonne", len(sh2.Rows[0]))
	}
	if _, err := exportSheet(sh, "csv"); err != nil {
		t.Fatal(err)
	}
}

// un canale DMR che arriva da un'altra radio: il contatto passa alle radio che lo
// aggiungono da sole (dalla fine della 4.104 anche AnyTone, DR-1801UV e DM-32UV),
// non a quelle senza la colonna. Il tipo «a scelta» (contatto preso solo fra
// quelli della radio, senza copia) resta nel codice ma nessuna scheda lo usa più
func TestGenAdaptContatto4104(t *testing.T) {
	src := &Chan{Name: "DMR", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "5", Slot: 2, Contact: "222", Scan: true}
	for id, want := range map[string]string{"tyt-md380": "222", "bf-rd5r": "222", "ogd77": "222", "at-d878uv": "222", "bf-dr1801uv": "222", "bf-dm32uv": "222", "rtl-rt5d": "222", "bj-dm5000": "222", "rt-rt83": "222", "kyd-rt73": "222"} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		rep := &Report{}
		n := genAdapt(src, m, "prova", rep)
		if n == nil {
			t.Fatalf("%s: canale non copiato: %v", id, rep.Warnings)
		}
		if n.Contact != want || n.CC != "5" || n.Slot != 2 {
			t.Fatalf("%s: %+v", id, n)
		}
		warned := false
		for _, w := range rep.Warnings {
			warned = warned || strings.Contains(w, "contatto 222 non copiato")
		}
		if warned != modelDmrPick(m) {
			t.Fatalf("%s: avviso %v: %v", id, warned, rep.Warnings)
		}
	}
}
