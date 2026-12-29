// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.99: Retevis RT27 (PMR446), dal programma del costruttore (drv_rt27.go)

var catalog499 = []catItem{
	{ID: "rtv-rt27", Brand: "Retevis", Name: "RT27", Aliases: []string{"RT-27"}, Models: []string{"RT27"}, Type: "pmr", Drivers: []string{"rt-rt27"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
}
