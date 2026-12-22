// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.73: scheda del firmware libero deltafw per Quansheng UV-K1 / UV-K5 V3
// (richiesta di Daniele del 21/12/2026), nella stessa logica delle altre schede
// dei firmware non originali (catalog_472.go).

var catalog473 = []catItem{
	{ID: "qs-uv-k1-deltafw", Brand: "Quansheng", Name: "UV-K1 / UV-K5 V3 (firmware deltafw)", Aliases: []string{"deltafw", "UV-K1 deltafw", "UV-K5 V3 deltafw"},
		Type: "analog", Drivers: []string{deltaID}, FW: "k5",
		Links: []catLink{info("Firmware deltafw (qshosfw)", "https://github.com/qshosfw/deltafw-k1-k5v3/releases"), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
}
