// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"encoding/hex"
)

// 4.86: tasti programmabili dei Kenwood TK-7160 / TK-8160 (K e M). I fatti
// vengono dal driver tk8160.py di CHIRP: nove byte a 0x1820, uno per tasto, e
// l'elenco delle funzioni ammesse con il loro numero. CHIRP mostra queste voci
// ma la sua set_settings non le scrive (scrive solo il numero delle zone): qui
// si scrive il solo byte del tasto. La lettura è confrontata con CHIRP
// (TestKwx160Tasti486). Nomi di voci e funzioni come in CHIRP, così restano
// uguali a quelli del TK-7162.
const kwx160KeysAt = 0x1820

// ordine dei byte nella memoria
var kwx160KeyDefs = [9][2]string{
	{"skey", "S"}, {"akey", "A"}, {"bkey", "B"}, {"ckey", "C"}, {"triangle", "Triangle"},
	{"rightup", "Right Up"}, {"rightdn", "Right Down"}, {"leftup", "Left Up"}, {"leftdn", "Left Down"},
}

// ordine in cui si mostrano (quello di CHIRP)
var kwx160KeyOrder = [9]int{7, 8, 5, 6, 0, 1, 2, 3, 4}

var kwx160KeyFuncs = []struct {
	v    byte
	name string
}{
	{0, "Zone Up"}, {1, "Zone Down"}, {2, "Monitor"}, {3, "Key Lock"}, {4, "Talk Around"}, {5, "Scan"},
	{6, "Scan Del/Add"}, {8, "AUX"}, {9, "Horn Alert"}, {10, "Scrambler"}, {11, "Display Character"},
	{12, "OST"}, {18, "Channel Up"}, {19, "Channel Down"}, {20, "Brightness"}, {21, "2-Tone"},
	{22, "Call 1"}, {23, "Call 2"}, {25, "Public Address"}, {26, "Squelch Level"}, {27, "Selcall"},
	{28, "Status"}, {29, "Selcall+Status"}, {36, "Squelch Off"}, {37, "Monitor Momentary"},
	{38, "Squelch Off Momentary"}, {39, "Send the GPS"}, {40, "Volume Up"}, {41, "Volume Down"}, {42, "None"},
}

var kwx160SetTables = func() map[string]*setTable {
	out := map[string]*setTable{}
	for _, id := range []string{"kw-tk7160k", "kw-tk7160m", "kw-tk8160k", "kw-tk8160m"} {
		t := &setTable{Class: "KWX160-" + id, Size: kwx160KeysAt + len(kwx160KeyDefs), Source: "CHIRP"}
		for _, i := range kwx160KeyOrder {
			enc := &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(kwx160KeysAt + i), "ff"}}}
			def := setDef{Key: kwx160KeyDefs[i][0], Group: "Keys", Label: kwx160KeyDefs[i][1], Type: "list", Enc: enc}
			for _, f := range kwx160KeyFuncs {
				s := hex.EncodeToString([]byte{f.v})
				enc.Table = append(enc.Table, &s)
				def.Options = append(def.Options, f.name)
			}
			t.Settings = append(t.Settings, def)
		}
		out[id] = t
	}
	return out
}()

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kwx160SetTables[kind] != nil },
		get: func(kind string, img []byte) *setTable {
			t := kwx160SetTables[kind]
			if t == nil || len(img) < t.Size {
				return nil
			}
			return t
		},
	})
}
