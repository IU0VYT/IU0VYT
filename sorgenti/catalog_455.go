// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Catalogo, voci della 4.55 (punto 5): veicolari Baojie BJ-9900, Zastone
// ZT-D9000, Retevis RA86, Alinco DR-735T / DR-735E, Yaesu FTM-350, Kenwood
// TM-D750, TYT TH-7800 e TH-9800, con i driver di CHIRP bj9900.py, d9000.py,
// retevis_ra86.py, alinco_dr735t.py, ftm350.py, tmd750.py, th7800.py e
// th9800.py.
var catalog455 = []catItem{
	{ID: "bj-bj-9900", Brand: "Baojie", Name: "BJ-9900", Aliases: []string{"BJ9900"}, Type: "analog", Drivers: []string{"bj-9900"},
		Notes: chirpNoteCh("BJ9900Radio") + mobCatNote},
	{ID: "zt-zt-d9000", Brand: "Zastone", Name: "ZT-D9000", Aliases: []string{"D9000", "Jishitong D9000", "HRK-2820H"}, Type: "analog", Drivers: []string{"zt-d9000"},
		Notes: chirpNoteCh("D9000Radio") + mobCatNote},
	{ID: "rtv-ra86", Brand: "Retevis", Name: "RA86", Type: "gmrs", Drivers: []string{"rt-ra86"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: chirpNote("RA86Radio") + mobCatNote},
	{ID: "al-dr-735t", Brand: "Alinco", Name: "DR-735T / DR-735E", Aliases: []string{"DR-735", "DR-735T", "DR-735E", "DR735T", "DR735E"}, Type: "analog", Drivers: []string{"al-dr735t"},
		Links: []catLink{info("Sito Alinco", alincoWeb)}, Notes: chirpNoteCh("AlincoDR735T") + mobCatNote},
	{ID: "ys-ftm-350", Brand: "Yaesu", Name: "FTM-350R / FTM-350AR", Aliases: []string{"FTM-350", "FTM-350R", "FTM-350AR"}, Type: "analog", Drivers: []string{"ys-ftm350"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNote("FTM350Radio") + mobCatNote},
	{ID: "kw-tm-d750", Brand: "Kenwood", Name: "TM-D750A / TM-D750E", Aliases: []string{"TM-D750", "TM-D750A", "TM-D750E"}, Type: "analog", Drivers: []string{"kw-tmd750"},
		Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: chirpNoteCh("TMD750Radio") + mobCatNote},
	{ID: "tyt-th-7800", Brand: "TYT", Name: "TH-7800", Aliases: []string{"TH7800"}, Type: "analog", Drivers: []string{"tyt-th7800"},
		Links: []catLink{info("Sito TYT", tytWeb)}, Notes: chirpNote("TYTTH7800Radio") + mobCatNote},
	{ID: "tyt-th-9800", Brand: "TYT", Name: "TH-9800", Aliases: []string{"TH9800", "TH-9800D", "TH-9800 Plus"}, Type: "analog", Drivers: []string{"tyt-th9800"},
		Links: []catLink{info("Sito TYT", tytWeb)}, Notes: chirpNote("TYTTH9800Radio") + mobCatNote},
}
