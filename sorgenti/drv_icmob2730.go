// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.54 (punto 5): Icom IC-2730A e IC-2730E, veicolari bibanda, con il driver
// ic2730.py di CHIRP. 1000 canali (0-999) con nomi di 6 caratteri; la radio non
// ha la potenza per canale. Copia veloce a blocchi «grezzi» con il bit più
// alto rovesciato (come ID-4100 e ID-5100). La IC-2730E comincia a 19200 baud e
// risponde alla richiesta del modello solo se la richiesta porta il suo
// identificativo.
//
// Differenze volute rispetto a CHIRP:
//   - una frequenza che non è multipla di 5 o di 6,25 kHz (o di 8,33 kHz in
//     banda aerea) viene rifiutata, CHIRP la tronca;
//   - il passo di 8,33 kHz si legge come 25/3 kHz esatti, CHIRP moltiplica per 8333;
//   - i modi dei toni che il programma non mostra (cicalino tascabile, squelch
//     rovesciati) restano quando il canale non ha toni;
//   - il salto «P» resta quando il canale modificato resta fuori dalla scansione.

import (
	"context"
	"fmt"
	"strings"
)

type ic2730Fam struct{ icmobBase }

const ic2730Format = `
struct {
  u24  freq_flags:6,
       freq:18;
  u16  offset;
  u8   tune_step:4,
       unknown5:2,
       mode:2;
  u8   unknown6:2,
       rtone:6;
  u8   unknown7:2,
       ctone:6;
  u8   unknown8;
  u8   dtcs;
  u8   tmode:4,
       duplex:2,
       dtcs_polarity:2;
  char name[6];
} memory[1002];

#seekto 0x42c0;
u8 used_flags[125];

#seekto 0x433e;
u8 skip_flags[125];
u8 pskip_flags[125];

#seekto 0x4440;
struct {
u8 bank;
u8 index;
} bank_info[1000];
`

func init() {
	mk := func(id, model, rclass, end string, baud int, qmodel bool, more string) *genModel {
		return &genModel{ID: id, Vendor: "Icom", Model: model, RClass: rclass, Name: "Icom " + model,
			Slots: 1000, First: 0, NameMax: 6, Charset: charsetASCII, Powers: []genPower{{"Unica", 50, 0}},
			Bands: []band{{118000000, 174000000}, {375000000, 550000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: baud,
			Fam: ic2730Fam{},
			Opt: &icomOpt{model: [4]byte{0x35, 0x98, 0x00, 0x01}, end: end, size: 21312, fast: true, raw: true, flip: true, qmodel: qmodel,
				ranges: [][3]int{{0x0000, 0x5300, 64}, {0x5300, 0x5310, 16}, {0x5310, 0x5340, 48}}},
			// (presa «SP2»; alla fine il cavo va staccato, altrimenti manca l'audio di destra)
			Notes: icmobSlots(1000, 0, 999, 6) + more + icomNoPower + icmobNote}
	}
	genRegister(
		mk("ic-2730a", "IC-2730A", "IC2730Radio", "Icom Inc.4E", 9600, false, ""),
		mk("ic-2730e", "IC-2730E", "IC2730ERadio", "Icom Inc.4D", 19200, true, ""),
	)
}

func (ic2730Fam) mem() *bwEl                 { return bwMust(ic2730Format) }
func (f ic2730Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2730Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

// Match: le due varianti hanno la stessa memoria; un file senza l'indicazione
// del modello si apre come IC-2730A (come CHIRP)
func (ic2730Fam) Match(m *genModel, img []byte) bool {
	return len(img) == m.Opt.(*icomOpt).size && m.ID == "ic-2730a"
}

func (f ic2730Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != f.icom(m).size {
		return "", fmt.Errorf("l'immagine non è di una %s", m.Model)
	}
	return "", icomUpload(ctx, port, m.Baud, f.icom(m), img, prog)
}

func (f ic2730Fam) Rec(m *genModel, img []byte, i int) []byte {
	e := f.mem()
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(icomBit(e.F("skip_flags"), img, i))|icomB(icomBit(e.F("pskip_flags"), img, i))<<1)
}

func (f ic2730Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		e := f.mem()
		f.rec(i).SetRaw(img, raw[:n])
		icomSetBit(e.F("skip_flags"), img, i, raw[n]&1 != 0)
		icomSetBit(e.F("pskip_flags"), img, i, raw[n]&2 != 0)
		icomSetBit(e.F("used_flags"), img, i, false)
	}
}

// ic2730Tmode: modo dei toni → valore nella radio (0 nessuno, 1 subtono,
// 3 subtono e squelch, 5 DCS, 8 DCS solo in trasmissione, 9 subtono → DCS,
// 10 DCS → subtono, 11 due subtoni diversi); -1 se la radio non ha quella
// combinazione
func ic2730Tmode(t, r genTone) int64 {
	if t.Mode == "DTCS" && r.Mode == "" {
		return 8
	}
	return id5100Tmode(t, r)
}

// identLast: in «Identifica» la IC-2730E (19200 baud, richiesta con il suo
// identificativo) si prova dopo tutte le altre radio, così la ricerca delle
// altre resta quella di prima, con gli stessi tempi. La IC-2730A risponde alla
// richiesta comune delle Icom e resta nel loro gruppo
func (ic2730Fam) identLast() {}

func (ic2730Fam) toneOK(t, r genTone) bool { return ic2730Tmode(t, r) >= 0 }
func (ic2730Fam) fitBySet()                {}

func (ic2730Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	d := c.Tx - c.Rx
	return ic2730Tmode(t, r) < 0 || d > 70000000 || d < -70000000
}

// ic2730Hz: valore memorizzato → Hz (div: 5000, 6250 oppure 8333 = 25/3 kHz)
func ic2730Hz(v, div int64) int64 {
	if div == 8333 {
		return (v*25000 + 1) / 3
	}
	return v * div
}

// divisori di frequenza e scostamento dai bit di freq_flags
func ic2730Divs(flags int64) (fd, od int64) {
	fd, od = 5000, 5000
	if flags&0x08 != 0 {
		fd = 6250
	}
	if flags&0x01 != 0 {
		od = 6250
	}
	if flags&0x10 != 0 {
		fd = 8333
	}
	if flags&0x02 != 0 {
		od = 8333
	}
	return
}

func (f ic2730Fam) Get(m *genModel, img []byte, i int) *Chan {
	e := f.mem()
	if icomBit(e.F("used_flags"), img, i) {
		return nil
	}
	r := f.rec(i)
	fd, od := ic2730Divs(r.F("freq_flags").Int(img))
	c := &Chan{Rx: ic2730Hz(r.F("freq").Int(img), fd)}
	if c.Rx <= 0 {
		return nil
	}
	offs := ic2730Hz(r.F("offset").Int(img), od)
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - offs
	case 2:
		c.Tx = c.Rx + offs
	}
	mode := r.F("mode").Int(img)
	c.Narrow = mode == 1 || mode == 3
	tone := func(k int64) string {
		if k >= 0 && int(k) < len(chirpTones) {
			return fmtTone(chirpTones[k])
		}
		return "88.5"
	}
	dcs := func(inv bool) string {
		code, p := 23, "N"
		if k := int(r.F("dtcs").Int(img)); k < len(dtcsCodes) {
			code = dtcsCodes[k]
		}
		if inv {
			p = "I"
		}
		return fmt.Sprintf("D%03d%s", code, p)
	}
	pol := r.F("dtcs_polarity").Int(img)
	rt, ct := tone(r.F("rtone").Int(img)), tone(r.F("ctone").Int(img))
	switch r.F("tmode").Int(img) {
	case 1:
		c.TxTone = rt
	case 3:
		c.TxTone, c.RxTone = ct, ct
	case 5:
		c.TxTone, c.RxTone = dcs(pol&2 != 0), dcs(pol&1 != 0)
	case 8:
		c.TxTone = dcs(pol&2 != 0)
	case 9:
		c.TxTone, c.RxTone = rt, dcs(pol&1 != 0)
	case 10:
		c.TxTone, c.RxTone = dcs(pol&2 != 0), ct
	case 11:
		c.TxTone, c.RxTone = rt, ct
	}
	c.Power = m.powerSem(0)
	c.Scan = !icomBit(e.F("skip_flags"), img, i) && !icomBit(e.F("pskip_flags"), img, i)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	return c
}

func (f ic2730Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	e, r := f.mem(), f.rec(i)
	if c == nil {
		// come CHIRP: posizione riempita di FF e tolta dal banco
		icomSetBit(e.F("used_flags"), img, i, true)
		icomSetBit(e.F("skip_flags"), img, i, false)
		icomSetBit(e.F("pskip_flags"), img, i, false)
		r.Fill(img, 0xFF)
		e.F("bank_info").I(i).F("bank").SetInt(img, 0x1F)
		return nil
	}
	old := f.Get(m, img, i)
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rx, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tmode := ic2730Tmode(t, rx)
	if tmode < 0 {
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	// canale nuovo: valori di CHIRP (subtoni 88,5 Hz, DCS 023, passo 5 kHz, scostamento 600 kHz)
	rtone, ctone, dtcs, pol := int64(8), int64(8), int64(0), int64(0)
	kept, step, oldMode, pskip := int64(600000), int64(0), int64(0), false
	if old != nil {
		if k := r.F("rtone").Int(img); int(k) < len(chirpTones) {
			rtone = k
		}
		if k := r.F("ctone").Int(img); int(k) < len(chirpTones) {
			ctone = k
		}
		if k := r.F("dtcs").Int(img); int(k) < len(dtcsCodes) {
			dtcs = k
		}
		_, od := ic2730Divs(r.F("freq_flags").Int(img))
		kept = ic2730Hz(r.F("offset").Int(img), od)
		if step = r.F("tune_step").Int(img); step > 8 {
			step = 0
		}
		oldMode = r.F("mode").Int(img)
		pskip = icomBit(e.F("pskip_flags"), img, i) && !c.Scan
		if om := r.F("tmode").Int(img); tmode == 0 && (om == 2 || om == 4 || om == 6 || om == 7) {
			tmode = om
		}
	}
	idx := func(g genTone) (int64, error) {
		k := int64(-1)
		if g.Mode == "Tone" {
			k = icomIndex(chirpTones, g.Hz10)
		} else {
			k = icomIndex(dtcsCodes, g.Code)
		}
		if k < 0 {
			return 0, fmt.Errorf("tono non disponibile su questa radio")
		}
		return k, nil
	}
	if t.Mode == "Tone" {
		if rtone, err = idx(t); err != nil {
			return err
		}
		if tmode == 3 {
			ctone = rtone
		}
	}
	if rx.Mode == "Tone" {
		if ctone, err = idx(rx); err != nil {
			return err
		}
	}
	for _, g := range []genTone{rx, t} {
		if g.Mode == "DTCS" {
			if dtcs, err = idx(g); err != nil {
				return err
			}
		}
	}
	if t.Mode == "DTCS" && t.Inv {
		pol |= 2
	}
	if rx.Mode == "DTCS" && rx.Inv {
		pol |= 1
	}
	// frequenza: come CHIRP prima 6,25 kHz (se non è multipla di 5), poi 5 kHz;
	// 8,33 kHz solo in banda aerea
	flags, fv := int64(0), int64(0)
	k833 := (c.Rx*3 + 12500) / 25000
	switch {
	case c.Rx%5000 == 0:
		fv = c.Rx / 5000
	case c.Rx%6250 == 0:
		flags, fv = 0x08, c.Rx/6250
	case icmobAir(c.Rx) && ic2730Hz(k833, 8333) == c.Rx:
		flags, fv = 0x10, k833
	default:
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	if fv > 0x3FFFF {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 1, 2)
	ov := int64(0)
	switch {
	case offs%5000 != 0 && offs%6250 == 0:
		flags, ov = flags|0x01, offs/6250
	case offs == 0:
		flags |= 0x02 // come CHIRP: lo scostamento nullo prende l'indicatore di 8,33 kHz
	case offs%5000 == 0:
		ov = offs / 5000
	case dup == 0:
		// scostamento conservato che il programma non sa riscrivere: si azzera
		flags |= 0x02
	default:
		return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", offs, 5000)
	}
	if ov > 0xFFFF {
		return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", offs, 5000)
	}
	mode := int64(0)
	if icmobAir(c.Rx) || (old != nil && oldMode >= 2 && old.Rx == c.Rx) {
		mode = 2
	}
	if c.Narrow {
		mode++
	}
	if old == nil {
		r.Fill(img, 0)
	}
	icomSetBit(e.F("used_flags"), img, i, false)
	icomSetBit(e.F("skip_flags"), img, i, !c.Scan && !pskip)
	icomSetBit(e.F("pskip_flags"), img, i, pskip)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	r.F("freq").SetInt(img, fv)
	r.F("offset").SetInt(img, ov)
	r.F("freq_flags").SetInt(img, flags)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("tmode").SetInt(img, tmode)
	r.F("duplex").SetInt(img, dup)
	r.F("mode").SetInt(img, mode)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("tune_step").SetInt(img, step)
	return nil
}
