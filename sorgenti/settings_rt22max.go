// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.49: impostazioni della Retevis RT22MAX (scheda ANALISI_Retevis_RT22MAX.md, che
// non è nel repository). Usa gli stessi mattoni delle tabelle Retevis della 4.47
// (rtvSet, rtvBuildTable, rtvPwDefOf) ma sta per conto suo: la famiglia è un'altra
// e le impostazioni si offrono solo in una memoria letta dalla radio, perché in una
// scheda nuova le righe delle impostazioni non si scrivono (rt22maxFam.Upload).

// 4.49, RT22MAX: finestra del programma «RT22MX-Software-Win 0615» (elenchi a
// programma avviato); stesse posizioni della RT22 di CHIRP. Non offerte: «Beep
// Tone» (casella nascosta) e il bit a 0x139 («Remote alarm» nel programma, VOX
// in CHIRP: significato non chiaro)
var rt22maxSetDefs = []rtvSet{
	{"squelch", "Livello dello squelch", 0x134, 0xFF, rtvSeq(10), ijvNums(0, 10, 1, "")},
	{"tot", "Tempo massimo di trasmissione (TOT)", 0x130, 0xFF, rtvSeq(41), append([]string{"Spento"}, ijvNums(15, 40, 15, " s")...)},
	{"voxlevel", "Livello del VOX", 0x13A, 0xFF, rtvSeq(11), ijvNums(0, 11, 1, "")},
	{"voxdelay", "Ritardo del VOX", 0x13B, 0xFF, rtvSeq(6), append([]string{"Spento"}, ijvNums(1, 5, 1, " s")...)},
	{"voice", "Guida vocale", 0x12F, 0xFF, rtvSeq(3), []string{"Nessuna", "Spagnolo", "Inglese"}},
	{"save", "Risparmio della batteria", 0x135, 0x01, nil, nil},
	{"key2", "Tasto laterale 2 (PF2)", 0x13E, 0xFF, rtvSeq(4), []string{"Scansione", "Chiamata", "Allarme di emergenza", "VOX"}},
}

// password di programmazione: 6 byte a 0x0360, tabella «A» (0-9 A-Z a-z = 0-61)
var rt22maxPw = rtvPw{rt22maxPwAt, 6, 'A', false, false}

var rt22maxSetTable = func() *setTable {
	name := "Retevis RT22MAX"
	t := rtvBuildTable("rt-rt22max", rt22maxSize, "programma del costruttore "+name, rt22maxSetDefs)
	t.Settings = append(t.Settings, rtvPwDefOf(rt22maxPw)) // sempre l'ultima voce
	return t
}()

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == "rt-rt22max" },
		get: func(kind string, img []byte) *setTable {
			if !rt22maxFromRadio(img) {
				return nil
			}
			return rt22maxSetTable
		},
	})
}
