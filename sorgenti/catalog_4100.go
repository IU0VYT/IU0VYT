// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.100: Retevis RT90 con il firmware originale (è la TYT MD-9600: il programma
// del costruttore «CPS RT90» dichiara model=MD9600 e la memoria di fabbrica porta
// lo stesso nome, quindi la radio risponde come la MD-9600 di drv_tyt.go) e le
// due Retevis della piattaforma «MD-1702» (RT72: la memoria di fabbrica si
// presenta come DM-1702; RT40: stesso costruttore e stesso collegamento USB
// 0483:5780), che per prudenza restano senza lettura e scrittura.

const (
	rt90Note4100 = "È la TYT MD-9600 con il marchio Retevis: il programma del costruttore dichiara lo stesso modello e la memoria di fabbrica porta lo stesso nome. "
	rt40Note4100 = "Radio DMR per PMR446 della stessa piattaforma «MD-1702» della Baofeng DM-1702 (stesso costruttore e stesso collegamento USB 0483:5780). " +
		"Per la stessa prudenza qui non si legge e non si scrive: si programma con il programma del costruttore."
)

var catalog4100 = []catItem{
	{ID: "rtv-rt90", Brand: "Retevis", Name: "RT90", Aliases: []string{"RT-90", "TYT MD-9600"}, Type: "dmr", Drivers: []string{"tyt-md9600", "ogd77-uv380"},
		Links: []catLink{info("Programmi Retevis", rtvDown), info("dmrconfig (programma libero da riga di comando, licenza BSD)", dmrconfigSite)},
		Notes: rt90Note4100 + tyt445 + ogd77Note},
	{ID: "rtv-rt72", Brand: "Retevis", Name: "RT72", Aliases: []string{"RT-72", "Baofeng DM-1702"}, Type: "dmr",
		Links: []catLink{info("Programmi Retevis", rtvDown), {"info", "MD1702-tools (strumenti di OK2MOP per il collegamento USB)", md1702Tools}},
		Notes: notesDM1702},
	{ID: "rtv-rt40", Brand: "Retevis", Name: "RT40", Aliases: []string{"RT-40"}, Type: "dmr",
		Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: rt40Note4100},
}
