// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// th9800.py (4.64).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.64 (punto 5): veicolare bibanda Retevis MA1, con il driver di CHIRP
// (classe RetevisMA1Radio di th9800.py). Stesso collegamento della TYT TH-9800
// (drv_th7800.go) e stesse tabelle dei bit «canale presente», «scansione» e
// «priorità», ma 999 canali e un canale diverso: subtono o codice DCS separati
// per la trasmissione e per la ricezione (due cifre BCD più il tipo: 0 nessuno,
// 1 subtono, 2 DCS, 3 DCS invertito), potenza 0 bassa, 1 media, 3 alta.
//
// Come CHIRP, a ogni modifica il canale riparte dai valori di un canale nuovo:
// restano solo passo, blocco su canale occupato, compander, «beat shift»,
// «talk around», scrambler, tipo di segnalazione e PTT-ID.

import (
	"bytes"
	"fmt"
)

type ma1Fam struct{ th78Fam }

const ma1Format = `
    struct mem {
      lbcd rx_freq[4];
      lbcd tx_freq[4];
      lbcd rx_tone[2];
      lbcd tx_tone[2];
      u8 power:2,
         BeatShift:1,
         unknown0a:4,
         scan:1;
      u8 fmdev:2,
         scramb:1,
         compand:1,
         emphasis:1,
         unknown1a:2,
         sqlmode:1;
      u8 rptmod:2,
         reverse:1,
         talkaround:1,
         step:4;
      u8 tx_tmode:2,
         bclo:2,
         rx_tmode:2,
         unknown2a:2;
      lbcd offset[4];
      u8 hsdtype:2,
         unknown5a:1,
         am:1,
         unknown5b:4;
      u8 unknown6a:5,
         pttid_mode:3;
      u8 unknown6[2];
      char name[6];
      u8 empty[2];
    };
#seekto 0x0010;
struct mem memory[999];
#seekto 0xC810;
struct {
  struct mem lower;
  struct mem upper;
} scanlimits[5];
#seekto 0xCB17;
struct {
    u8  unk0xdb07_7:1,
        vox:3,
        unk0xdb07_1:3,
        txanc:1;
    u8  unk0xdb08[8];
    u8  unk0xdb10[16];
    u8  unk0xdc20:5,
        left_sql:3;
    u8  apo;
    u8  unk0xdc22:4,
        backlight:4;
    u8  mdf:1,
        unk0xdc23_5:2,
        dtmf_keylock:1,
        auto_brightness:1,
        repeater_mode:2,
        unk0xdc23_0:1;
    u8  beep:1,
        keylock:1,
        pttlock:2,
        unk0xdc24_32:2,
        hyper_chan:1,
        right_func_key:1;
    u8  tbst_freq:2,
        ani_display:1,
        non_subvoice_tail:1,
        mute_mode:2,
        unk0xdc25_10:2;
    u8  auto_xfer:1,
        auto_contact:1,
        unk0xdc26_54:2,
        auto_am:1,
        unk0xdc26_210:3;
    u8  unk0xdc27_76543:5,
        scan_mode:1,
        scan_resume:2;
    u16 scramb_freq;
    u16 scramb_freq1;
    u8  exit_delay;
    u8  mic_gain;
    u8  unk0xdc2e:5,
        right_sql:3;
    u8  unk0xdc2f:4,
        beep_vol:4;
    u8  tot;
    u8  tot_alert;
    u8  tot_rekey;
    u8  tot_reset;
    u8  unk0xdc34;
    u8  unk0xdc35;
    u8  unk0xdc36;
    u8  unk0xdc37;
    u8  p1;
    u8  p2;
    u8  p3;
    u8  p4;
    u8  pnl_band;
    u8  pnl_ctrl;
    u8  pnl_m;
    u8  unk0xdcef;
    char  screen_text[6];
} settings;
#seekto 0xCB90;
u8  chan_active[128];
u8  scan_enable[128];
u8  priority[128];
#seekto 0xFE10;
struct {
    char sn[8];
    char model[8];
    char code[16];
    u8 empty[8];
    lbcd prog_yr[2];
    lbcd prog_mon;
    lbcd prog_day;
    u8 empty_10f2c[4];
} info;
struct {
  lbcd lorx[4];
  lbcd hirx[4];
  lbcd lotx[4];
  lbcd hitx[4];
} bandlimits[9];

`

var (
	ma1Mem = bwMust(ma1Format)
	// canale nuovo (INIT_MEMORY di CHIRP)
	ma1Init = append(append(append(bytes.Repeat([]byte{0xFF}, 12), 0xC0, 0x08, 0x00, 0x00, 0, 0, 0, 0, 0, 0, 0xFF, 0xFF), 0, 0, 0, 0, 0, 0), 0xFF, 0xFF)
	// potenza: valore nella memoria per bassa, media, alta
	ma1Pow = []int64{0, 1, 3}
	// opzioni del canale che una modifica conserva (quelle che CHIRP mostra fra le «Extra»)
	ma1Keep = []string{"step", "bclo", "compand", "BeatShift", "talkaround", "scramb", "hsdtype", "pttid_mode"}
)

func init() {
	genRegister(&genModel{ID: "rt-ma1", Vendor: "Retevis", Model: "MA1", RClass: "RetevisMA1Radio", Name: "Retevis MA1",
		Slots: 999, First: 1, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 0123456789#*-+",
		Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
		Bands:  []band{{108000000, 180000000}, {400000000, 512000000}},
		Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 38400, Fam: ma1Fam{},
		Opt: &th78Opt{th98: true, ma1: true, hello: "PROGRA", ask: "M", mem: ma1Mem},
		Notes: "999 canali (1-999) con nomi di 6 caratteri. Veicolare: collega il cavo di programmazione e accendi la radio. " +
			"Subtono o codice DCS anche diversi fra trasmissione e ricezione. A ogni modifica di un canale restano passo, compander, scrambler, «talk around» e segnalazioni; le altre opzioni tornano ai valori di un canale nuovo (come in CHIRP). " + chirpExpNote})
}

func (ma1Fam) rec(i int) *bwEl { return ma1Mem.F("memory").I(i) }

// Rec: il canale e i suoi tre bit
func (f ma1Fam) Rec(m *genModel, img []byte, i int) []byte {
	var fl byte
	for k, base := range []int{th78Active, th78Scan, th78Prio} {
		if th78Bit(img, base, i) {
			fl |= 1 << k
		}
	}
	return append(append([]byte{}, f.rec(i).Raw(img)...), fl)
}

func (f ma1Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	for k, base := range []int{th78Active, th78Scan, th78Prio} {
		th78SetBit(img, base, i, raw[32]&(1<<k) != 0)
	}
}

func (ma1Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(ctcssList, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}

func (f ma1Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return !f.toneOK(t, r) || th78Air(c.Rx) // in banda aeronautica qui il canale è in AM
}

// ma1Tone: tono di un verso (decode_tone di CHIRP)
func ma1Tone(val, mode int64) string {
	switch mode {
	case 1:
		return fmtTone(int(val))
	case 2, 3:
		return genTone{Mode: "DTCS", Code: int(val), Inv: mode == 3}.String()
	}
	return ""
}

func (f ma1Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !th78Bit(img, th78Active, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rx_freq").Int(img) * 10, Tx: r.F("tx_freq").Int(img) * 10, Scan: th78Bit(img, th78Scan, i)}
	if c.Tx == 0 {
		c.Tx, c.TxOff = c.Rx, true
	}
	c.TxTone = ma1Tone(r.F("tx_tone").Int(img), r.F("tx_tmode").Int(img))
	c.RxTone = ma1Tone(r.F("rx_tone").Int(img), r.F("rx_tmode").Int(img))
	c.Name = m.cleanName(string(bytes.TrimRight(r.F("name").Raw(img), "\x00 \xFF")))
	c.Narrow = !r.F("am").Bool(img) && r.F("fmdev").Int(img) == 2
	c.Power = 0
	for k, v := range ma1Pow {
		if r.F("power").Int(img) == v {
			c.Power = m.powerSem(k)
		}
	}
	return c
}

func (f ma1Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	was := th78Bit(img, th78Active, i)
	if c == nil {
		th78SetBit(img, th78Active, i, false)
		r.Fill(img, 0xFF)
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
	if !f.toneOK(t, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr%10 != 0 || fr/10 > 99999999 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	keep := map[string]int64{"step": 1} // canale nuovo: passo 5 kHz
	if was {
		for _, k := range ma1Keep {
			keep[k] = r.F(k).Int(img)
		}
	}
	th78SetBit(img, th78Active, i, true)
	r.SetRaw(img, ma1Init)
	r.F("rx_freq").SetInt(img, c.Rx/10)
	switch d := c.Tx - c.Rx; {
	case c.TxOff:
		r.F("tx_freq").SetInt(img, 0)
	case d == 0:
		r.F("tx_freq").SetInt(img, c.Rx/10)
	default:
		if d < 0 {
			d = -d
		}
		r.F("tx_freq").SetInt(img, c.Tx/10)
		r.F("offset").SetInt(img, d/10)
	}
	for _, x := range []struct {
		val, mode string
		g         genTone
	}{{"tx_tone", "tx_tmode", t}, {"rx_tone", "rx_tmode", rt}} {
		switch x.g.Mode {
		case "Tone":
			r.F(x.val).SetInt(img, int64(x.g.Hz10))
			r.F(x.mode).SetInt(img, 1)
		case "DTCS":
			r.F(x.val).SetInt(img, int64(x.g.Code))
			r.F(x.mode).SetInt(img, 2)
			if x.g.Inv {
				r.F(x.mode).SetInt(img, 3)
			}
		}
	}
	name := []byte(m.cleanName(c.Name))
	for len(name) < 6 {
		name = append(name, 0)
	}
	r.F("name").SetRaw(img, name[:6])
	r.F("scan").SetBool(img, !c.Scan)
	th78SetBit(img, th78Prio, i, false)
	th78SetBit(img, th78Scan, i, c.Scan)
	am, dev := int64(0), int64(0)
	switch {
	case th78Air(c.Rx):
		am = 1
	case c.Narrow:
		dev = 2
	}
	r.F("am").SetInt(img, am)
	r.F("fmdev").SetInt(img, dev)
	r.F("power").SetInt(img, ma1Pow[m.powerIndex(c.Power)])
	for k, v := range keep {
		r.F(k).SetInt(img, v)
	}
	return nil
}
