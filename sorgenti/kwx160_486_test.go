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

// 4.86: tasti dei TK-7160 / TK-8160. Senza CHIRP: ogni funzione di ogni tasto
// si scrive e si rilegge, e cambia solo il byte di quel tasto.
func TestKwx160TastiScrittura486(t *testing.T) {
	for id, tb := range kwx160SetTables {
		if len(tb.Settings) != 9 {
			t.Fatalf("%s: %d voci invece di 9", id, len(tb.Settings))
		}
		base := bytes.Repeat([]byte{0xA5}, 0x4000)
		copy(base[kwx160KeysAt:], []byte{42, 2, 5, 6, 3, 18, 19, 40, 41})
		seen := map[string]bool{}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			if seen[d.Key] {
				t.Fatalf("%s: voce %s ripetuta", id, d.Key)
			}
			seen[d.Key] = true
			if len(d.Options) != len(kwx160KeyFuncs) || len(d.Enc.Table) != len(d.Options) {
				t.Fatalf("%s %s: scelte e valori non corrispondono", id, d.Key)
			}
			if _, err := readSetting(d, base); err != nil {
				t.Fatalf("%s %s: %v", id, d.Key, err)
			}
			for n, o := range d.Options {
				img := append([]byte(nil), base...)
				if err := writeSetting(d, img, o); err != nil {
					t.Fatalf("%s %s = %s: %v", id, d.Key, o, err)
				}
				got, err := readSetting(d, img)
				if err != nil || got != o {
					t.Fatalf("%s %s: scritto %q, riletto %q (%v)", id, d.Key, o, got, err)
				}
				diff := 0
				for k := range img {
					if img[k] != base[k] {
						diff++
						if k < kwx160KeysAt || k >= kwx160KeysAt+9 || img[k] != kwx160KeyFuncs[n].v {
							t.Fatalf("%s %s = %s: cambiato il byte 0x%X in %02X", id, d.Key, o, k, img[k])
						}
					}
				}
				if diff > 1 {
					t.Fatalf("%s %s = %s: %d byte cambiati", id, d.Key, o, diff)
				}
			}
		}
		// un valore fuori elenco non si inventa
		bad := append([]byte(nil), base...)
		bad[kwx160KeysAt] = 7
		if v, err := readSetting(&tb.Settings[4], bad); err == nil {
			t.Fatalf("%s: valore 7 letto come %q", id, v)
		}
	}
}

// Con CHIRP: i nove tasti letti dall'immagine di prova sono quelli che mostra
// CHIRP (che li legge ma non li scrive).
func TestKwx160Tasti486(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostato")
	}
	py := filepath.Join("verifica", "chirp", "chirpsettings.py")
	done := 0
	for _, id := range []string{"kw-tk7160k", "kw-tk7160m", "kw-tk8160k", "kw-tk8160m"} {
		m := genByID[id]
		p := filepath.Join(dir, "tests", "images", "Kenwood_"+m.Model+".img")
		if _, err := os.Stat(p); err != nil {
			continue // CHIRP ha l'immagine di prova di un solo modello
		}
		img := chirpImageFor(t, m)
		cmd := exec.Command("python3", py, "values", m.RClass, img)
		cmd.Env = append(os.Environ(), "CHIRP_DIR="+dir)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		var want map[string]interface{}
		if err := json.Unmarshal(out, &want); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(img)
		if err != nil {
			t.Fatal(err)
		}
		tb := settingsFor(id, data)
		if tb == nil {
			t.Fatalf("%s: nessuna tabella", id)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			got, err := readSetting(d, data)
			if err != nil {
				t.Fatalf("%s %s: %v", id, d.Key, err)
			}
			if w, ok := want[d.Key].(string); !ok || w != got {
				t.Fatalf("%s %s: letto %q, CHIRP %v", id, d.Key, got, want[d.Key])
			}
		}
		done++
	}
	if done == 0 {
		t.Fatal("nessuna immagine di prova trovata")
	}
}
