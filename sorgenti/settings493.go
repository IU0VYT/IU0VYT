// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.93: impostazioni generali della Radtel RT-493, dalla finestra «Optional Features»
// del programma del costruttore (scheda dei fatti: ANALISI_Radtel_RT493_2026-12-27.md).
// Stanno nei byte 13-15 delle prime righe della memoria. Ogni voce è stata letta nella
// funzione che apre la finestra: indirizzo, maschera, numero delle scelte e loro ordine.
// Restano fuori: il canale corrente (0x7E: è lo stato della radio), il tipo di radio
// (0x4D: gamma di frequenza), «Copy Channel» (0x5F, significato non verificato) e la
// pressione lunga del secondo tasto laterale (0xDE: nella finestra è nascosta).

func init() {
	keys := []string{"Nessuna funzione", "Annuncio del canale", "Monitor", "VOX", "Scansione", "Allarme", "Potenza alta / bassa", "Riduzione del rumore"}
	key := func(k, label string, off int) rtvSet { return rtvSet{k, label, off, 0xFF, ijv10(len(keys)), keys} }
	rtvSetDefs["rtl-rt493"] = []rtvSet{
		{"squelch", "Livello dello squelch", 0x02E, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 0x02F, 0xFF, ijv10(41), append([]string{"Spento"}, ijvNums(15, 40, 15, " s")...)},
		{"voice", "Guida vocale", 0x02D, 0x03, []byte{0x00, 0x01, 0x02}, []string{"Nessuna", "Cinese", "Inglese"}},
		{"beep", "Bip dei tasti", 0x02D, 0x04, nil, nil},
		{"save", "Risparmio della batteria", 0x02D, 0x08, nil, nil},
		{"savetype", "Tipo di risparmio della batteria", 0x07F, 0xFF, ijv10(5), []string{"1:3", "1:5", "1:7", "1:9", "1:12"}},
		{"light", "Durata della retroilluminazione", 0x07D, 0xFF, ijv10(7), []string{"Spenta", "5 s", "10 s", "15 s", "20 s", "25 s", "Sempre accesa"}},
		{"tail", "Tipo di coda", 0x06F, 0xFF, ijv10(2), []string{"Normale", "Speciale"}},
		{"warn", "Allarme", 0x06D, 0x01, nil, nil},
		{"scan", "Scansione", 0x06E, 0x01, nil, nil},
		{"voxsw", "VOX", 0x03D, 0x01, nil, nil},
		{"voxlevel", "Livello del VOX", 0x03E, 0xFF, ijv10(10), append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)},
		{"voxdelay", "Ritardo del VOX", 0x03F, 0xFF, ijv10(6), rtvHalf(6)},
		key("keytops", "Tasto superiore, pressione breve", 0x0ED),
		key("key1s", "Tasto laterale 1, pressione breve", 0x0CD),
		key("key2s", "Tasto laterale 2, pressione breve", 0x0CE),
		key("keytopl", "Tasto superiore, pressione lunga", 0x0EE),
		key("key1l", "Tasto laterale 1, pressione lunga", 0x0DD),
	}
}
