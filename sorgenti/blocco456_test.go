// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"context"
	"testing"
)

func init() {
	chirpTestImage["bj-218"] = "LUITON_LT-725UV.img"
	chirpTestImage["bj-318"] = "LUITON_LT-725UV.img"
}

// 4.56: Luiton LT-725UV, Baojie BJ-218 e BJ-318
func TestLuiton725x456(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 a", Power: 2},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 433500000, RxTone: "67.0", Scan: true, Name: "SPLIT77"},
		{Rx: 162550000, Tx: 162550000, TxOff: true, TxTone: "D645I", Scan: true, Name: "WX"},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D024N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6", Scan: true},
	}
	for _, id := range []string{"lt-725uv", "bj-218", "bj-318"} {
		m, img := giro455(t, id, 30, good, bad)
		f := m.Fam.(lt725Fam)
		// canale 62: 430,6125 MHz +5 MHz, subtono 123,0 Hz nei due versi, stretta, potenza alta, nome «TSQL»
		want := []byte{0x02, 0x91, 0x10, 0x02, 0x04, 0xCE, 0xFF, 0x02, 0x98, 0xB1, 0x22, 0x04, 0xCE, 0xFF, 0xFF, 0x80, 4, 'T', 'S', 'Q', 'L', 0xFF, 0xFF, 0xFF}
		if r := f.rec(61).Raw(img); !bytes.Equal(r, want) {
			t.Errorf("%s canale 62: % X", id, r)
		}
		// banda inferiore: il canale 152 è il 24 della seconda lista, a 0x1000
		if a := 0x1000 + 23*24; string(img[a+17:a+19]) != "WX" || img[a+16] != 2 {
			t.Errorf("%s: il canale 152 non è nella seconda lista: % X", id, img[a:a+24])
		}
		// codice DCS in cifre decimali: 754 = 07 54 con il bit «digitale»
		if r := f.rec(91).Raw(img); r[11] != 0x87 || r[12] != 0x54 || r[4] != 0xC0 || r[5] != 0x23 {
			t.Errorf("%s canale 92: % X", id, r)
		}
		// un canale modificato tiene le voci che qui non si vedono
		r := f.rec(31)
		r.F("compander").SetInt(img, 1)
		r.F("botsignal").SetInt(img, 3)
		nc := *good[1]
		nc.Name = "R0"
		if err := f.Set(m, img, 31, &nc); err != nil {
			t.Fatal(err)
		}
		if r.F("compander").Int(img) != 1 || r.F("botsignal").Int(img) != 3 || r.F("recvmode").Int(img) != 0 {
			t.Errorf("%s: voci del canale perse: % X", id, r.Raw(img))
		}
		// la sigla in coda all'immagine letta è quella del modello
		e := f.emu(m, img)
		var got []byte
		goSession(t, m, e, func() error {
			var err error
			got, _, err = f.Download(context.Background(), m, "EMU", func(int, int, string) {})
			return err
		})
		if len(got) != lt725Size+8 || !bytes.HasPrefix(got[lt725Size:], []byte(m.Model)) {
			t.Errorf("%s: sigla in coda %q", id, got[lt725Size:])
		}
		// una radio che rifiuta il saluto: errore
		bad := &lt725Emu{img: make([]byte, lt725Size)}
		a, b := newPipe()
		old := openPortFunc
		openPortFunc = func(string, int) (Port, error) { return a, nil }
		go func() { emuRead(b, 8); b.Write([]byte{0x15}) }()
		if _, _, err := f.Download(context.Background(), m, "EMU", func(int, int, string) {}); err == nil {
			t.Error("saluto rifiutato: nessun errore")
		}
		openPortFunc = old
		a.Close()
		_ = bad
	}
}

// 4.56: Wouxun KG-UV980P, KG-1000G e KG-1000G Plus
func TestWouxun980x456(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 a", Power: 2},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 462562500, Tx: 462562500, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 433500000, RxTone: "67.0", Scan: true, Name: "SPLIT 77"},
		{Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Name: "WX"},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D024N", Scan: true},
		{Rx: 1200000000, Tx: 1200000000, Scan: true},
	}
	for _, id := range []string{"wx-kguv980p", "wx-kg1000g", "wx-kg1000gplus"} {
		m, img := giro455(t, id, 30, good, bad)
		f := m.Fam.(kg980Fam)
		// canale 62: 430,6125 MHz +5 MHz, subtono 123,0 Hz nei due versi, stretta, potenza media, nome «TSQL»
		r, n, v := f.recs(61)
		want := []byte{0x43, 0x06, 0x12, 0x50, 0x43, 0x56, 0x12, 0x50, 0x04, 0xCE, 0x04, 0xCE, 0x08, 0xC9, 0x00, 0x00}
		if !bytes.Equal(r.Raw(img), want) || string(n.Raw(img)) != "TSQL\x00\x00\x00\x00" || img[v] != 0 || r.Off != 0x09F0+16*62 || v != 0x6FFF+62 {
			t.Errorf("%s canale 62: % X / % X / %02X", id, r.Raw(img), n.Raw(img), img[v])
		}
		// codice DCS in decimale: 754 = 0x82F2, 023 invertito = 0xC017
		if r, _, _ := f.recs(91); r.F("txtone").Int(img) != 0x82F2 || r.F("rxtone").Int(img) != 0xC017 || r.F("power").Int(img) != 3 {
			t.Errorf("%s canale 92: % X", id, r.Raw(img))
		}
		// un canale in AM resta in AM
		r, _, _ = f.recs(31)
		r.F("am_mode").SetInt(img, 1)
		if err := f.Set(m, img, 31, good[1]); err != nil || !r.F("am_mode").Bool(img) {
			t.Errorf("%s: modo AM perso (%v)", id, err)
		}
		// una posizione segnata 80 è vuota anche con una frequenza dentro
		img[v] = 0x80
		if f.Get(m, img, 61) != nil {
			t.Errorf("%s: posizione segnata 80 non vuota", id)
		}
		// le immagini delle altre famiglie Wouxun non sono di questa
		if o := loadImg(t, chirpImageFor(t, genByID["wx-kg935g"])); f.Match(m, o) {
			t.Errorf("%s: riconosciuta l'immagine della KG-935G", id)
		}
	}
}

// 4.56: Wouxun KG-UV920P-A
func TestWouxun920x456(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 a", Power: 2},
		{Rx: 430612500, Tx: 435612500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 433500000, RxTone: "67.0", Scan: true, Name: "SPLIT 77"},
		{Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Name: "WX{~}"},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D024N", Scan: true},
	}
	m, img := giro455(t, "wx-kguv920pa", 30, good, bad)
	f := m.Fam.(kg920Fam)
	// canale 62: 430,6125 MHz +5 MHz, subtono 123,0 Hz nei due versi, stretta, potenza media, nome «TSQL»
	r, n := f.recs(61)
	want := []byte{0x43, 0x06, 0x12, 0x50, 0x43, 0x56, 0x12, 0x50, 0x04, 0xCE, 0x04, 0xCE, 0x08, 0xDB, 0x00, 0x00}
	if !bytes.Equal(r.Raw(img), want) || !bytes.Equal(n.Raw(img), []byte{36, 35, 33, 28, 80, 80, 80, 80}) || r.Off != 0x0800+16*61 {
		t.Errorf("canale 62: % X / % X", r.Raw(img), n.Raw(img))
	}
	// un canale modificato tiene scrambler, compander e modo del silenziamento
	r, _ = f.recs(31)
	r.F("scrambler").SetInt(img, 5)
	r.F("compander").SetInt(img, 1)
	r.F("mute_mode").SetInt(img, 3)
	if err := f.Set(m, img, 31, good[1]); err != nil || r.F("scrambler").Int(img) != 5 || r.F("compander").Int(img) != 1 || r.F("mute_mode").Int(img) != 3 {
		t.Errorf("voci del canale perse (%v): % X", err, r.Raw(img))
	}
	// un canale cancellato: FF e nome di spazi
	if err := f.Set(m, img, 31, nil); err != nil || r.Raw(img)[0] != 0xFF {
		t.Fatal("canale non cancellato")
	}
	if _, n := f.recs(31); !bytes.Equal(n.Raw(img), bytes.Repeat([]byte{80}, 8)) {
		t.Errorf("nome del canale cancellato: % X", n.Raw(img))
	}
}

// 4.56: Retevis RT98
func TestRetevisRT98x456(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0-A", Power: 2},
		{Rx: 145612500, Tx: 145012500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 146520000, Tx: 146520000, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 147300000, RxTone: "62.5", Scan: true, Name: "SPLIT7"},
		{Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Name: "WX"},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D784N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6", Scan: true},
	}
	m, img := giro455(t, "rt-rt98", 25, good, bad)
	f := m.Fam.(rt98Fam)
	// canale 52: 145,6125 MHz -600 kHz, subtono 123,0 Hz nei due versi (posizione 19), stretta, potenza media
	r := f.rec(51)
	want := []byte{0x14, 0x56, 0x12, 0x50, 0x00, 0x06, 0x00, 0x00, 0x00, 0x18, 0x10, 0x05, 19, 19, 0, 0, 0, 'T', 'S', 'Q', 'L', ' ', ' '}
	if !bytes.Equal(r.Raw(img)[:23], want) || !at778Bit(img, rt98Occ, 51) || !at778Bit(img, rt98Scan, 51) {
		t.Errorf("canale 52: % X", r.Raw(img))
	}
	// codice DCS: 754 = posizione 492 (0x1EC), 023 invertito = 19
	if r := f.rec(76); r.F("txcode").Int(img) != 0xEC || r.F("txdcsextra").Int(img) != 1 || r.F("rxcode").Int(img) != 19 || !r.F("rxinv").Bool(img) || r.F("txinv").Bool(img) {
		t.Errorf("canale 77: % X", r.Raw(img))
	}
	// le gamme sono quelle del tipo di radio scritto nella memoria (qui RT98V, modo 1)
	if b := f.Bands(m, img); len(b) != 1 || b[0].Lo != 136000000 || b[0].Hi != 174000000 {
		t.Errorf("gamme: %v", b)
	}
	// versione PMR446: canali 1-16 a frequenza fissa, potenza bassa, stretta; gli altri di sola ricezione
	pmr := append([]byte{}, img...)
	copy(pmr[rt98Type:], "RT98U\x00\x00")
	pmr[rt98Mode] = 0
	if b := f.Bands(m, pmr); len(b) != 1 || b[0].Lo != 446000000 {
		t.Errorf("gamme PMR: %v", b)
	}
	if err := f.Set(m, pmr, 2, &Chan{Rx: 446100000, Tx: 446100000}); err == nil {
		t.Error("canale PMR fisso con un'altra frequenza: nessun errore")
	}
	if err := f.Set(m, pmr, 2, &Chan{Rx: 446031250, Tx: 446031250, Power: 0}); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, pmr, 2); g == nil || g.Rx != 446031250 || !g.Narrow || g.Power != 2 || g.TxOff {
		t.Errorf("canale PMR 3: %+v", g)
	}
	if err := f.Set(m, pmr, 20, &Chan{Rx: 446100000, Tx: 446100000}); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, pmr, 20); g == nil || !g.TxOff {
		t.Errorf("canale 21 in modo PMR: %+v", g)
	}
	// la scrittura si ferma se la radio è di un altro tipo o ha un altro limite di banda
	for k, e := range []*at778Emu{f.emu(m, pmr).(*at778Emu), f.emu(m, img).(*at778Emu)} {
		if k == 1 {
			e.band = 2
		}
		a, b := newPipe()
		old := openPortFunc
		openPortFunc = func(string, int) (Port, error) { return a, nil }
		go e.serve(b)
		_, err := f.Upload(context.Background(), m, "EMU", img, func(int, int, string) {})
		openPortFunc = old
		a.Close()
		if err == nil || e.wrote != 0 {
			t.Errorf("scrittura su una radio diversa (%d): errore %v, %d blocchi scritti", k, err, e.wrote)
		}
	}
}
