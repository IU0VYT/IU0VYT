// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.82: un palmare Retevis ricavato dal programma del costruttore (punto 4
// dell'ordine dei lavori) e la famiglia DMR TYT MD-380 dai fatti del programma
// libero dmrconfig (punto 5, voce «pronto da fare»)

// la nota di catalogo è quella della scheda (md380Note, drv_md380.go)
const md380Cat = md380Note

var md380Links = []catLink{info("dmrconfig (programma libero da riga di comando, licenza BSD)", dmrconfigSite)}

var catalog482 = []catItem{
	{ID: "tyt-md-380", Brand: "TYT", Name: "MD-380", Aliases: []string{"MD380", "Retevis RT3", "Retevis RT8"}, Type: "dmr", Drivers: []string{"tyt-md380"},
		Links: append([]catLink{info("Sito TYT", tytWeb)}, md380Links...), Notes: md380Cat},
	{ID: "tyt-md-390", Brand: "TYT", Name: "MD-390", Aliases: []string{"MD390"}, Type: "dmr", Drivers: []string{"tyt-md390"},
		Links: append([]catLink{info("Sito TYT", tytWeb)}, md380Links...), Notes: md380Cat},
	{ID: "rtv-rt3", Brand: "Retevis", Name: "RT3", Aliases: []string{"RT-3", "TYT MD-380"}, Type: "dmr", Drivers: []string{"tyt-md380"},
		Links: append([]catLink{info("Programmi Retevis", rtvDown)}, md380Links...), Notes: md380Cat},
	{ID: "rtv-rt8", Brand: "Retevis", Name: "RT8", Aliases: []string{"RT-8", "TYT MD-380"}, Type: "dmr", Drivers: []string{"tyt-md380"},
		Links: append([]catLink{info("Programmi Retevis", rtvDown)}, md380Links...), Notes: md380Cat},
	{ID: "zt-d900", Brand: "Zastone", Name: "D900", Aliases: []string{"D-900", "ZT-D900"}, Type: "dmr", Drivers: []string{"zt-d900"}, Links: md380Links, Notes: md380Cat},
	{ID: "zt-dp880", Brand: "Zastone", Name: "DP880", Aliases: []string{"DP-880", "ZT-DP880"}, Type: "dmr", Drivers: []string{"zt-dp880"}, Links: md380Links, Notes: md380Cat},
	{ID: "rtl-rt-27d", Brand: "Radtel", Name: "RT-27D", Aliases: []string{"RT27D"}, Type: "dmr", Drivers: []string{"rtl-rt27d"}, Links: md380Links, Notes: md380Cat},
	{ID: "rtv-rt45p", Brand: "Retevis", Name: "RT45P", Aliases: []string{"RT-45P"}, Type: "pmr", Drivers: []string{"rt-rt45p"},
		Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: "Palmare senza licenza (PMR446 o FRS secondo la versione). Non è in CHIRP. Protocollo e memoria ricavati dal programma del " +
			"costruttore: canali senza nome, senza le impostazioni generali. Se nella radio c'è una password di programmazione va scritta nella " +
			"finestra del cavo. Non provata su una radio vera: prima la sola lettura."},
}
