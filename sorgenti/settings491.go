// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Impostazioni generali (4.91) delle Radtel RT-733, RT-751, RT-463, RT-770, RT-780 e
// IP68 (drv_tdh8_491.go). Ogni voce viene dalla finestra delle impostazioni del
// programma del costruttore di quel modello: byte, bit, elenco delle scelte nell'ordine
// in cui il programma le aggiunge e valore di ogni scelta. Le voci che il programma
// tratta in modo particolare, o di cui non è certo il significato, non sono offerte:
// quei bit restano come li ha lasciati la radio.

const (
	rtl491Src    = "programma del costruttore"
	rtl491KeyDsc = tdcKeyDsc
)

func rtl491Defs(id string) []tdcDef {
	sq := tdcDef{key: "squelch", addr: 0xCA9, mask: 0xFF, opts: strNums(10, 0, 1, ""), group: tdcG1, label: "Livello squelch",
		dsc: "Soglia di apertura dell'audio: più alto il livello, più forte deve essere un segnale per essere ascoltato. A 0 l'audio resta sempre aperto (si sente il fruscio)."}
	tot := func(opts ...string) tdcDef {
		return tdcDef{key: "tot", addr: 0xCAA, mask: 0xFF, opts: opts, group: tdcG1,
			label: "Tempo massimo di trasmissione (TOT)", dsc: "Dopo questo tempo di trasmissione continua la radio smette di trasmettere da sola.", warn: wTOT}
	}
	vox := func(addr int, mask byte, n int) tdcDef {
		return tdcDef{key: "vox_level", addr: addr, mask: mask, opts: append([]string{"OFF"}, strNums(n, 1, 1, "")...), group: tdcG1, label: "Sensibilità del VOX",
			dsc: "Livello di voce che fa partire la trasmissione con il VOX (di solito numeri bassi = più sensibile; OFF, se c'è, spegne il VOX).", warn: wVOX}
	}
	voxDelay := func(mask byte, opts ...string) tdcDef {
		return tdcDef{key: "vox_delay", addr: 0xCAE, mask: mask, opts: opts, group: tdcG1, label: "Ritardo del VOX",
			dsc: "Quanto tempo la radio continua a trasmettere dopo che hai smesso di parlare."}
	}
	bit := func(key string, addr int, mask byte, group, label, dsc, warn string) tdcDef {
		return tdcDef{key: key, addr: addr, mask: mask, group: group, label: label, dsc: dsc, warn: warn}
	}
	dual := func() tdcDef {
		return bit("dual_watch", 0xCA3, 0x04, tdcG1, "Doppio ascolto", "La radio ascolta alternativamente le due bande A e B.", "")
	}
	priTx := tdcDef{key: "pri_tx", addr: 0xCA0, mask: 0x01, opts: []string{"Banda selezionata", "Banda dell'ultima chiamata ricevuta"}, group: tdcG1,
		label: "Trasmissione con il doppio ascolto", dsc: "In doppio ascolto, su quale banda trasmettere (quella dell'ultimo segnale ricevuto o sempre la stessa)."}
	tail := bit("tail", 0xCA7, 0x40, tdcG1, "Eliminazione della coda di rumore",
		"A fine trasmissione la radio manda un segnale che fa chiudere subito lo squelch di chi ascolta con il tono, senza il fruscio finale.", "")
	save := func() tdcDef {
		return bit("save", 0xCA1, 0x08, tdcG1, "Risparmio della batteria",
			"La radio spegne il ricevitore per brevi intervalli quando il canale è libero: più risparmio, ma i primi istanti di una chiamata possono andare persi.", "")
	}
	beep := bit("beep", 0xCA1, 0x04, tdcG2, "Suono dei tasti", "Beep alla pressione dei tasti.", "")
	scan := tdcDef{key: "scan_mode", addr: 0xCA1, mask: 0xC0, opts: []string{"TO", "CO", "SE"}, group: tdcG4, label: "Modalità di scansione",
		dsc: "Come riprende la scansione dopo un segnale: TO dopo qualche secondo, CO quando il segnale finisce, SE si ferma sul segnale trovato."}
	lock := func(addr int, mask byte) tdcDef {
		return bit("autolock", addr, mask, tdcG2, "Blocco automatico della tastiera",
			"La tastiera si blocca da sola dopo qualche secondo di inattività, per evitare pressioni accidentali.", wLock)
	}
	lang := func(addr int, mask byte) tdcDef {
		return tdcDef{key: "lang", addr: addr, mask: mask, opts: []string{"Cinese", "Inglese"}, group: tdcG2, label: "Lingua", dsc: "Lingua dei menu della radio."}
	}
	light := func(mask byte, opts ...string) tdcDef {
		return tdcDef{key: "bl_time", addr: 0xCA2, mask: mask, opts: opts, group: tdcG2,
			label: "Spegnimento della retroilluminazione", dsc: "Dopo quanto tempo si spegne la luce del display (o se resta sempre accesa)."}
	}
	name := bit("name", 0xCA2, 0x04, tdcG2, "Nome del canale", "Cosa mostra il display per i canali della banda A.", "")
	voice := bit("voice", 0xCA1, 0x01, tdcG2, "Guida vocale", "La radio annuncia a voce i menu e i canali.", "")
	txLed := bit("tx_led", 0xCA0, 0x80, tdcG2, "Schermo acceso in trasmissione", "Accende il display mentre trasmetti.", "")
	rxLed := bit("rx_led", 0xCA0, 0x40, tdcG2, "Schermo acceso in ricezione", "Accende il display quando arriva un segnale.", "")
	dtmfST := bit("dtmf_st", 0xCA0, 0x02, tdcG1, "Ascolto dei toni DTMF trasmessi", "Fa sentire nell'altoparlante i toni DTMF che la radio trasmette.", "")
	onlyCh := bit("only_ch", 0xCA2, 0x10, tdcG4, "Solo canali (modo a canale singolo)", "La radio lavora soltanto sui canali memorizzati.", wMenu)
	rogerBit := bit("roger", 0xCA7, 0x20, tdcG1, "Roger beep", "Suono inviato in aria quando rilasci il PTT.", "")
	rogerList := func(addr int, mask byte) tdcDef {
		return tdcDef{key: "roger", addr: addr, mask: mask, opts: []string{"OFF", "All'inizio (BOT)", "Alla fine (EOT)", "Inizio e fine"}, group: tdcG1, label: "Roger beep"}
	}
	boot := func(addr int, mask byte, opts ...string) tdcDef {
		return tdcDef{key: "boot", addr: addr, mask: mask, opts: opts, group: tdcG2, label: "Schermata all'accensione", dsc: "Che cosa mostra la radio quando la accendi."}
	}
	keys := func(short, long []string, pf3 bool) []tdcDef {
		d := []tdcDef{
			{key: "key_side1_short", addr: 0xC90, mask: 0xFF, opts: short, group: tdcG3, label: "Tasto laterale 1, pressione breve", dsc: rtl491KeyDsc},
			{key: "key_side1_long", addr: 0xC91, mask: 0xFF, opts: long, group: tdcG3, label: "Tasto laterale 1, pressione lunga", dsc: rtl491KeyDsc},
			{key: "key_side2_short", addr: 0xC92, mask: 0xFF, opts: short, group: tdcG3, label: "Tasto laterale 2, pressione breve", dsc: rtl491KeyDsc},
			{key: "key_side2_long", addr: 0xC93, mask: 0xFF, opts: long, group: tdcG3, label: "Tasto laterale 2, pressione lunga", dsc: rtl491KeyDsc},
		}
		if pf3 {
			d = append(d,
				tdcDef{key: "key_side3_short", addr: 0xC96, mask: 0xFF, opts: short, group: tdcG3, label: "Tasto laterale 3, pressione breve", dsc: rtl491KeyDsc},
				tdcDef{key: "key_side3_long", addr: 0xC97, mask: 0xFF, opts: long, group: tdcG3, label: "Tasto laterale 3, pressione lunga", dsc: rtl491KeyDsc})
		}
		return d
	}
	k6 := []string{"Nessuna", "Scansione", "Radio FM", "Allarme", "Tono", "Meteo"}
	k6l := append(append([]string{}, k6...), "Monitor")
	k8 := append(append([]string{}, k6...), "Copia del canale", "Riduzione del rumore")
	k8l := append(append([]string{}, k8...), "Monitor")
	tot8 := []string{"OFF", "30 s", "60 s", "90 s", "120 s", "150 s", "180 s", "210 s"}
	tot10 := append(append([]string{}, tot8...), "240 s", "270 s")
	switch id {
	case "rtl-rt733":
		d := append(keys(k8, k8l, true), sq, tot(tot8...), vox(0xCA7, 0x03, 3), voxDelay(0x03, "0,5 s", "1,0 s", "2,0 s", "3,0 s"), save(), dual(), priTx, tail,
			tdcDef{key: "roger", addr: 0xC94, mask: 0xFF, opts: []string{"OFF", "All'inizio (BOT)", "Alla fine (EOT)", "Inizio e fine"}, group: tdcG1, label: "Roger beep"},
			dtmfST, onlyCh, scan, light(0x60, "Sempre accesa", "10 s", "20 s", "30 s"), txLed, rxLed, name, lang(0xCAB, 0x01), beep, voice, lock(0xCA1, 0x10))
		return d
	case "rtl-rt751":
		return append(keys(k6, k6l, false), sq, tot(tot8...), vox(0xCA7, 0x03, 3), voxDelay(0x03, "0,5 s", "1,0 s", "2,0 s", "3,0 s"), save(), dual(), priTx, tail, rogerBit,
			tdcDef{key: "mic_gain", addr: 0xC94, mask: 0xFF, opts: strNums(10, 0, 1, ""), group: tdcG1, label: "Guadagno del microfono",
				dsc: "Sensibilità del microfono: più alto il numero, più forte l'audio trasmesso."},
			onlyCh, scan, light(0x60, "Sempre accesa", "10 s", "20 s", "30 s"), txLed, rxLed, name, lang(0xCAB, 0x01),
			boot(0xC95, 0xFF, "OFF", "Messaggio", "Tensione della batteria"), beep, voice, lock(0xCA1, 0x10))
	case "rtl-rt463":
		return append(keys(k6, k6l, false), sq, tot("OFF", "60 s", "120 s", "180 s"), vox(0xCA7, 0x03, 3), voxDelay(0x03, "0,5 s", "1,0 s", "1,5 s", "2,0 s"), save(), priTx, tail, rogerBit,
			dtmfST, scan, light(0x60, "Sempre accesa", "10 s", "20 s", "30 s"), txLed, rxLed, lang(0xCAB, 0x01),
			boot(0xCA3, 0xC0, "Messaggio", "Tensione della batteria", "Immagine"), voice, lock(0xCA1, 0x10))
	case "rtl-rt770":
		return []tdcDef{sq, tot(tot10...), vox(0xCAC, 0xFF, 9), voxDelay(0x0F, "0 s", "1 s", "2 s", "3 s"), save(), dual(), rogerList(0xCA7, 0x18), scan, name,
			lang(0xCAF, 0x01), boot(0xCA3, 0x80, "Tensione della batteria", "Immagine"), beep,
			{key: "voice", addr: 0xCA1, mask: 0x03, opts: []string{"OFF", "Cinese", "Inglese"}, group: tdcG2, label: "Guida vocale", dsc: "La radio annuncia a voce i menu e i canali."},
			lock(0xCA3, 0x20)}
	case "rtl-rt780":
		return []tdcDef{sq, tot("OFF", "60 s", "120 s", "180 s", "240 s"), vox(0xCAC, 0xFF, 9), dual(), rogerList(0xCA7, 0x18),
			light(0x70, "Sempre accesa", "5 s", "10 s", "15 s", "20 s"), name, lang(0xCAB, 0x03),
			{key: "autolock", addr: 0xCAD, mask: 0xFF, opts: []string{"OFF", "15 s", "25 s", "35 s"}, group: tdcG2, label: "Blocco automatico della tastiera",
				dsc: "La tastiera si blocca da sola dopo qualche secondo di inattività, per evitare pressioni accidentali.", warn: wLock}}
	case "rtl-ip68":
		return []tdcDef{sq, tot(tot10...), vox(0xCA7, 0x07, 5), voxDelay(0x0F, "0 s", "1 s", "2 s", "3 s"), save(), dual(), priTx, tail,
			{key: "tone_burst", addr: 0xCAC, mask: 0xFF, opts: []string{"1000 Hz", "1450 Hz", "1750 Hz", "2100 Hz"}, group: tdcG1, label: "Tono di chiamata per i ponti",
				dsc: "Frequenza del tono di apertura inviato ai ponti che lo richiedono (in Europa di solito 1750 Hz)."},
			scan, name, lang(0xCAF, 0x01), boot(0xCA3, 0x80, "Tensione della batteria", "Immagine"), beep,
			bit("voice", 0xCA1, 0x02, tdcG2, "Guida vocale", "La radio annuncia a voce i menu e i canali.", ""), lock(0xCA3, 0x20),
			{key: "alarm", addr: 0xCA0, mask: 0x02, opts: []string{"Solo sulla radio", "Trasmesso in aria"}, group: tdcG2, label: "Modalità dell'allarme (SOS)",
				dsc: "Se l'allarme suona soltanto dall'altoparlante della radio oppure viene anche trasmesso.", warn: wAlarm}}
	}
	return nil
}

var rtl491Settings = map[string]*setTable{}

func init() {
	for _, id := range []string{"rtl-rt733", "rtl-rt751", "rtl-rt463", "rtl-rt770", "rtl-rt780", "rtl-ip68"} {
		if m := genByID[id]; m != nil {
			o := tdh8o(m)
			rtl491Settings[id] = tdcBuild("RTL491-"+id, tdcBase+(o.memsize+0x1F)/0x20*0x20, tdcBase, rtl491Src, rtl491Defs(id))
		}
	}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return rtl491Settings[kind] != nil },
		get: func(kind string, img []byte) *setTable {
			t := rtl491Settings[kind]
			if t == nil || len(img) < t.Size || wfBlank(img[tdcBase+0xCA0:tdcBase+0xCB0]) {
				return nil // immagine mai letta da una radio: non ci sono impostazioni da mostrare
			}
			return t
		},
	})
}
