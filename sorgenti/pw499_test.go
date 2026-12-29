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

// TestPassword499: password di accensione dei TM-D710 in modo clone; byte attesi scritti
// a mano dalla scheda dei fatti (settings499.go)
func TestPassword499(t *testing.T) {
	for _, id := range []string{"kw-tmd710-clone", "kw-tmd710g-clone"} {
		m := genByID[id]
		img := bytes.Repeat([]byte{0xFF}, tmd710o(m).size)
		img[d710PwOnOff] = 0
		before := len(chirpSettings()[m.RClass].Settings)
		if tb := settingsFor(id, img); tb == nil || len(tb.Settings) != before+2 {
			t.Fatalf("%s: tabella senza le voci nuove", id)
		}
		pw, on := pw496Def(t, id, "block1_pswd", img), pw496Def(t, id, "block1_pwdon", img)
		after := m.Fam.(interface{ afterSettings([]byte) }).afterSettings
		if v, err := readSetting(pw, img); err != nil || v != "" {
			t.Fatalf("%s: password assente letta %q (%v)", id, v, err)
		}
		// richiesta accesa senza password: si spegne da sola
		if err := writeSetting(on, img, "true"); err != nil || img[d710PwOnOff] != 1 {
			t.Fatalf("%s: interruttore %v, %02X", id, err, img[d710PwOnOff])
		}
		after(img)
		if img[d710PwOnOff] != 0 {
			t.Fatalf("%s: richiesta rimasta accesa senza password", id)
		}
		old := append([]byte{}, img...)
		if err := writeSetting(pw, img, "5412"); err != nil {
			t.Fatal(err)
		}
		copy(old[d710PwOff:], []byte{'5', '4', '1', '2', 0xFF, 0xFF})
		if !bytes.Equal(old, img) {
			t.Fatalf("%s: scritto % X", id, img[d710PwOff:d710PwOff+d710PwLen])
		}
		_ = writeSetting(on, img, "true")
		after(img)
		if v, _ := readSetting(on, img); img[d710PwOnOff] != 1 || v != "true" {
			t.Fatalf("%s: con la password la richiesta deve restare accesa", id)
		}
		if v, _ := readSetting(pw, img); v != "5412" {
			t.Fatalf("%s: riletto %q", id, v)
		}
		if err := writeSetting(pw, img, "123451"); err != nil || !bytes.Equal(img[d710PwOff:d710PwOff+d710PwLen], []byte("123451")) {
			t.Fatalf("%s: sei cifre: %v", id, err)
		}
		for _, bad := range []string{"1234512", "1206", "12a4", "1 2", "9"} {
			if writeSetting(pw, img, bad) == nil {
				t.Errorf("%s: accettata %q", id, bad)
			}
		}
		if err := writeSetting(pw, img, ""); err != nil {
			t.Fatal(err)
		}
		after(img)
		if !bytes.Equal(img[d710PwOff:d710PwOff+d710PwLen], bytes.Repeat([]byte{0xFF}, 6)) || img[d710PwOnOff] != 0 {
			t.Fatalf("%s: password tolta: % X, interruttore %02X", id, img[d710PwOff:d710PwOff+d710PwLen], img[d710PwOnOff])
		}
	}
}

// TestPasswordValore499: il valore delle password di accensione di K6 e RT-880G
func TestPasswordValore499(t *testing.T) {
	m := genByID["bf-k6"]
	img := make([]byte, 0x8400)
	before := len(chirpSettings()[m.RClass].Settings)
	if tb := settingsFor(m.ID, img); tb == nil || len(tb.Settings) != before+1 {
		t.Fatalf("K6: tabella senza la voce nuova")
	}
	d := pw496Def(t, m.ID, "settings.pwronpwd", img)
	if v, err := readSetting(d, img); err != nil || v != "000000" {
		t.Fatalf("K6: letto %q (%v)", v, err)
	}
	for _, c := range []struct {
		val  string
		want []byte
	}{{"012345", []byte{0x01, 0x23, 0x45}}, {"907", []byte{0x90, 0x7F, 0xFF}}, {"4", []byte{0x4F, 0xFF, 0xFF}}, {"", []byte{0xFF, 0xFF, 0xFF}}} {
		old := append([]byte{}, img...)
		if err := writeSetting(d, img, c.val); err != nil {
			t.Fatalf("K6 %q: %v", c.val, err)
		}
		copy(old[k6PwOff:], c.want)
		if !bytes.Equal(old, img) {
			t.Fatalf("K6 %q: scritto % X", c.val, img[k6PwOff:k6PwOff+3])
		}
		if v, err := readSetting(d, img); err != nil || v != c.val {
			t.Fatalf("K6 %q: riletto %q (%v)", c.val, v, err)
		}
	}
	for _, bad := range []string{"1234567", "12A4", "1 2"} {
		if writeSetting(d, img, bad) == nil {
			t.Errorf("K6: accettata %q", bad)
		}
	}
	m = genByID["rtl-rt880g"]
	img = bytes.Repeat([]byte{0xFF}, 0xD6C00)
	before = len(chirpSettings()[m.RClass].Settings)
	if tb := settingsFor(m.ID, img); tb == nil || len(tb.Settings) != before+1 {
		t.Fatalf("RT-880G: tabella senza la voce nuova")
	}
	d = pw496Def(t, m.ID, "startup_password", img)
	if v, err := readSetting(d, img); err != nil || v != "" {
		t.Fatalf("RT-880G: letto %q (%v)", v, err)
	}
	old := append([]byte{}, img...)
	if err := writeSetting(d, img, "0425"); err != nil {
		t.Fatal(err)
	}
	copy(old[rt880PwOff:], "0425")
	if v, _ := readSetting(d, img); !bytes.Equal(old, img) || v != "0425" {
		t.Fatalf("RT-880G: scritto % X, riletto %q", img[rt880PwOff:rt880PwOff+16], v)
	}
	if err := writeSetting(d, img, "1234567890123456"); err != nil || string(img[rt880PwOff:rt880PwOff+16]) != "1234567890123456" {
		t.Fatalf("RT-880G: sedici cifre: %v", err)
	}
	for _, bad := range []string{"12345678901234567", "12a4", "1*2"} {
		if writeSetting(d, img, bad) == nil {
			t.Errorf("RT-880G: accettata %q", bad)
		}
	}
	if err := writeSetting(d, img, ""); err != nil || !bytes.Equal(img[rt880PwOff:rt880PwOff+16], bytes.Repeat([]byte{0xFF}, 16)) {
		t.Fatalf("RT-880G: password tolta: %v, % X", err, img[rt880PwOff:rt880PwOff+16])
	}
}

// TestPassword499Chirp: le stesse scritture fatte da CHIRP danno la stessa memoria, e la
// password dell'immagine di prova della TM-D710G si legge come la mostra CHIRP
func TestPassword499Chirp(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostato")
	}
	py := filepath.Join("verifica", "chirp", "chirpsettings.py")
	for _, c := range []struct{ id, key, val string }{
		{"kw-tmd710-clone", "block1_pswd", "5412"},
		{"kw-tmd710-clone", "block1_pswd", "123451"},
		{"kw-tmd710g-clone", "block1_pswd", "3"},
		{"kw-tmd710g-clone", "block1_pswd", ""},
		{"kw-tmd710-clone", "block1_pwdon", "true"},
		{"bf-k6", "settings.pwronpwd", "012345"},
		{"bf-k6", "settings.pwronpwd", "907"},
		{"rtl-rt880g", "startup_password", "0425"},
		{"rtl-rt880g", "startup_password", ""},
	} {
		m := genByID[c.id]
		t.Run(c.id+"/"+c.key+"="+c.val, func(t *testing.T) {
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
			var cv interface{} = c.val
			if c.key == "block1_pwdon" {
				cv = true
			}
			ch, _ := json.Marshal(map[string]interface{}{c.key: cv})
			cp, op := filepath.Join(tmp, "c.json"), filepath.Join(tmp, "o.img")
			os.WriteFile(cp, ch, 0o644)
			run("apply", m.RClass, bp, cp, op)
			want, _ := os.ReadFile(op)
			if bytes.Equal(want, base) {
				t.Fatalf("%s: CHIRP non ha cambiato niente", c.key)
			}
			img := append([]byte(nil), base...)
			if err := writeSetting(pw496Def(t, c.id, c.key, img), img, c.val); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(img, want) {
				for k := range img {
					if img[k] != want[k] {
						t.Fatalf("diverso da CHIRP a %#x (qui %#x, CHIRP %#x)", k, img[k], want[k])
					}
				}
			}
		})
	}
	// l'immagine di prova della TM-D710G ha la password «54121»
	m := genByID["kw-tmd710g-clone"]
	b, err := os.ReadFile(chirpImageFor(t, m))
	if err != nil {
		t.Fatal(err)
	}
	mem, _ := splitImg(b)
	if v, err := readSetting(pw496Def(t, m.ID, "block1_pswd", mem), mem); err != nil || v != "54121" {
		t.Fatalf("TM-D710G: password dell'immagine di prova letta %q (%v)", v, err)
	}
}
