// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.94: impostazioni generali della Radtel RT518 e della Retevis RT97L, dalla finestra
// «Optional Features» dei programmi dei costruttori (scheda dei fatti:
// ANALISI_Radtel_RT518_Retevis_RT97L_2026-12-27.md). Stanno nei byte 13-15 delle prime
// righe della memoria. Ogni voce è stata letta nella funzione che apre la finestra e in
// quella che la salva: indirizzo, maschera, numero delle scelte e loro ordine.
//
// RT518, restano fuori: il tipo di radio (0x4D: gamma di frequenza) e il rapporto del
// risparmio della batteria (il programma lo scrive a 0x5D e subito dopo ci scrive sopra
// la funzione del tasto PF1: il valore vero non si può sapere da lì); la finestra della
// «copia senza fili» (0x8D, 0xCF, 0xDD-0xDF, 0xEA, 0xED-0xEF) non è stata studiata.
// RT97L, restano fuori: il tipo di radio (0x4D) e il canale corrente (0xCE: è lo stato
// della radio).
//
// 4.94: password di programmazione della famiglia «PHOGR» fra le impostazioni, in sola
// lettura (rtvPhogrPw): sei caratteri a 0x0D-0x0F e 0x1D-0x1F. La scrittura tiene
// sempre quella che c'è nella radio (rbSpec.keepFirst), quindi qui si può solo vederla.

const (
	phogrPwLabel = "Password di programmazione (sola lettura)"
	phogrPwDesc  = "Password che il programma del costruttore chiede prima di leggere o scrivere la radio; vuota = nessuna password. " +
		"Questo programma legge e scrive la radio anche quando c'è, e in scrittura lascia sempre nella radio quella che ha: qui la puoi solo vedere."
)

// rtvPhogrPw: modelli «PHOGR» con la tabella propria e la password di programmazione mostrata fra
// le impostazioni; gli altri sette (tabelle «gemelle» di CHIRP) hanno twinSet.pw in settings490.go
var rtvPhogrPw = map[string]bool{"rtl-rt493": true, "rt-c5b": true, "rt-c65b": true, "rtl-rt518": true, "rt-rt97l": true}

// phogrPwDef: la voce della password (sei caratteri ASCII in sei byte non contigui;
// un byte fuori dai caratteri ammessi vale «vuoto», come nel programma del costruttore)
func phogrPwDef() setDef {
	pad := 0xFF
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}, Pad: &pad}
	for _, a := range rt493Pw {
		enc.Offs = append(enc.Offs, a)
	}
	for c := '0'; c <= 'z'; c++ {
		enc.Map[string(c)] = int(c)
	}
	return setDef{Key: "progpw", Group: "Password", Label: phogrPwLabel, ItLabel: phogrPwLabel, Type: "str", MaxLen: len(rt493Pw),
		ItDesc: phogrPwDesc, RO: true, Enc: enc}
}

func init() {
	tot := append([]string{"Spento"}, ijvNums(15, 40, 15, " s")...)
	vox := append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)
	onoff := []string{"Spento", "Acceso"}

	keys := []string{"Nessuna funzione", "Monitor", "Scansione", "Allarme", "Indicatore della batteria", "VOX", "Annuncio del canale", "Blocco dei tasti"}
	key := func(k, label string, off int) rtvSet { return rtvSet{k, label, off, 0xFF, ijv10(len(keys)), keys} }
	rtvSetDefs["rtl-rt518"] = []rtvSet{
		{"squelch", "Livello dello squelch", 0x02E, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 0x02F, 0xFF, ijv10(41), tot},
		{"voice", "Guida vocale", 0x02D, 0x03, []byte{0x00, 0x01, 0x02}, []string{"Nessuna", "Cinese", "Inglese"}},
		{"beep", "Bip dei tasti", 0x02D, 0x04, nil, nil},
		{"save", "Risparmio della batteria", 0x02D, 0x08, nil, nil},
		{"hopmode", "Modo del salto di frequenza", 0x08F, 0xFF, ijv10(3), []string{"A", "B", "C"}},
		{"tail", "Tipo di coda", 0x08E, 0xFF, ijv10(2), []string{"Normale", "Speciale"}},
		{"warn", "Allarme", 0x06D, 0x01, nil, nil},
		{"scan", "Scansione", 0x06E, 0x01, nil, nil},
		{"copyfreq", "Copia della frequenza con un tasto", 0x06F, 0x01, nil, nil},
		{"voxsw", "VOX", 0x03D, 0x01, nil, nil},
		{"voxlevel", "Livello del VOX", 0x03E, 0xFF, ijv10(10), vox},
		{"voxdelay", "Ritardo del VOX", 0x03F, 0xFF, ijv10(6), rtvHalf(6)},
		key("key1s", "Tasto laterale 1", 0x05D),
		key("key2s", "Tasto laterale 2", 0x05E),
	}
	rtvSetDefs["rt-rt97l"] = []rtvSet{
		{"squelch", "Livello dello squelch", 0x02E, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 0x02F, 0xFF, ijv10(41), tot},
		{"voice", "Guida vocale", 0x02D, 0x03, []byte{0x00, 0x01, 0x02}, []string{"Nessuna", "Cinese", "Inglese"}},
		{"beep", "Bip dei tasti", 0x02D, 0x04, nil, nil},
		{"save", "Risparmio della batteria", 0x02D, 0x08, nil, nil},
		{"volume", "Volume", 0x06D, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"audioout", "Livello dell'uscita audio", 0x0CD, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")},
		{"micgain", "Guadagno del microfono", 0x06E, 0xFF, ijv10(7), []string{"-3", "-2", "-1", "0", "1", "2", "3"}},
		{"scan", "Scansione", 0x06F, 0xFF, ijv10(2), onoff},
		{"tail", "Eliminazione della coda (STE)", 0x07D, 0xFF, ijv10(5), []string{"Spenta", "Frequenza", "120°", "180°", "240°"}},
		{"relaydelay", "Ritardo del ripetitore", 0x07E, 0xFF, ijv10(10), vox},
		{"relay", "Modalità ripetitore", 0x07F, 0xFF, ijv10(2), onoff},
		{"language", "Lingua dei menu", 0x08D, 0xFF, ijv10(2), []string{"Cinese", "Inglese"}},
		{"chmode", "Modo del display", 0x08E, 0xFF, ijv10(2), []string{"Canale", "Canale e frequenza"}},
		{"chlock", "Blocco del canale", 0x05D, 0xFF, ijv10(2), []string{"Manuale", "Automatico"}},
		{"light", "Retroilluminazione", 0x05E, 0xFF, ijv10(3), []string{"Spenta", "Sempre accesa", "Automatica"}},
		{"lowtemp", "Modo per le basse temperature", 0x05F, 0xFF, ijv10(2), onoff},
		{"voxsw", "VOX", 0x03D, 0x01, nil, nil},
		{"voxlevel", "Livello del VOX", 0x03E, 0xFF, ijv10(10), vox},
		{"voxdelay", "Ritardo del VOX", 0x03F, 0xFF, ijv10(6), rtvHalf(6)},
	}
}
