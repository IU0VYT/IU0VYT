// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi - GNU GPL v3 o successiva

package main

import (
	"bytes"
	"testing"
)

// 4.70, firmware Dondji: canali scritti e riletti, nomi UTF-8, potenze sotto
// 1 W conservate, modulazione conservata, record nuovo azzerato, attributi
func TestDondjiChannels470(t *testing.T) {
	m := genByID["qs-uvk5-dondji"]
	f := m.Fam.(dondjiFam)
	img := bytes.Repeat([]byte{0xFF}, dondjiMemSize)
	tail := append([]byte{}, img[dondjiAttrAt+1031*2:]...)
	want := []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 Monte", Scan: true},
		{Rx: 433500000, Tx: 433500000, TxTone: "D754I", RxTone: "D023N", Name: "DCS", Power: 2, Narrow: true, Scan: true},
		{Rx: 118100000, Tx: 118100000, Name: "TWR", Power: 1, Scan: true},
		{Rx: 145500000, Tx: 435500000, RxTone: "123.0", Name: "中继台一二", Scan: true},
		{Rx: 27205000, Tx: 27205000, Name: "CB 20", Scan: true},
		{Rx: 1299990000, Tx: 1299990000, Name: "", Scan: true},
	}
	for k, c := range want {
		i := k * 200
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i, err)
		}
		if g := f.Get(m, img, i); g == nil || *g != *c {
			t.Fatalf("canale %d: scritto %+v, riletto %+v", i, c, g)
		}
	}
	// record nuovo: niente bit lasciati a 1 dalla memoria vuota
	r := f.rec(img, 0)
	if r[12] != 7<<2 || r[13] != 0 || r[14] != 0 || r[15] != 0 {
		t.Errorf("record nuovo non pulito: % X", r)
	}
	// banda aerea: AM; gli altri FM
	if f.rec(img, 400)[11]>>4 != 1 || f.rec(img, 0)[11]>>4 != 0 {
		t.Error("modulazione dei canali nuovi")
	}
	// attributi: banda dalla frequenza, compander 0, lista di scansione 1
	for k, b := range []byte{2, 5, 1, 2, 0, 6} {
		if a := f.attr(img, k*200); a[0] != b || a[1] != 1 {
			t.Errorf("attributi del canale %d: % X (banda attesa %d)", k*200, a, b)
		}
	}
	// scostamento: direzione e valore in decine di Hz
	if r := f.rec(img, 600); r[11]&0x0F != 1 || r[4] != 0x40 || r[5] != 0x81 || r[6] != 0xBA || r[7] != 0x01 {
		t.Errorf("scostamento del canale 600: % X", r)
	}
	// nome: 15 byte UTF-8 al massimo, tagliato a caratteri interi
	long := &Chan{Rx: 145000000, Tx: 145000000, Name: "中继台一二三", Scan: true}
	if err := f.Set(m, img, 10, long); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, img, 10); g.Name != "中继台一二" || f.name(img, 10)[15] != 0 {
		t.Errorf("nome lungo: %q, byte % X", g.Name, f.name(img, 10))
	}
	// la radio ha messo USB, LOW 2, compander e lista 5: restano se la frequenza non cambia
	r = f.rec(img, 200)
	r[11] = 2<<4 | r[11]&0x0F
	r[12] = r[12]&^0x1C | 2<<2 | 0x40
	r[14] = 5
	at := f.attr(img, 200)
	at[0], at[1] = at[0]|2<<3, 5
	c := f.Get(m, img, 200)
	if c.Power != 2 {
		t.Fatalf("LOW 2 non è «Bassa»: %d", c.Power)
	}
	c.Name = "NUOVO"
	if err := f.Set(m, img, 200, c); err != nil {
		t.Fatal(err)
	}
	if r[11]>>4 != 2 || r[12]>>2&7 != 2 || r[12]&0x40 == 0 || r[14] != 5 || at[0] != 5|2<<3 || at[1] != 5 {
		t.Errorf("dati della radio non conservati: % X, attributi % X", r, at)
	}
	// frequenza cambiata: modulazione FM, potenza scelta
	c.Rx, c.Tx, c.Power = 446006250, 446006250, 0
	if err := f.Set(m, img, 200, c); err != nil {
		t.Fatal(err)
	}
	if r[11]>>4 != 0 || r[12]>>2&7 != 7 {
		t.Errorf("canale cambiato: % X", r)
	}
	// record con i toni mai inizializzati: nessun tono
	r[10] = 0x41
	if g := f.Get(m, img, 200); g.TxTone != "" || g.RxTone != "" {
		t.Errorf("toni di un record non inizializzato: %q %q", g.TxTone, g.RxTone)
	}
	// cancellazione
	if err := f.Set(m, img, 0, nil); err != nil || f.Get(m, img, 0) != nil {
		t.Error("canale non cancellato")
	}
	if !bytes.Equal(f.Rec(m, img, 0), bytes.Repeat([]byte{0xFF}, 34)) {
		t.Error("canale cancellato non a FF")
	}
	// rifiuti, senza tracce
	before := append([]byte{}, img...)
	for _, bad := range []*Chan{
		{Rx: 145000005, Tx: 145000005},
		{Rx: 17000000, Tx: 17000000},
		{Rx: 145000000, Tx: 1400000000},
		{Rx: 145000000, Tx: 145000000, TxTone: "100.1"},
		{Rx: 145000000, Tx: 145000000, TxOff: true},
		{Rx: 145000000, Tx: 145000000, Name: "A\x00B"},
	} {
		if err := f.Set(m, img, 3, bad); err == nil {
			t.Errorf("canale non valido accettato: %+v", bad)
		}
	}
	if !bytes.Equal(before, img) {
		t.Error("un canale rifiutato ha lasciato tracce")
	}
	// spostamento con i byte grezzi
	f.PutRec(m, img, 700, f.Rec(m, img, 600))
	if a, b := f.Get(m, img, 600), f.Get(m, img, 700); a == nil || b == nil || *a != *b {
		t.Errorf("canale spostato diverso: %+v / %+v", a, b)
	}
	if !bytes.Equal(tail, img[dondjiAttrAt+1031*2:]) {
		t.Error("toccati i byte oltre gli attributi (impostazioni, taratura)")
	}
	if !dondjiApprove("Dondji v1.2") || !dondjiApprove("BD1AHN 0.9") || dondjiApprove("F4HWN v5.3.1") || dondjiApprove("") {
		t.Error("versioni del firmware ammesse")
	}
}
