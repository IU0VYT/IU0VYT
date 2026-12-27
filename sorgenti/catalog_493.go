// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.93: Radtel RT-493, dal programma del costruttore (drv_rt493.go)

var catalog493 = []catItem{
	{ID: "rtl-rt-493", Brand: "Radtel", Name: "RT-493", Aliases: []string{"RT493"}, Type: "analog", Drivers: []string{"rtl-rt493"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
}
