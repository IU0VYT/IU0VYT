// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.75: scheda del firmware non originale BARA (KG5ZZB) per la Radtel RT-950
// Pro (richiesta di Daniele del 21 e del 22/12/2026), nella stessa logica delle
// schede di nicFW950, Ferrite e Hiram (catalog_415.go).

var catalog475 = []catItem{
	{ID: "rtl-rt-950-pro-bara", Brand: "Radtel", Name: "RT-950 Pro (firmware BARA)", Aliases: []string{"BARA", "RT-950 Pro BARA", "KG5ZZB"}, Type: "analog",
		Drivers: []string{baraID}, FW: "bj9000", Links: []catLink{info("Firmware BARA (KG5ZZB)", "https://github.com/jeypnet/KG5ZZB-BARA-RT-950-Pro/releases")},
		Notes: "Firmware BARA, scritto dal suo autore (KG5ZZB): non è il firmware di Radtel, né nicFW950, né Ferrite. " +
			"Il programma legge e scrive i canali e le impostazioni; da questa scheda, con «⬆ Aggiorna il firmware…», si aggiorna BARA con il file .btf dell'autore o lo si sostituisce con un altro firmware. " +
			"Provato dal vero su una RT-950 Pro a dicembre 2026."},
}
