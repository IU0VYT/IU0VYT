//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
)

// 4.85: Icom IC-F621-2. Il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui: toni indipendenti nei due versi, canali rifiutati senza
// tracce, banchi riuniti, voci del canale che il programma non mostra.
func TestIcomF621x485(t *testing.T) {
	good := []*Chan{
		{Rx: 446006250, Tx: 446006250, Scan: true, Name: "PMR 1", Power: 2},
		{Rx: 440500000, Tx: 445500000, TxTone: "88.5", Scan: true, Name: "PONTE", Narrow: true, Power: 0},
		{Rx: 450000000, Tx: 450000000, TxTone: "71.0", RxTone: "D023N", Scan: true, Name: "MISTO", Power: 1},
		{Rx: 460000000, Tx: 460000000, TxOff: true, RxTone: "254.1", Scan: true, Name: "ASCOLTO"},
		{Rx: 470000000, Tx: 462500000, TxTone: "D754N", RxTone: "D754N", Scan: true, Name: "DCS 754"},
	}
	bad := []*Chan{
		{Rx: 446000000, Tx: 446000000, TxTone: "D023I", Scan: true},
		{Rx: 446000000, Tx: 446000000, RxTone: "D023I", Scan: true},
		{Rx: 446000000, Tx: 446000000, TxTone: "69.4", Scan: true},
		{Rx: 446000000, Tx: 0, Scan: true},
	}
	m, img := giro455(t, "ic-f621-2", 7, good, bad)
	f := icf621Fam{}
	// le voci che il programma non mostra restano; il registro si riduce a
	// «tutto o niente» come in CHIRP
	r := f.rec(1)
	r.F("compander_on").SetInt(img, 1)
	r.F("tot_on").SetInt(img, 1)
	r.F("log_in").SetInt(img, 3)
	r.F("log_out").SetInt(img, 1)
	c := f.Get(m, img, 1)
	c.Name = "NUOVO NOME"
	if err := f.Set(m, img, 1, c); err != nil {
		t.Fatal(err)
	}
	if !r.F("compander_on").Bool(img) || !r.F("tot_on").Bool(img) || r.F("log_in").Int(img) != 3 || r.F("log_out").Int(img) != 0 {
		t.Error("voci del canale non conservate come in CHIRP")
	}
	if g := f.Get(m, img, 1); g == nil || g.Name != "NUOVO NOME" {
		t.Errorf("nome riletto: %+v", g)
	}
	// un indice di tono fuori elenco non fa cadere la lettura
	r.F("tx_tone").SetInt(img, 300)
	if g := f.Get(m, img, 1); g == nil || g.TxTone != "" {
		t.Errorf("tono fuori elenco: %+v", g)
	}
	// banchi: tutti i canali nel primo, sia nella copia inviata sia in quella letta
	b := f.mem().F("bank")
	b.I(0).F("capacity").SetInt(img, 10)
	b.I(3).F("capacity").SetInt(img, 20)
	out := append([]byte{}, img...)
	f.oneBank(out)
	if b.I(0).F("capacity").Int(out) != 256 || b.I(3).F("capacity").Int(out) != 0 {
		t.Error("banchi non riuniti")
	}
	if n := diffRanges(img, out); len(n) == 0 || !bytes.Equal(img[:b.I(0).Off], out[:b.I(0).Off]) {
		t.Errorf("la riunione dei banchi tocca altro: %v", n)
	}
}

// 4.85: una voce di testo riempita con spazi si legge per intero anche se ha
// più parole (prima si fermava al primo spazio: IC-F621-2, IC-T10)
func TestSettingsTestoConSpazi485(t *testing.T) {
	tab := chirpSettings()["ICF621_2Radio"]
	if tab == nil {
		t.Fatal("tabella mancante")
	}
	m := genByID["ic-f621-2"]
	img := loadImg(t, chirpImageFor(t, m))
	for i := range tab.Settings {
		if d := &tab.Settings[i]; d.Key == "clone_comment" {
			if s, err := readSetting(d, img); err != nil || s != "Simple Icom IC-F622 image" {
				t.Errorf("commento letto %q (%v)", s, err)
			}
			return
		}
	}
	t.Error("voce clone_comment assente")
}
