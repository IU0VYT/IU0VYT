// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"strconv"
	"strings"
)

// 4.88: impostazioni generali della Retevis RT83 (scheda ANALISI_Retevis_RT83;
// finestra «impostazioni di base» del programma del costruttore). Solo le voci
// con un elenco che non dipende da altro:
//   69     bit 0 risparmio della batteria, bit 2 retroilluminazione, bit 3
//          blocco dei tasti, bit 4 lingua (0 cinese, 1 inglese); il bit 1 (GPS)
//          nel programma del costruttore è nascosto e qui non si tocca
//   70     ritardo del risparmio della batteria, da 10 a 60 s
//   13764  livello del VOX, 1-9
//   13765  livello dello squelch, 0-9
//   13766  tempo massimo di trasmissione: 0 spento, n = n × 30 s fino a 510 s
// 4.89, dalle finestre «tasti», «suoni» e «impostazioni di base» dello stesso
// programma (ogni casella scrive nel byte il valore della scelta, senza conti):
//   107        durata della pressione lunga, 0-31 = 0-15,5 s a passi di 0,5 s
//   108-117    funzione dei tasti giallo, blu, nero, P1, P2: prima la pressione
//              lunga, poi la breve; 19 funzioni (rt83KeyVals)
//   87         profilo dei suoni: 0 normale, 1 silenzioso
//   88-90      suono dei messaggi, delle chiamate private e di gruppo: 0-4
//   91, 92     bip dei tasti e avviso della batteria: bit 7 acceso, bit 0-3
//              volume da 0 a 13
//   107514-5   attesa dopo una chiamata di gruppo e privata: 0-14 = 0-7 s
//   50         nome della radio, 15 caratteri più lo zero finale
//   107580     schermata di accensione (4 scelte), 107581 e 107596 le due righe
//              di testo da 15 byte
//   78, 79-84  password di lettura: byte «attiva» e sei cifre ASCII
//   71, 72-77  password di scrittura, uguale. «655350» è il valore di fabbrica e
//              per il programma del costruttore vale «nessuna password»
// Restano della radio: ID DMR, guadagni del microfono, allarmi, «uomo a terra»,
// modo dello strumento di misura (BER), menu nascosti e tutto il resto.
//
// Ogni voce cambia solo i suoi bit: il resto del byte resta com'è.

func rt83SetDefs() []rtvSet {
	delay := make([]byte, 51)
	for i := range delay {
		delay[i] = byte(10 + i)
	}
	return []rtvSet{
		{"squelch", "Livello dello squelch", 13765, 0xFF, rtvSeq(10), ijvNums(0, 10, 1, "")},
		{"voxlevel", "Livello del VOX", 13764, 0xFF, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, ijvNums(1, 9, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 13766, 0xFF, rtvSeq(18), append([]string{"Spento"}, ijvNums(30, 17, 30, " s")...)},
		{"save", "Risparmio della batteria", 69, 0x01, nil, nil},
		{"savedelay", "Ritardo del risparmio della batteria", 70, 0xFF, delay, ijvNums(10, 51, 1, " s")},
		{"backlight", "Retroilluminazione", 69, 0x04, nil, nil},
		{"keylock", "Blocco dei tasti", 69, 0x08, nil, nil},
		{"lang", "Lingua", 69, 0x10, []byte{0x00, 0x10}, []string{"Cinese", "Inglese"}},
	}
}

// rt83KeyVals / rt83KeyNames: le 19 funzioni dei tasti, con il valore scritto.
var rt83KeyVals = []byte{0, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 25}

func rt83KeyNames() []string {
	return []string{"Nessuna funzione", "Riattiva una radio", "Controllo di una radio", "Disattiva una radio",
		"Potenza alta / bassa", "Monitor", "Emergenza: avvia", "Emergenza: ferma", "Scelta della zona", "Scansione",
		"VOX", "Chiamata rapida 1", "Chiamata rapida 2", "Chiamata rapida 3", "Chiamata rapida 4", "Chiamata rapida 5",
		"Tasso di errore (BER)", "Ponte / diretto (talk around)", "Tono 1750 Hz"}
}

const (
	rt83GrpSounds = "Suoni"
	rt83GrpStart  = "Nome e accensione"
	rt83PwDesc    = "È un controllo del solo programma del costruttore: questo programma legge e scrive la radio anche quando c'è (come CHIRP). " +
		"Sei cifre; «655350» è il valore di fabbrica e per il programma del costruttore vale «nessuna password». La modifica arriva alla radio quando la scrivi."
)

// rt83MoreDefs: le voci a scelta aggiunte nella 4.89 (tasti, suoni, attese).
func rt83MoreDefs() []rtvSet {
	half := make([]string, 32)
	for i := range half {
		half[i] = strconv.Itoa(i/2) + "," + strconv.Itoa(i%2*5) + " s"
	}
	tones := []string{"Suono 1", "Suono 2", "Suono 3", "Suono 4", "Suono 5"}
	vol := ijvNums(0, 14, 1, "")
	out := []rtvSet{{"keylong", "Durata della pressione lunga", 107, 0xFF, rtvSeq(32), half}}
	// i tre tasti colorati hanno l'etichetta intera (si traduce); P1 e P2 no
	col := [][2]string{
		{"Tasto giallo (pressione breve)", "Tasto giallo (pressione lunga)"},
		{"Tasto blu (pressione breve)", "Tasto blu (pressione lunga)"},
		{"Tasto nero (pressione breve)", "Tasto nero (pressione lunga)"}}
	for i, id := range []string{"y", "b", "k", "p1", "p2"} {
		short, long := "", ""
		if i < len(col) {
			short, long = col[i][0], col[i][1]
		} else {
			k := strings.ToUpper(id)
			short, long = "Tasto "+k+" (pressione breve)", "Tasto "+k+" (pressione lunga)"
		}
		out = append(out,
			rtvSet{"key" + id + "s", short, 109 + 2*i, 0xFF, rt83KeyVals, rt83KeyNames()},
			rtvSet{"key" + id + "l", long, 108 + 2*i, 0xFF, rt83KeyVals, rt83KeyNames()})
	}
	return append(out,
		rtvSet{"sndmode", "Profilo dei suoni", 87, 0xFF, rtvSeq(2), []string{"Normale", "Silenzioso"}},
		rtvSet{"sndmsg", "Suono dei messaggi", 88, 0xFF, rtvSeq(5), tones},
		rtvSet{"sndpriv", "Suono delle chiamate private", 89, 0xFF, rtvSeq(5), tones},
		rtvSet{"sndgroup", "Suono delle chiamate di gruppo", 90, 0xFF, rtvSeq(5), tones},
		rtvSet{"sndkey", "Bip dei tasti", 91, 0x80, nil, nil},
		rtvSet{"sndkeyvol", "Volume del bip dei tasti", 91, 0x0F, rtvSeq(14), vol},
		rtvSet{"sndbatt", "Avviso di batteria scarica", 92, 0x80, nil, nil},
		rtvSet{"sndbattvol", "Volume dell'avviso di batteria scarica", 92, 0x0F, rtvSeq(14), vol},
		rtvSet{"hanggroup", "Attesa dopo una chiamata di gruppo", 107514, 0xFF, rtvSeq(15), ijvNums(0, 15, 500, " ms")},
		rtvSet{"hangpriv", "Attesa dopo una chiamata privata", 107515, 0xFF, rtvSeq(15), ijvNums(0, 15, 500, " ms")},
		rtvSet{"logomode", "Schermata di accensione", 107580, 0xFF, rtvSeq(4), []string{"Nessuna", "Testo", "Immagine", "Immagine e testo"}},
		rtvSet{"pwreadon", "Password di lettura attiva", 78, 0x01, nil, nil},
		rtvSet{"pwwriteon", "Password di scrittura attiva", 71, 0x01, nil, nil})
}

// rt83SetText: voce di testo di n byte da off; chars = caratteri ammessi (un byte
// l'uno, lo stesso valore del carattere), riempimento a zero.
func rt83SetText(key, group, label, desc, chars string, off, n, min int) setDef {
	zero := 0
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}, Pad: &zero}
	for _, c := range chars {
		enc.Map[string(c)] = int(c)
	}
	for k := 0; k < n; k++ {
		enc.Offs = append(enc.Offs, off+k)
	}
	return setDef{Key: key, Group: group, Label: label, ItLabel: label, ItDesc: desc, Type: "str",
		MaxLen: n, MinLen: min, Charset: chars, Enc: enc}
}

// rt83BuildTable: le 8 voci della 4.88, poi tasti, suoni, attese, nome,
// accensione e password.
func rt83BuildTable(kind, source string) *setTable {
	t := rtvBuildTable(kind, rt83Size, source, append(rt83SetDefs(), rt83MoreDefs()...))
	for i := range t.Settings {
		d := &t.Settings[i]
		switch {
		case strings.HasPrefix(d.Key, "snd"):
			d.Group = rt83GrpSounds
		case d.Key == "logomode":
			d.Group = rt83GrpStart
		case strings.HasPrefix(d.Key, "pw"):
			d.Group = "Password"
		}
	}
	var ascii []byte
	for c := byte(0x20); c < 0x7F; c++ {
		ascii = append(ascii, c)
	}
	txt, digits := string(ascii), "0123456789"
	var out []setDef
	for _, d := range t.Settings {
		switch d.Key {
		case "logomode":
			out = append(out, rt83SetText("radioname", rt83GrpStart, "Nome della radio", "", txt, 50, 15, 0), d,
				rt83SetText("logo1", rt83GrpStart, "Testo di accensione, riga 1", "", txt, 107581, 15, 0),
				rt83SetText("logo2", rt83GrpStart, "Testo di accensione, riga 2", "", txt, 107596, 15, 0))
		case "pwreadon":
			out = append(out, d, rt83SetText("pwread", "Password", "Password di lettura", rt83PwDesc, digits, 79, 6, 6))
		case "pwwriteon":
			out = append(out, d, rt83SetText("pwwrite", "Password", "Password di scrittura", rt83PwDesc, digits, 72, 6, 6))
		default:
			out = append(out, d)
		}
	}
	t.Settings = out
	return t
}

var rt83SetTable *setTable

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			if m == nil {
				return false
			}
			_, ok := m.Fam.(rt83Fam)
			return ok
		},
		get: func(kind string, img []byte) *setTable {
			m := genByID[kind]
			if m == nil {
				return nil
			}
			if _, ok := m.Fam.(rt83Fam); !ok || len(img) != rt83Size {
				return nil
			}
			if _, _, read := rt83Range(img); !read {
				return nil // memoria di lavoro, mai letta da una radio
			}
			rtvSetMu.Lock()
			defer rtvSetMu.Unlock()
			if rt83SetTable == nil {
				rt83SetTable = rt83BuildTable(kind, "programma del costruttore "+m.Name)
			}
			return rt83SetTable
		},
	})
}
