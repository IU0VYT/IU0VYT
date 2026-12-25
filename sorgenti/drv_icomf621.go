// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Derivato dal driver di CHIRP (https://chirpmyradio.com), GPL-3.0-or-later:
//   chirp/drivers/icf520.py   Copyright 2023 Dan Smith
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.85: Icom IC-F621-2 (veicolare UHF professionale, 440-490 MHz, 256 canali).
// Collegamento «clone» Icom a 9600 baud, senza copia veloce. Le frequenze sono
// in Hz, i toni di trasmissione e di ricezione sono indipendenti.
//
// Come CHIRP: i 16 banchi della radio vengono riuniti nel primo (capienza 256),
// così tutti i canali sono raggiungibili dalla radio; le voci del canale che il
// programma non mostra (maschera, compander, tempo massimo, blocchi, registro)
// restano come sono.

import (
	"context"
	"fmt"
	"strings"
)

type icf621Fam struct{}

const icf621Format = `
u8    model_code[4];
u8    unknown100[269];
u8    beep_on:1,
      beep_level_linked:1,
      beep_level:6;
u8    squelch_level;
u8    volume_min_level;
u8    unknown101:5,
      mic_gain:3;
u8    unknown102[9];
u8    unknown103:3,
      ignition_switch_on:1,
      audio_filter:2,
      backlight:2;
u8    horn_off:1,
      unknown104:7;
u8    unknown105[16];
struct {
  u16   user_1:4,
        user_2:4,
        user_3:4,
        user_4:4;
  u24   dealer_1:4,
        dealer_2:4,
        dealer_3:4,
        dealer_4:4,
        dealer_5:4,
        dealer_6:4;
} passwd;
u8    scrambler_syn_capture:2,
      scrambler_tone_start_timing:2,
      scrambler_non_rolling:1,
      unknown106:1,
      scrambler_group_code:2;
u8    unknown107[4];
u16   beep_frequency_low;
u16   beep_frequency_high;
u16   unknown107a;
u8    backlight_set_enable:1,
      beep_set_enable:1,
      beep_level_set_enable:1,
      squelch_level_set_enable:1,
      volume_min_level_set_enable:1,
      audio_filter_set_enable:1,
      mic_gain_set_enable:1,
      horn_set_enable:1;
u8    unknown108[5];
bit   trunk_on[16];
struct {
  u8    emergency;
  u8    priority_a;
  u8    priority_b;
} channel;
struct {
  u8    unk1;
  u8    unk2;
  u8    unk3;
  u8    unk4;
  u8    unk5;
  u8    unk6;
} unknown109;
u8    tx_dtcs_inverse:1,
      rx_dtcs_inverse:1,
      unknown110:6;
u8    unknown111:2,
      emergency_channel_on:1,
      unknown112:1,
      tone_burst_phase_on:1,
      rx_af_filter_low_cut_on:1,
      unknown113:2;
u8    poweron_scan_on:1,
      unknown114:1,
      dtmf_id_out_on:1,
      time_out_timer_beep_on:1,
      unknown115:1,
      data_out_on:1,
      poweron_priority_a:1,
      unknown116:1;
u8    unknown117:2,
      opening_text_on:1,
      poweron_selection_off:1,
      unknown118:4;
u8    unknown119:2,
      password_on:1,
      unknown120:2,
      rf_power_selection:1,
      unknown121:2;
u8    unknown122;
u8    hookoff_monitor_on:1,
      hookoff_priority_a:1,
      hookon_scan_on:1,
      unknown123:1,
      exo_on:1,
      tone_mute_eptt_on:1,
      unknown124:2;
struct {
  u8    scan_fast;
  u8    scan_slow;
  u8    ctcss_reverse_burst;
  u8    unk1;
  u8    unk2;
  u8    unk3;
  u8    unk4;
  u8    two_tone_1_period;
  u8    unk5;
  u8    dtmf;
  u8    dtmf_first;
  u8    dtmf_starpound;
  u8    two_tone_group;
  u8    scan_stop;
  u8    scan_resume;
  u8    unk6;
  u8    unk7;
  u8    emergency_switch_on;
  u8    emergency_switch_off;
  u8    emergency_start_repeat;
  u8    time_out;
  u8    penalty;
  u8    lockout_penalty;
  u8    two_tone_beep_repeat;
  u8    auto_reset_a;
  u8    auto_reset_b;
  u8    unk8;
  u8    two_tone_auto_tx;
  u8    horn;
  u8    exo_delay;
  u8    eptt_delay;
  u8    ignition_switch_delay:4,
        unk9:4;
} timer;
struct {
  u8    lup;
  u8    ldown;
  u8    rup;
  u8    rdown;
  u8    p0;
  u8    p1;
  u8    p2;
  u8    p3;
  u8    p4;
  u8    opf0;
  u8    opf1;
  u8    opf2;
} conv_key;
struct {
  u8    lup;
  u8    ldown;
  u8    rup;
  u8    rdown;
  u8    p0;
  u8    p1;
  u8    p2;
  u8    p3;
  u8    p4;
  u8    opf0;
  u8    opf1;
  u8    opf2;
} trunk_key;
struct {
  u16   capacity;
} bank[16];
struct {
  u16   unk;
} unknown125[16];
char clone_comment[32];
struct {
  u16   map;
} custom_characters[16];
u16   two_tone_1_tone;
u16   two_tone_2_tone;
struct {
  u16   unk;
} unknown126[40];
u8    two_tone_2_period;
struct {
  u8    unk;
} unknown127[14];
u8    two_tone_timer_notone;
struct {
  u8    unk;
} unknown128[22];
u16   user_ctcss_freq;
u32   unknown129;
struct {
  u16   rx;
  u16   tx;
} continuous_tone[9];
struct {
  char  name[10];
  bit   active[256];
  u8    text_on:1,
        unk1:5,
        scan_mode:2;
  u8    unk2;
} scan_list[10];
struct {
  char  name[10];
  u8    code[12];
  u8    count;
} dtmf_autodial[10];
struct {
  char  name[10];
  u32   disp_inhibit:1,
        freq_rx:31;
  u32   tx_inhibit:1,
        freq_tx:31;
  u16   rx_tone_off:1,
        rx_tone_digital:1,
        unk01:5,
        rx_tone:9;
  u16   tx_tone_off:1,
        tx_tone_digital:1,
        unk02:5,
        tx_tone:9;
  u8    unk03:3,
        tot_on:1,
        lockout_repeater:1,
        lockout_busy:1,
        power_rf:2;
  u8    log_in:2,
        log_out:2,
        unk04:1,
        text_on:1,
        unk05:1,
        two_tone_unk1:1;
  u8    unk06:4,
        two_tone_unk2:2,
        auto_reset:1,
        unk07:1;
  u8    narrow:1,
        scrambler_on:1,
        scrambler_inhibit:1,
        compander_on:1,
        unk08:4;
  u8    unk09;
  u8    scrambler_code;
  u16   unk10;
  u16   unk11;
  u8    unk12:6,
        two_tone_index:2;
} memory[256];
struct {
  char  name[10];
  u16   unk1;
  u16   unk2;
  u16   unk3;
} unknown130[32];
u32   unknown131;
struct {
  char name[10];
  u8    unk1;
  u8    ans_on;
  u8    unk2:2,
        scan_start:1,
        scan_cancel:1,
        unk3:1,
        beep:3;
  u8    exo_on:1,
        unk4:1,
        auto_tx_on:1,
        stun_on:1,
        kill_on:1,
        unk5:1,
        bell:2;
  u8    unk6;
  u16   unk7;
  u16   unk8;
} two_tone[9];
u8    unknown132[4];
char  opening_text[10];
`

var icf621Opt = &icomOpt{model: [4]byte{0x25, 0x26, 0x02, 0x00}, end: "Icom Inc.", size: 0x3000,
	ranges: [][3]int{{0x0100, 0x3000, 16}}}

// subtoni della radio nell'ordine dei suoi indici (c'è anche 71,0 Hz)
var icf621Tones = []int{670, 693, 710, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109,
	1148, 1188, 1230, 1273, 1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799,
	1835, 1862, 1899, 1928, 1966, 1995, 2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

func init() {
	genRegister(&genModel{ID: "ic-f621-2", Vendor: "Icom", Model: "IC-F621-2", RClass: "ICF621_2Radio", Name: "Icom IC-F621-2",
		Slots: 256, First: 1, NameMax: 10, Charset: charsetASCII,
		Powers: []genPower{{"Alta 45 W", 45, 0}, {"Media 20 W", 20, 1}, {"Bassa 5 W", 5, 2}},
		Bands:  []band{{440000000, 490000000}}, Narrow: true, DCS: dtcsCodes, Baud: 9600, Fam: icf621Fam{},
		Notes: icf621Note})
}

// icf621Note: nota della scheda e del catalogo. Il driver di CHIRP non dice quale
// cavo serve: la nota non lo inventa.
const icf621Note = "Veicolare professionale UHF: 256 canali con nomi di 10 caratteri, toni di trasmissione e di ricezione indipendenti. " +
	"Serve il cavo di programmazione Icom adatto a questa radio (9600 baud). " +
	"I banchi della radio vengono riuniti in uno solo da 256 canali, come fa CHIRP; le altre voci del canale restano come sono. " +
	"I watt delle potenze media e bassa sono indicativi. Driver di CHIRP, provato con una radio simulata: prima la sola lettura."

func (icf621Fam) icom(m *genModel) *icomOpt  { return icf621Opt }
func (icf621Fam) mem() *bwEl                 { return bwMust(icf621Format) }
func (f icf621Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f icf621Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

func (f icf621Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f icf621Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
	}
}

func (icf621Fam) Match(m *genModel, img []byte) bool {
	return len(img) == icf621Opt.size && string(img[:4]) == string(icf621Opt.model[:])
}

// icf621OneBank: tutti i canali nel primo banco (vedi la nota in testa)
func (f icf621Fam) oneBank(img []byte) {
	if len(img) != icf621Opt.size {
		return
	}
	b := f.mem().F("bank")
	b.I(0).F("capacity").SetInt(img, 256)
	for i := 1; i < 16; i++ {
		b.I(i).F("capacity").SetInt(img, 0)
	}
}

func (icf621Fam) toneOK(t, r genTone) bool {
	for _, x := range []genTone{t, r} {
		switch x.Mode {
		case "Tone":
			if icomIndex(icf621Tones, x.Hz10) < 0 {
				return false
			}
		case "DTCS":
			if x.Inv || icf621Dcs(x.Code) < 0 {
				return false
			}
		}
	}
	return true
}

func (icf621Fam) fitBySet() {}

// icf621Dcs: posizione del codice nell'elenco dei 512 codici (le tre cifre lette
// in base 8); -1 se non è un codice
func icf621Dcs(code int) int64 {
	a, b, c := code/100, code/10%10, code%10
	if code < 0 || a > 7 || b > 7 || c > 7 {
		return -1
	}
	return int64(a*64 + b*8 + c)
}

func icf621Tone(off, dig bool, idx int64) string {
	switch {
	case off:
		return ""
	case dig:
		if idx < 0 || idx > 511 {
			return ""
		}
		return genTone{Mode: "DTCS", Code: int(idx/64*100 + idx/8%8*10 + idx%8)}.String()
	case idx < 0 || int(idx) >= len(icf621Tones):
		return ""
	}
	return genTone{Mode: "Tone", Hz10: icf621Tones[idx]}.String()
}

func (f icf621Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	rx := r.F("freq_rx").Int(img)
	if rx == 0 {
		return nil
	}
	c := &Chan{Rx: rx, Tx: rx, Scan: true}
	if r.F("tx_inhibit").Bool(img) {
		c.TxOff = true
	} else {
		c.Tx = r.F("freq_tx").Int(img)
	}
	c.Narrow = r.F("narrow").Bool(img)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	c.TxTone = icf621Tone(r.F("tx_tone_off").Bool(img), r.F("tx_tone_digital").Bool(img), r.F("tx_tone").Int(img))
	c.RxTone = icf621Tone(r.F("rx_tone_off").Bool(img), r.F("rx_tone_digital").Bool(img), r.F("rx_tone").Int(img))
	switch r.F("power_rf").Int(img) {
	case 3:
		c.Power = 0
	case 2:
		c.Power = 1
	default:
		c.Power = 2
	}
	return c
}

// icf621SetTone scrive uno dei due toni del canale (pre = "tx" o "rx")
func icf621SetTone(r *bwEl, img []byte, pre, tone string) error {
	t, err := genToneParse(tone)
	if err != nil {
		return err
	}
	off, dig, idx := int64(1), int64(0), int64(0)
	switch t.Mode {
	case "Tone":
		off, idx = 0, icomIndex(icf621Tones, t.Hz10)
	case "DTCS":
		if t.Inv {
			return fmt.Errorf("la radio non ha i codici DCS invertiti")
		}
		off, dig, idx = 0, 1, icf621Dcs(t.Code)
	}
	if idx < 0 {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	r.F(pre+"_tone_off").SetInt(img, off)
	r.F(pre+"_tone_digital").SetInt(img, dig)
	r.F(pre+"_tone").SetInt(img, idx)
	return nil
}

func (f icf621Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.F("disp_inhibit").SetInt(img, 0)
		r.F("freq_rx").SetInt(img, 0)
		r.F("tx_inhibit").SetInt(img, 0)
		r.F("freq_tx").SetInt(img, 0)
		r.F("narrow").SetInt(img, 0)
		r.F("name").SetStr(img, "", ' ')
		r.F("text_on").SetInt(img, 0)
		icf621SetTone(r, img, "tx", "")
		icf621SetTone(r, img, "rx", "")
		r.F("power_rf").SetInt(img, 1)
		for _, k := range []string{"compander_on", "tot_on", "auto_reset", "lockout_busy", "lockout_repeater", "log_in", "log_out"} {
			r.F(k).SetInt(img, 0)
		}
		return nil
	}
	if c.Rx <= 0 || c.Rx > 0x7FFFFFFF || c.Tx <= 0 || c.Tx > 0x7FFFFFFF {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	// prima i controlli, poi le scritture: un canale rifiutato resta com'era
	for _, s := range []string{c.TxTone, c.RxTone} {
		t, err := genToneParse(s)
		if err != nil {
			return err
		}
		if !(icf621Fam{}).toneOK(t, genTone{}) {
			if t.Mode == "DTCS" && t.Inv {
				return fmt.Errorf("la radio non ha i codici DCS invertiti")
			}
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	}
	r.F("freq_rx").SetInt(img, c.Rx)
	if c.TxOff {
		r.F("freq_tx").SetInt(img, c.Rx)
		r.F("tx_inhibit").SetInt(img, 1)
	} else {
		r.F("freq_tx").SetInt(img, c.Tx)
		r.F("tx_inhibit").SetInt(img, 0)
	}
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	r.F("text_on").SetInt(img, 1)
	if err := icf621SetTone(r, img, "tx", c.TxTone); err != nil {
		return err
	}
	if err := icf621SetTone(r, img, "rx", c.RxTone); err != nil {
		return err
	}
	r.F("power_rf").SetInt(img, []int64{3, 2, 1}[m.powerIndex(c.Power)])
	// registro di ingresso e di uscita: solo «tutto» o «niente» per ciascuno
	for _, k := range []string{"log_in", "log_out"} {
		if r.F(k).Int(img) != 3 {
			r.F(k).SetInt(img, 0)
		}
	}
	return nil
}

func (f icf621Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, err := icomDownload(ctx, port, m.Baud, f.icom(m), prog)
	if err == nil {
		f.oneBank(img)
	}
	return img, "", err
}

func (f icf621Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	out := append([]byte{}, img...)
	f.oneBank(out)
	return "", icomUpload(ctx, port, m.Baud, f.icom(m), out, prog)
}

func (icf621Fam) quick(ctx context.Context, m *genModel, port string) error {
	return icomQuickOf(ctx, m, port)
}

// chirpInvalid: modifiche che nemmeno CHIRP ammette su questa radio (DCS invertito)
func (f icf621Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, e1 := genToneParse(c.TxTone)
	r, e2 := genToneParse(c.RxTone)
	return e1 != nil || e2 != nil || !f.toneOK(t, r)
}
