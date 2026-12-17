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
	"testing"
)

// 4.64: Retevis MA1 (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano)
func TestRetevisMA1x464(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Power: 0, Name: "SIMPLE"},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 1, Name: "R0"},
		{Rx: 430700000, Tx: 435700000, TxTone: "250.3", RxTone: "250.3", Scan: false, Power: 2, Narrow: true, Name: "RU1"},
		{Rx: 433500000, Tx: 433500000, TxTone: "D023N", RxTone: "D754I", Scan: true, Name: "DCS"},
		{Rx: 145750000, Tx: 145750000, RxTone: "67.0", Scan: true, Name: ""},
		{Rx: 146520000, Tx: 446000000, TxTone: "D031I", RxTone: "103.5", Scan: true, Name: "SPLIT"},
		{Rx: 145800000, Tx: 145800000, TxOff: true, Scan: true, Name: "RX"},
		{Rx: 118100000, Tx: 118100000, Scan: true, Name: "AIR"},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6"},
		{Rx: 145500000, Tx: 145500000, RxTone: "D024N"},
		{Rx: 145500005, Tx: 145500005},
	}
	m, img := giro455(t, "rt-ma1", 100, good, bad)
	f := m.Fam.(ma1Fam)
	// 145,600 −600 kHz, subtono 88,5 Hz in trasmissione, potenza media
	want := append([]byte{0x00, 0x00, 0x56, 0x14, 0x00, 0x00, 0x50, 0x14, 0xFF, 0xFF, 0x85, 0x08, 0x40, 0x08, 0x01, 0x40,
		0x00, 0x00, 0x06, 0x00, 0x00, 0x00, 0xFF, 0xFF}, 'R', '0', 0, 0, 0, 0, 0xFF, 0xFF)
	if r := f.rec(101).Raw(img); !bytes.Equal(r, want) {
		t.Errorf("canale 102:\n% X\n% X", r, want)
	}
	// banda aeronautica: AM
	if r := f.rec(701); !r.F("am").Bool(img) {
		t.Error("canale in banda aeronautica senza AM")
	}
	// una modifica conserva le opzioni mostrate da CHIRP e azzera il resto
	r := f.rec(101)
	r.F("compand").SetInt(img, 1)
	r.F("bclo").SetInt(img, 2)
	r.F("step").SetInt(img, 6)
	r.F("pttid_mode").SetInt(img, 3)
	r.F("reverse").SetInt(img, 1)
	if err := f.Set(m, img, 101, good[0]); err != nil {
		t.Fatal(err)
	}
	if r.F("compand").Int(img) != 1 || r.F("bclo").Int(img) != 2 || r.F("step").Int(img) != 6 || r.F("pttid_mode").Int(img) != 3 || r.F("reverse").Int(img) != 0 {
		t.Errorf("opzioni dopo la modifica: % X", r.Raw(img))
	}
	// l'ultimo canale (999) esiste e ha i suoi bit
	if err := f.Set(m, img, 998, good[1]); err != nil || f.Get(m, img, 998) == nil || !th78Bit(img, th78Active, 998) {
		t.Errorf("canale 999: %v", err)
	}
	// l'immagine della TH-9800 non è una MA1, e viceversa
	if x := genByID["tyt-th9800"]; x.Fam.Match(x, img) {
		t.Error("immagine della MA1 presa per una TH-9800")
	}
}
