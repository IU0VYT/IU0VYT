// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"context"
	"testing"
)

// giro455 (prove dei modelli della 4.55; il confronto byte per byte con CHIRP
// è nelle prove TestChirp*): cancella tutti i canali, scrive e rilegge quelli
// buoni, controlla che quelli non validi siano rifiutati senza lasciare
// tracce, sposta un canale, poi legge e scrive con la radio simulata.
// Restituisce l'immagine con i canali buoni (il canale k è alla posizione
// k*step+1).
func giro455(t *testing.T, id string, step int, good, bad []*Chan) (*genModel, []byte) {
	t.Helper()
	m := genByID[id]
	if m == nil {
		t.Fatalf("modello %s non registrato", id)
	}
	f := m.Fam
	img := loadImg(t, chirpImageFor(t, m))
	if !f.Match(m, img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	for i := 0; i < m.Slots; i++ {
		if lk, ok := f.(interface {
			Locked(m *genModel, img []byte, i int) bool
		}); ok && lk.Locked(m, img, i) {
			continue
		}
		if err := f.Set(m, img, i, nil); err != nil || f.Get(m, img, i) != nil {
			t.Fatalf("canale %d non cancellato (%v)", i+m.First, err)
		}
	}
	for k, c := range good {
		n := k*step + 1
		if err := f.Set(m, img, n, c); err != nil {
			t.Fatalf("canale %d: %v", n+m.First, err)
		}
		if g := f.Get(m, img, n); g == nil || *g != *c {
			t.Fatalf("canale %d riletto diverso: %+v / %+v", n+m.First, g, c)
		}
	}
	before := append([]byte{}, img...)
	free := (len(good)+1)*step + 1
	for _, c := range bad {
		if err := f.Set(m, img, free, c); err == nil {
			t.Errorf("canale non valido accettato: %+v", c)
		}
		if err := f.Set(m, img, 1, c); err == nil {
			t.Errorf("canale non valido accettato su un canale pieno: %+v", c)
		}
	}
	if !bytes.Equal(before, img) {
		t.Errorf("un canale rifiutato ha lasciato tracce: %s", diffRanges(before, img))
	}
	f.PutRec(m, img, free, f.Rec(m, img, 1))
	if a, b := f.Get(m, img, 1), f.Get(m, img, free); a == nil || b == nil || *a != *b {
		t.Errorf("canale spostato diverso: %+v / %+v", a, b)
	}
	if err := f.Set(m, img, free, nil); err != nil {
		t.Fatal(err)
	}
	// cavo
	ctx := context.Background()
	e := emuFor(m, img)
	if e == nil {
		t.Fatal("manca la radio simulata")
	}
	radio := e.image()
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if !bytes.Equal(got, radio) {
		t.Fatalf("lettura diversa dalla memoria della radio: %s", diffRanges(radio, got))
	}
	mod := append([]byte{}, got...)
	nc := *good[0]
	nc.Name = "NEW"
	if m.NameMax == 0 {
		nc.Name = ""
	}
	if err := f.Set(m, mod, free, &nc); err != nil {
		t.Fatal(err)
	}
	u := emuFor(m, img)
	goSession(t, m, u, func() error {
		_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
		return err
	})
	fin := u.image()
	if g := f.Get(m, fin, free); g == nil || *g != nc {
		t.Errorf("scrittura: canale nuovo non arrivato nella radio: %+v", g)
	}
	for k, c := range good {
		if g := f.Get(m, fin, k*step+1); g == nil || *g != *c {
			t.Errorf("scrittura: canale %d cambiato nella radio: %+v", k*step+1+m.First, g)
		}
	}
	// una radio che non risponde: errore, non un blocco
	if _, _, err := f.Download(ctx, m, "EMU-ASSENTE", func(int, int, string) {}); err == nil {
		t.Error("lettura da una porta che non esiste: nessun errore")
	}
	return m, img
}

// 4.55: Baojie BJ-9900
func TestBaojie9900x455(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0-a", Power: 2},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 433500000, RxTone: "67.0", Scan: true, Name: "SPLIT77"},
		{Rx: 118100000, Tx: 118100000, TxTone: "D023I", Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D024N", Scan: true},
	}
	m, img := giro455(t, "bj-9900", 30, good, bad)
	f := m.Fam.(bj99Fam)
	// canale 62: 430,6125 MHz +5 MHz, subtono 123,0 Hz nei due versi, stretta, potenza alta, nome «TSQL»
	want := []byte{0x02, 0x91, 0x10, 0x02, 0x04, 0xCE, 0x00, 0xFF, 0x02, 0x98, 0xB1, 0x22, 0x04, 0xCE, 0x00, 0x80, 4, 'T', 'S', 'Q', 'L', ' ', ' ', ' '}
	if r := f.rec(61).Raw(img); !bytes.Equal(r, want) {
		t.Errorf("canale 62: % X", r)
	}
	// lato destro: il canale 152 è il 24 della seconda lista, che segue la prima
	if a := 128*24 + 23*24; string(img[a+17:a+20]) != "TWR" {
		t.Errorf("il canale 152 non è nella seconda lista: % X", img[a:a+24])
	}
	// la lettura rifiuta una memoria che non finisce con «a capo»
	e := f.emu(m, img).(*bj99Emu)
	e.img[bj99Size-1] = 0
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	defer func() { openPortFunc = old }()
	go e.serve(b)
	if _, _, err := f.Download(context.Background(), m, "EMU", func(int, int, string) {}); err == nil {
		t.Error("memoria senza «a capo» accettata")
	}
	a.Close()
}

// 4.55: Zastone ZT-D9000
func TestZastoneD9000x455(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20"},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/a"},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true},
		{Rx: 446006250, Tx: 446006250, RxTone: "254.1", Scan: true, Name: "中继站 12"},
		{Rx: 145312500, Tx: 152912500, TxTone: "67.0", RxTone: "100.0", Scan: true, Name: "ABCDEFGHIJKL"},
		{Rx: 118125000, Tx: 118125000, Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 145501000, Tx: 145501000, Scan: true},                  // non è un multiplo di 5 o 6,25 kHz
		{Rx: 118120000, Tx: 118120000, Scan: true},                  // nella banda aeronautica si rileggerebbe 118,125
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", Scan: true}, // niente DCS
		{Rx: 145500000, Tx: 433500000, Scan: true},                  // scostamento oltre il limite
		{Rx: 145500000, Tx: 145501000, Scan: true},
	}
	m, img := giro455(t, "zt-d9000", 70, good, bad)
	f := m.Fam.(d9000Fam)
	// canale 142: 430,6125 MHz (68898 unità da 6,25 kHz) +5 MHz (1000 unità da
	// 5 kHz), subtoni 123,0 Hz, banda stretta
	want := []byte{0x01, 0x0D, 0x22, 0, 0x03, 0xE8, 0x06, 0x14, 0xCE, 0x54, 0xCE, 1, 0, 0, 0x08, 0x00, 0x01, 0}
	if r := f.rec(141).Raw(img); !bytes.Equal(r[:18], want) {
		t.Errorf("canale 142: % X", r)
	}
	if n := f.name(211).Raw(img); !bytes.Equal(n, []byte{0xD6, 0xD0, 0xBC, 0xCC, 0xD5, 0xBE, ' ', '1', '2', ' ', ' ', ' ', 0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Errorf("nome in GBK: % X", n)
	}
	// un tono di tipo sconosciuto (forse DCS) non si mostra e resta
	r := f.rec(1)
	r.F("rxtone_type").SetInt(img, 2)
	r.F("rxtone_value").SetInt(img, 0x023)
	c := f.Get(m, img, 1)
	if c == nil || c.RxTone != "" {
		t.Fatalf("tono sconosciuto mostrato: %+v", c)
	}
	if err := f.Set(m, img, 1, c); err != nil || r.F("rxtone_type").Int(img) != 2 || r.F("rxtone_value").Int(img) != 0x023 {
		t.Errorf("tono sconosciuto non conservato (%v)", err)
	}
	// banda aeronautica: 20 kHz sopra un canale da 25 kHz si legge come il successivo
	r.F("freq").SetInt(img, 118120000/5000)
	r.F("freq_unit").SetInt(img, 0)
	if c := f.Get(m, img, 1); c == nil || c.Rx != 118125000 {
		t.Errorf("banda aeronautica: %+v", c)
	}
	// radio che risponde al terzo tentativo e rifiuta una volta due blocchi; radio di un altro modello
	ctx := context.Background()
	e := f.emu(m, img).(*d9000Emu)
	e.deaf, e.nak = 2, 2
	goSession(t, m, e, func() error {
		_, err := f.Upload(ctx, m, "EMU", img, func(int, int, string) {})
		return err
	})
	if !bytes.Equal(e.image(), img) || !e.ended || e.writes != 1+(d9000Size-0x400)/d9000Block {
		t.Errorf("scrittura con blocchi rifiutati: %d blocchi, fine %v", e.writes, e.ended)
	}
	o := f.emu(m, nil).(*d9000Emu)
	copy(o.img, "HRK-9999X")
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	defer func() { openPortFunc = old }()
	go o.serve(b)
	if _, _, err := f.Download(ctx, m, "EMU", func(int, int, string) {}); err == nil {
		t.Error("radio di un altro modello accettata")
	}
	a.Close()
}

// 4.55: Retevis RA86
func TestRetevisRA86x455(t *testing.T) {
	good := []*Chan{
		{Rx: 462562500, Tx: 462562500, Scan: true, Power: 0},
		{Rx: 462550000, Tx: 467550000, TxTone: "88.5", Scan: true, Power: 2},
		{Rx: 446006250, Tx: 446006250, TxTone: "123.0", RxTone: "123.0", Narrow: true},
		{Rx: 430700000, Tx: 430700000, TxTone: "D754N", RxTone: "D645I", Scan: true},
		{Rx: 462700000, Tx: 462700000, TxOff: true, RxTone: "67.0", Scan: true},
		{Rx: 433500000, Tx: 438500000, TxTone: "D023I", Scan: true},
	}
	bad := []*Chan{
		{Rx: 462562500, Tx: 462562500, TxTone: "D024N", Scan: true},
		{Rx: 462562500, Tx: 462562500, RxTone: "70.0", Scan: true},
	}
	m, img := giro455(t, "rt-ra86", 7, good, bad)
	f := m.Fam.(ra86Fam)
	// i canali 15-22 sono alternati con i canali «ripetitore», che restano come sono
	rp := append([]byte{}, ra86Mem.F("rptr15").Raw(img)...)
	for i, want := range map[int]int{0: 0, 13: 13 * 16, 14: 14 * 16, 15: 16 * 16, 21: 28 * 16, 22: 30 * 16, 98: 106 * 16} {
		c := &Chan{Rx: 462000000 + int64(i)*25000, Tx: 462000000 + int64(i)*25000, Scan: true}
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatal(err)
		}
		if v := int(img[want])<<24 | int(img[want+1])<<16 | int(img[want+2])<<8 | int(img[want+3]); int64(v) != c.Rx {
			t.Errorf("canale %d: non è a 0x%04X", i+1, want)
		}
	}
	if !bytes.Equal(rp, ra86Mem.F("rptr15").Raw(img)) {
		t.Error("canale «ripetitore» 15 toccato")
	}
	// canale 15 (posizione 14): 446,00625 MHz, subtoni 123,0 Hz (numero 19), stretta, fuori dalla scansione
	if err := f.Set(m, img, 14, good[2]); err != nil {
		t.Fatal(err)
	}
	if r := f.rec(14).Raw(img); !bytes.Equal(r, []byte{0x1A, 0x95, 0x83, 0xEA, 19, 0, 0x1A, 0x95, 0x83, 0xEA, 19, 0, 0x02, 0x92, 0x1B, 0xC4}) {
		t.Errorf("canale 15: % X", r)
	}
	// una radio con un'altra sigla non si legge e non si scrive
	ctx := context.Background()
	e := f.emu(m, img).(*ra86Emu)
	e.ident = "SMP999\x00\x00"
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	defer func() { openPortFunc = old }()
	go e.serve(b)
	if _, err := f.Upload(ctx, m, "EMU", img, func(int, int, string) {}); err == nil || e.writes != 0 {
		t.Error("radio con un'altra sigla scritta")
	}
	a.Close()
}

// 4.55: Alinco DR-735T
func TestAlincoDR735x455(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0", Power: 1},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL 1", Power: 2, Narrow: true},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D754N", Scan: true},
		{Rx: 118100000, Tx: 118100000, Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "254.1", Scan: true}, // subtono che le Alinco non hanno
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", Scan: true},
	}
	m, img := giro455(t, "al-dr735t", 100, good, bad)
	f := m.Fam.(dr735Fam)
	// canale 201: 430,6125 MHz +5 MHz, subtono e squelch 123,0 Hz (posizione 18), bassa, stretta, saltato, «TSQL 1»
	want := []byte{0x55, 1, 0, 0, 0x14, 0xA0, 0xAA, 0x19, 0x40, 0x4B, 0x4C, 0, 2, 3, 18, 18, 0, 0, 2, 0, 1, 0, 0, 0, 0x4D, 0x4C, 0x4A, 0x45, 0x54, 0x31}
	if r := f.rec(201).Raw(img); !bytes.Equal(r[:30], want) || r[17] != 0 {
		t.Errorf("canale 201: % X", r[:30])
	}
	// banda aeronautica: AM e modo automatico restano, fuori si torna in FM
	md := f.rec(401).F("mode")
	for _, old := range []int64{2, 0x80} {
		md.SetInt(img, old)
		c := *good[4]
		c.Rx, c.Tx = 121500000, 121500000
		if err := f.Set(m, img, 401, &c); err != nil || md.Int(img) != old {
			t.Errorf("modo %d non conservato nella banda aeronautica: %d", old, md.Int(img))
		}
	}
	c := *good[4]
	c.Rx, c.Tx, c.Narrow = 145500000, 145500000, true
	if err := f.Set(m, img, 401, &c); err != nil || md.Int(img) != 1 {
		t.Errorf("canale spostato fuori dalla banda aeronautica: modo %d", md.Int(img))
	}
	// le opzioni di un canale che c'è già restano
	r := f.rec(1)
	r.F("bell").SetInt(img, 1)
	r.F("tx_screen_color").SetInt(img, 7)
	r.F("dcs_off").SetInt(img, 1)
	if err := f.Set(m, img, 1, good[1]); err != nil || r.F("bell").Int(img) != 1 || r.F("tx_screen_color").Int(img) != 7 || r.F("dcs_off").Int(img) != 1 {
		t.Errorf("opzioni del canale non conservate (%v)", err)
	}
	// una radio di un altro modello, e una che non accetta la scrittura
	ctx := context.Background()
	for _, who := range []string{"DR635TN", "DR735TE"} {
		e := f.emu(m, img).(*dr735Emu)
		e.who = who
		a, b := newPipe()
		old := openPortFunc
		openPortFunc = func(string, int) (Port, error) { return a, nil }
		go e.serve(b)
		_, err := f.Upload(ctx, m, "EMU", img, func(int, int, string) {})
		openPortFunc = old
		a.Close()
		if ok := who == "DR735TE"; (err == nil) != ok || (e.writes == 1000) != ok {
			t.Errorf("radio %s: %v, %d canali scritti", who, err, e.writes)
		}
	}
}

// 4.55: Yaesu FTM-350
func TestYaesuFTM350x455(t *testing.T) {
	oldP := ftm350Pause
	ftm350Pause = oldP / 50 // (la prova con le pause vere è TestChirpClone)
	defer func() { ftm350Pause = oldP }()
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/a", Power: 1},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D754N", Scan: true},
		{Rx: 145300000, Tx: 433500000, Scan: true, Name: "SPLIT"},
		{Rx: 145312500, Tx: 145325000, Scan: true, Name: "ODD"}, // scostamento che non è multiplo di 50 kHz
		{Rx: 118100000, Tx: 118100000, TxOff: true, Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "70.0", Scan: true},
		{Rx: 145500500, Tx: 145500500, Scan: true},
		{Rx: 145500000, Tx: 145500500, Scan: true},
	}
	m, img := giro455(t, "ys-ftm350", 125, good, bad)
	f := m.Fam.(ftm350Fam)
	// canale 251 (lato sinistro, posizione 250 della lista): 430,6125 MHz +5 MHz,
	// subtono e squelch 123,0 Hz, bassa, FM stretta, saltato, «TSQL»
	r := f.rec(251).Raw(img)
	if r[0]&0xE1 != 0xA1 || r[1]&0x77 != 0x23 || !bytes.Equal(r[2:5], []byte{0x44, 0x30, 0x61}) || r[5]&0x70 != 0x20 || r[9] != 0x80|18 || r[13] != 100 {
		t.Errorf("canale 251: % X", r)
	}
	if a := 0x0800 + 250*16; !bytes.Equal(img[a:a+16], r) || !bytes.Equal(img[0x48C0+250*8:0x48C0+250*8+8], []byte{29, 28, 26, 21, 0xCA, 0xCA, 0xCA, 0xCA}) {
		t.Error("canale 251: canale o nome fuori posto")
	}
	// lato destro: il canale 501 è il canale 0 del lato destro, il 502 il primo della sua lista
	for i, a := range map[int]int{0: 0x0480, 501: 0x04C0, 1: 0x0800, 502: 0x2860, 500: 0x0800 + 499*16, 1001: 0x2860 + 499*16} {
		c := &Chan{Rx: 144000000 + int64(i)*12500, Tx: 144000000 + int64(i)*12500, Scan: true}
		if err := f.Set(m, img, i, c); err != nil || ftm350Hz(img[a+2:a+5]) != c.Rx {
			t.Errorf("canale %d: non è a 0x%04X (%v)", i, a, err)
		}
	}
	// banda aeronautica in AM; FM larga e canale preferito restano finché la frequenza non cambia
	if md := f.rec(751).F("mode").Int(img); md != 1 {
		t.Errorf("canale nella banda aeronautica: modo %d", md)
	}
	rr := f.rec(1)
	c := &Chan{Rx: 98500000, Tx: 98500000, TxOff: true, Scan: true, Name: "RADIO"}
	if err := f.Set(m, img, 1, c); err != nil {
		t.Fatal(err)
	}
	rr.F("mode").SetInt(img, 4)
	rr.F("skip").SetInt(img, 2)
	c.Name = "RADIO 1"
	if err := f.Set(m, img, 1, c); err != nil || rr.F("mode").Int(img) != 4 || rr.F("skip").Int(img) != 2 {
		t.Errorf("FM larga o canale preferito non conservati: modo %d, salto %d", rr.F("mode").Int(img), rr.F("skip").Int(img))
	}
	c.Rx, c.Tx = 145500000, 145500000
	if err := f.Set(m, img, 1, c); err != nil || rr.F("mode").Int(img) != 0 || rr.F("skip").Int(img) != 0 {
		t.Errorf("frequenza cambiata: modo %d, salto %d", rr.F("mode").Int(img), rr.F("skip").Int(img))
	}
	// un canale cancellato conserva i suoi dati (come CHIRP)
	before := append([]byte{}, f.Rec(m, img, 1)...)
	if err := f.Set(m, img, 1, nil); err != nil || f.Get(m, img, 1) != nil {
		t.Fatal("canale non cancellato")
	}
	if after := f.Rec(m, img, 1); !bytes.Equal(before[1:], after[1:]) || after[0] != before[0]&0x7E {
		t.Errorf("cancellazione: % X / % X", before, after)
	}
}

// 4.55: Kenwood TM-D750 (canali come la TH-D75; qui i passi di sintonia e il collegamento)
func TestKenwoodTMD750x455(t *testing.T) {
	m := genByID["kw-tmd750"]
	f := m.Fam.(tmd750Fam)
	img := loadImg(t, chirpImageFor(t, m))
	if len(img) != tmd750Size {
		t.Fatalf("immagine di %d byte", len(img))
	}
	free := -1
	for i := 0; i < m.Slots && free < 0; i++ {
		if f.Get(m, img, i) == nil {
			free = i
		}
	}
	// canale nuovo: passo 5 kHz (indice 2 nell'elenco della TM-D750); frequenza
	// di trasmissione separata con il passo che le corrisponde
	for _, tc := range []struct{ tx, step int64 }{{433500000, 2}, {433512500, 6}, {433506250, 3}, {433502500, 1}, {433501000, 0}} {
		c := &Chan{Rx: 145500000, Tx: tc.tx, Scan: true, Name: "SPLIT"}
		if err := f.Set(m, img, free, c); err != nil {
			t.Fatalf("trasmissione su %d: %v", tc.tx, err)
		}
		r := f.rec(free)
		if g := f.Get(m, img, free); g == nil || *g != *c || r.F("tuning_step").Int(img) != 2 || r.F("split_tuning_step").Int(img) != tc.step {
			t.Errorf("trasmissione su %d: %+v, passi %d e %d", tc.tx, g, r.F("tuning_step").Int(img), r.F("split_tuning_step").Int(img))
		}
		if err := f.Set(m, img, free, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Set(m, img, free, &Chan{Rx: 145500000, Tx: 433500500, Scan: true}); err == nil {
		t.Error("frequenza di trasmissione che la radio non può memorizzare accettata")
	}
	if _, ok := interface{}(f).(interface{ noIdent() }); !ok {
		t.Error("la TM-D750 non deve entrare in «Identifica»")
	}
	// lettura: le zone dell'elenco sono quelle della radio, il resto resta a FF
	ctx := context.Background()
	e := f.emu(m, img).(*tmd750Emu)
	e.img[0x020000] = 0x12 // fuori dalle zone lette
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	want := bytes.Repeat([]byte{0xFF}, tmd750Size)
	for _, q := range tmd750Requests {
		copy(want[q[0]:], img[q[0]:q[0]+q[1]])
	}
	if !bytes.Equal(got, want) || e.end != 'E' || e.writes != 0 {
		t.Fatalf("lettura: %s; chiusura %q", diffRanges(want, got), e.end)
	}
	if got[0x020000] != 0xFF {
		t.Fatal("letta una zona fuori dall'elenco")
	}
	// scrittura: il primo byte della memoria passa da FF e torna com'era
	mod := append([]byte{}, got...)
	nc := &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true, Name: "NEW"}
	if err := f.Set(m, mod, free, nc); err != nil {
		t.Fatal(err)
	}
	u := f.emu(m, img).(*tmd750Emu)
	u.img[0] = 0x5A
	rec := goSession(t, m, u, func() error {
		_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
		return err
	})
	fin := u.image()
	if g := f.Get(m, fin, free); g == nil || *g != *nc || fin[0] != 0x5A || u.end != 'F' || u.writes != len(tmd750Requests)+2 {
		t.Errorf("scrittura: canale %+v, primo byte %02X, chiusura %q, %d scritture", f.Get(m, fin, free), fin[0], u.end, u.writes)
	}
	if !bytes.Contains(rec, []byte{'W', 0, 0, 0, 1, 0xFF, 'W', 0, 0, 8, 0x28}) || !bytes.HasSuffix(rec, []byte{'W', 0, 0, 0, 1, 0x5A, 'F'}) {
		t.Error("scrittura: il primo byte non è stato messo a FF prima e rimesso com'era dopo")
	}
	// scrittura interrotta (la radio non conferma un blocco): errore, il primo
	// byte torna com'era e la programmazione si chiude
	x := f.emu(m, img).(*tmd750Emu)
	x.img[0], x.failAt = 0x5A, 40
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	done := make(chan error, 1)
	go func() { done <- x.serve(b) }()
	_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
	openPortFunc = old
	a.Close()
	<-done
	if err == nil || x.image()[0] != 0x5A || x.end != 'F' || x.writes != 41 {
		t.Errorf("scrittura interrotta: %v, primo byte %02X, chiusura %q, %d scritture", err, x.image()[0], x.end, x.writes)
	}
	// un'altra radio Kenwood non si tocca
	y := f.emu(m, img).(*tmd750Emu)
	y.id = "TH-D75 "
	a, b = newPipe()
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	go y.serve(b)
	_, err = f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
	openPortFunc = old
	a.Close()
	if err == nil || y.writes != 0 {
		t.Errorf("radio di un altro modello: %v, %d scritture", err, y.writes)
	}
}

// chirpEncodeFix (solo prove): quando a un canale che c'è già si dà o si
// toglie il nome, qui la scelta «mostra il nome» lo segue; CHIRP la lascia com'era
func (f th78Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if !th78Bit(base, th78Active, i) || !th78Bit(out, th78Active, i) || !th78Bit(ref, th78Active, i) {
			continue
		}
		empty := bytes.Repeat([]byte{0xFF}, 6)
		r := f.rec(i)
		if bytes.Equal(r.F("name").Raw(base), empty) != bytes.Equal(r.F("name").Raw(out), empty) {
			r.F("display").SetInt(ref, r.F("display").Int(out))
		}
	}
}

// 4.55: TYT TH-7800
func TestTytTH7800x455(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 #*", Power: 1},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754I", RxTone: "D754N", Scan: true, Power: 3},
		{Rx: 145300000, Tx: 433500000, TxTone: "D023N", RxTone: "D023I", Scan: true, Name: "SPLIT"},
		{Rx: 118100000, Tx: 118100000, TxOff: true, Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D025N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D024N", RxTone: "D024N", Scan: true},
		{Rx: 145500005, Tx: 145500005, Scan: true},
	}
	m, img := giro455(t, "tyt-th7800", 100, good, bad)
	f := m.Fam.(th78Fam)
	// canale 202: 430,6125 MHz +5 MHz, subtono e squelch 123,0 Hz, «Media 10 W»,
	// stretta, fuori dalla scansione, nome mostrato
	want := []byte{0x50, 0x12, 0x06, 0x43, 0x50, 0x12, 0x56, 0x43, 0x30, 0x12, 0x23, 0x00, 0x45, 0x89, 0x01, 0x02, 0x00, 0x00, 0x76, 0x00, 0, 0, 0xFF, 0xFF, 'T', 'S', 'Q', 'L', 0xFF, 0xFF, 0xFF, 0xFF}
	if r := f.rec(201).Raw(img); !bytes.Equal(r, want) {
		t.Errorf("canale 202: % X", r)
	}
	if !th78Bit(img, th78Active, 201) || th78Bit(img, th78Scan, 201) || th78Bit(img, th78Prio, 201) || img[th78Active+25]&2 == 0 {
		t.Error("canale 202: bit delle tabelle")
	}
	// banda aeronautica in AM; «larga» e «prioritario» restano finché la frequenza non cambia
	r := f.rec(501)
	if !r.F("am").Bool(img) || r.F("fmdev").Int(img) != 0 {
		t.Error("canale nella banda aeronautica non in AM")
	}
	rr := f.rec(1)
	rr.F("fmdev").SetInt(img, 0)
	th78SetBit(img, th78Prio, 1, true)
	c := *good[0]
	c.Name = "NUOVO"
	if err := f.Set(m, img, 1, &c); err != nil || rr.F("fmdev").Int(img) != 0 || !th78Bit(img, th78Prio, 1) || rr.F("scan").Int(img) != 2 {
		t.Errorf("larga o prioritario non conservati: %d, %v", rr.F("fmdev").Int(img), th78Bit(img, th78Prio, 1))
	}
	c.Rx, c.Tx = 145525000, 145525000
	if err := f.Set(m, img, 1, &c); err != nil || rr.F("fmdev").Int(img) != 1 || th78Bit(img, th78Prio, 1) || rr.F("scan").Int(img) != 0 {
		t.Errorf("frequenza cambiata: larghezza %d, prioritario %v", rr.F("fmdev").Int(img), th78Bit(img, th78Prio, 1))
	}
	// le opzioni del canale restano; «mostra il nome» segue il nome solo quando compare o sparisce
	rr.F("compand").SetInt(img, 1)
	rr.F("step").SetInt(img, 9)
	rr.F("display").SetInt(img, 0)
	if err := f.Set(m, img, 1, &c); err != nil || rr.F("compand").Int(img) != 1 || rr.F("step").Int(img) != 9 || rr.F("display").Int(img) != 0 {
		t.Errorf("opzioni non conservate (%v)", err)
	}
	c.Name = ""
	_ = f.Set(m, img, 1, &c)
	c.Name = "X"
	if err := f.Set(m, img, 1, &c); err != nil || rr.F("display").Int(img) != 1 {
		t.Error("nome nuovo non mostrato")
	}
	// scrittura in una radio con un'altra sigla, e lettura di una TH-9800
	ctx := context.Background()
	for k, want := range []string{"sigla", "limiti"} {
		e := f.emu(m, img).(*th78Emu)
		if k == 0 {
			copy(e.img, "TH9800\xff\xffV15x")
		} else {
			e.img[0xFE40] = 0x26
		}
		a, b := newPipe()
		old := openPortFunc
		openPortFunc = func(string, int) (Port, error) { return a, nil }
		go e.serve(b)
		var err error
		if k == 0 {
			_, err = f.Upload(ctx, m, "EMU", img, func(int, int, string) {})
		} else {
			_, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		}
		openPortFunc = old
		a.Close()
		if err == nil || e.writes != 0 {
			t.Errorf("radio diversa (%s) accettata", want)
		}
	}
}

// 4.55: TYT TH-9800 (stessa famiglia della TH-7800: qui solo le differenze)
func TestTytTH9800x455(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 29600000, Tx: 29500000, TxTone: "88.5", Scan: true, Name: "10M", Power: 1},
		{Rx: 51000000, Tx: 51000000, Scan: true, Name: "6M", Power: 3},
		{Rx: 430612500, Tx: 435612500, TxTone: "D754I", RxTone: "D754N", Name: "DCS", Power: 2, Narrow: true},
	}
	m, img := giro455(t, "tyt-th9800", 100, good, []*Chan{{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true}})
	f := m.Fam.(th78Fam)
	m78 := genByID["tyt-th7800"]
	if f.Match(m78, img) || !f.Match(m, img) || f.Match(m, loadImg(t, chirpImageFor(t, m78))) {
		t.Error("le immagini di TH-7800 e TH-9800 non si distinguono")
	}
	// lo scostamento si scrive con la frequenza di trasmissione (29,6 − 0,1 MHz; 430,6125 + 5 MHz)
	if o := f.rec(101).F("offset").Int(img); o != 10000 {
		t.Errorf("scostamento del canale 102: %d", o)
	}
	if o := f.rec(301).F("offset").Int(img); o != 500000 {
		t.Errorf("scostamento del canale 302: %d", o)
	}
	// nomi: solo i caratteri della radio, senza zeri in coda
	copy(f.rec(1).F("name").Raw(img), "ab\x00\x00\x00\x00")
	if c := f.Get(m, img, 1); c == nil || c.Name != "AB" {
		t.Errorf("nome letto: %+v", c)
	}
	// una radio che manda 15 byte di sigla si legge lo stesso
	e := f.emu(m, img).(*th78Emu)
	e.short = true
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(context.Background(), m, "EMU", func(int, int, string) {})
		return err
	})
	want := e.image()
	want[15] = 0
	if !bytes.Equal(got, want) {
		t.Errorf("lettura con la sigla corta: %s", diffRanges(want, got))
	}
	// il saluto della TH-7800 non apre una TH-9800
	x := f.emu(m, img).(*th78Emu)
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	defer func() { openPortFunc = old }()
	go x.serve(b)
	if _, _, err := f.Download(context.Background(), m78, "EMU", func(int, int, string) {}); err == nil {
		t.Error("TH-9800 letta con la scheda della TH-7800")
	}
	a.Close()
}
