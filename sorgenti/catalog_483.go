// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.83: veicolari Kenwood NX-700 / NX-800, analogici e NXDN (punto 5 dell'ordine
// dei lavori; nx800.py di CHIRP, drv_kwnx.go)

// la nota di catalogo è quella della scheda (kwnxNote, drv_kwnx.go)
const kwnxCat = kwnxNote

var catalog483 = []catItem{
	{ID: "kw-nx-700", Brand: "Kenwood", Name: "NX-700 / NX-800", Aliases: []string{"NX-700", "NX-800", "NX700", "NX800", "NX-700H", "NX-800H"},
		Type: "analog", Drivers: []string{"kw-nx700", "kw-nx800"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwnxCat},
}
