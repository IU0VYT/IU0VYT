// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.78: veicolari Kenwood TM-G707 e TM-V7 (punto 5 dell'ordine dei lavori;
// decisione di Daniele del 22/12/2026: scostamento del ponte scritto come sulla
// TH-G71). Programmati un canale per volta (drv_kwlive.go)

var catalog478 = []catItem{
	{ID: "kw-tm-g707", Brand: "Kenwood", Name: "TM-G707A / TM-G707E", Aliases: []string{"TM-G707", "TM-G707A", "TM-G707E"}, Type: "analog",
		Drivers: []string{"kw-tmg707"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	{ID: "kw-tm-v7", Brand: "Kenwood", Name: "TM-V7A / TM-V7E", Aliases: []string{"TM-V7", "TM-V7A", "TM-V7E"}, Type: "analog",
		Drivers: []string{"kw-tmv7-vhf", "kw-tmv7-uhf"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
}
