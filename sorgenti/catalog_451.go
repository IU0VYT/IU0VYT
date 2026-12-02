// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Catalogo, voci della 4.51: veicolari Kenwood della serie TK-760G / TK-860G
// (driver di CHIRP tk760g.py, la stessa famiglia dei palmari TK-270G / TK-370G).
var catalog451 = []catItem{
	{ID: "kw-tk-760g", Brand: "Kenwood", Name: "TK-760G / TK-762G / TK-768G", Aliases: []string{"TK-760G", "TK-762G", "TK-768G"}, Type: "analog",
		Drivers: []string{"kw-tk760g", "kw-tk762g", "kw-tk768g"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNote("TK760G_Radios") + kwTkCatNote},
	{ID: "kw-tk-860g", Brand: "Kenwood", Name: "TK-860G / TK-862G / TK-868G", Aliases: []string{"TK-860G", "TK-862G", "TK-868G"}, Type: "analog",
		Drivers: []string{"kw-tk860g", "kw-tk862g", "kw-tk868g"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNote("TK860G_Radios") + kwTkCatNote},
	// driver di CHIRP tk8102.py
	{ID: "kw-tk-8102", Brand: "Kenwood", Name: "TK-7102 / TK-8102 / TK-7108 / TK-8108", Aliases: []string{"TK-7102", "TK-8102", "TK-7108", "TK-8108"}, Type: "analog",
		Drivers: []string{"kw-tk8102", "kw-tk7102", "kw-tk7108", "kw-tk8108"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNote("KenwoodTK8102Radio") + btmCatNote},
}
