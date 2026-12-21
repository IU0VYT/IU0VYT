// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.72: una scheda per ogni firmware non originale (richiesta di Daniele del
// 21/12/2026, come già per la Radtel RT-950 Pro dalla 4.58): Bajeton BJ-8300
// con TEMPRA (nuova), Quansheng con F4HWN, egzumer e IJV (le gestioni c'erano
// già, dentro le schede «UV-K5» e «UV-K1»: ora hanno la loro), TIDRADIO TD-H8
// con la modifica di nicsure.

const (
	tempraSite = "https://github.com/tempraturbo/BajetonBJ8300"
	// nota comune alle schede Quansheng dei firmware non originali
	k5AltNote = "Scheda dedicata a questo firmware non originale: canali e impostazioni si leggono e si scrivono solo se la radio ha questo firmware " +
		"(con un altro il programma si ferma senza scrivere e indica la scheda giusta). Con «⬆ Aggiorna il firmware…» lo aggiorni, lo sostituisci " +
		"con un altro firmware o rimetti quello originale: radio spenta e riaccesa tenendo premuto il PTT, poi il file .bin. " +
		"Dopo un cambio di firmware usa la scheda di quel firmware. Prima di cambiare firmware salva una copia dei canali."
)

var catalog472 = []catItem{
	{ID: "bj-8300-tempra", Brand: "Bajeton", Name: "BJ-8300 (firmware TEMPRA)", Aliases: []string{"TEMPRA", "BJ-8300 TEMPRA", "Baojie BJ-8300 TEMPRA"}, Type: "analog",
		Drivers: []string{tempraID}, FW: "anc",
		Links: []catLink{info("Firmware TEMPRA (tempraturbo)", tempraSite+"/releases"), info("Documentazione di TEMPRA", tempraSite+"/wiki/English"),
			info("Pagina dei download Bajeton", bjDown)},
		Notes: "Firmware TEMPRA, non originale, ricavato dal suo autore dal firmware di Bajeton V0.12: 16 banchi di canali, ascolto triplo, APRS e Morse. " +
			"Il programma legge e scrive i canali, i banchi e le impostazioni con le versioni di TEMPRA dalla V3.8T alla V4.6T; se la radio ha il firmware originale si ferma senza scrivere. " +
			"Con «⬆ Aggiorna il firmware…» si aggiorna TEMPRA con il suo file .anc oppure si torna al firmware originale con il file .anc di Bajeton (stesso caricatore: radio spenta, " +
			"poi accesa in modalità aggiornamento); dopo il ritorno usa la scheda «Bajeton BJ-8300». Non provata su una radio vera: prima la sola lettura."},
	{ID: "qs-uv-k5-f4hwn", Brand: "Quansheng", Name: "UV-K5 / UV-K6 / UV-5R Plus (firmware F4HWN)", Aliases: []string{"F4HWN", "UV-K5 F4HWN", "UV-K6 F4HWN", "UV-5R Plus F4HWN"},
		Type: "analog", Drivers: []string{"qs-uvk5-f4hwn"}, FW: "k5",
		Links: []catLink{info("Firmware F4HWN (armel)", "https://github.com/armel/uv-k5-firmware-custom/releases"), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
	{ID: "qs-uv-k5-egzumer", Brand: "Quansheng", Name: "UV-K5 / UV-K6 / UV-5R Plus (firmware egzumer)", Aliases: []string{"egzumer", "UV-K5 egzumer", "UV-K6 egzumer"},
		Type: "analog", Drivers: []string{"qs-uvk5-egz"}, FW: "k5",
		Links: []catLink{info("Firmware egzumer", "https://github.com/egzumer/uv-k5-firmware-custom/releases"), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
	{ID: "qs-uv-k5-ijv", Brand: "Quansheng", Name: "UV-K5 (firmware IJV V3)", Aliases: []string{"IJV", "IJV V3", "UV-K5 IJV"},
		Type: "analog", Drivers: []string{"qs-uvk5-ijv3", "qs-uvk5-ijv3x"}, FW: "k5",
		Links: []catLink{info("Firmware IJV (IU0IJV)", ijvSite), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
	{ID: "qs-uv-k1-f4hwn", Brand: "Quansheng", Name: "UV-K1 / UV-K5 V3 (firmware F4HWN Fusion)", Aliases: []string{"F4HWN Fusion", "UV-K1 F4HWN", "UV-K5 V3 F4HWN"},
		Type: "analog", Drivers: []string{"qs-uvk1-f4hwn5"}, FW: "k5",
		Links: []catLink{info("Firmware F4HWN Fusion (armel)", f4hwnFusion), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
	{ID: "qs-uv-k1-ijv", Brand: "Quansheng", Name: "UV-K5 V3 / UV-K1 (firmware IJV V4, V5, V6)", Aliases: []string{"IJV V4", "IJV V5", "IJV V6", "UV-K1 IJV", "UV-K5 V3 IJV"},
		Type: "analog", Drivers: []string{"qs-uvk5v3-ijv4", "qs-uvk5v3-ijv5", "qs-uvk5v3-ijv6"}, FW: "k5",
		Links: []catLink{info("Firmware IJV (IU0IJV)", ijvSite), info("Download center Quansheng", qsDown)},
		Notes: k5AltNote},
	{ID: "tid-td-h8-nicmod", Brand: "TIDRADIO", Name: "TD-H8 (firmware modificato da nicsure)", Aliases: []string{"TD-H8 nicsure", "NICSURE MODH8", "NICMODH8"},
		Type: "analog", Drivers: []string{"td-tdh8", "td-tdh8ham", "td-tdh8gmrs"}, FW: "tdh",
		Links: []catLink{info("File della modifica (nicsure)", "https://github.com/nicsure/TD-H8-Engineering"), info("Programmi TIDRADIO", tidDown)},
		Notes: "Modifica del firmware originale della TD-H8 pubblicata da nicsure nel 2023 (file .bin, non più aggiornata). Il programma la carica con «⬆ Aggiorna il firmware…» e, " +
			"con il file .BIN di TIDRADIO, rimette il firmware originale. Canali e impostazioni usano la gestione della TD-H8 originale: con la modifica potrebbero non leggersi, " +
			"e in quel caso il programma si ferma senza scrivere. Non provata su una radio vera: prima la sola lettura."},
}
