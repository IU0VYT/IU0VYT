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

// chirpEncodeFix (solo prove), FTM-7250D: CHIRP legge la potenza come 1 bassa,
// 2 media, 3 alta ma la scrive rovesciata (3 − indice); qui si scrive come si
// legge. Il confronto accetta, nei soli canali che la prova ha modificato, la
// potenza di CHIRP uguale a 4 − la nostra.
func (f ysfmFam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	if m.ID != "ys-ftm7250d" {
		return
	}
	for i := 0; i < m.Slots; i++ {
		p := f.rec(m, i).F("power")
		if a, b := p.Int(out), p.Int(ref); a >= 1 && a <= 3 && b == 4-a && f.Get(m, out, i) != nil {
			p.SetInt(ref, a)
		}
	}
}

// 4.54: Yaesu FTM-3200D e FTM-7250D (il confronto byte per byte con CHIRP è
// nelle prove TestChirp*; qui i casi che quelle non toccano e il cavo)
func TestYaesuFTM454(t *testing.T) {
	ctx := context.Background()
	for _, id := range []string{"ys-ftm3200d", "ys-ftm7250d"} {
		m := genByID[id]
		f := m.Fam.(ysfmFam)
		img := loadImg(t, chirpImageFor(t, m))
		if !f.Match(m, img) || f.Match(m, img[:len(img)-1]) {
			t.Fatalf("%s: riconoscimento dell'immagine", id)
		}
		fq := m.Bands[0].Lo + 9500000 // 145,5 MHz o 117,5 MHz
		if id == "ys-ftm7250d" {
			fq = 433500000
		}
		chs := []*Chan{
			{Rx: fq, Tx: fq, Scan: true, Name: "S20", Power: 0},
			{Rx: fq + 100000, Tx: fq - 500000, TxTone: "88.5", Scan: true, Name: "R0 [x]", Power: 1},
			{Rx: fq + 112500, Tx: fq - 487500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Power: 2, Narrow: true},
			{Rx: fq + 25000, Tx: fq + 25000, TxTone: "D754N", RxTone: "D754N", Scan: true, Name: "DCS", Power: 2},
			{Rx: fq + 37500, Tx: fq + 37500, TxTone: "D023N", Scan: true, Power: 2},
			{Rx: fq + 50000, Tx: fq + 50000, TxTone: "100.0", RxTone: "D114N", Scan: true, Power: 2},
			{Rx: fq + 62500, Tx: fq + 62500, TxTone: "D114N", RxTone: "100.0", Scan: true, Power: 2},
			{Rx: fq, Tx: fq + 1333000, Scan: true, Name: "SPLIT", Power: 2},
		}
		for k, c := range chs {
			n := k*7 + 10
			if err := f.Set(m, img, n, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, n, err)
			}
			if g := f.Get(m, img, n); g == nil || *g != *c {
				t.Fatalf("%s canale %d riletto diverso: %+v / %+v", id, n, g, c)
			}
			// potenza nella memoria: 1 bassa, 2 media, 3 alta (sem 2, 1, 0)
			if raw := f.rec(m, n).F("power").Int(img); raw != int64(3-c.Power) {
				t.Errorf("%s canale %d: potenza scritta %d per sem %d", id, n, raw, c.Power)
			}
			if bit := f.rec(m, n).F("charsetbits").Int(img); (c.Name != "" && bit != f.opt(m).nameBit) || (c.Name == "" && bit != 0) {
				t.Errorf("%s canale %d: charsetbits %#x", id, n, bit)
			}
		}
		// il modo digitale non è gestito: i suoi bit restano come sono
		r := f.rec(m, 10)
		r.F("digmode").SetInt(img, 2)
		r.F("mode").SetInt(img, 0)
		c := *chs[0]
		c.Name = "ALTRO"
		if err := f.Set(m, img, 10, &c); err != nil || r.F("digmode").Int(img) != 2 {
			t.Errorf("%s: i bit del modo digitale sono cambiati (%v)", id, err)
		}
		if g := f.Get(m, img, 10); g == nil || g.Dig || g.Name != "ALTRO" {
			t.Errorf("%s: canale riletto %+v", id, g)
		}
		bad := []*Chan{
			{Rx: fq, Tx: fq, RxTone: "88.5"},
			{Rx: fq, Tx: fq, TxTone: "88.5", RxTone: "100.0"},
			{Rx: fq, Tx: fq, TxTone: "D023I", RxTone: "D023I"},
			{Rx: fq + 100, Tx: fq + 100},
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
		// spostamento e cancellazione (posizione azzerata, come CHIRP)
		f.PutRec(m, img, 150, f.Rec(m, img, 17))
		if a, b := f.Get(m, img, 17), f.Get(m, img, 150); a == nil || b == nil || *a != *b {
			t.Errorf("%s: canale spostato diverso: %+v / %+v", id, a, b)
		}
		if err := f.Set(m, img, 17, nil); err != nil || f.Get(m, img, 17) != nil || !bytes.Equal(f.rec(m, 17).Raw(img), make([]byte, 32)) {
			t.Errorf("%s: canale non cancellato", id)
		}
		// cavo: lettura e scrittura con la radio simulata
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
		if err := f.Set(m, mod, 20, &Chan{Rx: fq + 200000, Tx: fq - 400000, TxTone: "100.0", Scan: true, Name: "NEW", Power: 0}); err != nil {
			t.Fatal(err)
		}
		u := f.emu(m, img)
		goSession(t, m, u, func() error {
			_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
			return err
		})
		fin := u.image()
		if g := f.Get(m, fin, 20); g == nil || g.Rx != fq+200000 || g.Name != "NEW" || !yaesuSumsOK(f.yaesu(m), fin) {
			t.Errorf("%s: canale scritto non ritrovato nella radio o somma errata: %+v", id, g)
		}
	}
}
