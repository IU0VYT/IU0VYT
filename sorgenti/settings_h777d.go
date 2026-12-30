// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.102: impostazioni della Retevis H777D (versioni PMR e FRS: stesso programma),
// ricavate dalla finestra «Optional Features» (AFoptional) del programma del
// costruttore «H777D-PMR» / «H777D-FRS» (Setup 0509), della famiglia «BF480».
//
// La finestra è quella di tutta la famiglia; per questa radio il disegno lascia
// visibili venti caselle (le altre stanno in gruppi resi invisibili, e nessun'altra
// parte del programma le riaccende). Ogni casella legge e scrive lo stesso byte,
// con il numero d'ordine della scelta (indirizzi della radio):
//
//	0x0E20 squelch (0-9)                   0x0E32 ripresa della scansione (TO, CO, SE)
//	0x0E21 tasto laterale 1, breve         0x0E33 tasto laterale 2, breve
//	0x0E22 tasto laterale 1, lungo         0x0E34 tasto laterale 2, lungo
//	0x0E23 risparmio (spento, acceso)      0x0E38 blocco automatico dei tasti
//	0x0E24 livello del VOX (1-10)          0x0E3C contrasto del display (1-9)
//	0x0E25 VOX (spento, acceso)            0x0E3D retroilluminazione in attesa
//	0x0E26 retroilluminazione (spento,     0x0E3E retroilluminazione in ricezione
//	       1-10 s)                         0x0E3F retroilluminazione in trasmissione
//	0x0E28 suono dei tasti                        (spento, blu, arancione, viola)
//	0x0E29 TOT (15-180 s)                  0x0E40 modalità dell'allarme
//	0x0E2E guida vocale (spento, inglese)  0x0E47 tono di fine trasmissione
//
// I tasti laterali hanno sette scelte con numeri non in fila: spento 0, monitor 1,
// scansione 2, VOX 3, torcia 5, allarme di emergenza 11, blocco del canale 12.
// A differenza della B3S, qui il suono dei tasti si legge e si scrive nello stesso
// byte (0x0E28), quindi si può mostrare.
//
// Le impostazioni si vedono solo in una memoria letta dalla radio: in una scheda
// nuova le tre righe sono vuote (FF) e non si scrivono (vedi h777dFam.Upload).

import (
	"bytes"
	"encoding/hex"
	"strconv"
)

const (
	h777dSetAt  = 0x0E20 // prima delle tre righe di impostazioni
	h777dSetLen = 0x30
)

// h777dHasSettings: l'immagine contiene le tre righe di impostazioni lette dalla radio
func h777dHasSettings(img []byte) bool {
	a := 8 + h777dSetAt
	return len(img) >= a+h777dSetLen && !bytes.Equal(img[a:a+h777dSetLen], bytes.Repeat([]byte{0xFF}, h777dSetLen))
}

var h777dSetTable = func() *setTable {
	gOp, gDisp, gKeys := "Funzionamento", "Display e suoni", "Tasti laterali"
	t := &setTable{Class: "IU0VYT_Retevis_H777D", Size: 8 + h777dSetAt + h777dSetLen, Source: t17Src("«H777D-PMR» / «H777D-FRS» (Setup 0509)")}
	add := func(addr int, key, group, label, desc, warn string, opts []string, vals []int) {
		enc := &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(8 + addr), "ff"}}}
		d := setDef{Key: key, Group: group, Label: label, ItLabel: label, ItDesc: desc, ItWarn: warn, Enc: enc}
		hx := func(v int) *string { s := hex.EncodeToString([]byte{byte(v)}); return &s }
		if opts == nil {
			d.Type = "bool"
			enc.Table = []*string{hx(0), hx(1)}
		} else {
			d.Type, d.ItOpts = "list", opts
			for i := range opts {
				v := i
				if vals != nil {
					v = vals[i]
				}
				d.Options = append(d.Options, strconv.Itoa(i))
				enc.Table = append(enc.Table, hx(v))
			}
		}
		t.Settings = append(t.Settings, d)
	}
	keys := []string{"Spento", "Monitor", "Scansione", "VOX", "Torcia", "Allarme di emergenza", "Blocco del canale"}
	keyVals := []int{0, 1, 2, 3, 5, 11, 12}
	colors := []string{"Spento", "Blu", "Arancione", "Viola"}
	add(0x0E20, "squelch", gOp, "Livello squelch", "", "", ijvNums(0, 10, 1, ""), nil)
	add(0x0E29, "tot", gOp, "Tempo massimo di trasmissione (TOT)", "", "", ijvNums(15, 12, 15, " s"), nil)
	add(0x0E25, "vox_on", gOp, "VOX (trasmissione a voce)", "", wVOX, nil, nil)
	add(0x0E24, "vox", gOp, "Livello del VOX", "", "", ijvNums(1, 10, 1, ""), nil)
	add(0x0E23, "save", gOp, "Risparmio della batteria", "", "", []string{"Spento", "Acceso"}, nil)
	add(0x0E32, "screv", gOp, "Ripresa della scansione", "", "", []string{"Tempo (TO)", "Portante (CO)", "Ricerca (SE)"}, nil)
	add(0x0E38, "autolock", gOp, "Blocco automatico dei tasti", "", wLock, nil, nil)
	add(0x0E40, "alarm", gOp, "Modalità dell'allarme",
		"Nel programma del costruttore: SITE (solo sulla radio), TONE (trasmette il suono), CODE (trasmette il codice).", wAlarm,
		[]string{"Solo sulla radio", "Trasmette il suono", "Trasmette il codice"}, nil)
	add(0x0E47, "roger", gOp, "Segnale di fine trasmissione (roger beep)", "", "", nil, nil)
	add(0x0E2E, "voice", gDisp, "Guida vocale", "", "", []string{"Spento", "Inglese"}, nil)
	add(0x0E28, "beep", gDisp, "Suono dei tasti", "", "", nil, nil)
	add(0x0E26, "abr", gDisp, "Durata della retroilluminazione", "", "", append([]string{"Spento"}, ijvNums(1, 10, 1, " s")...), nil)
	add(0x0E3C, "contrast", gDisp, "Contrasto del display", "", "", ijvNums(1, 9, 1, ""), nil)
	add(0x0E3D, "wtled", gDisp, "Retroilluminazione in attesa", "", "", colors, nil)
	add(0x0E3E, "rxled", gDisp, "Retroilluminazione in ricezione", "", "", colors, nil)
	add(0x0E3F, "txled", gDisp, "Retroilluminazione in trasmissione", "", "", colors, nil)
	add(0x0E21, "sidekey1s", gKeys, "Tasto laterale 1, pressione breve", "", "", keys, keyVals)
	add(0x0E22, "sidekey1l", gKeys, "Tasto laterale 1, pressione lunga", "", "", keys, keyVals)
	add(0x0E33, "sidekey2s", gKeys, "Tasto laterale 2, pressione breve", "", "", keys, keyVals)
	add(0x0E34, "sidekey2l", gKeys, "Tasto laterale 2, pressione lunga", "", "", keys, keyVals)
	return t
}()

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			if m == nil {
				return false
			}
			_, ok := m.Fam.(h777dFam)
			return ok
		},
		get: func(kind string, img []byte) *setTable {
			if !h777dHasSettings(img) {
				return nil
			}
			return h777dSetTable
		},
	})
}
