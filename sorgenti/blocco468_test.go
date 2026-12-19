// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.68: prove del blocco (revisione nuova di CHIRP, modelli nuovi)

import (
	"bytes"
	"testing"
)

func init() {
	// in CHIRP il modello ora si chiama «FTM-150» (E e R insieme)
	chirpTestImage["ys-ftm150"] = "Yaesu_FTM-150.img"
}

// 4.68: FTM-300DR e FTM-150 con la revisione nuova di CHIRP: frazione della
// frequenza a codici (canali da 8,33 kHz), scostamento di due byte, nomi con
// caratteri a due byte, FTM-150 con nomi di 8 caratteri e canale che riparte
// dal modello a ogni scrittura
func TestYaesuFTM468(t *testing.T) {
	for hz, want := range map[int64]byte{118000000: 0x01, 118008333: 0xD1, 118016666: 0xB1, 118033333: 0x51, 118041666: 0x31, 145012500: 0x41, 145001250: 0x21, 145006250: 0xA1} {
		b, ok := ftm300Put(hz)
		if !ok || b[0] != want || ftm300Hz(b) != hz {
			t.Errorf("%d Hz: % X %v (atteso primo byte %02X), riletta %d", hz, b, ok, want, ftm300Hz(b))
		}
	}
	for _, hz := range []int64{145000625, 145004375, 145005625, 145009375, 145000100} {
		if _, ok := ftm300Put(hz); ok {
			t.Errorf("%d Hz accettata", hz)
		}
	}
	for _, c := range []byte{0x11, 0x71, 0x91, 0xF1} {
		if hz := ftm300Hz([]byte{c, 0x45, 0x00}); hz != 145000000 {
			t.Errorf("codice %02X: %d Hz", c, hz)
		}
	}
	// nomi: «ＡＢ1» con due caratteri a due byte, poi un carattere semplice
	raw := append([]byte{0x23, 0x41, 0x23, 0x42, '1'}, bytes.Repeat([]byte{0xFF}, 11)...)
	if n := ftm300Name(raw, 0xA000, 16); n != "AB1" {
		t.Errorf("nome a due byte: %q", n)
	}
	if n := ftm300Name([]byte("MINGO\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF"), 0x07FF, 16); n != "MINGO" {
		t.Errorf("nome con la parola della radio: %q", n)
	}
	if n := ftm300Name([]byte("ABCDEFGHIJKLMNOP"), 0, 8); n != "ABCDEFGH" {
		t.Errorf("nome di 8 caratteri: %q", n)
	}
	if n := ftm300Name([]byte{0x21, 0x6F, 0x30, 0x21, 'x', 0xFF}, 0xA000, 16); n != "? x" {
		t.Errorf("carattere senza equivalente e codice non ammesso: %q", n)
	}
	m := genByID["ys-ftm150"]
	f := m.Fam.(ftm300Fam)
	img := make([]byte, ftm300Size)
	if m.NameMax != 8 {
		t.Fatalf("NameMax %d", m.NameMax)
	}
	if err := f.Set(m, img, 5, &Chan{Rx: 433000000, Tx: 449600000, Scan: true, Name: "LUNGHISSIMO NOME"}); err != nil {
		t.Fatal(err)
	}
	r := f.rec(m, 5)
	// 16,6 MHz = 332 passi da 50 kHz = 0x014C nei byte 12-13
	if b := r.Raw(img); b[1]&0x0F != 3 || b[12] != 0x01 || b[13] != 0x4C {
		t.Errorf("scostamento di 16,6 MHz: % X", b)
	}
	if g := f.Get(m, img, 5); g == nil || g.Tx != 449600000 || g.Name != "LUNGHISS" {
		t.Errorf("riletto: %+v", g)
	}
	// i bit senza significato tornano a zero, il gruppo (0x08) e il passo restano
	b := r.Raw(img)
	b[0] |= 0x58
	b[1] |= 0xC0
	b[5] = b[5]&0xF0 | 3
	b[11] = 0xE0 | 20
	b[14], b[15] = 1, 2
	r.SetRaw(img, b)
	g := f.Get(m, img, 5)
	if err := f.Set(m, img, 5, g); err != nil {
		t.Fatal(err)
	}
	if b := r.Raw(img); b[0] != 0x8B || b[1]&0xC0 != 0 || b[5]&0x0F != 3 || b[11] != 20 || b[14] != 0 || b[15] != 0 || b[12] != 0x01 || b[13] != 0x4C {
		t.Errorf("canale riscritto: % X", b)
	}
}

// 4.68: VX-6, cifra dei 100 Hz delle frequenze sul passo da 12,5 kHz (campo
// freq_adjust, CHIRP dal 12/2026); i canali scritti senza la cifra si leggono
// come prima
func TestYaesuVX6Adj468(t *testing.T) {
	m := genByID["ys-vx6"]
	f := m.Fam.(vxFam)
	img := make([]byte, 32587)
	r := f.rec(m, 10)
	cases := []struct {
		rx, tx   int64
		adj, dup int64
	}{
		{145012500, 145012500, 5, 0},
		{145500000, 145500000, 0, 0},
		{145612500, 145012500, 5, 1},
		{145000000, 433012500, 5, 3},
		{433037500, 145000000, 5, 3},
	}
	for _, c := range cases {
		if err := f.Set(m, img, 10, &Chan{Rx: c.rx, Tx: c.tx, Scan: true}); err != nil {
			t.Fatalf("%d / %d: %v", c.rx, c.tx, err)
		}
		if a, d := r.F("freq_adjust").Int(img), r.F("duplex").Int(img); a != c.adj || d != c.dup {
			t.Errorf("%d / %d: cifra %d, duplex %d", c.rx, c.tx, a, d)
		}
		if g := f.Get(m, img, 10); g == nil || g.Rx != c.rx || g.Tx != c.tx {
			t.Errorf("%d / %d: riletto %+v", c.rx, c.tx, g)
		}
	}
	// canale scritto da un programma che non usa la cifra
	if err := f.Set(m, img, 10, &Chan{Rx: 145012500, Tx: 145012500, Scan: true}); err != nil {
		t.Fatal(err)
	}
	r.F("freq_adjust").SetInt(img, 0)
	if g := f.Get(m, img, 10); g == nil || g.Rx != 145012500 {
		t.Errorf("senza la cifra: %+v", g)
	}
	// niente passi da 6,25 e da 8,33 kHz: la radio non li ha (e CHIRP li leggerebbe al kHz)
	for _, hz := range []int64{446006250, 118008333} {
		if err := f.Set(m, img, 11, &Chan{Rx: hz, Tx: hz, Scan: true}); err == nil {
			t.Errorf("%d Hz accettata", hz)
		}
	}
	if f.Get(m, img, 11) != nil {
		t.Errorf("canale scritto a metà")
	}
}

func init() {
	chirpTestImage["rt-rb48plus"] = "Retevis_RB48_Plus.img"
	chirpTestImage["wln-kdc1t"] = "WLN_KD-C1T.img"
}

func init() {
	chirpTestImage["wx-kg989g"] = "Wouxun_KG-989G.img"
	chirpTestImage["at-5189"] = "AnyTone_AT-5189.img"
}
