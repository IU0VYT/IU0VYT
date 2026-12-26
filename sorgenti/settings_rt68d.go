// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.87: impostazioni generali delle Retevis RT68D, RT668D, P4 e P64 (blocco 2
// della memoria; nei programmi del costruttore le posizioni sono contate da
// 16, qui dall'inizio dei dati del blocco). Solo le voci che il programma del
// costruttore mostra, con un elenco che non dipende da altro e con lo stesso
// trattamento nei quattro programmi:
//   68  livello dello squelch, 0-9
//   69  modo di scansione: 0 a tempo, 1 a portante
//   70  VOX: bit 7 acceso, 4 bit bassi livello 1-9 (solo RT68D e RT668D: nel
//       programma di P4 e P64 la casella è trattata in un altro modo)
//   71  tono di fine trasmissione: 0 o 1
//   78  risparmio della batteria: 4 bit bassi 0 spento, 1 = 1:1, 2 = 1:2,
//       3 = 1:4; 4 bit alti ritardo, da 5 a 60 s a passi di 5
//   79  guida vocale: 0 spenta, 1 inglese, 2 cinese
// 4.89: password di programmazione (stessa finestra dei quattro programmi):
//   28-35  fino a 8 cifre ASCII, riempimento FF
//   8      2 = password attiva, F8 = nessuna password
// È un controllo del solo programma del costruttore (la radio risponde
// comunque): qui è una voce delle impostazioni, vuota = nessuna password. Il
// byte 8 segue il testo (rt68dFam.afterSettings), come fa la casella del
// programma del costruttore.
// Restano della radio: volumi e guadagni (nascosti dal programma), tasti,
// chiavi, modo dei canali e tutto il resto.
//
// Ogni voce cambia solo i suoi bit: il resto del byte resta com'è.

func rt68dSetDefs(p4 bool) []rtvSet {
	at := rt68dOff[2]
	d := []rtvSet{
		{"squelch", "Livello dello squelch", at + 68, 0xFF, rtvSeq(10), ijvNums(0, 10, 1, "")},
		{"scanmode", "Modo di scansione", at + 69, 0xFF, rtvSeq(2), []string{"TO (a tempo)", "CO (a portante)"}},
	}
	if !p4 {
		d = append(d,
			rtvSet{"voxsw", "VOX", at + 70, 0x80, nil, nil},
			rtvSet{"voxlevel", "Livello del VOX", at + 70, 0x0F, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, ijvNums(1, 9, 1, "")})
	}
	return append(d,
		rtvSet{"roger", "Tono di fine trasmissione", at + 71, 0xFF, rtvSeq(2), []string{"Spento", "Acceso"}},
		rtvSet{"save", "Risparmio della batteria", at + 78, 0x0F, rtvSeq(4), []string{"Spento", "1:1", "1:2", "1:4"}},
		rtvSet{"savedelay", "Ritardo del risparmio della batteria", at + 78, 0xF0, rt45pVals(12, 4), ijvNums(5, 12, 5, " s")},
		rtvSet{"voice", "Guida vocale", at + 79, 0xFF, rtvSeq(3), []string{"Spenta", "Inglese", "Cinese"}})
}

var rt68dSetTables = map[string]*setTable{}

const (
	rt68dPwAt   = 28   // nei dati del blocco 2
	rt68dPwLen  = 8    // cifre
	rt68dPwFlag = 8    // nei dati del blocco 2
	rt68dPwOn   = 0x02 // password attiva
	rt68dPwOff  = 0xF8 // nessuna password
)

// rt68dPwDef: la voce della password di programmazione (solo cifre).
func rt68dPwDef() setDef {
	pad := 0xFF
	const digits = "0123456789"
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}, Pad: &pad}
	for _, c := range digits {
		enc.Map[string(c)] = int(c)
	}
	for k := 0; k < rt68dPwLen; k++ {
		enc.Offs = append(enc.Offs, rt68dOff[2]+rt68dPwAt+k)
	}
	return setDef{Key: "progpw", Group: "Password", Label: rtvPwLabel, ItLabel: rtvPwLabel, Type: "str",
		MaxLen: rt68dPwLen, Charset: digits, ItDesc: rtvPwDescDigits, ItWarn: rtvPwWarn, Enc: enc}
}

// afterSettings: dopo una modifica delle impostazioni il byte «password
// attiva» segue il testo della password: una cifra almeno = attiva, nessuna =
// spenta. Una memoria mai letta da una radio non si tocca.
func (rt68dFam) afterSettings(img []byte) {
	if len(img) != rt68dSize || rt68dFresh(img) {
		return
	}
	at := rt68dOff[2]
	flag := byte(rt68dPwOff)
	for _, b := range img[at+rt68dPwAt : at+rt68dPwAt+rt68dPwLen] {
		if b >= '0' && b <= '9' {
			flag = rt68dPwOn
		}
	}
	img[at+rt68dPwFlag] = flag
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			if m == nil {
				return false
			}
			_, ok := m.Fam.(rt68dFam)
			return ok
		},
		get: func(kind string, img []byte) *setTable {
			m := genByID[kind]
			if m == nil {
				return nil
			}
			if _, ok := m.Fam.(rt68dFam); !ok || len(img) != rt68dSize || rt68dFresh(img) {
				// scheda nuova, mai letta da una radio: il blocco delle impostazioni è vuoto
				return nil
			}
			rtvSetMu.Lock()
			defer rtvSetMu.Unlock()
			t := rt68dSetTables[kind]
			if t == nil {
				t = rtvBuildTable(kind, rt68dSize, "programma del costruttore "+m.Name, rt68dSetDefs(rt68dP4(m)))
				t.Settings = append(t.Settings, rt68dPwDef())
				rt68dSetTables[kind] = t
			}
			return t
		},
	})
}
