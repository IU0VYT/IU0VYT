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

// 4.97: Radtel RT-S10 e RT-790 (scheda dei fatti del 28/12/2026). I byte attesi sono
// scritti a mano dalla scheda, non ricavati dal driver.
func TestRTS10Canale497(t *testing.T) {
	for _, tc := range []struct {
		id         string
		slots      int
		scan, busy int64
		fresh      []byte
	}{
		{"rtl-rts10", 256, 1 << 10, 1 << 11, []byte{0x02, 0x24, 0x00, 0x00}},
		{"rtl-rt790", 128, 1 << 9, 1 << 10, []byte{0x01, 0x12, 0x00, 0x00}},
	} {
		m := genByID[tc.id]
		if m == nil || !m.NoChirp || m.Slots != tc.slots || m.Baud != 115200 || m.NameMax != 16 {
			t.Fatalf("%s: modello diverso dalla scheda: %+v", tc.id, m)
		}
		if _, ok := m.Fam.(interface{ noIdent() }); !ok {
			t.Fatalf("%s: deve restare fuori da «Identifica»", tc.id)
		}
		f := m.Fam.(rts10Fam)
		img := f.blankImg(m)
		if len(img) != 0x2000 || f.Get(m, img, 0) != nil {
			t.Fatalf("%s: memoria vuota", tc.id)
		}
		// 145,600 / 145,000 MHz, subtono 88,5 in trasmissione, D023 invertito in ricezione, stretto, media, in scansione
		c := &Chan{Rx: 145600000, Tx: 145000000, TxTone: "88.5", RxTone: "D023I", Narrow: true, Power: m.powerSem(1), Scan: true, Name: "PONTE 1"}
		if err := f.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		fl := int64(1) | 4 | tc.scan | int64(tc.fresh[1])<<8&^(tc.scan|tc.busy)
		want := []byte{0x00, 0x00, 0x56, 0x14, 0x00, 0x00, 0x50, 0x14, 0x13, 0xA8, 0x75, 0x03, byte(fl), byte(fl >> 8), 0, 0}
		if !bytes.Equal(img[0x20:0x30], want) {
			t.Fatalf("%s: canale 3 = % X, atteso % X", tc.id, img[0x20:0x30], want)
		}
		if !bytes.Equal(img[0x1020:0x1030], append([]byte("PONTE 1"), bytes.Repeat([]byte{0xFF}, 9)...)) {
			t.Fatalf("%s: nome = % X", tc.id, img[0x1020:0x1030])
		}
		if g := f.Get(m, img, 2); g == nil || *g != *c {
			t.Fatalf("%s: riletto %+v", tc.id, g)
		}
		// canale nuovo senza opzioni: i segni sono quelli del programma del costruttore, tolta la scansione
		if err := f.Set(m, img, 0, &Chan{Rx: 433500000, Tx: 433500000, Power: m.powerSem(2)}); err != nil {
			t.Fatal(err)
		}
		if w := []byte{0x02, tc.fresh[1] &^ byte(tc.scan>>8), 0, 0}; !bytes.Equal(img[12:16], w) || !bytes.Equal(img[8:12], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
			t.Fatalf("%s: canale 1 = % X", tc.id, img[:16])
		}
		// canale esistente: blocco con canale occupato e bit non noti restano
		copy(img[0x40:], []byte{0x00, 0x50, 0x62, 0x44, 0x00, 0x50, 0x62, 0x44, 0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0xF0 | byte(tc.busy>>8), 0x34, 0x12})
		g := f.Get(m, img, 4)
		if g == nil || g.Rx != 446250000 || g.Scan || g.Narrow || g.Power != m.powerSem(0) {
			t.Fatalf("%s: canale 5 letto %+v", tc.id, g)
		}
		g.Scan, g.Power = true, m.powerSem(2)
		if err := f.Set(m, img, 4, g); err != nil || !bytes.Equal(img[0x4C:0x50], []byte{0x02, 0xF0 | byte((tc.busy|tc.scan)>>8), 0x34, 0x12}) {
			t.Fatalf("%s: segni del canale 5 = % X (%v)", tc.id, img[0x4C:0x50], err)
		}
		if err := f.Set(m, img, 5, &Chan{Rx: 145000000, Tx: 145000000, TxTone: "100.1"}); err == nil {
			t.Fatalf("%s: subtono inesistente accettato", tc.id)
		}
		if err := f.Set(m, img, 5, &Chan{Rx: 145000000, Tx: 145000000, TxOff: true}); err == nil {
			t.Fatalf("%s: canale di sola ricezione accettato", tc.id)
		}
		if err := f.Set(m, img, 2, nil); err != nil || f.Get(m, img, 2) != nil || img[0x1020] != 0xFF {
			t.Fatalf("%s: canale non cancellato", tc.id)
		}
	}
}

// lettura e scrittura via cavo con la radio simulata: solo canali e nomi, il resto della
// memoria della radio non cambia
func TestRTS10Cavo497(t *testing.T) {
	for _, id := range []string{"rtl-rts10", "rtl-rt790"} {
		m := genByID[id]
		f := m.Fam.(rts10Fam)
		radio := bytes.Repeat([]byte{0xFF}, 0x2C00)
		for i := range radio[0x2000:] {
			radio[0x2000+i] = byte(i * 7)
		}
		if m.Slots == 128 { // RT-790: VFO e impostazioni stanno fra canali e nomi
			for i := 0x800; i < 0x1000; i++ {
				radio[i] = byte(i * 3)
			}
			for i := 0x1800; i < 0x2000; i++ {
				radio[i] = byte(i * 5)
			}
		}
		base := f.blankImg(m)
		last := m.Slots - 1
		if err := f.Set(m, base, 0, &Chan{Rx: 145500000, Tx: 145500000, Name: "PRIMO", Scan: true}); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, base, last, &Chan{Rx: 438000000, Tx: 430400000, TxTone: "D754N", Name: "ULTIMO CANALE 16"}); err != nil {
			t.Fatal(err)
		}
		n := m.Slots * 16
		copy(radio, base[:n])
		copy(radio[0x1000:], base[0x1000:0x1000+n])
		e := f.emu(m, radio).(*rts10Emu)
		copy(e.img, radio)
		stop := withEmu(t, e.serve)
		got, _, err := f.Download(context.Background(), m, "COM1", func(int, int, string) {})
		if err != nil {
			stop()
			t.Fatalf("%s: lettura: %v", id, err)
		}
		if !bytes.Equal(got[:n], radio[:n]) || !bytes.Equal(got[0x1000:0x1000+n], radio[0x1000:0x1000+n]) {
			t.Fatalf("%s: canali o nomi letti diversi", id)
		}
		if c := f.Get(m, got, last); c == nil || c.Name != "ULTIMO CANALE 16" || c.TxTone != "D754N" || c.Tx != 430400000 {
			t.Fatalf("%s: ultimo canale %+v", id, c)
		}
		if err := f.Set(m, got, 1, &Chan{Rx: 144800000, Tx: 144800000, Name: "APRS", Narrow: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(context.Background(), m, "COM1", got, func(int, int, string) {}); err != nil {
			stop()
			t.Fatalf("%s: scrittura: %v", id, err)
		}
		stop()
		e.mu.Lock()
		after, wrote := append([]byte{}, e.img...), e.wrote
		e.mu.Unlock()
		if wrote != 2*m.Slots {
			t.Fatalf("%s: %d pezzi scritti invece di %d", id, wrote, 2*m.Slots)
		}
		if !bytes.Equal(after[:n], got[:n]) || !bytes.Equal(after[0x1000:0x1000+n], got[0x1000:0x1000+n]) {
			t.Fatalf("%s: la radio non contiene ciò che è stato scritto", id)
		}
		if !bytes.Equal(after[n:0x1000], radio[n:0x1000]) || !bytes.Equal(after[0x1000+n:], radio[0x1000+n:]) {
			t.Fatalf("%s: toccata una zona fuori da canali e nomi", id)
		}
		if c := f.Get(m, after, 1); c == nil || c.Name != "APRS" || !c.Narrow {
			t.Fatalf("%s: canale 2 nella radio %+v", id, c)
		}
	}
}
