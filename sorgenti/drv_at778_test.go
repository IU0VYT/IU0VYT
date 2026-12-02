//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.50: famiglia AnyTone AT-778UV con la radio simulata: cavo con e senza eco,
// modello sbagliato, toni e nomi, canali che restano come li ha la radio.

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestAT778Cable(t *testing.T) {
	old, oldWait := openPortFunc, at778Wait
	at778Wait = 300 * time.Millisecond
	t.Cleanup(func() { openPortFunc, at778Wait = old, oldWait })
	m, vox := genByID["at-778uv"], genByID["rt-rt95vox"]
	f := m.Fam.(at778Fam)
	base := make([]byte, at778Size)
	base[at778Band] = 1
	chs := map[int]*Chan{
		0:   {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0", Power: 0},
		1:   {Rx: 433500000, Tx: 433500000, TxTone: "D023N", RxTone: "D754I", Narrow: true, Name: "PMR 8", Power: 2},
		7:   {Rx: 145500000, Tx: 434500000, RxTone: "62.5", Scan: true, Name: "SPLIT", Power: 1},
		199: {Rx: 439987500, Tx: 439987500, TxOff: true, Scan: true, Name: "RX", Power: 0},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	// il nome di 5 caratteri comincia dal secondo byte; un nome troppo lungo si taglia
	if n := f.rec(0).F("name").Raw(base); n[0] != 0 || string(n[1:]) != "R0   " {
		t.Errorf("nome: % X", n)
	}
	// combinazioni che la radio non ha
	for _, bad := range []*Chan{{Rx: 145500000, Tx: 145500000, TxTone: "60.0"}, {Rx: 145500000, Tx: 145500000, TxTone: "D089N"}} {
		if err := f.Set(m, append([]byte{}, base...), 3, bad); err == nil {
			t.Errorf("accettato %+v", bad)
		}
	}
	for _, echo := range []bool{true, false} {
		emu := f.emu(m, base).(*at778Emu)
		emu.echo = echo
		openPortFunc = func(name string, baud int) (Port, error) {
			a, b := newPipe()
			a.baud = baud
			go emu.serve(b)
			return a, nil
		}
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("eco %v: lettura: %v", echo, err)
		}
		want := append([]byte{}, got...)
		f.Set(m, want, 1, nil)
		f.Set(m, want, 30, &Chan{Rx: 145500000, Tx: 145500000, Scan: true, Name: "NEW"})
		if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
			t.Fatalf("eco %v: scrittura: %v", echo, err)
		}
		if !bytes.Equal(emu.image(), want) || emu.wrote != at778Size/at778Block {
			t.Fatalf("eco %v: memoria della radio diversa (%d blocchi scritti)", echo, emu.wrote)
		}
		// la scheda di un altro modello della famiglia: il messaggio dice quale aprire
		if _, _, err := vox.Fam.Download(context.Background(), vox, "COM7", noProg); err == nil || !strings.Contains(err.Error(), m.Name) {
			t.Errorf("eco %v: letta con la scheda sbagliata: %v", echo, err)
		}
	}
	// limite di banda: gamme della radio
	b0 := append([]byte{}, base...)
	b0[at778Band] = 2
	if b := f.Bands(m, b0); b[0].Hi != 146000000 {
		t.Errorf("gamme con il limite 2: %v", b)
	}
}
