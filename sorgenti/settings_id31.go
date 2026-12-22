// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.77: liste dei nominativi D-STAR di Icom ID-31A, ID-51, ID-51 Plus e ID-51
// Plus2, «come CHIRP». In CHIRP (icf.py, get_settings) queste radio hanno fra le
// impostazioni tre liste: URCALL, ripetitori e MYCALL; set_settings le passa a
// set_urcall_list / set_repeater_call_list / set_mycall_list, che per queste
// radio non scrivono niente (chirp_common.IcomDstarSupport). Qui quindi si
// leggono soltanto. Le posizioni vengono dalle strutture dei driver di CHIRP
// (id31.py, id51.py, id51plus.py), calcolate con il suo modulo «bitwise»;
// i valori sono confrontati con quelli che dà CHIRP (settings_id31_test.go).

import (
	"strconv"
	"strings"
)

type id31Lists struct {
	ur, my          int // 200 × 8 caratteri; 6 × (8 caratteri + 4 di nota)
	rpt, rptN       int // nominativi dei ripetitori impacchettati (7 byte); rpt < 0: la lista non c'è
	rep, repStep, n int // memorie dei ripetitori: posizione del nominativo, passo, quante
}

var id31ListAt = map[string]id31Lists{
	"ic-id31":      {0x10F68, 0x10F20, 0xFABC, 700, 0x74C8, 49, 700},
	"ic-id51":      {0x14EA8, 0x14E60, 0x1384E, 750, 0xA8C8, 49, 750},
	"ic-id51plus":  {0x151E6, 0x1519E, -1, 0, 0xA8C9, 50, 750},
	"ic-id51plus2": {0x151E6, 0x1519E, -1, 0, 0xA8C9, 50, 750},
}

const (
	id31GMy  = "D-STAR · MYCALL"
	id31GUr  = "D-STAR · URCALL"
	id31GRpt = "D-STAR · RPT"
	// caratteri che CHIRP lascia nei nominativi delle liste
	id31CallChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-"
	id31ListNote  = "Liste dei nominativi D-STAR, come le mostra CHIRP: si leggono soltanto."
)

// id31CallText: nominativo di 8 caratteri impacchettato in 7 byte (7 bit l'uno)
func id31CallText(b []byte) string {
	var acc uint64
	for _, x := range b[:7] {
		acc = acc<<8 | uint64(x)
	}
	out := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		out[i] = byte(acc & 0x7F)
		acc >>= 7
	}
	return string(out)
}

// id31CallShow: il nominativo come lo mostra CHIRP nella lista
func id31CallShow(s string) string {
	if s == "CALLSIGN" {
		return ""
	}
	return strings.TrimRight(strings.Map(func(r rune) rune {
		if strings.ContainsRune(id31CallChars, r) {
			return r
		}
		return -1
	}, s), " ")
}

// id31CallLists: le tre liste nell'ordine e con la numerazione di CHIRP
func id31CallLists(kind string, img []byte) (ur, rpt, my []string, ok bool) {
	p, has := id31ListAt[kind]
	if !has || len(img) < p.ur+200*8 || len(img) < p.rep+(p.n-1)*p.repStep+7 {
		return nil, nil, nil, false
	}
	for i := 0; i < 200; i++ {
		ur = append(ur, id31CallShow(string(img[p.ur+8*i:p.ur+8*i+8])))
	}
	for i := 0; i < 6; i++ {
		my = append(my, id31CallShow(string(img[p.my+12*i:p.my+12*i+8])))
	}
	if p.rpt >= 0 {
		for i := 0; i < p.rptN; i++ {
			c := id31CallText(img[p.rpt+7*i:])
			if strings.TrimRight(c, " ") != "" && c != "CALLSIGN" {
				rpt = append(rpt, id31CallShow(c))
			}
		}
	}
	for i := 0; i < p.n; i++ {
		rpt = append(rpt, id31CallShow(id31CallText(img[p.rep+p.repStep*i:])))
	}
	return ur, rpt, my, true
}

func id31SetTable(kind string, img []byte) *setTable {
	t := &setTable{Class: "ICOM-DSTAR-" + kind, Size: len(img), Source: "CHIRP"}
	ur, rpt, my, ok := id31CallLists(kind, img)
	if !ok {
		my = make([]string, 6)
	}
	t.Settings = append(t.Settings, setDef{Key: "dstar_note", Group: id31GMy, Label: "D-STAR", Type: "info", Value: id31ListNote})
	add := func(group, pre string, list []string, all bool) {
		for i, c := range list {
			if c == "" && !all {
				continue // CHIRP mostra anche le righe vuote: qui solo quelle con un nominativo
			}
			t.Settings = append(t.Settings, setDef{Key: pre + strconv.Itoa(i), Group: group, Label: strconv.Itoa(i), Type: "info", Value: c})
		}
	}
	add(id31GMy, "my", my, true)
	add(id31GUr, "ur", ur, false)
	add(id31GRpt, "rpt", rpt, false)
	return t
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := id31ListAt[kind]; return ok },
		get: id31SetTable,
	})
}
