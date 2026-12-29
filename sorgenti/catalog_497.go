// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.97: Radtel RT-S10 e RT-790, dai programmi del costruttore (drv_rts10.go)

var catalog497 = []catItem{
	{ID: "rtl-rt-s10", Brand: "Radtel", Name: "RT-S10", Aliases: []string{"RTS10", "RT S10"}, Type: "analog", Drivers: []string{"rtl-rts10"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-rt-790", Brand: "Radtel", Name: "RT-790", Aliases: []string{"RT790"}, Type: "analog", Drivers: []string{"rtl-rt790"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
}
