// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.72: impostazioni della BJ-8300 con il firmware TEMPRA.
//
// La tabella di base (classe «BJ8300» di settings_chirp.json) viene dal modulo
// dell'autore per CHIRP, passato da chirpsettings.py: da lì sono state tolte le
// voci di taratura (correzione del quarzo, frequenza PWM della luce, guadagno
// del modem), il guadagno del microfono (l'ordine delle scelte dipende dalla
// taratura della singola radio) e i byte delle somme di controllo, che si
// rifanno qui (tempraFam.afterSettings).
//
// A quella tabella si aggiungono, per ogni banco, il nome e i tre interruttori
// «attivo sull'ascolto A / B / C» (testata e record dei banchi, drv_tempra.go).
// Le voci che vivono nei record di TEMPRA esistono solo nei file letti con
// questa scheda; un record che la radio non ha mai scritto viene prima reso
// valido con i valori predefiniti (tpMaterialize).

import (
	"fmt"
	"sync"
)

var (
	tpSetOnce sync.Once
	tpSetTab  *setTable
)

func tpSettings() *setTable {
	tpSetOnce.Do(func() {
		base := chirpSettings()["BJ8300"]
		if base == nil {
			return
		}
		t := &setTable{Class: base.Class, Size: base.Size, Source: "modulo dell'autore di TEMPRA per CHIRP (solo i fatti)"}
		t.Settings = append(t.Settings, base.Settings...)
		cm := map[string]int{}
		charset := ""
		for c := 32; c < 127; c++ {
			cm[string(rune(c))] = c
			charset += string(rune(c))
		}
		pad := 0
		for n := 0; n < tpBanks; n++ {
			group := fmt.Sprintf("Banchi/Banco %d", n+1)
			offs := make([]int, tpNameLen)
			for i := range offs {
				offs[i] = tpBankOff(n) + 4 + i
			}
			t.Settings = append(t.Settings, setDef{Key: fmt.Sprintf("bank_%d_name", n+1), Group: group, Label: "Nome", ItLabel: "Nome",
				Type: "str", MaxLen: tpNameLen, Charset: charset, Enc: &setEnc{Kind: "str", Offs: offs, Map: cm, Pad: &pad}})
			for w, lbl := range []string{"Attivo sull'ascolto A", "Attivo sull'ascolto B", "Attivo sull'ascolto C"} {
				off, bit := tpBlobBase+tpWatchMaskAt[w]+n/8, byte(1)<<uint(n%8)
				zero, one := "00", fmt.Sprintf("%02x", bit)
				t.Settings = append(t.Settings, setDef{Key: fmt.Sprintf("bank_%d_enabled%s", n+1, []string{"", "_b", "_c"}[w]), Group: group, Label: lbl, ItLabel: lbl,
					Type: "bool", Enc: &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(off), one}}, Table: []*string{&zero, &one}}})
			}
		}
		tpSetTab = t
	})
	return tpSetTab
}

// tpCanon: i byte delle impostazioni proprie di TEMPRA portati nella forma che
// TEMPRA stesso scrive. Molte voci sono tenute come «segno + valore» in byte che
// il firmware di serie non usa: senza il segno (radio dove la voce non è mai
// stata cambiata, o dopo un ripristino di fabbrica) la radio usa il valore
// predefinito, e qui il byte diventa segno + valore predefinito. Il significato
// per la radio non cambia; così ogni voce si legge e si scrive per intero.
//
//	0x9022 soglia della scansione: 0xD0 + 0-8 (predefinito S1)
//	0x9031 «noise gate»: 0xE8 + 0-4 (predefinito 1)
//	0x9032 riduzione del rumore: 0-4 (predefinito 1)
//	0x9034 espansore e de-enfasi: 0xC0 + de-enfasi spenta (bit 2) + livello (bit 0-1)
//	0x9035 compressore: 0-3 (predefinito 0); 0x9036 AGC del microfono: 0-1 (0)
//	0x9039 luminosità: 0-4 (0)
//	0x903A, 0x903C equalizzatori: 10 nei bit 7-6, acuti nei bit 5-3, bassi nei bit 2-0
//	0x903F decodifica APRS: 0xB1 spenta, 0xB0 accesa (predefinita)
func tpCanon(img []byte) {
	if len(img) < 0x9040 {
		return
	}
	if b := img[0x9022]; b < 0xD0 || b > 0xD8 {
		img[0x9022] = 0xD0
	}
	if b := img[0x9031]; b&0xF8 != 0xE8 || b&7 > 4 {
		img[0x9031] = 0xE9
	}
	if img[0x9032] > 4 {
		img[0x9032] = 1
	}
	if img[0x9034]&0xF0 != 0xC0 {
		img[0x9034] = 0xC0
	}
	if img[0x9035] > 3 {
		img[0x9035] = 0
	}
	if img[0x9036] > 1 {
		img[0x9036] = 0
	}
	if img[0x9039] > 4 {
		img[0x9039] = 0
	}
	for a, trebles := range map[int]byte{0x903A: 6, 0x903C: 7} {
		if b := img[a]; b&0xC0 != 0x80 || b>>3&7 >= trebles {
			img[a] = 0x80
		}
	}
	if img[0x903F] != 0xB1 {
		img[0x903F] = 0xB0
	}
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == tempraID && tpSettings() != nil },
		get: func(kind string, img []byte) *setTable {
			// i record mai scritti dalla radio diventano record validi con i
			// valori predefiniti: le voci che ci vivono si leggono e si cambiano
			// come le altre
			tpMaterialize(img)
			tpCanon(img)
			return fitSetTable(genByID[tempraID], tpSettings(), img)
		},
	})
}
