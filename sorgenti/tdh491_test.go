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
)

// 4.91: Radtel RT-733, RT-751, RT-463, RT-770, RT-780 e IP68 (famiglia TD-H8, dai
// programmi del costruttore). Dati dei modelli, byte dei canali, bit conservati,
// collegamento con la radio simulata, impostazioni.
func TestRadtelTdh491(t *testing.T) {
	type v struct {
		id, magic string
		memsize   int
		hole      bool
		powers    int
	}
	list := []v{
		{"rtl-rt733", "50A74F4A484344", 0x6400, true, 3}, {"rtl-rt751", "506A4F4A482344", 0x6400, true, 2},
		{"rtl-rt463", "506A4F4A485D14", 0x2A00, true, 2}, {"rtl-rt770", "50534E4B58A518", 0x4A00, true, 3},
		{"rtl-rt780", "50574F4A48446C", 0x1F20, false, 3}, {"rtl-ip68", "50534E4B581678", 0x1F40, false, 2},
	}
	np := func(int, int, string) {}
	for _, x := range list {
		m := genByID[x.id]
		if m == nil {
			t.Fatalf("%s: modello assente", x.id)
		}
		o := tdh8o(m)
		if strings.ToUpper(hexStr(o.magic)) != x.magic || o.memsize != x.memsize || o.hole != x.hole || len(m.Powers) != x.powers || len(o.pow) != x.powers ||
			!m.NoChirp || m.Slots != 199 || m.Baud != 38400 || !o.keep || !o.rt730 || !o.fwRead || o.cps26 || o.flags != 0x1A08 || !settingsAvailable(x.id) {
			t.Fatalf("%s: dati del modello errati", x.id)
		}
		size := 8 + x.memsize
		img := append([]byte("P3110\x00\x00\xff"), bytes.Repeat([]byte{0xFF}, size-8)...)
		f := m.Fam
		// canale 1: 145,500 MHz, ponte a -600 kHz, toni, banda stretta, potenza più alta, in scansione
		hi := m.Powers[len(m.Powers)-1].Sem
		c := &Chan{Rx: 145750000, Tx: 145150000, Name: "R2 ROMA", TxTone: "88.5", RxTone: "D023N", Narrow: true, Power: hi, Scan: true}
		if err := f.Set(m, img, 0, c); err != nil {
			t.Fatal(x.id, err)
		}
		rec := img[8+0x10 : 8+0x20]
		pw := byte(len(m.Powers)-1) << 4
		if !bytes.Equal(rec[:8], []byte{0x00, 0x50, 0x57, 0x14, 0x00, 0x50, 0x51, 0x14}) || rec[14] != pw|0x08 || rec[12] != 0 || rec[13] != 0 || rec[15] != 0 {
			t.Fatalf("%s: canale 1 % X", x.id, rec)
		}
		if string(img[8+0xD40:8+0xD48]) != "R2 ROMA\x00" || img[8+0x1A00]&1 != 1 || img[8+0x1A20]&1 != 1 {
			t.Fatalf("%s: nome %q, usato %02X, scansione %02X", x.id, img[8+0xD40:8+0xD48], img[8+0x1A00], img[8+0x1A20])
		}
		if g := f.Get(m, img, 0); g == nil || g.Rx != c.Rx || g.Tx != c.Tx || g.Name != c.Name || g.TxTone != "88.5" || g.RxTone != "D023N" || !g.Narrow || g.Power != hi || !g.Scan {
			t.Fatalf("%s: canale riletto %+v", x.id, g)
		}
		// canale 200 non esiste; il 199 sta a 0xC70 e il suo nome a 0x1370
		if err := f.Set(m, img, 198, &Chan{Rx: 433500000, Tx: 433500000, Name: "ULTIMO", Power: m.Powers[0].Sem}); err != nil || img[8+0xC70] != 0x00 || img[8+0xC72] != 0x35 ||
			string(img[8+0x1370:8+0x1376]) != "ULTIMO" || img[8+0x1A18]&0x40 == 0 || img[8+0xC7E] != 0 {
			t.Fatalf("%s: canale 199: %v % X", x.id, err, img[8+0xC70:8+0xC80])
		}
		// bit che il programma non mostra nella griglia: restano dopo una modifica
		rec[12], rec[13], rec[15] = 0x5A, 0xB4, 0x03
		rec[14] |= 0xC7
		c.Name, c.Narrow, c.Power = "CAMBIATO", false, m.Powers[0].Sem
		if err := f.Set(m, img, 0, c); err != nil || rec[12] != 0x5A || rec[13] != 0xB4 || rec[15] != 0x03 || rec[14] != 0xC7 {
			t.Fatalf("%s: bit non conservati: %v % X", x.id, err, rec)
		}
		// due potenze: conta solo il bit 0x10 (0x20 da solo è «bassa»)
		rec[14] = 0x20
		g := f.Get(m, img, 0)
		if want := map[int]int{2: m.Powers[0].Sem, 3: hi}[x.powers]; g.Power != want {
			t.Fatalf("%s: potenza con 0x20: %d", x.id, g.Power)
		}
		rec[14] = 0x10
		if g = f.Get(m, img, 0); g.Power != m.Powers[1].Sem {
			t.Fatalf("%s: potenza con 0x10: %d", x.id, g.Power)
		}
		// cancellazione: canale a FF, fuori dai canali usati
		if err := f.Set(m, img, 0, nil); err != nil || !bytes.Equal(rec, bytes.Repeat([]byte{0xFF}, 16)) || img[8+0x1A00]&1 != 0 || f.Get(m, img, 0) != nil {
			t.Fatalf("%s: cancellazione % X", x.id, rec)
		}
		_ = f.Set(m, img, 0, c)

		// radio simulata: lettura (l'identificativo vero resta nel file, la zona mai toccata resta FF)
		radio := append([]byte{}, img...)
		if x.hole {
			copy(radio[8+0x1F40:], bytes.Repeat([]byte{0xAA}, 0xC0)) // la radio ha qualcosa lì: non deve arrivare né partire
		}
		link := func(mem []byte, ident string) (*tdh8Emu, func()) {
			e := emuFor(m, mem).(*tdh8Emu)
			copy(e.img, ident)
			saved := *o
			o.ident = []byte(ident) // la radio simulata si presenta così
			pa, pb := newPipe()
			old := openPortFunc
			openPortFunc = func(string, int) (Port, error) { return pa, nil }
			go func() { _ = e.serve(pb) }()
			return e, func() { openPortFunc = old; _ = pa.Close(); *o = saved }
		}
		ident := "P3110\x12\x34\xff"
		e, done := link(radio, ident)
		got, _, err := f.Download(context.Background(), m, "EMU", np)
		done()
		want := append([]byte{}, img...)
		copy(want, ident)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: lettura: %v (%d byte)", x.id, err, len(got))
		}
		// scrittura: un canale nuovo arriva nella radio, la zona mai toccata resta com'era
		_ = f.Set(m, got, 10, &Chan{Rx: 433500000, Tx: 433500000, Name: "PROVA", Power: hi})
		e, done = link(radio, ident)
		_, err = f.Upload(context.Background(), m, "EMU", got, np)
		waitFor(func() bool { e.mu.Lock(); defer e.mu.Unlock(); return e.end != 0 })
		done()
		after := e.image()
		chk := append([]byte{}, got...)
		if x.hole {
			copy(chk[8+0x1F40:], bytes.Repeat([]byte{0xAA}, 0xC0))
		}
		if err != nil || !bytes.Equal(after, chk) || e.fwReads != 1 {
			t.Fatalf("%s: scrittura: %v, letture della versione %d", x.id, err, e.fwReads)
		}
		// identificativo di un'altra radio: niente lettura
		for bad, ok := range map[string]bool{"P3120\x00\x00\xff": false, "P3110\x00\x00\x00": false, "Q3110\x00\x00\xff": false, "P3150\x00\x00\xff": x.id == "rtl-ip68"} {
			_, done = link(radio, bad)
			_, _, err = f.Download(context.Background(), m, "EMU", np)
			done()
			if (err == nil) != ok {
				t.Fatalf("%s: identificativo %q: %v", x.id, bad, err)
			}
		}
	}
	// la RT-730 di CHIRP non cambia
	if o := tdh8o(genByID["rt-rt730"]); o.keep || o.hole || o.loose != "" || string(o.ident) != "P31183\xff\xff" {
		t.Fatal("RT-730 di CHIRP modificata")
	}
}

// Impostazioni: ogni voce legge e scrive solo i suoi bit, con i valori del programma
func TestRadtelTdh491Settings(t *testing.T) {
	type w struct {
		key, val   string
		addr       int
		mask, want byte
	}
	cases := map[string][]w{
		"rtl-rt733": {{"squelch", "7", 0xCA9, 0xFF, 7}, {"tot", "7", 0xCAA, 0xFF, 7}, {"scan_mode", "2", 0xCA1, 0xC0, 0x80}, {"bl_time", "3", 0xCA2, 0x60, 0x60},
			{"key_side3_long", "8", 0xC97, 0xFF, 8}, {"roger", "3", 0xC94, 0xFF, 3}, {"lang", "1", 0xCAB, 0x01, 1}, {"vox_level", "3", 0xCA7, 0x03, 3}, {"autolock", "true", 0xCA1, 0x10, 0x10}},
		"rtl-rt751": {{"mic_gain", "9", 0xC94, 0xFF, 9}, {"boot", "2", 0xC95, 0xFF, 2}, {"roger", "true", 0xCA7, 0x20, 0x20}, {"key_side2_long", "6", 0xC93, 0xFF, 6}, {"only_ch", "true", 0xCA2, 0x10, 0x10}},
		"rtl-rt463": {{"tot", "3", 0xCAA, 0xFF, 3}, {"boot", "2", 0xCA3, 0xC0, 0x80}, {"vox_delay", "2", 0xCAE, 0x03, 2}, {"dtmf_st", "true", 0xCA0, 0x02, 2}},
		"rtl-rt770": {{"tot", "9", 0xCAA, 0xFF, 9}, {"vox_level", "9", 0xCAC, 0xFF, 9}, {"roger", "2", 0xCA7, 0x18, 0x10}, {"voice", "2", 0xCA1, 0x03, 2}, {"autolock", "true", 0xCA3, 0x20, 0x20},
			{"lang", "1", 0xCAF, 0x01, 1}, {"boot", "1", 0xCA3, 0x80, 0x80}, {"vox_delay", "3", 0xCAE, 0x0F, 3}},
		"rtl-rt780": {{"tot", "4", 0xCAA, 0xFF, 4}, {"bl_time", "4", 0xCA2, 0x70, 0x40}, {"autolock", "3", 0xCAD, 0xFF, 3}, {"roger", "1", 0xCA7, 0x18, 0x08}, {"dual_watch", "true", 0xCA3, 0x04, 4}},
		"rtl-ip68":  {{"vox_level", "5", 0xCA7, 0x07, 5}, {"tone_burst", "2", 0xCAC, 0xFF, 2}, {"alarm", "1", 0xCA0, 0x02, 2}, {"voice", "true", 0xCA1, 0x02, 2}, {"tail", "true", 0xCA7, 0x40, 0x40}},
	}
	counts := map[string]int{"rtl-rt733": 26, "rtl-rt751": 25, "rtl-rt463": 21, "rtl-rt770": 14, "rtl-rt780": 9, "rtl-ip68": 17}
	for id, ws := range cases {
		m := genByID[id]
		size := 8 + tdh8o(m).memsize
		blank := append([]byte("P3110\x00\x00\xff"), bytes.Repeat([]byte{0xFF}, size-8)...)
		if settingsFor(id, blank) != nil {
			t.Fatalf("%s: tabella data a una memoria mai letta", id)
		}
		img := append([]byte("P3110\x00\x00\xff"), make([]byte, size-8)...)
		img[8+0xCA6] = 1 // un byte che nessuna voce usa: la memoria non è più «mai letta»
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != counts[id] {
			t.Fatalf("%s: tabella assente o con un altro numero di voci (%v)", id, tb != nil && len(tb.Settings) > 0 && len(tb.Settings) != counts[id])
		}
		seen := map[string]bool{}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			if seen[d.Key] || d.ItLabel == "" {
				t.Fatalf("%s: voce %q doppia o senza nome", id, d.Key)
			}
			seen[d.Key] = true
			if v, err := readSetting(d, img); err != nil || (v != "0" && v != "false") {
				t.Fatalf("%s: %s su memoria a zero: %q (%v)", id, d.Key, v, err)
			}
		}
		for _, x := range ws {
			var d *setDef
			for i := range tb.Settings {
				if tb.Settings[i].Key == x.key {
					d = &tb.Settings[i]
				}
			}
			if d == nil {
				t.Fatalf("%s: voce %s assente", id, x.key)
			}
			for _, fill := range []byte{0x00, 0xFF} { // gli altri bit del byte non cambiano
				mod := append([]byte{}, img...)
				mod[8+x.addr] = fill &^ x.mask
				ref := append([]byte{}, mod...)
				if err := writeSetting(d, mod, x.val); err != nil {
					t.Fatalf("%s: %s = %s: %v", id, x.key, x.val, err)
				}
				ref[8+x.addr] = fill&^x.mask | x.want
				if !bytes.Equal(mod, ref) {
					t.Fatalf("%s: %s = %s scrive %02X a 0x%03X (atteso %02X)", id, x.key, x.val, mod[8+x.addr], x.addr, ref[8+x.addr])
				}
				if v, err := readSetting(d, mod); err != nil || v != x.val {
					t.Fatalf("%s: %s riletta %q (%v)", id, x.key, v, err)
				}
			}
		}
	}
}
