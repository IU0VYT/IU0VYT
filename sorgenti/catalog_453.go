// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Catalogo, voci della 4.53 (punto 5): veicolari Icom e Yaesu con i driver di
// CHIRP ic2100.py, ic2200.py, ic208.py, ic2720.py, ic2300.py, ic2820.py,
// id800.py, id5100.py, ft1802.py e ft1500m.py.
// (le Icom rispondono alla richiesta del modello: «Identifica» le riconosce)
const icMobCatNote = " Veicolare. Non provata su una radio vera: prima la sola lettura."
const dstarCatNote = " Fra le impostazioni ci sono gli elenchi dei nominativi D-STAR."

var catalog453 = []catItem{
	{ID: "ic-2100h", Brand: "Icom", Name: "IC-2100H", Aliases: []string{"IC-2100"}, Type: "analog", Drivers: []string{"ic-2100h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("IC2100Radio") + icMobCatNote},
	{ID: "ic-2200h", Brand: "Icom", Name: "IC-2200H", Aliases: []string{"IC-2200"}, Type: "analog", Drivers: []string{"ic-2200h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNote("IC2200Radio") + dstarCatNote + icMobCatNote},
	{ID: "ic-208h", Brand: "Icom", Name: "IC-208H", Aliases: []string{"IC-208", "IC-E208"}, Type: "analog", Drivers: []string{"ic-208h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("IC208Radio") + icMobCatNote},
	{ID: "ic-2720h", Brand: "Icom", Name: "IC-2720H", Aliases: []string{"IC-2720", "IC-2725E"}, Type: "analog", Drivers: []string{"ic-2720h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("IC2720Radio") + icMobCatNote},
	{ID: "ic-2300h", Brand: "Icom", Name: "IC-2300H", Aliases: []string{"IC-2300"}, Type: "analog", Drivers: []string{"ic-2300h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNote("IC2300Radio") + icMobCatNote},
	{ID: "ic-2820h", Brand: "Icom", Name: "IC-2820H", Aliases: []string{"IC-2820", "IC-E2820"}, Type: "analog", Drivers: []string{"ic-2820h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNote("IC2820Radio") + dstarCatNote + icMobCatNote},
	{ID: "ic-id-800h", Brand: "Icom", Name: "ID-800H", Aliases: []string{"ID-800"}, Type: "analog", Drivers: []string{"ic-id800h"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNote("ID800v2Radio") + dstarCatNote + icMobCatNote},
	{ID: "ic-id-4100", Brand: "Icom", Name: "ID-4100A / ID-4100E", Aliases: []string{"ID-4100", "ID-4100A", "ID-4100E"}, Type: "analog", Drivers: []string{"ic-id4100"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("ID4100Radio") + icMobCatNote},
	{ID: "ic-id-5100", Brand: "Icom", Name: "ID-5100A / ID-5100E", Aliases: []string{"ID-5100", "ID-5100A", "ID-5100E"}, Type: "analog", Drivers: []string{"ic-id5100"},
		Links: []catLink{info("Sito Icom", icomWeb)}, Notes: chirpNoteCh("ID5100Radio") + icMobCatNote},
	{ID: "ys-ft-1802m", Brand: "Yaesu", Name: "FT-1802M", Aliases: []string{"FT-1802", "FT-1802E"}, Type: "analog", Drivers: []string{"ys-ft1802"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT1802Radio") + mobCatNote},
	{ID: "ys-ft-1500m", Brand: "Yaesu", Name: "FT-1500M", Aliases: []string{"FT-1500"}, Type: "analog", Drivers: []string{"ys-ft1500m"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNoteCh("FT1500Radio") + mobCatNote},
}
