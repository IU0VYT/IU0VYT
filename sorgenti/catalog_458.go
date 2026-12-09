// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.58: cinque palmari e un veicolare con i driver di CHIRP del dicembre 2026:
// br3.py, v8plus.py, v6.py, thk20.py, kguv96g.py e bridgecom_bcm.py.

var catalog458 = []catItem{
	{ID: "bor-br-3", Brand: "Boristone", Name: "BR-3", Aliases: []string{"BR3", "Boristone BR3"}, Type: "analog", Drivers: []string{"bor-br3"},
		Notes: chirpNote("BoristoneBR3")},
	{ID: "ww-vev-v8-plus", Brand: "Weierwei", Name: "VEV-V8 Plus", Aliases: []string{"VEV V8 Plus", "V8 Plus", "V8+"}, Type: "analog", Drivers: []string{"ww-vev-v8plus"},
		Notes: chirpNoteCh("VEVV8PlusRadio")},
	{ID: "ww-vev-v6", Brand: "Weierwei", Name: "VEV-V6", Aliases: []string{"VEV V6", "V6"}, Type: "analog", Drivers: []string{"ww-vev-v6"},
		Notes: chirpNoteCh("VEVV6Radio")},
	{ID: "kw-th-k20", Brand: "Kenwood", Name: "TH-K20A / TH-K20E", Aliases: []string{"TH-K20", "THK20", "TH-K20A", "TH-K20E"}, Type: "analog", Drivers: []string{"kw-thk20"},
		Links: []catLink{info("Sito Kenwood", kenwoodWeb)}, Notes: chirpNoteCh("THK20Radio")},
	{ID: "wx-kg-uv96g", Brand: "Wouxun", Name: "KG-UV96G", Aliases: []string{"KGUV96G", "KG-UV96"}, Type: "gmrs", Drivers: []string{"wx-kguv96g"},
		Notes: chirpNote("KGUV96GRadio")},
	{ID: "bc-bcm-220", Brand: "BridgeCom", Name: "BCM-220", Aliases: []string{"BCM220", "BridgeCom BCM220"}, Type: "analog", Drivers: []string{"bc-bcm220"},
		Notes: chirpNote("BCM220Radio") + mobCatNote},
}
