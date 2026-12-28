// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.95: Retevis RT48 e RT648 (drv_rt21.go) e ripetitore Retevis RT97 a frequenze libere
// (drv_rt97.go), dai programmi del costruttore

var catalog495 = []catItem{
	{ID: "rtv-rt48", Brand: "Retevis", Name: "RT48", Aliases: []string{"RT-48"}, Type: "gmrs", Drivers: []string{"rt-rt48"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490 + rt48Note495},
	{ID: "rtv-rt648", Brand: "Retevis", Name: "RT648", Aliases: []string{"RT-648"}, Type: "pmr", Drivers: []string{"rt-rt648"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490 + rt48Note495},
	{ID: "rtv-rt97", Brand: "Retevis", Name: "RT97", Aliases: []string{"RT-97", "RT97 UHF", "RT97 VHF"}, Type: "analog", Drivers: []string{"rt-rt97"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt97Note},
}
