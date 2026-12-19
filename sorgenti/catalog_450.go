// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.50: veicolari VHF / UHF (punto 5 dell'ordine dei lavori) e altri modelli nuovi.

const kwTmCatNote = "Veicolare. " + kwLiveCatNote

const btmCatNote = " Veicolare. Non provata su una radio vera: prima la sola lettura."

var catalog450 = []catItem{
	// Kenwood programmate un canale per volta (drv_kwlive.go)
	{ID: "kw-tm-271", Brand: "Kenwood", Name: "TM-271A / TM-271E", Aliases: []string{"TM-271", "TM-271A", "TM-271E"}, Type: "analog",
		Drivers: []string{"kw-tm271"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	{ID: "kw-tm-281", Brand: "Kenwood", Name: "TM-281A / TM-281E", Aliases: []string{"TM-281", "TM-281A", "TM-281E"}, Type: "analog",
		Drivers: []string{"kw-tm281"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	{ID: "kw-tm-471", Brand: "Kenwood", Name: "TM-471A / TM-471E", Aliases: []string{"TM-471", "TM-471A", "TM-471E"}, Type: "analog",
		Drivers: []string{"kw-tm471"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	{ID: "kw-tm-v71", Brand: "Kenwood", Name: "TM-V71A / TM-V71E", Aliases: []string{"TM-V71", "TM-V71A", "TM-V71E"}, Type: "analog",
		Drivers: []string{"kw-tmv71"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote},
	{ID: "kw-tm-d710", Brand: "Kenwood", Name: "TM-D710A / TM-D710E", Aliases: []string{"TM-D710", "TM-D710A", "TM-D710E"}, Type: "analog",
		Drivers: []string{"kw-tmd710", "kw-tmd710-clone"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote + kwD710CloneNote},
	{ID: "kw-tm-d710g", Brand: "Kenwood", Name: "TM-D710GA / TM-D710GE", Aliases: []string{"TM-D710G", "TM-D710GA", "TM-D710GE"}, Type: "analog",
		Drivers: []string{"kw-tmd710g", "kw-tmd710g-clone"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: kwTmCatNote + kwD710CloneNote},
	// famiglia di btech.py (drv_btmobile.go): veicolari BTECH, QYT, WACCOM, Luiton, Anysecu, Radioddity
	{ID: "bt-uv-2501", Brand: "BTECH", Name: "UV-2501", Type: "analog", Drivers: []string{"bt-uv2501"},
		Notes: chirpNote("UV2501") + btmCatNote},
	{ID: "bt-uv-2501-220", Brand: "BTECH", Name: "UV-2501+220", Type: "analog", Drivers: []string{"bt-uv2501-220"},
		Notes: chirpNote("UV2501_220") + btmCatNote},
	{ID: "bt-uv-5001", Brand: "BTECH", Name: "UV-5001", Type: "analog", Drivers: []string{"bt-uv5001"},
		Notes: chirpNote("UV5001") + btmCatNote},
	{ID: "waccom-mini-8900", Brand: "WACCOM", Name: "MINI-8900", Aliases: []string{"Juentai JT-6188 Plus", "JT-6188 Plus"}, Type: "analog", Drivers: []string{"waccom-mini8900"},
		Notes: chirpNote("MINI8900") + btmCatNote},
	{ID: "qyt-kt-uv980", Brand: "QYT", Name: "KT-UV980", Aliases: []string{"Jetstream JT2705M", "JT2705M"}, Type: "analog", Drivers: []string{"qyt-ktuv980"},
		Notes: chirpNote("KTUV980") + btmCatNote},
	{ID: "qyt-kt-8900", Brand: "QYT", Name: "KT-8900", Aliases: []string{"KT8900", "Juentai JT-6188 Mini", "JT-6188 Mini", "Sainsonic GT-890", "GT-890", "Zastone MP-300", "MP-300"}, Type: "analog", Drivers: []string{"qyt-kt8900"},
		Notes: chirpNote("KT9800") + btmCatNote},
	{ID: "qyt-kt-8900r", Brand: "QYT", Name: "KT-8900R", Aliases: []string{"KT8900R"}, Type: "analog", Drivers: []string{"qyt-kt8900r"},
		Notes: chirpNote("KT9800R") + btmCatNote},
	{ID: "luiton-lt-588uv", Brand: "Luiton", Name: "LT-588UV", Type: "analog", Drivers: []string{"luiton-lt588uv"},
		Notes: chirpNote("LT588UV") + btmCatNote},
	{ID: "bt-uv-25x2", Brand: "BTECH", Name: "UV-25X2", Aliases: []string{"UV-25X2 G2"}, Type: "analog", Drivers: []string{"bt-uv25x2", "bt-uv25x2-g2"},
		Notes: chirpNote("UV25X2") + btmCatNote},
	{ID: "bt-uv-25x4", Brand: "BTECH", Name: "UV-25X4", Aliases: []string{"UV-25X4 G2"}, Type: "analog", Drivers: []string{"bt-uv25x4", "bt-uv25x4-g2"},
		Notes: chirpNote("UV25X4") + btmCatNote},
	{ID: "bt-uv-50x2", Brand: "BTECH", Name: "UV-50X2", Aliases: []string{"UV-50X2 G2"}, Type: "analog", Drivers: []string{"bt-uv50x2", "bt-uv50x2-g2"},
		Notes: chirpNote("UV50X2") + btmCatNote},
	{ID: "qyt-kt-7900d", Brand: "QYT", Name: "KT-7900D", Aliases: []string{"KT7900D", "Surecom S-KT8900D", "S-KT8900D", "Radioddity QB25", "QB25"}, Type: "analog", Drivers: []string{"qyt-kt7900d"},
		Notes: chirpNote("KT7900D") + btmCatNote},
	{ID: "qyt-kt-8900d", Brand: "QYT", Name: "KT-8900D", Aliases: []string{"KT8900D", "OTG Radio v1"}, Type: "analog", Drivers: []string{"qyt-kt8900d"},
		Notes: chirpNote("KT8900D") + btmCatNote},
	{ID: "qyt-kt-5800", Brand: "QYT", Name: "KT-5800", Aliases: []string{"KT5800"}, Type: "analog", Drivers: []string{"qyt-kt5800"},
		Notes: chirpNote("KT5800") + btmCatNote},
	{ID: "qyt-kt-980plus", Brand: "QYT", Name: "KT-980 Plus", Aliases: []string{"KT980PLUS", "KT-980PLUS"}, Type: "analog", Drivers: []string{"qyt-kt980plus"},
		Notes: chirpNote("KT980PLUS") + btmCatNote},
	{ID: "rdty-db25-g", Brand: "Radioddity", Name: "DB25-G", Type: "gmrs", Drivers: []string{"rdty-db25g"},
		Notes: chirpNote("DB25G") + btmCatNote},
	{ID: "qyt-kt-wp12", Brand: "QYT", Name: "KT-WP12", Aliases: []string{"KT-9900"}, Type: "analog", Drivers: []string{"qyt-ktwp12"},
		Notes: chirpNote("KTWP12") + btmCatNote},
	{ID: "anysecu-wp-9900", Brand: "Anysecu", Name: "WP-9900", Type: "analog", Drivers: []string{"anysecu-wp9900"},
		Notes: chirpNote("WP9900") + btmCatNote},
	{ID: "qyt-kt-5000", Brand: "QYT", Name: "KT-5000", Type: "analog", Drivers: []string{"qyt-kt5000"},
		Notes: chirpNote("KT5000") + btmCatNote},
	{ID: "bt-gmrs-20v2", Brand: "BTECH", Name: "GMRS-20V2", Type: "gmrs", Drivers: []string{"bt-gmrs20v2"},
		Notes: chirpNote("GMRS20V2") + btmCatNote},
	{ID: "bt-gmrs-50x1", Brand: "BTECH", Name: "GMRS-50X1", Type: "gmrs", Drivers: []string{"bt-gmrs50x1"},
		Notes: chirpNote("GMRS50X1") + btmCatNote},
	{ID: "bt-gmrs-50v2", Brand: "BTECH", Name: "GMRS-50V2", Type: "gmrs", Drivers: []string{"bt-gmrs50v2"},
		Notes: chirpNote("GMRS50V2") + btmCatNote},
	// famiglia AnyTone AT-778UV (drv_at778.go)
	{ID: "at-778uv", Brand: "AnyTone", Name: "AT-778UV", Aliases: []string{"778UV", "AT-778UV VOX", "778UV VOX"}, Type: "analog", Drivers: []string{"at-778uv", "at-778uvvox"},
		Notes: chirpNote("AnyTone778UV") + btmCatNote},
	{ID: "rtv-rt95", Brand: "Retevis", Name: "RT95", Aliases: []string{"RT95 VOX"}, Type: "analog", Drivers: []string{"rt-rt95", "rt-rt95vox"},
		Notes: chirpNote("RetevisRT95") + btmCatNote},
	{ID: "crt-micron-uv", Brand: "CRT", Name: "Micron UV", Aliases: []string{"Micron UV V2"}, Type: "analog", Drivers: []string{"crt-micronuv", "crt-micronuvv2"},
		Notes: chirpNote("CRTMicronUV") + btmCatNote},
	{ID: "mid-dbr2500", Brand: "Midland", Name: "DBR2500", Type: "analog", Drivers: []string{"mid-dbr2500"},
		Notes: chirpNote("MidlandDBR2500") + btmCatNote},
	{ID: "yed-yc-m04vus", Brand: "Yedro", Name: "YC-M04VUS", Type: "analog", Drivers: []string{"yed-ycm04vus"},
		Notes: chirpNote("YedroYCM04vus") + btmCatNote},
}
