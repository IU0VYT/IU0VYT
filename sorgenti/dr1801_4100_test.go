//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.100: impostazioni generali della Baofeng DR-1801UV (settings_dr1801.go).
// Con DR1801_ACCPS=«…/DM-1801A6 Factory setting.accps» si controlla anche la
// memoria di fabbrica del programma del costruttore.

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func dr4100Table(t *testing.T, img []byte) (*setTable, int) {
	t.Helper()
	tb := settingsFor("bf-dr1801uv", img)
	b := drBC(img)
	if tb == nil || b < 0 {
		t.Fatalf("nessuna tabella delle impostazioni (modulo BC a %d)", b)
	}
	return tb, b
}

func dr4100Def(t *testing.T, tb *setTable, key string) *setDef {
	t.Helper()
	for i := range tb.Settings {
		if tb.Settings[i].Key == key {
			return &tb.Settings[i]
		}
	}
	t.Fatalf("voce %s assente", key)
	return nil
}

// ogni voce si legge, accetta tutti i suoi valori e tocca solo i propri byte
func TestDR1801Impostazioni4100(t *testing.T) {
	if !settingsAvailable("bf-dr1801uv") {
		t.Fatal("impostazioni della DR-1801UV non dichiarate")
	}
	img := drSynthImage()
	tb, b := dr4100Table(t, img)
	if len(tb.Settings) != 40 {
		t.Fatalf("voci: %d, attese 40", len(tb.Settings))
	}
	seen := map[string]bool{}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		if seen[d.Key] {
			t.Fatalf("chiave doppia %s", d.Key)
		}
		seen[d.Key] = true
		if d.ItLabel == "" || d.ItDesc == "" || d.Group == "" {
			t.Errorf("%s: testo mancante", d.Key)
		}
		if end := setDefEnd(d); end > b+drBCSize || end <= b {
			t.Errorf("%s: fuori dal modulo BC (fine a %d)", d.Key, end-b)
		}
		start, err := readSetting(d, img)
		if err != nil {
			t.Fatalf("%s: lettura della memoria di partenza: %v", d.Key, err)
		}
		var vals []string
		switch d.Type {
		case "bool":
			vals = []string{"true", "false"}
		case "list":
			vals = d.Options
		case "int":
			st := d.Step
			if st == 0 {
				st = 1
			}
			vals = []string{fmtSetNum(d.Min, 0), fmtSetNum(d.Max, 0), fmtSetNum(d.Min+st, 0)}
		case "str":
			vals = []string{"", "A", "IU0VYT/P"}
		default:
			t.Fatalf("%s: tipo %s non previsto", d.Key, d.Type)
		}
		for _, v := range vals {
			w := append([]byte(nil), img...)
			if err := writeSetting(d, w, v); err != nil {
				t.Fatalf("%s = %q: %v", d.Key, v, err)
			}
			got, err := readSetting(d, w)
			if err != nil || got != v {
				t.Fatalf("%s: scritto %q, riletto %q (%v)", d.Key, v, got, err)
			}
			// le altre voci non cambiano e fuori dal modulo non cambia niente
			if !bytes.Equal(w[:b], img[:b]) || !bytes.Equal(w[b+drBCSize:], img[b+drBCSize:]) {
				t.Fatalf("%s = %q: scritto fuori dal modulo BC", d.Key, v)
			}
			for j := range tb.Settings {
				o := &tb.Settings[j]
				if o.Key == d.Key {
					continue
				}
				a, _ := readSetting(o, img)
				c, _ := readSetting(o, w)
				if a != c {
					t.Fatalf("%s = %q ha cambiato %s: %q → %q", d.Key, v, o.Key, a, c)
				}
			}
			if err := writeSetting(d, w, start); err != nil || !bytes.Equal(w, img) {
				t.Fatalf("%s: tornando a %q la memoria non è quella di partenza (%v)", d.Key, start, err)
			}
		}
	}
	// valori fuori dai limiti rifiutati
	for k, v := range map[string]string{"radio_id": "0", "tot": "500", "key_lock_time": "4", "vox_level": "4", "backlight": "9", "radio_name": "DICIASSETTE LETTERE"} {
		w := append([]byte(nil), img...)
		if err := writeSetting(dr4100Def(t, tb, k), w, v); err == nil {
			t.Errorf("%s = %q accettato", k, v)
		}
	}
}

// codifiche: i byte scritti sono quelli che legge il programma del costruttore
func TestDR1801Codifiche4100(t *testing.T) {
	img := drSynthImage()
	tb, b := dr4100Table(t, img)
	set := func(k, v string) {
		t.Helper()
		if err := writeSetting(dr4100Def(t, tb, k), img, v); err != nil {
			t.Fatalf("%s = %q: %v", k, v, err)
		}
	}
	bc := img[b : b+drBCSize]
	before := append([]byte(nil), bc...)
	set("radio_id", "2221234")
	set("tot", "495")
	set("power_save", "3")
	set("voice", "true")
	set("tail_tone", "0")
	set("radio_name", "IU0VYT")
	set("intro2", "ROMA")
	set("lock_knob", "true")
	set("tone_msg", "false")
	set("backlight", "3")
	set("lone_remind", "30")
	if binary.LittleEndian.Uint32(bc) != 2221234 || binary.LittleEndian.Uint16(bc[4:]) != 33 || bc[8] != 3 || bc[9] != 1 {
		t.Errorf("ID, tempo massimo, risparmio o annuncio: % x", bc[:10])
	}
	if bc[0x2C] != 0 || bc[0x2D] != 0 || bc[0x2F] != 3 || bc[0x5C] != 30 || bc[0x0F] != 0x08 || bc[0x28] != 0x1F {
		t.Errorf("coda %02x %02x, luce %02x, promemoria %02x, blocco %02x, toni %02x", bc[0x2C], bc[0x2D], bc[0x2F], bc[0x5C], bc[0x0F], bc[0x28])
	}
	if string(bc[0x18:0x28]) != "IU0VYT\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00" || string(bc[0x48:0x50]) != "ROMA\x00\x00\x00\x00" {
		t.Errorf("nome % x, riga 2 % x", bc[0x18:0x28], bc[0x48:0x50])
	}
	set("tail_tone", "1")
	if binary.LittleEndian.Uint16(bc[0x2C:]) != 550 {
		t.Errorf("coda a 55 Hz: %02x %02x", bc[0x2C], bc[0x2D])
	}
	// i byte che non sono di nessuna voce (password, cifratura, canale di emergenza…) restano com'erano
	used := map[int]bool{}
	for i := range tb.Settings {
		offs, masks, _ := tb.Settings[i].Enc.fields()
		for k, o := range offs {
			for j := range masks[k] {
				used[o+j-b] = true
			}
		}
		for _, o := range tb.Settings[i].Enc.Offs {
			used[o-b] = true
		}
	}
	for i := range bc {
		if !used[i] && bc[i] != before[i] {
			t.Errorf("byte %#x del modulo cambiato senza una voce", i)
		}
	}
	for _, i := range []int{0x0B, 0x0D, 0x52, 0x53, 0x54, 0x5D, 0x5E, 0x33, 0x34, 0x35} {
		if used[i] {
			t.Errorf("il byte %#x (password, cifratura, prova o emergenza) non deve avere una voce", i)
		}
	}
	// senza il modulo BC niente tabella
	l, _ := drParse(img)
	o := l.mods["BC"].off
	bad := append([]byte(nil), img...)
	for k := 0x140; k < 0x300; k++ {
		if bad[k] == 'B' && bad[k+1] == 'C' {
			bad[k], bad[k+1] = 'X', 'X'
		}
	}
	if settingsFor("bf-dr1801uv", bad) != nil || o != b {
		t.Errorf("tabella data anche senza il modulo BC (posizione %d / %d)", o, b)
	}
	if settingsFor("bf-dr1801uv", img[:200]) != nil {
		t.Error("tabella data a una memoria troncata")
	}
}

// memoria di fabbrica del programma del costruttore: ogni valore è ammesso
func TestDR1801ImpostazioniFabbrica4100(t *testing.T) {
	file := os.Getenv("DR1801_ACCPS")
	if file == "" {
		t.Skip("DR1801_ACCPS non impostato")
	}
	img, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	tb, b := dr4100Table(t, img)
	if b != 0x3B4 {
		t.Errorf("modulo BC a %#x, atteso 0x3b4", b)
	}
	want := map[string]string{"radio_name": "My DMR RADIO", "radio_id": "1", "intro1": "BAOFENG", "intro2": "1801", "boot_disp": "0", "language": "1",
		"tot": "0", "power_save": "1", "voice": "false", "vox": "false", "vox_level": "1", "vox_delay": "8", "tail_tone": "1", "backlight": "2",
		"key_lock_time": "10", "ch_display": "2", "dual_watch": "2", "scan_mode": "0", "ring": "1", "key_tone": "true", "led": "true", "squelch": "1", "brightness": "0"}
	n := 0
	for i := range tb.Settings {
		d := &tb.Settings[i]
		got, err := readSetting(d, img)
		if err != nil {
			t.Errorf("%s: %v", d.Key, err)
			continue
		}
		if w, ok := want[d.Key]; ok {
			n++
			if got != w {
				t.Errorf("%s: %q, atteso %q", d.Key, got, w)
			}
		}
		w := append([]byte(nil), img...)
		if err := writeSetting(d, w, got); err != nil || !bytes.Equal(w, img) {
			t.Errorf("%s: riscrivendo %q la memoria cambia (%v)", d.Key, got, err)
		}
	}
	if n != len(want) {
		t.Errorf("confrontate %d voci su %d", n, len(want))
	}
}
