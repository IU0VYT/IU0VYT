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

// (solo prove) in CHIRP la mappa dei canali è nelle due sotto-radio, con gli
// stessi nomi dei campi: non si confronta campo per campo
func (ft81Fam) chirpNoLayout() {}

// (solo prove) il canale 1 di ogni banda non si può cancellare: le modifiche
// di prova lo lasciano stare
func (ft81Fam) lockedSlot(m *genModel, i int) bool { return i%99 == 0 }

// 4.54: Yaesu FT-8100 (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano)
func TestYaesuFT8100x454(t *testing.T) {
	m := genByID["ys-ft8100"]
	f := m.Fam.(ft81Fam)
	img := loadImg(t, chirpImageFor(t, m))
	if !f.Match(m, img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0:   {Rx: 145500000, Tx: 145500000, Scan: true, Power: 0},
		5:   {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 1},
		98:  {Rx: 146520000, Tx: 146520000, TxTone: "250.3", Scan: true, Power: 2},
		99:  {Rx: 430000000, Tx: 430000000, Scan: true},
		100: {Rx: 430700000, Tx: 435700000, TxTone: "67.0", Scan: true},
		197: {Rx: 433500000, Tx: 145500000, Scan: true}, // trasmissione su una frequenza separata
	}
	en := append([]byte{}, img[0x4D:0x67]...)
	for n, c := range chs {
		if err := f.Set(m, img, n, c); err != nil {
			t.Fatalf("canale %d: %v", n, err)
		}
		if g := f.Get(m, img, n); g == nil || *g != *c {
			t.Fatalf("canale %d riletto diverso: %+v / %+v", n, g, c)
		}
	}
	// bit «il canale c'è»: VHF 1, 6, 99 → bit 0, 5, 98; UHF 2 e 99 → bit 0 e 97;
	// UHF 1 → bit 7 dell'ultimo byte (come CHIRP)
	en[0] |= 0x21
	en[12] |= 0x04
	en[13] |= 0x01
	en[13+12] |= 0x82
	if got := img[0x4D:0x67]; !bytes.Equal(got, en) {
		t.Fatalf("bit dei canali: % X, attesi % X", got, en)
	}
	// 145,600 MHz −600 kHz, subtono 88,5 Hz, potenza media
	if r := f.rec(5).Raw(img); !bytes.Equal(r, []byte{0x00, 0x50, 0x48, 0x14, 0x56, 0x00, 0x00, 0x06, 0x00}) {
		t.Fatalf("canale 6: % X", r)
	}
	for _, n := range []int{0, 99} {
		if err := f.Set(m, img, n, nil); err == nil {
			t.Errorf("canale %d cancellato", n+1)
		}
	}
	if err := f.Set(m, img, 5, nil); err != nil || f.Get(m, img, 5) != nil || img[0x4D]&0x20 != 0 {
		t.Error("canale 6 non cancellato")
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D023N"},
		{Rx: 145500000, Tx: 145500000, TxTone: "159.8"}, // non è fra i 39 subtoni
		{Rx: 145512500, Tx: 145512500},
	}
	before := append([]byte{}, img...)
	for _, c := range bad {
		if err := f.Set(m, img, 50, c); err == nil {
			t.Errorf("canale non valido accettato: %+v", c)
		}
	}
	if !bytes.Equal(before, img) {
		t.Error("un canale rifiutato ha lasciato tracce")
	}
	// ogni metà accetta solo la sua banda
	if f.Locked(m, 3, nil, chs[100]) == nil || f.Locked(m, 120, nil, chs[0]) == nil || f.Locked(m, 3, nil, chs[0]) != nil ||
		f.Locked(m, 120, nil, chs[100]) != nil || f.trySlot(m, chs[0]) != 0 || f.trySlot(m, chs[100]) != 99 {
		t.Error("controllo della banda delle due metà")
	}
	f.PutRec(m, img, 60, f.Rec(m, img, 98))
	if a, b := f.Get(m, img, 98), f.Get(m, img, 60); a == nil || b == nil || *a != *b {
		t.Errorf("canale spostato diverso: %+v / %+v", a, b)
	}
	// cavo
	ctx := context.Background()
	e := f.emu(m, img)
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if want := e.image(); !bytes.Equal(got, want) {
		t.Fatalf("lettura diversa dalla memoria della radio: %s", diffRanges(want, got))
	}
	mod := append([]byte{}, got...)
	if err := f.Set(m, mod, 20, &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true}); err != nil {
		t.Fatal(err)
	}
	u := f.emu(m, img)
	goSession(t, m, u, func() error {
		_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
		return err
	})
	fin := u.image()
	if g := f.Get(m, fin, 20); g == nil || g.Rx != 145700000 || !yaesuSumsOK(ft81Clone, fin) || u.(*yaesuEmu).writes != 1 {
		t.Errorf("canale scritto non ritrovato nella radio o somma errata: %+v", g)
	}
	if n := len(mod) - 1; !bytes.Equal(fin[:n], mod[:n]) {
		t.Errorf("memoria finale diversa: %s", diffRanges(mod[:n], fin[:n]))
	}
}
