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

// pw496Def: la voce key della tabella della scheda id sulla memoria img
func pw496Def(t *testing.T, id, key string, img []byte) *setDef {
	tb := settingsFor(id, img)
	if tb == nil {
		t.Fatalf("%s: nessuna tabella", id)
	}
	for i := range tb.Settings {
		if tb.Settings[i].Key == key {
			return &tb.Settings[i]
		}
	}
	t.Fatalf("%s: manca la voce %s", id, key)
	return nil
}

// TestPassword496: le voci nuove ci sono, leggono e scrivono i byte giusti e
// rifiutano una password di lunghezza diversa o con caratteri non ammessi.
func TestPassword496(t *testing.T) {
	type tc struct {
		id         string
		size       int
		mode, rset int
		base       byte
	}
	for _, c := range []tc{
		{"wx-kguvd1p", 0x2000, 0x0E4A, 0x0E50, 0}, {"wx-kguv6", 0x2000, 0x0F4A, 0x0F50, 0}, {"wx-kguv8d", 0x8000, 0x0822, 0x0828, '0'},
		{"wx-kguv9dplus", 0x8000, 0x48, 0x40, '0'}, {"wx-kguv9px", 0x8000, 0x48, 0x40, '0'}, {"wx-kguv9gx", 0x8000, 0x48, 0x40, '0'},
		{"wx-kguv9k", 0x8000, 0x48, 0x40, '0'}, {"wx-kguv9gpro", 0x8000, 0x48, 0x40, '0'},
	} {
		if genByID[c.id] == nil {
			t.Fatalf("%s: scheda assente", c.id)
		}
		img := make([]byte, c.size)
		for k := 0; k < 6; k++ {
			img[c.mode+k], img[c.rset+k] = c.base, c.base
		}
		before := len(chirpSettings()[genByID[c.id].RClass].Settings)
		if n := len(settingsFor(c.id, img).Settings); n != before+2 {
			t.Errorf("%s: %d voci, attese %d", c.id, n, before+2)
		}
		for _, x := range []struct {
			key string
			off int
		}{{"pw_mode", c.mode}, {"pw_reset", c.rset}} {
			d := pw496Def(t, c.id, x.key, img)
			if v, err := readSetting(d, img); err != nil || v != "000000" {
				t.Errorf("%s %s: letto %q (%v)", c.id, x.key, v, err)
			}
			if d.RO != (c.id == "wx-kguv8d") {
				t.Errorf("%s %s: sola lettura = %v", c.id, x.key, d.RO)
			}
			if d.RO {
				continue
			}
			old := append([]byte(nil), img...)
			if err := writeSetting(d, img, "135790"); err != nil {
				t.Fatalf("%s %s: %v", c.id, x.key, err)
			}
			want := []byte{1, 3, 5, 7, 9, 0}
			for k := range want {
				want[k] += c.base
			}
			if !bytes.Equal(img[x.off:x.off+6], want) {
				t.Errorf("%s %s: scritto % X", c.id, x.key, img[x.off:x.off+6])
			}
			copy(old[x.off:], want)
			if !bytes.Equal(old, img) {
				t.Errorf("%s %s: toccati altri byte", c.id, x.key)
			}
			for _, bad := range []string{"", "12345", "1234567", "12a456", "12 456"} {
				if writeSetting(d, img, bad) == nil {
					t.Errorf("%s %s: accettata %q", c.id, x.key, bad)
				}
			}
			if v, _ := readSetting(d, img); v != "135790" {
				t.Errorf("%s %s: riletto %q", c.id, x.key, v)
			}
		}
	}
	for _, id := range []string{"ys-ft4xr", "ys-ft4xe", "ys-ft4vr", "ys-ft65r", "ys-ft65e", "ys-ft25r", "ys-ft65r-s3", "ys-ft65e-s3", "ys-ft25r-s3"} {
		if genByID[id] == nil {
			t.Fatalf("%s: scheda assente", id)
		}
		img := make([]byte, 8528)
		copy(img[0x2031:], "----")
		d, u := pw496Def(t, id, "passwd", img), pw496Def(t, id, "use_passwd", img)
		if v, err := readSetting(d, img); err != nil || v != "" {
			t.Errorf("%s: password mai scritta letta %q (%v)", id, v, err)
		}
		if err := writeSetting(d, img, "4071"); err != nil || string(img[0x2031:0x2035]) != "4071" {
			t.Errorf("%s: %v, % X", id, err, img[0x2031:0x2035])
		}
		if writeSetting(d, img, "407") == nil || writeSetting(d, img, "40x1") == nil {
			t.Errorf("%s: accettata una password non valida", id)
		}
		if v, _ := readSetting(u, img); v != "false" {
			t.Errorf("%s: interruttore %q", id, v)
		}
		if err := writeSetting(u, img, "true"); err != nil || img[0x2030] != 1 {
			t.Errorf("%s: interruttore %v, %#x", id, err, img[0x2030])
		}
	}
}

// TestPassword496Chirp: stesse scritture fatte da CHIRP (dove CHIRP ha una voce
// singola che cambia la memoria: famiglia KG-UV9 e famiglia FT-4).
func TestPassword496Chirp(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostato")
	}
	py := filepath.Join("verifica", "chirp", "chirpsettings.py")
	for _, c := range []struct {
		id   string
		keys map[string]string // voce nostra -> voce di CHIRP
		val  string
	}{
		{"wx-kguv9dplus", map[string]string{"pw_mode": "passwords.mode_sw", "pw_reset": "passwords.reset"}, "135790"},
		{"wx-kguv9px", map[string]string{"pw_mode": "passwords.mode_sw", "pw_reset": "passwords.reset"}, "135790"},
		{"wx-kguv9gx", map[string]string{"pw_mode": "passwords.mode_sw", "pw_reset": "passwords.reset"}, "135790"},
		{"wx-kguv9k", map[string]string{"pw_mode": "passwords.mode_sw", "pw_reset": "passwords.reset"}, "135790"},
		{"wx-kguv9gpro", map[string]string{"pw_mode": "passwords.mode_sw", "pw_reset": "passwords.reset"}, "135790"},
		// FT-65 e FT-25 hanno lo stesso driver di CHIRP (ft4.py); nelle loro immagini di
		// prova la password è «----» e CHIRP non crea la voce: il confronto si fa
		// sulla FT-4XR, che ne ha una
		{"ys-ft4xr", map[string]string{"passwd": "passwd"}, "4071"},
	} {
		m := genByID[c.id]
		t.Run(c.id, func(t *testing.T) {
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
			for ours, theirs := range c.keys {
				ch, _ := json.Marshal(map[string]string{theirs: c.val})
				cp, op := filepath.Join(tmp, "c.json"), filepath.Join(tmp, "o.img")
				os.WriteFile(cp, ch, 0o644)
				run("apply", m.RClass, bp, cp, op)
				want, _ := os.ReadFile(op)
				if bytes.Equal(want, base) {
					t.Fatalf("%s: CHIRP non ha cambiato niente", theirs)
				}
				img := append([]byte(nil), base...)
				if err := writeSetting(pw496Def(t, c.id, ours, img), img, c.val); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(img, want) {
					for k := range img {
						if k < len(want) && img[k] != want[k] {
							t.Fatalf("%s: diverso da CHIRP a %#x (qui %#x, CHIRP %#x)", ours, k, img[k], want[k])
						}
					}
					t.Fatalf("%s: lunghezza diversa da CHIRP", ours)
				}
			}
		})
	}
}
