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
	"context"
	"strings"
	"testing"
)

// rt22maxRadio449: memoria di una radio scritta a mano dalla scheda del protocollo
func rt22maxRadio449() []byte {
	mem := bytes.Repeat([]byte{0x00}, rt22maxSize)
	copy(mem[0x0000:], []byte{0x50, 0x33, 0x32, 0x30, 0x37, 0x33, 0xF8, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0xFF, 0x00, 0x00})
	for a := 0x10; a < 0x110; a++ {
		mem[a] = 0xFF
	}
	// canale 1: 462,5625 MHz, 67,0 Hz (670 = 0x029E) nei due versi, byte 13 = CC (bassa, stretta)
	copy(mem[0x10:], []byte{0x50, 0x62, 0x25, 0x46, 0x50, 0x62, 0x25, 0x46, 0x9E, 0x02, 0x9E, 0x02, 0xFF, 0xCC, 0xFF, 0xFF})
	// canale 2: 446,00625; ricezione D243N (0x28A3), trasmissione D754I (0xA800 + 0x1EC); potenza alta, banda larga,
	// blocco su occupato; byte 12, 14 e 15 di comodo
	copy(mem[0x20:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0xA3, 0x28, 0xEC, 0xA9, 0x12, 0xFD, 0x34, 0x56})
	// canale 14: ricezione 400,0000, trasmissione 405,0000, senza toni
	copy(mem[0xE0:], []byte{0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x50, 0x40, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xCC, 0xFF, 0xFF})
	// impostazioni: guida vocale inglese, TOT 60 s, squelch 4, risparmio sì (FF), 0x139 = FE, VOX 5, ritardo 1 s, PF2 VOX
	copy(mem[0x12F:], []byte{0x02, 0x04, 0xFF, 0x01, 0x00, 0x04, 0xFF, 0xFF, 0xFF, 0xFF, 0xFE, 0x05, 0x01, 0x00, 0x00, 0x03, 0x01})
	mem[0x17E], mem[0x17F] = 0x01, 0x20 // in scansione i canali 1 e 14
	for a := 0x180; a < rt22maxSize; a++ {
		mem[a] = byte(a*5 + 1) // zone che non si conoscono: devono restare come sono
	}
	// password «A1z»: byte 10, 1, 61, poi FF; il resto della riga di comodo
	copy(mem[rt22maxPwAt:], []byte{10, 1, 61, 0xFF, 0xFF, 0xFF})
	return mem
}

// 4.49, Retevis RT22MAX. Memoria e dialogo scritti a mano dalla scheda
// ANALISI_Retevis_RT22MAX.md: saluto senza il byte 07, riga della password, 16
// blocchi con le conferme, scrittura a righe e chiusura con 62.
func TestRT22Max449(t *testing.T) {
	nop := func(int, int, string) {}
	m := genByID["rt-rt22max"]
	if m == nil {
		t.Fatal("modello assente")
	}
	f := m.Fam.(rt22maxFam)
	if _, ok := m.Fam.(interface{ noIdent() }); !ok || !m.NoChirp || !m.NoTxOff || m.Slots != 14 || m.NameMax != 0 || m.Baud != 9600 || genMinSize(m) != 0x400 || f.Match(m, nil) {
		t.Fatal("modello con altri parametri")
	}
	mem := rt22maxRadio449()
	type want struct {
		i               int
		rx, tx          int64
		rt, tt          string
		scan, nar, high bool
	}
	for _, w := range []want{
		{0, 462562500, 462562500, "67.0", "67.0", true, true, false},
		{1, 446006250, 446006250, "D243N", "D754I", false, false, true},
		{13, 400000000, 405000000, "", "", true, true, false},
	} {
		g := f.Get(m, mem, w.i)
		if g == nil || g.Rx != w.rx || g.Tx != w.tx || g.TxOff || g.RxTone != w.rt || g.TxTone != w.tt || g.Scan != w.scan || g.Narrow != w.nar || (g.Power == 0) != w.high {
			t.Fatalf("canale %d: %+v", w.i+1, g)
		}
	}
	if f.Get(m, mem, 2) != nil {
		t.Fatal("canale libero letto come occupato")
	}

	e := newRT22MaxEmu(mem)
	ident := []byte("P32073\xF8\xFF")
	var tx, rx, wtx, wrx, img []byte
	step := func(send, reply []byte) {
		wtx = append(wtx, send...)
		wrx = append(wrx, reply...)
	}
	hello := func() {
		step([]byte("PROGRGS"), []byte{0x06})
		step([]byte{0x02}, ident)
		step([]byte{0x06}, []byte{0x06})
		step([]byte{'R', 0x03, 0x60, 0x10}, append([]byte{'W', 0x03, 0x60, 0x10}, mem[0x360:0x370]...))
		step([]byte{0x06}, []byte{0x06})
	}
	emuRunRec(e, &tx, &rx, func() {
		var err error
		if img, _, err = f.Download(context.Background(), m, "EMU", nop); err != nil {
			t.Fatalf("lettura: %v", err)
		}
	})
	hello()
	for a := 0; a < 0x400; a += 64 {
		step([]byte{'R', byte(a >> 8), byte(a), 0x40}, append([]byte{'W', byte(a >> 8), byte(a), 0x40}, mem[a:a+64]...))
		step([]byte{0x06}, []byte{0x06})
	}
	if !bytes.Equal(img, mem) {
		t.Fatal("immagine letta diversa dalla memoria della radio")
	}
	if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
		t.Fatalf("dialogo di lettura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", len(tx), len(wtx), len(rx), len(wrx))
	}
	if bytes.IndexByte(tx, 0x07) >= 0 && !bytes.Contains(wtx, []byte{0x07}) {
		t.Fatal("mandato il byte 07, che il programma del costruttore non manda")
	}

	// canale 2 modificato (frequenza, toni, potenza bassa): restano la banda larga, il
	// blocco su occupato e i byte 12, 14, 15; canale 3 nuovo: stretto, byte 13 = CC + potenza alta
	mod := *f.Get(m, img, 1)
	mod.Rx, mod.Tx, mod.RxTone, mod.TxTone, mod.Power, mod.Narrow = 446093750, 446093750, "88.5", "D023N", 2, true
	if err := f.Set(m, img, 1, &mod); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img[0x20:0x30], []byte{0x75, 0x93, 0x60, 0x44, 0x75, 0x93, 0x60, 0x44, 0x75, 0x03, 0x13, 0x28, 0x12, 0xDD, 0x34, 0x56}) {
		t.Fatalf("canale 2 modificato: % X", img[0x20:0x30])
	}
	if err := f.Set(m, img, 2, &Chan{Rx: 446106250, Tx: 446106250, TxOff: true, Power: 0, Scan: true}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img[0x30:0x40], []byte{0x25, 0x06, 0x61, 0x44, 0x25, 0x06, 0x61, 0x44, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xEC, 0xFF, 0xFF}) || img[0x17E] != 0x05 {
		t.Fatalf("canale 3 nuovo: % X, scansione %02X", img[0x30:0x40], img[0x17E])
	}
	if err := f.Set(m, img, 0, nil); err != nil || !bytes.Equal(img[0x10:0x20], bytes.Repeat([]byte{0xFF}, 16)) {
		t.Fatal("canale 1 cancellato male")
	}
	if ok, _ := f.fit(m, &Chan{Rx: 145500000, Tx: 145500000}); ok {
		t.Fatal("accettata una frequenza fuori banda")
	}

	// scrittura di una memoria letta dalla radio: 24 righe da 0x0000 a 0x0170, la riga
	// della password, chiusura; il resto della radio non cambia
	tx, rx, wtx, wrx = nil, nil, nil, nil
	e.log = nil
	emuRunRec(e, &tx, &rx, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", img, nop); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
	})
	hello()
	for a := 0; a < 0x180; a += 16 {
		step(append([]byte{'W', byte(a >> 8), byte(a), 0x10}, img[a:a+16]...), []byte{0x06})
	}
	step(append([]byte{'W', 0x03, 0x60, 0x10}, img[0x360:0x370]...), []byte{0x06})
	step([]byte{0x62}, nil)
	if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
		t.Fatalf("dialogo di scrittura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", len(tx), len(wtx), len(rx), len(wrx))
	}
	if got := e.image(); !bytes.Equal(got, img) || !bytes.Equal(got[0x180:0x360], mem[0x180:0x360]) || !bytes.Equal(got[0x370:], mem[0x370:]) || !e.closed {
		t.Fatal("memoria della radio diversa dall'attesa dopo la scrittura")
	}

	// scheda nuova: le 14 righe dei canali e la riga 0x0170 presa dalla radio, con i
	// soli due byte della scansione cambiati; impostazioni e password restano
	before := e.image()
	nw := f.blankImg(m)
	if settingsFor(m.ID, nw) != nil {
		t.Fatal("impostazioni offerte in una scheda nuova")
	}
	if err := f.Set(m, nw, 4, &Chan{Rx: 446056250, Tx: 446056250, Power: 2, Scan: true}); err != nil {
		t.Fatal(err)
	}
	e.log, e.closed = nil, false
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", nw, nop); err != nil {
			t.Fatalf("scrittura della scheda nuova: %v", err)
		}
	})
	after := e.image()
	wantLog := "R0360/16 R0140/64"
	for i := 0; i < 14; i++ {
		wantLog += " W" + strings.ToUpper(hex4r449(0x10+16*i))
	}
	wantLog += " W0170"
	if strings.Join(e.log, " ") != wantLog || !e.closed {
		t.Fatalf("dialogo della scheda nuova: %v", e.log)
	}
	exp := append([]byte{}, before...)
	copy(exp[0x10:0xF0], nw[0x10:0xF0])
	exp[0x17E], exp[0x17F] = nw[0x17E], nw[0x17F]
	if !bytes.Equal(after, exp) || f.Get(m, after, 4) == nil || !f.Get(m, after, 4).Scan || f.Get(m, after, 0) != nil {
		t.Fatal("una scheda nuova ha toccato altro oltre ai canali e ai due byte della scansione")
	}

	// un'altra radio della famiglia (identificazione diversa) è rifiutata; il byte 07 non parte mai
	e2 := newRT22MaxEmu(mem)
	e2.ident = []byte("P32073\x02\xFF")
	emuRun(e2, func() {
		if _, _, err := f.Download(context.Background(), m, "EMU", nop); err == nil || !strings.Contains(err.Error(), "modello errato") {
			t.Fatalf("identificazione diversa accettata: %v", err)
		}
	})
}

func hex4r449(a int) string {
	const d = "0123456789abcdef"
	return string([]byte{d[a>>12&15], d[a>>8&15], d[a>>4&15], d[a&15]})
}

// 4.49, impostazioni e password della RT22MAX: valori scritti a mano dalla scheda
func TestRT22MaxSettings449(t *testing.T) {
	m := genByID["rt-rt22max"]
	img := rt22maxRadio449()
	tb := settingsFor(m.ID, img)
	if !settingsAvailable(m.ID) || tb == nil || len(tb.Settings) != 8 || tb.Settings[7].Key != "progpw" {
		t.Fatal("tabella delle impostazioni assente o con altre voci")
	}
	type row struct {
		key      string
		addr     int
		was, n   int
		wasLabel string
		to       int
		after    byte
	}
	want := append([]byte{}, img...)
	for _, r := range []row{
		{"squelch", 0x134, 4, 10, "4", 9, 9}, {"tot", 0x130, 4, 41, "60 s", 40, 40}, {"voxlevel", 0x13A, 5, 11, "5", 10, 10},
		{"voxdelay", 0x13B, 1, 6, "1 s", 0, 0}, {"voice", 0x12F, 2, 3, "Inglese", 1, 1}, {"key2", 0x13E, 3, 4, "VOX", 2, 2},
	} {
		d := set443(t, tb, r.key)
		if d.Type != "list" || len(d.ItOpts) != r.n || d.ItOpts[r.was] != r.wasLabel {
			t.Fatalf("%s: scelte %v", r.key, d.ItOpts)
		}
		if v, err := readSetting(d, img); err != nil || v != itoa449(r.was) {
			t.Fatalf("%s: letto %q (%v)", r.key, v, err)
		}
		if err := writeSetting(d, img, itoa449(r.n)); err == nil {
			t.Fatalf("%s: accettata una scelta fuori elenco", r.key)
		}
		if err := writeSetting(d, img, itoa449(r.to)); err != nil {
			t.Fatal(err)
		}
		want[r.addr] = r.after
		if !bytes.Equal(img, want) {
			t.Fatalf("%s: la modifica non ha cambiato solo il byte 0x%04X", r.key, r.addr)
		}
	}
	if d := set443(t, tb, "tot"); d.ItOpts[0] != "Spento" || d.ItOpts[40] != "600 s" {
		t.Fatalf("scelte del TOT: %v", d.ItOpts)
	}
	// risparmio: solo il bit 0 del byte 0x135 (era FF)
	d := set443(t, tb, "save")
	if v, _ := readSetting(d, img); v != "true" && v != "1" {
		t.Fatalf("risparmio letto %q", v)
	}
	if err := writeSetting(d, img, "false"); err != nil {
		if err = writeSetting(d, img, "0"); err != nil {
			t.Fatal(err)
		}
	}
	want[0x135] = 0xFE
	if !bytes.Equal(img, want) || img[0x139] != 0xFE || img[0x137] != 0xFF {
		t.Fatal("il risparmio ha toccato altri bit")
	}
	// password: «A1z» letta in chiaro; cambiata in «9Zb07a» e poi tolta
	pw := set443(t, tb, "progpw")
	if v, err := readSetting(pw, img); err != nil || v != "A1z" {
		t.Fatalf("password letta %q (%v)", v, err)
	}
	if err := writeSetting(pw, img, "9Zb07a"); err != nil || !bytes.Equal(img[0x360:0x366], []byte{9, 35, 37, 0, 7, 36}) {
		t.Fatalf("password scritta % X (%v)", img[0x360:0x366], err)
	}
	if err := writeSetting(pw, img, "abc-"); err == nil {
		t.Fatal("accettato un carattere non ammesso")
	}
	if err := writeSetting(pw, img, "1234567"); err == nil {
		t.Fatal("accettata una password di 7 caratteri")
	}
	if err := writeSetting(pw, img, ""); err != nil || !bytes.Equal(img[0x360:0x366], bytes.Repeat([]byte{0xFF}, 6)) {
		t.Fatalf("password tolta % X (%v)", img[0x360:0x366], err)
	}
	copy(want[0x360:], bytes.Repeat([]byte{0xFF}, 6))
	if !bytes.Equal(img, want) {
		t.Fatal("la password ha toccato altri byte")
	}
}

func itoa449(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
