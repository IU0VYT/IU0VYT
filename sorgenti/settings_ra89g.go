// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.84: impostazioni generali delle Retevis RA89G e RA89R. Le due radio hanno lo
// stesso programma del costruttore (versione 1.0): le impostazioni stanno nei 24
// byte a 0x2020 della memoria, nelle stesse posizioni quando il programma le
// mostra e quando le salva. Qui ci sono solo le voci che il programma mostra
// sempre, con un elenco che non dipende da altro. Restano della radio: le
// funzioni dei tasti e il livello e il ritardo del VOX (i loro elenchi cambiano
// con una variante del programma che dalla memoria non si riconosce), le voci
// del Bluetooth, della schermata di avvio, dei canali meteo e della
// segnalazione, le caselle di protezione e le voci nascoste.
//
// Ogni voce cambia solo i suoi bit: il resto del byte resta com'è.

const (
	ra89gSetAt  = 0x2020
	ra89gSetLen = 24
)

var ra89gSetDefs = []rtvSet{
	{"squelch", "Livello dello squelch", ra89gSetAt + 12, 0x1F, rtvSeq(10), append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)},
	{"beep", "Bip dei tasti", ra89gSetAt + 13, 0x80, nil, nil},
	{"tot", "Tempo massimo di trasmissione (TOT)", ra89gSetAt + 14, 0x1F, rtvSeq(10), append([]string{"Spento"}, ijvNums(30, 9, 30, " s")...)},
	{"apo", "Spegnimento automatico", ra89gSetAt + 14, 0xE0, rt45pVals(4, 5), []string{"Spento", "30 min", "1 ora", "2 ore"}},
	{"tail", "Eliminazione della coda dello squelch", ra89gSetAt + 15, 0x1C, rt45pVals(5, 2), []string{"Spento", "Frequenza", "120°", "180°", "240°"}},
	{"roger", "Roger beep", ra89gSetAt + 15, 0xC0, rt45pVals(2, 6), []string{"Spento", "Alla fine"}},
	{"backlight", "Retroilluminazione", ra89gSetAt + 16, 0x07, rtvSeq(8), []string{"Spenta", "Sempre accesa", "5 s", "10 s", "15 s", "20 s", "25 s", "30 s"}},
	{"display", "Visualizzazione del canale", ra89gSetAt + 16, 0x30, rt45pVals(3, 4), []string{"Frequenza", "Canale", "Nome"}},
	{"scanmode", "Modo di scansione", ra89gSetAt + 16, 0xC0, rt45pVals(3, 6), []string{"TO (a tempo)", "CO (a portante)", "SE (si ferma)"}},
	{"brightness", "Luminosità del display", ra89gSetAt + 20, 0x0F, rtvSeq(7), ijvNums(1, 7, 1, "")},
	{"dualwatch", "Doppio ascolto", ra89gSetAt + 20, 0x10, nil, nil},
	{"autolock", "Blocco automatico dei tasti", ra89gSetAt + 20, 0x20, nil, nil},
	{"voice", "Guida vocale", ra89gSetAt + 20, 0x80, nil, nil},
	{"voxsw", "VOX", ra89gSetAt + 21, 0x80, nil, nil},
	{"save", "Risparmio della batteria", ra89gSetAt + 22, 0x0C, rt45pVals(4, 2), []string{"Spento", "1:1", "1:2", "1:4"}},
	{"micgain", "Guadagno del microfono", ra89gSetAt + 10, 0x07, rtvSeq(8), ijvNums(1, 8, 1, "")},
}

var ra89gSetTables = func() map[string]*setTable {
	out := map[string]*setTable{}
	for _, id := range []string{"rt-ra89g", "rt-ra89r"} {
		name := "Retevis RA89G"
		if id == "rt-ra89r" {
			name = "Retevis RA89R"
		}
		out[id] = rtvBuildTable(id, ra89gSize, "programma del costruttore "+name, ra89gSetDefs)
	}
	return out
}()

// ra89gFresh: memoria di una scheda nuova (mai letta da una radio): il blocco
// delle impostazioni è vuoto e le voci non avrebbero un valore valido
func ra89gFresh(img []byte) bool {
	if len(img) < ra89gSetAt+ra89gSetLen {
		return true
	}
	for _, b := range img[ra89gSetAt : ra89gSetAt+ra89gSetLen] {
		if b != 0xFF {
			return false
		}
	}
	return true
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return ra89gSetTables[kind] != nil },
		get: func(kind string, img []byte) *setTable {
			if ra89gFresh(img) {
				return nil
			}
			return ra89gSetTables[kind]
		},
	})
}
