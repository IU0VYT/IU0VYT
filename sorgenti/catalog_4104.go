// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: Retevis RT80, dal programma del costruttore (drv_rt80.go), sola lettura

var catalog4104 = []catItem{
	{ID: "rtv-rt80", Brand: "Retevis", Name: "RT80", Aliases: []string{"RT-80"}, Type: "dmr", Drivers: []string{"rt-rt80"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
}
