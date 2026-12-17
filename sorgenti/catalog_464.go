// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.64 (punto 5): veicolari con i driver di CHIRP ft8000r.py, th9800.py (Retevis MA1) e retevis_rt97s.py.

var catalog464 = []catItem{
	{ID: "ys-ft-8000r", Brand: "Yaesu", Name: "FT-8000R", Aliases: []string{"FT-8000", "FT8000R", "FT8000"}, Type: "analog", Drivers: []string{"ys-ft8000"},
		Links: []catLink{info("Sito Yaesu", yaesuWeb)}, Notes: chirpNote("FT8000RRadio") + mobCatNote},
	{ID: "rt-ma1", Brand: "Retevis", Name: "MA1", Aliases: []string{"MA-1", "Retevis MA1"}, Type: "analog", Drivers: []string{"rt-ma1"},
		Notes: chirpNote("RetevisMA1Radio") + mobCatNote},
	{ID: "rt-rt97s", Brand: "Retevis", Name: "RT97S", Aliases: []string{"RT-97S", "RT97S GMRS"}, Type: "gmrs", Drivers: []string{"rt-rt97s"},
		Notes: chirpNote("RT97SRadio") + " Ripetitore GMRS." + usNote},
}
