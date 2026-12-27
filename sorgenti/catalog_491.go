// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.91: Radtel della famiglia TD-H8 ricavate dai programmi del costruttore (drv_tdh8_491.go)

var catalog491 = []catItem{
	{ID: "rtl-rt-733", Brand: "Radtel", Name: "RT-733", Aliases: []string{"RT733", "GP328S"}, Type: "analog", Drivers: []string{"rtl-rt733"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-rt-751", Brand: "Radtel", Name: "RT-751", Aliases: []string{"RT751", "WZ-W818"}, Type: "analog", Drivers: []string{"rtl-rt751"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-rt-463", Brand: "Radtel", Name: "RT-463", Aliases: []string{"RT463"}, Type: "analog", Drivers: []string{"rtl-rt463"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-rt-770", Brand: "Radtel", Name: "RT-770", Aliases: []string{"RT770"}, Type: "analog", Drivers: []string{"rtl-rt770"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-rt-780", Brand: "Radtel", Name: "RT-780", Aliases: []string{"RT780"}, Type: "analog", Drivers: []string{"rtl-rt780"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
	{ID: "rtl-ip68", Brand: "Radtel", Name: "IP68", Aliases: []string{"Radtel IP68", "W4550"}, Type: "analog", Drivers: []string{"rtl-ip68"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
}
