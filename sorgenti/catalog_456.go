// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.56 (punto 5): altri veicolari con i driver di CHIRP.
var catalog456 = []catItem{
	{ID: "luiton-lt-725uv", Brand: "Luiton", Name: "LT-725UV", Aliases: []string{"LT725UV"}, Type: "analog", Drivers: []string{"lt-725uv"},
		Notes: chirpNote("LT725UV") + mobCatNote},
	{ID: "bj-bj-218", Brand: "Baojie", Name: "BJ-218", Aliases: []string{"BJ218", "Hesenate BJ-218"}, Type: "analog", Drivers: []string{"bj-218"},
		Notes: chirpNote("Baojie218") + mobCatNote},
	{ID: "zt-bj-218", Brand: "Zastone", Name: "BJ-218", Aliases: []string{"BJ218"}, Type: "analog", Drivers: []string{"bj-218"},
		Notes: chirpNote("Baojie218") + mobCatNote},
	{ID: "bj-bj-318", Brand: "Baojie", Name: "BJ-318", Aliases: []string{"BJ318"}, Type: "analog", Drivers: []string{"bj-318"},
		Notes: chirpNoteCh("Baojie318") + mobCatNote},
	{ID: "rtv-rt98", Brand: "Retevis", Name: "RT98", Aliases: []string{"RT-98", "RT98V", "RT98U", "RT98W", "AnyTone AT-779", "AT-779V", "AT-779U"}, Type: "analog", Drivers: []string{"rt-rt98"},
		Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: chirpNote("Rt98Radio") + mobCatNote},
	{ID: "wx-kg-uv980p", Brand: "Wouxun", Name: "KG-UV980P", Aliases: []string{"KGUV980P", "KG-UV980"}, Type: "analog", Drivers: []string{"wx-kguv980p"},
		Notes: chirpNote("KG980PRadio") + mobCatNote},
	{ID: "wx-kg-uv920p-a", Brand: "Wouxun", Name: "KG-UV920P-A", Aliases: []string{"KG-UV920P", "KGUV920PA", "KG-UV920R"}, Type: "analog", Drivers: []string{"wx-kguv920pa"},
		Notes: chirpNote("KGUV920PARadio") + mobCatNote},
	{ID: "wx-kg-1000g", Brand: "Wouxun", Name: "KG-1000G", Aliases: []string{"KG1000G"}, Type: "gmrs", Drivers: []string{"wx-kg1000g"},
		Notes: chirpNote("KG1000GRadio") + mobCatNote},
	{ID: "wx-kg-1000g-plus", Brand: "Wouxun", Name: "KG-1000G Plus", Aliases: []string{"KG1000G Plus", "KG-1000G+"}, Type: "gmrs", Drivers: []string{"wx-kg1000gplus"},
		Notes: chirpNote("KG1000GPlusRadio") + mobCatNote},
}
