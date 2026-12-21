// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite e con Hiram: impostazioni (4.51, ampliate nella 4.65).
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
	"strings"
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
	// 4.65: le altre voci del record di cui posizione, valori e significato sono
	// certi (scheda APPOGGIO\ANALISI_Hiram_impostazioni_2026-12-17.md). Il record
	// di Hiram è quello di Ferrite 0.9.8, da cui deriva: stesse voci, stesse
	// posizioni; valgono quindi per tutte e due le schede. Restano fuori le voci
	// che la radio tiene per sé (regione, PIN, porte, estensione della
	// trasmissione) e quelle che non sono scelte dell'utente.
	{"bootcard", "Schermata di avvio", 70, 0xFF, rtvSeq(2), []string{"Logo", "Scheda del proprietario"}},
	{"same", "Avvisi meteo SAME (solo Stati Uniti e Canada)", 90, 0x01, nil, nil},
	{"xbpower", "Ripetitore a bande incrociate: potenza", 101, 0xFF, rtvSeq(2), []string{"Bassa", "Media"}},
	{"xbspeaker", "Ripetitore a bande incrociate: altoparlante acceso", 104, 0x04, nil, nil},
	{"hfmode", "Ricevitore HF: modo", 109, 0xFF, []byte{2, 3, 4, 5, 0}, []string{"AM", "USB", "LSB", "CW", "FM"}},
	{"hfagc", "Ricevitore HF: guadagno", 112, 0xFF, rtvSeq(11), append([]string{"Automatico"}, ijvNums(0, 10, 4, " dB")...)},
	{"hflna", "Ricevitore HF: preamplificatore (LNA)", 113, 0x01, nil, nil},
	{"scopebars", "Analizzatore di banda: numero di barre", 296, 0xFF, rtvSeq(4), []string{"30", "60", "120", "240"}},
	{"scopewf", "Analizzatore di banda: cascata (waterfall)", 301, 0x01, nil, nil},
	{"scopemode", "Analizzatore di banda: modo", 302, 0xFF, rtvSeq(3), []string{"FM", "NFM", "AM"}},
	{"termcolour", "Terminale via cavo a colori", 303, 0x01, nil, nil},
	{"predictive", "Scrittura predittiva dei messaggi", 305, 0x01, nil, nil},
	{"backlight", "Spegnimento dello schermo", 338, 0xFF, rtvSeq(9), []string{"Mai", "5 s", "10 s", "15 s", "30 s", "1 min", "2 min", "5 min", "10 min"}},
	{"autooff", "Spegnimento automatico della radio", 341, 0xFF, rtvSeq(5), []string{"Spento", "30 min", "1 h", "2 h", "4 h"}},
	{"autolock", "Blocco automatico dei tasti", 342, 0xFF, rtvSeq(5), []string{"Spento", "30 s", "1 min", "2 min", "5 min"}},
	{"showhidden", "Mostra i canali nascosti negli elenchi", 345, 0x01, nil, nil},
	{"aprsfixed", "APRS: invia sempre la posizione fissa", 345, 0x08, nil, nil},
	{"scantx", "La scansione ascolta anche la frequenza di ingresso dei ponti", 345, 0x10, nil, nil},
	{"pon", "Riga sotto il logo all'avvio", 346, 0xFF, rtvSeq(3), []string{"Spenta", "Nominativo", "Testo"}},
	{"scanresume", "Ripresa della scansione", 364, 0xFF, ferVals(1, 12), append(ijvNums(1, 10, 1, " s"), "Alla caduta della portante", "Ferma sul segnale")},
	{"scanprio", "Controllo del canale prioritario", 365, 0xFF, rtvSeq(6), []string{"Spento", "1 s", "2 s", "3 s", "4 s", "5 s"}},
	{"dtmfms", "Durata dei toni DTMF", 369, 0xFF, ferVals(50, 151), ijvNums(50, 151, 1, " ms")},
	{"dtmfdelay", "Ritardo prima del primo tono DTMF", 370, 0xFF, rtvSeq(101), ijvNums(0, 101, 10, " ms")},
	{"gpsrxtx", "GPS spento durante", 373, 0xFF, rtvSeq(4), []string{"Mai", "La ricezione", "La trasmissione", "Tutte e due"}},
	{"arrival", "Avviso di arrivo a destinazione entro", 374, 0xFF, rtvSeq(6), []string{"Spento", "50 m", "100 m", "200 m", "500 m", "1 km"}},
	{"pocsag", "Decodifica dei cercapersone (POCSAG)", 376, 0x01, nil, nil},
	{"popups", "Avviso sullo schermo a ogni decodifica", 385, 0x01, nil, nil},
	{"beepvol", "Volume del suono dei tasti", 387, 0xFF, ferVals(1, 5), ijvNums(1, 5, 1, "")},
	{"voxlevel", "Sensibilità del VOX", 390, 0xFF, ferVals(1, 9), ijvNums(1, 9, 1, "")},
	{"fmsleep", "Spegnimento a tempo della radio FM", 392, 0xFF, rtvSeq(7), []string{"Spento", "15 min", "30 min", "45 min", "60 min", "90 min", "120 min"}},
	{"scandown", "La scansione parte verso il basso", 406, 0x01, nil, nil},
	{"scanreturn", "La scansione fermata a mano resta sull'ultimo segnale", 407, 0x01, nil, nil},
	{"msgvol", "Volume del suono dei messaggi", 408, 0xFF, rtvSeq(4), []string{"Basso", "Medio", "Alto", "Massimo"}},
	{"aprsmute", "APRS: la banda C parte silenziata", 411, 0x01, nil, nil},
	{"dtmfrx", "Decodifica dei toni DTMF ricevuti", 412, 0x01, nil, nil},
	{"local", "«Local zone» (zona dei ponti vicini): canali entro", 414, 0xFF, rtvSeq(6), []string{"Spenta", "10 km", "20 km", "30 km", "50 km", "80 km"}},
	{"satminel", "Satelliti: elevazione minima dei passaggi", 415, 0xFF, rtvSeq(5), []string{"0°", "5°", "10°", "15°", "20°"}},
	{"decodelog", "APRS: registra i pacchetti non decodificati", 416, 0x01, nil, nil},
	{"pocsagfast", "Velocità dei cercapersone", 421, 0xFF, rtvSeq(2), []string{"1200 baud", "2400 baud"}},
}

// ferStrDefs (4.65): testi del record (riempiti con 00). Il nominativo la radio
// lo mette in maiuscolo da sé.
var ferStrDefs = []struct {
	key, label string
	off, n     int
	charset    string
}{
	{"callsign", "Nominativo", 0, 10, strings.ReplaceAll(kwlCharsG7, " ", "")}, // lettere maiuscole, cifre, «-» e «/»
	{"ownername", "Scheda del proprietario: nome", 10, 20, asciiPrintable},
	{"ownerphone", "Scheda del proprietario: telefono", 30, 20, asciiPrintable},
	{"ownermail", "Scheda del proprietario: e-mail", 50, 20, asciiPrintable},
	{"pontext", "Testo sotto il logo all'avvio", 347, 16, asciiPrintable},
}

// gruppo di ogni voce nella finestra (le altre: «Funzionamento»)
var ferSetGroup = map[string]string{
	"layout": "Display", "theme": "Display", "brightness": "Display", "brightnight": "Display", "txlight": "Display", "wakeon": "Display",
	"keypadlight": "Display", "leds": "Display", "bootcard": "Display", "pon": "Display", "pontext": "Display", "backlight": "Display",
	"smeterdbm": "Display", "chdisplay": "Display", "clock": "Display",
	"scanresume": "Scansione", "scanprio": "Scansione", "scantx": "Scansione", "scandown": "Scansione", "scanreturn": "Scansione",
	"scopebars": "Scansione", "scopewf": "Scansione", "scopemode": "Scansione", "pausetime": "Scansione",
	"micgain": "Trasmissione", "tot": "Trasmissione", "vox": "Trasmissione", "voxtail": "Trasmissione", "voxlevel": "Trasmissione",
	"tailmode": "Trasmissione", "tailphase": "Trasmissione", "endtone": "Trasmissione", "cwid": "Trasmissione", "tonelevel": "Trasmissione",
	"busydefault": "Trasmissione", "xbpower": "Trasmissione", "xbspeaker": "Trasmissione",
	"keybeep": "Ricezione e audio", "alerttones": "Ricezione e audio", "beepvol": "Ricezione e audio", "msgvol": "Ricezione e audio",
	"arrivaltone": "Ricezione e audio", "popups": "Ricezione e audio", "pocsag": "Ricezione e audio", "pocsagfast": "Ricezione e audio",
	"same": "Ricezione e audio", "fmsleep": "Ricezione e audio",
	"gps": "Posizione", "gpsrxtx": "Posizione", "clockgps": "Posizione", "coordfmt": "Posizione", "fixedpos": "Posizione", "arrival": "Posizione",
	"local": "Posizione", "satminel": "Posizione", "units": "Posizione", "tz": "Posizione",
	"aprsfixed": "APRS", "aprsmute": "APRS", "decodelog": "APRS",
	"dtmfside": "DTMF", "dtmfms": "DTMF", "dtmfdelay": "DTMF", "dtmfrx": "DTMF",
	"hfmode": "HF", "hfagc": "HF", "hflna": "HF",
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
	kind, source := ferriteID, "documentazione e deposito pubblico dell'autore di Ferrite (solo i fatti)"
	if derived {
		kind = hiramID
	}
	t := rtvBuildTable(kind, ferImgFull, source, defs)
	// 4.65: testi (nominativo, scheda del proprietario, testo di avvio) in testa
	var strs []setDef
	for _, d := range ferStrDefs {
		if d.off+d.n > n {
			continue
		}
		offs := make([]int, d.n)
		for i := range offs {
			offs[i] = ferSetBase + d.off + i
		}
		cm := map[string]int{}
		for _, c := range d.charset {
			cm[string(c)] = int(c)
		}
		pad := 0
		strs = append(strs, setDef{Key: d.key, Label: d.label, ItLabel: d.label, Type: "str", MaxLen: d.n, Charset: d.charset,
			Enc: &setEnc{Kind: "str", Offs: offs, Map: cm, Pad: &pad}})
	}
	// 4.71: posizione fissa (quella che la radio usa quando manca il GPS, anche
	// per la «Local zone»): 8 byte da 254, in uso se il byte 253 vale 1. Prende
	// il posto della sola casella «usa la posizione fissa» delle versioni
	// precedenti, che senza le coordinate non serviva
	if n >= 262 {
		const lbl = "Posizione fissa, usata quando manca il GPS (locatore oppure latitudine, longitudine; vuoto = nessuna)"
		strs = append(strs, setDef{Key: "fixedpos", Label: lbl, ItLabel: lbl, Type: "str", MaxLen: 26,
			Enc: &setEnc{Kind: "pos", Offs: []int{ferSetBase + 254, ferSetBase + 253}}})
	}
	t.Settings = append(strs, t.Settings...)
	for i := range t.Settings {
		g := ferSetGroup[t.Settings[i].Key]
		if g == "" {
			g = "Funzionamento"
		}
		t.Settings[i].Group = g
	}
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
		has: func(kind string) bool { return kind == ferriteID || kind == hiramID },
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
