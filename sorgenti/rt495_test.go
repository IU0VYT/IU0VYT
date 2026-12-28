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
	"strings"
	"testing"
)

// memoria di prova di RT48 / RT648: due canali (114,8 Hz; DCS 743 invertito), password
// «ABC123», opzioni del canale 2 tutte accese (0xFD: resta spento solo il bit 1)
func mem495() []byte {
	mem := make([]byte, 0x120)
	for i := 0x20; i < 0x100; i += 16 {
		copy(mem[i:], bytes.Repeat([]byte{0xFF}, 13))
	}
	copy(mem[0:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x7C, 0x04, 0x7C, 0x04, 0x00})
	copy(mem[16:], []byte{0x00, 0x75, 0x25, 0x46, 0x00, 0x75, 0x25, 0x46, 0xE3, 0xA9, 0xE3, 0xA9, 0xFD})
	for i, a := range rt493Pw {
		mem[a] = "ABC123"[i]
	}
	mem[0x2D], mem[0x2E], mem[0x2F] = 0x0D, 5, 4
	mem[0x3D], mem[0x3E], mem[0x3F] = 1, 3, 2
	mem[0x4E], mem[0x4F] = 0x01, 0x80 // in scansione: canali 1 e 16
	mem[0x6D], mem[0x6E], mem[0x6F] = 1, 2, 3
	for a := 0x100; a < 0x120; a++ {
		mem[a] = byte(a * 7)
	}
	return mem
}

// 4.95: Retevis RT48 e RT648 (programmi del costruttore «RT48» 1.7 e «RT648» 1.8): fatti
// della scheda, canali, byte che non si toccano, collegamento con la radio simulata
func TestRT48(t *testing.T) {
	for _, id := range []string{"rt-rt48", "rt-rt648"} {
		m := genByID[id]
		if m == nil || !m.NoChirp || m.Slots != 16 || m.Baud != 9600 || !m.HasScan || m.NameMax != 0 {
			t.Fatalf("%s: modello diverso dalla scheda: %+v", id, m)
		}
		f := m.Fam.(rt21Fam)
		sp := rt21o(m).spec
		if string(sp.magic) != "PHOGRS]" || sp.block != 0x20 || sp.wblock != 0x10 || sp.memsize != 0x120 || len(sp.keepFirst) != 6 ||
			len(sp.ranges) != 1 || sp.ranges[0] != [2]int{0, 0x120} {
			t.Fatalf("%s: collegamento diverso dalla scheda", id)
		}
		mem := mem495()
		a, b := f.Get(m, mem, 0), f.Get(m, mem, 1)
		if a == nil || a.Rx != 446006250 || a.Tx != 446006250 || a.TxTone != "114.8" || a.RxTone != "114.8" || !a.Narrow || a.Power != 2 || !a.Scan {
			t.Fatalf("%s: canale 1 letto %+v", id, a)
		}
		if b == nil || b.Rx != 462575000 || b.TxTone != "D743I" || b.RxTone != "D743I" || b.Narrow || b.Power != 0 || b.Scan {
			t.Fatalf("%s: canale 2 letto %+v", id, b)
		}
		for i := 2; i < 16; i++ {
			if f.Get(m, mem, i) != nil {
				t.Fatalf("%s: canale %d inesistente letto", id, i+1)
			}
		}
		// riscrivere i canali letti non cambia niente
		out := append([]byte{}, mem...)
		for i := 0; i < 2; i++ {
			if err := f.Set(m, out, i, f.Get(m, mem, i)); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(out, mem) {
			t.Fatalf("%s: canali riscritti diversi: %v", id, diffRanges(mem, out))
		}
		// canale nuovo all'ultimo posto, poi cambi di banda, potenza e scansione: cambiano solo
		// i bit 0x30 del byte 12 e il bit del canale a 0x4F
		if err := f.Set(m, out, 15, &Chan{Rx: 462562500, Tx: 462562500, TxTone: "88.5", Power: 0, Scan: true}); err != nil {
			t.Fatal(err)
		}
		g := f.Get(m, out, 15)
		if g == nil || g.Rx != 462562500 || g.TxTone != "88.5" || g.RxTone != "" || g.Narrow || g.Power != 0 || !g.Scan || out[15*16+12] != 0x30 {
			t.Fatalf("%s: canale nuovo riletto %+v (%02X)", id, g, out[15*16+12])
		}
		if err := f.Set(m, out, 15, &Chan{Rx: 462562500, Tx: 462562500, Narrow: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, out, 15); g == nil || !g.Narrow || g.Power != 2 || g.Scan || out[15*16+12] != 0x00 || out[0x4F] != 0x00 || out[0x4E] != 0x01 {
			t.Fatalf("%s: canale 16 riletto %+v (%02X, scansione %02X %02X)", id, g, out[15*16+12], out[0x4E], out[0x4F])
		}
		// le opzioni del canale 2 (blocco del canale occupato compreso) restano cambiando il resto
		x := *b
		x.TxTone, x.RxTone, x.Rx, x.Tx, x.Narrow, x.Power, x.Scan = "", "D023N", 446093750, 446093750, true, 2, true
		if err := f.Set(m, out, 1, &x); err != nil || out[16+12] != 0xCD || out[0x4E] != 0x03 {
			t.Fatalf("%s: opzioni del canale 2: %02X, scansione %02X (%v)", id, out[16+12], out[0x4E], err)
		}
		// spostamento del canale 2 al posto 6 e cancellazione: opzioni e scansione lo seguono
		mv := append([]byte{}, mem...)
		f.PutRec(m, mv, 5, f.Rec(m, mem, 1))
		f.PutRec(m, mv, 6, f.Rec(m, mem, 0))
		if err := f.Set(m, mv, 1, nil); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, mv, 5); !chanEqual(g, b) || mv[5*16+12] != 0xFD {
			t.Fatalf("%s: canale spostato %+v, opzioni %02X", id, g, mv[5*16+12])
		}
		if g := f.Get(m, mv, 6); !chanEqual(g, a) || mv[0x4E] != 0x41 || f.Get(m, mv, 1) != nil {
			t.Fatalf("%s: canale 1 copiato al posto 7 %+v, scansione %02X", id, g, mv[0x4E])
		}
		// password, impostazioni (byte 13-15 delle righe) e ultima riga: mai toccate dai canali
		keep := func(img []byte) []byte {
			var k []byte
			for r := 0; r < 16; r++ {
				k = append(k, img[r*16+13:r*16+16]...)
			}
			k[4*3+1], k[4*3+2] = 0, 0 // 0x4E e 0x4F: bit della scansione
			return append(k, img[0x100:]...)
		}
		if !bytes.Equal(keep(out), keep(mem)) || !bytes.Equal(keep(mv), keep(mem)) {
			t.Fatalf("%s: byte delle impostazioni cambiati", id)
		}

		// collegamento: lettura identica alla memoria, nove blocchi da 0x20
		el := f.emu(m, mem).(*rbEmu)
		img, err := cable490(t, m, el, nil)
		if err != nil || !bytes.Equal(img, mem) {
			t.Fatalf("%s: lettura: %v, differenze %v", id, err, diffRanges(mem, img))
		}
		if len(el.log) != 9 || el.log[0] != "R0000" || el.log[8] != "R0100" {
			t.Fatalf("%s: lettura: blocchi %v", id, el.log)
		}
		// scrittura di un file con un'altra password: la radio tiene la sua
		other := append([]byte{}, out...)
		for _, a := range rt493Pw {
			other[a] = 0xFF
		}
		other[0x2E] = 7
		el.log = nil
		if _, err := cable490(t, m, el, other); err != nil {
			t.Fatalf("%s: scrittura: %v", id, err)
		}
		want := append([]byte{}, other...)
		for _, a := range rt493Pw {
			want[a] = mem[a]
		}
		if got := el.image(); !bytes.Equal(got, want) {
			t.Fatalf("%s: memoria dopo la scrittura: %v", id, diffRanges(want, got))
		}
		if el.log[0] != "R0000" || el.log[1] != "W0000" || el.log[len(el.log)-1] != "W0110" {
			t.Fatalf("%s: scrittura: blocchi %v", id, el.log)
		}
		// un'altra radio della famiglia (saluto diverso) non risponde a questa scheda
		o := genByID["rt-rt19"]
		el3 := o.Fam.(rt21Fam).emu(o, make([]byte, rt21o(o).spec.memsize)).(*rbEmu)
		if _, err := cable490(t, m, el3, nil); err == nil {
			t.Fatalf("%s: letta una RT19", id)
		}
	}
}

// 4.95: impostazioni di RT48 e RT648: posto, maschera e valori scritti a mano dalla scheda
func TestRT48Settings(t *testing.T) {
	type w struct {
		key, val string
		off      int
		want     byte
	}
	ws := []w{{"squelch", "9", 0x2E, 9}, {"tot", "40", 0x2F, 40}, {"voice", "2", 0x2D, 0x0E}, {"beep", "false", 0x2D, 0x09},
		{"save", "false", 0x2D, 0x05}, {"savetype", "1", 0x2D, 0x1D}, {"warn", "2", 0x6D, 2}, {"voxsw", "false", 0x3D, 0},
		{"voxlevel", "9", 0x3E, 9}, {"voxdelay", "5", 0x3F, 5}, {"key1s", "5", 0x6E, 5}, {"key2s", "0", 0x6F, 0}}
	for _, id := range []string{"rt-rt48", "rt-rt648"} {
		tb := rtvSetTable(id)
		if tb == nil || tb.Size != 0x120 || len(tb.Settings) != len(ws)+1 {
			t.Fatalf("%s: tabella delle impostazioni diversa dalla scheda", id)
		}
		base := mem495()
		for _, x := range ws {
			img := append([]byte{}, base...)
			var d *setDef
			for k := range tb.Settings {
				if tb.Settings[k].Key == x.key {
					d = &tb.Settings[k]
				}
			}
			if d == nil {
				t.Fatalf("%s: voce %s mancante", id, x.key)
			}
			if err := writeSetting(d, img, x.val); err != nil {
				t.Fatalf("%s %s: %v", id, x.key, err)
			}
			if img[x.off] != x.want {
				t.Fatalf("%s %s = %s: 0x%02X = %02X, atteso %02X", id, x.key, x.val, x.off, img[x.off], x.want)
			}
			if got, err := readSetting(d, img); err != nil || got != x.val {
				t.Fatalf("%s %s: riletto %q (%v)", id, x.key, got, err)
			}
			img[x.off] = base[x.off]
			if !bytes.Equal(img, base) {
				t.Fatalf("%s %s: cambia altri byte: %v", id, x.key, diffRanges(base, img))
			}
		}
		pw := tb.Settings[len(tb.Settings)-1]
		if pw.Key != "progpw" || !pw.RO {
			t.Fatalf("%s: l'ultima voce non è la password in sola lettura", id)
		}
		img := append([]byte{}, base...)
		if got, err := readSetting(&pw, img); err != nil || got != "ABC123" {
			t.Fatalf("%s: password letta %q (%v)", id, got, err)
		}
		if err := writeSetting(&pw, img, "000000"); err == nil || !strings.HasPrefix(string(img[0x0D:0x10]), "ABC") {
			t.Fatalf("%s: la password in sola lettura si è lasciata scrivere", id)
		}
	}
}

// memoria di prova del ripetitore RT97: intestazione «P3118» + gamma, canale 1 come
// nell'immagine di prova di CHIRP della RT97S (467,550 / 462,550 MHz, byte 14 = 0x15)
func mem97(rng byte) []byte {
	mem := bytes.Repeat([]byte{0xFF}, rt97sSize)
	copy(mem, []byte{'P', '3', '1', '1', '8', rng})
	copy(mem[0x10:], []byte{0x00, 0x50, 0x75, 0x46, 0x00, 0x50, 0x25, 0x46, 0x65, 0x13, 0x65, 0x13, 0x00, 0x00, 0x15, 0x00})
	copy(mem[0x330:], []byte{0x04, 0x4E, 0x22, 0x0C, 0x03, 0x00, 0x01, 0x08, 0x0B, 0x01, 0x01, 0x0A, 0x00, 0x02, 0x01, 0x00})
	return mem
}

// 4.95: ripetitore Retevis RT97 a frequenze libere (programma del costruttore «RT97» 1.5)
func TestRT97(t *testing.T) {
	m := genByID["rt-rt97"]
	if m == nil || !m.NoChirp || m.Slots != 16 || !m.HasScan || !m.NoTxOff || m.Baud != 9600 {
		t.Fatalf("modello diverso dalla scheda: %+v", m)
	}
	f := m.Fam.(rt97Fam)
	if _, ok := m.Fam.(interface{ noIdent() }); !ok {
		t.Fatal("la scheda deve restare fuori da «Identifica» (saluto «PROGRAM» comune)")
	}
	mem := mem97(0x13)
	a := f.Get(m, mem, 0)
	if a == nil || a.Rx != 467550000 || a.Tx != 462550000 || a.TxTone != "136.5" || a.RxTone != "136.5" || a.Narrow || a.Power != 0 || !a.Scan {
		t.Fatalf("canale 1 letto %+v", a)
	}
	out := append([]byte{}, mem...)
	if err := f.Set(m, out, 0, a); err != nil || !bytes.Equal(out, mem) {
		t.Fatalf("canale riscritto diverso: %v %v", err, diffRanges(mem, out))
	}
	// verso dello scostamento, scansione, banda e potenza: byte 14
	for _, tc := range []struct {
		c    Chan
		want byte
	}{
		{Chan{Rx: 453312500, Tx: 463312500, Scan: true, Power: 0}, 0x16},        // trasmissione più in alto
		{Chan{Rx: 463312500, Tx: 453312500, Scan: true, Power: 2}, 0x05},        // più in basso, potenza bassa
		{Chan{Rx: 433500000, Tx: 433500000, Narrow: true, Power: 0}, 0x18},      // uguali, stretto, fuori scansione
		{Chan{Rx: 400000000, Tx: 520000000, RxTone: "D023N", Scan: true}, 0x16}, // limiti della gamma
	} {
		c := tc.c
		if err := f.Set(m, out, 3, &c); err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		g := f.Get(m, out, 3)
		if out[0x40+14] != tc.want || g == nil || g.Rx != c.Rx || g.Tx != c.Tx || g.Scan != c.Scan || g.Narrow != c.Narrow || g.Power != c.Power || g.RxTone != c.RxTone {
			t.Fatalf("%+v: byte 14 = %02X (atteso %02X), riletto %+v", c, out[0x40+14], tc.want, g)
		}
		if out[0x40+12] != 0 || out[0x40+13] != 0 || out[0x40+15] != 0 {
			t.Fatalf("canale nuovo con opzioni accese: % X", out[0x40:0x50])
		}
	}
	// gli altri bit di un canale esistente restano (blocco del canale occupato 0x20, PTT ID 0xC0, byte 12, 13, 15)
	copy(out[0x20:], []byte{0x00, 0x50, 0x75, 0x46, 0x00, 0x50, 0x25, 0x46, 0xFF, 0xFF, 0xFF, 0xFF, 0x07, 0x4B, 0xF5, 0xA0})
	g := f.Get(m, out, 1)
	g.Rx, g.Tx, g.Scan, g.Narrow, g.Power = 440000000, 445000000, false, true, 2
	if err := f.Set(m, out, 1, g); err != nil || !bytes.Equal(out[0x2C:0x30], []byte{0x07, 0x4B, 0xEA, 0xA0}) {
		t.Fatalf("opzioni del canale 2: % X (%v)", out[0x2C:0x30], err)
	}
	// frequenze fuori dalla gamma della radio letta: rifiutate senza toccare la memoria
	for rng, bad := range map[byte][2]int64{0x13: {399990000, 145000000}, 0x33: {433500000, 174010000}, 0x43: {449990000, 440000000}, 0x53: {390010000, 433500000}} {
		img := mem97(rng)
		before := append([]byte{}, img...)
		for _, fq := range bad {
			if err := f.Set(m, img, 5, &Chan{Rx: fq, Tx: fq}); err == nil || !bytes.Equal(img, before) {
				t.Fatalf("gamma %02X: frequenza %d accettata", rng, fq)
			}
			if err := f.Set(m, img, 5, &Chan{Rx: rt97Ranges[rng].Lo, Tx: fq}); err == nil || !bytes.Equal(img, before) {
				t.Fatalf("gamma %02X: trasmissione a %d accettata", rng, fq)
			}
		}
		if err := f.Set(m, img, 5, &Chan{Rx: rt97Ranges[rng].Lo, Tx: rt97Ranges[rng].Hi}); err != nil {
			t.Fatalf("gamma %02X: limiti rifiutati: %v", rng, err)
		}
	}
	if err := f.Set(m, out, 6, &Chan{Rx: 433500000, Tx: 433500000, TxOff: true}); err == nil {
		t.Fatal("canale di sola ricezione accettato")
	}
	if err := f.Set(m, out, 3, nil); err != nil || f.Get(m, out, 3) != nil {
		t.Fatal("canale non cancellato")
	}
	// la scheda RT97S non cambia: canali fissi GMRS e scansione sempre accesa, come CHIRP
	s := genByID["rt-rt97s"]
	if g := s.Fam.Get(s, mem, 0); g == nil || !g.Scan {
		t.Fatalf("RT97S: canale 1 letto %+v", g)
	}
	if err := s.Fam.Set(s, append([]byte{}, mem...), 1, &Chan{Rx: 433500000, Tx: 433500000}); err == nil {
		t.Fatal("RT97S: frequenza libera accettata")
	}

	// collegamento con la radio simulata: lettura intera, scrittura delle sole zone note
	el := f.emu(m, mem).(*rt97sEmu)
	img, err := cable490(t, m, el, nil)
	if err != nil || !bytes.Equal(img, mem) {
		t.Fatalf("lettura: %v, differenze %v", err, diffRanges(mem, img))
	}
	mod := append([]byte{}, out...)
	for a := 0x350; a < 0x380; a++ {
		mod[a] = 0x11 // zona che non si scrive
	}
	if _, err := cable490(t, m, el, mod); err != nil {
		t.Fatalf("scrittura: %v", err)
	}
	want := append([]byte{}, mod...)
	copy(want[0x350:0x380], mem[0x350:0x380])
	if got := el.image(); !bytes.Equal(got, want) {
		t.Fatalf("memoria dopo la scrittura: %v", diffRanges(want, got))
	}
	// impostazioni: le cinque della RT97S, allo stesso posto
	tb := settingsFor("rt-rt97", mem)
	ts := settingsFor("rt-rt97s", mem)
	if tb == nil || ts == nil || len(tb.Settings) != len(ts.Settings) || len(tb.Settings) != 5 {
		t.Fatalf("impostazioni diverse da quelle della RT97S")
	}
	for k := range tb.Settings {
		d, e := tb.Settings[k], ts.Settings[k]
		v1, err1 := readSetting(&d, mem)
		v2, err2 := readSetting(&e, mem)
		if d.Key != e.Key || err1 != nil || err2 != nil || v1 != v2 {
			t.Fatalf("voce %s: %q (%v) contro %q (%v)", d.Key, v1, err1, v2, err2)
		}
	}
}
