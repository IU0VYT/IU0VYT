// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Catalogo, voci della 4.54 (punto 5): veicolari Icom IC-2730A / IC-2730E e
// Yaesu FTM-3200D / FTM-7250D, FT-2800M, FT-2900 / FT-1900, FT-8100R, FT-90R,
// palmare Wouxun KG-WV50, con i driver di CHIRP ic2730.py, ftm3200d.py,
// ftm7250d.py, kgwv50.py, ft2800.py, ft2900.py, ft8100.py e ft90.py.
var catalog454 = []catItem{
	{ID: "ic-2730", Brand: "Icom", Name: "IC-2730A / IC-2730E", Aliases: []string{"IC-2730", "IC-2730A", "IC-2730E"}, Type: "analog", Drivers: []string{"ic-2730a", "ic-2730e"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("IC2730Radio") + icMobCatNote},
	{ID: "ys-ftm-3200d", Brand: "Yaesu", Name: "FTM-3200DR / FTM-3200DE", Aliases: []string{"FTM-3200D", "FTM-3200DR", "FTM-3200DE", "FTM-3200"}, Type: "analog", Drivers: []string{"ys-ftm3200d"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FTM3200Radio") + mobCatNote},
	{ID: "ys-ftm-7250d", Brand: "Yaesu", Name: "FTM-7250DR / FTM-7250DE", Aliases: []string{"FTM-7250D", "FTM-7250DR", "FTM-7250DE", "FTM-7250"}, Type: "analog", Drivers: []string{"ys-ftm7250d"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FTM7250Radio") + mobCatNote},
	{ID: "wx-kg-wv50", Brand: "Wouxun", Name: "KG-WV50", Type: "analog", Drivers: []string{"wx-kgwv50"},
		Links: []catLink{info("Sito Wouxun", wxWeb)}, Notes: chirpNoteCh("KGWV50Radio")},
	{ID: "ys-ft-2800m", Brand: "Yaesu", Name: "FT-2800M", Aliases: []string{"FT-2800"}, Type: "analog", Drivers: []string{"ys-ft2800"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT2800Radio") + mobCatNote},
	{ID: "ys-ft-2900", Brand: "Yaesu", Name: "FT-2900R / FT-2900E / FT-1900R / FT-1900E", Aliases: []string{"FT-2900", "FT-2900R", "FT-2900E", "FT-1900", "FT-1900R", "FT-1900E"},
		Type: "analog", Drivers: []string{"ys-ft2900"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT2900Radio") + mobCatNote},
	{ID: "ys-ft-8100", Brand: "Yaesu", Name: "FT-8100R", Aliases: []string{"FT-8100"}, Type: "analog", Drivers: []string{"ys-ft8100"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT8100Radio") + mobCatNote},
	{ID: "ys-ft-90r", Brand: "Yaesu", Name: "FT-90R", Aliases: []string{"FT-90"}, Type: "analog", Drivers: []string{"ys-ft90"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT90Radio") + mobCatNote},
}
