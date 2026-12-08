// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// kguv920pa.py (4.56).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.56 (punto 5): veicolare Wouxun KG-UV920P-A, con il driver di CHIRP.
// Pacchetti come la famiglia KG-UV8D (drv_kguv8.go) con il primo byte 7E,
// senza cifratura e con la somma tagliata a 4 bit; la radio risponde al
// saluto «KG-UV920Rr». Memoria di 0x6640 byte, letta e scritta tutta a
// blocchi di 64: 999 canali da 16 byte a 0x0800 (frequenze in cifre decimali,
// unità da 10 Hz; primo byte FF = vuoto), nomi di 8 byte a 0x4700 scritti con
// la tabella dei caratteri della radio (kg920Chars). Toni come nel KG-UV980P.

import (
	"context"
	"fmt"
	"strings"
)

type kg920Fam struct{}

const kg920Format = `
    #seekto 0x0040;
    struct {
        u8      left[8];
        u8      right[8];
    } ponmsg;

    // Limit changes here don't persist, so may be incorrect. Currently unused
    // in driver.
    #seekto 0x0070;
    struct {
        u16    uhf_rx_start;    // 0x0070
        u16    uhf_rx_stop;     // 0x0072
        u16    vhf_rx_start;    // 0x0074
        u16    vhf_rx_stop;     // 0x0076

        u16    uhf_tx_start;    // 0x0078
        u16    uhf_tx_stop;     // 0x007A
        u16    vhf_tx_start;    // 0x007C
        u16    vhf_tx_stop;     // 0x007E
    } limits;

    #seekto 0x0068;
    struct {
        u8     unknown1[8];     // 0x0068
        u8     x0070[368];
        u8     x01E0[8];
        u8     x01E8[8];
        u8     model[8];        // 0x01F0
        u8     date[8];
        u8     oem1[8];
        u8     oem2[8];
        u8     unknown2[8];
        u8     unknown3[8];
    } oem_info;

    #seekto 0x0250;
    struct {
        u32     rxfreq;
        u32     txoffset;
        u16     txtone;
        u16     rxtone;
        u8      unknown1_7downto5:3,
                mute_mode:2,
                unknown1_3downto0:3;
        u8      named:1,
                scan_add:1,
                power:2,
                unknown2_32:2,
                isnarrow:2;
        u8      unknown3_7downto2:6,
                duplex:2;
        u8      unknown4:3,
                compander:1,
                scrambler:4;
    } vfoa;

    #seekto 0x0260;
    struct {
        u32     rxfreq;
        u32     txoffset;
        u16     txtone;
        u16     rxtone;
        u8      unknown1_7downto5:3,
                mute_mode:2,
                unknown1_3downto0:3;
        u8      named:1,
                scan_add:1,
                power:2,
                unknown2_3downto2:2,
                isnarrow:2;
        u8      unknown3_7downto2:6,
                duplex:2;
        u8      unknown4:3,
                compander:1,
                scrambler:4;
    } vfob;

    #seekto 0x0270;
    struct {
        u8      rc_power;       // 0x0270
        u8      voice;          // 0x0271
        u8      tot;            // 0x0272
        u8      toa;            // 0x0273
        u8      roger;          // 0x0274
        u8      sc_rev;         // 0x0275
        u8      dtmf_st;        // 0x0276
        u8      ptt_id;         // 0x0277
        u8      ring;           // 0x0278
        u8      ani_sw;         // 0x0279
        u8      x027A;
        u8      alert;          // 0x027B
        u8      bcl_a;          // 0x027C
        u8      pri_ch_sw;      // 0x027D
        u8      scan_group;     // 0x027E
        u8      ptt_id_delay;   // 0x027F

        u8      x0280;
        u8      x0281;
        u8      beep;           // 0x0282
        u8      x0283;
        u8      x0284;
        u8      tx_led;         // 0x0285
        u8      wt_led;         // 0x0286
        u8      rx_led;         // 0x0287
        u8      active_display; // 0x0288
        u8      workmode_a;     // 0x0289
        u8      workmode_b;     // 0x028A
        u8      squelch_a;      // 0x028B
        u8      squelch_b;      // 0x028C
        u8      step_a;         // 0x028D
        u8      step_b;         // 0x028E
        u8      single_display; // 0x028F

        u8      x0290;
        u16     work_cha;       // 0x0291
        u8      x0293;
        u16     work_chb;       // 0x0294
        u8      dtmf_time;      // 0x0296
        u8      x0297;
        u8      dtmf_interval;  // 0x0298
        u8      x0299;
        u16     pri_ch;         // 0x029A
        u8      x029C;
        u8      x029D;
        u8      speaker;        // 0x029E
        u8      x029F;

        u8      rpt_spk;        // 0x02A0
        u8      rpt_ptt;        // 0x02A1
        u8      autolock;       // 0x02A2
        u8      apo_time;       // 0x02A3
        u8      low_v;          // 0x02A4
        u8      fan_mode;       // 0x02A5
        u8      x02A6;
        u8      rc_sw;          // 0x02A7
        u8      x02A8;
        u8      roger_time;     // 0x02A9
        u8      roger_int;      // 0x02AA
        u8      bcl_b;          // 0x02AB
        u8      m_power_set;    // 0x02AC
        u8      x02AD;
        u8      ans;            // 0x02AE
        u8      x02AF;

        u8      ani[3];         // 0x02B0
        u8      x02B3;
        u8      ani_mcc[3];     // 0x02B4
        u8      x02B7;
        u8      ani_scc[3];     // 0x02B8
        u8      x02BB;
        u8      ani_ctrl[3];    // 0x02BC
        u8      x02BF;

        u8      roger_begin[4]; // 0x02C0
        u8      roger_end[4];   // 0x02C4
        u8      x02C8[8];

        u16     grp1_lower;     // 0x02D0
        u16     grp1_upper;
        u16     grp2_lower;     // 0x02D4
        u16     grp2_upper;
        u16     grp3_lower;     // 0x02D8
        u16     grp3_upper;
        u16     grp4_lower;     // 0x02DC
        u16     grp4_upper;

        u8      x02E0[16];
        u8      x02F0[16];
        u8      x0300[16];

        u8      x0310[7];
        u8      rpt_tone;       // 0x0317
        u8      x0318[8];

        u8      x0320[16];
        u8      x0330[16];
        u8      x0340[16];
        u8      x0350[16];
        u8      x0360[16];
        u8      x0370[16];
        u8      x0380[16];
        u8      x0390[16];
        u8      x03A0[16];
        u8      x03B0[16];

        u8      rpt_mode;       // 0x03C0
        u8      x03C1;
        u8      x03C2;
        u8      x03C3;
        u8      x03C4;
        u8      x03C5;
        u8      scan_det;       // 0x0x3C6
    } settings;

    #seekto 0x0400;
    struct {
        u16     freq;
    } fm_preset[20];

    #seekto 0x0800;
    struct {
        u32     rxfreq;
        u32     txfreq;
        u16     txtone;
        u16     rxtone;
        u8      unknown1_7downto5:3,
                mute_mode:2,
                unknown1_3downto0:3;
        u8      named:1,
                scan_add:1,
                power:2,
                unknown2_32:2,
                isnarrow:2;
        u8      unknown3_7downto2:6,
                shift_dir:2;
        u8      unknown4:3,
                compander:1,
                scrambler:4;
    } memory[999];

    #seekto 0x4700;
    struct {
        u8      name[8];
    } names[999];
    `

const (
	kg920Size = 0x6640
	// tabella dei caratteri dei nomi: il byte è la posizione
	kg920Chars = "0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~N !\"#$%&'()*+,-./"
)

var (
	kg920Mem = bwMust(kg920Format)
	// la risposta al saluto è scritta con la tabella dei caratteri della radio
	kg920Opt = &wx8Opt{start: 0x7E, model: kg920Enc("KG-UV920Rr"), csMask: 0x0F}
)

// kg920Enc: testo scritto con la tabella dei caratteri della radio
func kg920Enc(t string) string {
	out := make([]byte, len(t))
	for k := range out {
		out[k] = byte(strings.IndexByte(kg920Chars, t[k]))
	}
	return string(out)
}

func init() {
	genRegister(&genModel{ID: "wx-kguv920pa", Vendor: "Wouxun", Model: "KG-UV920P-A", RClass: "KGUV920PARadio", Name: "Wouxun KG-UV920P-A",
		Slots: 999, First: 1, NameMax: 8, Charset: kg920Chars,
		Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
		Bands:  []band{{136000000, 175000000}, {420000000, 520000000}},
		Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 19200, Fam: kg920Fam{},
		Notes: icmobSlots(999, 1, 999, 8) + "Collega il cavo di programmazione e accendi la radio. " + chirpExpNote})
}

func (kg920Fam) layout(m *genModel) *bwEl { return kg920Mem }

func (kg920Fam) recs(i int) (mem, name *bwEl) {
	return kg920Mem.F("memory").I(i), kg920Mem.F("names").I(i)
}

func (f kg920Fam) Rec(m *genModel, img []byte, i int) []byte {
	r, n := f.recs(i)
	return append(append([]byte{}, r.Raw(img)...), n.Raw(img)...)
}

func (f kg920Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	r, n := f.recs(i)
	if len(raw) == 16+8 {
		r.SetRaw(img, raw[:16])
		n.SetRaw(img, raw[16:])
	}
}

// Match: l'immagine non porta una sigla; si riconosce dalla lunghezza
func (kg920Fam) Match(m *genModel, img []byte) bool { return len(img) == kg920Size }

// noIdent: veicolare (la scheda si sceglie a mano)
func (kg920Fam) noIdent() {}

func (kg920Fam) toneOK(t, r genTone) bool { return kg980Fam{}.toneOK(t, r) }
func (kg920Fam) fitBySet()                {}

func (f kg920Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, n := f.recs(i)
	if r.Raw(img)[0] == 0xFF {
		return nil
	}
	c := &Chan{Rx: kg980Freq(r.F("rxfreq").Int(img))}
	c.Tx = c.Rx
	if tx := r.F("txfreq").Int(img); tx == 0xFFFFFFFF {
		c.TxOff = true
	} else {
		c.Tx = kg980Freq(tx)
	}
	if r.F("named").Bool(img) {
		var nm []byte
		for _, b := range n.F("name").Raw(img) {
			if int(b) < len(kg920Chars) {
				nm = append(nm, kg920Chars[b])
			}
		}
		c.Name = strings.TrimRight(string(nm), " ")
	}
	c.TxTone = kg980ToneDec(r.F("txtone").Int(img))
	c.RxTone = kg980ToneDec(r.F("rxtone").Int(img))
	c.Scan = r.F("scan_add").Bool(img)
	switch r.F("power").Int(img) {
	case 0:
		c.Power = m.powerSem(0)
	case 1:
		c.Power = m.powerSem(1)
	default:
		c.Power = m.powerSem(2)
	}
	c.Narrow = r.F("isnarrow").Int(img) != 0
	return c
}

func (f kg920Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n := f.recs(i)
	if c == nil {
		r.Fill(img, 0xFF)
		n.Fill(img, byte(strings.IndexByte(kg920Chars, ' ')))
		return nil
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if !f.toneOK(tt, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.Rx%10 != 0 || c.Rx <= 0 || c.Rx >= 1000000000 || c.Tx%10 != 0 || c.Tx <= 0 || c.Tx >= 1000000000 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// da qui in poi nessun errore. Come CHIRP: il canale riparte da zero e
	// tiene, se c'era già, scrambler, compander e modo del silenziamento
	scr, comp, mute := int64(0), int64(0), int64(1)
	if r.Raw(img)[0] != 0xFF {
		if scr = r.F("scrambler").Int(img); scr > 8 {
			scr = 0
		}
		comp, mute = r.F("compander").Int(img), r.F("mute_mode").Int(img)
	}
	r.Fill(img, 0)
	r.F("unknown2_32").SetInt(img, 2)
	r.F("rxfreq").SetInt(img, kg980FreqEnc(c.Rx))
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, kg980FreqEnc(c.Tx))
	}
	r.F("scan_add").SetBool(img, c.Scan)
	if c.Narrow {
		r.F("isnarrow").SetInt(img, 3)
	}
	r.F("txtone").SetInt(img, kg980ToneEnc(tt))
	r.F("rxtone").SetInt(img, kg980ToneEnc(rt))
	r.F("power").SetInt(img, []int64{0, 1, 3}[m.powerIndex(c.Power)])
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	if len(name) > 8 {
		name = name[:8]
	}
	if name != "" {
		r.F("named").SetInt(img, 1)
		raw := n.F("name").Raw(img)
		for k := range raw {
			ch := byte(' ')
			if k < len(name) {
				ch = name[k]
			}
			raw[k] = byte(strings.IndexByte(kg920Chars, ch))
		}
	}
	r.F("scrambler").SetInt(img, scr)
	r.F("compander").SetInt(img, comp)
	r.F("mute_mode").SetInt(img, mute)
	return nil
}

func (f kg920Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, kg920Size, "Collegamento con la radio…")
	if err := s.wx8IdentO(kg920Opt); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	img := make([]byte, 0, kg920Size)
	for a := 0; a < kg920Size; a += 64 {
		if err := s.wx8Write(kg920Opt, wx8CmdRd, []byte{byte(a >> 8), byte(a), 64}); err != nil {
			return nil, "", err
		}
		resp, ok, err := s.wx8Read(kg920Opt)
		if err != nil {
			return nil, "", err
		}
		if !ok || len(resp) != 2+64 {
			return nil, "", rErr("errore di trasmissione leggendo il blocco 0x%04X", a)
		}
		img = append(img, resp[2:]...)
		prog(len(img), kg920Size, "Lettura…")
	}
	_ = s.wx8Write(kg920Opt, wx8CmdEnd, nil)
	prog(kg920Size, kg920Size, "Lettura completata")
	return img, "", nil
}

func (f kg920Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, kg920Size, "Collegamento con la radio…")
	if err := s.wx8IdentO(kg920Opt); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a < kg920Size; a += 64 {
		if err := s.wx8Write(kg920Opt, wx8CmdWr, append([]byte{byte(a >> 8), byte(a)}, img[a:a+64]...)); err != nil {
			return "", err
		}
		resp, ok, err := s.wx8Read(kg920Opt)
		if err != nil {
			return "", err
		}
		if !ok || len(resp) < 2 || int(resp[0])<<8|int(resp[1]) != a {
			return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
		prog(a+64, kg920Size, "Scrittura…")
	}
	_ = s.wx8Write(kg920Opt, wx8CmdEnd, nil)
	prog(kg920Size, kg920Size, "Scrittura completata")
	return "", nil
}
