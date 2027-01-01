// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: Ailunce HD1. Vettori scritti a mano dalla scheda dei fatti e dialogo
// completo con la radio simulata.

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
)

func hd1WithEmu(t *testing.T, e *hd1Emu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		if baud != 120000 {
			t.Errorf("velocità %d", baud)
		}
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

func hd1Read(t *testing.T, e *hd1Emu) []byte {
	t.Helper()
	m := genByID["rt-hd1"]
	img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// dimensioni e posizioni calcolate a mano dalla scheda
func TestHd1Mappa4103(t *testing.T) {
	// 16 + 16 + 180h + 300h + 1980h + A00h + 40h + 8 + (24Ch + 0Bh + 50h) × 1024
	if n := hd1ImgSize(); n != 705640 {
		t.Fatalf("immagine di %d byte, attesi 705640", n)
	}
	for addr, want := range map[int]int{0x0000: 32, 0x017F: 32 + 0x17F, 0x0180: -1, 0x2000: 416, 0x2177: 416 + 0x177, 0x2950: 1184 + 0x50,
		0x4280: -1, 0x5000: 7712, 0x59FF: 7712 + 0x9FF, 0x5A00: -1, 0xE000: 10272, 0xE800: 10336, 0xE808: -1, 0x6000: -1} {
		if got := hd1Small(addr); got != want {
			t.Errorf("spazio piccolo %04X: posizione %d, attesa %d", addr, got, want)
		}
	}
	for page, want := range map[int]int{0x1B84: 10344, 0x1BCC: 10344 + 72*1024, 0x1DCF: 10344 + 587*1024, 0x1DD0: -1, 0x1DF8: 10344 + 588*1024,
		0x1E02: 10344 + 598*1024, 0x1E03: -1, 0x21D8: 10344 + 599*1024, 0x2200: 10344 + 639*1024, 0x2227: 10344 + 678*1024, 0x2228: -1, 0x1B83: -1} {
		if got := hd1Bulk(page); got != want {
			t.Errorf("pagina %04X: posizione %d, attesa %d", page, got, want)
		}
	}
	// i 3000 canali stanno tutti nella prima area dello spazio grande
	if end := hd1Bulk(hd1ChPage) + hd1NCh*hd1Rec; end > hd1Bulk(0x1DCF)+1024 {
		t.Errorf("i canali finiscono a %d, oltre la prima area", end)
	}
	// e le 250 zone nell'ultima
	if end := hd1Bulk(hd1ZonePage) + hd1NZones*hd1ZoneRec; end > hd1ImgSize() {
		t.Errorf("le zone finiscono a %d, oltre l'immagine", end)
	}
}

// valori di b4 riportati dalla fonte, agli estremi e nei punti di passaggio
func TestHd1Avanzamento4103(t *testing.T) {
	if len(hd1Steps) != 100 {
		t.Fatalf("valori %d, attesi 100", len(hd1Steps))
	}
	n := 0
	for _, c := range hd1Steps {
		n += int(c - '0')
	}
	if n != 251 {
		t.Fatalf("trame %d, attese 251", n)
	}
	for frame, want := range map[int]byte{0: 0x00, 1: 0x01, 2: 0x02, 3: 0x02, 4: 0x03, 5: 0x03, 6: 0x04, 15: 0x09, 16: 0x0A,
		77: 0x2F, 78: 0x30, 82: 0x30, 83: 0x31, 85: 0x31, 86: 0x32, 247: 0x62, 248: 0x63, 250: 0x63, 251: 0x63, 400: 0x63} {
		if got := hd1Progress(frame); got != want {
			t.Errorf("trama %d: b4 %02X, atteso %02X", frame, got, want)
		}
	}
}

func TestHd1Vettori4103(t *testing.T) {
	m := genByID["rt-hd1"]
	e := newHd1Emu()
	img := e.image()
	if !m.Fam.Match(m, img) || m.Fam.Match(m, img[1:]) {
		t.Fatal("riconoscimento dell'immagine")
	}
	want := map[int]Chan{
		0:    {Name: "PONTE VHF", Rx: 145600000, Tx: 145000000, RxTone: "88.5", TxTone: "88.5", Power: 0, Narrow: true, Scan: true, Banks: "1"},
		1:    {Name: "DIRETTA", Rx: 145500000, Tx: 145500000, Power: 2, Narrow: false},
		2:    {Name: "DMR UHF", Rx: 430100000, Tx: 435100000, Power: 1, Narrow: true, Scan: true, Dig: true, Banks: "1,2", CC: "7", Slot: 2, Contact: "92", RxGroups: "91"},
		9:    {Name: "DCS", Rx: 433500000, Tx: 433500000, RxTone: "D023N", TxTone: "D754I", Power: 0, Narrow: true, Scan: true, Banks: "1"},
		2999: {Name: "ULTIMO CANALE!", Rx: 446006250, Tx: 446006250, TxTone: "100.0", Power: 2, Narrow: true, Scan: true, Banks: "2"},
	}
	n := 0
	for i := 0; i < m.Slots; i++ {
		c := m.Fam.Get(m, img, i)
		w, ok := want[i]
		if !ok {
			if c != nil {
				t.Fatalf("canale %d: non doveva esserci", i+1)
			}
			continue
		}
		n++
		if c == nil || *c != w {
			t.Fatalf("canale %d: letto %+v, atteso %+v", i+1, c, w)
		}
	}
	if n != len(want) {
		t.Fatalf("canali %d", n)
	}

	// canale nuovo analogico: ogni byte controllato a mano
	work := append([]byte{}, img...)
	if err := m.Fam.Set(m, work, 4, &Chan{Name: "R0 Roma", Rx: 145600000, Tx: 145000000, RxTone: "D023I", TxTone: "88.5", Power: 1, Narrow: false, Scan: false}); err != nil {
		t.Fatal(err)
	}
	r := hd1Row(work, 4)
	exp := bytes.Repeat([]byte{0xFF}, 0x84)
	exp = append(exp, "R0 Roma\x00\x00\x00\x00\x00\x00\x00"...)
	exp = append(exp, 0, 0)                                         // 92, 93
	x, _ := hex.DecodeString("00005614" + "00005014" + "00000000" + // frequenze in BCD, contatto
		"00" + "24" + "00" + "05" + // A0; A1: trasmissione sotto la ricezione, potenza media; A2; tempo massimo
		"23C0" + "8508" + // toni: DCS 023 invertito, 88,5 Hz
		"00" + "40" + "10" + "60" + "00000000") // A8; A9 banda larga; AA; AB; AC-AF
	exp = append(exp, x...)
	if !bytes.Equal(r, exp) {
		t.Fatalf("canale nuovo:\n%X\natteso\n%X", r, exp)
	}
	fb, sb := work[hd1Small(0x2000)], work[hd1Small(0x2177)]
	// canali 1, 2, 3 e 5 presenti (bit 0, 1, 2, 4 a zero); in scansione 1 e 3 (il 2 e il 5 no)
	if fb != 0xE8 || sb != 0xFA {
		t.Fatalf("bit dei canali %02X (atteso E8), della scansione %02X (atteso FA)", fb, sb)
	}
	// canale nuovo digitale
	if err := m.Fam.Set(m, work, 5, &Chan{Name: "TG222", Rx: 430100000, Tx: 435100000, Power: 0, Narrow: true, Scan: true, Dig: true, RxTone: "88.5"}); err != nil {
		t.Fatal(err)
	}
	r = hd1Row(work, 5)
	if r[0xA1] != 0x40|0x10|2<<2|1 || r[0xA9] != 0x80 || r[0xAA] != 0x10 || r[0xAB] != 0x60 || !bytes.Equal(r[0xA4:0xA8], []byte{0xFF, 0xFF, 0xFF, 0xFF}) ||
		!bytes.Equal(r[0x94:0xA0], []byte{0, 0, 0x01, 0x43, 0, 0, 0x51, 0x43, 0, 0, 0, 0}) {
		t.Fatalf("canale digitale nuovo: %X", r[0x84:])
	}
	// un canale digitale che c'è già tiene membri, contatto, codice colore, slot e ID
	before := append([]byte{}, hd1Row(work, 2)...)
	c := m.Fam.Get(m, work, 2)
	c.Name, c.Rx, c.Tx, c.Power, c.Scan = "TG 9 LOCALE", 439000000, 431400000, 2, false
	if err := m.Fam.Set(m, work, 2, c); err != nil {
		t.Fatal(err)
	}
	r = hd1Row(work, 2)
	if !bytes.Equal(r[:0x84], before[:0x84]) || !bytes.Equal(r[0x9C:0xA1], before[0x9C:0xA1]) || !bytes.Equal(r[0xA2:], before[0xA2:]) {
		t.Fatalf("canale digitale modificato: sono cambiati byte da conservare\n%X\n%X", before, r)
	}
	// ripetitore (80) e digitale (40) restano; verso dello scostamento ora «sotto» (20); potenza bassa; fuori dalla scansione
	if r[0xA1] != 0x80|0x40|0x20 || hd1Name(r[0x84:0x92]) != "TG 9 LOCALE" {
		t.Fatalf("canale digitale modificato: A1 %02X, nome %q", r[0xA1], hd1Name(r[0x84:0x92]))
	}
	// da analogico a digitale e ritorno: cambia anche il bit 80 di A9
	c = m.Fam.Get(m, work, 0)
	c.Dig = true
	if err := m.Fam.Set(m, work, 0, c); err != nil {
		t.Fatal(err)
	}
	if r = hd1Row(work, 0); r[0xA1]&0x40 == 0 || r[0xA9] != 0x80 || r[0xA4] != 0xFF || r[0xA7] != 0xFF {
		t.Fatalf("analogico → digitale: A1 %02X A9 %02X", r[0xA1], r[0xA9])
	}
	c.Dig, c.Narrow, c.RxTone = false, false, "D754N"
	if err := m.Fam.Set(m, work, 0, c); err != nil {
		t.Fatal(err)
	}
	if r = hd1Row(work, 0); r[0xA1]&0x40 != 0 || r[0xA9] != 0x40 || r[0xA4] != 0x54 || r[0xA5] != 0x87 {
		t.Fatalf("digitale → analogico: A1 %02X A9 %02X toni %X", r[0xA1], r[0xA9], r[0xA4:0xA8])
	}

	// cancellazione: riga a FF, bit rimessi a 1, canale tolto dalle zone (posizioni in fila)
	if err := m.Fam.Set(m, work, 2, nil); err != nil {
		t.Fatal(err)
	}
	if hd1Used(hd1Row(work, 2)) || work[hd1Small(0x2000)]&0x04 == 0 || work[hd1Small(0x2177)]&0x04 == 0 {
		t.Fatal("cancellazione: riga o bit")
	}
	z1, z2 := hd1Zone(work, 0), hd1Zone(work, 1)
	if z1[0] != 2 || !bytes.Equal(z1[1:7], []byte{0, 0, 9, 0, 0xFF, 0xFF}) || hd1Name(z1[0x81:]) != "Zona 1" {
		t.Fatalf("zona 1 dopo la cancellazione: %X", z1[:9])
	}
	if z2[0] != 1 || !bytes.Equal(z2[1:5], []byte{0xB7, 0x0B, 0xFF, 0xFF}) || hd1Name(z2[0x81:]) != "Zona 2" {
		t.Fatalf("zona 2 dopo la cancellazione: %X", z2[:9])
	}
	// le zone non usate restano a FF
	if hd1Used(hd1Zone(work, 2)) || hd1Used(hd1Zone(work, 249)) {
		t.Fatal("zone vuote toccate")
	}
	// cancellare un canale che non c'è non cambia niente
	snap := append([]byte{}, work...)
	if err := m.Fam.Set(m, work, 100, nil); err != nil || !bytes.Equal(snap, work) {
		t.Fatal("cancellazione di un canale vuoto")
	}
	// tutto ciò che non è canali, bit e zone è rimasto com'era
	chA, chB := hd1Bulk(hd1ChPage), hd1Bulk(hd1ChPage)+hd1NCh*hd1Rec
	zA, zB := hd1Bulk(hd1ZonePage), hd1Bulk(hd1ZonePage)+hd1NZones*hd1ZoneRec
	bA, bB := hd1Small(0x2000), hd1Small(0x2000)+750
	for p := range img {
		if img[p] != work[p] && !(p >= chA && p < chB) && !(p >= zA && p < zB) && !(p >= bA && p < bB) {
			t.Fatalf("byte %d cambiato fuori da canali, bit e zone", p)
		}
	}

	// spostamento di un canale con i suoi byte nascosti
	raw := m.Fam.Rec(m, img, 2)
	mv := append([]byte{}, img...)
	m.Fam.PutRec(m, mv, 20, raw)
	if !bytes.Equal(hd1Row(mv, 20), hd1Row(img, 2)) || mv[hd1Small(0x2000)+2]&0x10 != 0 || mv[hd1Small(0x2177)+2]&0x10 != 0 {
		t.Fatal("spostamento: riga o bit")
	}
}

func TestHd1Rifiuti4103(t *testing.T) {
	m := genByID["rt-hd1"]
	img := newHd1Emu().image()
	ok := Chan{Name: "PROVA", Rx: 145500000, Tx: 145500000}
	for what, f := range map[string]func(c *Chan){
		"nome lungo":         func(c *Chan) { c.Name = "QUINDICI CARATT" },
		"nome con accento":   func(c *Chan) { c.Name = "Città" },
		"frequenza a 5 Hz":   func(c *Chan) { c.Rx = 145500005 },
		"frequenza zero":     func(c *Chan) { c.Tx = 0 },
		"frequenza enorme":   func(c *Chan) { c.Rx = 1000000000 },
		"codice DCS con 8":   func(c *Chan) { c.RxTone = "D028N" },
		"tono non leggibile": func(c *Chan) { c.TxTone = "abc" },
	} {
		c := ok
		f(&c)
		work := append([]byte{}, img...)
		if err := m.Fam.Set(m, work, 7, &c); err == nil {
			t.Errorf("%s: accettato", what)
		} else if !bytes.Equal(work, img) {
			t.Errorf("%s: l'immagine è cambiata nonostante l'errore", what)
		}
	}
	if err := m.Fam.Set(m, img, 3000, &ok); err == nil {
		t.Error("posizione 3001 accettata")
	}
	if err := m.Fam.Set(m, img[:100], 0, &ok); err == nil {
		t.Error("immagine corta accettata")
	}
	// toni: andata e ritorno su tutti i valori dell'elenco comune
	for _, s := range []string{"67.0", "88.5", "100.0", "254.1", "D023N", "D754I", "D777N", "D000I"} {
		tn, err := genToneParse(s)
		if err != nil {
			t.Fatal(err)
		}
		v, err := hd1ToneEnc(tn)
		if err != nil || hd1ToneDec(v) != tn.String() {
			t.Errorf("tono %s: %04X, %v, riletto %q", s, v, err, hd1ToneDec(v))
		}
	}
	for v, want := range map[uint16]string{0xFFFF: "", 0x0885: "88.5", 0x2541: "254.1", 0x8023: "D023N", 0xC754: "D754I", 0x9023: "", 0x8089: "", 0x0A00: "", 0x0000: ""} {
		if got := hd1ToneDec(v); got != want {
			t.Errorf("tono %04X: %q, atteso %q", v, got, want)
		}
	}
}

func TestHd1Dialogo4103(t *testing.T) {
	m := genByID["rt-hd1"]
	e := newHd1Emu()
	e.deaf = 4 // appena accesa: sorda alle prime richieste
	defer hd1WithEmu(t, e)()
	img := hd1Read(t, e)
	if !bytes.Equal(img, e.image()) {
		t.Fatal("lettura diversa dalla memoria della radio")
	}
	if got := strings.Join(e.log, ""); got != "RE" {
		t.Fatalf("sessione di lettura: %q", got)
	}
	// una memoria non letta da una radio non si scrive
	blank := m.Fam.(hd1Fam).blankImg(m)
	if err := m.Fam.Set(m, blank, 0, &Chan{Name: "X", Rx: 145500000, Tx: 145500000}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", blank, noProg); err == nil || !strings.Contains(err.Error(), "letta da una radio") {
		t.Fatalf("scheda vuota: %v", err)
	}
	if got := strings.Join(e.log, ""); got != "RE" {
		t.Fatalf("la scheda vuota ha aperto il collegamento: %q", got)
	}

	// modifica, creazione e cancellazione, poi scrittura
	chs := genChans(m, img)
	chs[1].Name = "DIRETTA 2"
	chs[4] = &Chan{Name: "NUOVO", Rx: 433450000, Tx: 433450000, Power: 2, Narrow: true, Scan: true}
	chs[9] = nil
	want, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	outside := func() []byte {
		e.mu.Lock()
		defer e.mu.Unlock()
		b := append([]byte{}, e.small[0x6000:0x6008]...)
		return append(b, e.page(0x1B00)[:10]...)
	}
	keep := outside()
	e.deaf = 2 // dopo il riavvio della lettura
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(e.image(), want) {
		t.Fatal("memoria della radio diversa da quella scritta")
	}
	// la scrittura comincia con una lettura dei dati dell'apparato (finché la radio risponde)
	if got := strings.Join(e.log, ""); got != "RERWE" {
		t.Fatalf("sessioni: %q", got)
	}
	if !bytes.Equal(outside(), keep) {
		t.Fatal("scritte aree fuori da quelle previste")
	}
	// le 251 trame, nell'ordine del programma del costruttore
	if len(e.wrAddr) != 251 || len(e.b4) != 251 {
		t.Fatalf("trame di scrittura: %d", len(e.wrAddr))
	}
	for k, want := range map[int]string{0: "0F:0000", 2: "0F:0100", 3: "0F:2000", 8: "0F:2280", 9: "0F:2900", 59: "0F:4200", 60: "0F:5000",
		79: "0F:5980", 80: "0F:59C0", 81: "31:1B84", 82: "31:1B88", 227: "31:1DCC", 228: "31:21D8", 247: "31:2224", 248: "31:1DF8", 250: "31:1E00"} {
		if e.wrAddr[k] != want {
			t.Errorf("trama %d: %s, attesa %s", k+1, e.wrAddr[k], want)
		}
	}
	for k, want := range map[int]byte{0: 0, 1: 1, 3: 2, 80: 0x30, 81: 0x30, 83: 0x31, 250: 0x63} {
		if e.b4[k] != want {
			t.Errorf("trama %d: b4 %02X, atteso %02X", k+1, e.b4[k], want)
		}
	}
	// come fa il programma del costruttore: 5A00-5A3F e la pagina 1E03 vanno a FF
	e.mu.Lock()
	if !bytes.Equal(e.small[0x5A00:0x5A40], bytes.Repeat([]byte{0xFF}, 0x40)) || !bytes.Equal(e.page(0x1E03)[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Error("5A00-5A3F o pagina 1E03 non a FF dopo la scrittura")
	}
	if len(e.stamp) != 12 || int(e.stamp[0])|int(e.stamp[1])<<8 < 2026 {
		t.Errorf("trama dell'ora: % X", e.stamp)
	}
	e.mu.Unlock()
	// rilettura: i canali sono quelli voluti
	back := hd1Read(t, e)
	got := genChans(m, back)
	for i := range chs {
		if chs[i] != nil && got[i] != nil {
			chs[i].Raw, got[i].Raw = "", ""
		}
		if (chs[i] == nil) != (got[i] == nil) || chs[i] != nil && *chs[i] != *got[i] {
			t.Fatalf("canale %d: voluto %+v, riletto %+v", i+1, chs[i], got[i])
		}
	}
}

func TestHd1Guasti4103(t *testing.T) {
	m := genByID["rt-hd1"]
	// radio di un altro modello
	e := newHd1Emu()
	copy(e.small[0xE800:], "IHD9999")
	restore := hd1WithEmu(t, e)
	if _, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "IHD9999") {
		t.Fatalf("altro modello: %v", err)
	}
	restore()
	// scrittura su una radio di un altro modello: niente scritto
	good := newHd1Emu()
	img := good.image()
	e = newHd1Emu()
	copy(e.small[0xE800:], "IHD9999")
	restore = hd1WithEmu(t, e)
	before := e.image()
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err == nil {
		t.Fatal("scrittura su un altro modello accettata")
	}
	if !bytes.Equal(before, e.image()) || strings.Contains(strings.Join(e.log, ""), "W") {
		t.Fatal("altro modello: la radio è stata scritta")
	}
	restore()
	// la radio non ripete la trama dell'ora: niente scritto
	e = newHd1Emu()
	e.noEcho = true
	restore = hd1WithEmu(t, e)
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err == nil || !strings.Contains(err.Error(), "niente è stato scritto") {
		t.Fatalf("ora non ripetuta: %v", err)
	}
	if strings.Contains(strings.Join(e.log, ""), "W") {
		t.Fatal("ora non ripetuta: la radio è stata scritta")
	}
	restore()
	// una trama non confermata: ci si ferma lì, senza ripetere, e lo si dice
	e = newHd1Emu()
	e.failAt = 100
	restore = hd1WithEmu(t, e)
	old := hd1ToWriteV
	hd1ToWriteV = hd1ToWriteV / 50
	_, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg)
	hd1ToWriteV = old
	if err == nil || !strings.Contains(err.Error(), "trama 100 su 251") || !strings.Contains(err.Error(), "incompleta") {
		t.Fatalf("trama non confermata: %v", err)
	}
	if len(e.wrAddr) != 100 {
		t.Fatalf("trame mandate dopo quella non confermata: %d", len(e.wrAddr))
	}
	restore()
	// un file di un'altra radio
	bad := append([]byte{}, img...)
	copy(bad[hd1Small(0xE800):], "IHD9999")
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", bad, noProg); err == nil {
		t.Fatal("file di un'altra radio accettato")
	}
}

// un ponte e una conversione arrivano nella scheda (i canali si creano)
func TestHd1Ponte4103(t *testing.T) {
	m := genByID["rt-hd1"]
	if _, ok := m.Fam.(interface{ fitBySet() }); ok {
		t.Fatal("la HD1 crea i canali: non deve avere fitBySet")
	}
	img := newHd1Emu().image()
	chs := genChans(m, img)
	chs[50] = &Chan{Name: "R5 Monte", Rx: 145725000, Tx: 145125000, TxTone: "82.5", Narrow: true, Scan: true}
	out, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	if c := m.Fam.Get(m, out, 50); c == nil || c.Rx != 145725000 || c.Tx != 145125000 || c.TxTone != "82.5" || c.Name != "R5 Monte" {
		t.Fatalf("ponte: %+v", c)
	}
}

// ---- HD2

func hd2WithEmu(t *testing.T, e *hd1Emu) func() {
	restore := hd1WithEmu(t, e)
	old := hd2BootWait
	hd2BootWait = 0
	return func() { hd2BootWait = old; restore() }
}

// valori calcolati a mano dalla scheda
func TestHd2Mappa4103(t *testing.T) {
	// 16 + 16 + 180h + 300h + 3280h + 40h + 8 + (24Ch + 0Ch + 50h + 1 + 3) × 1024
	if n := hd2O.size(); n != 714600 {
		t.Fatalf("immagine di %d byte, attesi 714600", n)
	}
	for addr, want := range map[int]int{0x2900: 1184, 0x5B7F: 1184 + 0x327F, 0x5B80: -1, 0xE000: 14112, 0xE800: 14176} {
		if got := hd2O.smallAt(addr); got != want {
			t.Errorf("spazio piccolo %04X: posizione %d, attesa %d", addr, got, want)
		}
	}
	for page, want := range map[int]int{0x1B84: 14184, 0x1E03: 14184 + 599*1024, 0x21D8: 14184 + 600*1024, 0x4000: 14184 + 680*1024, 0x4001: -1,
		0x4280: 14184 + 681*1024, 0x4282: 14184 + 683*1024, 0x4283: -1} {
		if got := hd2O.bulkAt(page); got != want {
			t.Errorf("pagina %04X: posizione %d, attesa %d", page, got, want)
		}
	}
	if end := hd2O.bulkAt(hd1ZonePage) + 256*hd1ZoneRec; end > hd2O.bulkAt(0x4000) {
		t.Errorf("le 256 zone finiscono a %d, oltre la loro area", end)
	}
	// b5 delle letture
	for _, v := range []struct {
		cmd     byte
		addr, n int
		want    byte
	}{{0x0D, 0, 16, 0xEF}, {0x0F, 0xE800, 7, 0x07}, {0x0F, 0x2950, 0x40, 0xC5}, {0x0F, 0x0080, 128, 0xEE}, {0x0F, 0x0000, 128, 0xEF},
		{0x31, 0x1B84, 1024, 0xD0}, {0x31, 0x4000, 1024, 0xAB}, {0x31, 0x2227, 1024, 0xC9}} {
		if got := hd2Tag(v.cmd, v.addr, v.n); got != v.want {
			t.Errorf("b5 di %02X %04X (%d byte): %02X, atteso %02X", v.cmd, v.addr, v.n, got, v.want)
		}
	}
	// 283 trame; b4 agli estremi e nei punti di passaggio
	if n := hd2O.frames(); n != 283 {
		t.Fatalf("trame %d, attese 283", n)
	}
	if n := hd1O.frames(); n != 251 {
		t.Fatalf("trame della HD1 %d, attese 251", n)
	}
	for frame, want := range map[int]byte{0: 0x00, 1: 0x01, 3: 0x01, 4: 0x02, 109: 0x2F, 110: 0x2F, 113: 0x30, 280: 0x54, 281: 0x54, 282: 0x5F, 283: 0x54} {
		if got := hd2O.progress(frame); got != want {
			t.Errorf("trama %d: b4 %02X, atteso %02X", frame, got, want)
		}
	}
}

func TestHd2Dialogo4103(t *testing.T) {
	m := genByID["rt-hd2"]
	e := newHd2Emu()
	defer hd2WithEmu(t, e)()
	img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img, e.image()) {
		t.Fatal("lettura diversa dalla memoria della radio")
	}
	if got := strings.Join(e.log, ""); got != "ERE" {
		t.Fatalf("sessione di lettura: %q", got)
	}
	if genByID["rt-hd1"].Fam.Match(genByID["rt-hd1"], img) || !m.Fam.Match(m, img) {
		t.Fatal("un'immagine della HD2 deve valere solo per la HD2")
	}
	if c := m.Fam.Get(m, img, 2999); c == nil || c.Name != "ULTIMO CAN.!" {
		t.Fatalf("nome di 12 caratteri: %+v", c)
	}
	chs := genChans(m, img)
	if err := m.Fam.Set(m, append([]byte{}, img...), 5, &Chan{Name: "TREDICI CARAT", Rx: 145500000, Tx: 145500000}); err == nil {
		t.Fatal("nome di 13 caratteri accettato")
	}
	chs[0].Name = "DODICI CARAT"
	chs[2] = nil // sta nelle zone 1, 2 e 256
	chs[7] = &Chan{Name: "NUOVO", Rx: 433450000, Tx: 433450000, Power: 2, Narrow: true, Scan: true}
	want, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	r := hd2O.row(want, 0)
	if hd1Name(r[0x84:0x90]) != "DODICI CARAT" || r[0x90] != 0x5A || r[0x91] != 0xA5 {
		t.Fatalf("nome e i due byte della HD2: %X", r[0x84:0x92])
	}
	if z := hd2O.zone(want, 255); z[0] != 0 || z[1] != 0xFF || z[2] != 0xFF || hd1Name(z[0x81:]) != "Zona 256" {
		t.Fatalf("zona 256 dopo la cancellazione: %X", z[:5])
	}
	if z := hd2O.zone(want, 0); z[0] != 2 {
		t.Fatalf("zona 1 dopo la cancellazione: %X", z[:7])
	}
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(e.image(), want) {
		t.Fatal("memoria della radio diversa da quella scritta")
	}
	if got := strings.Join(e.log, ""); got != "EREEWE" {
		t.Fatalf("sessioni: %q", got)
	}
	// 283 trame e, per ultima, quella dei dati dell'apparato
	if len(e.wrAddr) != 284 {
		t.Fatalf("trame di scrittura: %d", len(e.wrAddr))
	}
	for k, w := range map[int]string{0: "0F:0000", 9: "0F:2900", 109: "0F:5B00", 110: "0F:5B40", 111: "31:1B84", 258: "31:21D8", 278: "31:1DF8", 280: "31:1E00",
		281: "31:4000", 282: "31:4280", 283: "0E:0000"} {
		if e.wrAddr[k] != w {
			t.Errorf("trama %d: %s, attesa %s", k+1, e.wrAddr[k], w)
		}
	}
	for k, w := range map[int]byte{0: 0, 1: 1, 4: 2, 281: 0x54, 282: 0x5F, 283: 0x64} {
		if e.b4[k] != w {
			t.Errorf("trama %d: b4 %02X, atteso %02X", k+1, e.b4[k], w)
		}
	}
	e.mu.Lock()
	if !bytes.Equal(e.wrInfo, img[16:32]) {
		t.Errorf("dati dell'apparato scritti: % X", e.wrInfo)
	}
	// come fa il programma del costruttore: 5B80-5BBF e le pagine 4001-4003 e 4283 vanno a FF
	ff := bytes.Repeat([]byte{0xFF}, 64)
	if !bytes.Equal(e.small[0x5B80:0x5BC0], ff) || !bytes.Equal(e.page(0x4001)[:64], ff) || !bytes.Equal(e.page(0x4283)[:64], ff) {
		t.Error("aree oltre quelle lette non a FF dopo la scrittura")
	}
	if string(e.page(0x1E03)[:8]) != "MESSAGGI" || string(e.page(0x4282)[:11]) != "PAGINA 4282" {
		t.Error("pagine della HD2 non conservate")
	}
	e.mu.Unlock()
}

func TestHd2Guasti4103(t *testing.T) {
	m := genByID["rt-hd2"]
	// con la scheda della HD2 una HD1 non risponde all'avvio: niente letto né scritto
	e := newHd1Emu()
	restore := hd2WithEmu(t, e)
	before := e.image()
	if _, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "HD2") {
		t.Fatalf("HD1 con la scheda della HD2: %v", err)
	}
	restore()
	if !bytes.Equal(before, e.image()) {
		t.Fatal("la HD1 è stata toccata")
	}
	// firmware di un'altra radio
	e = newHd2Emu()
	e.fw = "HD-GPS-HD9PA-C7000-V1.0.0.bin"
	restore = hd2WithEmu(t, e)
	if _, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "HD9PA") {
		t.Fatalf("firmware di un'altra radio: %v", err)
	}
	restore()
	// un'immagine della HD1 non si scrive in una HD2
	e = newHd2Emu()
	restore = hd2WithEmu(t, e)
	defer restore()
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", newHd1Emu().image(), noProg); err == nil {
		t.Fatal("immagine della HD1 accettata dalla scheda della HD2")
	}
	if len(e.log) != 0 {
		t.Fatalf("collegamento aperto lo stesso: %v", e.log)
	}
}
