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
	"encoding/binary"
	"strings"
	"testing"
)

// 4.98: Retevis C62, C22 e B64 (scheda dei fatti del 29/12/2026). Posizioni e byte
// attesi sono scritti a mano dalla scheda.
func TestC62Canale498(t *testing.T) {
	for _, tc := range []struct {
		id         string
		slots, tot int
	}{{"rt-c62", 256, 17396}, {"rt-c22", 256, 17396}, {"rt-b64", 16, 4316}} {
		m := genByID[tc.id]
		if m == nil || !m.NoChirp || m.Slots != tc.slots || m.Baud != 115200 || m.NameMax != 12 {
			t.Fatalf("%s: modello diverso dalla scheda: %+v", tc.id, m)
		}
		if _, ok := m.Fam.(interface{ noIdent() }); !ok {
			t.Fatalf("%s: deve restare fuori da «Identifica»", tc.id)
		}
		f := m.Fam.(c62Fam)
		img := f.blankImg(m)
		if len(img) != tc.tot || f.Get(m, img, 0) != nil || f.Get(m, img, tc.slots-1) != nil || f.Get(m, img, tc.slots) != nil {
			t.Fatalf("%s: memoria vuota di %d byte", tc.id, len(img))
		}
		rx, tx := int64(446006250), int64(446006250)
		if tc.slots == 256 {
			rx, tx = 145600000, 145000000
		}
		c := &Chan{Rx: rx, Tx: tx, TxTone: "88.5", RxTone: "D023I", Narrow: true, Power: m.powerSem(0), Scan: true, Name: "PONTE 1"}
		if err := f.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		r := img[0x360+2*56 : 0x360+3*56]
		u32 := func(o int) int64 { return int64(binary.LittleEndian.Uint32(r[o:])) }
		// byte 0: bit 6 potenza alta + 5 nei tre bit bassi; 12500 Hz; subtono 88,5 = 885 × 4 + 1
		if r[0] != 0x45 || r[1] != 0xD4 || r[2] != 0x30 || r[3] != 0 || u32(4) != rx || u32(12) != tx || u32(16) != 3541 {
			t.Fatalf("%s: record % X", tc.id, r[:20])
		}
		if v := u32(8); v&2 == 0 || (v>>25)&1 != 1 || (^(v>>2))&0x1FF != 0o23 {
			t.Fatalf("%s: tono di ricezione %08X", tc.id, v)
		}
		if !bytes.Equal(r[40:52], append([]byte("PONTE 1"), 0, 0, 0, 0, 0)) || !bytes.Equal(r[52:56], []byte{0x11, 0x08, 0xFF, 0xFF}) {
			t.Fatalf("%s: nome e segni % X", tc.id, r[40:56])
		}
		if g := f.Get(m, img, 2); g == nil || *g != *c {
			t.Fatalf("%s: riletto %+v", tc.id, g)
		}
		// le regole GMRS della C2 qui non valgono: 467,6375 MHz resta largo e ad alta potenza
		if tc.slots == 256 {
			w := &Chan{Rx: 467637500, Tx: 467637500, Power: m.powerSem(0)}
			if err := f.Set(m, img, 3, w); err != nil {
				t.Fatal(err)
			}
			if g := f.Get(m, img, 3); g == nil || g.Narrow || g.Power != m.powerSem(0) {
				t.Fatalf("%s: canale a 467,6375 MHz letto %+v", tc.id, g)
			}
		}
		// posizione a FF: vuota
		copy(img[0x360+5*56:], bytes.Repeat([]byte{0xFF}, 56))
		if f.Get(m, img, 5) != nil {
			t.Fatalf("%s: posizione a FF non vuota", tc.id)
		}
		if err := f.Set(m, img, 4, &Chan{Rx: rx, Tx: tx, TxTone: "100.1"}); err == nil {
			// il controllo dei toni è di toneOK (prima della scrittura)
			tt, _ := genToneParse("100.1")
			if f.toneOK(tt, genTone{}) {
				t.Fatalf("%s: subtono inesistente ammesso", tc.id)
			}
		}
		if err := f.Set(m, img, tc.slots, &Chan{Rx: rx, Tx: tx}); err == nil {
			t.Fatalf("%s: posizione fuori dalla memoria accettata", tc.id)
		}
		if err := f.Set(m, img, 2, nil); err != nil || f.Get(m, img, 2) != nil {
			t.Fatalf("%s: canale non cancellato", tc.id)
		}
	}
}

func c62Radio(m *genModel) (c62Fam, *c62Emu) {
	f := m.Fam.(c62Fam)
	e := f.emu(m, nil).(*c62Emu)
	for i := 0x1C; i < 0x360; i++ { // impostazioni
		e.img[i] = byte(i * 3)
	}
	for i := f.extraOff(); i < len(e.img); i++ { // extra, finale, sistema, taratura
		e.img[i] = byte(i*7 + 1)
	}
	return f, e
}

// lettura e scrittura via cavo con la radio simulata
func TestC62Cavo498(t *testing.T) {
	bg := context.Background()
	np := func(int, int, string) {}
	for _, id := range []string{"rt-c62", "rt-c22", "rt-b64"} {
		m := genByID[id]
		f, e := c62Radio(m)
		lo := m.Bands[0].Lo + 6250
		last := m.Slots - 1
		if err := f.Set(m, e.img, last, &Chan{Rx: lo, Tx: lo, TxTone: "D754N", Name: "ULTIMO"}); err != nil {
			t.Fatal(err)
		}
		before := e.image()
		stop := withEmu(t, e.serve)
		got, _, err := f.Download(bg, m, "COM1", np)
		stop()
		if err != nil || !bytes.Equal(got, before) {
			t.Fatalf("%s: lettura: %v (uguale: %v)", id, err, bytes.Equal(got, before))
		}
		if c := f.Get(m, got, last); c == nil || c.Name != "ULTIMO" || c.TxTone != "D754N" || c.Rx != lo {
			t.Fatalf("%s: ultimo canale %+v", id, c)
		}
		if err := f.Set(m, got, 0, &Chan{Rx: lo + 12500, Tx: lo + 12500, Name: "PRIMO", Narrow: true, Power: m.powerSem(1)}); err != nil {
			t.Fatal(err)
		}
		// sistema, taratura e coda della tabella finale non devono arrivare alla radio
		for i := f.finalOff() + 448; i < len(got); i++ {
			got[i] ^= 0x55
		}
		stop = withEmu(t, e.serve)
		_, err = f.Upload(bg, m, "COM1", got, np)
		stop()
		if err != nil {
			t.Fatalf("%s: scrittura: %v", id, err)
		}
		after := e.image()
		e.mu.Lock()
		wrote, done := len(e.wrote), e.done
		e.mu.Unlock()
		if want := 1 + m.Slots + 8 + 1; wrote != want || !done {
			t.Fatalf("%s: %d blocchi scritti invece di %d, chiusura %v", id, wrote, want, done)
		}
		if !bytes.Equal(after[f.finalOff()+448:], before[f.finalOff()+448:]) || !bytes.Equal(after[:28], before[:28]) {
			t.Fatalf("%s: sistema, taratura o prima risposta cambiati", id)
		}
		if !bytes.Equal(after[:f.finalOff()+448], got[:f.finalOff()+448]) {
			t.Fatalf("%s: la radio non ha ciò che è stato scritto", id)
		}
		if c := f.Get(m, after, 0); c == nil || c.Name != "PRIMO" || !c.Narrow || c.Power != m.powerSem(1) {
			t.Fatalf("%s: primo canale nella radio %+v", id, c)
		}
		// una scheda nuova non si scrive (niente collegamento: nessuna radio simulata in ascolto)
		if _, err := f.Upload(bg, m, "COM1", f.blankImg(m), np); err == nil || !strings.Contains(err.Error(), "leggi prima la radio") {
			t.Fatalf("%s: scheda nuova: %v", id, err)
		}
		// memoria di una radio con un'altra prima risposta
		other := append([]byte{}, got...)
		other[0] ^= 0x08
		stop = withEmu(t, e.serve)
		_, err = f.Upload(bg, m, "COM1", other, np)
		stop()
		if err == nil || !strings.Contains(err.Error(), "niente è stato scritto") || !bytes.Equal(e.image(), after) {
			t.Fatalf("%s: memoria di un'altra radio: %v", id, err)
		}
	}
	// scheda sbagliata: numero dei canali diverso
	b64, c62 := genByID["rt-b64"], genByID["rt-c62"]
	_, e := c62Radio(c62)
	stop := withEmu(t, e.serve)
	_, _, err := b64.Fam.Download(bg, b64, "COM1", np)
	stop()
	if err == nil || !strings.Contains(err.Error(), "256 canali") {
		t.Fatalf("B64 con una C62 collegata: %v", err)
	}
	// una C2 (sigla 3) collegata alla scheda C62, e una C62 collegata alla scheda C2
	_, e = c62Radio(c62)
	binary.LittleEndian.PutUint32(e.img, 3)
	stop = withEmu(t, e.serve)
	_, _, err = c62.Fam.Download(bg, c62, "COM1", np)
	stop()
	if err == nil || !strings.Contains(err.Error(), "Retevis C2") {
		t.Fatalf("C2 con la scheda C62: %v", err)
	}
	c2 := genByID["rt-c2"]
	_, e = c62Radio(c62)
	stop = withEmu(t, e.serve)
	_, _, err = c2.Fam.Download(bg, c2, "COM1", np)
	stop()
	if err == nil || !strings.Contains(err.Error(), "C62") {
		t.Fatalf("C62 con la scheda C2: %v", err)
	}
}
