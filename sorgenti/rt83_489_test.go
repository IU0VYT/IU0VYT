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
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 4.89: tasti, suoni, attese, nome, accensione e password della Retevis RT83.

// rt83Fab489: i byte di fabbrica delle zone toccate dalle voci nuove (uguali
// nei sei file def*.dat del programma del costruttore).
func rt83Fab489(img []byte) {
	copy(img[50:], "MyRadio")
	copy(img[71:], "\x01655350\x01655350")
	copy(img[87:], []byte{0, 0, 0, 0, 0x8D, 0x8D})
	copy(img[107:], []byte{4, 0, 6, 0, 7, 0, 0, 9, 0, 0, 0})
	copy(img[107514:], []byte{10, 10})
	img[107580] = 2
}

func rt83Set489(t *testing.T, tb *setTable, key string) *setDef {
	t.Helper()
	for i := range tb.Settings {
		if tb.Settings[i].Key == key {
			return &tb.Settings[i]
		}
	}
	t.Fatalf("voce %s non trovata", key)
	return nil
}

func TestRT83Impostazioni489(t *testing.T) {
	const id = "rt-rt83"
	img := rt83SynthImage()
	rt83Fab489(img)
	tb := settingsFor(id, img)
	if tb == nil || len(tb.Settings) != 37 {
		t.Fatal("numero di voci sbagliato, o nessuna tabella")
	}
	// nessuna voce tocca i byte di un'altra; ogni scelta si scrive e si rilegge,
	// e cambia solo i suoi bit
	used := map[int]byte{}
	keys := map[string]bool{}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		if keys[d.Key] {
			t.Errorf("chiave doppia %s", d.Key)
		}
		keys[d.Key] = true
		mine := map[int]byte{}
		if d.Type == "str" {
			for _, o := range d.Enc.Offs {
				mine[o] = 0xFF
			}
		} else {
			f := d.Enc.Fields[0]
			var mk byte
			for _, c := range f[1].(string) {
				mk = mk<<4 | byte(bytes.IndexRune([]byte("0123456789abcdef"), c))
			}
			mine[int(f[0].(float64))] = mk
		}
		for o, mk := range mine {
			if used[o]&mk != 0 {
				t.Errorf("%s: bit del byte %d già di un'altra voce", d.Key, o)
			}
			used[o] |= mk
		}
		vals := []string{"true", "false"}
		switch d.Type {
		case "list":
			vals = d.Options
		case "str":
			vals = []string{"123456"}
		}
		for _, v := range vals {
			mod := append([]byte{}, img...)
			if err := writeSetting(d, mod, v); err != nil {
				t.Fatalf("%s = %s: %v", d.Key, v, err)
			}
			if got, _ := readSetting(d, mod); got != v {
				t.Errorf("%s: scritto %s, riletto %s", d.Key, v, got)
			}
			for o, mk := range mine {
				mod[o] = mod[o]&^mk | img[o]&mk
			}
			if !bytes.Equal(mod, img) {
				t.Errorf("%s = %s: cambiati byte fuori dalla voce", d.Key, v)
			}
		}
	}
	// i valori di fabbrica letti con le voci nuove
	for k, want := range map[string]string{
		"keylong": "4", "keyys": "4", "keyyl": "0", "keybs": "5", "keybl": "0", "keyks": "0", "keykl": "0",
		"keyp1s": "0", "keyp1l": "6", "keyp2s": "0", "keyp2l": "0",
		"sndmode": "0", "sndmsg": "0", "sndkey": "true", "sndkeyvol": "13", "sndbatt": "true", "sndbattvol": "13",
		"hanggroup": "10", "hangpriv": "10", "logomode": "2", "radioname": "MyRadio", "logo1": "",
		"pwreadon": "true", "pwread": "655350", "pwwriteon": "true", "pwwrite": "655350",
	} {
		if got, err := readSetting(rt83Set489(t, tb, k), img); err != nil || got != want {
			t.Errorf("%s: di fabbrica %q (%v), atteso %q", k, got, err, want)
		}
	}
	// i byte scritti, uno per tipo di voce
	mod := append([]byte{}, img...)
	for _, kv := range [][2]string{{"keyp2s", "18"}, {"keylong", "31"}, {"sndkey", "false"}, {"sndkeyvol", "3"},
		{"hangpriv", "14"}, {"radioname", "IU0VYT"}, {"pwwrite", "000042"}, {"pwreadon", "false"}, {"logo2", "ciao"}} {
		if err := writeSetting(rt83Set489(t, tb, kv[0]), mod, kv[1]); err != nil {
			t.Fatalf("%s: %v", kv[0], err)
		}
	}
	if mod[117] != 25 || mod[107] != 31 || mod[91] != 0x03 || mod[107515] != 14 || mod[78] != 0 ||
		string(mod[50:66]) != "IU0VYT\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00" || string(mod[72:78]) != "000042" ||
		string(mod[107596:107601]) != "ciao\x00" || mod[71] != 1 || string(mod[79:85]) != "655350" {
		t.Fatalf("byte scritti: %d %d %02X %d %d %q %q", mod[117], mod[107], mod[91], mod[107515], mod[78], mod[50:66], mod[72:78])
	}
	// una password non di sei cifre non si scrive; il nome non supera i 15 caratteri
	for _, kv := range [][2]string{{"pwread", "12345"}, {"pwread", "12a456"}, {"pwwrite", ""}, {"radioname", "0123456789ABCDEF"}} {
		bad := append([]byte{}, img...)
		if err := writeSetting(rt83Set489(t, tb, kv[0]), bad, kv[1]); err == nil {
			t.Errorf("%s = %q accettato", kv[0], kv[1])
		}
	}
	if o := rt83Set489(t, tb, "keylong").ItOpts; o[0] != "0,0 s" || o[1] != "0,5 s" || o[31] != "15,5 s" {
		t.Errorf("elenco della pressione lunga %q", o)
	}
	if n := rt83KeyNames(); len(n) != len(rt83KeyVals) || len(n) != 19 {
		t.Errorf("funzioni dei tasti: %d nomi, %d valori", len(n), len(rt83KeyVals))
	}
}

// Controprova con i file di fabbrica del programma del costruttore
// (RT83_DAT=<cartella dei def*.dat>): ogni byte delle voci nuove è una scelta
// ammessa, e i byte presi a modello in rt83Fab489 sono quelli veri.
func TestRT83ImpostazioniFabbrica489(t *testing.T) {
	dir := os.Getenv("RT83_DAT")
	if dir == "" {
		t.Skip("RT83_DAT non impostata")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*def*.dat"))
	n := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil || len(raw) != rt83Size+48 {
			continue
		}
		n++
		img := raw[48:]
		tb := settingsFor("rt-rt83", img)
		if tb == nil {
			t.Fatalf("%s: nessuna tabella", f)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			v, err := readSetting(d, img)
			if err != nil {
				t.Errorf("%s: %s: %v", filepath.Base(f), d.Key, err)
				continue
			}
			mod := append([]byte{}, img...)
			if err := writeSetting(d, mod, v); err != nil || !bytes.Equal(mod, img) {
				t.Errorf("%s: %s = %q non si riscrive uguale (%v)", filepath.Base(f), d.Key, v, err)
			}
		}
		ref := make([]byte, rt83Size)
		rt83Fab489(ref)
		for _, r := range [][2]int{{50, 66}, {71, 85}, {87, 93}, {107, 118}, {107514, 107516}, {107580, 107581}} {
			if !bytes.Equal(ref[r[0]:r[1]], img[r[0]:r[1]]) {
				t.Errorf("%s: byte %d-%d diversi dal modello della prova", filepath.Base(f), r[0], r[1])
			}
		}
	}
	if n == 0 {
		t.Skip("nessun file di fabbrica in RT83_DAT")
	}
}

// dal programma, come dall'interfaccia: lettura via cavo, le voci nuove nei
// loro gruppi, modifica di una voce per tipo, scrittura; nella radio simulata
// cambiano solo i byte di quelle voci
func TestRT83API489(t *testing.T) {
	rt83Fast(t)
	fw := verifyFirstWait
	verifyFirstWait = 10 * time.Millisecond
	defer func() { verifyFirstWait = fw }()
	const id = "rt-rt83"
	m := genByID[id]
	c := newAPIClient(t)
	base := rt83SynthImage()
	rt83Fab489(base)
	emu := rt83Fam{}.emu(m, base).(*rt83Emu)
	emu.echo = true
	rt83Port(t, emu)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": id, "port": "COM7"})
	st, _ := c.wait("")
	if st["state"] != "done" {
		t.Fatalf("lettura: %v", st["error"])
	}
	rd := chansFrom(t, st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"])
	s := c.must("radio/settings", map[string]string{"kind": id})
	groups, _ := s["groups"].([]interface{})
	seen := map[string]int{}
	for _, g := range groups {
		gm := g.(map[string]interface{})
		items, _ := gm["items"].([]interface{})
		seen[gm["name"].(string)] = len(items)
	}
	want := map[string]int{"Funzionamento": 10, "Tasti laterali": 11, "Suoni": 8, "Nome e accensione": 4, "Password": 4}
	for g, n := range want {
		if seen[g] != n {
			t.Errorf("gruppo %q: %d voci, attese %d (gruppi visti: %d)", g, seen[g], n, len(seen))
		}
	}
	if t.Failed() {
		t.FailNow()
	}
	c.must("radio/settings/set", map[string]interface{}{"kind": id, "values": map[string]string{
		"keybl": "9", "sndbattvol": "5", "radioname": "IU0VYT", "pwread": "123456", "logomode": "1", "logo1": "CIAO"}})
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": id, "port": "COM7", "channels": rd, "backup": true, "verify": true})
	st, _ = c.wait("")
	if st["state"] != "done" {
		t.Fatalf("scrittura: %v", st["error"])
	}
	got := emu.image()
	exp := append([]byte{}, base...)
	exp[110] = 12 // scansione
	exp[92] = 0x85
	copy(exp[50:66], "IU0VYT\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")
	copy(exp[79:], "123456")
	exp[107580] = 1
	copy(exp[107581:], "CIAO")
	for i := range exp {
		if got[i] != exp[i] {
			t.Fatalf("radio simulata: byte %d = %02X, atteso %02X", i, got[i], exp[i])
		}
	}
}
