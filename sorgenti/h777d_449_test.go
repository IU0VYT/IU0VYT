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
	"time"
)

// TestH777D449: lettura dei 40 blocchi del programma, canali e nomi, scrittura
// prudente (canali e nomi soltanto)
func TestH777D449(t *testing.T) {
	for _, id := range []string{"rt-h777d-frs", "rt-h777d-pmr"} {
		m := genByID[id]
		f := m.Fam.(h777dFam)
		// memoria della radio: tutto pieno di byte riconoscibili, poi due canali come
		// nel file distribuito con il programma (canale e nome «ABCDEF» nella stessa riga)
		radio := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		for a := 0x0100; a < 0x1800; a++ {
			radio[8+a] = byte(a*7 + a>>8)
		}
		for a := h777dNameAt; a < h777dNameAt+0x110; a++ {
			radio[8+a] = 0xFF
		}
		copy(radio[8+0x10:], []byte{0x00, 0x25, 0x21, 0x45, 0x00, 0x25, 0x21, 0x45, 0x5B, 0x02, 0x5B, 0x02, 0x01, 0x00, 0x01, 0x45})
		copy(radio[8+0x1010:], "ABCDEF")
		copy(radio[8+0x101C:], []byte{1, 2, 3, 4}) // gli ultimi 4 byte della riga del nome non sono del programma
		e := f.emu(m, radio).(*bf480Emu)
		var img []byte
		t0 := time.Now()
		emuRun(e, func() {
			var err error
			if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
				t.Fatal(err)
			}
		})
		// attese del programma: 3 nel saluto (170 ms), 300 ms, 40 blocchi da 210 ms
		if d := time.Since(t0); d < 9*time.Second {
			t.Errorf("%s: lettura in %v: attese più corte di quelle del programma", id, d)
		}
		if n := len(e.log); n != 40 || e.log[0] != "S0000" || e.log[3] != "S00C0" || e.log[4] != "S0800" || e.log[39] != "S10C0" {
			t.Fatalf("%s: blocchi letti %d: %v", id, n, e.log)
		}
		if !bytes.Equal(img[8+0x0800:8+0x1100], radio[8+0x0800:8+0x1100]) || !bytes.Equal(img[8:8+0x100], radio[8:8+0x100]) {
			t.Fatal("blocchi letti diversi dalla radio")
		}
		if img[8+0x0400] != 0xFF || img[8+0x1100] != 0xFF {
			t.Error("byte non letti dalla radio presenti nell'immagine")
		}
		c := f.Get(m, img, 1)
		if c == nil || c.Rx != 452125000 || c.Tx != 452125000 || c.Name != "ABCDEF" || c.RxTone != "60.3" || c.Power != 2 {
			t.Fatalf("%s: canale 2 letto male: %+v", id, c)
		}
		if f.Get(m, img, 0) != nil {
			t.Error("canale 1 vuoto letto come pieno")
		}
		// modifica: nome nuovo sul canale 2 (gli ultimi 4 byte della riga restano), canale nuovo al 5, il 2 resta
		c.Name = "Ponte con nome lungo"
		if err := f.Set(m, img, 1, c); err != nil {
			t.Fatal(err)
		}
		if got := f.Get(m, img, 1); got.Name != "Ponte con no" {
			t.Errorf("nome riletto %q", got.Name)
		}
		if !bytes.Equal(f.nameRow(img, 1)[12:], []byte{1, 2, 3, 4}) || img[8+0x10+15] != 0x45 {
			t.Errorf("riga del nome % X, byte 15 del canale %02X", f.nameRow(img, 1), img[8+0x10+15])
		}
		nw := &Chan{Rx: 446006250, Tx: 446006250, TxTone: "88.5", RxTone: "D023N", Name: "PMR 1", Scan: true}
		if err := f.Set(m, img, 4, nw); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, img, 4); g == nil || *g != *nw {
			t.Fatalf("canale nuovo riletto diverso: %+v", g)
		}
		if img[8+0x40+15]&0x40 == 0 {
			t.Error("canale nuovo non a banda larga")
		}
		if err := f.Set(m, img, 4, &Chan{Rx: 446006250, Tx: 446006250, Name: "Ünì"}); err != nil || f.Get(m, img, 4).Name == "" {
			t.Errorf("nome con lettere accentate: %v %q", err, f.Get(m, img, 4).Name)
		}
		f.Set(m, img, 4, nw)
		// le altre aree dell'immagine cambiate apposta: NON devono arrivare alla radio
		for a := 0x0800; a < 0x1000; a++ {
			img[8+a] ^= 0x55
		}
		e.log = nil
		emuRun(e, func() {
			if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
				t.Fatal(err)
			}
		})
		got := e.image()
		// 4.102: oltre a canali e nomi arrivano le tre righe delle impostazioni
		// (0x0E20-0x0E4F), e solo quelle
		if !bytes.Equal(got[8+0x0100:8+0x0E20], radio[8+0x0100:8+0x0E20]) || !bytes.Equal(got[8+0x0E50:8+0x1000], radio[8+0x0E50:8+0x1000]) ||
			!bytes.Equal(got[8+0x1100:], radio[8+0x1100:]) {
			t.Fatalf("%s: scritto fuori dai canali, dalle impostazioni e dai nomi", id)
		}
		if !bytes.Equal(got[8+0x0E20:8+0x0E50], img[8+0x0E20:8+0x0E50]) {
			t.Fatalf("%s: righe delle impostazioni non scritte", id)
		}
		for i := 0; i < bf480Slots; i++ {
			a, b := f.Get(m, got, i), f.Get(m, img, i)
			if (a == nil) != (b == nil) || (a != nil && *a != *b) {
				t.Errorf("%s: canale %d nella radio %+v, atteso %+v", id, i+1, a, b)
			}
		}
		if !bytes.Equal(got[8+0x101C:8+0x1020], []byte{1, 2, 3, 4}) {
			t.Error("ultimi 4 byte della riga del nome cambiati")
		}
		// 16 canali (vuoti con un solo FF, il primo sempre intero), 3 righe di
		// impostazioni, 16 nomi, chiusura
		log := strings.Join(e.log, " ")
		if len(e.log) != 36 || e.log[0] != "X0000/16" || e.log[2] != "X0020/1" || e.log[16] != "X0E20/16" || e.log[18] != "X0E40/16" ||
			e.log[19] != "X1000/1" || e.log[20] != "X1010/16" || e.log[35] != "X1800/1" || !e.closed {
			t.Errorf("%s: scritture %s", id, log)
		}
	}
}
