// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.79 (punto 5 dell'ordine dei lavori): veicolari presi dai driver di CHIRP
// che mancavano ancora

var catalog479 = []catItem{
	// Kenwood TM-D700: un canale per volta, comandi della TH-D7 (drv_kwlive.go)
	{ID: "kw-tm-d700", Brand: "Kenwood", Name: "TM-D700A / TM-D700E", Aliases: []string{"TM-D700", "TM-D700A", "TM-D700E"}, Type: "analog",
		Drivers: []string{"kw-tmd700"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	// Kenwood TK-7160 / TK-8160 / TK-7162 (tk8160.py di CHIRP, drv_kwtk160.go)
	{ID: "kw-tk-7160", Brand: "Kenwood", Name: "TK-7160 / TK-8160", Aliases: []string{"TK-7160", "TK-8160", "TK-7160K", "TK-7160M", "TK-8160K", "TK-8160M"},
		Type: "analog", Drivers: []string{"kw-tk7160k", "kw-tk7160m", "kw-tk8160k", "kw-tk8160m"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNoteCh("TK7160RadioK / TK7160RadioM / TK8160RadioK / TK8160RadioM") + btmCatNote},
	{ID: "kw-tk-7162", Brand: "Kenwood", Name: "TK-7162", Aliases: []string{"TK-7162"},
		Type: "analog", Drivers: []string{"kw-tk7162"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNoteCh("TK7162Radio") + btmCatNote},
	// Kenwood TK-690 / TK-790 / TK-890 (tk690.py di CHIRP, drv_kwtk690.go)
	{ID: "kw-tk-690", Brand: "Kenwood", Name: "TK-690 / TK-790 / TK-890", Aliases: []string{"TK-690", "TK-790", "TK-890", "TK-690H", "TK-790H", "TK-890H"},
		Type: "analog", Drivers: []string{"kw-tk690", "kw-tk790", "kw-tk890"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNote("TK690Radio / TK790Radio / TK890Radio") + btmCatNote},
}
