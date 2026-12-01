// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.48: impostazioni di Retevis B3S e B63S, ricavate dalla finestra «Optional
// Features» del programma del costruttore (scheda ANALISI_Retevis_BF480.md, che non è
// nel repository). I due programmi hanno lo stesso codice.
//
// La finestra è quella di tutta la famiglia di programmi e ha decine di caselle, ma
// per queste radio quasi tutte sono nascoste (gruppi interi resi invisibili nel
// disegno della finestra). Restano visibili dieci voci, tutte nelle due righe di
// 16 byte a 0x0E20 e 0x0E30, cioè nel blocco che il programma legge davvero dalla
// radio; ogni casella scrive il numero d'ordine della scelta nello stesso byte da cui
// legge:
//
//	0x0E20 livello squelch (0-9)          0x0E26 retroilluminazione (spento, 1-10)
//	0x0E23 risparmio (spento, 1:1-1:4)    0x0E29 TOT (15-180 s, dodici scelte)
//	0x0E24 VOX (spento, 1-10)             0x0E2E guida vocale (spento, inglese)
//	0x0E32 ripresa della scansione (tempo, portante)
//	0x0E3D tasto laterale 1 premuto a lungo, 0x0E3E tasto laterale 2 premuto a lungo
//	       (spento, monitor, scansione, allarme di emergenza)
//
// La decima voce, il suono dei tasti, NON si mostra: il programma la legge da 0x0E28
// e la scrive a 0x0E38 (due byte diversi), quindi non è chiaro quale dei due la radio
// usi. Le scelte sono quelle che la finestra ha a programma avviato (gli elenchi della
// retroilluminazione e dei tasti laterali vengono riscritti all'avvio). Controprova
// con i file di fabbrica dei due programmi: ogni valore è una scelta ammessa, tranne
// la guida vocale della B63S (2: il programma, che ha due sole scelte, lo riporta a
// «spento» quando apre la finestra; qui un valore fuori elenco resta com'è finché non
// lo si cambia).
//
// Le impostazioni si vedono solo in una memoria letta dalla radio: in una scheda nuova
// le due righe sono vuote (FF) e non si scrivono (vedi bf480Fam.Upload).

import "bytes"

const (
	bf480SetAt  = 0x0E20 // indirizzo nella radio delle due righe di impostazioni
	bf480SetLen = 0x20
)

// bf480HasSettings: l'immagine contiene le due righe di impostazioni lette dalla radio
func bf480HasSettings(img []byte) bool {
	a := 8 + bf480SetAt
	return len(img) >= a+bf480SetLen && !bytes.Equal(img[a:a+bf480SetLen], bytes.Repeat([]byte{0xFF}, bf480SetLen))
}

var bf480SetTable = func() *setTable {
	gOp, gKeys := "Funzionamento", "Tasti laterali"
	at := func(off int) int { return 8 + bf480SetAt + off }
	off := func(n int) []string { return append([]string{"Spento"}, ijvNums(1, n, 1, "")...) }
	keys := []string{"Spento", "Monitor", "Scansione", "Allarme di emergenza"}
	t := &setTable{Class: "IU0VYT_Retevis_B3S", Size: 8 + bf480SetAt + bf480SetLen, Source: t17Src("«B3S» (Setup 1125) e «B63S» (Setup 1124)")}
	return setTableAdd(t, []ijvSetDef{
		{off: at(0x00), opts: ijvNums(0, 10, 1, ""), key: "squelch", group: gOp, label: "Livello squelch"},
		{off: at(0x09), opts: ijvNums(15, 12, 15, " s"), key: "tot", group: gOp, label: "Tempo massimo di trasmissione (TOT)"},
		{off: at(0x04), opts: off(10), key: "vox", group: gOp, label: "Livello del VOX"},
		{off: at(0x03), opts: []string{"Spento", "1:1", "1:2", "1:3", "1:4"}, key: "save", group: gOp, label: "Risparmio della batteria"},
		{off: at(0x0E), opts: []string{"Spento", "Inglese"}, key: "voice", group: gOp, label: "Guida vocale"},
		{off: at(0x06), opts: off(10), key: "abr", group: gOp, label: "Durata della retroilluminazione",
			desc: "Il programma del costruttore mostra i valori da 1 a 10 senza unità di misura."},
		{off: at(0x12), opts: []string{"Tempo (TO)", "Portante (CO)"}, key: "screv", group: gOp, label: "Ripresa della scansione"},
		{off: at(0x1D), opts: keys, key: "sidekey1l", group: gKeys, label: "Tasto laterale 1, pressione lunga"},
		{off: at(0x1E), opts: keys, key: "sidekey2l", group: gKeys, label: "Tasto laterale 2, pressione lunga"},
	})
}()

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			if m == nil {
				return false
			}
			_, ok := m.Fam.(bf480Fam)
			return ok
		},
		get: func(kind string, img []byte) *setTable {
			if !bf480HasSettings(img) {
				return nil
			}
			return bf480SetTable
		},
	})
}
