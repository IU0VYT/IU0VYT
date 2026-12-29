// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.98: Retevis C62, C22 e MateTalk B64, dai programmi del costruttore (drv_c62.go)

var catalog498 = []catItem{
	{ID: "rtv-c62", Brand: "Retevis", Name: "C62", Aliases: []string{"C-62"}, Models: []string{"C62"}, Type: "analog", Drivers: []string{"rt-c62"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rtv-c22", Brand: "Retevis", Name: "C22", Aliases: []string{"C-22"}, Models: []string{"C22"}, Type: "analog", Drivers: []string{"rt-c22"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rtv-b64", Brand: "Retevis", Name: "B64", Aliases: []string{"MateTalk B64", "Mate Talk B64", "B-64"}, Models: []string{"B64"}, Type: "pmr", Drivers: []string{"rt-b64"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
}
