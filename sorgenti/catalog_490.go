// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.90: radio ricavate dai programmi dei costruttori Retevis, Radtel e Baofeng
// (drv_rt21.go, drv_small.go, drv_h777.go) e veicolare Retevis R1

const (
	native490Note = "16 canali senza nome. Protocollo e memoria ricavati dal programma del costruttore: canali, impostazioni e password di programmazione, che non ferma né la lettura né la scrittura. Non provata su una radio vera: prima la sola lettura."
	r1Note490     = "Veicolare: il programma del costruttore e la sua memoria di fabbrica sono gli stessi, byte per byte, della RT9000D 400-490 MHz. Non provata su una radio vera: prima la sola lettura."
)

var catalog490 = []catItem{
	{ID: "rtv-rb37", Brand: "Retevis", Name: "RB37", Type: "analog", Drivers: []string{"rt-rb37"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-rb637", Brand: "Retevis", Name: "RB637", Type: "pmr", Drivers: []string{"rt-rb637"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-rb689", Brand: "Retevis", Name: "RB689", Type: "pmr", Drivers: []string{"rt-rb689"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-rt48h", Brand: "Retevis", Name: "RT48H", Type: "analog", Drivers: []string{"rt-rt48h"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-rt648h", Brand: "Retevis", Name: "RT648H", Type: "pmr", Drivers: []string{"rt-rt648h"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-c5b", Brand: "Retevis", Name: "C5B", Aliases: []string{"MateTalk C5B", "C-5B"}, Type: "gmrs", Drivers: []string{"rt-c5b"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-c65b", Brand: "Retevis", Name: "C65B", Aliases: []string{"MateTalk C65B", "C-65B"}, Type: "analog", Drivers: []string{"rt-c65b"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: rt21Note490},
	{ID: "rtv-rt46", Brand: "Retevis", Name: "RT46", Type: "analog", Drivers: []string{"rt-rt46"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: native490Note},
	{ID: "rtv-r1", Brand: "Retevis", Name: "R1", Aliases: []string{"Retevis R1"}, Type: "analog", Drivers: []string{"rt-rt9000d-400"}, Links: []catLink{info("Programmi Retevis", rtvDown)}, Notes: r1Note490 + mobCatNote},
	{ID: "rtl-kdc70", Brand: "Radtel", Name: "KDC70", Aliases: []string{"KD-C70", "KD-C1 Plus"}, Type: "analog", Drivers: []string{"rtl-kdc70"}, Links: []catLink{info("Programmi Radtel", rtlDown)}, Notes: native490Note},
	{ID: "rtl-rt-12", Brand: "Radtel", Name: "RT12", Aliases: []string{"RT-12"}, Type: "analog", Drivers: []string{"rtl-rt12"}, Links: []catLink{info("Programmi Radtel", rtlDown)}, Notes: native490Note},
	{ID: "rtl-rt-67", Brand: "Radtel", Name: "RT-67", Aliases: []string{"H300", "Radtel H300"}, Type: "analog", Drivers: []string{"rtl-rt67"}, Links: []catLink{info("Programmi Radtel", rtlDown)}, Notes: native490Note},
	{ID: "rtl-a09", Brand: "Radtel", Name: "A09", Aliases: []string{"RT-A09"}, Type: "analog", Drivers: []string{"rtl-a09"}, Links: []catLink{info("Programmi Radtel", rtlDown)}, Notes: native490Note},
	{ID: "rtl-n1", Brand: "Radtel", Name: "N1", Aliases: []string{"RT519A", "RT-519A"}, Type: "analog", Drivers: []string{"rtl-n1"}, Links: []catLink{info("Programmi Radtel", rtlDown)}, Notes: native490Note},
	{ID: "rtl-rt-88", Brand: "Radtel", Name: "RT88", Aliases: []string{"RT-88"}, Type: "analog", Drivers: []string{"rtl-rt88"}, Links: []catLink{info("Programmi Radtel", rtlDown)}},
}
