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

func init() { chirpTestImage["ys-ft2900"] = "Yaesu_FT-2900R_1900R.img" }

// chirpEncodeFix (solo prove): la scansione preferenziale di un canale
// modificato che resta nella scansione qui si conserva, CHIRP la toglie
func (f ft29Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		p := f.flag(i, "pskip")
		if p.Bool(base) && p.Bool(out) && !p.Bool(ref) && f.Get(m, ref, i) != nil {
			p.SetBool(ref, true)
		}
	}
}

// 4.54: Yaesu FT-2900 / FT-1900 (il confronto byte per byte con CHIRP è nelle
// prove TestChirp*; qui i casi che quelle non toccano, la versione e il cavo)
func TestYaesuFT2900x454(t *testing.T) {
	m := genByID["ys-ft2900"]
	f := m.Fam.(ft29Fam)
	img := loadImg(t, chirpImageFor(t, m))
	if !f.Match(m, img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	for i := 0; i < m.Slots; i++ {
		_ = f.Set(m, img, i, nil)
		_ = f.Set(m, img, i, nil) // due volte: nascosto, poi non valido
		if f.Get(m, img, i) != nil || f.flag(i, "valid").Bool(img) {
			t.Fatalf("canale %d non cancellato", i)
		}
	}
	chs := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/", Power: 1},
		{Rx: 145612500, Tx: 145012500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
		{Rx: 146520000, Tx: 146520000, TxTone: "254.1", Scan: true, Power: 3},
		{Rx: 145212500, Tx: 145212500, TxTone: "D754N", RxTone: "D754N", Scan: true, Name: "DCS"},
		{Rx: 145225000, Tx: 145225000, TxTone: "D023N", Scan: true},
		{Rx: 145237500, Tx: 145237500, TxTone: "100.0", RxTone: "D114N", Scan: true},
		{Rx: 145250000, Tx: 145250000, TxTone: "D114N", RxTone: "100.0", Scan: true},
		{Rx: 145262500, Tx: 145262500, TxTone: "100.0", RxTone: "77.0", Scan: true, Name: "T-T"},
		{Rx: 145287500, Tx: 145287500, TxTone: "D114N", RxTone: "D071N", Scan: true, Name: "D-D"},
		{Rx: 145300000, Tx: 157575000, Scan: true, Name: "SPLIT"},
		{Rx: 145337500, Tx: 144737500, Scan: true, Name: "A"},
	}
	for k, c := range chs {
		n := k*7 + 1
		if err := f.Set(m, img, n, c); err != nil {
			t.Fatalf("canale %d: %v", n, err)
		}
		if g := f.Get(m, img, n); g == nil || *g != *c {
			t.Fatalf("canale %d riletto diverso: %+v / %+v", n, g, c)
		}
	}
	// 145,6125 MHz −600 kHz: kHz 145612 con il passo di 12,5 kHz; nome «TSQL» con
	// il bit «mostra il nome»; canale dispari → metà alta del byte dei bit
	if r := f.rec(15).Raw(img); !bytes.Equal(r[:15], []byte{0x20, 0x12, 0x14, 0x56, 0x12, 0x42, 0x80 | 29, 28, 26, 21, 36, 36, 0x00, 0x06, 0x00}) ||
		!bytes.Equal(r[15:], []byte{18, 0, 0, 18, 0}) || img[0x06E4+7]&0xF0 != 0x70 {
		t.Fatalf("canale 15: % X, bit %02X", r, img[0x06E4+7])
	}
	// un canale a 12,5 kHz riscritto su una frequenza intera che finisce per 2 perde il passo di 12,5 kHz
	if err := f.Set(m, img, 15, &Chan{Rx: 145612000, Tx: 145612000, Scan: true}); err != nil || f.Get(m, img, 15).Rx != 145612000 {
		t.Errorf("passo di sintonia non corretto: %+v", f.Get(m, img, 15))
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, RxTone: "D023N"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I"},
		{Rx: 145500100, Tx: 145500100},
		{Rx: 145500500, Tx: 145500500},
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
	f.flag(1, "pskip").SetBool(img, true)
	c := *chs[0]
	c.Name = "ALTRO"
	if err := f.Set(m, img, 1, &c); err != nil || !f.flag(1, "pskip").Bool(img) || !f.Get(m, img, 1).Scan {
		t.Error("scansione preferenziale persa")
	}
	c.Scan = false
	if err := f.Set(m, img, 1, &c); err != nil || f.flag(1, "pskip").Bool(img) || f.Get(m, img, 1).Scan {
		t.Error("canale non tolto dalla scansione")
	}
	// blocco della versione per la scrittura
	for k, tc := range []struct {
		meta map[string]interface{}
		want []byte
	}{
		{nil, ft29IDs[0]},
		{map[string]interface{}{"rclass": "FT2900ModRadio"}, ft29IDs[2]},
		{map[string]interface{}{"rclass": "FT2900ModRadio", ft29MetaID: []int{0x56, 0x43, 0x32, 0x33, 0, 2, 0x41, 2, 1, 1}}, ft29IDs[1]},
		{map[string]interface{}{ft29MetaID: []interface{}{86.0, 67.0, 50.0, 51.0, 0.0, 2.0, 199.0, 1.0, 1.0, 1.0}}, ft29IDs[2]},
		{map[string]interface{}{ft29MetaID: []int{1, 2, 3}}, ft29IDs[0]},
	} {
		if got := ft29MetaBlock(tc.meta); !bytes.Equal(got, tc.want) {
			t.Errorf("metadati %d: blocco % X", k, got)
		}
	}
	// cavo: una radio della versione europea; la lettura porta la versione nei
	// metadati, la scrittura la rimanda; senza metadati la radio non conferma
	ctx := context.Background()
	e := f.emu(m, img).(*ft29Emu)
	e.id = ft29IDs[1]
	var got []byte
	var meta map[string]interface{}
	goSession(t, m, e, func() error {
		var err error
		got, meta, _, err = f.DownloadMeta(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if !bytes.Equal(got, img) {
		t.Fatalf("lettura diversa dalla memoria della radio: %s", diffRanges(img, got))
	}
	_, meta2 := splitImg(makeImg(m, got, meta))
	if b := ft29MetaBlock(meta2); !bytes.Equal(b, ft29IDs[1]) {
		t.Fatalf("versione dopo il passaggio dal file: % X", b)
	}
	mod := append([]byte{}, got...)
	if err := f.Set(m, mod, 20, &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true, Name: "NEW"}); err != nil {
		t.Fatal(err)
	}
	u := f.emu(m, img).(*ft29Emu)
	u.id = ft29IDs[1]
	goSession(t, m, u, func() error {
		_, err := f.Upload(withImgMeta(ctx, meta2), m, "EMU", mod, func(int, int, string) {})
		return err
	})
	if fin := u.image(); !u.done || !bytes.Equal(fin, mod) {
		t.Errorf("scrittura: completa %v, %s", u.done, diffRanges(mod, fin))
	}
	// versione sbagliata: la radio non conferma e non riceve niente
	u = f.emu(m, img).(*ft29Emu)
	u.id = ft29IDs[1]
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) { return a, nil }
	go func() { _ = u.serve(b) }()
	_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
	openPortFunc = old
	_ = a.Close()
	if err == nil || u.done || !bytes.Equal(u.image(), img) {
		t.Errorf("scrittura con la versione sbagliata: errore %v, completa %v", err, u.done)
	}
}
