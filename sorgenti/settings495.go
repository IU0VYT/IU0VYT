// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.95: impostazioni generali delle Retevis RT48 e RT648, dalla finestra «Optional
// Features» dei programmi del costruttore «RT48» 1.7 e «RT648» 1.8 (scheda dei fatti:
// ANALISI_Retevis_RT48_RT648_RT97_2026-12-28.md). Stanno nei byte 13-15 delle righe
// 0x20, 0x30 e 0x60 della memoria. Ogni voce è stata letta nella funzione che riceve i
// blocchi dalla radio e in quella che li compone per scriverli: indirizzo, maschera,
// numero delle scelte e loro ordine. I due programmi sono uguali in tutto questo.
//
// La password di programmazione (sei caratteri a 0x0D-0x0F e 0x1D-0x1F) si vede in sola
// lettura, come negli altri «PHOGR» (settings494.go): la scrittura tiene quella della radio.

func init() {
	keys := []string{"Nessuna funzione", "Monitor", "Scansione", "Allarme", "VOX", "Ritardo del VOX"}
	key := func(k, label string, off int) rtvSet { return rtvSet{k, label, off, 0xFF, ijv10(len(keys)), keys} }
	rt48 := []rtvSet{
		{"squelch", "Livello dello squelch", 0x02E, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 0x02F, 0xFF, ijv10(41), append([]string{"Spento"}, ijvNums(15, 40, 15, " s")...)},
		{"voice", "Guida vocale", 0x02D, 0x03, []byte{0x00, 0x01, 0x02}, []string{"Nessuna", "Cinese", "Inglese"}},
		{"beep", "Bip dei tasti", 0x02D, 0x04, nil, nil},
		{"save", "Risparmio della batteria", 0x02D, 0x08, nil, nil},
		{"savetype", "Tipo di risparmio della batteria", 0x02D, 0x10, []byte{0x00, 0x10}, []string{"Normale", "Super"}},
		{"warn", "Allarme", 0x06D, 0x03, ijv10(3), []string{"Spento", "Allarme locale", "Allarme a distanza"}},
		{"voxsw", "VOX", 0x03D, 0x01, nil, nil},
		{"voxlevel", "Livello del VOX", 0x03E, 0xFF, ijv10(10), append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)},
		{"voxdelay", "Ritardo del VOX", 0x03F, 0xFF, ijv10(6), rtvHalf(6)},
		key("key1s", "Tasto laterale 1", 0x06E),
		key("key2s", "Tasto laterale 2", 0x06F),
	}
	for _, id := range []string{"rt-rt48", "rt-rt648"} {
		rtvSetDefs[id] = rt48
		rtvPhogrPw[id] = true
	}
}
