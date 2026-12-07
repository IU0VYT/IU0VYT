// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: th9000.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Veicolari TYT TH-9000 (anche TH-9000D Plus), Luiton LT-580 e Retevis RT9000D
// (4.52, punto 5): protocollo e mappa del driver di CHIRP th9000.py.
//
// Collegamento a 9600 baud; il cavo rimanda l'eco di ogni byte inviato.
// Saluto: «PROGRA:» (TH-9000D Plus) fino a cinque volte, poi «PROGRAM» fino a
// cinque volte, finché la radio risponde «QX» 06. Poi 02 → 16 byte che
// contengono «TH-9000».
// Lettura, scrittura e fine come nella famiglia AnyTone AT-5888UV: blocchi da
// 16 byte con la somma, «END» alla fine (la radio può non rispondere).
// Memoria di 16384 byte; i primi 256 byte non si scrivono mai. 200 canali
// (0-199) da 32 byte a 0x2000; a 0x0100 un bit per canale «vuoto», a 0x0120
// un bit per canale «saltato dalla scansione»; a 0x0200 i limiti di frequenza
// della radio.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

const th9000Format = `
#seekto 0x0000;
struct {
   u8 unknown0000[16];
   char idhdr[16];
   u8 unknown0001[16];
} fidhdr;
#seekto 0x0100;
struct {
   bit c[8];
} csetflag[32];
struct {
   u8 unknown0100[7];
} ropt0100;
#seekto 0x0120;
struct {
   bit c[8];
} cskipflag[32];
struct {
   u8 unknown0120[7];
} ropt0120;
#seekto 0x01F0;
struct {
   u8 btn_p3;
   u8 btn_p4;
   u8 btn_p5;
   u8 btn_p1;
   u8 btn_p2;
   u8 btn_p3_long;
   u8 btn_p4_long;
   u8 btn_p5_long;
   u8 btn_p1_long;
   u8 btn_p2_long;
   u8 btn_p3_func;
   u8 btn_p4_func;
   u8 btn_p5_func;
   u8 btn_p1_func;
   u8 btn_p2_func;
   u8 unknown01FF;
} buttons;
#seekto 0x0200;
struct {
    bbcd txrangelow[4];
    bbcd txrangehi[4];
    bbcd rxrangelow[4];
    bbcd rxrangehi[4];
} freqrange;
#seekto 0x0210;
struct {
   u8 bootup_passwd[6];
   u8 unknown2010[10];
} ropt0210;
#seekto 0x0220;
struct {
   u8 display_mode;
   u8 vfo_mr;
   u8 unknown0220A;
   u8 squelch;
   u8 unknown0220B[2];
   u8 channel_lock;
   u8 unknown0220C;
   u8 bg_brightness;
   u8 unknown0220D;
   u8 bg_color;
   u8 tbst_freq;
   u8 timeout_timer;
   u8 unknown0220E;
   u8 auto_power_off;
   u8 voice_prompt;
   u8 unknown0230A:6,
      elim_sql_tail:1,
      sql_key_function:1;
   u8 unknown0230B[2];
   u8 unknown0230C:4,
      inhibit_init_ops:1,
      unknown0230D:1,
      inhibit_setup_bg_chk:1,
      unknown0230E:1;
   u8 tail_elim_type;
   u8 choose_tx_power;
   u8 unknown0230F[2];
   u8 bootup_passwd_flag;
   u8 unknown0230G[7];
} settings;
#seekto 0x03E0;
struct {
    char startname[7];
} slabel;
#seekto 0x2000;
struct {
  bbcd freq[4];
  bbcd offset[4];
  u8 unknown2000A:4,
     tuning_step:4;
  u8 rxdcsextra:1,
     txdcsextra:1,
     rxinv:1,
     txinv:1,
     channel_width:2,
     reverse:1,
     txoff:1;
  u8 talkaround:1,
     compander:1,
     unknown2000C:2,
     power:2,
     duplex:2;
  u8 unknown2000D:4,
     rxtmode:2,
     txtmode:2;
  u8 unknown2000E:2,
     txtone:6;
  u8 unknown2000F:2,
     rxtone:6;
  u8 txcode;
  u8 rxcode;
  u8 unknown2000G[3];
  char name[7];
  u8 unknown2000H:6,
     busychannellockout:2;
  u8 unknown2000I[4];
  u8 unknown2000J:7,
     scrambler:1;
} memory[200] ;
`

const (
	th9000Size    = 0x4000
	th9000Block   = 16
	th9000FirstWr = 0x0100
	th9000Range   = 0x0200
)

type th9000Fam struct{}

func init() {
	mk := func(id, vendor, model, rclass string, lo, hi int64) *genModel {
		return &genModel{ID: id, Vendor: vendor, Model: model, RClass: rclass, Name: vendor + " " + strings.ReplaceAll(model, "_", " "),
			Slots: 200, First: 0, NameMax: 7, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-",
			Powers: []genPower{{"Alta 65 W", 65, 0}, {"Media 25 W", 25, 1}, {"Bassa 10 W", 10, 2}},
			Bands:  []band{{lo, hi}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcs512(), Baud: 9600, Fam: th9000Fam{},
			Notes: "Veicolare: collega il cavo di programmazione, poi accendi la radio. 200 canali (0-199). Con una TH-9000 non " +
				"«Plus» il collegamento parte dopo circa cinque secondi: prima si prova il saluto della versione Plus. Passo, " +
				"compander, scrambler, inversione, «talk around» e blocco su canale occupato dei canali si conservano. " +
				"Driver di CHIRP (sperimentale), provato con una radio simulata: prima la sola lettura."}
	}
	genRegister(
		mk("tyt-th9000-144", "TYT", "TH9000_144", "Th9000144Radio", 136000000, 174000000),
		mk("tyt-th9000-220", "TYT", "TH9000_220", "Th9000220Radio", 220000000, 260000000),
		mk("tyt-th9000-440", "TYT", "TH9000_440", "Th9000440Radio", 400000000, 490000000),
		mk("lui-lt580-vhf", "LUITON", "LT-580_VHF", "Lt580VHFRadio", 136000000, 174000000),
		mk("lui-lt580-uhf", "LUITON", "LT-580_UHF", "Lt580UHFRadio", 400000000, 490000000),
		mk("rt-rt9000d-136", "Retevis", "RT9000D_136-174", "RT9000DVHFRadio", 136000000, 174000000),
		mk("rt-rt9000d-220", "Retevis", "RT9000D_220-260", "RT9000D220Radio", 220000000, 260000000),
		mk("rt-rt9000d-400", "Retevis", "RT9000D_400-490", "RT9000DUHFRadio", 400000000, 490000000),
		mk("rt-rt9000d-66", "Retevis", "RT9000D_66-88", "RT9000D6688Radio", 66000000, 88000000),
	)
}

func (th9000Fam) mem() *bwEl                 { return bwMust(th9000Format) }
func (f th9000Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f th9000Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

// i bit dei canali: a 0x0100 «vuoto», a 0x0120 «saltato»; il canale 0 è il bit
// più basso del primo byte
const (
	th9000Empty = 0x0100
	th9000SkipF = 0x0120
)

func th9000Bit(img []byte, base, i int) bool { return img[base+i/8]&(1<<(i%8)) != 0 }
func th9000SetBit(img []byte, base, i int, v bool) {
	if v {
		img[base+i/8] |= 1 << (i % 8)
	} else {
		img[base+i/8] &^= 1 << (i % 8)
	}
}

func (f th9000Fam) Rec(m *genModel, img []byte, i int) []byte {
	var fl byte
	if th9000Bit(img, th9000Empty, i) {
		fl |= 1
	}
	if th9000Bit(img, th9000SkipF, i) {
		fl |= 2
	}
	return append(append([]byte{}, f.rec(i).Raw(img)...), fl)
}

func (f th9000Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	th9000SetBit(img, th9000Empty, i, raw[32]&1 != 0)
	th9000SetBit(img, th9000SkipF, i, raw[32]&2 != 0)
}

// th9000MHz: limite di frequenza scritto nella radio (centinaia, decine e unità di MHz)
func th9000MHz(img []byte, p int) int64 {
	return int64(img[p])*100 + int64(img[p+1]>>4)*10 + int64(img[p+1]&15)
}

// Match: la dimensione e i limiti di frequenza della radio dentro la gamma del modello
func (f th9000Fam) Match(m *genModel, img []byte) bool {
	if len(img) != th9000Size {
		return false
	}
	lo, hi := m.Bands[0].Lo/1000000, m.Bands[0].Hi/1000000
	for _, p := range []int{0, 8} {
		if th9000MHz(img, th9000Range+p) < lo || th9000MHz(img, th9000Range+p+4) > hi {
			return false
		}
	}
	return true
}

func (f th9000Fam) Get(m *genModel, img []byte, i int) *Chan {
	if th9000Bit(img, th9000Empty, i) {
		return nil
	}
	r := f.rec(i)
	raw := r.F("freq").Int(img)
	if raw == 0 {
		return nil
	}
	c := &Chan{Rx: raw * 100, Scan: !th9000Bit(img, th9000SkipF, i)}
	if d := raw % 10; d == 2 || d == 7 { // passi da 6,25 e 12,5 kHz: mancano 50 Hz
		c.Rx += 50
	}
	off := r.F("offset").Int(img) * 100
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - off
	case 3:
		c.Tx = c.Rx + off
	}
	// nome: maiuscole e solo i caratteri della radio, come CHIRP
	var nb []byte
	for _, ch := range []byte(strings.ToUpper(pyName(r.F("name").Raw(img), false))) {
		if strings.IndexByte(m.Charset, ch) >= 0 {
			nb = append(nb, ch)
		}
	}
	c.Name = string(nb)
	c.Narrow = r.F("channel_width").Int(img) == 2
	if p := int(r.F("power").Int(img)); p < len(m.Powers) {
		c.Power = m.Powers[p].Sem
	}
	tone := func(mode, idx, code, extra, inv string) string {
		switch r.F(mode).Int(img) {
		case 1:
			if v := int(r.F(idx).Int(img)); v < len(at778Tones) {
				return fmtTone(at778Tones[v])
			}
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
	c.TxTone = tone("txtmode", "txtone", "txcode", "txdcsextra", "txinv")
	c.RxTone = tone("rxtmode", "rxtone", "rxcode", "rxdcsextra", "rxinv")
	return c
}

// th9000Keep: voci del canale che CHIRP azzera a ogni modifica e che qui restano
var th9000Keep = []string{"tuning_step", "reverse", "talkaround", "compander", "busychannellockout", "scrambler"}

// Set scrive il canale come set_memory di CHIRP (il record riparte da zero);
// in più restano le voci di th9000Keep e la banda «larga 25 kHz» di un canale
// che resta a banda larga, che CHIRP porterebbe a 20 kHz.
func (f th9000Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		th9000SetBit(img, th9000Empty, i, true)
		th9000SetBit(img, th9000SkipF, i, true)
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
	keep := map[string]int64{"offset": 6000, "channel_width": 1} // canale nuovo: scostamento 600 kHz
	if f.Get(m, img, i) != nil {
		for _, k := range append([]string{"offset", "channel_width"}, th9000Keep...) {
			keep[k] = r.F(k).Int(img)
		}
	}
	th9000SetBit(img, th9000Empty, i, false)
	th9000SetBit(img, th9000SkipF, i, !c.Scan)
	r.Fill(img, 0)
	r.F("freq").SetInt(img, c.Rx/100)
	d := c.Tx - c.Rx
	switch {
	case d == 0:
		r.F("offset").SetInt(img, keep["offset"])
	case d > 0:
		r.F("duplex").SetInt(img, 3)
		r.F("offset").SetInt(img, d/100)
	default:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, -d/100)
	}
	name := []byte(c.Name)
	if len(name) > 7 {
		name = name[:7]
	}
	r.F("name").SetRaw(img, append(name, bytes.Repeat([]byte{' '}, 7-len(name))...))
	switch {
	case c.Narrow:
		r.F("channel_width").SetInt(img, 2)
	case keep["channel_width"] == 0:
		r.F("channel_width").SetInt(img, 0)
	default:
		r.F("channel_width").SetInt(img, 1)
	}
	r.F("txtmode").SetInt(img, tm)
	r.F("rxtmode").SetInt(img, rm)
	r.F("txtone").SetInt(img, ti)
	r.F("rxtone").SetInt(img, ri)
	r.F("txcode").SetInt(img, tc&0xFF)
	r.F("txdcsextra").SetInt(img, tc>>8)
	r.F("rxcode").SetInt(img, rc&0xFF)
	r.F("rxdcsextra").SetInt(img, rc>>8)
	r.F("txinv").SetBool(img, tt.Mode == "DTCS" && tt.Inv)
	r.F("rxinv").SetBool(img, rt.Mode == "DTCS" && rt.Inv)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	for _, k := range th9000Keep {
		r.F(k).SetInt(img, keep[k])
	}
	return nil
}

// crossband: uno scostamento oltre 70 MHz per CHIRP sarebbe «split», che
// questa radio non ha (prove di confronto)
func (th9000Fam) crossband() bool { return true }

// ---------------------------------------------------------------- via cavo

func (s *rawSess) th9000Enter() error {
	_ = s.p.Purge()
	var last []byte
	for _, cmd := range []string{"PROGRA:", "PROGRAM"} {
		for try := 0; try < 5; try++ {
			b, err := s.at778Cmd([]byte(cmd), 3)
			if err != nil {
				return err
			}
			if bytes.Equal(b, []byte{'Q', 'X', 0x06}) {
				return s.th9000Ident()
			}
			if len(b) > 0 {
				last = b
			}
		}
	}
	if last == nil {
		return rErr("la radio non risponde")
	}
	return rErr("ingresso in programmazione rifiutato (% X)", last)
}

func (s *rawSess) th9000Ident() error {
	v, err := s.at778Cmd([]byte{0x02}, 16)
	if err != nil {
		return err
	}
	if !bytes.Contains(v, []byte("TH-9000")) {
		s.at778End()
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(v), "TH-9000")
	}
	return nil
}

// th9000Finish: «END»; la radio può non rispondere (come in CHIRP)
func (s *rawSess) th9000Finish() error {
	b, err := s.at778Cmd([]byte("END"), 1)
	if err != nil {
		return err
	}
	if len(b) != 0 && b[0] != 0x06 {
		return rErr("la radio non ha confermato")
	}
	return nil
}

func (f th9000Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, th9000Size, "Collegamento con la radio…")
	if err := s.th9000Enter(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, th9000Size)
	for a := 0; a < th9000Size; a += th9000Block {
		prog(a, th9000Size, "Lettura…")
		b, err := s.at778Cmd([]byte{'R', byte(a >> 8), byte(a), th9000Block}, th9000Block+6)
		if err != nil {
			return nil, "", err
		}
		if len(b) == 0 {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("la radio non risponde"))
		}
		if len(b) != th9000Block+6 || int(b[1])<<8|int(b[2]) != a || b[th9000Block+5] != 0x06 {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		if at778Sum(b[1:th9000Block+4]) != b[th9000Block+4] {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", a))
		}
		data = append(data, b[4:th9000Block+4]...)
	}
	if err := s.th9000Finish(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(th9000Size, th9000Size, "Lettura completata")
	if !f.Match(m, data) {
		return nil, "", genFail("Lettura", rErr("modello errato: la radio si identifica come %s (attesa %s)",
			fmt.Sprintf("TH-9000 %d-%d MHz", th9000MHz(data, th9000Range+8), th9000MHz(data, th9000Range+12)), m.Name))
	}
	return data, "", nil
}

func (f th9000Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, th9000Size, "Collegamento con la radio…")
	if err := s.th9000Enter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := th9000FirstWr; a < th9000Size; a += th9000Block {
		prog(a, th9000Size, "Scrittura…")
		cmd := append([]byte{'W', byte(a >> 8), byte(a), th9000Block}, img[a:a+th9000Block]...)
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
	if err := s.th9000Finish(); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(th9000Size, th9000Size, "Scrittura completata")
	return "", nil
}

// noIdent: «Identifica» non prova questa famiglia (il saluto doppio può durare
// dieci secondi con una radio che non risponde): la scheda si sceglie a mano
func (th9000Fam) noIdent() {}
