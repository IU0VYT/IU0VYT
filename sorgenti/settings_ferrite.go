// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite: impostazioni (4.51).
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ferrite_RT950Pro_ffw_e_installazione_2026-12-02.md:
// la posizione di ogni voce nel record delle impostazioni (414 byte nella
// versione del 30/11/2026, 425 il 02/12/2026: le voci nuove si aggiungono solo
// in coda) e i valori ammessi. Nessuna riga del codice dell'autore è copiata.
// Qui ci sono solo le voci di cui la scheda dà con certezza posizione, valori e
// significato; i nomi delle scelte che la radio mostra in inglese restano in
// inglese, come sullo schermo. La radio controlla il record che riceve: un
// valore fuori posto torna a quello di fabbrica, e regione, PIN, blocchi e porte
// restano quelli della radio qualunque cosa si mandi.

import (
	"fmt"
	"sync"
)

// fusi orari della voce «tz», in quarti d'ora
var ferTZ = []int{-48, -44, -40, -38, -36, -32, -28, -24, -20, -16, -14, -12, -8, -4, 0, 4, 8, 12, 14, 16, 18, 20, 22, 23, 24,
	26, 28, 32, 35, 36, 38, 40, 42, 44, 48, 51, 52, 56}

func ferTZNames() []string {
	out := make([]string, len(ferTZ))
	for i, q := range ferTZ {
		sign := "+"
		if q < 0 {
			sign, q = "−", -q
		}
		out[i] = fmt.Sprintf("UTC%s%d:%02d", sign, q/4, q%4*15)
	}
	return out
}

func ferVals(from, n int) []byte {
	o := make([]byte, n)
	for i := range o {
		o[i] = byte(from + i)
	}
	return o
}

// posizioni nel record (non nell'immagine: ferSetTable aggiunge ferSetBase)
var ferSetDefs = []rtvSet{
	{"tz", "Fuso orario", 74, 0xFF, rtvSeq(38), ferTZNames()},
	{"clock", "Formato dell'ora", 75, 0xFF, rtvSeq(2), []string{"24 ore", "12 ore"}},
	{"clockgps", "Ora dal GPS", 76, 0x01, nil, nil},
	{"units", "Unità di misura", 77, 0xFF, rtvSeq(3), []string{"Metriche", "Imperiali", "Nautiche"}},
	{"layout", "Schermata principale", 78, 0xFF, rtvSeq(3), []string{"Watch", "Single + scope", "Watch + activity"}},
	{"theme", "Tema dello schermo", 79, 0xFF, rtvSeq(5), []string{"Dark", "Daylight", "Night red", "Cyberpunk", "Colour"}},
	{"coordfmt", "Formato delle coordinate", 252, 0xFF, rtvSeq(4), []string{"Gradi decimali", "Gradi e minuti (DDM)", "Gradi, minuti e secondi (DMS)", "Locatore"}},
	{"lpm", "Risparmio della batteria", 306, 0xFF, rtvSeq(3), []string{"Spento", "Acceso", "Automatico"}},
	{"lpmbelow", "Risparmio automatico sotto il livello della batteria", 307, 0xFF, []byte{10, 20, 30, 40}, []string{"10%", "20%", "30%", "40%"}},
	{"keypadlight", "Luce della tastiera", 339, 0xFF, rtvSeq(4), []string{"Spenta", "Con lo schermo", "Alla pressione di un tasto", "Sempre accesa"}},
	{"leds", "LED", 340, 0xFF, rtvSeq(3), []string{"Spenti", "Ricezione e trasmissione", "Ricezione, trasmissione e battito"}},
	{"dtmfside", "Toni DTMF in altoparlante", 343, 0x01, nil, nil},
	{"arrivaltone", "Tono di arrivo a destinazione", 344, 0x01, nil, nil},
	{"tonelevel", "Livello dei toni", 363, 0xFF, rtvSeq(3), []string{"Basso", "Normale", "Alto"}},
	{"tailmode", "Eliminazione della coda dello squelch", 366, 0xFF, rtvSeq(4), []string{"Spenta", "In ricezione", "In trasmissione", "Tutte e due"}},
	{"tailphase", "Tipo di coda", 367, 0xFF, rtvSeq(4), []string{"55 Hz", "120°", "180°", "240°"}},
	{"endtone", "Tono di fine trasmissione", 368, 0xFF, rtvSeq(6), []string{"Spento", "Beep", "Two-tone up", "Two-tone down", "Chirp", "Quindar"}},
	{"cwid", "Identificativo in CW", 371, 0xFF, rtvSeq(3), []string{"Spento", "Ogni 10 minuti", "Al rilascio del PTT"}},
	{"gps", "GPS", 372, 0xFF, []byte{0, 2, 1}, []string{"Spento", "Automatico", "Acceso"}},
	{"keybeep", "Suono dei tasti", 386, 0x01, nil, nil},
	{"alerttones", "Toni di avviso", 388, 0x01, nil, nil},
	{"vox", "VOX", 389, 0x01, nil, nil},
	{"voxtail", "Ritardo del VOX", 391, 0xFF, rtvSeq(6), []string{"0,5 s", "1 s", "1,5 s", "2 s", "3 s", "5 s"}},
	{"brightness", "Luminosità dello schermo", 393, 0xFF, ferVals(1, 10), ijvNums(1, 10, 1, "")},
	{"brightnight", "Luminosità con il tema «Night red»", 394, 0xFF, ferVals(1, 10), ijvNums(1, 10, 1, "")},
	{"txlight", "Schermo acceso in trasmissione", 395, 0x01, nil, nil},
	{"wakeon", "Lo schermo si riaccende con", 396, 0xFF, rtvSeq(3), []string{"I tasti", "I tasti e la ricezione", "I tasti, la ricezione e la trasmissione"}},
	{"micgain", "Guadagno del microfono", 398, 0xFF, ferVals(1, 12), ijvNums(1, 12, 1, "")},
	{"tot", "Tempo massimo di trasmissione (TOT)", 399, 0xFF, ferVals(1, 20), ijvNums(30, 20, 30, " s")},
	{"menutimeout", "Uscita automatica dal menu", 400, 0xFF, rtvSeq(6), []string{"Spenta", "10 s", "20 s", "30 s", "45 s", "60 s"}},
	{"pausetime", "Durata della pausa dell'ascolto doppio", 401, 0xFF, rtvSeq(3), []string{"30 s", "1 min", "5 min"}},
	{"busydefault", "Blocco su canale occupato predefinito", 403, 0x01, nil, nil},
	{"smeterdbm", "S-meter in dBm", 404, 0x01, nil, nil},
	{"chdisplay", "Canale mostrato come", 405, 0xFF, rtvSeq(3), []string{"Nome", "Numero", "Frequenza"}},
}

// ferSetTable: tabella per un record lungo n byte (le voci oltre la fine del
// record, aggiunte dall'autore in versioni più nuove, non si offrono)
func ferSetTable(n int, derived bool) *setTable {
	var defs []rtvSet
	for _, d := range ferSetDefs {
		if d.off < n {
			if derived && d.key == "theme" {
				// 4.63: i firmware derivati (Hiram) non hanno il tema «Colour»
				d.vals, d.opts = rtvSeq(4), d.opts[:4]
			}
			d.off += ferSetBase
			defs = append(defs, d)
		}
	}
	t := rtvBuildTable("rtl-rt950pro-ferrite", ferImgFull, "documentazione e deposito pubblico dell'autore di Ferrite (solo i fatti)", defs)
	t.Class = fmt.Sprintf("%s-%d", t.Class, n)
	if derived {
		t.Class += "-d"
	}
	return t
}

var (
	ferSetMu     sync.Mutex
	ferSetTables = map[[2]int]*setTable{}
)

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == "rtl-rt950pro-ferrite" },
		get: func(kind string, img []byte) *setTable {
			rec := ferGetSettings(img)
			if len(rec) < 345 { // meno della parte fissa del record: versione che la scheda non conosce
				return nil
			}
			ferSetMu.Lock()
			defer ferSetMu.Unlock()
			k := [2]int{len(rec), 0}
			if ferDerived(img) {
				k[1] = 1
			}
			t := ferSetTables[k]
			if t == nil {
				t = ferSetTable(len(rec), k[1] == 1)
				ferSetTables[k] = t
			}
			return t
		},
	})
}
