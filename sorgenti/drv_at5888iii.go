// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// anytone_iii.py (4.57).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.57 (punto 5): veicolare AnyTone AT-5888UV III, con il driver di CHIRP.
// Stesso collegamento della famiglia AnyTone 778UV (drv_at778.go): «PROGRAM» →
// «QX» 06, 02 → 16 byte che cominciano con «I588UVP», blocchi da 16 byte, «END».
// Memoria di 32768 byte: un byte per canale a 0x0100 (0x80 solo lato sinistro,
// 0x40 canale vuoto, 0x30 salto della scansione, 0x0F gruppo), 750 canali da
// 32 byte a 0x2000, poi 10 canali «limite» e, a 0x0540, 24 canali «hyper», che
// qui non si toccano. Come CHIRP: dopo il blocco 0x03F0 i blocchi dei canali
// vuoti e delle zone sconosciute non si leggono (restano a zero) e non si
// scrivono; i primi 256 byte non si scrivono mai.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

type at5888iiiFam struct{}

const at5888iiiFormat = `
struct flag {                   // Flags about a channel
  u8 left_only:1,    // Channel is 1.25m or AM (meaning left side only)
     unused:1,          // Unused flag
     scan:2,            // chirp_common.SKIP_VALUES
     group:4;           // [A-J, Off]
};

#seekto 0x0020;                 // Read Only
struct {
  u8 unknown1[16];
  u8 unknown2[16];
  char modellike[14];
  u8 unknown3[2];
  char serial[16];
  u8 zeros16[16];
  char date[16];
  u8 zeros128[128];
} oem_info;

struct flag chan_flags[750]; // Channel flags
struct flag limit_flags[10]; // Limit channel flags
//u8 effs8[8];

struct memory {
    bbcd freq[5];           // rx freq
    bbcd offset[3];         // tx offset from rx / 100
    u8 unknown1:4,
       tune_step:4;         // [2.5k, 5k, 6.25k, 8.33k, 10k,
                            //  12.5k, 15k, 20k, 25k, 30k]
    u8 rxdcsextra:1,        // use with rxcode for index of rx DCS to use
       txdcsextra:1,        // use with txcode for index of tx DCS to use
       rxdcsinv:1,          // inverse DCS rx polarity
       txdcsinv:1,          // inverse DCS tx polarity
       channel_width:2,     // [25 kHz, 20 kHz, 12.5 kHz]
       rev:1,               // reverse the tx and rx frequencies & tones
       txoff:1;             // prevent tx
    u8 talkaround:1,        // Use the rx freq & tone when transmitting
       compander:1,
       unknown2:1,
       is_am:1,             // modulation is AM
       power:2,             // [High, Mid1, Mid2, Low]
       duplex:2;            // ['', -, +, off]
    u8 dtmf_enc_num:4,      // zero-based DTMF slot to use for optional
                            // signalling (when optsig = DTMF)
       rxtmode:2,           // ['', Tone, DTCS]
       txtmode:2;           // ['', Tone, DTCS]
    u8 unknown3:2,
       txtone:6;            // TONES[0..50] & 51=custom
    u8 unknown4:2,
       rxtone:6;            // TONES[0..50] & 51=custom
    u8 txcode;              // use with txdcsextra for index of tx DCS to use
    u8 rxcode;              // use with rxdcsextra for index of rx DCS to use
    u8 unknown5:2,
       pttid:2,             // [Off, Begin, End, Begin&End]
       unknown6:2,
       bclo:2;              // [Off, Repeater, Busy]
    u8 unknown7:6,
       band:2;              // [2m, 1-1/4m, 350+ MHz, 70cm]
    u8 unknown8:5,
       sql_mode:3;          // [Carrier, CTCSS/DCS Tones, Opt Sig Only,
                            //  Tones & Opt Sig, Tones or Opt Sig]
                            // Implemented in GUI as a combination of rxmode
                            // and opt sig squelch list OPT_SIG_SQL
    u8 unknown9:6,
       optsig:2;            // [Off, DTMF, 2Tone, 5Tone]
    u8 unknown10:3,
       twotone:5;           // zero-based 2-tone slot to use for optional
                            // signalling (when optsig = 2Tone)
    u8 unknown11:1,
       fivetone:7;          // zero-based 5-tone slot to use for optional
                            // signalling (when optsig = 5Tone)
    u8 unknown12:4,
       scramble:4;          // [Off, 1 ... 9, Define 1, Define 2]
    char name[7];
    ul16 custtone;          // custom ctcss tone (%5.1f) * 10
};

struct DTMF12p3 {
  u8 dtmf[12];              // Each nibble is a DTMF code [0-9A-D*#]
  u8 num_tones;             // Quantity of nibbles/digits in above
  u8 unknown3[3];
};

struct DTMF7 {
  u8 dtmf[7];               // Each nibble is a DTMF code [0-9A-D*#]
  u8 num_tones;             // Quantity of nibbles/digits in above
};

#seekto 0x0400;                 // DTMF slots
struct DTMF12p3 dtmf_encodings[16];

//#seekto 0x0500;
//u8 unknown[64];

#seekto 0x0540;                 // Hyper channels (12 x 2)
struct memory hyper_channels[24];

struct {
  u8 unknown1:6,
     display:2;             // Display Mode: [freq, chan, name]
  u8 unknown2:3,
     sql_left:5;            // Left Squelch Level: 1..20
  u8 unknown3:3,
     sql_right:5;           // Right Squelch Level: 1..20
  u8 unknown4;
  u8 unknown5:6,
     scan_tot:2;            // Scan Pause Time: [TO, CO, SE]
  u8 unknown6:7,
     scan_mode:1;           // Scan Mode: [MEM, MSM(Pri Scan)]
  u8 bg_red;                // Background color red intensity
                            // 0-x1f displayed as 1-32d
  u8 bg_green;              // Background color green intensity
  u8 bg_blue;               // Background color blue intensity
  u8 unknown7:5,
     tbst_freq:3;           // TBST Freq [Off, 1750, 2100, 1000, 1450] Hz
  u8 unknown8:3,
     ptt_tot:5;             // Talk Timeout Timer: [Off, 1..30] minutes
  u8 unknown9:6,
     ptt_lockout:2;         // PTT Key Lock: [Off, Right, Left, Both]
  u8 unknown10:3,
     apo:5;                 // Auto Power Off: [Off, 1..18] * 30 minutes
  u8 unknown11:3,
     key_bright:5;          // Key Light Level: [00-1e] := [1-32]
  u8 long_key_time;         // Long Key Time: # seconds * 100,
                            // so 100 := 1.0 sec, 250 := 2.5 sec
  u8 unknown12:6,
     deputy_mute:2;         // Mute the Deputy channel (sub band) when
                            // primary is doing this: [Off, Tx, Rx, Tx & Rx]
  //#seekto 0x0850;
  u8 disp_chan_lock:1,      // Display Channel Lock when display=1(Chan)
     unknown13:1,
     keypad_lock:1,         // Lock the keypad
     beep_hi:1,             // 0=low 1=high volume
     no_init:1,             // Prohibit initialization: 0=no 1=yes
     unknown14:3;
  u8 unknown15:2,
     clk_shift:1,           // CLK Shift: 0=off 1=on
     ext_spk_on:1,          // Enable the external speaker
     alt_key_mode:1,        // Use Alt Keypad Mode: 0=off 1=on
     beep_on:1,             // Enable beep
     no_tone_elim_tail:1,   // Elim squelch tail when no CTCSS/DCS signaling
     sql_key_mode:1;        // SQL Key Function: [Momentary, Toggle]
  u8 unknown16:5,
     dtmf_preload_time:3;   // DTMF encode preload time:
                            // [100, 300, 500, 800, 1000] ms
  u8 unknown17:5,
     dtmf_speed:3;          // DTMF transmit time/speed:
                            // [30, 50, 80, 100, 150, 200, 250] ms
  u8 unknown19:6,
     tail_elim_type:2;      // Tail Eliminator Type: [Off, 120, 180] degrees
  u8 unknown20:3,
     key_a_func:5;          // Programmable key A function [0-19]:
                            // [Off, DUP, ... Bandwidth, Talk Around]
  u8 unknown21:3,
     key_b_func:5;          // Programmable key B function
  u8 unknown22:3,
     key_c_func:5;          // Programmable key C function
  u8 unknown23:3,
     key_d_func:5;          // Programmable key D function
  u8 unknown24:7,
     boot_pw_on:1;          // Use boot password (verify password is set!)
  u8 unknown25:5,
     rfsql_left:3;          // Left RF Squelch Level:
                            // [Off, S-2, S-5, S-9, FULL]
  u8 unknown26:5,
     rfsql_right:3;         // Right RF Squelch Level
  u8 scramble1[2];          // Scramble code #1 (unknown encoding)
  u8 scramble2[2];          // Scramble code #2 (unknown encoding)

  //#seekto 0x0860 & 0x0880
  struct {
    u8 unknown1;
    u8 unknown2:6,
       left_mode:2;         // [VFO, Channel, Home]
    u8 unknown3:6,
       right_mode:2;        // [VFO, Channel, Home]
    u8 unknown4:6,
       sub_display:2;       // [Freq, DC IN, Off]
    ul16 left_channel;      // Zero-based chan number
    ul16 right_channel;     // Zero-based chan number
    u8 unknown5;
    u8 unknown6:6,
       spkr_mode:2;         // Hand/Main [Off/On, On/On, On/Off]
    u8 unknown7:6,
       left_vfo_band:2;     // [108, 220, 350, 400] MHz
    u8 unknown8:7,
       right_vfo_band:1;    // [136, 400] MHz
    u8 unknown9;
    u8 unknown10:1,
       vfo_tracked:1,
       auto_hyper_save:1,
       auto_rpt_shift:1,
       auto_am:1,
       main:1,              // [Left, Right]
       vfo_band_edge:1,
       unknown11:1;
    u8 unknown12;
    u8 unknown13;
    //#seekto 0x0870 & 0x0890
    u8 unknown14:4,
       left_work_bank:4;    // [A - J, Off]
    u8 unknown15:7,
       left_bank_mode:1;    // [CH, Bank]
    u8 unknown16:7,
       left_bank_sw:1;      // [Off, On]
    u8 unknown17:4,
       right_work_bank:4;   // [A - J, Off]
    u8 unknown18:7,
       right_bank_mode:1;   // [CH, Bank]
    u8 unknown19:7,
       right_bank_sw:1;     // [Off, On]
    // This would be better than below:
    //   struct { u8 unknown:7, linked:1; } linkedBanks[10];
    // They would need to be in a sub-group of settings in the extras.
    // A-J (one byte each) 00 or 01
    u8 unknown20:7,
        link_bank_A:1;
    u8 unknown21:7,
        link_bank_B:1;
    u8 unknown22:7,
        link_bank_C:1;
    u8 unknown23:7,
        link_bank_D:1;
    u8 unknown24:7,
        link_bank_E:1;
    u8 unknown25:7,
        link_bank_F:1;
    u8 unknown26:7,
        link_bank_G:1;
    u8 unknown27:7,
        link_bank_H:1;
    u8 unknown28:7,
        link_bank_I:1;
    u8 unknown29:7,
        link_bank_J:1;
  } hyper_settings[2];

  //#seekto 0x08a0;
  char boot_password[7];    // Boot password
  u8 unknown30[9];

  //#seekto 0x08b0;
  u8 unknown31[16];

  //#seekto 0x08c0;
  u8 unknown32:4,
     dtmf_interval_char:4;  // DTMF interval character
  u8 dtmf_group_code;       // DTMF Group Code: 0a-0f,ff displayed as A-#,Off
  u8 unknown33:6,
     dtmf_dec_resp:2;       // DTMF Decoding Response:
                            // [None, Beep, Beep & Respond]
  u8 unknown34;
  u8 dtmf_first_dig_time;   // DTMF First digit time: 0..250 * 10 ms
  u8 dtmf_auto_rst_time;    // DTMF auto reset time: 0..250
                            // displayed as 0.0-25.0 in 0.1 increments sec
  u8 unknown35;
  u8 dtmf_self_id[3];       // DTMF Self ID: low nibble of each byte is a
                            // DTMF char, exactly 3 chars
  u8 unknown36;
  u8 unknown37;
  u8 unknown38;
  u8 unknown39:7,
     dtmf_sidetone_on:1;    // DTMF side tone enabled
  u8 dtmf_enc_delay;        // DTMF encode delay: 1..250 * 10 ms
  u8 dtmf_pttid_delay;      // DTMF PTT ID delay: 0,5-75
                            // shown as [Off,5-75] sec

  //#seekto 0x08d0;
  struct DTMF7 dtmf_kill;    // DTMF to remotely kill
  struct DTMF7 dtmf_stun;    // DTMF to remotely stun
} settings;

//#seekto 0x08e0;                   // 2 Tone settings - for future work
//struct {
//  ul16 calltone1;           // Call format 1st tone freq * 10
//  ul16 calltone2;           // Call format 2nd tone freq * 10
//                            // (or 00 00 for long tone version of 1st tone)
//  ul16 calltone1derived;    // some derived freq? calculated from 1st tone
//  ul16 calltone2derived;    // some derived freq? calculated from 2nd tone
//  u8 unknown1:6,
//     decode_resp:2;         // Decode response [None, Beep, Beep & Respond]
//  u8 tone1_dur;             // 1st tone duration * 10
//                            // shown as range(0.5, 10, 0.1) seconds
//  u8 tone2_dur;             // 2nd tone duration * 10
//                            // shown as range(0.5, 10, 0.1) seconds
//  u8 longtone_dur;          // Long tone duration * 10
//                            // shown as range(0.5, 10, 0.1) seconds
//  u8 gap_time;              // Gap time / 100
//                            // shown as range(0, 2000, 100) msec
//  u8 auto_rst_time;         // Auto reset time * 10
//                            // shown as range(0, 25, 0.1) sec
//  u8 unknown:7,
//     enc_sidetone;          // Encode side-tone 0=off 1=on
//  u8 unknown2:4,
//     call_format:4;         // Call format [A-B, A-C, A-D, B-A, B-C, B-D,
//                            //              C-A, C-B, C-D, D-A, D-B, D-C,
//                            //              Long A, Long B, Long C]
//                            // Be sure to change callTone1/2 and
//                            // callTone1/2derived when callFormat is changed
//  //#seekto 0x08f0;
//  u16 a_tone;               // A tone freq * 10
//  u16 b_tone;               // B tone freq * 10
//  u16 c_tone;               // C tone freq * 10
//  u16 d_tone;               // D tone freq * 10
//  u8 zeros[8];
//} twotone_settings;

//#seekto 0x0900;                 // Unknown all 0x00
//u8 zeros[512];

//#seekto 0x0b00;                 // 2 Tone memories (24 slots of 16 bytes)
//struct {
//  ul16 tone1derived;        // some derived freq? calculated from 1st tone
//  ul16 tone2derived;        // some derived freq? calculated from 2nd tone
//  ul16 tone1;               // 1st tone freq * 10
//  ul16 tone2;               // 2nd tone freq * 10
//  char name[7];             // Tone name (padded)
//  u8 zero;
//} twotone_slots[24];

//#seekto 0x0c80;                 // Unknown all 0x24
//u8 twentyfours[128];

//#seekto 0x0d00;                 // 5 Tone configs (100 slots of 32 bytes)
//u8 fivetones[3200];

#seekto 0x1980;                 // Communication  notes
struct {
    char call_id[5];         // Call ID (numeric, max 5 digits (x30-x39)
    u8 zeros[3];            // 0x00 * 3
} note_call_ids[100];
struct {
    char name[7];           // Names (ALPHAnumeric max 7 chars)
    char space;             // 0x20
} note_names[100];

//#seekto 0x1fc0;                 // Unknown all 0x00
//u8 zeros[64];

#seekto 0x2000;
struct memory channels[750];        // Normal channels (750 * 32 bytes)

//#seekto 0x7dc0;
struct memory limit_channels[10];   // Limit channels
                                    // (10 * 32 bytes: Five pair of lo/hi)

//#seekto 0x7f00;                 // Unknown
//u8 unknown[32];

#seekto 0x7f20;
struct DTMF12p3 dtmf_pttid_bot;   // DTMF PTT ID Start (BOT)
struct DTMF12p3 dtmf_pttid_eot;   // DTMF PTT ID End (EOT)

//#seekto 0x7f40;
//u8 unknown[64]

#seekto 0x7f80;                 // Emergency Information
struct {
  u8 unknown:6,
     mode:2;                // [Alarm, Transpond+Background,
                            //  Transpond+Alarm, Both]
  u8 unknown2:6,
     eni_type:2;            // [None, DTMF, 5Tone]
  u8 id;                    // When DTMF: [M1-M16], When 5Tone: 0-99
  u8 alarm_time;            // [1-255] seconds
  u8 tx_time;               // [0-255] seconds
  u8 rx_time;               // [0-255] seconds
  u8 unknown3:7,
     chan_select:1;         // [Assigned, Selected]
  ul16 channel;             // [0-749]
  u8 cycle;                 // [Continuous, 1-255]
} emergency;
u8 unknown9[6];

//#seekto 0x7f90;                 // Unknown
//u8 unknown[48]

#seekto 0x7fc0;                 // Welcome message
char welcome[7];
//u8 zeros[9];

//#seekto 0x7fd0;
//u8 unknown[48];
`

const (
	at3Size  = 0x8000
	at3Slots = 750
	at3Flags = 0x0100
	at3Mem   = 0x2000
	at3Lim   = 0x7DC0 // canali «limite»
	at3Ident = "I588UVP"
)

var (
	at3Layout = bwMust(at5888iiiFormat)
	// lato sinistro e lato destro della radio (estremi compresi)
	at3Left  = [][2]int64{{108000000, 180000000}, {220000000, 260000000}, {350000000, 399995000}, {400000000, 523000000}}
	at3Right = [][2]int64{{136000000, 174000000}, {400000000, 523000000}}
)

func init() {
	genRegister(&genModel{ID: "at-5888uviii", Vendor: "AnyTone", Model: "5888UVIII", RClass: "AnyTone5888UVIIIRadio", Name: "AnyTone AT-5888UV III",
		Slots: at3Slots, First: 1, NameMax: 7, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-",
		Powers: []genPower{{"Alta 50 W", 50, 0}, {"Media 25 W", 25, 1}, {"Bassa 10 W", 10, 2}, {"Minima 5 W", 5, 3}},
		Bands:  []band{{108000000, 180000000}, {220000000, 260000000}, {350000000, 399995000}, {400000000, 523000000}},
		Narrow: true, HasScan: true, DCS: dtcs512(), Baud: 9600, Fam: at5888iiiFam{},
		Notes: icmobSlots(750, 1, 750, 7) + "Veicolare: collega il cavo di programmazione, poi accendi la radio. " + chirpExpNote})
}

func (at5888iiiFam) layout(m *genModel) *bwEl { return at3Layout }
func (at5888iiiFam) rec(i int) *bwEl          { return at3Layout.F("channels").I(i) }

func (f at5888iiiFam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), img[at3Flags+i])
}

func (f at5888iiiFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	img[at3Flags+i] = raw[32]
}

func (at5888iiiFam) Match(m *genModel, img []byte) bool {
	return len(img) == at3Size && bytes.Contains(img[0x40:0x4D], []byte("588UVP"))
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (at5888iiiFam) noIdent() {}

// crossband: questa radio non ha «split»; uno scostamento qualsiasi è «+» o «−»
func (at5888iiiFam) crossband() bool { return true }

func (at5888iiiFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if _, _, _, err := at5888Tone(g); err != nil {
			return false
		}
	}
	return true
}
func (at5888iiiFam) fitBySet() {}

func (f at5888iiiFam) Get(m *genModel, img []byte, i int) *Chan {
	fl := img[at3Flags+i]
	if fl&0x40 != 0 {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img), Scan: fl>>4&3 != 1}
	off := r.F("offset").Int(img) * 100
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - off
	case 2:
		c.Tx = c.Rx + off
	}
	if r.F("txoff").Bool(img) || r.F("duplex").Int(img) == 3 {
		c.TxOff, c.Tx = true, c.Rx
	}
	c.Name = strings.TrimRight(pyName(r.F("name").Raw(img), false), " ")
	c.Narrow = r.F("channel_width").Int(img) == 2
	c.Power = m.Powers[r.F("power").Int(img)].Sem
	tone := func(mode, idx, code, extra, inv string) string {
		switch r.F(mode).Int(img) {
		case 1:
			v := int(r.F(idx).Int(img))
			if v >= len(at778Tones) { // 51 = subtono personalizzato: CHIRP mostra 88,5
				return "88.5"
			}
			return fmtTone(at778Tones[v])
		case 2:
			v := int(r.F(extra).Int(img))<<8 | int(r.F(code).Int(img))
			p := "N"
			if r.F(inv).Bool(img) {
				p = "I"
			}
			return fmt.Sprintf("D%d%d%d%s", v>>6&7, v>>3&7, v&7, p)
		}
		return ""
	}
	c.TxTone = tone("txtmode", "txtone", "txcode", "txdcsextra", "txdcsinv")
	// il tono in ricezione vale solo con lo squelch a toni
	if sq := r.F("sql_mode").Int(img); sq != 0 && sq != 2 {
		c.RxTone = tone("rxtmode", "rxtone", "rxcode", "rxdcsextra", "rxdcsinv")
	}
	return c
}

func at3In(f int64, bands [][2]int64) int {
	for k, b := range bands {
		if f >= b[0] && f <= b[1] {
			return k
		}
	}
	return -1
}

// Set scrive il canale come set_memory di CHIRP: il record riparte da zero e
// del canale di prima restano il passo, lo scostamento (in simplex) e le voci
// che CHIRP mostra fra le «extra» (inversione, compander, «talk around», PTT
// ID, blocco su canale occupato, segnalazioni, scrambler). In più qui restano
// l'AM (se la frequenza resta fra 108 e 180 MHz), il salto «P» della scansione
// e il subtono personalizzato quando il subtono non viene cambiato.
func (f at5888iiiFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	fl := &img[at3Flags+i]
	used := *fl&0x40 == 0
	if c == nil {
		r.Fill(img, 0)
		if !used {
			*fl &^= 0x30
		}
		*fl = *fl&0xB0 | 0x40 | 10 // vuoto, nessun gruppo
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
	tm, ti, tc, err := at5888Tone(tt)
	if err != nil {
		return err
	}
	rm, ri, rc, err := at5888Tone(rt)
	if err != nil {
		return err
	}
	d := c.Tx - c.Rx
	if c.TxOff {
		d = 0
	}
	if c.Rx <= 0 || at3In(c.Rx, at3Left) < 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if d%100 != 0 || d >= 100000000 || d <= -100000000 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Tx))
	}
	keep := map[string]int64{}
	var pskip, custT, custR bool
	if used {
		for _, k := range []string{"tune_step", "offset", "rev", "compander", "talkaround", "pttid", "bclo", "optsig",
			"dtmf_enc_num", "twotone", "fivetone", "scramble", "sql_mode", "is_am", "custtone"} {
			keep[k] = r.F(k).Int(img)
		}
		pskip = *fl>>4&3 == 2
		custT = r.F("txtmode").Int(img) == 1 && r.F("txtone").Int(img) == 51
		custR = r.F("rxtmode").Int(img) == 1 && r.F("rxtone").Int(img) == 51
	}
	am := keep["is_am"] != 0 && c.Rx <= at3Left[0][1]
	r.Fill(img, 0)
	r.F("freq").SetInt(img, c.Rx)
	r.F("band").SetInt(img, int64(at3In(c.Rx, at3Left)))
	r.F("tune_step").SetInt(img, keep["tune_step"])
	switch {
	case c.TxOff:
		r.F("txoff").SetBool(img, true)
	case d == 0:
		r.F("offset").SetInt(img, keep["offset"])
	case d > 0:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, d/100)
	default:
		r.F("duplex").SetInt(img, 1)
		r.F("offset").SetInt(img, -d/100)
	}
	r.F("name").SetRaw(img, []byte(fmt.Sprintf("%-7.7s", m.cleanName(c.Name))))
	switch {
	case am:
		r.F("is_am").SetInt(img, 1)
	case c.Narrow:
		r.F("channel_width").SetInt(img, 2)
	default:
		r.F("channel_width").SetInt(img, 1)
	}
	r.F("txtmode").SetInt(img, tm)
	r.F("rxtmode").SetInt(img, rm)
	r.F("txtone").SetInt(img, ti)
	r.F("rxtone").SetInt(img, ri)
	// subtono personalizzato: resta se il subtono mostrato (88,5 Hz) non è stato cambiato
	if custT && tt.Mode == "Tone" && tt.Hz10 == 885 {
		r.F("txtone").SetInt(img, 51)
		r.F("custtone").SetInt(img, keep["custtone"])
	}
	if custR && rt.Mode == "Tone" && rt.Hz10 == 885 {
		r.F("rxtone").SetInt(img, 51)
		r.F("custtone").SetInt(img, keep["custtone"])
	}
	r.F("txcode").SetInt(img, tc&0xFF)
	r.F("txdcsextra").SetInt(img, tc>>8)
	r.F("rxcode").SetInt(img, rc&0xFF)
	r.F("rxdcsextra").SetInt(img, rc>>8)
	r.F("txdcsinv").SetBool(img, tt.Mode == "DTCS" && tt.Inv)
	r.F("rxdcsinv").SetBool(img, rt.Mode == "DTCS" && rt.Inv)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	for _, k := range []string{"rev", "compander", "talkaround", "pttid", "bclo", "optsig", "dtmf_enc_num", "twotone", "fivetone", "scramble"} {
		r.F(k).SetInt(img, keep[k])
	}
	// squelch: a toni se c'è un tono in ricezione, altrimenti a portante; una
	// scelta «con segnalazione» del canale di prima resta
	sq := int64(0)
	if rm != 0 {
		sq = 1
	}
	if keep["sql_mode"] >= 2 && keep["sql_mode"] <= 4 {
		sq = keep["sql_mode"]
	}
	r.F("sql_mode").SetInt(img, sq)
	// byte del canale: in uso; solo lato sinistro se AM o fuori dalle gamme del
	// lato destro; il gruppo resta
	nf := *fl & 0x0F
	if am || at3In(c.Rx, at3Right) < 0 {
		nf |= 0x80
	}
	switch {
	case !c.Scan:
		nf |= 0x10
	case pskip:
		nf |= 0x20
	}
	*fl = nf
	return nil
}

// at3Send: come _should_send_addr di CHIRP (blocco da leggere o scrivere)
func at3Send(img []byte, a int) bool {
	switch {
	case a < 0x0100 || a >= 0x8000,
		a >= 0x0500 && a < 0x0540, a >= 0x08E0 && a < 0x1980, a >= 0x1FC0 && a < 0x2000,
		a >= 0x7F00 && a < 0x7F20, a >= 0x7F40 && a < 0x7F80, a >= 0x7F90 && a < 0x7FC0, a >= 0x7FD0:
		return false
	case a >= at3Mem && a < at3Lim:
		return img[at3Flags+(a-at3Mem)/32]&0x40 == 0
	case a >= at3Lim && a < 0x7F00:
		return img[at3Flags+at3Slots+(a-at3Lim)/32]&0x40 == 0
	}
	return true
}

func (s *rawSess) at3Enter(m *genModel) error {
	_ = s.p.Purge()
	b, err := s.at778Cmd([]byte("PROGRAM"), 3)
	switch {
	case err != nil:
		return err
	case len(b) == 0:
		return rErr("la radio non risponde")
	case !bytes.Equal(b, []byte{'Q', 'X', 0x06}):
		s.at778End()
		return rErr("risposta inattesa della radio")
	}
	v, err := s.at778Cmd([]byte{0x02}, 16)
	if err != nil {
		return err
	}
	if len(v) != 16 || v[15] != 0x06 {
		s.at778End()
		return rErr("risposta inattesa della radio")
	}
	if string(v[:7]) != at3Ident {
		s.at778End()
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(v[1:8]), m.Name)
	}
	return nil
}

func (f at5888iiiFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, at3Size, "Collegamento con la radio…")
	if err := s.at3Enter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, at3Size)
	for a := 0; a < at3Size; a += at778Block {
		prog(a, at3Size, "Lettura…")
		if a >= 0x0400 && !at3Send(data, a) {
			data = append(data, make([]byte, at778Block)...)
			continue
		}
		b, err := s.at778Read(a)
		if err != nil {
			s.at778End()
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	if err := s.at5888Finish(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(at3Size, at3Size, "Lettura completata")
	return data, "", nil
}

func (f at5888iiiFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, at3Size, "Collegamento con la radio…")
	if err := s.at3Enter(m); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a < at3Size; a += at778Block {
		if !at3Send(img, a) {
			continue
		}
		prog(a, at3Size, "Scrittura…")
		cmd := append([]byte{'W', byte(a >> 8), byte(a), at778Block}, img[a:a+at778Block]...)
		cmd = append(cmd, at778Sum(cmd[1:]), 0x06)
		b, err := s.at778Cmd(cmd, 1)
		if err != nil {
			return "", err
		}
		if len(b) != 1 || b[0] != 0x06 {
			s.at778End()
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	if err := s.at5888Finish(); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(at3Size, at3Size, "Scrittura completata")
	return "", nil
}
