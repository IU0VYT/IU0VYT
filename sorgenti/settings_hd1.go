// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.103: impostazioni delle Ailunce HD1 e HD2 (Retevis). Scritte da zero dalla
// scheda APPOGGIO\ANALISI_Ailunce_HD1_2026-12-30.md; fonte dei fatti: la
// descrizione della memoria nelle due proposte di qdmr (GPL-3), che conoscono solo
// queste voci:
//
//   spazio piccolo 2950 + 20h   squelch, da 0 a 9 (un byte)
//   spazio piccolo 2950 + 21h   bit 5: annunci vocali
//   spazio piccolo 4000         primo dei 32 ID DMR: numero (32 bit, prima il byte
//                               basso) e nome (16 caratteri, il resto a zero)
//
//   pagina 2200, zona + 81h     nome della zona (16 caratteri, il resto a zero)
//
// I canali nuovi usano il primo ID dell'elenco. Dalla 4.104 si offrono anche
// gli altri ID che la radio ha già (voci 2-32 non vuote: numero e nome, da
// cambiare al loro posto); un ID in più non si crea e il canale tiene quello
// che usa. Il resto delle impostazioni resta com'è nella radio. Le voci si offrono solo in una
// memoria letta da una radio (è l'unica che si può scrivere). I nomi delle zone
// si offrono solo per le zone che ci sono in quella memoria: per questo la tabella
// si completa ogni volta sulla memoria aperta.

import "fmt"

func hd1SetTable(kind string, o *hd1Opt) *setTable {
	g1, g2 := "Radio e identificativo DMR", "Ascolto"
	set, ids := o.smallAt(0x2950), o.smallAt(0x4000)
	t := &setTable{Class: "HD1-" + kind, Size: o.size(), Source: "descrizione della memoria di qdmr (fonte libera)"}
	t.Settings = []setDef{
		{Key: "radio_id", Group: g1, Label: "ID DMR della radio", Type: "int", Min: 1, Max: 16777215, ItLabel: "ID DMR della radio",
			ItDesc: "Numero DMR personale (ID radio), assegnato da RadioID.net al nominativo. È il primo dell'elenco degli ID della radio, quello che usano i canali nuovi.",
			Enc:    &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(ids), "ffffffff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
		drSetStr("radio_name", g1, "Nome della radio", "Nome abbinato al primo ID DMR (di solito il nominativo), fino a 16 caratteri.", ids+4, 16),
		rdtyList("squelch", g2, "Squelch", "Soglia del silenziatore in FM, da 0 (sempre aperto) a 9.", set+0x20, 0xFF, seqBytes(10, 0, 1, 0), strNums(10, 0, 1, "")),
		rdtyBool("voice", g2, "Annunci vocali", "La radio annuncia a voce canale e funzioni.", set+0x21, 5, false),
	}
	return t
}

var hd1SetTables = map[string]*setTable{
	"rt-hd1": hd1SetTable("rt-hd1", hd1O),
	"rt-hd2": hd1SetTable("rt-hd2", hd2O),
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return hd1SetTables[kind] != nil },
		get: func(kind string, img []byte) *setTable {
			m := genByID[kind]
			if m == nil || !hd1o(m).ok(img) || img[7] != 1 {
				return nil
			}
			return hd1WithZones(hd1SetTables[kind], hd1o(m), img)
		},
	})
}

// hd1WithZones: la tabella di base più una voce per il nome di ogni zona presente
func hd1WithZones(base *setTable, o *hd1Opt, img []byte) *setTable {
	t := &setTable{Class: base.Class, Size: base.Size, Source: base.Source, Settings: append([]setDef{}, base.Settings...)}
	// 4.104: gli altri ID DMR presenti (voce libera = tutta a FF)
	for k := 1; k < 32; k++ {
		at := o.smallAt(0x4000) + k*20
		if n := uint32(img[at]) | uint32(img[at+1])<<8 | uint32(img[at+2])<<16 | uint32(img[at+3])<<24; n < 1 || n > dmrMaxID {
			continue
		}
		g := "Radio e identificativo DMR"
		t.Settings = append(t.Settings,
			setDef{Key: fmt.Sprintf("radio_id_%d", k+1), Group: g, Label: fmt.Sprintf("ID DMR n. %d", k+1), Type: "int", Min: 1, Max: 16777215,
				ItLabel: fmt.Sprintf("ID DMR n. %d", k+1),
				ItDesc:  "Un altro ID DMR memorizzato nella radio. Lo usano i canali a cui è stato assegnato con il programma del costruttore.",
				Enc:     &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(at), "ffffffff"}}, Endian: "le", Fmt: "bin", Num: 1, Den: 1}},
			drSetStr(fmt.Sprintf("radio_name_%d", k+1), g, fmt.Sprintf("Nome dell'ID n. %d", k+1), "Nome abbinato a questo ID DMR, fino a 16 caratteri.", at+4, 16))
	}
	for z := 0; z < o.zones; z++ {
		if !hd1Used(o.zone(img, z)) {
			continue
		}
		t.Settings = append(t.Settings, drSetStr(fmt.Sprintf("zone_name_%d", z+1), "Zone", fmt.Sprintf("Nome della zona %d", z+1),
			"Nome della zona mostrato dalla radio, fino a 16 caratteri. Le zone si formano dalla colonna «Zone» dei canali.",
			o.bulkAt(hd1ZonePage)+z*hd1ZoneRec+0x81, 16))
	}
	return t
}
