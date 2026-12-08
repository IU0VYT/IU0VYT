// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Catalogo, voci della 4.52: veicolari con i driver di CHIRP anytone.py,
// leixen.py e th9000.py (punto 5) e Retevis RB86 dal programma del costruttore
// (punto 4).
const mobCatNote = " Veicolare: «Identifica» non la cerca, la scheda si sceglie a mano. Non provata su una radio vera: prima la sola lettura."

var catalog452 = []catItem{
	{ID: "at-5888uv", Brand: "AnyTone", Name: "AT-5888UV", Aliases: []string{"5888UV"}, Type: "analog", Drivers: []string{"at-5888uv"},
		Notes: chirpNote("AnyTone5888UVRadio") + mobCatNote},
	{ID: "intek-hr-2040", Brand: "Intek", Name: "HR-2040", Type: "analog", Drivers: []string{"intek-hr2040"},
		Notes: chirpNote("IntekHR2040Radio") + mobCatNote},
	{ID: "polmar-db-50m", Brand: "Polmar", Name: "DB-50M", Type: "analog", Drivers: []string{"polmar-db50m"},
		Notes: chirpNote("PolmarDB50MRadio") + mobCatNote},
	{ID: "pwx-db-750x", Brand: "Powerwerx", Name: "DB-750X", Type: "analog", Drivers: []string{"pwx-db750x"},
		Notes: chirpNoteCh("PowerwerxDB750XRadio") + mobCatNote},
	{ID: "lx-vv-898", Brand: "Leixen", Name: "VV-898", Aliases: []string{"Luiton LT-898UV", "LT-898UV"}, Type: "analog", Drivers: []string{"lx-vv898"},
		Notes: chirpNote("LeixenVV898Radio") + mobCatNote},
	{ID: "lx-vv-898s", Brand: "Leixen", Name: "VV-898S / VV-898E", Aliases: []string{"VV-898S", "VV-898E", "VV-898SP"}, Type: "analog",
		Drivers: []string{"lx-vv898s", "lx-vv898e", "lx-vv898s-2b", "lx-vv898e-2b"},
		Notes: chirpNote("LeixenVV898SRadio") + " Con il firmware dalla 1.06 la radio ha due banchi da 99 canali: va usata la scheda «(due banchi)»; " +
			"se la scheda non è quella giusta il programma lo dice e non legge." + mobCatNote},
	{ID: "jet-jt270m", Brand: "Jetstream", Name: "JT270M / JT270MH", Aliases: []string{"JT270M", "JT270MH"}, Type: "analog", Drivers: []string{"jet-jt270m", "jet-jt270mh"},
		Notes: chirpNote("JetstreamJT270MRadio") + " La JT270MH ha due banchi da 99 canali." + mobCatNote},
	{ID: "tyt-th-9000", Brand: "TYT", Name: "TH-9000 / TH-9000D", Aliases: []string{"TH-9000", "TH-9000D", "TH-9000D Plus", "TH9000"}, Type: "analog",
		Drivers: []string{"tyt-th9000-144", "tyt-th9000-220", "tyt-th9000-440"}, Links: []catLink{info("Sito TYT", tytWeb)},
		Notes: chirpNote("Th9000144Radio") + " Una scheda per ogni banda (144, 220, 440 MHz); vale anche per la TH-9000D Plus." + mobCatNote},
	{ID: "lui-lt-580", Brand: "Luiton", Name: "LT-580", Aliases: []string{"LT-580 VHF", "LT-580 UHF"}, Type: "analog", Drivers: []string{"lui-lt580-vhf", "lui-lt580-uhf"},
		Notes: chirpNote("Lt580VHFRadio") + " Una scheda per la versione VHF e una per la UHF." + mobCatNote},
	{ID: "rtv-rt9000d", Brand: "Retevis", Name: "RT9000D", Type: "analog",
		Drivers: []string{"rt-rt9000d-136", "rt-rt9000d-220", "rt-rt9000d-400", "rt-rt9000d-66"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: chirpNote("RT9000DVHFRadio") + " Una scheda per ogni versione (66-88, 136-174, 220-260, 400-490 MHz)." + mobCatNote},
	{ID: "rtv-rb86", Brand: "Retevis", Name: "RB86", Type: "gmrs", Drivers: []string{"rt-rb86"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: "Veicolare GMRS; non è in CHIRP. Protocollo e memoria ricavati dal programma del costruttore: canali con il nome, senza le impostazioni generali." + mobCatNote},
	// veicolari con i driver di CHIRP tk760.py, ft7800.py (FT-8800), retevis_ra25.py
	// e alinco.py (JT220M) (punto 5)
	{ID: "kw-tk-760", Brand: "Kenwood", Name: "TK-760 / TK-762 / TK-768", Aliases: []string{"TK-760", "TK-762", "TK-768"}, Type: "analog",
		Drivers: []string{"kw-tk760", "kw-tk762", "kw-tk768"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNoteCh("TK760_Radio") + " Serie VHF (la «G» ha una scheda sua)." + mobCatNote},
	{ID: "kw-tk-860", Brand: "Kenwood", Name: "TK-860 / TK-862 / TK-868", Aliases: []string{"TK-860", "TK-862", "TK-868"}, Type: "analog",
		Drivers: []string{"kw-tk860", "kw-tk862", "kw-tk868"}, Links: []catLink{info("Sito Kenwood", kenwoodWeb)},
		Notes: chirpNoteCh("TK860_Radio") + " Serie UHF (la «G» ha una scheda sua)." + mobCatNote},
	{ID: "ys-ft-8800", Brand: "Yaesu", Name: "FT-8800", Type: "analog", Drivers: []string{"ys-ft8800"}, Links: []catLink{info("Sito Yaesu", yaesuWeb)},
		Notes: chirpNote("FT8800Radio") + " Bibanda: 512 canali per il lato sinistro e 512 per il destro." + mobCatNote},
	{ID: "rtv-ra25", Brand: "Retevis", Name: "RA25", Type: "analog", Drivers: []string{"rt-ra25"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: chirpNote("RA25UVRadio") + mobCatNote},
	{ID: "at-779uv", Brand: "AnyTone", Name: "AT-779UV", Aliases: []string{"779UV"}, Type: "analog", Drivers: []string{"at-779uv"},
		Notes: chirpNote("AnyTone779UV") + " È la stessa radio della Retevis RA25 / Radioddity DB20-G." + mobCatNote},
	{ID: "rd-db20g", Brand: "Radioddity", Name: "DB20-G", Type: "gmrs", Drivers: []string{"rd-db20g"},
		Notes: chirpNote("RadioddityDB20G") + " È la stessa radio della AnyTone AT-779UV." + mobCatNote},
	{ID: "jet-jt220m", Brand: "Jetstream", Name: "JT220M", Type: "analog", Drivers: []string{"jet-jt220m"},
		Notes: chirpNoteCh("JT220MRadio") + " Veicolare a 220 MHz della famiglia Alinco DR-135." + mobCatNote},
}
