// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.92: Radtel RT-10, dal programma del costruttore (drv_small.go, famiglia della RT22)

var catalog492 = []catItem{
	{ID: "rtl-rt-10", Brand: "Radtel", Name: "RT-10", Aliases: []string{"RT10"}, Type: "analog", Drivers: []string{"rtl-rt10"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
}
