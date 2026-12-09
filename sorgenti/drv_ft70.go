// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"context"
	"fmt"
	"strings"
)

// Yaesu FT-70DR / FT-70DE (4.59): riallineata a ft70.py di CHIRP del dicembre
// 2026 (revisione aa49ef56). Rispetto alla famiglia System Fusion di base:
//   - canali digitali: modo DN (o VW) e AMS, tenuti in digmode e ams_mode;
//   - toni incrociati (DCS solo in trasmissione, subtono / DCS, DCS / subtono);
//     i tipi di squelch che il programma non rappresenta (subtono rovesciato,
//     JR FRQ, PR FRQ, PAGER) restano nella radio se al canale non si danno toni;
//   - un canale nuovo parte da una posizione azzerata con «PR FRQ» a 1600 Hz e
//     il nome mostrato; in un canale che c'era già passo, nome mostrato e le
//     altre voci proprie della radio non si toccano;
//   - nome: 16 caratteri in memoria, 6 mostrati; si riscrive solo se cambia;
//   - banchi: 100 posizioni per banco, lette tutte; togliendo un canale la sua
//     posizione si libera e la partenza del banco viene rimessa su una
//     posizione occupata (nei due VFO); prima della scrittura nella radio si
//     sistemano le partenze e il banco corrente, come fa CHIRP.
type ysf70Fam struct{ ysfFam }

func (ysf70Fam) toneOK(t, r genTone) bool { return ft60Tmode(t, r) >= 0 }

func (f ysf70Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	// DCS / subtono: CHIRP (senza un subtono di ricezione separato) lascia nel
	// canale il subtono che c'era; qui si scrive quello chiesto (prova propria)
	return !f.toneOK(t, r) || ft60Tmode(t, r) == 7
}

const (
	ft70Analog, ft70AMS, ft70DN, ft70VW        = 0, 1, 2, 3 // digmode
	ft70CurDN, ft70CurVW, ft70CurFM, ft70CurAM = 0, 1, 2, 3 // ams_mode
	ft70NoPriority                             = 0xFFFF
)

// ft70Current: il modo in uso nel canale (come _get_mode di CHIRP)
func ft70Current(img []byte, r *bwEl) int64 {
	analog := int64(ft70CurFM)
	if r.F("mode").Int(img) == 1 {
		analog = ft70CurAM
	}
	switch r.F("digmode").Int(img) {
	case ft70AMS:
		if cur := r.F("ams_mode").Int(img); cur < ft70CurFM {
			return cur
		}
	case ft70DN:
		return ft70CurDN
	case ft70VW:
		return ft70CurVW
	}
	return analog
}

func (f ysf70Fam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.ysfFam.Get(m, img, i)
	if c == nil {
		return nil
	}
	r := f.rec(m, i)
	cur := ft70Current(img, r)
	c.Dig = cur == ft70CurDN || cur == ft70CurVW
	c.Narrow = cur == ft70CurFM && r.F("deviation").Bool(img)
	if c.Dig {
		c.TxTone, c.RxTone = "", ""
		return c
	}
	tone, dcs := "88.5", "D023N"
	if k := int(r.F("tone").Int(img)); k < len(chirpTones) {
		tone = fmtTone(chirpTones[k])
	}
	if k := int(r.F("dcs").Int(img)); k < len(dtcsCodes) {
		dcs = fmt.Sprintf("D%03dN", dtcsCodes[k])
	}
	switch r.F("tone_mode").Int(img) {
	case 9:
		c.TxTone, c.RxTone = dcs, ""
	case 10:
		c.TxTone, c.RxTone = tone, dcs
	case 11:
		c.TxTone, c.RxTone = dcs, tone
	}
	return c
}

// ft70IsMemory: la posizione di un banco contiene un canale di memoria (i bit
// 11-14 dicono il tipo: gli altri tipi sono dei banchi preimpostati della radio)
func ft70IsMemory(v int64) bool { return v != 0xFFFF && v&0x7800 == 0 }

// ft70BankOffsets: la partenza del banco b (nei due VFO) deve stare su una
// posizione occupata; il VFO B si tocca solo se aveva già una partenza
func (f ysf70Fam) ft70BankOffsets(m *genModel, img []byte, b int) {
	e := f.mem(m)
	slots := e.F("bank_members").I(b).F("channel").Elems
	fix := func(el *bwEl) int64 {
		off := el.Int(img)
		if off != 0xFFFF && int(off/2) < len(slots) && slots[off/2].Int(img) != 0xFFFF {
			return off
		}
		for k, s := range slots {
			if s.Int(img) != 0xFFFF {
				return int64(k * 2)
			}
		}
		return 0xFFFF
	}
	a := e.F("bank_used").I(b).F("in_use")
	a.SetInt(img, fix(a))
	if vb := e.F("bank_used_b").I(b).F("in_use"); vb.Int(img) != 0xFFFF {
		vb.SetInt(img, fix(vb))
	}
}

// ft70Debank: toglie il canale i (da zero) da tutti i banchi
func (f ysf70Fam) ft70Debank(m *genModel, img []byte, i int) {
	e := f.mem(m)
	for b := 0; b < 24; b++ {
		found := false
		for _, s := range e.F("bank_members").I(b).F("channel").Elems {
			if v := s.Int(img); ft70IsMemory(v) && int(v) == i {
				s.SetInt(img, 0xFFFF)
				found = true
			}
		}
		if found {
			f.ft70BankOffsets(m, img, b)
		}
	}
}

// ft70FixBanks: prima della scrittura nella radio (come sync_out di CHIRP):
// partenze dei banchi su posizioni occupate e, se il VFO A non ha un banco
// corrente con dei canali, il primo banco che ne ha
func (f ysf70Fam) ft70FixBanks(m *genModel, img []byte) {
	e := f.mem(m)
	for b := 0; b < 24; b++ {
		f.ft70BankOffsets(m, img, b)
	}
	offs := make([]int64, 24)
	for b := range offs {
		offs[b] = e.F("bank_used").I(b).F("in_use").Int(img)
	}
	if cur := e.F("vfo_a_bank").F("bank").Int(img); cur < 24 && offs[cur] != 0xFFFF {
		return
	}
	for b, off := range offs {
		if off != 0xFFFF {
			for _, name := range []string{"vfo_a_bank", "vfo_a_bank_spare"} {
				e.F(name).F("bank").SetInt(img, int64(b))
				e.F(name).F("offset").SetInt(img, off)
			}
			return
		}
	}
}

func (f ysf70Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	out := append([]byte{}, img...)
	f.ft70FixBanks(m, out)
	return "", yaesuUpload(ctx, m, port, f.opt(m).clone, out, prog)
}

func (f ysf70Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	fl, r := f.flag(m, i), f.rec(m, i)
	valid, used := fl.F("valid").Bool(img), fl.F("used").Bool(img)
	if c == nil {
		f.ft70Debank(m, img, i)
		e := f.mem(m)
		if e.F("priority").Int(img) == int64(i) {
			e.F("priority").SetInt(img, ft70NoPriority)
			e.F("priority_spare").SetInt(img, ft70NoPriority)
		}
		fl.F("used").SetBool(img, false)
		fl.F("valid").SetBool(img, false)
		return nil
	}
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tmode := ft60Tmode(t, rt)
	if tmode < 0 {
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	switch tmode {
	case 4:
		tmode = 3
	case 5, 6, 7:
		tmode += 4 // 9 DCS in trasmissione, 10 subtono / DCS, 11 DCS / subtono
	}
	fk, ok := yaesuKHz(c.Rx)
	if !ok {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// was: il canale c'era (CHIRP parte dai suoi valori); altrimenti dai valori
	// di un canale nuovo: subtono 88,5 Hz, DCS 023, scostamento 600 kHz, passo 5 kHz
	was := valid && used
	kept, tone, dcs := int64(600000), int64(8), int64(0)
	oldRx, oldMode, oldDig, oldCur, oldTmode := int64(0), int64(0), int64(ft70Analog), int64(ft70CurFM), int64(0)
	if was {
		_, kept = f.duplex(img, r)
		tone, dcs = r.F("tone").Int(img), r.F("dcs").Int(img)
		oldRx, oldMode = yaesuRound(r.F("freq").Int(img)*1000), r.F("mode").Int(img)
		oldDig, oldCur, oldTmode = r.F("digmode").Int(img), ft70Current(img, r), r.F("tone_mode").Int(img)
	}
	find := func(list []int, v int) (int64, error) {
		for k, x := range list {
			if x == v {
				return int64(k), nil
			}
		}
		return 0, fmt.Errorf("tono non disponibile su questa radio")
	}
	if t.Mode == "Tone" {
		if tone, err = find(chirpTones, t.Hz10); err != nil {
			return err
		}
	}
	if t.Mode == "DTCS" {
		if dcs, err = find(dtcsCodes, t.Code); err != nil {
			return err
		}
	}
	// toni incrociati: un solo subtono e un solo codice per canale
	if rt.Mode == "Tone" && t.Mode == "DTCS" {
		if tone, err = find(chirpTones, rt.Hz10); err != nil {
			return err
		}
	}
	if rt.Mode == "DTCS" && t.Mode == "Tone" {
		if dcs, err = find(dtcsCodes, rt.Code); err != nil {
			return err
		}
	}
	// un tipo di squelch che il programma non rappresenta resta com'è se al
	// canale non si danno toni (4 subtono rovesciato; 5-8 JR FRQ, PR FRQ, PAGER)
	if tmode == 0 && was && !c.Dig && oldTmode >= 4 && oldTmode <= 8 {
		tmode = oldTmode
	}
	dup, offs := int64(0), kept/1000
	d := c.Tx - c.Rx
	ad := d
	if ad < 0 {
		ad = -ad
	}
	switch {
	case d == 0:
	case ad > 70000000 || ad%1000 != 0:
		tk, ok := yaesuKHz(c.Tx)
		if !ok {
			return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
		}
		dup, offs = 3, tk
	case d > 0:
		dup, offs = 2, ad/1000
	default:
		dup, offs = 1, ad/1000
	}
	// AM: resta se la frequenza non cambia, altrimenti segue la frequenza (banda aerea)
	am := icx90Mode(c.Rx) == 2
	if was && oldRx == c.Rx {
		am = oldMode == 1
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !valid {
		r.Fill(img, 0)
		r.F("unknown1").SetInt(img, 5)
		r.F("pr_freq").SetInt(img, 13) // 1600 Hz, come in un canale nuovo della radio
	}
	fl.F("used").SetBool(img, true)
	fl.F("valid").SetBool(img, true)
	fl.F("nosubvfo").SetBool(img, c.Rx < 30000000 || c.Rx > 88000000 && c.Rx < 108000000 || c.Rx > 580000000)
	r.F("freq").SetInt(img, fk)
	r.F("offset").SetInt(img, offs)
	r.F("tone").SetInt(img, tone)
	r.F("tone_mode").SetInt(img, tmode)
	r.F("duplex").SetInt(img, dup)
	// modo (come _set_mode di CHIRP): AMS e VW del canale restano
	ams, vw := was && oldDig == ft70AMS, was && oldCur == ft70CurVW
	cur, dig := int64(ft70CurFM), int64(ft70Analog)
	if c.Dig {
		cur, dig = ft70CurDN, ft70DN
		if vw {
			cur, dig = ft70CurVW, ft70VW
		}
		r.F("deviation").SetBool(img, false)
	} else {
		if am {
			cur = ft70CurAM
		}
		r.F("deviation").SetBool(img, c.Narrow && !am)
		r.F("mode").SetInt(img, map[bool]int64{false: 0, true: 1}[am])
	}
	if ams {
		r.F("digmode").SetInt(img, ft70AMS)
		r.F("ams_mode").SetInt(img, cur)
	} else {
		r.F("digmode").SetInt(img, dig)
		if dig != ft70Analog {
			r.F("ams_mode").SetInt(img, cur)
		}
	}
	r.F("dcs").SetInt(img, dcs)
	// passo: quello del canale; in un canale nuovo 5 kHz (se la posizione ne
	// aveva un altro, la radio lo considera scelto a mano)
	if !was && r.F("tune_step").Int(img) != 0 {
		r.F("tune_step").SetInt(img, 0)
		r.F("step_manual").SetInt(img, 1)
	}
	r.F("power").SetInt(img, 3-int64(m.powerIndex(c.Power)))
	// nome: si riscrive solo se cambia (16 caratteri in memoria, 6 mostrati)
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	lab := r.F("label")
	cur6 := strings.TrimRight(strings.TrimRight(string(lab.Raw(img)), "\xFF"), " ")
	if cur6 != name {
		enc := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		copy(enc, name)
		lab.SetRaw(img, enc)
		r.F("label_tail").Fill(img, 0xFF)
		r.F("charsetbits").Fill(img, 0)
	}
	wasSkip, wasP := was && fl.F("skip").Bool(img), was && fl.F("pskip").Bool(img)
	switch {
	case c.Scan:
		fl.F("skip").SetBool(img, false)
		fl.F("pskip").SetBool(img, false)
	case wasP && !wasSkip:
		// il salto «P» resta
	default:
		fl.F("skip").SetBool(img, true)
		fl.F("pskip").SetBool(img, false)
	}
	if !valid {
		r.F("display_tag").SetInt(img, 1) // canale nuovo: mostra il nome
	}
	return nil // le somme di controllo si aggiornano quando si scrive nella radio (come CHIRP)
}
