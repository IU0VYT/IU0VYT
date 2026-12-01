// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.48: modelli ricavati dai programmi dei costruttori (punto 4 dell'ordine dei
// lavori), secondo blocco. Gemelle Retevis dei programmi nativi: RT17, RT617, RT67,
// RT667 (programma della RT47), RB635 (programma della RB19), RT618 (programma della
// RT18). FRS o PMR446 come dicono i file di configurazione dei loro programmi.

func rtv448(of string) string {
	return "Stesso programma del costruttore della Retevis " + of + ", che CHIRP conosce: il dialogo, la memoria dei canali (16, senza nomi) e le impostazioni sono quelli. " +
		"Non provata su una radio vera: prima la sola lettura."
}

var catalog448 = []catItem{
	{ID: "rtv-rt17", Brand: "Retevis", Name: "RT17", Type: "gmrs", Drivers: []string{"rt-rt17"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rtv448("RT47") + fixedNote("FRS")},
	{ID: "rtv-rt617", Brand: "Retevis", Name: "RT617", Type: "pmr", Drivers: []string{"rt-rt617"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rtv448("RT47") + fixedNote("PMR446")},
	{ID: "rtv-rt67", Brand: "Retevis", Name: "RT67", Type: "gmrs", Drivers: []string{"rt-rt67"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rtv448("RT47") + fixedNote("FRS")},
	{ID: "rtv-rt667", Brand: "Retevis", Name: "RT667", Type: "pmr", Drivers: []string{"rt-rt667"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rtv448("RT47") + fixedNote("PMR446")},
	{ID: "rtv-rb635", Brand: "Retevis", Name: "RB635", Type: "pmr", Drivers: []string{"rt-rb635"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rtv448("RB19") + fixedNote("PMR446")},
	{ID: "rtv-rt618", Brand: "Retevis", Name: "RT618", Type: "pmr", Drivers: []string{"rt-rt618"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: rtv448("RT18") + " La password di programmazione non ferma la lettura né la scrittura (come in CHIRP con la RT18)."},
	// B3S (FRS) e B63S (PMR446): programmi .NET «BF480» con lo stesso codice (drv_bf480.go).
	// Per ora solo i canali.
	{ID: "rtv-b3s", Brand: "Retevis", Name: "B3S", Type: "gmrs", Drivers: []string{"rt-b3s"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: bf480Note},
	{ID: "rtv-b63s", Brand: "Retevis", Name: "B63S", Type: "pmr", Drivers: []string{"rt-b63s"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: bf480Note},
	// 4.49: H777D, due versioni con lo stesso programma del costruttore (FRS e PMR)
	{ID: "rtv-h777d-frs", Brand: "Retevis", Name: "H777D (FRS)", Aliases: []string{"H777D"}, Type: "gmrs", Drivers: []string{"rt-h777d-frs"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: h777dNote},
	{ID: "rtv-h777d-pmr", Brand: "Retevis", Name: "H777D (PMR)", Aliases: []string{"H777D PMR446"}, Type: "pmr", Drivers: []string{"rt-h777d-pmr"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: h777dNote},
	// 4.49: RT22MAX (programma «RT22MX-Software-Win 0615», famiglia della RT22)
	{ID: "rtv-rt22max", Brand: "Retevis", Name: "RT22MAX", Aliases: []string{"RT22MX", "RT22 MAX"}, Type: "gmrs", Drivers: []string{"rt-rt22max"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt22maxNote},
	// 4.49: RT7 (programma «RT7 Programming Software», famiglia della BF-888S)
	{ID: "rtv-rt7", Brand: "Retevis", Name: "RT7", Type: "analog", Drivers: []string{"rt-rt7"}, Links: []catLink{info("Programmi Retevis", rtvDown)},
		Notes: "Ricavata dal programma del costruttore: stessa famiglia della Baofeng BF-888S, 16 canali senza nomi e impostazioni. Non provata su una radio vera: prima la sola lettura."},
}
