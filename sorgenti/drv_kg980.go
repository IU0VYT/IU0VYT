// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// kguv980p.py (4.56).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.56 (punto 5): veicolari Wouxun KG-UV980P, KG-1000G e KG-1000G Plus, con
// il driver di CHIRP. Stesso collegamento della famiglia KG-UV8D Plus
// (pacchetti cifrati con lo XOR a catena, drv_kguv8.go) con il primo byte DA
// e la somma tagliata a 4 bit; la radio risponde al saluto «KG-UV950R2».
// Memoria di 32 KiB: 999 canali da 16 byte a 0x09F0 (il canale n è nella
// posizione n), nomi di 8 byte a 0x48F8, un byte «valido» per canale a
// 0x6FFF (00 valido, 80 e FF vuoto). Frequenze in cifre decimali (unità da
// 10 Hz), toni «Kenwood» con il codice DCS in decimale. La scrittura invia
// solo le zone conosciute (kg980Map).

import (
	"context"
	"fmt"
	"strings"
)

type kg980Fam struct{}

const kg980Format = `
    #seekto 0x004c;
    struct {
        u24 mode_psw;
        u8  xunk04F;
        u8  display_name[8];
    } oem;

    #seekto 0x0060;
    struct {
        bbcd    limit_144M_ChA_rx_start[2];
        bbcd    limit_144M_ChA_rx_stop[2];
        bbcd    limit_70cm_rx_start[2];
        bbcd    limit_70cm_rx_stop[2];
        bbcd    limit_10m_rx_start[2];
        bbcd    limit_10m_rx_stop[2];
        bbcd    limit_6m_rx_start[2];
        bbcd    limit_6m_rx_stop[2];
        bbcd    limit_350M_rx_start[2];
        bbcd    limit_350M_rx_stop[2];
        bbcd    limit_850M_rx_start[2];
        bbcd    limit_850M_rx_stop[2];
        bbcd    limit_144M_tx_start[2];
        bbcd    limit_144M_tx_stop[2];
        bbcd    limit_70cm_tx_start[2];
        bbcd    limit_70cm_tx_stop[2];
        bbcd    limit_10m_tx_start[2];
        bbcd    limit_10m_tx_stop[2];
        bbcd    limit_6m_tx_start[2];
        bbcd    limit_6m_tx_stop[2];
        bbcd    limit_144M_ChB_rx_start[2];
        bbcd    limit_144M_ChB_rx_stop[2];
    } bandlimits;


    #seekto 0x0740;
    struct {
        u16    FM_radio1;
        u16    FM_radio2;
        u16    FM_radio3;
        u16    FM_radio4;
        u16    FM_radio5;
        u16    FM_radio6;
        u16    FM_radio7;
        u16    FM_radio8;
        u16    FM_radio9;
        u16    FM_radio10;
        u16    FM_radio11;
        u16    FM_radio12;
        u16    FM_radio13;
        u16    FM_radio14;
        u16    FM_radio15;
        u16    FM_radio16;
        u16    FM_radio17;
        u16    FM_radio18;
        u16    FM_radio19;
        u16    FM_radio20;
        u16    FM_radio21;
        u16    FM_radio22;
        u8  x76c_pad[196];
        u32  vfofreq1;     // 0x0830
        u32  vfoofst1;
        u16  txtone1;
        u16  rxtone1;
        u8  xunk83C_1:3,
            mute1:2,
            xunk83C_2:3;
        u8  xunk83d_1:1,
            xunk83d_2:1,
            xunk83d_3:1,
            power1:2,
            am_mode1:1,
            xunk83d_7:1,
            narrow1:1;
        u8  xunk83e:6,
            shft_dir1:2;
        u8  xunk83F:3,
            compander1:1,
            scrambler1:4;
        u32  vfofreq2;
        u32  vfoofst2;
        u16  txtone2;
        u16  rxtone2;
        u8  xunk84C_1:3,
            mute2:2,
            xunk84C_2:3;
        u8  xunk84d_1:1,
            xunk84d_2:1,
            xunk84d_3:1,
            power2:2,
            am_mode2:1,
            xunk84d_7:1,
            narrow2:1;
        u8  xunk84e:6,
            shft_dir2:2;
        u8  xunk84F:3,
            compander2:1,
            scrambler2:4;
        u32  vfofreq3;
        u32  vfoofst3;
        u16  txtone3;
        u16  rxtone3;
        u8  xunk85C_1:3,
            mute3:2,
            xunk85C_2:3;
        u8  xunk85d_1:1,
            xunk85d_2:1,
            xunk85d_3:1,
            power3:2,
            am_mode3:1,
            xunk85d_7:1,
            narrow3:1;
        u8  xunk85e:6,
            shft_dir3:2;
        u8  xunk85F:3,
            compander3:1,
            scrambler3:4;
        u32  vfofreq4;
        u32  vfoofst4;
        u16  txtone4;
        u16  rxtone4;
        u8  xunk86C_1:3,
            mute4:2,
            xunk86C_2:3;
        u8  xunk86d_1:1,
            xunk86d_2:1,
            xunk86d_3:1,
            power4:2,
            am_mode4:1,
            xunk86d_7:1,
            narrow4:1;
        u8  xunk86e:6,
            shft_dir4:2;
        u8  xunk86F:3,
            compander4:1,
            scrambler4:4;
        u32  vfofreq5;
        u32  vfoofst5;
        u16  txtone5;
        u16  rxtone5;
        u8  xunk87C_1:3,
            mute5:2,
            xunk87C_2:3;
        u8  xunk87d_1:1,
            xunk87d_2:1,
            xunk87d_3:1,
            power5:2,
            am_mode5:1,
            xunk87d_7:1,
            narrow5:1;
        u8  xunk87e:6,
            shft_dir5:2;
        u8  xunk87F:3,
            compander5:1,
            scrambler5:4;
        u32  vfofreq6;
        u32  vfoofst6;
        u16  txtone6;
        u16  rxtone6;
        u8  xunk88C_1:3,
            mute6:2,
            xunk88C_2:3;
        u8  xunk88d_1:1,
            xunk88d_2:1,
            xunk88d_3:1,
            power6:2,
            am_mode6:1,
            xunk88d_7:1,
            narrow6:1;
        u8  xunk88e:6,
            shft_dir6:2;
        u8  xunk8F:3,
            compander6:1,
            scrambler6:4;
        u32  vfofreq7;
        u32  vfoofst7;
        u16  txtone7;
        u16  rxtone7;
        u8  xunk89C_1:3,
            mute7:2,
            xunk89C_2:3;
        u8  xunk89d_1:1,
            xunk89d_2:1,
            xunk89d_3:1,
            power7:2,
            am_mode7:1,
            xunk89d_7:1,
            narrow7:1;
        u8  xunk89e:6,
            shft_dir7:2;
        u8  xunk89F:3,
            compander7:1,
            scrambler7:4;
        u8  x8a0;
        u16  vfochan_a;
        u8  x8a3;
        u16  vfochan_b;
        u16  pri_ch;
        u8  x8a8;
        u8  x8a9;
        u8  scan_a_act;
        u8  scan_b_act;
        u8  m_pwr;
        u8  hold_time_rpt;
        u8  spk_cont;
        u8  x8af;
        u8  rc_power;
        u8  voice;
        u8  tot;
        u8  toa;
        u8  roger;
        u8  sc_rev;
        u8  dtmfsf;
        u8  ptt_id;
        u8  ring;
        u8  ani_sw;
        u8  rc_sw;
        u8  alert;
        u8  bcl_a;
        u8  prich_sw;
        u8  x8bE;
        u8  ptt_id_dly;
        u8  menu;
        u8  x8c1;
        u8  beep;
        u8  key_lock;
        u8  x8c4;
        u8  tx_led;
        u8  wt_led;
        u8  rx_led;
        u8  act_area;
        u8  vfomode_a;
        u8  vfomode_b;
        u8  vfosquelch_a;
        u8  vfosquelch_b;
        u8  vfostep_a;
        u8  vfostep_b;
        u8  tdr_off;
        u8  rpt_spk;       //x8d0
        u8  rpt_ptt;
        u8  autolock;
        u8  apo_time;
        u8  low_v;
        u8  fan;
        u8  rpt_set_model;
        u8  pf1_set;
        u8  auto_am;
        u8  dtmf_time;
        u8  dtmf_int;
        u8  bcl_b;
        u8  rpt_tone;
        u8  sc_qt;
        u8  vfoband_a;
        u8  x8dF;
        u24  ani_edit;
        u8  x8e3;
        u24  mcc_edit;
        u8  x8e7;
        u24  scc_edit;
        u8  x8eB;
        u24  ctrl_edit;
        u8  x8eF;
        u8  KeyA;
        u8  KeyB;
        u8  KeyC;
        u8  ABR;
        u8  x8f4;
        u8  x8f5;
        u8  KeyD;       // KG-1000G Plus ONLY
        u8  x8f7;
        u8  x8f8;
        u8  x8f9;
        u8  x8fA;
        u8  x8fB;
        u8  x8fC;
        u8  x8fD;
        u8  x8fE;
        u8  x8fF;
        u16  FM_radio_cur_freq;
        u8  x902;
        u8  scan_det;
        u8  x904;
        u8  thr_vol_tx;
        u16  thr_vol_lvl;
        u8  x908;
        u8  x909;
        u8  x90A;
        u8  x90B;
        u8  x90C;
        u8  x90D;
        u8  x90E;
        u8  x90F;
        u8  x910pad[48];
        u16  scanlower1; // x940
        u16  scanupper1;
        u16  scanlower2;
        u16  scanupper2;
        u16  scanlower3;
        u16  scanupper3;
        u16  scanlower4;
        u16  scanupper4;
        u16  scanlower5;
        u16  scanupper5;
        u16  scanlower6;
        u16  scanupper6;
        u16  scanlower7;
        u16  scanupper7;
        u16  scanlower8;
        u16  scanupper8;
        u16  scanlower9;
        u16  scanupper9;
        u16  scanlower10;
        u16  scanupper10;
        u8  scanname0[8]; // x968
        u8  scanname1[8];
        u8  scanname2[8];
        u8  scanname3[8];
        u8  scanname4[8];
        u8  scanname5[8];
        u8  scanname6[8];
        u8  scanname7[8];
        u8  scanname8[8];
        u8  scanname9[8];
        u8  scanname10[8];
     } settings;


    #seekto 0x09f0;
    struct {
        u32     rxfreq;
        u32     txfreq;
        u16     txtone;
        u16     rxtone;
        u8      unknown1:3,
                mute_mode:2,
                unknown2:3;
        u8      named:1,
                scan_add:1,
                extra_power_bit:1,
                power:2,
                am_mode:1,
                unknownbit2:1,
                isnarrow:1;
        u8      unknown3:6,
                Unknown4_shft_dir:2;
        u8      unknown5:3,
                compander:1,
                scrambler:4;
    } memory[1000];

    #seekto 0x48f8;
    struct {
        u8    name[8];
    } names[1000];

    #seekto 0x6fff;
    u8          valid[1000];
    `

const kg980Size = 0x8000

var (
	kg980Mem = bwMust(kg980Format)
	kg980Opt = &wx8Opt{start: 0xDA, enc: true, model: "KG-UV950", csMask: 0x0F}
	// zone scritte: indirizzo, byte per blocco, numero di blocchi
	kg980Map = [][3]int{{0x4C, 12, 1}, {0x60, 16, 3}, {0x740, 40, 1}, {0x830, 16, 13}, {0x900, 8, 1}, {0x940, 64, 2},
		{0xA00, 64, 249}, {0x4840, 48, 1}, {0x4900, 64, 124}, {0x6800, 8, 7}, {0x7000, 64, 15}, {0x73C0, 39, 1}}
)

func init() {
	for _, r := range [][3]string{{"wx-kguv980p", "KG-UV980P", "KG980PRadio"}, {"wx-kg1000g", "KG-1000G", "KG1000GRadio"},
		{"wx-kg1000gplus", "KG-1000G Plus", "KG1000GPlusRadio"}} {
		genRegister(&genModel{ID: r[0], Vendor: "Wouxun", Model: r[1], RClass: r[2], Name: "Wouxun " + r[1],
			Slots: 999, First: 1, NameMax: 8, Charset: charsetASCII,
			Powers: []genPower{{"Bassa 1 W", 1, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
			Bands:  []band{{26000000, 299999990}, {300000000, 999999990}},
			Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 19200, Fam: kg980Fam{},
			Notes: icmobSlots(999, 1, 999, 8) + "Collega il cavo di programmazione e accendi la radio. " + chirpExpNote})
	}
}

func (kg980Fam) layout(m *genModel) *bwEl { return kg980Mem }

func (kg980Fam) recs(i int) (mem, name *bwEl, valid int) {
	return kg980Mem.F("memory").I(i + 1), kg980Mem.F("names").I(i + 1), kg980Mem.F("valid").I(i + 1).Off
}

func (f kg980Fam) Rec(m *genModel, img []byte, i int) []byte {
	r, n, v := f.recs(i)
	return append(append(append([]byte{}, r.Raw(img)...), n.Raw(img)...), img[v])
}

func (f kg980Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	r, n, v := f.recs(i)
	if len(raw) == 16+8+1 {
		r.SetRaw(img, raw[:16])
		n.SetRaw(img, raw[16:24])
		img[v] = raw[24]
	}
}

// Match: 32 KiB con la tabella dei limiti di banda (22 coppie di byte in
// cifre decimali) al suo posto. Le tre radio hanno la stessa memoria: la
// scheda la sceglie l'utente.
func (kg980Fam) Match(m *genModel, img []byte) bool {
	if len(img) != kg980Size {
		return false
	}
	for _, b := range img[0x60 : 0x60+44] {
		if b>>4 > 9 || b&0x0F > 9 {
			return false
		}
	}
	// 144 MHz, ricezione: l'inizio viene prima della fine
	return img[0x60] != 0 && (int(img[0x60])<<8|int(img[0x61])) < (int(img[0x62])<<8|int(img[0x63]))
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (kg980Fam) noIdent() {}

func (kg980Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && (g.Hz10 <= 0 || g.Hz10 >= 0x8000) {
			return false
		}
		if g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (kg980Fam) fitBySet() {}

// empty: come get_memory di CHIRP
func (f kg980Fam) empty(img []byte, i int) bool {
	r, _, v := f.recs(i)
	rx := r.F("rxfreq").Int(img)
	return img[v] == 0x80 || (img[v] != 0 && (rx == 0xFFFFFFFF || rx == 0))
}

// kg980Freq: frequenza scritta in cifre decimali, unità da 10 Hz
func kg980Freq(v int64) int64 {
	out, mul := int64(0), int64(10)
	for k := 0; k < 8; k++ {
		out += (v & 0xF) * mul
		v >>= 4
		mul *= 10
	}
	return out
}

func kg980FreqEnc(hz int64) int64 {
	var out int64
	for k, v := 0, hz/10; k < 8; k++ {
		out |= (v % 10) << (4 * k)
		v /= 10
	}
	return out
}

func kg980ToneDec(v int64) string {
	switch {
	case v == 0 || v == 0xFFFF:
		return ""
	case v&0x8000 != 0:
		return genTone{Mode: "DTCS", Code: int(v & 0x07FF), Inv: v&0x4000 != 0}.String()
	}
	return fmtTone(int(v & 0x7FFF))
}

func kg980ToneEnc(g genTone) int64 {
	switch g.Mode {
	case "Tone":
		return int64(g.Hz10)
	case "DTCS":
		v := int64(g.Code) | 0x8000
		if g.Inv {
			v += 0x4000
		}
		return v
	}
	return 0
}

func (f kg980Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r, n, _ := f.recs(i)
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
			if b == 0 {
				break
			}
			if b >= 0x20 && b < 0x7F {
				nm = append(nm, b)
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
	c.Narrow = r.F("isnarrow").Bool(img)
	return c
}

func (f kg980Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n, v := f.recs(i)
	if c == nil {
		img[v] = 0xFF
		r.Fill(img, 0xFF)
		n.Fill(img, 0xFF)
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
	// da qui in poi nessun errore. Come CHIRP: un canale già pieno tiene il
	// modo AM; una posizione segnata 80 si ripulisce prima
	am := false
	if f.empty(img, i) {
		if img[v] == 0x80 {
			r.Fill(img, 0xFF)
			n.Fill(img, 0xFF)
		}
	} else {
		am = r.F("am_mode").Bool(img)
	}
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	if len(name) > 8 {
		name = name[:8]
	}
	if name != "" {
		raw := make([]byte, 8)
		copy(raw, name)
		n.F("name").SetRaw(img, raw)
	}
	for _, k := range []string{"unknown1", "unknown2", "extra_power_bit", "unknownbit2", "unknown3", "Unknown4_shft_dir", "unknown5", "compander", "scrambler"} {
		r.F(k).SetInt(img, 0)
	}
	r.F("named").SetBool(img, name != "")
	r.F("rxfreq").SetInt(img, kg980FreqEnc(c.Rx))
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, kg980FreqEnc(c.Tx))
	}
	r.F("scan_add").SetBool(img, c.Scan)
	r.F("am_mode").SetBool(img, am)
	r.F("isnarrow").SetBool(img, c.Narrow)
	r.F("txtone").SetInt(img, kg980ToneEnc(tt))
	r.F("rxtone").SetInt(img, kg980ToneEnc(rt))
	r.F("power").SetInt(img, []int64{0, 1, 3}[m.powerIndex(c.Power)])
	r.F("mute_mode").SetInt(img, 1)
	img[v] = 0
	return nil
}

func (f kg980Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	return wx8Fam{}.dl(ctx, m, kg980Opt, port, prog)
}

func (f kg980Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != kg980Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, kg980Size, "Collegamento con la radio…")
	if err := s.wx8IdentO(kg980Opt); err != nil {
		return "", genFail("Identificazione", err)
	}
	for _, z := range kg980Map {
		for a := z[0]; a < z[0]+z[1]*z[2]; a += z[1] {
			prog(a, kg980Size, "Scrittura…")
			if err := s.wx8Write(kg980Opt, wx8CmdWr, append([]byte{byte(a >> 8), byte(a)}, img[a:a+z[1]]...)); err != nil {
				return "", err
			}
			resp, ok, err := s.wx8Read(kg980Opt)
			if err != nil {
				return "", err
			}
			if !ok || len(resp) < 2 || int(resp[0])<<8|int(resp[1]) != a {
				return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
		}
	}
	_ = s.wx8Write(kg980Opt, wx8CmdEnd, nil)
	prog(kg980Size, kg980Size, "Scrittura completata")
	return "", nil
}
