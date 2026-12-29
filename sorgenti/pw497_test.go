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
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestPassword497: le voci nuove leggono e scrivono i byte della scheda dei fatti
// (scritti qui a mano) e rifiutano i valori non ammessi.
func TestPassword497(t *testing.T) {
	for _, c := range []struct {
		id, key  string
		off      int
		val      string
		want     []byte
		empty    []byte
		bad      []string
		wantRead string
	}{
		{"ys-vx6", "password", 0x014E, "1A9F", []byte{1, 10, 9, 15}, []byte{0xFF, 0xFF, 0xFF, 0xFF}, []string{"12345", "12G4", "12 4", "1a9f", "42", "1"}, "1A9F"},
		{"ys-ft2900", "passwd", 0x00D0, "07", []byte{0, 7, 0xFF, 0xFF}, []byte{0xFF, 0xFF, 0xFF, 0xFF}, []string{"12345", "1Z"}, "07"},
		{"ys-ft70d", "password_digits", 0x0496, "4071", []byte{4, 0, 7, 1}, []byte{0xFF, 0xFF, 0xFF, 0xFF}, []string{"407", "40712", "40A1", "4"}, "4071"},
		{"at-778uv", "password.digits", 0x3240, "0425", []byte{'0', '4', '2', '5', 0, 0}, make([]byte, 6), []string{"1234567", "12a4", "1 2"}, "0425"},
		{"yed-ycm04vus", "password.digits", 0x3240, "987654", []byte("987654"), make([]byte, 6), []string{"1234567", "12-4"}, "987654"},
		{"bc-bcm220", "progpw", 0x0002, "Ab12", []byte{'A', 'b', '1', '2', 0, 0, 0, 0, 0, 0}, make([]byte, 10), []string{"12345678901", "a b", "pàss"}, "Ab12"},
	} {
		m := genByID[c.id]
		if m == nil {
			t.Fatalf("%s: scheda assente", c.id)
		}
		img := make([]byte, genMinSize(m))
		if len(img) < c.off+16 { // mappa più corta dell'immagine vera (famiglia AT-778UV: 12960 byte)
			img = make([]byte, 0x10000)
		}
		copy(img[c.off:], c.empty)
		before := len(chirpSettings()[m.RClass].Settings)
		tb := settingsFor(c.id, img)
		if tb == nil || len(tb.Settings) != before+len(pw497.ids[c.id]) {
			t.Fatalf("%s: tabella %v, attese %d voci", c.id, tb != nil, before+len(pw497.ids[c.id]))
		}
		d := pw496Def(t, c.id, c.key, img)
		if v, err := readSetting(d, img); err != nil || v != "" {
			t.Errorf("%s: password assente letta %q (%v)", c.id, v, err)
		}
		old := append([]byte(nil), img...)
		if err := writeSetting(d, img, c.val); err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		if !bytes.Equal(img[c.off:c.off+len(c.want)], c.want) {
			t.Errorf("%s: scritto % X, atteso % X", c.id, img[c.off:c.off+len(c.want)], c.want)
		}
		copy(old[c.off:], c.want)
		if !bytes.Equal(old, img) {
			t.Errorf("%s: toccati altri byte", c.id)
		}
		if v, _ := readSetting(d, img); v != c.wantRead {
			t.Errorf("%s: riletto %q", c.id, v)
		}
		for _, bad := range c.bad {
			if writeSetting(d, img, bad) == nil {
				t.Errorf("%s: accettata %q", c.id, bad)
			}
		}
		if !bytes.Equal(old, img) {
			t.Errorf("%s: un valore rifiutato ha cambiato la memoria", c.id)
		}
		if err := writeSetting(d, img, ""); err != nil || !bytes.Equal(img[c.off:c.off+len(c.empty)], c.empty) {
			t.Errorf("%s: password tolta: %v, % X", c.id, err, img[c.off:c.off+len(c.empty)])
		}
	}
	// FT-70D: interruttore nel bit 0 di 0x04EC, gli altri bit restano
	img := make([]byte, 65227)
	img[0x04EC] = 0x02
	u := pw496Def(t, "ys-ft70d", "use_passwd", img)
	if v, _ := readSetting(u, img); v != "false" {
		t.Errorf("FT-70D: interruttore %q", v)
	}
	if err := writeSetting(u, img, "true"); err != nil || img[0x04EC] != 0x03 {
		t.Errorf("FT-70D: interruttore %v, %#x", err, img[0x04EC])
	}
}

// TestPassword497Chirp: le stesse scritture fatte da CHIRP danno la stessa memoria.
func TestPassword497Chirp(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostato")
	}
	py := filepath.Join("verifica", "chirp", "chirpsettings.py")
	for _, c := range []struct{ id, ours, theirs, val string }{
		{"ys-vx6", "password", "password", "1A9F"},
		{"ys-ft2900", "passwd", "passwd", "07C"},
		{"ys-ft70d", "password_digits", "password_digits", "4071"},
		{"bc-bcm220", "progpw", "settings_password", "Ab12xyz"},
		{"at-778uv", "password.digits", "password.digits", "0425"},
		{"rt-rt95", "password.digits", "password.digits", "7"},
		{"crt-micronuv", "password.digits", "password.digits", "135790"},
		{"mid-dbr2500", "password.digits", "password.digits", "0425"},
	} {
		m := genByID[c.id]
		t.Run(c.id+"/"+c.val, func(t *testing.T) {
			tmp := t.TempDir()
			run := func(args ...string) {
				cmd := exec.Command("python3", append([]string{py}, args...)...)
				cmd.Env = append(os.Environ(), "CHIRP_DIR="+dir)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("chirpsettings %v: %v\n%s", args, err, out)
				}
			}
			bp := filepath.Join(tmp, "base.img")
			run("base", m.RClass, chirpImageFor(t, m), bp)
			base, _ := os.ReadFile(bp)
			ch, _ := json.Marshal(map[string]string{c.theirs: c.val})
			cp, op := filepath.Join(tmp, "c.json"), filepath.Join(tmp, "o.img")
			os.WriteFile(cp, ch, 0o644)
			run("apply", m.RClass, bp, cp, op)
			want, _ := os.ReadFile(op)
			if bytes.Equal(want, base) {
				t.Fatalf("%s: CHIRP non ha cambiato niente", c.theirs)
			}
			img := append([]byte(nil), base...)
			if err := writeSetting(pw496Def(t, c.id, c.ours, img), img, c.val); err != nil {
				t.Fatal(err)
			}
			if len(img) != len(want) {
				t.Fatalf("lunghezza diversa da CHIRP")
			}
			for k := range img {
				if img[k] != want[k] {
					t.Fatalf("diverso da CHIRP a %#x (qui %#x, CHIRP %#x)", k, img[k], want[k])
				}
			}
		})
	}
}
