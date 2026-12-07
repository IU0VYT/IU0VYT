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

// chirpEncodeFix (solo prove): la scansione preferenziale di un canale
// modificato che resta nella scansione qui si conserva, CHIRP la toglie
func (f ft18Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		p := f.flag(m, i, "pskip")
		if p.Bool(base) && p.Bool(out) && !p.Bool(ref) && f.Get(m, ref, i) != nil {
			p.SetBool(ref, true)
		}
	}
}

// 4.53: Yaesu FT-1802M e FT-1500M (il confronto byte per byte con CHIRP è nelle
// prove TestChirp*; qui i casi che quelle non toccano e il collegamento via cavo)
func TestYaesuFT1802e1500M453(t *testing.T) {
	ctx := context.Background()
	for _, id := range []string{"ys-ft1802", "ys-ft1500m"} {
		m := genByID[id]
		f := m.Fam.(ft18Fam)
		k15 := ft18o(m).k15
		img := loadImg(t, chirpImageFor(t, m))
		if !f.Match(m, img) || f.Match(m, img[:len(img)-1]) {
			t.Fatalf("%s: riconoscimento dell'immagine", id)
		}
		for i := 0; i < m.Slots; i++ {
			_ = f.Set(m, img, i, nil)
			_ = f.Set(m, img, i, nil) // due volte: nascosto, poi non valido
			if f.Get(m, img, i) != nil || f.flag(m, i, "valid").Bool(img) {
				t.Fatalf("%s: canale %d non cancellato", id, i)
			}
		}
		chs := []*Chan{
			{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 +-/", Power: 1},
			{Rx: 145612500, Tx: 145012500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
			{Rx: 146520000, Tx: 146520000, TxTone: "254.1", Scan: true, Power: 3},
		}
		if !k15 {
			chs = append(chs,
				&Chan{Rx: 145212500, Tx: 145212500, TxTone: "D754N", RxTone: "D754N", Scan: true, Name: "DCS"},
				&Chan{Rx: 145225000, Tx: 145225000, TxTone: "D023N", Scan: true},
				&Chan{Rx: 145237500, Tx: 145237500, TxTone: "100.0", RxTone: "D114N", Scan: true},
				&Chan{Rx: 145250000, Tx: 145250000, TxTone: "D114N", RxTone: "100.0", Scan: true},
				&Chan{Rx: 145300000, Tx: 157575000, Scan: true, Name: "SPLIT"},  // scostamento a 12,5 kHz
				&Chan{Rx: 145300000, Tx: 145333000, Scan: true, Name: "SPLIT2"}, // 33 kHz
			)
		}
		for k, c := range chs {
			n := k*7 + 1
			if err := f.Set(m, img, n, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, n, err)
			}
			if g := f.Get(m, img, n); g == nil || *g != *c {
				t.Fatalf("%s canale %d riletto diverso: %+v / %+v", id, n, g, c)
			}
		}
		bad := []*Chan{
			{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
			{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
			{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I"},
			{Rx: 145500100, Tx: 145500100},
		}
		if k15 {
			bad = append(bad, &Chan{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D023N"},
				&Chan{Rx: 145600000, Tx: 145012500}, &Chan{Rx: 145000000, Tx: 171000000})
		}
		before := append([]byte{}, img...)
		for _, c := range bad {
			if err := f.Set(m, img, 90, c); err == nil {
				t.Errorf("%s: canale non valido accettato: %+v", id, c)
			}
		}
		if !bytes.Equal(before, img) {
			t.Errorf("%s: un canale rifiutato ha lasciato tracce", id)
		}
		// spostamento, cancellazione (il canale si nasconde) e canale nuovo nello stesso posto
		f.PutRec(m, img, 50, f.Rec(m, img, 8))
		if a, b := f.Get(m, img, 8), f.Get(m, img, 50); a == nil || b == nil || *a != *b {
			t.Errorf("%s: canale spostato diverso: %+v / %+v", id, a, b)
		}
		if err := f.Set(m, img, 8, nil); err != nil || f.Get(m, img, 8) != nil || !f.flag(m, 8, "valid").Bool(img) {
			t.Errorf("%s: canale non nascosto", id)
		}
		if err := f.Set(m, img, 8, chs[0]); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, img, 8); g == nil || *g != *chs[0] {
			t.Errorf("%s: canale nuovo dopo la cancellazione %+v", id, g)
		}
		// scansione preferenziale: resta se il canale resta nella scansione
		f.flag(m, 1, "pskip").SetBool(img, true)
		c := *chs[0]
		c.Name = "ALTRO"
		if err := f.Set(m, img, 1, &c); err != nil || !f.flag(m, 1, "pskip").Bool(img) || !f.Get(m, img, 1).Scan {
			t.Errorf("%s: scansione preferenziale persa", id)
		}
		c.Scan = false
		if err := f.Set(m, img, 1, &c); err != nil || f.flag(m, 1, "pskip").Bool(img) || f.Get(m, img, 1).Scan {
			t.Errorf("%s: canale tolto dalla scansione", id)
		}
		// cavo: lettura e scrittura con la radio simulata (la somma di controllo la mette la scrittura)
		e := f.emu(m, img)
		var got []byte
		goSession(t, m, e, func() error {
			var err error
			got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
			return err
		})
		if want := e.image(); !bytes.Equal(got, want) {
			t.Fatalf("%s: lettura diversa dalla memoria della radio: %s", id, diffRanges(want, got))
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
		fin := u.image()
		if g := f.Get(m, fin, 20); g == nil || g.Rx != 145700000 || g.Name != "NEW" || !yaesuSumsOK(f.yaesu(m), fin) {
			t.Errorf("%s: canale scritto non ritrovato nella radio o somma errata: %+v", id, g)
		}
		if n := len(mod) - 1; !bytes.Equal(fin[:n], mod[:n]) {
			t.Errorf("%s: memoria finale diversa: %s", id, diffRanges(mod[:n], fin[:n]))
		}
	}
	// FT-1802M: nome con il bit «mostra il nome», frequenza a 12,5 kHz in kHz
	m := genByID["ys-ft1802"]
	f := ft18Fam{}
	img := make([]byte, 8011)
	if err := f.Set(m, img, 0, &Chan{Rx: 145612500, Tx: 145012500, Name: "AB 1", Scan: true}); err != nil {
		t.Fatal(err)
	}
	if r := f.rec(m, 0).Raw(img); !bytes.Equal(r[2:5], []byte{0x14, 0x56, 0x12}) || !bytes.Equal(r[6:12], []byte{0x8A, 11, 36, 1, 0xFF, 0xFF}) ||
		!bytes.Equal(r[12:15], []byte{0x00, 0x06, 0x00}) || r[1]&0x30 != 0x10 || img[0x06EA] != 0x03 {
		t.Fatalf("FT-1802M: canale % X, bit %02X", r, img[0x06EA])
	}
}
