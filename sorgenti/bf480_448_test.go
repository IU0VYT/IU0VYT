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
	"strconv"
	"testing"
)

// 4.48, Retevis B3S e B63S (famiglia di programmi «BF480»). La memoria di partenza e il
// dialogo atteso sono scritti a mano dalla scheda del protocollo: saluto delle UV-5R,
// lettura dei soli otto blocchi che il programma chiede (dal secondo con la conferma
// davanti), scrittura con «X» dei canali (canale vuoto con un solo byte FF) e delle due
// righe delle impostazioni lette dalla radio (0x0E20 e 0x0E30), chiusura «X» 18 00 01 FF.
func TestBF480v448(t *testing.T) {
	nop := func(int, int, string) {}
	for _, id := range []string{"rt-b3s", "rt-b63s"} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s: modello assente", id)
		}
		if _, ok := m.Fam.(interface{ noIdent() }); !ok || !m.NoChirp || !m.NoTxOff || m.Slots != 16 || m.NameMax != 0 || m.Baud != 9600 ||
			len(m.Powers) != 2 || m.Fam.(bf480Fam).Match(m, nil) {
			t.Fatalf("%s: modello con altri parametri", id)
		}
		if b := m.Fam.(bf480Fam).Bands(m, nil); len(b) != 1 || b[0] != (band{400000000, 470000000}) {
			t.Fatalf("%s: bande %v", id, b)
		}
		mem := bytes.Repeat([]byte{0xFF}, 0x1800)
		// canale 1: 446,00625 MHz, ricezione 88,5 Hz (885 = 0x0375), trasmissione D023N (1);
		// codice di segnalazione 5, byte 13 = A5, byte 14 = bit 1 e 2 + potenza bassa,
		// byte 15 = in scansione + blocco su occupato + PTT-ID 2, banda stretta
		ch1 := []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x75, 0x03, 0x01, 0x00, 0x05, 0xA5, 0x07, 0x0E}
		copy(mem[0x00:], ch1)
		// canale 2: 462,5625 MHz, trasmissione a FF (= ricezione), senza toni, banda larga, fuori dalla scansione
		copy(mem[0x10:], []byte{0x50, 0x62, 0x25, 0x46, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x40})
		// canale 16: ricezione 400,0000, trasmissione 405,0000; D645N (94° codice dell'elenco del programma) e D754I (105 + 105); in scansione
		copy(mem[0xF0:], []byte{0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x50, 0x40, 0x5E, 0x00, 0xD2, 0x00, 0x00, 0x00, 0x00, 0x04})
		for k := 0x0E00; k < 0x0E40; k++ { // impostazioni: valori qualsiasi, da ritrovare intatti nella radio
			mem[k] = byte(k * 7)
		}
		for k := 0x17C0; k < 0x1800; k++ {
			mem[k] = byte(k)
		}
		ident := []byte{0xAA, 0x30, 0x76, 0x04, 0x00, 0x05, 0x20, 0xDD}
		radio := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		copy(radio, ident)
		copy(radio[8:], mem)

		type want struct {
			i              int
			rx, tx         int64
			rt, tt         string
			scan, nar, low bool
		}
		for _, w := range []want{
			{0, 446006250, 446006250, "88.5", "D023N", true, true, true},
			{1, 462562500, 462562500, "", "", false, false, false},
			{15, 400000000, 405000000, "D645N", "D754I", true, true, false},
		} {
			g := m.Fam.Get(m, radio, w.i)
			if g == nil || g.Rx != w.rx || g.Tx != w.tx || g.TxOff || g.RxTone != w.rt || g.TxTone != w.tt || g.Scan != w.scan || g.Narrow != w.nar ||
				(g.Power == 2) != w.low || g.Name != "" {
				t.Fatalf("%s canale %d: %+v", id, w.i+1, g)
			}
		}
		if m.Fam.Get(m, radio, 2) != nil {
			t.Fatalf("%s: canale libero letto come occupato", id)
		}

		e := m.Fam.(bf480Fam).emu(m, radio)
		var tx, rx, wtx, wrx, img []byte
		step := func(send, reply []byte) {
			wtx = append(wtx, send...)
			wrx = append(wrx, reply...)
		}
		hello := func() {
			step([]byte{0x50, 0xBB, 0xFF, 0x20, 0x12, 0x07, 0x25}, []byte{0x06})
			step([]byte{0x02}, ident)
			step([]byte{0x06}, []byte{0x06})
		}
		emuRunRec(e, &tx, &rx, func() {
			var err error
			if img, _, err = m.Fam.Download(context.Background(), m, "EMU", nop); err != nil {
				t.Fatalf("%s: lettura: %v", id, err)
			}
		})
		hello()
		wantImg := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		copy(wantImg, ident)
		for k, a := range []int{0x0000, 0x0040, 0x0080, 0x00C0, 0x0100, 0x0140, 0x0E00, 0x17C0} {
			req := []byte{'S', byte(a >> 8), byte(a), 0x40}
			rep := append([]byte{'X', byte(a >> 8), byte(a), 0x40}, mem[a:a+64]...)
			if k > 0 {
				req, rep = append([]byte{0x06}, req...), append([]byte{0x06}, rep...)
			}
			step(req, rep)
			copy(wantImg[8+a:], mem[a:a+64])
		}
		step([]byte{0x06}, nil)
		if !bytes.Equal(img, wantImg) {
			t.Fatalf("%s: immagine letta diversa dall'attesa", id)
		}
		// l'ultimo 06 della radio può arrivare dopo la chiusura: si confronta ciò che è stato mandato
		if !bytes.Equal(tx, wtx) || !bytes.HasPrefix(rx, wrx) {
			t.Fatalf("%s: dialogo di lettura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", id, len(tx), len(wtx), len(rx), len(wrx))
		}

		// canale 1 modificato: frequenza, toni, potenza alta; restano codice di segnalazione,
		// byte 13, bit 1 e 2 del byte 14, blocco su occupato e PTT-ID
		mod := *m.Fam.Get(m, img, 0)
		mod.Rx, mod.Tx, mod.RxTone, mod.TxTone, mod.Power, mod.Scan = 446018750, 446018750, "D754N", "67.0", 0, false
		if err := m.Fam.Set(m, img, 0, &mod); err != nil {
			t.Fatal(err)
		}
		w1 := []byte{0x75, 0x18, 0x60, 0x44, 0x75, 0x18, 0x60, 0x44, 0x69, 0x00, 0x9E, 0x02, 0x05, 0xA5, 0x06, 0x0A}
		if !bytes.Equal(img[8:24], w1) {
			t.Fatalf("%s: canale modificato scritto come % X, atteso % X", id, img[8:24], w1)
		}
		// canale 2 riscritto com'è: resta a banda larga (nel programma la banda non si cambia)
		same := *m.Fam.Get(m, img, 1)
		same.Narrow = true
		// (riscrivendolo, la trasmissione a FF diventa uguale alla ricezione: lo fa anche il
		// programma quando carica il canale; i toni assenti si scrivono 00 00)
		w2 := []byte{0x50, 0x62, 0x25, 0x46, 0x50, 0x62, 0x25, 0x46, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x40}
		if err := m.Fam.Set(m, img, 1, &same); err != nil || !bytes.Equal(img[8+0x10:8+0x20], w2) {
			t.Fatalf("%s: canale 2 riscritto come % X (%v)", id, img[8+0x10:8+0x20], err)
		}
		// canale nuovo (4): banda stretta, potenza bassa, in scansione, tutto il resto a zero
		if err := m.Fam.Set(m, img, 3, &Chan{Rx: 446093750, Tx: 446093750, TxOff: true, Scan: true, Power: 2, RxTone: "123.0"}); err != nil {
			t.Fatal(err)
		}
		w4 := []byte{0x75, 0x93, 0x60, 0x44, 0x75, 0x93, 0x60, 0x44, 0xCE, 0x04, 0x00, 0x00, 0x00, 0x00, 0x01, 0x04}
		if !bytes.Equal(img[8+0x30:8+0x40], w4) {
			t.Fatalf("%s: canale nuovo scritto come % X, atteso % X", id, img[8+0x30:8+0x40], w4)
		}
		// canale 16 cancellato
		if err := m.Fam.Set(m, img, 15, nil); err != nil || m.Fam.Get(m, img, 15) != nil {
			t.Fatalf("%s: canale non cancellato", id)
		}

		tx, rx, wtx, wrx = nil, nil, nil, nil
		emuRunRec(e, &tx, &rx, func() {
			if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, nop); err != nil {
				t.Fatalf("%s: scrittura: %v", id, err)
			}
		})
		hello()
		for i := 0; i < 16; i++ {
			a := 16 * i
			rec := img[8+a : 8+a+16]
			if i > 0 && rec[0] == 0xFF {
				step([]byte{'X', byte(a >> 8), byte(a), 0x01, 0xFF}, []byte{0x06})
			} else {
				step(append([]byte{'X', byte(a >> 8), byte(a), 0x10}, rec...), []byte{0x06})
			}
		}
		for _, a := range []int{0x0E20, 0x0E30} {
			step(append([]byte{'X', byte(a >> 8), byte(a), 0x10}, mem[a:a+16]...), []byte{0x06})
		}
		step([]byte{'X', 0x18, 0x00, 0x01, 0xFF}, []byte{0x06})
		if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
			t.Fatalf("%s: dialogo di scrittura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", id, len(tx), len(wtx), len(rx), len(wrx))
		}
		// nella radio: i canali scritti; il canale 16, che era in uso, ha solo il primo byte a
		// FF; impostazioni e ultimo blocco intatti
		got := e.image()[8:]
		wantMem := append([]byte{}, mem...)
		copy(wantMem[0x00:], w1)
		copy(wantMem[0x10:], w2)
		copy(wantMem[0x30:], w4)
		wantMem[0xF0] = 0xFF
		if !bytes.Equal(got[:0x1800], wantMem) {
			for k := range wantMem {
				if got[k] != wantMem[k] {
					t.Fatalf("%s: memoria della radio diversa dopo la scrittura (primo byte diverso a 0x%04X: %02X invece di %02X)", id, k, got[k], wantMem[k])
				}
			}
		}
	}
	// una richiesta di lettura che il programma non fa: la radio simulata tace e la lettura si ferma
	m := genByID["rt-b3s"]
	old := bf480ReadBlocks
	bf480ReadBlocks = []int{0x0000, 0x0200}
	defer func() { bf480ReadBlocks = old }()
	emuRun(m.Fam.(bf480Fam).emu(m, bytes.Repeat([]byte{0xFF}, genMinSize(m))), func() {
		if _, _, err := m.Fam.Download(context.Background(), m, "EMU", nop); err == nil {
			t.Fatal("lettura di un blocco non previsto accettata")
		}
	})
}

// 4.48, impostazioni di B3S e B63S. Memoria scritta a mano dalla scheda: le due righe a
// 0x0E20 e 0x0E30 con i valori della tabella qui sotto; i byte che la finestra del
// programma non mostra (fra cui 0x0E28 e 0x0E38, il suono dei tasti letto in un posto e
// scritto in un altro) hanno valori di comodo e devono tornare uguali.
func TestBF480Settings448(t *testing.T) {
	nop := func(int, int, string) {}
	for _, id := range []string{"rt-b3s", "rt-b63s"} {
		m := genByID[id]
		blank := m.Fam.(bf480Fam).blankImg(m)
		if !settingsAvailable(id) || settingsFor(id, blank) != nil {
			t.Fatalf("%s: impostazioni assenti, o presenti in una scheda nuova", id)
		}
		mem := bytes.Repeat([]byte{0xFF}, 0x1800)
		copy(mem[0x00:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x04})
		for k := 0x0E00; k < 0x0E40; k++ {
			mem[k] = 0xA0 | byte(k&0x0F) // valori di comodo, fuori da ogni elenco
		}
		// squelch 3, risparmio 1:4, VOX spento, retroilluminazione 5, TOT 180 s, voce inglese;
		// ripresa della scansione a portante, tasto 1 monitor, tasto 2 allarme
		for a, v := range map[int]byte{0x0E20: 3, 0x0E23: 4, 0x0E24: 0, 0x0E26: 5, 0x0E29: 11, 0x0E2E: 1, 0x0E32: 1, 0x0E3D: 1, 0x0E3E: 3} {
			mem[a] = v
		}
		radio := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		copy(radio[8:], mem)
		e := m.Fam.(bf480Fam).emu(m, radio).(*bf480Emu)
		var img []byte
		emuRun(e, func() {
			var err error
			if img, _, err = m.Fam.Download(context.Background(), m, "EMU", nop); err != nil {
				t.Fatalf("%s: lettura: %v", id, err)
			}
		})
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != 9 {
			t.Fatalf("%s: tabella delle impostazioni assente o con un altro numero di voci", id)
		}
		// voce → indirizzo nella radio, valore letto, numero di scelte, valore nuovo
		type row struct {
			key      string
			addr     int
			was, n   int
			wasLabel string
			to       int
		}
		rows := []row{
			{"squelch", 0x0E20, 3, 10, "3", 9}, {"save", 0x0E23, 4, 5, "1:4", 0}, {"vox", 0x0E24, 0, 11, "Spento", 10},
			{"abr", 0x0E26, 5, 11, "5", 10}, {"tot", 0x0E29, 11, 12, "180 s", 0}, {"voice", 0x0E2E, 1, 2, "Inglese", 0},
			{"screv", 0x0E32, 1, 2, "Portante (CO)", 0}, {"sidekey1l", 0x0E3D, 1, 4, "Monitor", 2}, {"sidekey2l", 0x0E3E, 3, 4, "Allarme di emergenza", 0},
		}
		seen := map[string]bool{}
		want := append([]byte{}, img...)
		for _, r := range rows {
			d := set443(t, tb, r.key)
			seen[r.key] = true
			if d.Type != "list" || len(d.Options) != r.n || len(d.ItOpts) != r.n || d.ItOpts[r.was] != r.wasLabel {
				t.Fatalf("%s %s: scelte %v", id, r.key, d.ItOpts)
			}
			if v, err := readSetting(d, img); err != nil || v != strconv.Itoa(r.was) {
				t.Fatalf("%s %s: letto %q (%v), atteso %d", id, r.key, v, err, r.was)
			}
			// una scelta oltre l'ultima non si può scrivere
			if err := writeSetting(d, img, strconv.Itoa(r.n)); err == nil {
				t.Fatalf("%s %s: accettata una scelta fuori elenco", id, r.key)
			}
			if err := writeSetting(d, img, strconv.Itoa(r.to)); err != nil {
				t.Fatalf("%s %s: %v", id, r.key, err)
			}
			want[8+r.addr] = byte(r.to)
			if !bytes.Equal(img, want) {
				t.Fatalf("%s %s: la modifica non ha cambiato solo il byte 0x%04X", id, r.key, r.addr)
			}
		}
		for _, d := range tb.Settings {
			if !seen[d.Key] {
				t.Fatalf("%s: voce %s non provata", id, d.Key)
			}
		}
		// il TOT di fabbrica a 180 s è l'ultima scelta: «15 s» la prima
		if d := set443(t, tb, "tot"); d.ItOpts[0] != "15 s" || d.ItOpts[11] != "180 s" {
			t.Fatalf("%s: scelte del TOT %v", id, d.ItOpts)
		}
		// scrittura: nella radio cambiano solo i nove byte; il dialogo ha le due righe dopo i canali
		e.log = nil
		emuRun(e, func() {
			if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, nop); err != nil {
				t.Fatalf("%s: scrittura: %v", id, err)
			}
		})
		if n := len(e.log); n != 19 || e.log[16] != "X0E20/16" || e.log[17] != "X0E30/16" || e.log[18] != "X1800/1" || !e.closed {
			t.Fatalf("%s: dialogo di scrittura %v", id, e.log)
		}
		got := e.image()
		if !bytes.Equal(got[8:8+0x1800], want[8:8+0x1800]) {
			t.Fatalf("%s: memoria della radio diversa dall'attesa dopo la scrittura", id)
		}
		if got[8+0x0E28] != 0xA8 || got[8+0x0E38] != 0xA8 || got[8+0x0E21] != 0xA1 || got[8+0x0E00] != 0xA0 {
			t.Fatalf("%s: toccati byte che la finestra del programma non mostra", id)
		}
		// un valore fuori elenco (guida vocale 2, come nel file di fabbrica della B63S) si
		// vede come sconosciuto e resta com'è
		img[8+0x0E2E] = 2
		unk := false
		for _, g := range settingsView(tb, img) {
			for _, it := range g.Items {
				if it.Key == "voice" {
					unk = it.Unknown
				}
			}
		}
		if !unk || img[8+0x0E2E] != 2 {
			t.Fatalf("%s: valore fuori elenco non segnalato", id)
		}
		// scheda nuova: le due righe sono vuote e non si scrivono; la radio tiene le sue
		before := append([]byte{}, e.image()...)
		nw := m.Fam.(bf480Fam).blankImg(m)
		if err := m.Fam.Set(m, nw, 0, &Chan{Rx: 446006250, Tx: 446006250, Power: 0}); err != nil {
			t.Fatal(err)
		}
		e.log, e.closed = nil, false
		emuRun(e, func() {
			if _, err := m.Fam.Upload(context.Background(), m, "EMU", nw, nop); err != nil {
				t.Fatalf("%s: scrittura della scheda nuova: %v", id, err)
			}
		})
		after := e.image()
		if n := len(e.log); n != 17 || e.log[16] != "X1800/1" || !bytes.Equal(after[8+0x0E00:8+0x0E40], before[8+0x0E00:8+0x0E40]) {
			t.Fatalf("%s: una scheda nuova ha scritto le impostazioni (%v)", id, e.log)
		}
	}
}
