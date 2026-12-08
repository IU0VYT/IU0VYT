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
	"testing"
)

// chirpEncodeFix (solo prove): un canale nuovo qui prende un passo di sintonia
// che la radio ha (10 o 12,5 kHz); CHIRP, senza la scelta del passo, scrive 0
func (f ft90Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if st := f.rec(i).F("step"); f.on(out, i) && f.on(ref, i) && st.Int(ref) == 0 {
			st.SetInt(ref, st.Int(out))
		}
	}
}

// 4.54: Yaesu FT-90R (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano e il cavo)
func TestYaesuFT90x454(t *testing.T) {
	m := genByID["ys-ft90"]
	f := m.Fam.(ft90Fam)
	img := loadImg(t, chirpImageFor(t, m))
	if !f.Match(m, img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	for i := 0; i < m.Slots; i++ {
		if err := f.Set(m, img, i, nil); err != nil || f.Get(m, img, i) != nil {
			t.Fatalf("canale %d non cancellato", i+1)
		}
	}
	chs := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/a", Power: 1},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D754N", Scan: true, Power: 3},
		{Rx: 145300000, Tx: 433500000, Scan: true, Name: "SPLIT"},
		{Rx: 118100000, Tx: 118100000, Scan: true, Name: "TWR"},
		{Rx: 868000000, Tx: 868000000, TxTone: "254.1", Scan: true},
	}
	for k, c := range chs {
		n := k*7 + 1
		if err := f.Set(m, img, n, c); err != nil {
			t.Fatalf("canale %d: %v", n+1, err)
		}
		if g := f.Get(m, img, n); g == nil || *g != *c {
			t.Fatalf("canale %d riletto diverso: %+v / %+v", n+1, g, c)
		}
	}
	// 430,6125 MHz +5 MHz, subtono e squelch 123,0 Hz, potenza «Media 10 W»: FM,
	// UHF, passo 12,5 kHz, fuori dalla scansione, nome mostrato
	if r := f.rec(15).Raw(img); r[0]&0xE7 != 0x62 || r[1]&0x3F != 0x1A || r[2]&0xD7 != 0xC2 ||
		!bytes.Equal(r[3:11], []byte{0x02, 0x91, 0x10, 0x02, 0x00, 0x07, 0xA1, 0x20}) || r[11]&0x3F != 18 || string(r[13:]) != "TSQL   " {
		t.Fatalf("canale 16: % X", r)
	}
	// banda aeronautica: un canale nuovo prende il modo automatico; l'AM resta
	// finché il canale è in quella banda e torna FM fuori
	md := f.rec(36).F("mode")
	if md.Int(img) != 2 {
		t.Errorf("canale nuovo nella banda aeronautica: modo %d", md.Int(img))
	}
	md.SetInt(img, 0)
	c := *chs[5]
	c.Rx, c.Tx = 121500000, 121500000
	if err := f.Set(m, img, 36, &c); err != nil || md.Int(img) != 0 {
		t.Errorf("AM non conservata nella banda aeronautica: modo %d", md.Int(img))
	}
	c.Rx, c.Tx = 145500000, 145500000
	if err := f.Set(m, img, 36, &c); err != nil || md.Int(img) != 1 {
		t.Errorf("canale spostato fuori dalla banda aeronautica: modo %d", md.Int(img))
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
		{Rx: 145500000, Tx: 145500000, TxTone: "165.5"}, // subtono che la radio non ha
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N"},
		{Rx: 145500005, Tx: 145500005},
	}
	before := append([]byte{}, img...)
	for _, c := range bad {
		if err := f.Set(m, img, 90, c); err == nil {
			t.Errorf("canale non valido accettato: %+v", c)
		}
		if err := f.Set(m, img, 1, c); err == nil {
			t.Errorf("canale non valido accettato su un canale pieno: %+v", c)
		}
	}
	if !bytes.Equal(before, img) {
		t.Error("un canale rifiutato ha lasciato tracce")
	}
	f.PutRec(m, img, 50, f.Rec(m, img, 8))
	if a, b := f.Get(m, img, 8), f.Get(m, img, 50); a == nil || b == nil || *a != *b {
		t.Errorf("canale spostato diverso: %+v / %+v", a, b)
	}
	// cavo
	ctx := context.Background()
	oldPre, oldPost := ft90PreWait, ft90PostWait
	ft90PreWait, ft90PostWait = oldPre/20, oldPost/20 // (la prova con i tempi veri è TestChirpClone)
	defer func() { ft90PreWait, ft90PostWait = oldPre, oldPost }()
	e := f.emu(m, img)
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if !bytes.Equal(got, img) {
		t.Fatalf("lettura diversa dalla memoria della radio: %s", diffRanges(img, got))
	}
	mod := append([]byte{}, got...)
	if err := f.Set(m, mod, 20, &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true, Name: "NEW"}); err != nil {
		t.Fatal(err)
	}
	u := f.emu(m, img)
	goSession(t, m, u, func() error {
		_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
		return err
	})
	if fin := u.image(); !bytes.Equal(fin, mod) || u.(*ft90Emu).writes != 1 {
		t.Errorf("scrittura: %s", diffRanges(mod, fin))
	}
}
