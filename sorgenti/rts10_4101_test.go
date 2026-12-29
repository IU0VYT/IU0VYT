// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.101: impostazioni delle Radtel RT-790 e RT-S10 (settings4101.go): tabella,
// posizioni dei byte secondo la scheda dei fatti, lettura e scrittura via cavo con
// la radio simulata (si scrivono solo i pezzi cambiati), file senza impostazioni.

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func rts4101Def(t *testing.T, tb *setTable, key string) *setDef {
	t.Helper()
	for i := range tb.Settings {
		if tb.Settings[i].Key == key {
			return &tb.Settings[i]
		}
	}
	t.Fatalf("voce %s mancante", key)
	return nil
}

func rts4101Img() []byte {
	img := bytes.Repeat([]byte{0xFF}, rts10Full)
	for i := 0; i < rts10SetMax; i++ {
		img[rts10Set+i] = 0
	}
	img[rts10SetMark], img[rts10SetMark+1] = 'S', '1'
	return img
}

func TestRTS10Impostazioni4101(t *testing.T) {
	for id, want := range map[string]int{"rtl-rt790": 31, "rtl-rts10": 33} {
		if !settingsAvailable(id) {
			t.Fatalf("%s: impostazioni non dichiarate", id)
		}
		m := genByID[id]
		f := m.Fam.(rts10Fam)
		if settingsFor(id, f.blankImg(m)) != nil {
			t.Fatalf("%s: tabella data a una memoria senza impostazioni", id)
		}
		img := rts4101Img()
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != want {
			t.Fatalf("%s: tabella %v, attese %d voci", id, tb, want)
		}
		lim := rts10Set + 64*len(f.set)
		seen, used := map[string]bool{}, map[int]string{}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			if seen[d.Key] {
				t.Fatalf("%s: chiave doppia %s", id, d.Key)
			}
			seen[d.Key] = true
			if d.ItLabel == "" || d.ItDesc == "" || d.Group == "" || d.Type != "list" || len(d.Options) != len(d.ItOpts) || len(d.Options) < 2 {
				t.Errorf("%s %s: voce incompleta", id, d.Key)
			}
			end := setDefEnd(d)
			if end > lim || end <= rts10Set {
				t.Fatalf("%s %s: fuori dai blocchi delle impostazioni (fine a %#x)", id, d.Key, end)
			}
			if o := used[end]; o != "" {
				t.Fatalf("%s: %s e %s usano lo stesso byte", id, d.Key, o)
			}
			used[end] = d.Key
			for n, v := range d.Options {
				w := append([]byte(nil), img...)
				if err := writeSetting(d, w, v); err != nil {
					t.Fatalf("%s %s = %q: %v", id, d.Key, v, err)
				}
				// il valore nella radio è il numero della scelta, in un byte solo
				if int(w[end-1]) != n {
					t.Fatalf("%s %s = %q: byte %d invece di %d", id, d.Key, v, w[end-1], n)
				}
				w[end-1] = img[end-1]
				if !bytes.Equal(w, img) {
					t.Fatalf("%s %s = %q: toccati altri byte", id, d.Key, v)
				}
			}
			// un valore fuori elenco nella radio non si può leggere come una scelta e non si perde
			w := append([]byte(nil), img...)
			w[end-1] = byte(len(d.Options))
			if got, err := readSetting(d, w); err == nil && got != "" {
				for _, v := range d.Options {
					if got == v {
						t.Fatalf("%s %s: valore fuori elenco letto come %q", id, d.Key, got)
					}
				}
			}
			if err := writeSetting(d, w, "99"); err == nil {
				t.Fatalf("%s %s: scelta inesistente accettata", id, d.Key)
			}
		}
	}
	// posizioni della scheda dei fatti (blocco, byte, numero di scelte)
	pos := []struct {
		id, key string
		off, n  int
	}{
		{"rtl-rt790", "abr", 0x00, 4}, {"rtl-rt790", "save", 0x01, 2}, {"rtl-rt790", "vox", 0x04, 10}, {"rtl-rt790", "sql_a", 0x05, 10},
		{"rtl-rt790", "sql_b", 0x06, 10}, {"rtl-rt790", "roger", 0x07, 4}, {"rtl-rt790", "mode_a", 0x08, 2}, {"rtl-rt790", "mode_b", 0x09, 2},
		{"rtl-rt790", "disp_a", 0x0A, 3}, {"rtl-rt790", "disp_b", 0x0B, 3}, {"rtl-rt790", "dual", 0x0C, 2}, {"rtl-rt790", "language", 0x15, 2},
		{"rtl-rt790", "beep", 0x16, 2}, {"rtl-rt790", "voice", 0x17, 2}, {"rtl-rt790", "screen", 0x18, 3}, {"rtl-rt790", "abr_mode", 0x19, 4},
		{"rtl-rt790", "tot", 0x1A, 6}, {"rtl-rt790", "toa", 0x1B, 11}, {"rtl-rt790", "vox_delay", 0x1C, 10}, {"rtl-rt790", "scan_mode", 0x1D, 3},
		{"rtl-rt790", "lock_mode", 0x1E, 3}, {"rtl-rt790", "auto_lock", 0x1F, 2}, {"rtl-rt790", "tone", 0x20, 4}, {"rtl-rt790", "pf1_short", 0x21, 8},
		{"rtl-rt790", "pf1_long", 0x22, 8}, {"rtl-rt790", "pf2_short", 0x23, 8}, {"rtl-rt790", "pf2_long", 0x24, 8}, {"rtl-rt790", "top_short", 0x25, 6},
		{"rtl-rt790", "top_long", 0x26, 6}, {"rtl-rt790", "rpt_tone", 0x27, 2}, {"rtl-rt790", "pri_scan", 0x2A, 2},
		{"rtl-rts10", "abr", 0x00, 31}, {"rtl-rts10", "roger", 0x07, 3}, {"rtl-rts10", "screen", 0x18, 2}, {"rtl-rts10", "tot", 0x1A, 41},
		{"rtl-rts10", "pf1_short", 0x21, 7}, {"rtl-rts10", "pf1_long", 0x22, 7}, {"rtl-rts10", "pf2_short", 0x23, 7}, {"rtl-rts10", "pf2_long", 0x24, 8},
		{"rtl-rts10", "top_short", 0x25, 9}, {"rtl-rts10", "top_long", 0x26, 9}, {"rtl-rts10", "pri_scan", 0x2A, 2}, {"rtl-rts10", "noise", 0x49, 2},
		{"rtl-rts10", "ste", 0x4A, 2}, {"rtl-rts10", "ste_delay", 0x4B, 31}, {"rtl-rts10", "ste_len", 0x4C, 31}, {"rtl-rts10", "abr_level", 0x4D, 5},
	}
	for _, p := range pos {
		d := rts4101Def(t, settingsFor(p.id, rts4101Img()), p.key)
		if setDefEnd(d)-1 != rts10Set+p.off || len(d.Options) != p.n {
			t.Errorf("%s %s: byte %#x con %d scelte, attesi %#x e %d", p.id, p.key, setDefEnd(d)-1-rts10Set, len(d.Options), p.off, p.n)
		}
	}
	if d := rts4101Def(t, settingsFor("rtl-rts10", rts4101Img()), "tot"); d.ItOpts[40] != "600 s" || d.ItOpts[1] != "15 s" {
		t.Errorf("RT-S10 tot: %q … %q", d.ItOpts[1], d.ItOpts[40])
	}
	if d := rts4101Def(t, settingsFor("rtl-rts10", rts4101Img()), "abr"); d.ItOpts[30] != "150 s" || d.ItOpts[1] != "5 s" {
		t.Errorf("RT-S10 abr: %q … %q", d.ItOpts[1], d.ItOpts[30])
	}
	if d := rts4101Def(t, settingsFor("rtl-rts10", rts4101Img()), "ste_len"); d.ItOpts[30] != "3000 ms" || d.ItOpts[1] != "100 ms" {
		t.Errorf("RT-S10 ste_len: %q … %q", d.ItOpts[1], d.ItOpts[30])
	}
}

func TestRTS10ImpostazioniCavo4101(t *testing.T) {
	nop := func(int, int, string) {}
	for _, id := range []string{"rtl-rts10", "rtl-rt790"} {
		m := genByID[id]
		f := m.Fam.(rts10Fam)
		e := f.emu(m, f.blankImg(m)).(*rts10Emu)
		addrs := f.setAddrs()
		for i, a := range addrs { // valori di una radio vera: piccoli e diversi fra loro
			for j := 0; j < 64; j++ {
				e.img[a+j] = byte((j + i) % 2)
			}
		}
		e.img[addrs[0]+0x30] = 0xA5 // byte che la tabella non conosce: deve restare
		before := append([]byte{}, e.img...)
		stop := withEmu(t, e.serve)
		got, _, err := f.Download(context.Background(), m, "COM1", nop)
		if err != nil {
			stop()
			t.Fatalf("%s: lettura: %v", id, err)
		}
		if len(got) != rts10Full || !rts10HasSet(got) {
			stop()
			t.Fatalf("%s: memoria letta senza impostazioni (%d byte)", id, len(got))
		}
		for i, a := range addrs {
			if !bytes.Equal(got[rts10Set+64*i:rts10Set+64*i+64], before[a:a+64]) {
				stop()
				t.Fatalf("%s: blocco %#x letto diverso", id, a)
			}
		}
		tb := settingsFor(id, got)
		if tb == nil {
			stop()
			t.Fatalf("%s: niente tabella dopo la lettura", id)
		}
		// una voce nel primo pezzo e una nel terzo: due pezzi da scrivere, non di più
		if err := writeSetting(rts4101Def(t, tb, "sql_a"), got, "7"); err != nil {
			t.Fatal(err)
		}
		if err := writeSetting(rts4101Def(t, tb, "top_long"), got, "2"); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(context.Background(), m, "COM1", got, nop); err != nil {
			stop()
			t.Fatalf("%s: scrittura: %v", id, err)
		}
		e.mu.Lock()
		after, wset := append([]byte{}, e.img...), e.wset
		e.wset = 0
		e.mu.Unlock()
		if wset != 2 {
			stop()
			t.Fatalf("%s: %d pezzi di impostazioni scritti invece di 2", id, wset)
		}
		want := append([]byte{}, before...)
		want[addrs[0]+0x05], want[addrs[0]+0x26] = 7, 2
		for _, a := range addrs {
			if !bytes.Equal(after[a:a+64], want[a:a+64]) {
				stop()
				t.Fatalf("%s: blocco %#x nella radio diverso dall'atteso", id, a)
			}
		}
		// fuori dai blocchi delle impostazioni, dai canali e dai nomi niente è cambiato
		n := m.Slots * 16
		for i := range after {
			in := i < n || i >= rts10Names && i < rts10Names+n
			for _, a := range addrs {
				in = in || i >= a && i < a+64
			}
			if !in && after[i] != before[i] {
				stop()
				t.Fatalf("%s: toccato il byte %#x", id, i)
			}
		}
		// un file senza impostazioni (versioni fino alla 4.100) non le tocca
		old := append([]byte{}, got[:rts10Size]...)
		if _, err := f.Upload(context.Background(), m, "COM1", old, nop); err != nil {
			stop()
			t.Fatalf("%s: scrittura del file vecchio: %v", id, err)
		}
		// segno «S1» mancante: come un file vecchio
		bad := append([]byte{}, got...)
		bad[rts10SetMark] = 0xFF
		bad[rts10Set+5] = 3
		if _, err := f.Upload(context.Background(), m, "COM1", bad, nop); err != nil {
			stop()
			t.Fatalf("%s: scrittura senza segno: %v", id, err)
		}
		stop()
		e.mu.Lock()
		after2, wset2 := append([]byte{}, e.img...), e.wset
		e.mu.Unlock()
		if wset2 != 0 {
			t.Fatalf("%s: un file senza impostazioni ha scritto %d pezzi di impostazioni", id, wset2)
		}
		for _, a := range addrs {
			if !bytes.Equal(after2[a:a+64], want[a:a+64]) {
				t.Fatalf("%s: impostazioni cambiate da un file senza impostazioni", id)
			}
		}
	}
}

// dal programma, come dall'interfaccia: lettura via cavo, gruppi delle impostazioni,
// una voce cambiata, scrittura con copia di sicurezza e verifica; nella radio
// simulata cambia solo quel byte
func TestRTS10API4101(t *testing.T) {
	fw := verifyFirstWait
	verifyFirstWait = 10 * time.Millisecond
	defer func() { verifyFirstWait = fw }()
	for id, groups := range map[string]map[string]int{
		"rtl-rt790": {"Ricezione e trasmissione": 11, "Display e suoni": 10, "Tasti": 8, "Scansione": 2},
		"rtl-rts10": {"Ricezione e trasmissione": 14, "Display e suoni": 9, "Tasti": 8, "Scansione": 2},
	} {
		m := genByID[id]
		f := m.Fam.(rts10Fam)
		base := f.blankImg(m)
		if err := f.Set(m, base, 0, &Chan{Rx: 145500000, Tx: 145500000, Name: "PROVA"}); err != nil {
			t.Fatal(err)
		}
		e := f.emu(m, base).(*rts10Emu)
		a0 := f.setAddrs()[0]
		e.img[a0+0x16], e.img[a0+0x3F] = 1, 0x5A
		before := append([]byte{}, e.img...)
		stop := withEmu(t, e.serve)
		c := newAPIClient(t)
		c.must("cable/start", map[string]interface{}{"op": "read", "radio": id, "port": "COM7"})
		st, _ := c.wait("")
		if st["state"] != "done" {
			stop()
			t.Fatalf("%s: lettura: %v", id, st["error"])
		}
		rd := chansFrom(t, st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"])
		s := c.must("radio/settings", map[string]string{"kind": id})
		gs, _ := s["groups"].([]interface{})
		seen := map[string]int{}
		for _, g := range gs {
			gm := g.(map[string]interface{})
			items, _ := gm["items"].([]interface{})
			seen[gm["name"].(string)] = len(items)
		}
		for g, n := range groups {
			if seen[g] != n {
				stop()
				t.Fatalf("%s: gruppo %q con %d voci, attese %d (gruppi visti %d)", id, g, seen[g], n, len(seen))
			}
		}
		c.must("radio/settings/set", map[string]interface{}{"kind": id, "values": map[string]string{"beep": "0", "tot": "2"}})
		c.must("cable/start", map[string]interface{}{"op": "write", "radio": id, "port": "COM7", "channels": rd, "backup": true, "verify": true})
		st, _ = c.wait("")
		stop()
		if st["state"] != "done" {
			t.Fatalf("%s: scrittura: %v", id, st["error"])
		}
		e.mu.Lock()
		after := append([]byte{}, e.img...)
		e.mu.Unlock()
		want := append([]byte{}, before...)
		want[a0+0x16], want[a0+0x1A] = 0, 2
		for i := range want {
			if after[i] != want[i] {
				t.Fatalf("%s: radio simulata, byte %#x = %02X, atteso %02X", id, i, after[i], want[i])
			}
		}
	}
}
