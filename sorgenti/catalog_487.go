// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.87: palmari DMR Retevis ricavati dai programmi del costruttore (punto 4
// dell'ordine dei lavori; drv_rt68d.go). La nota di catalogo è quella della scheda.

var rt68dLinks = []catLink{info("Programmi Retevis", rtvDown)}

var catalog487 = []catItem{
	{ID: "rtv-rt68d", Brand: "Retevis", Name: "RT68D", Aliases: []string{"RT-68D"}, Type: "dmr", Drivers: []string{"rt-rt68d"}, Links: rt68dLinks, Notes: rt68dNote},
	{ID: "rtv-rt668d", Brand: "Retevis", Name: "RT668D", Aliases: []string{"RT-668D"}, Type: "dmr", Drivers: []string{"rt-rt668d"}, Links: rt68dLinks, Notes: rt68dNote},
	{ID: "rtv-p4", Brand: "Retevis", Name: "P4", Aliases: []string{"MateTalk P4", "P-4"}, Type: "dmr", Drivers: []string{"rt-p4"}, Links: rt68dLinks, Notes: rt68dNote},
	{ID: "rtv-p64", Brand: "Retevis", Name: "P64", Aliases: []string{"MateTalk P64", "P-64"}, Type: "dmr", Drivers: []string{"rt-p64"}, Links: rt68dLinks, Notes: rt68dNote},
}
