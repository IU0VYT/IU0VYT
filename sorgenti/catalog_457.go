// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.57 (punto 5): altri veicolari con i driver di CHIRP.
var catalog457 = []catItem{
	{ID: "at-5888uviii", Brand: "AnyTone", Name: "AT-5888UV III", Aliases: []string{"5888UVIII", "AT-5888UVIII", "5888UV III"}, Type: "analog", Drivers: []string{"at-5888uviii"},
		Notes: chirpNote("AnyTone5888UVIIIRadio") + mobCatNote},
	{ID: "rtv-ra87", Brand: "Retevis", Name: "RA87", Aliases: []string{"RA-87"}, Type: "gmrs", Drivers: []string{"rt-ra87"},
		Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: chirpNote("RA87Radio") + mobCatNote},
	{ID: "btech-uv-50x3", Brand: "BTECH", Name: "UV-50X3", Aliases: []string{"UV50X3", "UV-50X3 Tri-Band"}, Type: "analog", Drivers: []string{"btech-uv50x3"},
		Notes: chirpNote("UV50X3") + mobCatNote},
	{ID: "ys-ftm-300d", Brand: "Yaesu", Name: "FTM-300DR / FTM-300DE", Aliases: []string{"FTM-300D", "FTM-300DR", "FTM-300DE", "FTM-300"}, Type: "analog", Drivers: []string{"ys-ftm300d"},
		Notes: chirpNote("FTM300Radio") + mobCatNote},
	{ID: "ys-ftm-150", Brand: "Yaesu", Name: "FTM-150E / FTM-150R", Aliases: []string{"FTM-150", "FTM-150E", "FTM-150R", "FTM150E", "FTM150R"}, Type: "analog", Drivers: []string{"ys-ftm150"},
		Notes: chirpNote("FTM150Radio") + mobCatNote},
}
