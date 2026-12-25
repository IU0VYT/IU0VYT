// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.85: veicolare Icom IC-F621-2 (punto 5 dell'ordine dei lavori; icf520.py di
// CHIRP, drv_icf621.go); Retevis RB68 e RB668 (punto 4: programma nativo del
// costruttore, drv_small.go)

var catalog485 = []catItem{
	{ID: "ic-f621", Brand: "Icom", Name: "IC-F621", Aliases: []string{"IC-F621-2", "ICF621", "F621"},
		Type: "analog", Drivers: []string{"ic-f621-2"}, Links: []catLink{info("Sito Icom", icomWeb)}, Notes: icf621Note},
	{ID: "rtv-rb68", Brand: "Retevis", Name: "RB68", Type: "gmrs", Drivers: []string{"rt-rb68"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rb68Note485},
	{ID: "rtv-rb668", Brand: "Retevis", Name: "RB668", Type: "pmr", Drivers: []string{"rt-rb668"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rb68Note485},
}
