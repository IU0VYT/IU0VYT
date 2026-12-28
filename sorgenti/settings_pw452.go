// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import "sync"

// 4.52: password di programmazione mostrata anche fra le impostazioni, per le
// radio la cui tabella viene da CHIRP (la password non è in quella tabella). La
// voce si aggiunge in coda, come già fatto per la H777 nuova versione
// (rtvPwH777). La password si legge, si cambia o si toglie da qui; la modifica
// arriva alla radio quando la si scrive. Per ora: TIDRADIO TD-M11 (6 byte ASCII
// a 0x0320, riempimento FF; vedi drv_tdm11.go e ANALISI_password_solo_nostra_448.md).

// asciiPwDef: voce «password di programmazione» di n byte ASCII (cifre e lettere)
// con riempimento FF a partire da off.
func asciiPwDef(off, n int) setDef {
	pad := 0xFF
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}, Pad: &pad}
	chars := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	for _, c := range chars {
		enc.Map[string(c)] = int(c)
	}
	for k := 0; k < n; k++ {
		enc.Offs = append(enc.Offs, off+k)
	}
	return setDef{Key: "progpw", Group: "Password", Label: rtvPwLabel, ItLabel: rtvPwLabel,
		Type: "str", MaxLen: n, Charset: chars, ItDesc: rtvPwDesc, ItWarn: rtvPwWarn, Enc: enc}
}

// pwAmongSettings: aggiunge la voce della password in coda alla tabella base di
// CHIRP, con memoizzazione (come rtvPwH777).
//
// 4.96: più voci per scheda (ids è un elenco), per le password che CHIRP mostra
// fra le impostazioni e che l'estrazione automatica non sa codificare.
type pwAmong struct {
	ids map[string][]setDef
	mu  sync.Mutex
	c   map[*setTable]*setTable
}

func (p *pwAmong) table(kind string, img []byte) *setTable {
	m := genByID[kind]
	if m == nil {
		return nil
	}
	base := chirpSettings()[m.RClass]
	if base == nil {
		return nil
	}
	base = fitSetTable(m, base, img)
	if base == nil {
		return nil
	}
	ds := p.ids[kind]
	for i := range ds {
		if setDefEnd(&ds[i]) > len(img) {
			return base
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.c == nil {
		p.c = map[*setTable]*setTable{}
	}
	if t := p.c[base]; t != nil {
		return t
	}
	t := &setTable{Class: base.Class, Size: base.Size, Source: base.Source}
	t.Settings = append(append([]setDef{}, base.Settings...), ds...)
	p.c[base] = t
	return t
}

func init() {
	tdm11 := &pwAmong{ids: map[string][]setDef{
		"tdr-tdm11-22":     {asciiPwDef(0x0320, 6)},
		"tdr-tdm11-16":     {asciiPwDef(0x0320, 6)},
		"tdr-tdm11-16v095": {asciiPwDef(0x0320, 6)},
	}}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := tdm11.ids[kind]; return ok },
		get: tdm11.table,
	})
}
