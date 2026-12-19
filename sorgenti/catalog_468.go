// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.68: modelli nuovi di CHIRP (12/2026): retevis_rt22.py (WLN KD-C1T),
// retevis_rb48plus.py, kg989g.py, anytone_at5189.py.

var catalog468 = []catItem{
	{ID: "wln-kd-c1t", Brand: "WLN", Name: "KD-C1T", Aliases: []string{"KDC1T", "KD-C1 Type-C"}, Type: "pmr", Drivers: []string{"wln-kdc1t"},
		Notes: chirpNote("KDC1T")},
	{ID: "rtv-rb48-plus", Brand: "Retevis", Name: "RB48 Plus", Aliases: []string{"RB48Plus", "RB48+"}, Type: "gmrs", Drivers: []string{"rt-rb48plus"},
		Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: chirpNote("RB48PlusRadio") + usNote},
	{ID: "wx-kg-989g", Brand: "Wouxun", Name: "KG-989G", Aliases: []string{"KG989G"}, Type: "gmrs", Drivers: []string{"wx-kg989g"},
		Notes: chirpNote("KG989GRadio") + usNote},
	{ID: "at-5189", Brand: "AnyTone", Name: "AT-5189", Aliases: []string{"AT5189", "QX-589"}, Type: "analog", Drivers: []string{"at-5189"},
		Notes: chirpNote("AnyToneAT5189") + mobCatNote},
}
