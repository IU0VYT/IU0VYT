// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.101: impostazioni delle Radtel RT-790 e RT-S10. Posizioni e scelte riscritte da
// zero dai programmi del costruttore («HG-V10W BT» per la RT-790, «RT-S10»): per ogni
// voce della finestra «funzioni» il byte del blocco letto e scritto (il valore è il
// numero della scelta) e l'elenco nell'ordine in cui il programma lo riempie. La
// RT-790 tiene tutto nel blocco 0A00h (stessa disposizione della HG-UV98 di CHIRP,
// hg_uv98.py, usata come controprova delle posizioni); la RT-S10 nei blocchi 2A00h
// e 2A40h. Nella nostra memoria i blocchi stanno in coda (rts10Set), 64 byte l'uno.
//
// Restano fuori: passi e scostamenti dei VFO, le voci che il programma tiene
// nascoste per quel modello, le parti APRS e DTMF.

func rts10SetTable(id string) *setTable {
	b := rts10Set
	g1, g2, g3, g4 := "Ricezione e trasmissione", "Display e suoni", "Tasti", "Scansione"
	onoff := []string{"Spento", "Acceso"}
	bit := func(key, g, label, desc string, off int) setDef {
		return rdtyList(key, g, label, desc, b+off, 0xFF, []byte{0, 1}, onoff)
	}
	list := func(key, g, label, desc string, off int, opts []string) setDef {
		return rdtyList(key, g, label, desc, b+off, 0xFF, seqBytes(len(opts), 0, 1, 0), opts)
	}
	off := func(o []string) []string { return append([]string{"Spento"}, o...) }
	s10 := id == "rtl-rts10"
	t := &setTable{Class: "RT790", Size: rts10Full, Source: "programma del costruttore «HG-V10W BT» (finestra delle funzioni), confrontato con il driver HG-UV98 di CHIRP"}
	abr, tot := off([]string{"30 s", "60 s", "120 s"}), off([]string{"15 s", "30 s", "60 s", "120 s", "180 s"})
	roger := off([]string{"All'inizio", "Alla fine", "All'inizio e alla fine"})
	screen := []string{"Fondo chiaro", "Fondo scuro", "A colori"}
	keys := []string{"Nessuna funzione", "Scansione", "Squelch aperto (ascolto)", "Cambio fra banda A e B", "Torcia", "Abbinamento Bluetooth", "Scansione delle frequenze", "Bluetooth acceso o spento"}
	top := []string{"Allarme locale", "Allarme a distanza", "Torcia", "Potenza di trasmissione", "Che cosa mostra il canale", "«OFF_NET_KEY» (voce del programma del costruttore)"}
	pf := [][]string{keys, keys, keys, keys, top, top}
	if s10 {
		t.Class = "RTS10"
		t.Source = "programma del costruttore «RT-S10» (finestra delle funzioni)"
		abr, tot = off(strNums(30, 5, 5, " s")), off(strNums(40, 15, 15, " s"))
		roger = off([]string{"Tono di fine trasmissione", "MDC1200"})
		screen = []string{"Nero su bianco", "Bianco su nero"}
		k := []string{"Nessuna funzione", "Scansione", "Squelch aperto (ascolto)", "Frequenza principale", "Riduzione del rumore", "Display a una sola banda", "Frequenza rapida", "Allarme locale", "Allarme a distanza"}
		pf = [][]string{k[:7], k[:7], k[:7], k[:8], k, k}
	}
	t.Settings = []setDef{
		list("sql_a", g1, "Squelch della banda A", "Soglia del silenziatore della banda A: 0 = sempre aperto, 9 = solo segnali forti.", 0x05, strNums(10, 0, 1, "")),
		list("sql_b", g1, "Squelch della banda B", "Soglia del silenziatore della banda B: 0 = sempre aperto, 9 = solo segnali forti.", 0x06, strNums(10, 0, 1, "")),
		list("vox", g1, "Sensibilità del VOX", "Trasmissione comandata dalla voce: spenta oppure livello da 1 a 9.", 0x04, off(strNums(9, 1, 1, ""))),
		list("vox_delay", g1, "Ritardo del VOX", "Per quanto la radio resta in trasmissione dopo che si smette di parlare: valore da 1 a 10 del programma del costruttore.", 0x1C, strNums(10, 1, 1, "")),
		list("tot", g1, "Tempo massimo di trasmissione", "Dopo questo tempo la radio interrompe la trasmissione.", 0x1A, tot),
		list("toa", g1, "Preavviso del tempo massimo", "Quanti secondi prima della fine del tempo massimo di trasmissione la radio avvisa.", 0x1B, off(strNums(10, 1, 1, " s"))),
		bit("save", g1, "Risparmio energetico", "In ascolto la radio spegne il ricevitore a intervalli per consumare meno.", 0x01),
		list("dual", g1, "Ascolto su una o due bande", "Banda singola oppure doppio ascolto sulle bande A e B.", 0x0C, []string{"Una banda", "Due bande"}),
		list("mode_a", g1, "Banda A: canali o VFO", "La banda A lavora a frequenza libera (VFO) oppure sui canali.", 0x08, []string{"Frequenza libera (VFO)", "Canali"}),
		list("mode_b", g1, "Banda B: canali o VFO", "La banda B lavora a frequenza libera (VFO) oppure sui canali.", 0x09, []string{"Frequenza libera (VFO)", "Canali"}),
		list("roger", g2, "Tono di conferma in trasmissione", "Segnale mandato dalla radio quando si preme o si rilascia il PTT, secondo le scelte del programma del costruttore.", 0x07, roger),
		bit("beep", g2, "Suono dei tasti", "Bip a ogni pressione di un tasto.", 0x16),
		bit("voice", g2, "Annuncio vocale", "La radio annuncia a voce canale e funzioni.", 0x17),
		list("disp_a", g2, "Banda A: che cosa mostra il canale", "Nel modo canali la banda A mostra canale e frequenza, solo il numero oppure il nome.", 0x0A, []string{"Canale e frequenza", "Numero del canale", "Nome"}),
		list("disp_b", g2, "Banda B: che cosa mostra il canale", "Nel modo canali la banda B mostra canale e frequenza, solo il numero oppure il nome.", 0x0B, []string{"Canale e frequenza", "Numero del canale", "Nome"}),
		list("screen", g2, "Colori del display", "Aspetto del display.", 0x18, screen),
		list("abr", g2, "Spegnimento della retroilluminazione", "Dopo quanto tempo senza premere tasti la luce del display si spegne; «Spento» come nel programma del costruttore.", 0x00, abr),
		list("abr_mode", g2, "Retroilluminazione con il segnale", "La luce del display si accende in ricezione, in trasmissione o in tutti e due i casi.", 0x19, off([]string{"In ricezione", "In trasmissione", "In ricezione e in trasmissione"})),
		list("lock_mode", g3, "Che cosa ferma il blocco dei tasti", "Il blocco ferma solo i tasti, anche la manopola, oppure anche il PTT.", 0x1E, []string{"Tasti", "Tasti e manopola", "Tasti, manopola e PTT"}),
		list("auto_lock", g3, "Blocco dei tasti", "Automatico: i tasti si bloccano da soli dopo un po'. Manuale: si bloccano solo a mano.", 0x1F, []string{"Automatico", "Manuale"}),
		list("pf1_short", g3, "Tasto laterale 1, pressione breve", "Funzione del tasto laterale 1 premuto brevemente.", 0x21, pf[0]),
		list("pf1_long", g3, "Tasto laterale 1, pressione lunga", "Funzione del tasto laterale 1 tenuto premuto.", 0x22, pf[1]),
		list("pf2_short", g3, "Tasto laterale 2, pressione breve", "Funzione del tasto laterale 2 premuto brevemente.", 0x23, pf[2]),
		list("pf2_long", g3, "Tasto laterale 2, pressione lunga", "Funzione del tasto laterale 2 tenuto premuto.", 0x24, pf[3]),
		list("top_short", g3, "Tasto superiore, pressione breve", "Funzione del tasto superiore premuto brevemente.", 0x25, pf[4]),
		list("top_long", g3, "Tasto superiore, pressione lunga", "Funzione del tasto superiore tenuto premuto.", 0x26, pf[5]),
		list("scan_mode", g4, "Modo di scansione", "Quando la scansione riprende: dopo un tempo, alla fine del segnale (portante) o si ferma (ricerca).", 0x1D, []string{"A tempo", "A portante", "Ricerca"}),
		bit("pri_scan", g4, "Scansione con canale prioritario", "Durante la scansione la radio torna a controllare il canale prioritario.", 0x2A),
	}
	if s10 {
		ms := off(strNums(30, 100, 100, " ms"))
		t.Settings = append(t.Settings,
			bit("noise", g1, "Riduzione del rumore", "Voce «Noise Switch» del programma del costruttore.", 0x49),
			bit("ste", g1, "Eliminazione della coda dello squelch", "Voce «Tail Tone» del programma del costruttore: toglie il fruscio alla fine della ricezione.", 0x4A),
			list("ste_delay", g1, "Coda dello squelch: ritardo", "Voce «Tail Tone Delay» del programma del costruttore.", 0x4B, ms),
			list("ste_len", g1, "Coda dello squelch: durata", "Voce «Tail Tone (STE)» del programma del costruttore.", 0x4C, ms),
			list("abr_level", g2, "Luminosità del display", "Luminosità del display, da 1 a 5.", 0x4D, strNums(5, 1, 1, "")))
	} else {
		t.Settings = append(t.Settings,
			list("language", g2, "Lingua dei menu", "Lingua dei menu della radio.", 0x15, []string{"Cinese", "Inglese"}),
			list("tone", g1, "Tono di chiamata", "Frequenza del tono di apertura dei ponti mandato dalla radio.", 0x20, []string{"1000 Hz", "1450 Hz", "1750 Hz", "2100 Hz"}),
			bit("rpt_tone", g2, "Tono di conferma del ponte", "Voce «RPT» del programma del costruttore: segnale alla fine della trasmissione del ponte.", 0x27))
	}
	return t
}

var rts10SetTables = map[string]*setTable{}

func init() {
	for _, id := range []string{"rtl-rt790", "rtl-rts10"} {
		rts10SetTables[id] = rts10SetTable(id)
	}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return rts10SetTables[kind] != nil },
		get: func(kind string, img []byte) *setTable {
			if !rts10HasSet(img) {
				return nil
			}
			return rts10SetTables[kind]
		},
	})
}
