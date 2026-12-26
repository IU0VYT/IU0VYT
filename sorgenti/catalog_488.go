// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.88: Retevis RT83, palmare DMR ricavato dal programma del costruttore (punto 4
// dell'ordine dei lavori; drv_rt83.go). La nota di catalogo è quella della scheda.

var catalog488 = []catItem{
	{ID: "rtv-rt83", Brand: "Retevis", Name: "RT83", Aliases: []string{"RT-83"}, Type: "dmr", Drivers: []string{"rt-rt83"}, Links: rt68dLinks, Notes: rt83Note},
}
