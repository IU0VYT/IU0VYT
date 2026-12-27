//go:build !windows

package main

import (
	"bytes"
	"strings"
	"testing"
)

// mem494: memoria scritta a mano dalla scheda dei fatti: canale 1 PMR stretto, potenza
// bassa, CTCSS 114,8, nella scansione; canale 2 a banda larga, potenza alta, DCS 743
// invertito, con tutte le opzioni del modello accese; password «ABC123»
func mem494(f ph494Fam) []byte {
	mem := f.o.blank()
	copy(mem[0:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x7C, 0x04, 0x7C, 0x04, 0x05})
	copy(mem[16:], []byte{0x00, 0x75, 0x25, 0x46, 0x00, 0x75, 0x25, 0x46, 0xE3, 0xA9, 0xE3, 0xA9, 0xF5})
	mem[f.o.scan] |= 1
	for _, t := range f.o.extra {
		mem[t] |= 2
	}
	for i, a := range rt493Pw {
		mem[a] = "ABC123"[i]
	}
	return mem
}

// 4.94: Radtel RT518 e Retevis RT97L dai programmi dei costruttori: canali, bit, byte
// che non sono del canale, file nuovo, collegamento, password conservata
func TestPH494(t *testing.T) {
	for _, tc := range []struct {
		id, magic string
		slots     int
		reads     int
		first     string
	}{
		{"rtl-rt518", "PHOGR\x35\x22", 22, (0x200 + 0x2C00) / 0x20, "W0400"},
		{"rt-rt97l", "PHOGR\x92\x25", 16, 0x100 / 0x20, ""},
	} {
		m := genByID[tc.id]
		if m == nil || !m.NoChirp || m.Slots != tc.slots || m.Baud != 9600 {
			t.Fatalf("%s: modello diverso dalla scheda: %+v", tc.id, m)
		}
		f := m.Fam.(ph494Fam)
		sp := f.o.spec
		if string(sp.magic) != tc.magic || sp.block != 0x20 || sp.wblock != 0x10 || !sp.lastFF || len(sp.keepFirst) != 6 {
			t.Fatalf("%s: collegamento diverso dalla scheda", tc.id)
		}
		// file nuovo: nessun canale, dimensione giusta
		blank := f.blankImg(m)
		if len(blank) != sp.memsize {
			t.Fatalf("%s: file nuovo di %d byte", tc.id, len(blank))
		}
		for i := 0; i < m.Slots; i++ {
			if f.Get(m, blank, i) != nil {
				t.Fatalf("%s: il file nuovo ha il canale %d", tc.id, i+1)
			}
		}
		mem := mem494(f)
		a, b := f.Get(m, mem, 0), f.Get(m, mem, 1)
		if a == nil || a.Rx != 446006250 || a.Tx != 446006250 || a.TxTone != "114.8" || a.RxTone != "114.8" || !a.Narrow || a.Power != 2 || !a.Scan {
			t.Fatalf("%s: canale 1 letto %+v", tc.id, a)
		}
		if b == nil || b.Rx != 462575000 || b.TxTone != "D743I" || b.RxTone != "D743I" || b.Narrow || b.Power != 0 || b.Scan {
			t.Fatalf("%s: canale 2 letto %+v", tc.id, b)
		}
		// riscrivere i canali letti non cambia niente
		out := append([]byte{}, mem...)
		for i := 0; i < 2; i++ {
			if err := f.Set(m, out, i, f.Get(m, mem, i)); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(out, mem) {
			t.Fatalf("%s: canali riscritti diversi: %v", tc.id, diffRanges(mem, out))
		}
		// i byte 13-15 di ogni riga (password e impostazioni) cambiano solo nei bit del canale
		gen := func(img []byte) []byte {
			var g []byte
			for r := 0; r < m.Slots; r++ {
				g = append(g, img[r*16+13:r*16+16]...)
			}
			return g
		}
		last := m.Slots - 1
		nc := &Chan{Rx: 145500000, Tx: 144900000, TxTone: "88.5", Power: 0, Scan: true}
		if err := f.Set(m, out, last, nc); err != nil {
			t.Fatal(err)
		}
		g := f.Get(m, out, last)
		if g == nil || g.Rx != 145500000 || g.Tx != 144900000 || g.TxTone != "88.5" || g.RxTone != "" || g.Narrow || g.Power != 0 || !g.Scan {
			t.Fatalf("%s: ultimo canale riletto %+v", tc.id, g)
		}
		so, sb := ph494Bit(f.o.scan, last)
		if out[last*16+12] != f.o.newOpt || out[so]&sb == 0 {
			t.Fatalf("%s: canale nuovo: opzioni %02X, scansione %02X", tc.id, out[last*16+12], out[so])
		}
		// trasmissione disabilitata, potenza bassa, stretto: cambiano solo i bit 0x30
		if err := f.Set(m, out, last, &Chan{Rx: 433500000, Tx: 433500000, TxOff: true, Narrow: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, out, last); g == nil || !g.TxOff || !g.Narrow || g.Power != 2 || g.Scan || out[last*16+12] != f.o.newOpt&^0x30 {
			t.Fatalf("%s: ultimo canale senza trasmissione riletto %+v (%02X)", tc.id, g, out[last*16+12])
		}
		// le opzioni del canale restano cambiando frequenza e toni
		x := *b
		x.TxTone, x.RxTone, x.Rx, x.Tx = "", "D023N", 446093750, 446093750
		if err := f.Set(m, out, 1, &x); err != nil || out[16+12] != 0xF5 {
			t.Fatalf("%s: opzioni del canale 2 cambiate: %02X (%v)", tc.id, out[16+12], err)
		}
		if g := f.Get(m, out, 1); g.RxTone != "D023N" || g.TxTone != "" || out[16+8] != 0x13 || out[16+9] != 0x28 {
			t.Fatalf("%s: toni del canale 2 riletti %q %q (%02X %02X)", tc.id, g.TxTone, g.RxTone, out[16+8], out[16+9])
		}
		// spostamento: il canale 2 va al posto 5 con opzioni e bit; poi si cancella
		mv := append([]byte{}, mem...)
		f.PutRec(m, mv, 4, f.Rec(m, mem, 1))
		if err := f.Set(m, mv, 1, nil); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, mv, 4); !chanEqual(g, b) || mv[4*16+12] != 0xF5 {
			t.Fatalf("%s: canale spostato %+v, opzioni %02X", tc.id, g, mv[4*16+12])
		}
		for _, tb := range f.o.extra {
			if mv[tb] != 0x10 {
				t.Fatalf("%s: bit del canale spostato a 0x%X: %02X", tc.id, tb, mv[tb])
			}
		}
		if f.Get(m, mv, 1) != nil || mv[f.o.scan] != 1 {
			t.Fatalf("%s: canale 2 non cancellato del tutto", tc.id)
		}
		mask := func(g []byte) []byte { // toglie le tabelle di bit, che stanno nei byte 13-15
			g = append([]byte{}, g...)
			for _, tb := range append([]int{f.o.scan}, f.o.extra...) {
				for k := tb; k < tb+3 && k < m.Slots*16; k++ {
					if k%16 >= 13 {
						g[k/16*3+k%16-13] = 0
					}
				}
			}
			return g
		}
		if !bytes.Equal(mask(gen(out)), mask(gen(mem))) || !bytes.Equal(mask(gen(mv)), mask(gen(mem))) {
			t.Fatalf("%s: byte 13-15 delle righe cambiati", tc.id)
		}

		// il collegamento: lettura identica alla memoria (la zona mai chiesta resta a FF)
		for a := 0x400; a < sp.memsize; a++ {
			mem[a] = byte(a * 7)
		}
		el := f.emu(m, mem).(*rbEmu)
		img, err := cable490(t, m, el, nil)
		if err != nil || !bytes.Equal(img, mem) {
			t.Fatalf("%s: lettura: %v, differenze %v", tc.id, err, diffRanges(mem, img))
		}
		if len(el.log) != tc.reads || el.log[0] != "R0000" {
			t.Fatalf("%s: lettura: %d blocchi chiesti (%v…)", tc.id, len(el.log), el.log[:2])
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
			t.Fatalf("%s: scrittura: %v", tc.id, err)
		}
		want := append([]byte{}, other...)
		for _, a := range rt493Pw {
			want[a] = mem[a]
		}
		if got := el.image(); !bytes.Equal(got, want) {
			t.Fatalf("%s: memoria dopo la scrittura: %v", tc.id, diffRanges(want, got))
		}
		if el.log[0] != "R0000" || el.log[1] != "W0000" {
			t.Fatalf("%s: scrittura: blocchi %v", tc.id, el.log[:2])
		}
		for k, l := range el.log {
			// la zona 0x0200-0x03FF non si chiede e non si scrive mai
			if len(l) == 5 && l[1:3] >= "02" && l[1:3] < "04" {
				t.Fatalf("%s: blocco %s nella zona che il programma del costruttore non tocca", tc.id, l)
			}
			if tc.first != "" && l == "W01F0" && el.log[k+1] != tc.first {
				t.Fatalf("%s: dopo W01F0 viene %s", tc.id, el.log[k+1])
			}
		}
		// identificativo che il programma del costruttore rifiuta (ultimo byte diverso da FF)
		el2 := f.emu(m, mem).(*rbEmu)
		el2.ident[7] = 0
		if _, err := cable490(t, m, el2, nil); err == nil {
			t.Fatalf("%s: identificativo senza FF finale accettato", tc.id)
		}
		el2 = f.emu(m, mem).(*rbEmu)
		el2.ident[7] = 0
		if _, err := cable490(t, m, el2, other); err == nil || !bytes.Equal(el2.image(), mem) {
			t.Fatalf("%s: scrittura con identificativo sbagliato: %v", tc.id, err)
		}
		// un blocco rifiutato ferma la scrittura
		el3 := f.emu(m, mem).(*rbEmu)
		el3.ackW = 0x15
		if _, err := cable490(t, m, el3, other); err == nil || !bytes.Equal(el3.image(), mem) {
			t.Fatalf("%s: blocco rifiutato: %v", tc.id, err)
		}
	}
	// la RT97L vuole «P3» in testa all'identificativo, la RT518 solo «P»
	m := genByID["rt-rt97l"]
	f := m.Fam.(ph494Fam)
	el := f.emu(m, mem494(f)).(*rbEmu)
	el.ident[1] = '5'
	if _, err := cable490(t, m, el, nil); err == nil {
		t.Fatalf("RT97L: identificativo «P5…» accettato")
	}
}

// 4.94: impostazioni di RT518 e RT97L: posto, maschera e valori scritti a mano dalla
// scheda, e valori del file nuovo
func TestPH494Settings(t *testing.T) {
	type w struct {
		key, val string
		off      int
		want     byte
	}
	for id, ws := range map[string][]w{
		"rtl-rt518": {{"squelch", "9", 0x2E, 9}, {"tot", "40", 0x2F, 40}, {"voice", "2", 0x2D, 0x0E}, {"beep", "false", 0x2D, 0x09},
			{"save", "false", 0x2D, 0x05}, {"hopmode", "2", 0x8F, 2}, {"tail", "1", 0x8E, 1}, {"warn", "false", 0x6D, 0}, {"scan", "false", 0x6E, 0},
			{"copyfreq", "false", 0x6F, 0}, {"voxsw", "true", 0x3D, 1}, {"voxlevel", "9", 0x3E, 9}, {"voxdelay", "5", 0x3F, 5},
			{"key1s", "7", 0x5D, 7}, {"key2s", "0", 0x5E, 0}},
		"rt-rt97l": {{"squelch", "9", 0x2E, 9}, {"tot", "0", 0x2F, 0}, {"voice", "0", 0x2D, 0x0C}, {"volume", "3", 0x6D, 3}, {"audioout", "9", 0xCD, 9},
			{"micgain", "6", 0x6E, 6}, {"scan", "1", 0x6F, 1}, {"tail", "4", 0x7D, 4}, {"relaydelay", "9", 0x7E, 9}, {"relay", "0", 0x7F, 0},
			{"language", "0", 0x8D, 0}, {"chmode", "0", 0x8E, 0}, {"chlock", "1", 0x5D, 1}, {"light", "0", 0x5E, 0}, {"lowtemp", "1", 0x5F, 1},
			{"voxsw", "true", 0x3D, 1}, {"voxlevel", "0", 0x3E, 0}, {"voxdelay", "0", 0x3F, 0}},
	} {
		m := genByID[id]
		tb := rtvSetTable(id)
		if tb == nil || tb.Size != m.Fam.(ph494Fam).o.spec.memsize {
			t.Fatalf("%s: tabella delle impostazioni mancante", id)
		}
		blank := m.Fam.(ph494Fam).blankImg(m)
		for _, x := range ws {
			img := append([]byte{}, blank...)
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
			img[x.off] = blank[x.off]
			if !bytes.Equal(img, blank) {
				t.Fatalf("%s %s: cambia altri byte: %v", id, x.key, diffRanges(blank, img))
			}
		}
		// nessuna voce nei sei byte della password, tranne la password stessa (sola lettura)
		pw := tb.Settings[len(tb.Settings)-1]
		if pw.Key != "progpw" || !pw.RO {
			t.Fatalf("%s: l'ultima voce non è la password in sola lettura", id)
		}
		img := append([]byte{}, blank...)
		if got, err := readSetting(&pw, img); err != nil || got != "" {
			t.Fatalf("%s: password del file nuovo %q (%v)", id, got, err)
		}
		for i, a := range rt493Pw {
			img[a] = "aZ09xy"[i]
		}
		if got, err := readSetting(&pw, img); err != nil || got != "aZ09xy" {
			t.Fatalf("%s: password letta %q (%v)", id, got, err)
		}
		if err := writeSetting(&pw, img, "000000"); err == nil || !strings.Contains(string(img[0x0D:0x10]), "aZ0") {
			t.Fatalf("%s: la password in sola lettura si è lasciata scrivere", id)
		}
	}
	// le tre schede «PHOGR» della 4.90 e 4.93 con la tabella propria mostrano la password
	for _, id := range []string{"rtl-rt493", "rt-c5b", "rt-c65b"} {
		tb := rtvSetTable(id)
		if tb == nil || tb.Settings[len(tb.Settings)-1].Key != "progpw" || !tb.Settings[len(tb.Settings)-1].RO {
			t.Fatalf("%s: password in sola lettura mancante", id)
		}
	}
	// le sette schede con le impostazioni «gemelle» di CHIRP: la password è l'ultima voce, si
	// legge dai sei byte giusti e non si lascia scrivere; le classi di CHIRP della famiglia
	// (che scrivono come CHIRP, senza conservare la password) non la mostrano
	for _, id := range []string{"rt-rb37", "rt-rb637", "rt-rb689", "rt-rt86s-eu", "rt-rt86a-eu", "rt-rt48h", "rt-rt648h"} {
		m := genByID[id]
		if len(rt21o(m).spec.keepFirst) != 6 {
			t.Fatalf("%s: la scrittura non conserva la password", id)
		}
		img := make([]byte, rt21o(m).spec.memsize)
		tb := settingsFor(id, img)
		if tb == nil {
			t.Fatalf("%s: senza impostazioni", id)
		}
		pw := tb.Settings[len(tb.Settings)-1]
		if pw.Key != "progpw" || !pw.RO {
			t.Fatalf("%s: password in sola lettura mancante", id)
		}
		for i, a := range rt493Pw {
			img[a] = "Q7w8E9"[i]
		}
		if got, err := readSetting(&pw, img); err != nil || got != "Q7w8E9" {
			t.Fatalf("%s: password letta %q (%v)", id, got, err)
		}
		if writeSetting(&pw, img, "") == nil {
			t.Fatalf("%s: la password in sola lettura si è lasciata scrivere", id)
		}
	}
	for _, id := range []string{"rt-rt86s", "rt-rt86a", "rt-rb26", "rt-rb89"} {
		m := genByID[id]
		if m == nil {
			continue
		}
		if tb := settingsFor(id, make([]byte, rt21o(m).spec.memsize)); tb != nil {
			for _, d := range tb.Settings {
				if d.Key == "progpw" {
					t.Fatalf("%s: la password non va mostrata (la scrittura è quella di CHIRP)", id)
				}
			}
		}
	}
}
