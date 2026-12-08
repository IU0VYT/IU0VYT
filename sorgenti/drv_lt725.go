// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// lt725uv.py (4.56).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.56 (punto 5): veicolari a due bande Luiton LT-725UV, Baojie BJ-218
// (venduta anche come Zastone BJ-218 e Hesenate BJ-218) e Baojie BJ-318, con
// il driver di CHIRP. Due liste di 128 canali da 24 byte (banda superiore del
// visore a 0x0400, banda inferiore a 0x1000), qui una dopo l'altra in una
// lista sola di 256. Frequenze in unità da 10 Hz (FF FF FF FF in trasmissione
// = solo ricezione), toni in 14 bit (subtono in decimi di Hz, codice DCS in
// cifre decimali; 0x3FFF = nessuno), potenza alta o bassa, banda larga o
// stretta, nome di 7 caratteri con la lunghezza in un byte a parte.
//
// Collegamento a 19200 baud: «PROM_LIN» → 06. Lettura «READ» + indirizzo +
// lunghezza (0x40) → 0x40 byte; scrittura «WRIE» + indirizzo + lunghezza +
// dati → 06; alla fine «EXIT». Si legge e si scrive tutta la memoria
// (0x1C00 byte). L'immagine di prova di CHIRP ha in coda 8 byte con la sigla
// del modello: qui l'immagine letta dalla radio li ha sempre.

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type lt725Fam struct{}

const lt725Format = `
#seekto 0x0200;
struct {
  u8  init_bank; // determines which VFO is primary A or B
  u8  volume;    // not used BJ-318, band volume is controlled vfo u8 bvol
  u16 fm_freq;   // not used BJ-318, freq is controlled hello_lims u16 fm_318
  u8  wtled;     // not used BJ-318
  u8  rxled;     // not used BJ-318
  u8  txled;     // not used BJ-318
  u8  ledsw;
  u8  beep;
  u8  ring;
  u8  bcl;
  u8  tot;
  u16 sig_freq;
  u16 dtmf_txms;
  u8  init_sql;  // not used BJ-318, band squelch is controlled vfo u8 sql
  u8  rptr_mode;
} settings;

#seekto 0x0240;
struct {
  u8  dtmf1_cnt;
  u8  dtmf1[7];
  u8  dtmf2_cnt;
  u8  dtmf2[7];
  u8  dtmf3_cnt;
  u8  dtmf3[7];
  u8  dtmf4_cnt;
  u8  dtmf4[7];
  u8  dtmf5_cnt;
  u8  dtmf5[7];
  u8  dtmf6_cnt;
  u8  dtmf6[7];
  u8  dtmf7_cnt;
  u8  dtmf7[7];
  u8  dtmf8_cnt;
  u8  dtmf8[7];
} dtmf_tab;

#seekto 0x0280;
struct {
  u8  native_id_cnt;
  u8  native_id_code[7];
  u8  master_id_cnt;
  u8  master_id_code[7];
  u8  alarm_cnt;
  u8  alarm_code[5];
  u8  id_disp_cnt;
  u8  id_disp_code[5];
  u8  revive_cnt;
  u8  revive_code[5];
  u8  stun_cnt;
  u8  stun_code[5];
  u8  kill_cnt;
  u8  kill_code[5];
  u8  monitor_cnt;
  u8  monitor_code[5];
  u8  state_now;
} codes;

#seekto 0x02d0;
struct {
  u8  hello1_cnt;    // not used in BJ-318, is set in memory map
  char  hello1[7];   // not used in BJ-318, is set in memory map
  u8  hello2_cnt;    // not used in BJ-318, is set in memory map
  char  hello2[7];   // not used in BJ-318, is set in memory map
  u32  vhf_low;
  u32  vhf_high;
  u32  uhf_low;
  u32  uhf_high;
  u8  lims_on;       // first byte @ at address 0x02f0;
  u8 unknown_1;      // use in BJ-318 unknown
  u8 lang;           // BJ-318 Display language
                     // 02 = English 00 and 01 are Asian
  u8 up_scr_color;   // BJ-318 upper screen character color
  u8 dn_scr_color;   // BJ-318 lower screen character color
                     // purple=00, red=01, emerald=02, blue=03,
                     // sky_blue=04, black=05, brown=06, yellow=07 required
                     // hex values for color
                     // Note   sky_blue and black look the same on the
                     // BJ-318 screen
  u16 fm_318;        // FM stored Frequency in BJ-318
} hello_lims;

struct vfo {
  u8  frq_chn_mode;
  u8  chan_num;
  u32 rxfreq;
  u16 is_rxdigtone:1,
      rxdtcs_pol:1,
      rx_tone:14;
  u8  rx_mode;
  u8  unknown_ff;
  u16 is_txdigtone:1,
      txdtcs_pol:1,
      tx_tone:14;
  u8  launch_sig;
  u8  tx_end_sig;
  u8  bpower;        // sets power Hi=02h, Medium=01h, Low=00
                     // sets power for entire vfo band
  u8  fm_bw;
  u8  cmp_nder;
  u8  scrm_blr;
  u8  shift;
  u32 offset;
  u16 step;
  u8  sql;           // squelch for entire vfo band
                     // integer values 0 (low) to 9 (high)
  u8  bvol;          // sets volume for vfo band
                     // integer values 0  (low) TO 15 (high)
};

#seekto 0x0300;
struct {
  struct vfo vfoa;
} upper;

#seekto 0x0380;
struct {
  struct vfo vfob;
} lower;

struct mem {
  u32 rxfreq;
  u16 is_rxdigtone:1,
      rxdtcs_pol:1,
      rxtone:14;
  u8  recvmode;
  u32 txfreq;
  u16 is_txdigtone:1,
      txdtcs_pol:1,
      txtone:14;
  u8  botsignal;
  u8  eotsignal;
  u8  power:1,            // binary value for
                          // individual channel power
                          // set to "High" or "Low"
                          // BJ-318 band power overrides any
                          // individual channel power setting
      wide:1,
      compander:1,
      scrambler:1,
      unknown:4;
  u8  namelen;
  u8  name[7];
};

#seekto 0x0400;
struct mem upper_memory[128];

#seekto 0x1000;
struct mem lower_memory[128];

#seekto 0x1C00;
struct {
  char  mod_num[6];
} mod_id;
`

const (
	lt725Size  = 0x1C00
	lt725Block = 0x40
	lt725Side  = 128
)

var (
	lt725Mem  = bwMust(lt725Format)
	lt725Wait = 2 * time.Second
	// codici DCS: quelli di CHIRP più il 645
	lt725DCS = func() []int {
		out := []int{}
		for _, c := range dtcsCodes {
			if c > 645 && (len(out) == 0 || out[len(out)-1] < 645) {
				out = append(out, 645)
			}
			out = append(out, c)
		}
		return out
	}()
)

const lt725Charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz1234567890`{|}!\"#$%&'()*+,-./:;<=>?@[]^_"

func init() {
	reg := func(id, vendor, model, cls string, hi float64) {
		genRegister(&genModel{ID: id, Vendor: vendor, Model: model, RClass: cls, Name: vendor + " " + model,
			Slots: 2 * lt725Side, First: 1, NameMax: 7, Charset: lt725Charset,
			Powers: []genPower{{"Bassa 5 W", 5, 2}, {fmt.Sprintf("Alta %.0f W", hi), hi, 0}},
			Bands:  []band{{136000000, 176000000}, {400000000, 490000000}},
			Narrow: true, DCS: lt725DCS, Baud: 19200, Fam: lt725Fam{},
			Notes: icmobSlots(256, 1, 256, 7) + "Veicolare a due bande: i canali 1-128 sono quelli della banda superiore del visore, 129-256 quelli della banda inferiore. " +
				"Spegni la radio, collega il cavo di programmazione e riaccendila. La radio ignora la potenza scritta nei singoli canali: vale quella scelta sulla radio per tutta la banda. " + chirpSimNote})
	}
	reg("lt-725uv", "LUITON", "LT-725UV", "LT725UV", 30)
	reg("bj-218", "Baojie", "BJ-218", "Baojie218", 30)
	reg("bj-318", "Baojie", "BJ-318", "Baojie318", 25)
}

func (lt725Fam) layout(m *genModel) *bwEl { return lt725Mem }

func (lt725Fam) rec(i int) *bwEl {
	if i < lt725Side {
		return lt725Mem.F("upper_memory").I(i)
	}
	return lt725Mem.F("lower_memory").I(i - lt725Side)
}

func (f lt725Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f lt725Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
	}
}

// Match: la memoria, con o senza gli 8 byte della sigla in coda. Le tre
// radio hanno la stessa memoria: la scheda la sceglie l'utente.
func (lt725Fam) Match(m *genModel, img []byte) bool {
	return len(img) == lt725Size || len(img) == lt725Size+8
}

// lt725Tail: gli 8 byte della sigla del modello in coda all'immagine
func lt725Tail(m *genModel) []byte {
	return []byte(fmt.Sprintf("%-8s", m.Model))
}

// noIdent: veicolare (il saluto non dice il modello: la scheda si sceglie a mano)
func (lt725Fam) noIdent() {}

func (lt725Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(chirpTones, g.Hz10) < 0 {
			return false
		}
		if g.Mode == "DTCS" && icomIndex(lt725DCS, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (lt725Fam) fitBySet() {}

// lt725Bcd: codice DCS scritto in cifre decimali (0x0754 = 754); -1 se non lo è
func lt725Bcd(v int) int {
	out, mul := 0, 1
	for ; v > 0; v >>= 4 {
		if v&0xF > 9 {
			return -1
		}
		out += (v & 0xF) * mul
		mul *= 10
	}
	return out
}

func (f lt725Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if r.Raw(img)[0] == 0xFF {
		return nil
	}
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Scan: true}
	c.Tx = c.Rx
	if tx := r.F("txfreq").Int(img); tx == 0xFFFFFFFF {
		c.TxOff = true
	} else {
		c.Tx = tx * 10
	}
	tone := func(dig, pol, val string) string {
		v := int(r.F(val).Int(img))
		switch {
		case v == 0x3FFF:
			return ""
		case !r.F(dig).Bool(img):
			return fmtTone(v)
		}
		code := lt725Bcd(v)
		if code < 0 {
			return ""
		}
		if r.F(pol).Bool(img) {
			return fmt.Sprintf("D%03dI", code)
		}
		return fmt.Sprintf("D%03dN", code)
	}
	c.TxTone = tone("is_txdigtone", "txdtcs_pol", "txtone")
	c.RxTone = tone("is_rxdigtone", "rxdtcs_pol", "rxtone")
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Narrow = !r.F("wide").Bool(img)
	name := r.F("name").Raw(img)
	if n := int(r.F("namelen").Int(img)); n < len(name) {
		name = name[:n]
	}
	c.Name = pyName(name, false)
	return c
}

func (f lt725Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
		r.F("namelen").SetInt(img, 0)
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
	if c.Rx%10 != 0 || c.Rx <= 0 || c.Tx%10 != 0 || c.Tx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// da qui in poi nessun errore. Come CHIRP: il canale riparte da capo e
	// tiene, se c'era già, le voci che qui non si vedono (modo di ricezione,
	// segnalazioni, compander, scrambler)
	keep := map[string]int64{"recvmode": 0xFF, "botsignal": 0xFF, "eotsignal": 0xFF, "compander": 0, "scrambler": 0}
	if r.Raw(img)[0] != 0xFF {
		for k := range keep {
			if keep[k] = r.F(k).Int(img); keep[k] == 0xFF {
				keep[k] = 0
			}
		}
	}
	r.Fill(img, 0xFF)
	for _, k := range []string{"power", "wide", "compander", "scrambler", "unknown"} {
		r.F(k).SetInt(img, 0)
	}
	for k, v := range keep {
		r.F(k).SetInt(img, v)
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	if len(name) > 7 {
		name = strings.TrimRight(name[:7], " ")
	}
	r.F("namelen").SetInt(img, int64(len(name)))
	raw := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
	copy(raw, name)
	r.F("name").SetRaw(img, raw)
	tone := func(g genTone, dig, pol, val string) {
		switch g.Mode {
		case "Tone":
			r.F(dig).SetInt(img, 0)
			r.F(pol).SetInt(img, 0)
			r.F(val).SetInt(img, int64(g.Hz10))
		case "DTCS":
			bcd := int64(g.Code/100)<<8 | int64(g.Code/10%10)<<4 | int64(g.Code%10)
			r.F(dig).SetInt(img, 1)
			r.F(pol).SetBool(img, g.Inv)
			r.F(val).SetInt(img, bcd)
		default:
			r.F(dig).SetInt(img, 1)
			r.F(pol).SetInt(img, 1)
			r.F(val).SetInt(img, 0x3FFF)
		}
	}
	tone(t, "is_txdigtone", "txdtcs_pol", "txtone")
	tone(rt, "is_rxdigtone", "rxdtcs_pol", "rxtone")
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("wide").SetBool(img, !c.Narrow)
	return nil
}

func lt725Cmd(cmd string, addr, n int) []byte {
	return append([]byte(cmd), byte(addr>>8), byte(addr), byte(n>>8), byte(n))
}

func (s *rawSess) lt725Enter() error {
	if err := s.send([]byte("PROM_LIN")); err != nil {
		return err
	}
	ack := readUpTo(s.ctx, s.p, 1, lt725Wait)
	switch {
	case s.ctx.Err() != nil:
		return errCancelled
	case len(ack) == 0:
		return genFail("Collegamento", rErr("la radio non risponde"))
	case ack[0] != 0x06:
		s.send([]byte("EXIT"))
		return genFail("Collegamento", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%02X", ack[0])))
	}
	return nil
}

func (f lt725Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, lt725Size, "Collegamento con la radio…")
	if err := s.lt725Enter(); err != nil {
		return nil, "", err
	}
	img := make([]byte, 0, lt725Size+8)
	for a := 0; a < lt725Size; a += lt725Block {
		if err := s.send(lt725Cmd("READ", a, lt725Block)); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, lt725Block, lt725Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != lt725Block {
			s.send([]byte("EXIT"))
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(img)+len(b), lt725Size)
		}
		img = append(img, b...)
		prog(len(img), lt725Size, "Lettura…")
	}
	if err := s.send([]byte("EXIT")); err != nil {
		return nil, "", err
	}
	prog(lt725Size, lt725Size, "Lettura completata")
	return append(img, lt725Tail(m)...), "", nil
}

func (f lt725Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, lt725Size, "Collegamento con la radio…")
	if err := s.lt725Enter(); err != nil {
		return "", err
	}
	for a := 0; a < lt725Size; a += lt725Block {
		if err := s.send(append(lt725Cmd("WRIE", a, lt725Block), img[a:a+lt725Block]...)); err != nil {
			return "", err
		}
		ack := readUpTo(ctx, s.p, 1, lt725Wait)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		if len(ack) == 0 || ack[0] != 0x06 {
			s.send([]byte("EXIT"))
			return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
		prog(a+lt725Block, lt725Size, "Scrittura…")
	}
	if err := s.send([]byte("EXIT")); err != nil {
		return "", err
	}
	prog(lt725Size, lt725Size, "Scrittura completata")
	return "", nil
}

// chirpCloneFix: differenza voluta con CHIRP nell'immagine letta. CHIRP salva
// i soli 0x1C00 byte della memoria (e poi non riconosce più il file senza i
// suoi dati in coda); qui l'immagine ha sempre gli 8 byte della sigla.
func (lt725Fam) chirpCloneFix(m *genModel, ref []byte) []byte {
	if len(ref) == lt725Size {
		return append(append([]byte{}, ref...), lt725Tail(m)...)
	}
	return ref
}
