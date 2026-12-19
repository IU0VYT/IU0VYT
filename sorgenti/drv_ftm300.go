// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ftm300d.py, ftm150.py (4.57).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.57 (punto 5): veicolari Yaesu FTM-300DR (C4FM) e FTM-150E, con i driver di CHIRP.
// Memoria di 98304 byte: 999 canali da 16 byte a 0x0800, un valore a 16 bit
// per canale a 0x4CB0 (0 = il canale ha un nome), nomi di 16 caratteri a
// 0x10000. La copia parte dalla radio (38400 baud): pacchetti di 131 byte,
// indirizzo (2), 128 byte, somma; chi riceve risponde 06. Ordine: 0x0000-0xFF80
// senza 0x0080 e 0x0400, poi di nuovo 0x0000-0x7F80 (che vanno a 0x10000 del
// file: i nomi), poi 0xFFFD (i 128 byte di 0x0080) e 0xFFFE (fine, 128 zeri).
// FTM-150E: stessa copia e stessa disposizione dei canali, altri bit nel
// record (banda al posto di «UHF», niente C4FM); il byte 0x007F del file è la
// somma dei 127 byte prima, ma sul cavo passa a zero.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ftm300Fam struct{}

// ftm300Opt: sigla del modello in testa alla memoria, mappa, record di un
// canale vuoto; f150 = FTM-150E
type ftm300Opt struct {
	model string
	mem   *bwEl
	empty []byte
	f150  bool
}

func ftm300o(m *genModel) *ftm300Opt { return m.Opt.(*ftm300Opt) }

const ftm300Format = `
struct yfreq {
  u8 fine:4,
     hun:4;
  bbcd khz10[2];
};

#seekto 0x0000;
u8 ident[6];

#seekto 0x0081;
u8 unknown_81_hi:2,
   fm_bandwidth_a:1,
   rx_am_a:1,
   rpt_shift_a:4;

#seekto 0x0085;
u8 vfo_tone_a:4,
   vfo_step_a:4;

#seekto 0x008C;
u16 rpt_shift_freq_a;

#seekto 0x0091;
u8 unknown_91_hi:2,
   fm_bandwidth_b:1,
   rx_am_b:1,
   rpt_shift_b:4;

#seekto 0x0095;
u8 vfo_tone_b:4,
   vfo_step_b:4;

#seekto 0x009C;
u16 rpt_shift_freq_b;

#seekto 0x009A;
u8 clock_type_b:1,
   unknown_9a:7;

#seekto 0x00A1;
u8 unit;

#seekto 0x00A4;
u8 apo;

#seekto 0x00A8;
u8 tz_west:1,
   tz_mag:7;

#seekto 0x00AA;
u8 tot;

#seekto 0x00AD;
u8 display_mode;

#seekto 0x00AF;
u8 gps_datum;

#seekto 0x00B5;
u8 gps_log;
u8 vox;
u8 vox_delay;
u8 recording_band;

#seekto 0x00E3;
u8 unknown_e3_hi:2,
   rx_coverage_a:1,
   rx_auto_a:1,
   step_auto_a:1,
   unknown_e3_2:1,
   rx_auto_menu_a:1,
   unknown_e3_lo:1;
u8 unknown_e4_hi:5,
   rpt_ars_a:1,
   unknown_e4_lo:2;

#seekto 0x00E5;
u8 unknown_e5_hi:2,
   band_scope:1,
   unknown_e5_lo:5;

#seekto 0x00E8;
u8 display_info:1,
   unknown_e8_hi:2,
   standby_beep_off:1,
   unknown_e8_3:1,
   target_location:1,
   digital_vw:1,
   unknown_e8_lo:1;
u8 unknown_e9_hi:6,
   sub_band_mute:2;
u8 unknown_ea_hi:2,
   unknown_ea_5:1,
   unknown_ea_4:1,
   recording_mic:1,
   unknown_ea_lo:3;

#seekto 0x00EB;
u8 location_service:1,
   unknown_eb_6:3,
   beep_on:1,
   unknown_eb_lo:3;

#seekto 0x00EC;
u8 gps_device:1,
   unknown_ec:7;

#seekto 0x00EE;
u8 ams_tx_mode;

#seekto 0x00F3;
u8 unknown_f3_hi:2,
   rx_coverage_b:1,
   rx_auto_b:1,
   step_auto_b:1,
   unknown_f3_2:1,
   rx_auto_menu_b:1,
   unknown_f3_lo:1;
u8 unknown_f4_hi:5,
   rpt_ars_b:1,
   unknown_f4_lo:2;

#seekto 0x00F9;
u8 unknown_f9_hi:2,
   unknown_f9_5:1,
   time_12hr:1,
   unknown_f9_3:1,
   date_fmt:3;

#seekto 0x00FA;
u8 unknown_fa_hi:3,
   beep_high:1,
   unknown_fa_lo:4;

#seekto 0x028F;
u8 lcd_brightness;

#seekto 0x02D6;
u8 compass;

#seekto 0x02DB;
u8 digital_popup;

#seekto 0x02DD;
u8 mic_gain;

#seekto 0x02C8;
u8 callsign[10];

#seekto 0x0508;
u8 aprs_call[6];
u8 aprs_ssid;

#seekto 0x0534;
u8 aprs_modem;

#seekto 0x0800;
struct {
  u8 used:1,
     unknown0:1,
     skip:1,
     unknown1:3,
     uhf:1,
     unknown2:1;
  u8 unused_msb:1,
     ams:1,
     narrow:1,
     am:1,
     duplex:4;
  struct yfreq freq;
  u8 tone_mode:4,
     tune_step:4;
  struct yfreq tx_freq;
  u8 power:2,
     tone:6;
  u8 clock_shift:1,
     dcs:7;
  u8 unknown4:1,
     dn:1,
     unknown5:2,
     occupied:4;
  u16 offset;
  u8 dgid_rx;
  u8 dgid_tx;
} memory[999];

#seekto 0x4CB0;
u16 nameflags[999];

#seekto 0x10000;
struct {
  u8 text[16];
} names[999];
`

const ftm150Format = `
struct yfreq {
  u8 fine:4,
     hun:4;
  bbcd khz10[2];
};

struct chanrecord {
  u8 used:1,
     unknown0:1,
     skip:1,
     memref:1,
     mgrp:1,
     band:3;
  u8 unused_msb:1,
     unknown3:1,
     narrow:1,
     am:1,
     duplex:4;
  struct yfreq freq;
  u8 tone_mode:4,
     tune_step:4;
  struct yfreq tx_freq;
  u8 power:2,
     tone:6;
  u8 clock_shift:1,
     dcs:7;
  u8 unknown4:1,
     unknown5:1,
     unknown6:1,
     pr_freq:5;
  u16 offset;
  u8 unknown8;
  u8 unknown9;
};

struct namerecord {
  u8 text[16];
};

struct dtmfrecord {
  u8 digits[16];
};

// 0x0000
u8 ident[6];

#seekto 0x00A1;
u8 unit;

#seekto 0x00A8;
u8 tz_west:1,
   tz_mag:7;

#seekto 0x00CF;
u8 pmg_selected;

#seekto 0x00DF;
u8 vfo_a_active;

#seekto 0x00FB;
u8 pmg_active;

#seekto 0x0100;
struct chanrecord vfo_a[4];

#seekto 0x0150;
struct chanrecord vfo_b[4];

#seekto 0x01A0;
struct chanrecord home_a[4];

#seekto 0x01F0;
struct chanrecord home_b[4];

#seekto 0x028F;
u8 lcd_brightness;

#seekto 0x02C8;
u8 callsign[10];

// 0x02D2
u8 pager_rx[2];
u8 pager_tx[2];

#seekto 0x0300;
struct dtmfrecord dtmf[9];

#seekto 0x03B0;
struct namerecord home_b_names[4];

#seekto 0x0480;
struct namerecord home_a_names[4];

#seekto 0x04D0;
u16 home_a_nameflags[5];
u16 home_b_nameflags[5];

#seekto 0x0800;
struct chanrecord memory[999];

// 0x4670
struct chanrecord pms[100];

// 0x4CB0
u16 nameflags[1099];

#seekto 0x5600;
struct chanrecord pmg[5];

#seekto 0x6800;
struct namerecord wx_names[10];

// 0x68A0
u16 wx_nameflags[10];

#seekto 0x10000;
struct namerecord names[999];

// 0x13E70
struct namerecord pms_names[100];
`

const (
	ftm300Size  = 98304
	ftm300Slots = 999
	ftm300Chars = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
)

var (
	ftm300Mem   = bwMust(ftm300Format)
	ftm150Mem   = bwMust(ftm150Format)
	ftm300Empty = []byte{0x01, 0x00, 0x01, 0x44, 0, 0, 0, 0, 0, 0, 0, 0x03, 0, 0, 0, 0}
	ftm150Empty = []byte{0x01, 0x00, 0x01, 0x44, 0, 0x04, 0, 0, 0, 0x0C, 0, 0x0F, 0, 0x0C, 0, 0}
	ftm300Proto = []byte{0x81, 0x00, 0x01, 0x46, 0x50, 0, 0, 0, 0, 0x0C, 0, 0x0F, 0, 0x0C, 0, 0}
	ftm300Wait  = time.Second
)

// ftm300MaxOff: scostamento più grande scritto come tale (in passi da 50 kHz,
// due byte); oltre, e per le bande incrociate, si scrive la frequenza di
// trasmissione per esteso
const ftm300MaxOff = 70000000

const ftm300Note = "Veicolare: collega il cavo di programmazione alla presa DATA (FTM-300DR: SCU-56 o SCU-20, non il cavo USB in dotazione). " +
	"La copia parte dalla radio: tieni premuto [F(SETUP)] e scegli la copia («CLONE»); per leggere scegli «This → Other», avvia la lettura qui e poi conferma con OK sulla radio; " +
	"per scrivere scegli «Other → This», conferma con OK sulla radio e avvia subito la scrittura qui (entro 30 secondi). Prima di scrivere salva una copia completa sulla microSD della radio. " +
	"I canali AM (e C4FM sulla FTM-300DR) restano tali quando li modifichi. "

func init() {
	mk := func(id, model, rclass string, nameMax int, bands []band, o *ftm300Opt) *genModel {
		return &genModel{ID: id, Vendor: "Yaesu", Model: model, RClass: rclass, Name: "Yaesu " + model,
			Slots: ftm300Slots, First: 1, NameMax: nameMax, Charset: ftm300Chars,
			Powers: []genPower{{"Alta 50 W", 50, 0}, {"Media 25 W", 25, 1}, {"Bassa 5 W", 5, 2}},
			Bands:  bands, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, OneDCS: true, Baud: 38400, Fam: ftm300Fam{}, Opt: o,
			Notes: icmobSlots(999, 1, 999, nameMax) + ftm300Note + chirpExpNote}
	}
	genRegister(
		mk("ys-ftm300d", "FTM-300DR", "FTM300Radio", 16, []band{{108000000, 824000000}, {849000000, 869000000}, {894000000, 999990000}},
			&ftm300Opt{model: "AH071", mem: ftm300Mem, empty: ftm300Empty}),
		mk("ys-ftm150", "FTM-150E", "FTM150Radio", 8, []band{{108000000, 550000000}},
			&ftm300Opt{model: "AH086", mem: ftm150Mem, empty: ftm150Empty, f150: true}),
	)
}

func (ftm300Fam) layout(m *genModel) *bwEl      { return ftm300o(m).mem }
func (ftm300Fam) rec(m *genModel, i int) *bwEl  { return ftm300o(m).mem.F("memory").I(i) }
func (ftm300Fam) flag(m *genModel, i int) *bwEl { return ftm300o(m).mem.F("nameflags").I(i) }
func (ftm300Fam) name(m *genModel, i int) *bwEl { return ftm300o(m).mem.F("names").I(i).F("text") }

func (f ftm300Fam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, f.rec(m, i).Raw(img)...)
	out = append(out, f.flag(m, i).Raw(img)...)
	return append(out, f.name(m, i).Raw(img)...)
}

func (f ftm300Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 34 {
		return
	}
	f.rec(m, i).SetRaw(img, raw[:16])
	f.flag(m, i).SetRaw(img, raw[16:18])
	f.name(m, i).SetRaw(img, raw[18:])
}

func (ftm300Fam) Match(m *genModel, img []byte) bool {
	return len(img) == ftm300Size && string(img[:5]) == ftm300o(m).model
}

// noIdent: la copia parte dalla radio (la scheda si sceglie a mano)
func (ftm300Fam) noIdent() {}

// tmode: 0 nessun tono, 1 subtono, 2 subtono e squelch, 4 DCS; -1 se la radio
// non ha quella combinazione
func (ftm300Fam) tmode(t, r genTone) int64 {
	k := ft60Tmode(t, r)
	if k == 0 || k == 1 || k == 2 || k == 4 {
		if t.Mode == "Tone" && icomIndex(chirpTones, t.Hz10) < 0 || t.Mode == "DTCS" && icomIndex(dtcsCodes, t.Code) < 0 {
			return -1
		}
		return k
	}
	return -1
}
func (f ftm300Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (ftm300Fam) fitBySet()                  {}

// ftm300Frac: i quattro bit alti del primo byte di una frequenza sono un codice
// della frazione sotto i 10 kHz (CHIRP dal 12/2026). I codici pari valgono
// 625 Hz per unità; quelli dispari sono i canali da 8,33 kHz della banda aerea;
// 1, 7, 9 e 15 non sono usati e valgono zero.
var ftm300Frac = [16]int64{0, 0, 1250, 1666, 2500, 3333, 3750, 0, 5000, 0, 6250, 6666, 7500, 8333, 8750, 0}

// ftm300Hz: frequenza di tre byte: centinaia di MHz nei quattro bit bassi del
// primo, quattro cifre da 10 kHz, e nei quattro bit alti del primo la frazione
func ftm300Hz(b []byte) int64 {
	k := int64(b[0]&0x0F)*10000 + int64(b[1]>>4)*1000 + int64(b[1]&0x0F)*100 + int64(b[2]>>4)*10 + int64(b[2]&0x0F)
	return k*10000 + ftm300Frac[b[0]>>4]
}

// ftm300Put: i tre byte della frequenza; false se la frazione sotto i 10 kHz non
// è una di quelle che la radio conosce
func ftm300Put(hz int64) ([]byte, bool) {
	k, rest := hz/10000, hz%10000
	code := -1
	for c, v := range ftm300Frac {
		if v == rest && (v != 0 || c == 0) {
			code = c
			break
		}
	}
	if hz < 0 || k >= 100000 || code < 0 {
		return nil, false
	}
	d := func(n int64) byte { return byte(n % 10) }
	return []byte{byte(code)<<4 | d(k/10000), d(k/1000)<<4 | d(k/100), d(k/10)<<4 | d(k)}, true
}

// ftm300Jis: carattere ASCII mostrato al posto di un carattere a due byte
// (JIS X 0208) di un nome; i codici che la radio non ammette nei nomi valgono
// uno spazio, quelli senza un equivalente ASCII un punto interrogativo
func ftm300Jis(code int) byte {
	switch {
	case code >= 0x2330 && code <= 0x2339:
		return byte('0' + code - 0x2330)
	case code >= 0x2341 && code <= 0x235A:
		return byte('A' + code - 0x2341)
	case code >= 0x2361 && code <= 0x237A:
		return byte('a' + code - 0x2361)
	}
	if c, ok := ftm300JisSym[code]; ok {
		return c
	}
	return ' '
}

var ftm300JisSym = map[int]byte{
	0x2121: ' ', 0x2124: ',', 0x2125: '.', 0x2127: ':', 0x2128: ';', 0x2129: '?', 0x212A: '!', 0x2130: '^', 0x2132: '_',
	0x213F: '/', 0x2140: '\\', 0x2141: '?', 0x2143: '|', 0x2146: '?', 0x2147: '?', 0x2149: '?', 0x214A: '(', 0x214B: ')',
	0x214E: '[', 0x214F: ']', 0x2150: '{', 0x2151: '}', 0x215C: '+', 0x215D: '?', 0x2161: '=', 0x2163: '<', 0x2164: '>',
	0x216F: '?', 0x2170: '$', 0x2173: '%', 0x2174: '#', 0x2175: '&', 0x2176: '*', 0x2177: '@',
}

// ftm300Name: nome di un canale. Il nome occupa 16 byte riempiti con 0xFF; una
// parola (un bit per byte, dal bit 15 in giù) dice dove comincia un carattere a
// due byte. Contano i primi n byte (8 sulla FTM-150, 16 sulla FTM-300DR).
func ftm300Name(raw []byte, word uint16, n int) string {
	if len(raw) < 2 || raw[0] == 0xFF && raw[1] == 0xFF {
		return ""
	}
	var out []byte
	for k := 0; k < n && k < len(raw); k++ {
		if word&(0x8000>>uint(k)) != 0 {
			if k+1 >= n || k+1 >= len(raw) {
				break
			}
			out = append(out, ftm300Jis(int(raw[k])<<8|int(raw[k+1])))
			k++
		} else if raw[k] >= 0x20 && raw[k] <= 0x7E {
			out = append(out, raw[k])
		}
	}
	return strings.TrimRight(string(out), " ")
}

func (f ftm300Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(m, i)
	if !r.F("used").Bool(img) {
		return nil
	}
	raw := r.Raw(img)
	c := &Chan{Rx: ftm300Hz(raw[2:5]), Scan: !r.F("skip").Bool(img)}
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - r.F("offset").Int(img)*50000
		if c.Tx <= 0 {
			c.Tx = c.Rx
		}
	case 3:
		c.Tx = c.Rx + r.F("offset").Int(img)*50000
	case 4:
		c.Tx = ftm300Hz(raw[6:9])
	}
	fl := f.flag(m, i).Raw(img)
	c.Name = ftm300Name(f.name(m, i).Raw(img), uint16(fl[0])<<8|uint16(fl[1]), m.NameMax)
	if p := int(r.F("power").Int(img)); p < len(m.Powers) {
		c.Power = m.Powers[p].Sem
	}
	c.Narrow = r.F("narrow").Bool(img) && !r.F("am").Bool(img)
	switch r.F("tone_mode").Int(img) {
	case 1, 2:
		if k := int(r.F("tone").Int(img)); k < len(chirpTones) {
			c.TxTone = fmtTone(chirpTones[k])
		} else {
			c.TxTone = "88.5"
		}
		if r.F("tone_mode").Int(img) == 2 {
			c.RxTone = c.TxTone
		}
	case 4:
		code := 23
		if k := int(r.F("dcs").Int(img)); k < len(dtcsCodes) {
			code = dtcsCodes[k]
		}
		c.TxTone = fmt.Sprintf("D%03dN", code)
		c.RxTone = c.TxTone
	}
	return c
}

// Set scrive il canale come set_memory di CHIRP: un canale già in uso non
// riparte da capo (restano passo, DG-ID, «clock shift», il subtono o il codice
// DCS non usati). Lo scostamento è in passi da 50 kHz fino a 12,75 MHz;
// altrimenti si scrive la frequenza di trasmissione per esteso. In più qui un
// canale AM o C4FM (AMS / DN) resta tale se non viene messo in banda stretta,
// e resta lo squelch a subtono «inverso», che il programma non mostra.
func (f ftm300Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(m, i)
	if c == nil {
		r.SetRaw(img, ftm300o(m).empty)
		f.name(m, i).Fill(img, 0xFF)
		f.flag(m, i).Fill(img, 0xFF)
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
	tm := f.tmode(tt, rt)
	if tm < 0 {
		return fmt.Errorf("la radio non ha questa combinazione di toni (ammessi: subtono in trasmissione, lo stesso subtono nei due versi, lo stesso codice DCS nei due versi)")
	}
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	rx, ok := ftm300Put(c.Rx)
	if !ok || c.Rx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	tx, ok := ftm300Put(c.Tx)
	if !ok || c.Tx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
	}
	was := r.F("used").Bool(img)
	if !was {
		// canale nuovo: il modello di CHIRP, con subtono 88,5 Hz, codice 023 e scostamento di 600 kHz
		r.SetRaw(img, ftm300Proto)
		r.F("tone").SetInt(img, 8)
	}
	raw := r.Raw(img)
	oldSplit := raw[1]&0x0F == 4
	f150 := ftm300o(m).f150
	raw[0] |= 0x80 // in uso
	raw[0] &^= 0x20
	if !c.Scan {
		raw[0] |= 0x20
	}
	if f150 {
		// banda: 0 fino a 137 MHz, 1 fino a 174 MHz compresi, 2 fino a 400 MHz, 3 oltre
		raw[0] &^= 0x03
		switch {
		case c.Rx < 137000000:
		case c.Rx <= 174000000:
			raw[0] |= 1
		case c.Rx < 400000000:
			raw[0] |= 2
		default:
			raw[0] |= 3
		}
	} else {
		raw[0] |= 0x01
		raw[0] &^= 0x02
		if c.Rx >= 400000000 {
			raw[0] |= 0x02
		}
		raw[11] |= 0x0F
	}
	copy(raw[2:5], rx)
	copy(raw[6:9], []byte{0, 0, 0})
	dup := byte(0)
	switch d := c.Tx - c.Rx; {
	case d == 0:
		if oldSplit {
			raw[12], raw[13] = 0, 0
		}
	case d%50000 != 0 || d > ftm300MaxOff || d < -ftm300MaxOff:
		dup = 4
		copy(raw[6:9], tx)
		raw[12], raw[13] = 0, 0
	case d > 0:
		dup, raw[12], raw[13] = 3, byte(d/50000>>8), byte(d/50000)
	default:
		dup, raw[12], raw[13] = 2, byte(-d/50000>>8), byte(-d/50000)
	}
	raw[1] = raw[1]&0xF0 | dup
	// modo: stretta, oppure AM o C4FM se il canale lo era già
	am, digi := raw[1]&0x10 != 0, !f150 && (raw[1]&0x40 != 0 || raw[11]&0x40 != 0)
	raw[1] &^= 0x30
	switch {
	case c.Narrow:
		raw[1] |= 0x20
		digi = false
	case am:
		raw[1] |= 0x10
		digi = false
	}
	if digi {
		// AMS oppure solo digitale (DN), mai tutti e due
		raw[11] &^= 0x40
		if raw[1]&0x40 == 0 {
			raw[11] |= 0x40
		}
	} else if !f150 {
		raw[1] &^= 0x40
		raw[11] &^= 0x40
	}
	if f150 {
		// FTM-150 (CHIRP dal 12/2026): ogni scrittura riparte dal canale modello;
		// del canale di prima restano passo, gruppo (M-GRP), «clock shift», «PR
		// FREQ», subtono, codice e potenza se validi; i bit senza significato noto
		// tornano a zero
		raw[0] &^= 0x50
		raw[1] &^= 0xC0
		if raw[5]&0x0F > 9 {
			raw[5] &= 0xF0
		}
		if raw[5]>>4 > 6 {
			raw[5] &= 0x0F
		}
		if raw[9]>>6 > 2 {
			raw[9] &= 0x3F
		}
		if int(raw[9]&0x3F) >= len(chirpTones) {
			raw[9] = raw[9]&0xC0 | 8
		}
		if int(raw[10]&0x7F) >= len(dtcsCodes) {
			raw[10] &= 0x80
		}
		raw[11] &= 0x1F
		if raw[11] < 3 || raw[11] > 30 {
			raw[11] = 0x0F
		}
		raw[14], raw[15] = 0, 0
	}
	r.SetRaw(img, raw)
	// restano lo squelch a subtono inverso (3) se non si chiede un tono e, sulla
	// FTM-150E, «PR FREQ» e «PAGER» (5 e 6), come in CHIRP
	if old := r.F("tone_mode").Int(img); !(tm == 0 && old == 3) && !(f150 && (old == 5 || old == 6)) {
		r.F("tone_mode").SetInt(img, tm)
	}
	switch tt.Mode {
	case "Tone":
		r.F("tone").SetInt(img, int64(icomIndex(chirpTones, tt.Hz10)))
	case "DTCS":
		r.F("dcs").SetInt(img, int64(icomIndex(dtcsCodes, tt.Code)))
	}
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	name := []byte(m.cleanName(c.Name))
	if len(name) > m.NameMax {
		name = name[:m.NameMax]
	}
	name = bytes.TrimRight(name, " ")
	f.name(m, i).SetRaw(img, append(append([]byte{}, name...), bytes.Repeat([]byte{0xFF}, 16-len(name))...))
	if len(name) > 0 {
		f.flag(m, i).Fill(img, 0)
	} else {
		f.flag(m, i).Fill(img, 0xFF)
	}
	return nil
}

// ftm300Addrs: indirizzi dei pacchetti nell'ordine della copia; il secondo
// valore è la posizione nel file (-1 per il pacchetto di fine)
func ftm300Addrs() (out [][2]int) {
	for a := 0; a < 0x10000; a += 128 {
		if a != 0x0080 && a != 0x0400 {
			out = append(out, [2]int{a, a})
		}
	}
	for a := 0; a < 0x8000; a += 128 {
		out = append(out, [2]int{a, 0x10000 + a})
	}
	return append(out, [2]int{0xFFFD, 0x0080}, [2]int{0xFFFE, -1})
}

func (f ftm300Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	addrs := ftm300Addrs()
	total := len(addrs) * 128
	prog(0, total, "In attesa della radio: avvia l'invio sulla radio…")
	img := make([]byte, ftm300Size)
	for k, idle := 0, 0; k < len(addrs); {
		fr := readUpTo(ctx, s.p, 131, ftm300Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(fr) == 0 {
			// come CHIRP: trenta secondi per avviare l'invio sulla radio
			if idle++; k > 0 || idle >= 30 {
				if k > 0 {
					return nil, "", rErr("lettura incompleta: %d byte su %d", k*128, total)
				}
				return nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "«OK»"))
			}
			continue
		}
		if len(fr) != 131 {
			return nil, "", rErr("lettura incompleta: %d byte su %d", k*128, total)
		}
		if ftm350Sum(fr[:130]) != fr[130] {
			return nil, "", rErr("somma di controllo errata: ripeti la lettura")
		}
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		if k == 0 && string(fr[2:7]) != ftm300o(m).model {
			return nil, "", rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(fr[2:8]), m.Name)
		}
		if a := int(fr[0])<<8 | int(fr[1]); a != addrs[k][0] {
			return nil, "", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("0x%04X", a))
		}
		if d := addrs[k][1]; d >= 0 {
			copy(img[d:], fr[2:130])
		}
		k++
		prog(k*128, total, "Lettura…")
	}
	if ftm300o(m).f150 {
		// come CHIRP (e il programma del costruttore): la somma del file, che sul cavo passa a zero
		img[0x7F] = ftm350Sum(img[:0x7F])
	}
	prog(total, total, "Lettura completata")
	return img, "", nil
}

func (f ftm300Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	addrs := ftm300Addrs()
	total := len(addrs) * 128
	if ftm300o(m).f150 {
		img = append([]byte{}, img...)
		img[0x7F] = 0
	}
	prog(0, total, "Collegamento con la radio…")
	for k, z := range addrs {
		fr := []byte{byte(z[0] >> 8), byte(z[0])}
		if z[1] >= 0 {
			fr = append(fr, img[z[1]:z[1]+128]...)
		} else {
			fr = append(fr, make([]byte, 128)...)
		}
		fr = append(fr, ftm350Sum(fr))
		// come CHIRP: il primo pacchetto si ripete ogni secondo, fino a trenta volte
		tries := 1
		if k == 0 {
			tries = 30
		}
		var ack []byte
		for ; tries > 0 && len(ack) == 0; tries-- {
			if err := s.send(fr); err != nil {
				return "", err
			}
			ack = readUpTo(ctx, s.p, 1, ftm300Wait)
			if ctx.Err() != nil {
				return "", errCancelled
			}
		}
		switch {
		case len(ack) == 0 && k == 0:
			return "", genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "«OK»"))
		case len(ack) == 0 || ack[0] != 0x06:
			return "", rErr("la radio non ha accettato il blocco 0x%04X", z[0])
		}
		prog((k+1)*128, total, "Scrittura…")
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
