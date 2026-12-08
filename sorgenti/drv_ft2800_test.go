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
	"encoding/json"
	"testing"
)

// chirpEncodeFix (solo prove): la scansione preferenziale di un canale
// modificato che resta nella scansione qui si conserva, CHIRP la toglie
func (f ft28Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		p := f.rec(i).F("pskip")
		if !f.empty(base, i) && !f.empty(ref, i) && p.Bool(base) && p.Bool(out) && !p.Bool(ref) {
			p.SetBool(ref, true)
		}
	}
}

// 4.54: Yaesu FT-2800M (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano, il sottotipo e il cavo)
func TestYaesuFT2800M454(t *testing.T) {
	m := genByID["ys-ft2800"]
	f := m.Fam.(ft28Fam)
	img := bytes.Repeat([]byte{0xFF}, ft28Size)
	if !f.Match(m, img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/", Power: 1},
		{Rx: 145612500, Tx: 145012500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
		{Rx: 146520000, Tx: 146520000, TxTone: "D754N", RxTone: "D754N", Scan: true, Power: 3},
		{Rx: 145000000, Tx: 146000000, Scan: true, Name: "PIU"},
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
	// 145,6125 MHz −600 kHz, subtono e squelch 123,0 Hz, stretto, potenza bassa
	if r := f.rec(15).Raw(img); !bytes.Equal(r, []byte{0x14, 0x56, 0x12, 0x50, 0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0x06, 0, 0, 0x79, 0xF2, 18, 0}) ||
		string(f.nam(15).Raw(img)) != "TSQL  " {
		t.Fatalf("canale 15: % X «%s»", r, f.nam(15).Raw(img))
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N"},
		{Rx: 145500000, Tx: 145500000, TxTone: "100.0", RxTone: "D023N"},
		{Rx: 145500005, Tx: 145500005},
		{Rx: 145600000, Tx: 145012500},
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
	// spostamento, cancellazione, scansione preferenziale
	f.PutRec(m, img, 50, f.Rec(m, img, 8))
	if a, b := f.Get(m, img, 8), f.Get(m, img, 50); a == nil || b == nil || *a != *b {
		t.Errorf("canale spostato diverso: %+v / %+v", a, b)
	}
	if err := f.Set(m, img, 8, nil); err != nil || f.Get(m, img, 8) != nil {
		t.Error("canale non cancellato")
	}
	f.rec(1).F("pskip").SetBool(img, true)
	c := *chs[0]
	c.Name = "ALTRO"
	if err := f.Set(m, img, 1, &c); err != nil || !f.rec(1).F("pskip").Bool(img) || !f.Get(m, img, 1).Scan {
		t.Error("scansione preferenziale persa")
	}
	c.Scan = false
	if err := f.Set(m, img, 1, &c); err != nil || f.rec(1).F("pskip").Bool(img) || f.Get(m, img, 1).Scan {
		t.Error("canale non tolto dalla scansione")
	}
	// blocco del sottotipo nei metadati: elenco di numeri (dal file), di interi
	// (dalla lettura), assente o rovinato (vale quello di fabbrica)
	var fromFile map[string]interface{}
	_ = json.Unmarshal([]byte(`{"subtype_idblock":[12,1,65,51,53,3,0,185]}`), &fromFile)
	for k, tc := range []struct {
		meta map[string]interface{}
		want []byte
	}{
		{fromFile, ft28Known[1]},
		{map[string]interface{}{ft28MetaID: []int{12, 1, 65, 51, 53, 3, 0, 185}}, ft28Known[1]},
		{nil, ft28Known[0]},
		{map[string]interface{}{ft28MetaID: []int{12, 1, 65, 51, 53, 3, 0, 184}}, ft28Known[0]}, // somma sbagliata
		{map[string]interface{}{ft28MetaID: "x"}, ft28Known[0]},
		{map[string]interface{}{ft28MetaID: []interface{}{12.0, 1.5}}, ft28Known[0]},
	} {
		if got := ft28MetaBlock(tc.meta); !bytes.Equal(got, tc.want) {
			t.Errorf("metadati %d: blocco % X", k, got)
		}
	}
	// cavo: la radio dichiara il sottotipo con la trasmissione estesa; la lettura
	// lo porta nei metadati e la scrittura lo rimanda uguale
	ctx := context.Background()
	e := f.emu(m, img).(*ft28Emu)
	e.id = ft28Known[1]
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
	if b := ft28MetaBlock(meta); !bytes.Equal(b, ft28Known[1]) {
		t.Fatalf("sottotipo letto: % X", b)
	}
	// i metadati passano dal file .img e tornano uguali
	_, meta2 := splitImg(makeImg(m, got, meta))
	if b := ft28MetaBlock(meta2); !bytes.Equal(b, ft28Known[1]) {
		t.Fatalf("sottotipo dopo il passaggio dal file: % X (%v)", b, meta2[ft28MetaID])
	}
	mod := append([]byte{}, got...)
	if err := f.Set(m, mod, 20, &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true, Name: "NEW"}); err != nil {
		t.Fatal(err)
	}
	for k, tc := range []struct {
		ctx  context.Context
		want []byte
	}{{withImgMeta(ctx, meta2), ft28Known[1]}, {ctx, ft28Known[0]}} {
		u := f.emu(m, img).(*ft28Emu)
		goSession(t, m, u, func() error {
			_, err := f.Upload(tc.ctx, m, "EMU", mod, func(int, int, string) {})
			return err
		})
		if fin := u.image(); !bytes.Equal(fin, mod) || !u.done || !bytes.Equal(u.gotI, tc.want) {
			t.Errorf("scrittura %d: chiusura %v, sottotipo % X, %s", k, u.done, u.gotI, diffRanges(mod, fin))
		}
	}
}
