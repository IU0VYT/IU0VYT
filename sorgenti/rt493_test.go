//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
)

// mem493: memoria di una RT-493 scritta a mano dalla scheda dei fatti: canale 1
// 446,00625 MHz con 114,8 Hz, stretto, bassa potenza, nella scansione; canale 130
// 462,5750 MHz con DCS 743 invertito, largo, alta potenza, fuori dalla scansione,
// con compander, scrambler 5, codice speciale e «learn code»
func mem493() []byte {
	mem := rt493Fam{}.blankImg(genByID["rtl-rt493"])
	copy(mem[0x00:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x7C, 0x04, 0x7C, 0x04, 0x00})
	a := 129 * 16
	copy(mem[a:], []byte{0x00, 0x75, 0x25, 0x46, 0x00, 0x75, 0x25, 0x46, 0xE3, 0xA9, 0xE3, 0xA9, 0x95})
	copy(mem[0x0C70+4*129:], []byte{0x12, 0x34, 0x56, 0x78})
	mem[0x0F90] = 0x01          // scansione: canale 1
	mem[0x0FE0] = 0x02          // potenza alta: canale 130 (seconda riga, bit 1)
	mem[0x0FC0] = 0x02          // learn code: canale 130
	for i, a := range rt493Pw { // password di programmazione della radio
		mem[a] = byte(0xA1 + i)
	}
	return mem
}

// 4.93: Radtel RT-493 dal programma del costruttore: canali, tabelle di bit, byte che
// non sono del canale, spostamento, lettura e scrittura con la radio simulata
func TestRT493(t *testing.T) {
	m := genByID["rtl-rt493"]
	if m == nil || !m.NoChirp || m.Slots != 199 || m.Baud != 9600 || string(rt493Spec.magic) != "PHOGR\x89\x83" {
		t.Fatalf("modello diverso dalla scheda: %+v", m)
	}
	f := m.Fam
	mem := mem493()
	a, b := f.Get(m, mem, 0), f.Get(m, mem, 129)
	if a == nil || a.Rx != 446006250 || a.Tx != 446006250 || a.TxTone != "114.8" || a.RxTone != "114.8" || !a.Narrow || a.Power != 2 || !a.Scan {
		t.Fatalf("canale 1 letto %+v", a)
	}
	if b == nil || b.Rx != 462575000 || b.TxTone != "D743I" || b.RxTone != "D743I" || b.Narrow || b.Power != 0 || b.Scan {
		t.Fatalf("canale 130 letto %+v", b)
	}
	n := 0
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, mem, i) != nil {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d canali pieni invece di 2 (le posizioni a zero sono vuote)", n)
	}
	// riscrivere i canali letti non cambia niente
	out := append([]byte{}, mem...)
	for _, i := range []int{0, 129} {
		if err := f.Set(m, out, i, f.Get(m, mem, i)); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(out, mem) {
		t.Fatalf("canali riscritti diversi: %v", diffRanges(mem, out))
	}
	// canale nuovo nell'ultima posizione: banda larga, nessuna opzione, bit giusti;
	// i byte 13-15 di ogni riga (password e impostazioni) non cambiano mai
	gen := func(img []byte) []byte {
		var g []byte
		for r := 0; r < 199; r++ {
			g = append(g, img[r*16+13:r*16+16]...)
		}
		return g
	}
	nc := &Chan{Rx: 145500000, Tx: 144900000, TxTone: "88.5", Power: 0, Scan: true}
	if err := f.Set(m, out, 198, nc); err != nil {
		t.Fatal(err)
	}
	g := f.Get(m, out, 198)
	if g == nil || g.Rx != 145500000 || g.Tx != 144900000 || g.TxTone != "88.5" || g.RxTone != "" || g.Narrow || g.Power != 0 || !g.Scan {
		t.Fatalf("canale 199 riletto %+v", g)
	}
	if out[198*16+12] != 0x10 || out[0x0FA0+8] != 0x40 || out[0x0FE0+8] != 0x40 || out[0x0FC0+8] != 0 {
		t.Fatalf("canale 199: opzioni %02X, scansione %02X, potenza %02X", out[198*16+12], out[0x0FA0+8], out[0x0FE0+8])
	}
	// trasmissione disabilitata, potenza bassa, stretto
	if err := f.Set(m, out, 198, &Chan{Rx: 433500000, Tx: 433500000, TxOff: true, Narrow: true, Power: 2}); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, out, 198); g == nil || !g.TxOff || !g.Narrow || g.Power != 2 || g.Scan {
		t.Fatalf("canale 199 senza trasmissione riletto %+v", g)
	}
	// le opzioni del canale restano cambiando frequenza e toni
	x := *b
	x.TxTone, x.RxTone, x.Rx, x.Tx = "", "D023N", 446093750, 446093750
	if err := f.Set(m, out, 129, &x); err != nil || out[129*16+12] != 0x95 || !bytes.Equal(out[0x0C70+4*129:0x0C70+4*129+4], []byte{0x12, 0x34, 0x56, 0x78}) || out[0x0FC0]&2 == 0 {
		t.Fatalf("opzioni del canale 130 cambiate: %02X (%v)", out[129*16+12], err)
	}
	if g := f.Get(m, out, 129); g.RxTone != "D023N" || g.TxTone != "" {
		t.Fatalf("toni del canale 130 riletti %q %q", g.TxTone, g.RxTone)
	}
	// spostamento: il canale 130 va al posto 3 con opzioni, codice e bit; poi si cancella
	raw := f.Rec(m, mem, 129)
	mv := append([]byte{}, mem...)
	f.PutRec(m, mv, 2, raw)
	if err := f.Set(m, mv, 129, nil); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, mv, 2); !chanEqual(g, b) || mv[2*16+12] != 0x95 || !bytes.Equal(mv[0x0C70+8:0x0C70+12], []byte{0x12, 0x34, 0x56, 0x78}) ||
		mv[0x0FD0]&4 == 0 || mv[0x0FB0]&4 == 0 || mv[0x0F90]&4 != 0 {
		t.Fatalf("canale spostato %+v, opzioni %02X", g, mv[2*16+12])
	}
	if f.Get(m, mv, 129) != nil || mv[0x0FE0] != 0 || mv[0x0FC0] != 0 || !bytes.Equal(mv[0x0C70+4*129:0x0C70+4*129+4], ff4) {
		t.Fatalf("canale 130 non cancellato del tutto")
	}
	if !bytes.Equal(gen(out), gen(mem)) || !bytes.Equal(gen(mv), gen(mem)) {
		t.Fatalf("byte 13-15 delle righe cambiati")
	}

	// il collegamento
	el := f.(rt493Fam).emu(m, mem).(*rbEmu)
	img, err := cable490(t, m, el, nil)
	if err != nil || !bytes.Equal(img, mem) {
		t.Fatalf("lettura: %v, differenze %v", err, diffRanges(mem, img))
	}
	if len(el.log) != rt493Size/0x20 || el.log[0] != "R0000" || el.log[len(el.log)-1] != "R1000" {
		t.Fatalf("lettura: blocchi chiesti %v", el.log)
	}
	// scrittura di un file nato altrove (password diversa): la radio tiene la sua
	other := append([]byte{}, img...)
	for _, a := range rt493Pw {
		other[a] = 0x00
	}
	if err := f.Set(m, other, 9, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Scan: true, Power: 2}); err != nil {
		t.Fatal(err)
	}
	other[0x2E] = 7 // squelch
	el.log = nil
	if _, err := cable490(t, m, el, other); err != nil {
		t.Fatalf("scrittura: %v", err)
	}
	got := el.image()
	want := append([]byte{}, other...)
	for _, a := range rt493Pw {
		want[a] = mem[a]
	}
	if !bytes.Equal(got[:rt493Wend], want[:rt493Wend]) || !bytes.Equal(got[rt493Wend:], mem[rt493Wend:]) {
		t.Fatalf("memoria dopo la scrittura: %v", diffRanges(want, got))
	}
	if el.log[0] != "R0000" || el.log[1] != "W0000" || el.log[len(el.log)-1] != "W1000" || len(el.log) != 1+rt493Wend/0x10 {
		t.Fatalf("scrittura: blocchi %v … %v (%d)", el.log[:2], el.log[len(el.log)-1], len(el.log))
	}
	if g := f.Get(m, got, 9); g == nil || g.Rx != 446093750 || g.Power != 2 || !g.Scan {
		t.Fatalf("canale 10 riletto %+v", g)
	}
	// identificativo che il programma del costruttore rifiuta (ultimo byte diverso da FF)
	el2 := f.(rt493Fam).emu(m, mem).(*rbEmu)
	el2.ident = []byte("P3207\x00\x00\x00")
	if _, err := cable490(t, m, el2, nil); err == nil {
		t.Fatalf("identificativo senza FF finale accettato")
	}
	el2 = f.(rt493Fam).emu(m, mem).(*rbEmu)
	el2.ident = []byte("P3207\x00\x00\x00")
	if _, err := cable490(t, m, el2, other); err == nil || !bytes.Equal(el2.image(), mem) {
		t.Fatalf("scrittura con identificativo sbagliato: %v", err)
	}
	// un blocco rifiutato ferma la scrittura
	el3 := f.(rt493Fam).emu(m, mem).(*rbEmu)
	el3.ackW = 0x15
	if _, err := cable490(t, m, el3, other); err == nil || !bytes.Equal(el3.image(), mem) {
		t.Fatalf("blocco rifiutato: %v", err)
	}
}

// 4.93: impostazioni della RT-493: posto, maschera e valori di ogni voce, come nella
// finestra del programma del costruttore; gli altri bit del byte non cambiano
func TestRT493Settings(t *testing.T) {
	const id = "rtl-rt493"
	img := make([]byte, rt493Size)
	tb := settingsFor(id, img)
	if tb == nil || len(tb.Settings) != 19 { // 4.94: + la password in sola lettura
		t.Fatalf("tabella assente o con un altro numero di voci")
	}
	if settingsFor(id, img[:0x100]) != nil {
		t.Fatalf("tabella data a una memoria troppo corta")
	}
	seen := map[string]bool{}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		if seen[d.Key] || d.ItLabel == "" {
			t.Fatalf("voce %q doppia o senza nome", d.Key)
		}
		seen[d.Key] = true
		if d.Key == "progpw" { // 4.94: sola lettura, vuota su una memoria a zero
			if v, err := readSetting(d, img); err != nil || v != "" || !d.RO {
				t.Fatalf("password su memoria a zero: %q (%v)", v, err)
			}
			continue
		}
		if v, err := readSetting(d, img); err != nil || (v != "0" && v != "false") {
			t.Fatalf("%s su memoria a zero: %q (%v)", d.Key, v, err)
		}
	}
	for _, x := range []struct {
		key, val string
		addr     int
		mask     byte
		want     byte
	}{
		{"squelch", "9", 0x2E, 0xFF, 9}, {"tot", "40", 0x2F, 0xFF, 40}, {"voice", "2", 0x2D, 0x03, 2},
		{"beep", "true", 0x2D, 0x04, 4}, {"save", "true", 0x2D, 0x08, 8}, {"savetype", "4", 0x7F, 0xFF, 4},
		{"light", "6", 0x7D, 0xFF, 6}, {"tail", "1", 0x6F, 0xFF, 1}, {"warn", "true", 0x6D, 0x01, 1},
		{"scan", "true", 0x6E, 0x01, 1}, {"voxsw", "true", 0x3D, 0x01, 1}, {"voxlevel", "9", 0x3E, 0xFF, 9},
		{"voxdelay", "5", 0x3F, 0xFF, 5}, {"keytops", "7", 0xED, 0xFF, 7}, {"key1s", "1", 0xCD, 0xFF, 1},
		{"key2s", "6", 0xCE, 0xFF, 6}, {"keytopl", "5", 0xEE, 0xFF, 5}, {"key1l", "2", 0xDD, 0xFF, 2},
	} {
		var d *setDef
		for i := range tb.Settings {
			if tb.Settings[i].Key == x.key {
				d = &tb.Settings[i]
			}
		}
		if d == nil {
			t.Fatalf("voce %s assente", x.key)
		}
		for _, fill := range []byte{0x00, 0xFF} {
			mod := append([]byte{}, img...)
			mod[x.addr] = fill &^ x.mask
			ref := append([]byte{}, mod...)
			if err := writeSetting(d, mod, x.val); err != nil {
				t.Fatalf("%s = %s: %v", x.key, x.val, err)
			}
			ref[x.addr] = fill&^x.mask | x.want
			if !bytes.Equal(mod, ref) {
				t.Fatalf("%s = %s scrive %02X a 0x%03X (atteso %02X)", x.key, x.val, mod[x.addr], x.addr, ref[x.addr])
			}
			if v, err := readSetting(d, mod); err != nil || v != x.val {
				t.Fatalf("%s riletta %q (%v)", x.key, v, err)
			}
		}
	}
	// valori di fabbrica del programma del costruttore
	blank := rt493Fam{}.blankImg(genByID[id])
	for k, w := range map[string]string{"squelch": "5", "tot": "4", "voice": "1", "beep": "true", "save": "true", "savetype": "1", "light": "2", "voxlevel": "5", "key2s": "6"} {
		for i := range tb.Settings {
			if d := &tb.Settings[i]; d.Key == k {
				if v, err := readSetting(d, blank); err != nil || v != w {
					t.Fatalf("file nuovo: %s = %q (%v), atteso %s", k, v, err, w)
				}
			}
		}
	}
}

// 4.93: i nove modelli «PHOGR» della 4.90 (RB37, RB637, RB689, RT86S EU, RT86A EU, RT48H,
// RT648H, C5B, C65B): la scrittura rilegge il primo blocco e non cambia mai i sei caratteri della password di programmazione della
// radio; le classi di CHIRP della famiglia scrivono come prima (nessuna lettura in più)
func TestPHOGRPassword493(t *testing.T) {
	for _, id := range []string{"rt-rb37", "rt-rb637", "rt-rb689", "rt-rt86s-eu", "rt-rt86a-eu", "rt-rt48h", "rt-rt648h", "rt-c5b", "rt-c65b"} {
		m := genByID[id]
		sp := rt21o(m).spec
		mem := mem490(sp.memsize)
		el := m.Fam.(rt21Fam).emu(m, mem).(*rbEmu)
		other := append([]byte{}, mem...)
		for _, a := range rt493Pw {
			other[a] = 0xFF // file senza password
		}
		other[0x2E] = 3
		if _, err := cable490(t, m, el, other); err != nil {
			t.Fatalf("%s: scrittura %v", id, err)
		}
		got, want := el.image(), append([]byte{}, other...)
		for _, a := range rt493Pw {
			want[a] = mem[a]
		}
		end := sp.ranges[0][1]
		if !bytes.Equal(got[:end], want[:end]) {
			t.Fatalf("%s: memoria dopo la scrittura: %v", id, diffRanges(want[:end], got[:end]))
		}
		if el.log[0] != "R0000" || el.log[1] != "W0000" || len(el.log) != 1+end/0x10 {
			t.Fatalf("%s: blocchi %v (%d)", id, el.log[:2], len(el.log))
		}
		for _, a := range rt493Pw {
			if other[a] != 0xFF {
				t.Fatalf("%s: l'immagine passata alla scrittura è stata modificata", id)
			}
		}
	}
	for _, id := range []string{"rt-rt86a", "rt-rt86s", "rt-rb26", "rt-rb89", "rt-rt76"} {
		m := genByID[id]
		sp := rt21o(m).spec
		if sp.keepFirst != nil {
			t.Fatalf("%s: classe di CHIRP, deve scrivere come CHIRP", id)
		}
		mem := mem490(sp.memsize)
		el := m.Fam.(rt21Fam).emu(m, mem).(*rbEmu)
		if _, err := cable490(t, m, el, mem); err != nil || el.log[0] != "W0000" {
			t.Fatalf("%s: scrittura %v, primo blocco %v", id, err, el.log[:1])
		}
	}
}
