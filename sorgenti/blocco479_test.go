//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.79: impostazioni della Baojie BJ-318. L'immagine di prova di CHIRP è quella
// della LT-725UV, dove le voci proprie della BJ-318 sono vuote (FF): con lo
// squelch a FF la scheda delle impostazioni di CHIRP si ferma con un errore
// (lt725uv.py, variabile «sqla» mai assegnata). Per il confronto si mettono
// valori validi: squelch 4 e volume 8 dei due lati, colori dei due schermi,
// frequenza della radio FM 87,5 MHz.
func init() {
	chirpImagePatch["bj-318"] = func(b []byte) {
		b[793], b[921] = 4, 4
		b[794], b[922] = 8, 8
		b[755], b[756] = 0, 0
		b[757], b[758] = 0x03, 0x6B
	}
}
