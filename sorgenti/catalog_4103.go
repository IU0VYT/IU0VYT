// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.103: Retevis RA619 (PMR446), dal programma del costruttore (drv_ra619.go);
// Retevis RT73 e RB22, famiglia Kydera, da fonti libere (drv_kydera.go)
// Ailunce HD1 e HD2, da una fonte libera (drv_hd1.go)

var catalog4103 = []catItem{
	{ID: "rtv-ra619", Brand: "Retevis", Name: "RA619", Aliases: []string{"RA-619"}, Models: []string{"RA619"}, Type: "pmr", Drivers: []string{"rt-ra619"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rtv-rt73", Brand: "Retevis", Name: "RT73", Aliases: []string{"RT-73", "Kydera CDR-300UV"}, Type: "dmr", Drivers: []string{"kyd-rt73"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rdd-db25-d", Brand: "Radioddity", Name: "DB25-D", Aliases: []string{"DB25D", "Kydera CDR-300UV", "Retevis RT73"}, Type: "dmr", Drivers: []string{"kyd-rt73"}, Links: []catLink{info("Download center Radioddity", rddDown)}},
	{ID: "rtv-hd1", Brand: "Retevis", Name: "HD1", Aliases: []string{"Ailunce HD1", "HD-1", "Ailunce HD1 GPS"}, Type: "dmr", Drivers: []string{"rt-hd1"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rtv-hd2", Brand: "Retevis", Name: "HD2", Aliases: []string{"Ailunce HD2", "HD-2", "Ailunce HD2 GPS"}, Type: "dmr", Drivers: []string{"rt-hd2"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
	{ID: "rtv-rb22", Brand: "Retevis", Name: "RB22", Aliases: []string{"RB-22"}, Type: "dmr", Drivers: []string{"kyd-rb22"}, Links: []catLink{info("Programmi Retevis", rtvDown)}},
}
