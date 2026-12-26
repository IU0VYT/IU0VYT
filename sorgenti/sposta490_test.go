//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// memoria di prova del modello: l'immagine di CHIRP se c'è, altrimenti quella generale
func sposta490Base(t *testing.T, m *genModel) []byte {
	if !m.NoChirp && chirpExtraClass[m.RClass] == "" {
		var img []byte
		t.Run("immagine", func(s *testing.T) {
			p := chirpImageFor(s, m)
			b, err := os.ReadFile(p)
			if err != nil {
				s.Skip(err)
			}
			img = stripChirpMeta(b)
		})
		return img
	}
	if m.NoChirp {
		return noChirpBaseOr(t, m)
	}
	return nil
}

func stripChirpMeta(b []byte) []byte {
	if i := strings.Index(string(b), "\x00\xffchirp\xeeimg\x00\x01"); i >= 0 {
		return append([]byte{}, b[:i]...)
	}
	return append([]byte{}, b...)
}

// TestSpostaCanaliImpostazioni490 (4.90): spostare un canale (dati grezzi compresi) non deve
// cambiare le impostazioni della radio. In alcune famiglie (Retevis RT21 e seguenti) gli
// ultimi tre byte del canale sono impostazioni della radio, non del canale: fino alla 4.89 si
// spostavano con il canale. La prova passa tutti i modelli con le impostazioni.
func TestSpostaCanaliImpostazioni490(t *testing.T) {
	chirpDir(t)
	n := 0
	for _, m := range genModels {
		m := m
		t.Run(m.ID, func(t *testing.T) {
			img := sposta490Base(t, m)
			if img == nil {
				t.Skip("nessuna memoria di prova")
			}
			tb := settingsFor(m.ID, img)
			if tb == nil {
				t.Skip("senza impostazioni")
			}
			// valori diversi da quelli dell'immagine, così uno spostamento si vede
			for i := range tb.Settings {
				d := &tb.Settings[i]
				v, err := readSetting(d, img)
				if err != nil {
					continue
				}
				keep := append([]byte{}, img...)
				switch {
				case d.Type == "bool":
					v = map[string]string{"true": "false", "false": "true"}[v]
				case d.Type == "list" && len(d.Options) > 1:
					k := (i*7 + 1) % len(d.Options)
					if d.Options[k] == v {
						k = (k + 1) % len(d.Options)
					}
					v = d.Options[k]
				default:
					continue
				}
				if writeSetting(d, img, v) != nil {
					img = keep
				}
			}
			chs := genChans(m, img)
			var used []int
			for i, c := range chs {
				if c != nil {
					used = append(used, i)
				}
			}
			tried := 0
			check := func(what string, sw []*Chan) bool {
				out, err := genWrite(m, img, sw, nil)
				if err != nil {
					return true
				}
				tried++
				var bad []string
				for i := range tb.Settings {
					d := &tb.Settings[i]
					if strings.HasSuffix(d.Key, "w_chan") {
						continue // canale in uso: se è quello cancellato passa a un altro, come in CHIRP
					}
					v0, e0 := readSetting(d, img)
					v1, e1 := readSetting(d, out)
					if e0 == nil && (e1 != nil || v0 != v1) {
						bad = append(bad, fmt.Sprintf("%s: %.20q → %.20q", d.Key, v0, v1))
					}
				}
				if len(bad) > 6 {
					bad = append(bad[:6], "…")
				}
				if len(bad) > 0 {
					t.Errorf("%s: %s", what, strings.Join(bad, "; "))
				}
				return len(bad) == 0
			}
			for k := 0; k < len(used) && k < 40; k++ {
				sw := append([]*Chan{}, chs...)
				sw[used[k]] = nil
				if !check(fmt.Sprintf("canale %d cancellato", used[k]+m.First), sw) {
					break
				}
			}
			for k := 1; k < len(used) && k < 40; k++ {
				a, b := used[k/2], used[len(used)-1-k/3]
				if a == b || chanEqual(chs[a], chs[b]) {
					continue
				}
				sw := append([]*Chan{}, chs...)
				sw[a], sw[b] = sw[b], sw[a]
				if !check(fmt.Sprintf("canali %d e %d scambiati", a+m.First, b+m.First), sw) {
					break
				}
			}
			if tried == 0 {
				t.Skip("nessuna coppia di canali da scambiare")
			}
			n++
		})
	}
	t.Logf("%d modelli", n)
}
