// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.83: impostazioni della Retevis RT45P (scheda ANALISI_Retevis_RT45P, che non è
// nel repository): finestra «Radio Set» del programma «RT45P V1.03», 5 byte a
// 0x2C0, posizioni uguali nei due versi (lettura e scrittura del programma),
// elenchi a programma avviato. Si offrono solo in una memoria letta dalla
// radio. Di ogni voce si cambiano solo i suoi bit: il programma del costruttore
// invece riscrive i 5 byte per intero e azzera i bit che non conosce.
// Non offerte: la luminosità (0x2C1 bit 3-0: casella nascosta, e un file di
// fabbrica ha un valore fuori elenco), la casella a 0x2C0 bit 5 (spenta nel
// programma) e la copia del bip dei tasti a 0x2C0 bit 6 (il programma la scrive
// ma non la legge).
var rt45pSetDefs = []rtvSet{
	{"volume", "Volume", rt45pSetAt + 1, 0x70, rt45pVals(8, 4), ijvNums(0, 8, 1, "")},
	{"beep", "Bip dei tasti", rt45pSetAt + 4, 0x10, nil, nil},
	{"dualwatch", "Doppio ascolto", rt45pSetAt, 0x10, nil, nil},
	{"tail", "Eliminazione della coda dello squelch", rt45pSetAt, 0x0C, rt45pVals(2, 2), []string{"Spento", "Frequenza"}},
	{"calltone", "Tono di chiamata", rt45pSetAt + 4, 0x0F, rt45pVals(10, 0), ijvNums(1, 10, 1, "")},
	{"voxsw", "VOX", rt45pSetAt + 2, 0x80, nil, nil},
	{"voxlevel", "Livello del VOX", rt45pSetAt + 2, 0x07, rt45pVals(5, 0), ijvNums(1, 5, 1, "")},
	{"voxdelay", "Ritardo del VOX", rt45pSetAt + 2, 0x78, rt45pVals(10, 3), rtvHalf(10)},
	{"babysw", "Sorveglianza ambientale (baby monitor)", rt45pSetAt + 3, 0x80, nil, nil},
	{"babylevel", "Sorveglianza ambientale: livello", rt45pSetAt + 3, 0x07, rt45pVals(7, 0), ijvNums(1, 7, 1, "")},
	{"babytime", "Sorveglianza ambientale: tempo", rt45pSetAt + 3, 0x78, rt45pVals(10, 3), rtvHalf(10)},
}

// n valori in fila spostati a sinistra di sh bit
func rt45pVals(n int, sh uint) []byte {
	o := make([]byte, n)
	for i := range o {
		o[i] = byte(i) << sh
	}
	return o
}

var rt45pSetTable = func() *setTable {
	name := "Retevis RT45P"
	return rtvBuildTable("rt-rt45p", rt45pSize, "programma del costruttore "+name, rt45pSetDefs)
}()

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == "rt-rt45p" },
		get: func(kind string, img []byte) *setTable {
			if rt45pFresh(img) {
				return nil
			}
			return rt45pSetTable
		},
	})
}
