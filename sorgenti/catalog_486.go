// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.86: veicolari DMR AnyTone AT-D578UV (punto 5 dell'ordine dei lavori; fatti
// dal programma libero qdmr, drv_anytone.go)

const at578Note = "Radio DMR veicolare con 4000 canali, collegata con il suo cavo USB (porta seriale). Memoria e protocollo del programma " +
	"libero qdmr; lettura e scrittura di canali e zone confrontate con qdmr. Si scrivono canali, zone e liste di scansione; delle " +
	"impostazioni solo ID, nome e testo di accensione, se li hai cambiati. «Identifica» la prova dopo tutte le altre radio. " +
	"Non provata su una radio vera: prima la sola lettura."

var catalog486 = []catItem{
	{ID: "at-d578uv", Brand: "AnyTone", Name: "AT-D578UV / AT-D578UV Pro", Aliases: []string{"D578UV", "AT-D578UV Pro", "D578UV Pro"},
		Type: "dmr", Drivers: []string{"at-d578uv"},
		Links: []catLink{info("Sito AnyTone", atWeb), info("qdmr (programma libero per radio DMR, GPL)", qdmrSite)}, Notes: at578Note},
	{ID: "at-d578uv2", Brand: "AnyTone", Name: "AT-D578UV II", Aliases: []string{"D578UVII", "AT-D578UVII", "D578UV2"},
		Type: "dmr", Drivers: []string{"at-d578uv2"},
		Links: []catLink{info("Sito AnyTone", atWeb), info("qdmr (programma libero per radio DMR, GPL)", qdmrSite)}, Notes: at578Note},
}
