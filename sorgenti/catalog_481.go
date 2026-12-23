// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.81: una veicolare presa dal driver di CHIRP ft7100.py (punto 5 dell'ordine
// dei lavori) e due palmari Retevis ricavati dal programma del costruttore
// (punto 4)

const ra89gCatNote = " Non è in CHIRP. Protocollo e memoria ricavati dal programma del costruttore: canali con il nome, senza le impostazioni generali. " +
	"Se nella radio c'è una password di programmazione va scritta nella finestra del cavo. Non provata su una radio vera: prima la sola lettura."

var catalog481 = []catItem{
	{ID: "ys-ft-7100m", Brand: "Yaesu", Name: "FT-7100M", Aliases: []string{"FT-7100", "FT7100M", "FT7100"}, Type: "analog", Drivers: []string{"ys-ft7100"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNote("FT7100Radio") + mobCatNote},
	{ID: "rtv-ra89g", Brand: "Retevis", Name: "RA89G", Aliases: []string{"RA-89G", "RA89 GMRS"}, Type: "gmrs", Drivers: []string{"rt-ra89g"},
		Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: ra89gKindG + ra89gCatNote + usNote},
	{ID: "rtv-ra89r", Brand: "Retevis", Name: "RA89R", Aliases: []string{"RA-89R"}, Type: "analog", Drivers: []string{"rt-ra89r"},
		Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: ra89gKindR + ra89gCatNote},
}
