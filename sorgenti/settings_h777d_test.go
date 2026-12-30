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
	"strconv"
	"testing"
)

// TestH777DSettings4102: le venti voci della finestra «Optional Features» del
// programma del costruttore, ognuna sul suo byte (colonna e riga lette nei
// metodi delle caselle: riga 226 = 0x0E20, 227 = 0x0E30, 228 = 0x0E40) con il
// numero di scelte del programma; i tasti laterali con i loro sette numeri.
func TestH777DSettings4102(t *testing.T) {
	type pos struct{ col, row, n int }
	want := map[string]pos{
		"squelch": {0, 226, 10}, "sidekey1s": {1, 226, 7}, "sidekey1l": {2, 226, 7}, "save": {3, 226, 2}, "vox": {4, 226, 10},
		"vox_on": {5, 226, 2}, "abr": {6, 226, 11}, "beep": {8, 226, 2}, "tot": {9, 226, 12}, "voice": {14, 226, 2},
		"screv": {2, 227, 3}, "sidekey2s": {3, 227, 7}, "sidekey2l": {4, 227, 7}, "autolock": {8, 227, 2}, "contrast": {12, 227, 9},
		"wtled": {13, 227, 4}, "rxled": {14, 227, 4}, "txled": {15, 227, 4}, "alarm": {0, 228, 3}, "roger": {7, 228, 2},
	}
	for _, id := range []string{"rt-h777d-pmr", "rt-h777d-frs"} {
		m := genByID[id]
		f := m.Fam.(h777dFam)
		if !settingsAvailable(id) {
			t.Fatalf("%s: impostazioni non disponibili", id)
		}
		blank := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		if settingsFor(id, blank) != nil {
			t.Fatalf("%s: impostazioni in una scheda nuova", id)
		}
		// scheda nuova: le righe delle impostazioni non si scrivono
		e := f.emu(m, blank).(*bf480Emu)
		emuRun(e, func() {
			if _, err := f.Upload(context.Background(), m, "EMU", blank, noProg); err != nil {
				t.Fatal(err)
			}
		})
		for _, l := range e.log {
			if l[:3] == "X0E" {
				t.Fatalf("%s: riga delle impostazioni scritta da una scheda nuova: %s", id, l)
			}
		}
		img := append([]byte{}, blank...)
		for a := 0x0E20; a < 0x0E50; a++ {
			img[8+a] = 0
		}
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != len(want) {
			t.Fatalf("%s: tabella assente o con un numero di voci sbagliato", id)
		}
		seen := map[int]bool{}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			w, ok := want[d.Key]
			if !ok || d.ItLabel == "" {
				t.Fatalf("%s: voce inattesa %s", id, d.Key)
			}
			offs, masks, err := d.Enc.fields()
			at := 8 + w.row*16 + w.col
			if err != nil || len(offs) != 1 || offs[0] != at || masks[0][0] != 0xFF || seen[at] {
				t.Fatalf("%s %s: posizione %#x, attesa %#x", id, d.Key, offs, at)
			}
			seen[at] = true
			n := len(d.Options)
			if d.Type == "bool" {
				n = 2
			}
			if n != w.n {
				t.Fatalf("%s %s: %d scelte invece di %d", id, d.Key, n, w.n)
			}
			for v := 0; v < n; v++ {
				val := strconv.Itoa(v)
				if d.Type == "bool" {
					val = strconv.FormatBool(v == 1)
				}
				if err := writeSetting(d, img, val); err != nil {
					t.Fatalf("%s %s=%s: %v", id, d.Key, val, err)
				}
				exp := v
				if w.n == 7 { // tasti laterali
					exp = []int{0, 1, 2, 3, 5, 11, 12}[v]
				}
				if int(img[at]) != exp {
					t.Fatalf("%s %s=%s: byte %d, atteso %d", id, d.Key, val, img[at], exp)
				}
				if back, err := readSetting(d, img); err != nil || back != val {
					t.Fatalf("%s %s: riletto %q (%v)", id, d.Key, back, err)
				}
			}
		}
		// un valore che il programma non prevede (tasto laterale 4) resta com'è e si vede come sconosciuto
		img[8+0x0E21] = 4
		for i := range tb.Settings {
			if d := &tb.Settings[i]; d.Key == "sidekey1s" {
				if _, err := readSetting(d, img); err == nil {
					t.Fatalf("%s: valore fuori elenco letto come una scelta", id)
				}
			}
		}
		// giro via cavo: le impostazioni arrivano alla radio, il resto della memoria no
		img[8+0x0E21] = 5
		radio := bytes.Repeat([]byte{0xFF}, genMinSize(m))
		for a := 0x0800; a < 0x1000; a++ {
			radio[8+a] = 0x11
		}
		e = f.emu(m, radio).(*bf480Emu)
		emuRun(e, func() {
			if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
				t.Fatal(err)
			}
		})
		got := e.image()
		if !bytes.Equal(got[8+0x0E20:8+0x0E50], img[8+0x0E20:8+0x0E50]) || got[8+0x0E1F] != 0x11 || got[8+0x0E50] != 0x11 {
			t.Fatalf("%s: impostazioni non arrivate alla radio, o scritto fuori dalle tre righe", id)
		}
	}
}
