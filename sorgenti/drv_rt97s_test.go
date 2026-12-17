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
	"strings"
	"testing"
)

// (solo prove) le frequenze sono fisse (otto ingressi GMRS, uscita 5 MHz sotto):
// le modifiche di prova cambiano toni, potenza e larghezza, non la frequenza
func (rt97sFam) lockedSlot(m *genModel, i int) bool { return true }

// 4.64: ripetitore Retevis RT97S (il confronto byte per byte con CHIRP è nelle
// prove TestChirp*; qui i casi che quelle non toccano)
func TestRetevisRT97Sx464(t *testing.T) {
	good := []*Chan{
		{Rx: 467550000, Tx: 462550000, Scan: true, Power: 0},
		{Rx: 467575000, Tx: 462575000, TxTone: "88.5", Scan: true, Power: 2},
		{Rx: 467600000, Tx: 462600000, TxTone: "250.3", RxTone: "250.3", Scan: true, Narrow: true},
		{Rx: 467650000, Tx: 462650000, TxTone: "D023N", RxTone: "D754I", Scan: true, Power: 2},
		{Rx: 467700000, Tx: 462700000, RxTone: "67.0", Scan: true},
		{Rx: 467725000, Tx: 462725000, TxTone: "D031I", RxTone: "103.5", Scan: true, Narrow: true, Power: 2},
	}
	bad := []*Chan{
		{Rx: 467550000, Tx: 467550000},                 // senza i 5 MHz
		{Rx: 462550000, Tx: 457550000},                 // non è un ingresso GMRS
		{Rx: 467562500, Tx: 462562500},                 // canale intermedio
		{Rx: 467550000, Tx: 462550000, TxTone: "88.6"}, // subtono fuori elenco
		{Rx: 467550000, Tx: 462550000, RxTone: "D024N"},
	}
	m, img := giro455(t, "rt-rt97s", 2, good, bad)
	f := m.Fam.(rt97sFam)
	// 467,575 MHz, trasmissione 462,575, subtono 88,5 Hz in trasmissione, potenza bassa
	want := []byte{0x00, 0x75, 0x57, 0x46, 0x00, 0x75, 0x57, 0x46, 0xFF, 0xFF, 0x85, 0x08, 0, 0, 0x00, 0}
	want[1], want[2], want[3] = 0x75, 0x75, 0x46
	want[4], want[5], want[6], want[7] = 0x00, 0x75, 0x25, 0x46
	if r := f.rec(3).Raw(img); !bytes.Equal(r, want) {
		t.Errorf("canale 4: % X", r)
	}
	// D023N in trasmissione, D754I in ricezione
	if r := f.rec(7); r.F("txtone").Int(img) != 0x8023 || r.F("rxtone").Int(img) != 0xC754 {
		t.Errorf("codici DCS: %04X %04X", r.F("txtone").Int(img), r.F("rxtone").Int(img))
	}
	// una radio che si presenta con un altro nome: ci si ferma prima di leggere
	e := f.emu(m, img).(*rt97sEmu)
	e.ident = "P3207\x00\x00\x00"
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	go e.serve(b)
	_, _, err := f.Download(context.Background(), m, "EMU", func(int, int, string) {})
	openPortFunc = old
	a.Close()
	if err == nil || !strings.Contains(err.Error(), "P3207") {
		t.Errorf("identificativo diverso: %v", err)
	}
	// scrittura: le zone fuori dagli intervalli non partono (la radio simulata le rifiuterebbe)
	u := f.emu(m, img).(*rt97sEmu)
	goSession(t, m, u, func() error {
		_, err := f.Upload(context.Background(), m, "EMU", img, func(int, int, string) {})
		return err
	})
	if u.writes != (0x350+0x40)/16 {
		t.Errorf("blocchi scritti: %d", u.writes)
	}
}
