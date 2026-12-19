// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.57: prove del blocco (veicolari con i driver di CHIRP)

import (
	"bytes"
	"context"
	"testing"
)

// chirpInvalid (solo prove): uno scostamento oltre 9,999 MHz non entra nelle
// quattro cifre del campo; CHIRP ne scrive solo le ultime quattro (19,7 MHz
// diventa 9,7), qui si scrive la frequenza di trasmissione per esteso
func (ra87Fam) chirpInvalid(m *genModel, c *Chan) bool {
	d := c.Tx - c.Rx
	return d > 9999000 || d < -9999000
}

// 4.57: AnyTone 5888UVIII
func TestAnyTone5888UVIIIx457(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0-A", Power: 2},
		{Rx: 430012500, Tx: 435012500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true, Power: 3},
		{Rx: 223500000, Tx: 221900000, RxTone: "62.5", Scan: true, Name: "ABCDEFG"},
		{Rx: 118100000, Tx: 118100000, TxOff: true, Scan: true, Name: "TWR"},
	}
	bad := []*Chan{
		{Rx: 200000000, Tx: 200000000, Scan: true},
		{Rx: 145500000, Tx: 145500050, Scan: true},
		{Rx: 145500000, Tx: 435500000, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D784N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6", Scan: true},
	}
	m, img := giro455(t, "at-5888uviii", 25, good, bad)
	f := m.Fam.(at5888iiiFam)
	// canale 52: 430,0125 MHz +5 MHz, subtono 123,0 Hz nei due versi (posizione 19), stretta, potenza media
	want := []byte{0x04, 0x30, 0x01, 0x25, 0x00, 0x05, 0x00, 0x00, 0x00, 0x08, 0x06, 0x05, 19, 19, 0, 0, 0, 3, 1, 0, 0, 0, 0, 'T', 'S', 'Q', 'L', ' ', ' ', ' ', 0, 0}
	if r := f.rec(51); !bytes.Equal(r.Raw(img), want) || img[at3Flags+51] != 10 {
		t.Errorf("canale 52: % X, byte del canale %02X", r.Raw(img), img[at3Flags+51])
	}
	// 446 MHz: lato destro ammesso; canale 27 senza scansione (0x10 = salto); 223,5 e 118,1 MHz: solo lato sinistro (0x80)
	for n, w := range map[int]byte{76: 10, 101: 0x80 | 10, 126: 0x80 | 10, 26: 0x10 | 10, 1: 10} {
		if img[at3Flags+n] != w {
			t.Errorf("byte del canale %d: %02X (atteso %02X)", n+1, img[at3Flags+n], w)
		}
	}
	// codice DCS: 754 = posizione 492 (0x1EC), 023 invertito = 19
	if r := f.rec(76); r.F("txcode").Int(img) != 0xEC || r.F("txdcsextra").Int(img) != 1 || r.F("rxcode").Int(img) != 19 || !r.F("rxdcsinv").Bool(img) || r.F("txdcsinv").Bool(img) {
		t.Errorf("canale 77: % X", r.Raw(img))
	}
	// AM, gruppo, salto «P» e subtono personalizzato restano quando il canale viene modificato
	r := f.rec(200)
	if err := f.Set(m, img, 200, &Chan{Rx: 121500000, Tx: 121500000, TxTone: "100.0", Scan: true}); err != nil {
		t.Fatal(err)
	}
	r.F("is_am").SetInt(img, 1)
	r.F("txtone").SetInt(img, 51)
	r.F("custtone").SetInt(img, 1337)
	r.F("scramble").SetInt(img, 4)
	img[at3Flags+200] = 0x80 | 0x20 | 3
	g := f.Get(m, img, 200)
	if g == nil || g.TxTone != "88.5" || !g.Scan {
		t.Fatalf("canale 201: %+v", g)
	}
	g.Name = "EMERG"
	if err := f.Set(m, img, 200, g); err != nil {
		t.Fatal(err)
	}
	if r.F("is_am").Int(img) != 1 || r.F("txtone").Int(img) != 51 || r.F("custtone").Int(img) != 1337 || r.F("scramble").Int(img) != 4 || img[at3Flags+200] != 0x80|0x20|3 {
		t.Errorf("canale 201 dopo la modifica: % X, byte del canale %02X", r.Raw(img), img[at3Flags+200])
	}
	// un altro subtono toglie quello personalizzato; fuori da 108-180 MHz l'AM si toglie
	g.TxTone, g.Rx, g.Tx = "100.0", 433500000, 433500000
	if err := f.Set(m, img, 200, g); err != nil {
		t.Fatal(err)
	}
	if r.F("is_am").Int(img) != 0 || r.F("txtone").Int(img) != 13 || r.F("custtone").Int(img) != 0 || img[at3Flags+200] != 0x20|3 {
		t.Errorf("canale 201 dopo la seconda modifica: % X, byte del canale %02X", r.Raw(img), img[at3Flags+200])
	}
	// cancellazione: il gruppo si toglie; i canali «limite» e «hyper» non sono mai toccati
	if err := f.Set(m, img, 200, nil); err != nil || img[at3Flags+200]&0x4F != 0x4A {
		t.Errorf("canale cancellato: %v, byte %02X", err, img[at3Flags+200])
	}
	// blocchi da leggere e scrivere: mai i primi 256 byte, mai i canali vuoti
	if at3Send(img, 0x00F0) || !at3Send(img, 0x0100) || at3Send(img, at3Mem+32*200) || !at3Send(img, at3Mem+32*51+16) || at3Send(img, 0x7FD0) {
		t.Error("scelta dei blocchi da scrivere")
	}
}

// 4.57: Retevis RA87
func TestRetevisRA87x457(t *testing.T) {
	good := []*Chan{
		{Rx: 462562500, Tx: 462562500, Scan: true, Name: "GMRS1", Power: 0},
		{Rx: 462550000, Tx: 467550000, TxTone: "88.5", Name: "RPT/15", Power: 4},
		{Rx: 462575000, Tx: 467575000, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 3},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true, Power: 1},
		{Rx: 430000000, Tx: 449700000, RxTone: "67.0", Scan: true, Name: "SPLIT", Power: 2},
		{Rx: 462562500, Tx: 467575000, Scan: true, Name: "ODD"},
	}
	bad := []*Chan{
		{Rx: 462562500, Tx: 462562500, TxOff: true, Scan: true},
		{Rx: 462562500, Tx: 462562505, Scan: true},
		{Rx: 462562500, Tx: 462562500, TxTone: "D784N", Scan: true},
		{Rx: 462562500, Tx: 462562500, TxTone: "88.6", Scan: true},
	}
	m, img := giro455(t, "rt-ra87", 25, good, bad)
	f := m.Fam.(ra87Fam)
	// canale 51 (lato sinistro): 462,575 MHz +5 MHz, 123,0 Hz nei due versi, stretta, potenza media
	want := []byte{0x04, 0x62, 0x57, 0x50, 0x00, 0x01, 0x00, 0xCE, 0x04, 0xCE, 0x04, 0x00, 0x50, 0x00, 0x00, 0x01,
		0, 0, 0, 0, 0, 0, 0x30, 0, 0, 'T', 'S', 'Q', 'L', 0xFF, 0xFF, 0x00}
	if r := f.rec(51); !bytes.Equal(r.Raw(img), want) {
		t.Errorf("canale 51: % X", r.Raw(img))
	}
	// canale 76: DCS 754 in trasmissione, 023 invertito in ricezione; senza scansione
	if r := f.rec(76).Raw(img); r[7] != 0x23 || r[8] != 0xA0 || r[9] != 0x54 || r[10] != 0x27 || r[31] != 0 {
		t.Errorf("canale 76: % X", r)
	}
	// canale 101 (lato destro, posizione 1): scostamento di 19,7 MHz = frequenza di trasmissione per esteso
	if r := f.rec(101); r.Off != 0x0D40+32 || r.F("duplex").Int(img) != 0 || r.F("offset").Int(img) != 0 || r.F("txfreq").Int(img) != 44970000 {
		t.Errorf("canale 101: % X", r.Raw(img))
	}
	// canale 126: scostamento non in kHz interi
	if r := f.rec(126); r.F("txfreq").Int(img) != 46757500 || r.Raw(img)[31] != 0 {
		t.Errorf("canale 126: % X", r.Raw(img))
	}
	// canale senza toni: 0x0800 in ricezione, 0x0008 in trasmissione; canale cancellato: FF e 0x80 in coda
	if r := f.rec(1).Raw(img); r[7] != 0x00 || r[8] != 0x08 || r[9] != 0x08 || r[10] != 0x00 {
		t.Errorf("canale 1: % X", r)
	}
	if r := f.rec(5).Raw(img); r[0] != 0xFF || r[31] != 0x80 {
		t.Errorf("canale vuoto: % X", r)
	}
	// le voci che qui non si vedono restano
	r := f.rec(51)
	for _, k := range []string{"step", "beatshift", "compand", "scramble", "hide", "reverse"} {
		r.F(k).SetInt(img, 1)
	}
	g := f.Get(m, img, 51)
	g.Name = "NEW"
	if err := f.Set(m, img, 51, g); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"step", "beatshift", "compand", "scramble", "hide", "reverse"} {
		if r.F(k).Int(img) != 1 {
			t.Errorf("%s non conservato", k)
		}
	}
}

// 4.57: BTECH UV-50X3
func TestBtechUV50X3x457(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0-a", Power: 2},
		{Rx: 430012500, Tx: 435012500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754N", RxTone: "D023I", Scan: true},
		{Rx: 145300000, Tx: 433300000, RxTone: "67.0", Scan: true, Name: "CROSS!"},
		{Rx: 118100000, Tx: 118100000, TxOff: true, Scan: true},
	}
	bad := []*Chan{
		{Rx: 145500005, Tx: 145500005, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D784N", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6", Scan: true},
	}
	m, img := giro455(t, "btech-uv50x3", 140, good, bad)
	f := m.Fam.(vgcFam)
	// canale 281 (lato sinistro): 430,0125 MHz, trasmissione a 435,0125, 123,0 Hz nei due versi, media, stretta, nome mostrato
	r, n, _, _, _ := f.pos(281)
	want := []byte{0x50, 0x12, 0x00, 0x43, 0x50, 0x12, 0x50, 0x43, 0x30, 0x12, 0x30, 0x12, 0x18, 0x10, 0xFF, 0xFF}
	if !bytes.Equal(r.Raw(img), want) || !bytes.Equal(n.Raw(img)[:6], []byte{'T', 'S', 'Q', 'L', 0xFF, 0xFF}) || !at778Bit(img, 0x6000, 281) || !at778Bit(img, 0x6040, 281) {
		t.Errorf("canale 281: % X / % X", r.Raw(img), n.Raw(img))
	}
	// canale 421: DCS 023 invertito in ricezione (23 C0), 754 normale in trasmissione (54 87)
	if r, _, _, _, _ := f.pos(421); !bytes.Equal(r.Raw(img)[8:12], []byte{0x23, 0xC0, 0x54, 0x87}) {
		t.Errorf("canale 421: % X", r.Raw(img))
	}
	// canale 561 = posizione 61 del lato destro; canale 701: sola ricezione (trasmissione a FF), senza nome ma «mostra il nome» (canale nuovo)
	if r, _, used, scan, k := f.pos(561); r.Off != 0x2000+61*16 || used != 0x6080 || scan != 0x60C0 || k != 61 || !at778Bit(img, 0x6080, 61) {
		t.Errorf("canale 561: posizione 0x%04X", r.Off)
	}
	r, _, _, _, _ = f.pos(701)
	if raw := r.Raw(img); !bytes.Equal(raw[4:8], []byte{0xFF, 0xFF, 0xFF, 0xFF}) || raw[13] != 0x10 {
		t.Errorf("canale 701: % X", raw)
	}
	// un canale già pieno: blocco su canale occupato, «revert» e modo AM restano; senza nome «mostra il nome» si toglie
	r.F("bcl").SetBool(img, true)
	r.F("revert").SetBool(img, true)
	r.F("wn").SetInt(img, 3)
	g := f.Get(m, img, 701)
	g.Power = 2
	if err := f.Set(m, img, 701, g); err != nil {
		t.Fatal(err)
	}
	if raw := r.Raw(img); raw[12] != 0x2D || raw[13] != 0x20 {
		t.Errorf("canale 701 modificato: % X", raw)
	}
	g.Narrow = true
	if err := f.Set(m, img, 701, g); err != nil || r.F("wn").Int(img) != 2 {
		t.Errorf("canale 701 in banda stretta: %v, % X", err, r.Raw(img))
	}
}

// chirpInvalid (solo prove): combinazioni di toni che la radio non ha, e
// scostamenti che non sono in passi da 50 kHz (CHIRP li arrotonda; qui si
// scrive la frequenza di trasmissione per esteso)
func (f ftm300Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	d := c.Tx - c.Rx
	if d < 0 {
		d = -d
	}
	return f.tmode(t, r) < 0 || c.TxOff || d <= 70000000 && d%50000 != 0
}

// 4.57: Yaesu FTM-300DR
func TestYaesuFTM300x457(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 Monte Cavo", Power: 2},
		{Rx: 430012500, Tx: 435012500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 433500000, Tx: 433500000, TxTone: "D754N", RxTone: "D754N", Scan: true},
		{Rx: 145300000, Tx: 433300000, Scan: true, Name: "Cross band 16ch."},
		{Rx: 145212500, Tx: 145225000, Scan: true, Name: "ODD"},
	}
	bad := []*Chan{
		{Rx: 145500100, Tx: 145500100, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxOff: true, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D023I", Scan: true},
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.6", Scan: true},
	}
	m, img := giro455(t, "ys-ftm300d", 100, good, bad)
	f := m.Fam.(ftm300Fam)
	// canale 202: 430,0125 MHz +5 MHz (100 passi da 50 kHz), 123,0 Hz nei due versi (posizione 18), media, stretta, senza salto
	want := []byte{0x83, 0x23, 0x44, 0x30, 0x01, 0x20, 0, 0, 0, 0x40 | 18, 0, 0x0F, 0, 100, 0, 0}
	if r := f.rec(m, 201); !bytes.Equal(r.Raw(img), want) || !bytes.Equal(f.flag(m, 201).Raw(img), []byte{0, 0}) || string(f.name(m, 201).Raw(img)[:5]) != "TSQL\xFF" {
		t.Errorf("canale 202: % X / % X", r.Raw(img), f.name(m, 201).Raw(img))
	}
	// canale 102 senza scansione (0x20); canale 302 senza nome (FFFF) e con il codice DCS 754 (ultimo dell'elenco)
	if r := f.rec(m, 101).Raw(img); r[0] != 0xA1 || r[1] != 0x02 || r[13] != 12 || r[9] != 0x80|8 {
		t.Errorf("canale 102: % X", r)
	}
	if r := f.rec(m, 301); r.F("tone_mode").Int(img) != 4 || int(r.F("dcs").Int(img)) != len(dtcsCodes)-1 || !bytes.Equal(f.flag(m, 301).Raw(img), []byte{0xFF, 0xFF}) {
		t.Errorf("canale 302: % X", r.Raw(img))
	}
	// canali 402 e 502: frequenza di trasmissione per esteso (banda diversa; scostamento di 12,5 kHz)
	if r := f.rec(m, 401).Raw(img); r[1] != 0x04 || !bytes.Equal(r[6:9], []byte{0x04, 0x33, 0x30}) || r[13] != 0 {
		t.Errorf("canale 402: % X", r)
	}
	if r := f.rec(m, 501).Raw(img); r[1] != 0x04 || !bytes.Equal(r[2:5], []byte{0x41, 0x45, 0x21}) || !bytes.Equal(r[6:9], []byte{0x81, 0x45, 0x22}) {
		t.Errorf("canale 502: % X", r)
	}
	// un canale C4FM (AMS) e uno AM restano tali; con la banda stretta diventano FM stretta
	for k, fl := range []byte{0x40, 0x10} {
		n := 700 + k
		if err := f.Set(m, img, n, &Chan{Rx: 145375000, Tx: 145375000, Scan: true, Name: "DIGI"}); err != nil {
			t.Fatal(err)
		}
		r := f.rec(m, n)
		raw := r.Raw(img)
		raw[1] |= fl
		raw[14], raw[15] = 12, 34 // DG-ID
		r.SetRaw(img, raw)
		r.F("tone_mode").SetInt(img, 3) // squelch a subtono inverso
		g := f.Get(m, img, n)
		if g == nil || g.Narrow || g.TxTone != "" {
			t.Fatalf("canale %d: %+v", n+1, g)
		}
		g.Name = "NUOVO NOME"
		if err := f.Set(m, img, n, g); err != nil {
			t.Fatal(err)
		}
		if raw := r.Raw(img); raw[1]&0x70 != fl || raw[11]&0x40 != 0 || raw[14] != 12 || raw[15] != 34 || raw[5]>>4 != 3 {
			t.Errorf("canale %d modificato: % X", n+1, raw)
		}
		g.Narrow, g.TxTone = true, "100.0"
		if err := f.Set(m, img, n, g); err != nil {
			t.Fatal(err)
		}
		if raw := r.Raw(img); raw[1]&0x70 != 0x20 || raw[11]&0x40 != 0 || raw[5]>>4 != 1 {
			t.Errorf("canale %d in banda stretta: % X", n+1, raw)
		}
	}
	// canale vuoto: il modello di CHIRP; ordine della copia: 768 pacchetti, nomi nella seconda parte
	if err := f.Set(m, img, 700, nil); err != nil || !bytes.Equal(f.rec(m, 700).Raw(img), ftm300Empty) || f.name(m, 700).Raw(img)[0] != 0xFF {
		t.Errorf("canale cancellato: %v, % X", err, f.rec(m, 700).Raw(img))
	}
	a := ftm300Addrs()
	if len(a) != 768 || a[0] != [2]int{0, 0} || a[1] != [2]int{0x100, 0x100} || a[510] != [2]int{0, 0x10000} || a[766] != [2]int{0xFFFD, 0x80} || a[767] != [2]int{0xFFFE, -1} {
		t.Errorf("ordine della copia: %d pacchetti", len(a))
	}
	if f.name(m, 0).Off != 0x10000 || f.flag(m, 0).Off != 0x4CB0 || f.rec(m, 0).Off != 0x0800 {
		t.Error("posizioni della mappa")
	}
}

// 4.57: Yaesu FTM-150E (stessa copia della FTM-300DR, altri bit nel record)
func TestYaesuFTM150x457(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20", Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0", Power: 2},
		{Rx: 430012500, Tx: 435012500, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL", Narrow: true, Power: 1},
		{Rx: 118100000, Tx: 118100000, Scan: true, Name: "TWR"},
		{Rx: 174000000, Tx: 174000000, TxTone: "D023N", RxTone: "D023N", Scan: true},
		{Rx: 380000000, Tx: 380000000, Scan: true},
	}
	bad := []*Chan{
		{Rx: 145500100, Tx: 145500100, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxOff: true, Scan: true},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I", Scan: true},
	}
	m, img := giro455(t, "ys-ftm150", 100, good, bad)
	f := m.Fam.(ftm300Fam)
	// banda nel primo byte: 0 aeronautica, 1 fino a 174 MHz compresi, 2 fino a 400 MHz, 3 oltre; 0x20 = senza scansione
	for n, w := range map[int]byte{1: 0x81, 101: 0xA1, 201: 0x83, 301: 0x80, 401: 0x81, 501: 0x82} {
		if b := f.rec(m, n).Raw(img)[0]; b != w {
			t.Errorf("canale %d: primo byte %02X (atteso %02X)", n+1, b, w)
		}
	}
	// «PR FREQ» (5) resta quando il canale viene modificato, come in CHIRP; del byte 11
	// resta la frequenza «PR FREQ», i tre bit alti tornano a zero (4.68)
	r := f.rec(m, 1)
	r.F("tone_mode").SetInt(img, 5)
	raw := r.Raw(img)
	raw[11] = 0x4A
	r.SetRaw(img, raw)
	g := f.Get(m, img, 1)
	g.Name = "PR"
	if err := f.Set(m, img, 1, g); err != nil || r.F("tone_mode").Int(img) != 5 || r.Raw(img)[11] != 0x0A {
		t.Errorf("canale 2 modificato: %v, % X", err, r.Raw(img))
	}
	// canale vuoto della FTM-150E
	if err := f.Set(m, img, 1, nil); err != nil || !bytes.Equal(r.Raw(img), ftm150Empty) {
		t.Errorf("canale cancellato: % X", r.Raw(img))
	}
	// sul cavo il byte 0x7F passa a zero; il file letto ha la somma dei 127 byte prima
	e := f.emu(m, img).(*ftm300Emu)
	if e.img[0x7F] != 0 {
		t.Error("radio simulata: somma del file non azzerata")
	}
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(context.Background(), m, "EMU", func(int, int, string) {})
		return err
	})
	if len(got) != ftm300Size || got[0x7F] != ftm350Sum(got[:0x7F]) || got[0x7F] == 0 {
		t.Errorf("somma del file dopo la lettura: %02X", got[0x7F])
	}
	goSession(t, m, e, func() error {
		_, err := f.Upload(context.Background(), m, "EMU", got, func(int, int, string) {})
		return err
	})
	if e.img[0x7F] != 0 || e.writes != 767 {
		t.Errorf("scrittura: byte 0x7F %02X, %d pacchetti", e.img[0x7F], e.writes)
	}
}
