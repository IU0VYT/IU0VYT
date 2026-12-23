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

// 4.79: Kenwood TM-D700 (driver kenwood_d7.py di CHIRP). Comandi e campi della
// TH-D7 («MR 0,0,nnn», «MW», «MNA»), canali da 1 a 200, e in più i codici DCS:
// campo 9 a 1 e campo 11 con la posizione del codice contata da 1 seguita da
// uno zero. I testi attesi sono quelli che compone il driver di CHIRP.
func TestKwliveD700_479(t *testing.T) {
	m := kwlModel(t, "kw-tmd700")
	f := m.Fam.(kwlLateFam).kwlFam
	if m.First != 1 || m.Slots != 200 || m.NameMax != 8 {
		t.Fatalf("prima posizione %d, %d canali, nome di %d caratteri", m.First, m.Slots, m.NameMax)
	}
	for _, x := range []struct {
		c    Chan
		spec string
	}{
		// ponte con subtono in trasmissione: DCS spento, codice 023 («0010»)
		{Chan{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 Alfa"},
			"0,0,005,00145600000,0,2,0,1,0,0,09,0010,09,000600000,0,0"},
		// DCS 754 (ultimo dei 104 codici): posizione 104 → «1040»
		{Chan{Rx: 433500000, Tx: 433500000, TxTone: "D754N", RxTone: "D754N", Scan: false, Name: "DCS"},
			"0,0,005,00433500000,0,0,0,0,0,1,09,1040,09,000000000,0,1"},
		// banda aerea: AM
		{Chan{Rx: 118100000, Tx: 118100000, Scan: true},
			"0,0,005,00118100000,0,0,0,0,0,0,09,0010,09,000000000,1,0"},
	} {
		img := kwlBlank(m)
		c := x.c
		if err := f.Set(m, img, 4, &c); err != nil { // quinta posizione = canale 5 della radio
			t.Fatal(err)
		}
		if got := kwlText(f.rec(img, 4)[kwlSpecAt:]); got != x.spec {
			t.Errorf("testo del canale\n  %s\nvoluto\n  %s", got, x.spec)
		}
		if back := f.Get(m, img, 4); back == nil || *back != c {
			t.Errorf("riletto %+v, scritto %+v", back, c)
		}
	}
	if get, name, split := kwlCmds(kwlo(m), 4); get != "MR 0,0,005" || name != "MNA 0,005" || split != "MR 0,1,005" {
		t.Errorf("comandi %q, %q, %q", get, name, split)
	}
	// il codice DCS già nella radio resta quando il canale passa a un subtono, e
	// un testo della radio con un codice fuori elenco non fa uscire dall'elenco
	img := kwlBlank(m)
	d := &Chan{Rx: 145500000, Tx: 145500000, TxTone: "D025N", RxTone: "D025N", Scan: true}
	if err := f.Set(m, img, 0, d); err != nil {
		t.Fatal(err)
	}
	d2 := *d
	d2.TxTone, d2.RxTone = "100.0", ""
	if err := f.Set(m, img, 0, &d2); err != nil {
		t.Fatal(err)
	}
	if fl := kwlFields(m, f.rec(img, 0)); fl == nil || fl[9] != "0" || fl[11] != "0020" || fl[7] != "1" {
		t.Errorf("campi dopo il passaggio al subtono: %v", fl)
	}
	// combinazioni che la radio non ha
	for _, bad := range []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D025N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "69.3", Scan: true},
		{Rx: 145501000, Tx: 145501000, Scan: true},
	} {
		if f.Set(m, kwlBlank(m), 0, bad) == nil {
			t.Errorf("accettato %+v", bad)
		}
	}
	// via cavo: scritti e riletti tre canali (uno con la trasmissione separata)
	want := kwlBlank(m)
	for i, c := range []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "PONTE"},
		{Rx: 433500000, Tx: 433500000, TxTone: "D754N", RxTone: "D754N", Scan: true, Name: "DCS754"},
		{Rx: 146520000, Tx: 446000000, Scan: false, Name: "SPLIT"},
	} {
		if err := f.Set(m, want, i*7, c); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	e := f.emu(m, kwlBlank(m))
	goSession(t, m, e, func() error {
		_, err := f.Upload(ctx, m, "EMU", want, func(int, int, string) {})
		return err
	})
	e2 := f.emu(m, e.image())
	var got []byte
	goSession(t, m, e2, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	for _, i := range []int{0, 7, 14, 1} {
		a, b := f.Get(m, got, i), f.Get(m, want, i)
		if (a == nil) != (b == nil) || (a != nil && *a != *b) {
			t.Errorf("posizione %d: riletto %+v, scritto %+v", i+1, a, b)
		}
	}
	if !bytes.Equal(got[:16], want[:16]) {
		t.Errorf("intestazione del file diversa: % X / % X", got[:16], want[:16])
	}
}
