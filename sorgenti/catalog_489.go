// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.89: AnyTone AT-D168UV, palmare DMR (fatti dal programma libero qdmr, come i
// veicolari AT-D578UV della 4.86; in drv_anytone.go).
const at168Note = "Palmare DMR con 4000 canali, collegato con il suo cavo USB (porta seriale). Memoria e protocollo del programma " +
	"libero qdmr, per il quale è una AT-D878UV con poche differenze. Potenze: bassa 0,2 W, media 1 W, alta 2,5 W; la «turbo» (5 W) " +
	"si legge «alta» e resta com'è se non cambi livello. Si scrivono canali, zone e liste di scansione; delle impostazioni solo ID, " +
	"nome e testo di accensione, se li hai cambiati. «Identifica» la prova dopo tutte le altre radio. " +
	"Non provata su una radio vera: prima la sola lettura."

var catalog489 = []catItem{
	{ID: "at-d168uv", Brand: "AnyTone", Name: "AT-D168UV", Aliases: []string{"D168UV"},
		Type: "dmr", Drivers: []string{"at-d168uv"},
		Links: []catLink{info("Sito AnyTone", atWeb), info("qdmr (programma libero per radio DMR, GPL)", qdmrSite)}, Notes: at168Note},
}
