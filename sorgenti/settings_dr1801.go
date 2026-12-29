// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.100: impostazioni generali della Baofeng DR-1801UV (modulo «BC» della
// memoria, 100 byte). Posizioni, valori ammessi e limiti riscritti da zero
// dall'ordine di lettura del programma del costruttore «DR-1801A6»
// (ModuleDataBasicConfig, finestra «Basic Configs») e confrontati con la
// descrizione di qdmr (dr1801uv_codeplug.hh, SettingsElement). Dove i due non
// concordano vale il programma del costruttore: il byte 8 è il livello del
// risparmio energetico (0 = spento) e il byte 9 l'annuncio vocale.
//
//   00 ID DMR (4, little endian)        04 tempo massimo di trasmissione / 15 s (2)
//   08 risparmio (0-3)                  09 annuncio vocale
//   0A livello del VOX (1-3)            0C ritardo del VOX (0-10)
//   0E blocco tasti automatico (s)      0F tasti bloccati (bit 0-3)
//   10 lingua  11 squelch  13 toni  15 canale occupato  16 suoneria  17 blocco tasti
//   18 nome (16)                        28 toni di conferma (bit 1-6)
//   2C coda del subtono (0 / 550 = 55 Hz)  2E luminosità (1-6)  2F retroilluminazione
//   30 VOX  32 compressore  36 / 37 tasti su e giù  3C nome o frequenza
//   3D doppio ascolto  3E scansione  3F schermata di accensione
//   40 / 48 righe di accensione (8 + 8)  50 LED  51 / 5C lavoratore isolato
//
// Non si toccano: password di programmazione e di accensione (un errore
// bloccherebbe la radio), cifratura, modo di prova, canale di emergenza, tempo di
// permanenza e gli altri byte del modulo.

import (
	"encoding/hex"
	"sync"
)

const drBCSize = 100

// drBC: posizione del modulo delle impostazioni generali (-1 se manca)
func drBC(img []byte) int {
	l, err := drParse(img)
	if err != nil {
		return -1
	}
	m, ok := l.mods["BC"]
	if !ok || m.off < 0 || m.off+drBCSize > len(img) {
		return -1
	}
	return m.off
}

func drSetStr(key, group, label, desc string, off, n int) setDef {
	d := rdtyStr(key, group, label, desc, off, n)
	d.Enc.Pad = &zeroPad
	return d
}

func drSetTable(b, size int) *setTable {
	g1, g2, g3, g4 := "Radio e identificativo DMR", "Trasmissione e ascolto", "Toni e segnalazioni", "Display, tasti e risparmio"
	t := &setTable{Class: "DR1801", Size: size, Source: "programma del costruttore «DR-1801A6» (modulo delle impostazioni generali), confrontato con la descrizione di qdmr"}
	burst := func(v uint16) *string { s := hex.EncodeToString([]byte{byte(v), byte(v >> 8)}); return &s }
	t.Settings = []setDef{
		drSetStr("radio_name", g1, "Nome della radio", "Nome mostrato dalla radio (di solito il nominativo), fino a 16 caratteri.", b+0x18, 16),
		{Key: "radio_id", Group: g1, Label: "ID DMR della radio", Type: "int", Min: 1, Max: 16776415, ItLabel: "ID DMR della radio",
			ItDesc: "Numero DMR personale (ID radio), assegnato da RadioID.net al nominativo. Le altre stazioni e i ponti lo vedono come mittente.",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(b), "ffffffff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
		rdtyList("boot_disp", g1, "Schermata di accensione", "Che cosa mostra la radio all'accensione: l'immagine del costruttore o le due righe di testo.", b+0x3F, 0xFF, []byte{0, 1}, []string{"Immagine", "Testo (le due righe)"}),
		drSetStr("intro1", g1, "Testo di accensione, riga 1", "Prima riga del messaggio mostrato all'accensione (8 caratteri).", b+0x40, 8),
		drSetStr("intro2", g1, "Testo di accensione, riga 2", "Seconda riga del messaggio mostrato all'accensione (8 caratteri).", b+0x48, 8),
		rdtyList("language", g1, "Lingua dei menu", "Lingua dei menu della radio.", b+0x10, 0xFF, []byte{0, 1}, []string{"Cinese semplificato", "Inglese"}),

		{Key: "tot", Group: g2, Label: "Tempo massimo di trasmissione (s)", Type: "int", Min: 0, Max: 495, Step: 15, ItLabel: "Tempo massimo di trasmissione (s)",
			ItDesc: "Dopo questo tempo la radio interrompe la trasmissione, a passi di 15 secondi; 0 = nessun limite.",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(b + 4), "ffff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 15}},
		rdtyList("squelch", g2, "Squelch", "Soglia del silenziatore in FM: normale oppure stretta (apre solo con segnali più forti).", b+0x11, 0xFF, []byte{0, 1}, []string{"Normale", "Stretto"}),
		rdtyBool("busy_lock", g2, "Blocco con canale occupato", "Impedisce di trasmettere mentre il canale è occupato.", b+0x15, 0, false),
		rdtyBool("vox", g2, "VOX", "Trasmissione comandata dalla voce, senza premere il PTT.", b+0x30, 0, false),
		rdtyList("vox_level", g2, "Sensibilità del VOX", "Livello di voce che fa partire la trasmissione con il VOX (da 1 a 3).", b+0x0A, 0xFF, []byte{1, 2, 3}, []string{"1", "2", "3"}),
		rdtyList("vox_delay", g2, "Ritardo del VOX", "Per quanto la radio resta in trasmissione dopo che si smette di parlare: valore da 0 a 10 del programma del costruttore.", b+0x0C, 0xFF,
			seqBytes(11, 0, 1, 0), strNums(11, 0, 1, "")),
		rdtyBool("compander", g2, "Compressore ed espansore", "Compressione della voce in trasmissione ed espansione in ricezione (FM): serve che la usi anche il corrispondente.", b+0x32, 0, false),
		{Key: "tail_tone", Group: g2, Label: "Coda del subtono (55 Hz)", Type: "list", Options: []string{"0", "1"}, ItOpts: []string{"Spenta", "55 Hz"}, ItLabel: "Coda del subtono (55 Hz)",
			ItDesc: "Alla fine della trasmissione la radio manda un tono a 55 Hz che chiude lo squelch del corrispondente senza il fruscio finale.",
			Enc:    &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(b + 0x2C), "ffff"}}, Table: []*string{burst(0), burst(550)}}},
		rdtyList("dual_watch", g2, "Attesa su due canali", "Come nel programma del costruttore («Dual StandBy»): spenta, doppia attesa (la radio ascolta i due canali del display) oppure attesa singola.", b+0x3D, 0xFF,
			[]byte{0, 1, 2}, []string{"Spenta", "Doppia attesa", "Attesa singola"}),
		rdtyList("scan_mode", g2, "Modo di scansione", "Quando la scansione riprende: dopo un tempo, alla fine del segnale (portante) o si ferma (ricerca).", b+0x3E, 0xFF, []byte{0, 1, 2}, []string{"A tempo", "A portante", "Si ferma"}),

		rdtyBool("key_tone", g3, "Toni della radio", "Spento: la radio non emette i toni dei tasti e di conferma.", b+0x13, 0, false),
		rdtyBool("voice", g3, "Annuncio vocale", "La radio annuncia a voce canale e funzioni.", b+0x09, 0, false),
		rdtyList("ring", g3, "Suoneria delle chiamate", "Suoneria per le chiamate in arrivo (da 1 a 20) oppure spenta.", b+0x16, 0xFF, seqBytes(21, 0, 1, 0), append([]string{"Spenta"}, strNums(20, 1, 1, "")...)),
		rdtyBool("tone_dmr_out", g3, "Tono di inizio chiamata (digitale)", "Tono quando parte una chiamata DMR.", b+0x28, 1, false),
		rdtyBool("tone_fm_out", g3, "Tono di inizio chiamata (analogico)", "Tono quando parte una trasmissione FM.", b+0x28, 2, false),
		rdtyBool("tone_dmr_end", g3, "Tono di fine voce (digitale)", "Tono quando si rilascia il PTT in DMR.", b+0x28, 3, false),
		rdtyBool("tone_fm_end", g3, "Tono di fine voce (analogico)", "Tono quando si rilascia il PTT in FM.", b+0x28, 4, false),
		rdtyBool("tone_call_end", g3, "Tono di fine chiamata (digitale)", "Tono quando una chiamata DMR si chiude.", b+0x28, 5, false),
		rdtyBool("tone_msg", g3, "Tono dei messaggi", "Tono all'arrivo di un messaggio.", b+0x28, 6, false),

		rdtyList("ch_display", g4, "Che cosa mostra il canale", "Nel modo canali il display mostra il numero, il nome oppure la frequenza.", b+0x3C, 0xFF, []byte{0, 1, 2}, []string{"Numero", "Nome", "Frequenza"}),
		rdtyList("up_mode", g4, "Banda superiore: canali o VFO", "La riga in alto del display lavora sui canali oppure a frequenza libera (VFO).", b+0x36, 0xFF, []byte{0, 1}, []string{"Canali", "Frequenza libera (VFO)"}),
		rdtyList("down_mode", g4, "Banda inferiore: canali o VFO", "La riga in basso del display lavora sui canali oppure a frequenza libera (VFO).", b+0x37, 0xFF, []byte{0, 1}, []string{"Canali", "Frequenza libera (VFO)"}),
		rdtyList("brightness", g4, "Luminosità del display", "Luminosità del display, da 1 a 6.", b+0x2E, 0xFF, seqBytes(6, 1, 1, 0), strNums(6, 1, 1, "")),
		rdtyList("backlight", g4, "Retroilluminazione", "Per quanto resta accesa la luce del display dopo l'ultimo tasto.", b+0x2F, 0xFF, []byte{0, 1, 2, 3}, []string{"Sempre accesa", "Spenta", "5 s", "10 s"}),
		rdtyBool("led", g4, "Indicatore luminoso (LED)", "Spento: la radio non accende il LED.", b+0x50, 0, false),
		rdtyList("power_save", g4, "Risparmio energetico", "In ascolto la radio spegne il ricevitore a intervalli: rapporto fra tempo acceso e tempo spento.", b+0x08, 0xFF, []byte{0, 1, 2, 3}, []string{"Spento", "1:1", "1:2", "1:4"}),
		rdtyBool("key_lock", g4, "Blocco automatico dei tasti", "I tasti si bloccano da soli dopo il tempo indicato sotto.", b+0x17, 0, false),
		{Key: "key_lock_time", Group: g4, Label: "Attesa prima del blocco dei tasti (s)", Type: "int", Min: 5, Max: 255, ItLabel: "Attesa prima del blocco dei tasti (s)",
			ItDesc: "Secondi senza premere tasti dopo i quali scatta il blocco automatico (da 5 a 255).",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(b + 0x0E), "ff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
		rdtyBool("lock_ptt", g4, "Il blocco ferma anche il PTT", "Con i tasti bloccati non si può trasmettere.", b+0x0F, 0, false),
		rdtyBool("lock_side1", g4, "Il blocco ferma il tasto laterale 1", "Con i tasti bloccati il tasto laterale 1 non funziona.", b+0x0F, 1, false),
		rdtyBool("lock_side2", g4, "Il blocco ferma il tasto laterale 2", "Con i tasti bloccati il tasto laterale 2 non funziona.", b+0x0F, 2, false),
		rdtyBool("lock_knob", g4, "Il blocco ferma il selettore dei canali", "Con i tasti bloccati non si cambia canale.", b+0x0F, 3, false),
		{Key: "lone_resp", Group: g4, Label: "Lavoratore isolato: tempo di risposta (min)", Type: "int", Min: 0, Max: 255, ItLabel: "Lavoratore isolato: tempo di risposta (min)",
			ItDesc: "Minuti senza usare la radio dopo i quali parte il promemoria del lavoratore isolato.",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(b + 0x51), "ff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
		{Key: "lone_remind", Group: g4, Label: "Lavoratore isolato: durata del promemoria (s)", Type: "int", Min: 0, Max: 255, ItLabel: "Lavoratore isolato: durata del promemoria (s)",
			ItDesc: "Secondi di promemoria prima che la radio mandi l'allarme del lavoratore isolato.",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(b + 0x5C), "ff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
	}
	return t
}

var (
	drSetMu    sync.Mutex
	drSetCache = map[[2]int]*setTable{}
)

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == "bf-dr1801uv" },
		get: func(kind string, img []byte) *setTable {
			b := drBC(img)
			if b < 0 {
				return nil
			}
			k := [2]int{b, len(img)}
			drSetMu.Lock()
			defer drSetMu.Unlock()
			if t := drSetCache[k]; t != nil {
				return t
			}
			t := drSetTable(b, len(img))
			drSetCache[k] = t
			return t
		},
	})
}
