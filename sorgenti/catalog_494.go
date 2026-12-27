// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.94: Radtel RT518 e Retevis RT97L, dai programmi dei costruttori (drv_ph494.go)

var catalog494 = []catItem{
	{ID: "rtl-rt-518", Brand: "Radtel", Name: "RT518", Aliases: []string{"RT-518"}, Type: "analog", Drivers: []string{"rtl-rt518"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rt-rt97l", Brand: "Retevis", Name: "RT97L", Aliases: []string{"RT-97L", "RT97L Custom"}, Type: "analog", Drivers: []string{"rt-rt97l"}},
}
