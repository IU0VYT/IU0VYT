// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: Retevis RA619. Vettori scritti a mano dalla scheda dei fatti (frequenze in
// BCD a rovescio in decine di Hz, toni con 80 / C0 nel secondo byte) e dialogo
// completo con la radio simulata.

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
)

func ra619WithEmu(t *testing.T, e *ra619Emu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		if baud != 9600 {
			t.Errorf("velocità %d", baud)
		}
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

func TestRa619Vettori4103(t *testing.T) {
	m := genByID["rt-ra619"]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	f := m.Fam.(ra619Fam)
	for _, v := range []struct {
		rx, tx int64
		rt, tt string
		hex    string // i primi 12 byte della riga
	}{
		{446006250, 446006250, "", "", "2506604425066044ffffffff"},
		{446018750, 446018750, "88.5", "88.5", "7518604475186044" + "85088508"},
		{446093750, 446093750, "D023N", "D754I", "7593604475936044" + "238054c7"},
		{446193750, 446193750, "254.1", "D411N", "7593614475936144" + "41251184"},
		{446100000, 446050000, "67.0", "", "0000614400506044" + "7006ffff"},
	} {
		img := f.blankImg(m)
		img[ra619MarkAt] = 1
		r := ra619Row(img, 3)
		// la riga come sarebbe nella radio: un canale qualsiasi con le sue opzioni
		copy(r, []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x11, 0x08, 0x12, 0xC1, 0xE8, 0x77, 0x5A, 0xFF})
		if err := f.Set(m, img, 3, &Chan{Rx: v.rx, Tx: v.tx, RxTone: v.rt, TxTone: v.tt, Narrow: true, Scan: true}); err != nil {
			t.Fatalf("%+v: %v", v, err)
		}
		if got := hex.EncodeToString(r[:12]); got != v.hex {
			t.Fatalf("%d %s %s: riga %s, attesa %s", v.rx, v.rt, v.tt, got, v.hex)
		}
		if !bytes.Equal(r[12:], []byte{0xE8, 0x77, 0x5A, 0xFF}) {
			t.Fatalf("opzioni del canale cambiate: % X", r[12:])
		}
		c := f.Get(m, img, 3)
		if c == nil || c.Rx != v.rx || c.Tx != v.tx || c.RxTone != v.rt || c.TxTone != v.tt || c.TxOff || !c.Narrow || !c.Scan {
			t.Fatalf("riletto %+v, atteso %+v", c, v)
		}
		// le altre righe restano vuote
		for i := 0; i < ra619Slots; i++ {
			if i != 3 && f.Get(m, img, i) != nil {
				t.Fatalf("canale %d comparso", i+1)
			}
		}
	}
	// decodifica: tono spento con il solo secondo byte a FF; byte che non sono cifre
	if tn, ok := ra619ToneDec([]byte{0x12, 0xFF}); !ok || tn.Mode != "" {
		t.Fatalf("tono spento: %+v %v", tn, ok)
	}
	if _, ok := ra619ToneDec([]byte{0x1A, 0x08}); ok {
		t.Fatal("tono con cifre non valide accettato")
	}
	if _, ok := ra619ToneDec([]byte{0x23, 0x40}); ok {
		t.Fatal("tono con i due bit alti a 01 accettato")
	}
	if _, ok := ra619FreqDec([]byte{0x25, 0x06, 0x6A, 0x44}); ok {
		t.Fatal("frequenza con cifre non valide accettata")
	}
	if _, ok := ra619FreqDec([]byte{0, 0, 0, 0}); ok {
		t.Fatal("frequenza zero accettata")
	}
	// un tono che resta uguale non riscrive i byte (anche se nella radio era scritto in modo insolito)
	img := f.blankImg(m)
	r := ra619Row(img, 0)
	copy(r, []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x5A, 0xFF, 0x27, 0x80, 0xE8, 0x01, 0x02, 0x03})
	c := f.Get(m, img, 0)
	if c == nil || c.RxTone != "" || c.TxTone != "D027N" {
		t.Fatalf("canale con tono fuori elenco: %+v", c)
	}
	c.Rx, c.Tx = 446031250, 446031250
	if err := f.Set(m, img, 0, c); err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(r) != "25316044253160445aff2780e8010203" {
		t.Fatalf("riga %x", r)
	}
	// ciò che non si può fare
	blank := f.blankImg(m)
	if err := f.Set(m, blank, 0, &Chan{Rx: 446006250, Tx: 446006250}); err == nil || !strings.Contains(err.Error(), "vuoto") {
		t.Fatalf("canale creato su una riga vuota: %v", err)
	}
	if err := f.Set(m, blank, 0, nil); err != nil {
		t.Fatalf("cancellare una riga già vuota: %v", err)
	}
	if err := f.Set(m, img, 0, nil); err == nil || !strings.Contains(err.Error(), "cancellare") {
		t.Fatalf("canale cancellato: %v", err)
	}
	if err := f.Set(m, img, 0, &Chan{Rx: 446031250, Tx: 446031250, TxOff: true}); err == nil {
		t.Fatal("trasmissione disabilitata")
	}
	if err := f.Set(m, img, 0, &Chan{Rx: 446031255, Tx: 446031255}); err == nil {
		t.Fatal("frequenza non rappresentabile accettata")
	}
	if hex.EncodeToString(r) != "25316044253160445aff2780e8010203" {
		t.Fatalf("riga cambiata da una richiesta rifiutata: %x", r)
	}
	if f.Locked(m, 0, nil, &Chan{Rx: 446006250}) == nil || f.Locked(m, 0, c, nil) == nil || f.Locked(m, 0, c, c) != nil || f.Locked(m, 0, nil, nil) != nil {
		t.Fatal("regole delle posizioni")
	}
}

func TestRa619Cavo4103(t *testing.T) {
	m := genByID["rt-ra619"]
	f := m.Fam.(ra619Fam)
	ctx := context.Background()
	for _, echo := range []bool{false, true} {
		e := newRa619Emu(nil)
		e.echo = echo
		before := append([]byte{}, e.mem...)
		done := ra619WithEmu(t, e)
		got, _, err := f.Download(ctx, m, "COM7", noProg)
		if err != nil {
			t.Fatalf("eco %v: %v", echo, err)
		}
		if !bytes.Equal(got, e.image()) || got[ra619MarkAt] != 1 || !bytes.Equal(got[:8], e.id) {
			t.Fatalf("eco %v: lettura diversa dalla memoria della radio", echo)
		}
		// lette: la riga della parola d'ordine e poi le 16 dei canali, nient'altro
		if len(e.reads) != 17 || e.reads[0] != ra619PwdRow || e.reads[1] != 0 || e.reads[16] != 0xF0 || len(e.wrote) != 0 {
			t.Fatalf("eco %v: righe lette % X, scritte % X", echo, e.reads, e.wrote)
		}
		for i := 0; i < ra619Slots; i++ {
			if c := f.Get(m, got, i); c == nil || c.Rx != t18PMR[i] || c.Tx != t18PMR[i] || c.RxTone != "" || c.TxTone != "" {
				t.Fatalf("canale %d: %+v", i+1, c)
			}
		}
		// due canali cambiati: si scrivono solo le loro due righe, con le opzioni della radio
		want := append([]byte{}, got...)
		if err := f.Set(m, want, 1, &Chan{Rx: t18PMR[1], Tx: t18PMR[1], RxTone: "88.5", TxTone: "88.5", Scan: true}); err != nil {
			t.Fatal(err)
		}
		// il canale 10 esce anche dalla scansione (bit 08 del byte 12)
		if err := f.Set(m, want, 9, &Chan{Rx: t18PMR[0], Tx: t18PMR[0], RxTone: "D023N", TxTone: "D023I", Scan: false}); err != nil {
			t.Fatal(err)
		}
		if ra619Row(want, 9)[12] != 0xE0 {
			t.Fatalf("byte 12 del canale 10 nel file: %02X", ra619Row(want, 9)[12])
		}
		// nel frattempo sulla radio le opzioni del canale 10 sono cambiate (byte 13 e bit 01 del byte 12):
		// devono restare quelle della radio, tranne il bit della scansione
		e.mem[16*9+13] = 0x99
		e.mem[16*9+12] = 0xE9
		e.reads = nil
		if _, err := f.Upload(ctx, m, "COM7", want, noProg); err != nil {
			t.Fatalf("eco %v: %v", echo, err)
		}
		if len(e.wrote) != 2 || e.wrote[0] != 0x10 || e.wrote[1] != 0x90 || len(e.reads) != 17 {
			t.Fatalf("eco %v: righe scritte % X, lette %d", echo, e.wrote, len(e.reads))
		}
		after := e.image()
		for i := 0; i < ra619Slots; i++ {
			a, w := ra619Row(after, i), ra619Row(want, i)
			if !bytes.Equal(a[:12], w[:12]) {
				t.Fatalf("canale %d: nella radio % X, nel file % X", i+1, a[:12], w[:12])
			}
		}
		if e.mem[16*9+13] != 0x99 || e.mem[16*9+12] != 0xE1 || e.mem[16+12] != 0xE8 {
			t.Fatalf("opzioni del canale 10 nella radio: % X", e.mem[16*9+12:16*10])
		}
		// fuori dai canali la memoria della radio non è cambiata
		if !bytes.Equal(e.mem[0x100:], before[0x100:]) {
			t.Fatal("memoria della radio cambiata fuori dai canali")
		}
		// niente da scrivere: nessuna riga scritta
		e.wrote = nil
		if _, err := f.Upload(ctx, m, "COM7", e.image(), noProg); err != nil || len(e.wrote) != 0 {
			t.Fatalf("file uguale alla radio: %v, righe scritte % X", err, e.wrote)
		}
		done()
	}
	// casi in cui non si scrive niente
	e := newRa619Emu(nil)
	done := ra619WithEmu(t, e)
	defer done()
	got, _, err := f.Download(ctx, m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	mod := func(fn func(img []byte)) []byte {
		img := append([]byte{}, got...)
		_ = f.Set(m, img, 0, &Chan{Rx: t18PMR[3], Tx: t18PMR[3]})
		fn(img)
		return img
	}
	for name, c := range map[string]struct {
		img  []byte
		word string
	}{
		"scheda nuova":      {f.blankImg(m), "non è stata letta"},
		"altra radio":       {mod(func(img []byte) { img[2] ^= 0x01 }), "identificazione diversa"},
		"riga vuota":        {mod(func(img []byte) { copy(ra619Row(img, 4), bytes.Repeat([]byte{0xFF}, 16)) }), "non si cancellano"},
		"immagine corta":    {got[:ra619Size-1], "incompleta"},
		"canale non valido": {mod(func(img []byte) { ra619Row(img, 7)[2] = 0x6A }), "non si cancellano"},
	} {
		e.wrote = nil
		if _, err := f.Upload(ctx, m, "COM7", c.img, noProg); err == nil || !strings.Contains(err.Error(), c.word) || len(e.wrote) != 0 {
			t.Fatalf("%s: %v, righe scritte % X", name, err, e.wrote)
		}
	}
	// canale vuoto nella radio e pieno nel file
	e.wrote = nil
	copy(e.mem[16*5:], bytes.Repeat([]byte{0xFF}, 16))
	if _, err := f.Upload(ctx, m, "COM7", mod(func([]byte) {}), noProg); err == nil || !strings.Contains(err.Error(), "vuoto nella radio") || len(e.wrote) != 0 {
		t.Fatalf("canale vuoto nella radio: %v, righe scritte % X", err, e.wrote)
	}
	// la radio rifiuta la scrittura
	e2 := newRa619Emu(nil)
	e2.nak = true
	d2 := ra619WithEmu(t, e2)
	if _, err := f.Upload(ctx, m, "COM7", mod(func([]byte) {}), noProg); err == nil || !strings.Contains(err.Error(), "non ha accettato") {
		t.Fatalf("scrittura rifiutata: %v", err)
	}
	d2()
	// risposta sbagliata al saluto e radio muta
	for word, set := range map[string]func(*ra619Emu){"non riconosciuta": func(x *ra619Emu) { x.ack = 0x15 }, "non risponde": func(x *ra619Emu) { x.mute = true }} {
		e3 := newRa619Emu(nil)
		set(e3)
		d3 := ra619WithEmu(t, e3)
		if _, _, err := f.Download(ctx, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), word) {
			t.Fatalf("%s: %v", word, err)
		}
		d3()
	}
}

// la sola scansione: cambia un bit del byte 12 e si scrive solo quella riga
func TestRa619Scansione4103(t *testing.T) {
	m := genByID["rt-ra619"]
	f := m.Fam.(ra619Fam)
	e := newRa619Emu(nil)
	defer ra619WithEmu(t, e)()
	ctx := context.Background()
	img, _, err := f.Download(ctx, m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	c := f.Get(m, img, 2)
	if c == nil || !c.Scan || !c.Narrow {
		t.Fatalf("%+v", c)
	}
	before := append([]byte{}, ra619Row(img, 2)...)
	c.Scan = false
	if err := f.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	after := ra619Row(img, 2)
	if after[12] != before[12]&^0x08 || !bytes.Equal(after[:12], before[:12]) || !bytes.Equal(after[13:], before[13:]) {
		t.Fatalf("riga % X, prima % X", after, before)
	}
	if _, err := f.Upload(ctx, m, "COM7", img, noProg); err != nil {
		t.Fatal(err)
	}
	if len(e.wrote) != 1 || e.wrote[0] != 0x20 || e.mem[0x20+12] != 0xE0 || !bytes.Equal(e.mem[0x20+13:0x30], before[13:]) {
		t.Fatalf("righe scritte % X, byte 12 %02X", e.wrote, e.mem[0x20+12])
	}
	if g := f.Get(m, e.image(), 2); g == nil || g.Scan {
		t.Fatalf("%+v", g)
	}
	// una riga con la banda larga (bit 10) si legge come larga
	e.mem[12] |= 0x10
	if g := f.Get(m, e.image(), 0); g == nil || g.Narrow {
		t.Fatalf("%+v", g)
	}
}
