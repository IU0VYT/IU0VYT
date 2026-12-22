// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.75: Radtel RT-950 Pro con BARA, impostazioni. Scritto da zero dalla scheda
// APPOGGIO\ANALISI_BARA_RT950Pro_2026-12-22.md: posizione di ogni voce nel
// record «BRS1» (drv_rt950bara.go), valori ammessi e significato. Qui ci sono le
// voci di un solo byte (o di alcuni bit di un byte) e i testi; restano della
// radio le frequenze dei VFO, i profili dei pacchetti, i contatti, i tasti
// programmabili e ciò che è solo uno stato della radio (ultimo canale, indici).

import (
	"fmt"
	"strings"
	"sync"
)

// baraSet: voce di un byte. opts == nil e hi == 0: casella (0 / 1); opts: elenco
// (valori 0, 1, 2…); altrimenti numero da lo a hi. bits > 0: solo quei bit, da shift
type baraSet struct {
	key, group, label string
	at                int
	opts              []string
	lo, hi            int
	unit              string
	shift, bits       uint
}

const (
	bgOp, bgDisp, bgTx, bgRx   = "Funzionamento", "Display", "Trasmissione", "Ricezione e audio"
	bgScan, bgDtmf, bgPkt, bgZ = "Scansione", "DTMF", "APRS", "Nomi delle zone"
)

var baraOnOff = []string{"Acceso", "Spento"}

var baraSetDefs = []baraSet{
	{key: "region", group: bgOp, label: "Regione", at: 158, opts: []string{"Argentina", "Nord America", "Europa", "Australia", "Brasile", "Altra"}},
	{key: "batsave", group: bgOp, label: "Risparmio della batteria", at: 160, opts: []string{"Spento", "Basso", "Medio", "Alto"}},
	{key: "gpspower", group: bgOp, label: "GPS", at: 8, opts: []string{"Acceso", "Solo per i pacchetti", "Spento"}},
	{key: "appconn", group: bgOp, label: "Collegamento con BARA App", at: 161, opts: []string{"Cavo USB", "Cavo USB e Bluetooth", "Bluetooth"}},
	{key: "btpower", group: bgOp, label: "Bluetooth", at: 482, opts: baraOnOff},
	{key: "zones", group: bgOp, label: "Canali divisi in zone", at: 224},
	{key: "threewatch", group: bgOp, label: "Ascolto su tre bande", at: 476},

	{key: "startup", group: bgDisp, label: "Schermata di avvio", at: 7, opts: []string{"Home", "Banda aerea", "Stazioni ascoltate", "Radio FM", "HF", "Meteo", "Spettro", "Radio AM", "CB"}},
	{key: "lang", group: bgDisp, label: "Lingua della radio", at: 1001, opts: []string{"Inglese", "Spagnolo", "Cinese", "Giapponese", "Italiano"}},
	{key: "bright", group: bgDisp, label: "Luminosità dello schermo", at: 9, hi: 100, unit: "%"},
	{key: "scrtimeout", group: bgDisp, label: "Spegnimento dello schermo", at: 159, opts: []string{"Mai", "10 s", "15 s", "30 s", "1 min", "2 min", "5 min"}},
	{key: "menutimeout", group: bgDisp, label: "Uscita automatica dal menu", at: 665, hi: 120, unit: " s"},
	{key: "posfmt", group: bgDisp, label: "Formato delle coordinate", at: 5, opts: []string{"Gradi e minuti (DDM)", "Gradi decimali", "Gradi, minuti e secondi (DMS)", "Locatore"}},
	{key: "clock", group: bgDisp, label: "Formato dell'ora", at: 6, opts: []string{"24 ore", "12 ore"}},
	{key: "utc", group: bgDisp, label: "Fuso orario", at: 341, lo: -56, hi: 56, unit: "utc"},

	{key: "tot", group: bgTx, label: "Tempo massimo di trasmissione (TOT)", at: 226, opts: []string{"180 s", "30 s", "60 s", "90 s", "120 s", "150 s"}},
	{key: "bcl", group: bgTx, label: "Blocco su canale occupato", at: 225},
	{key: "voicetx", group: bgTx, label: "Trasmissione in voce abilitata", at: 477},
	{key: "txlimits", group: bgTx, label: "Limiti di trasmissione", at: 686, opts: []string{"Gamme della radio di serie", "Bande radioamatoriali"}},
	{key: "voicepower", group: bgTx, label: "Potenza in voce", at: 475, opts: []string{"Bassa", "Media", "Alta"}},
	{key: "tailmute", group: bgTx, label: "Eliminazione della coda dello squelch", at: 680},
	{key: "rpttail", group: bgTx, label: "Coda del ponte (decimi di secondo)", at: 681, hi: 10},
	{key: "rptrel", group: bgTx, label: "Ritardo al rilascio (decimi di secondo)", at: 682, hi: 10},
	{key: "roger", group: bgTx, label: "Roger beep", at: 470},
	{key: "burst", group: bgTx, label: "Tono di chiamata", at: 471, opts: []string{"1750 Hz", "1000 Hz", "1450 Hz", "2100 Hz"}},
	{key: "voxsens", group: bgTx, label: "Sensibilità del VOX", at: 473, lo: 1, hi: 9},
	{key: "voxdelay", group: bgTx, label: "Ritardo del VOX (decimi di secondo)", at: 685, lo: 5, hi: 20},

	{key: "squelch", group: bgRx, label: "Livello dello squelch", at: 10, hi: 9},
	{key: "airsql", group: bgRx, label: "Squelch in banda aerea", at: 999, hi: 9},
	{key: "agc", group: bgRx, label: "Guadagno automatico", at: 11},
	{key: "keybeep", group: bgRx, label: "Suono dei tasti", at: 472},
	{key: "hfvol", group: bgRx, label: "Ricevitore HF: volume", at: 1545, hi: 15},
	{key: "hfsql", group: bgRx, label: "Ricevitore HF: squelch", at: 1544, hi: 9, bits: 4},
	{key: "cbchan", group: bgRx, label: "CB: canale", at: 687, lo: 1, hi: 40},
	{key: "cbmod", group: bgRx, label: "CB: modulazione", at: 688, opts: []string{"Secondo la regione", "AM", "FM", "USB", "LSB"}},
	{key: "cbsql", group: bgRx, label: "CB: squelch", at: 997, hi: 9},

	{key: "scanall", group: bgScan, label: "Scansione di tutti i canali", at: 227},
	{key: "scanresume", group: bgScan, label: "Ripresa della scansione", at: 228, opts: []string{"Alla caduta della portante", "A tempo", "Ferma sul segnale"}},

	{key: "pttid", group: bgDtmf, label: "PTT-ID", at: 468, opts: []string{"Spento", "All'inizio", "Alla fine", "Tutti e due"}},
	{key: "sidetone", group: bgDtmf, label: "Toni in altoparlante", at: 469, opts: []string{"Spento", "DTMF", "ANI", "Tutti e due"}},
	{key: "dtmfmon", group: bgDtmf, label: "Ascolto dei toni DTMF ricevuti", at: 474},

	{key: "pkttx", group: bgPkt, label: "Trasmissione dei pacchetti", at: 51},
	{key: "digi", group: bgPkt, label: "Ripetitore digitale (digipeater)", at: 57},
	{key: "rxtone", group: bgPkt, label: "Suono alla ricezione di un pacchetto", at: 480},
	{key: "rxpopup", group: bgPkt, label: "Avviso sullo schermo a ogni decodifica", at: 481},
	{key: "pktbaud", group: bgPkt, label: "Velocità dei pacchetti", at: 699, opts: []string{"1200 baud", "9600 baud"}},
}

// testi del record (riempiti con 00)
var baraStrDefs = []struct {
	key, group, label string
	at, n             int
	charset           string
}{
	{"callsign", bgPkt, "Nominativo", 44, 6, strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(kwlCharsG7, " ", ""), "-", ""), "/", "")},
	{"stationid", bgDtmf, "Identificativo DTMF della stazione", 372, 5, "0123456789ABCD*#"},
}

func baraUTC(q int) string {
	sign := "+"
	if q < 0 {
		sign, q = "−", -q
	}
	return fmt.Sprintf("UTC%s%d:%02d", sign, q/4, q%4*15)
}

// baraSetTable: tabella per un record lungo n byte (le voci oltre la fine del
// record non si offrono)
func baraSetTable(recLen int) *setTable {
	n := recLen
	var defs []rtvSet
	groups := map[string]string{}
	for _, d := range baraSetDefs {
		if d.at >= n {
			continue
		}
		mask := byte(0xFF)
		if d.bits > 0 {
			mask = byte((1<<d.bits - 1) << d.shift)
		}
		r := rtvSet{key: d.key, label: d.label, off: baraRecAt + d.at, mask: mask}
		switch {
		case d.opts != nil:
			r.opts = d.opts
			for i := range d.opts {
				r.vals = append(r.vals, byte(i<<d.shift))
			}
		case d.hi != 0:
			for v := d.lo; v <= d.hi; v++ {
				r.vals = append(r.vals, byte(int8(v))<<d.shift)
				if d.unit == "utc" {
					r.opts = append(r.opts, baraUTC(v))
				} else {
					r.opts = append(r.opts, fmt.Sprintf("%d%s", v, d.unit))
				}
			}
		default:
			r.mask = 0x01 // casella: il byte vale 0 oppure 1
		}
		defs = append(defs, r)
		groups[d.key] = d.group
	}
	t := rtvBuildTable(baraID, baraImgSize, "programma dell'autore del firmware (solo i fatti)", defs)
	pad := 0
	str := func(key, group, label string, at, n int, charset string) {
		if at+n > recLen {
			return
		}
		offs := make([]int, n)
		for i := range offs {
			offs[i] = baraRecAt + at + i
		}
		cm := map[string]int{}
		for _, c := range charset {
			cm[string(c)] = int(c)
		}
		t.Settings = append(t.Settings, setDef{Key: key, Label: label, ItLabel: label, Type: "str", MaxLen: n, Charset: charset,
			Enc: &setEnc{Kind: "str", Offs: offs, Map: cm, Pad: &pad}})
		groups[key] = group
	}
	for _, d := range baraStrDefs {
		str(d.key, d.group, d.label, d.at, d.n, d.charset)
	}
	for z := 0; z < 10; z++ {
		str(fmt.Sprintf("zone%d", z+1), bgZ, fmt.Sprintf("Zona %d", z+1), 484+12*z, 12, asciiPrintable)
	}
	for i := range t.Settings {
		t.Settings[i].Group = groups[t.Settings[i].Key]
	}
	t.Class = fmt.Sprintf("%s-%d", t.Class, n)
	return t
}

var (
	baraSetMu     sync.Mutex
	baraSetTables = map[int]*setTable{}
)

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == baraID },
		get: func(kind string, img []byte) *setTable {
			_, rec, ok := baraRecord(img)
			if !ok || rec[baraLayoutAt] != baraLayout {
				return nil // file senza impostazioni, o disposizione che la scheda non conosce
			}
			baraSetMu.Lock()
			defer baraSetMu.Unlock()
			t := baraSetTables[len(rec)]
			if t == nil {
				t = baraSetTable(len(rec))
				baraSetTables[len(rec)] = t
			}
			return t
		},
	})
}
