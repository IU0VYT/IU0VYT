// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:

package main

// 4.68: AnyTone AT-5189 (QX-589), veicolare per i 4 metri (66-88 MHz), dal
// driver di CHIRP anytone_at5189.py (12/2026). 250 canali con nomi di 8
// caratteri. Il collegamento è quello della famiglia 778UV («PROGRAM» → «QX» 06;
// 02 → modello e versione; blocchi da 16 byte con somma; «END»), la memoria no:
// 16 KiB, un byte per canale a 0x0100 (FF = vuoto), canali da 32 byte a 0x2000
// con le frequenze in unità di 100 Hz. Si legge tutta la memoria e si scrive
// da 0x0100 in poi.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

type at5189Fam struct{}

const at5189Format = `
#seekto 0x0010;
char model[7];
#seekto 0x0100;
struct {
  u8 unknown1:3,
     skip:1,
     unknown2:4;
} flags[256];
#seekto 0x0220;
struct {
  u8 display_mode;
  u8 vfo_mr;
  u8 mr_channel;
  u8 squelch;
  u8 volume;
  u8 scan_dwell;
  u8 lock;
  u8 unknown1;
  u8 backlight;
  u8 unknown2[2];
  u8 tbst;
  u8 tot;
  u8 unknown3;
  u8 apo;
  u8 beep;
  u8 unknown4:5,
     unknown5:1,
     sq_tail:1,
     sql_key:1;
  u8 bcl;
  u8 unknown6;
  u8 unknown7:4,
     inhibit_init:1,
     unknown8:1,
     inhibit_bg:1,
     inhibit_chan:1;
  u8 tail_elim;
  u8 txpower_mode;
} settings;
#seekto 0x03E0;
char poweron1[16];
char poweron2[16];
#seekto 0x2000;
struct {
  bbcd freq[4];
  bbcd offset[4];
  u8 step;
  u8 unknown1:2,
     tx_dcs_highbit:1,
     tx_dcs_invert:1,
     narrow:1,
     unknown2:3;
  u8 unknown3:2,
     rx_dcs_highbit:1,
     rx_dcs_invert:1,
     txpower:2,
     duplex:2;
  u8 unknown4:4,
     rx_dcs_en:1,
     rx_ctcss_en:1,
     tx_dcs_en:1,
     tx_ctcss_en:1;
  u8 tx_ctcss;
  u8 rx_ctcss;
  u8 tx_dcs;
  u8 rx_dcs;
  u8 unknown5;
  u8 signaling;
  u8 unknown6;
  char name[8];
  u8 unknown7[4];
  u8 unknown8;
} memory[256];
`

const (
	at5189Size  = 0x4000
	at5189First = 0x0100 // primo indirizzo che si scrive
)

var (
	at5189Mem = bwMust(at5189Format)
	at5189DCS = dtcs512()
)

func init() {
	genRegister(&genModel{ID: "at-5189", Vendor: "AnyTone", Model: "AT-5189", RClass: "AnyToneAT5189", Name: "AnyTone AT-5189",
		Slots: 250, First: 1, NameMax: 8, Charset: ftm300Chars, Narrow: true, HasScan: true, NoTxOff: true, DCS: at5189DCS,
		Powers: []genPower{{"Alta 25 W", 25, 0}, {"Media 10 W", 10, 1}, {"Bassa 5 W", 5, 2}},
		Bands:  []band{{66000000, 88000000}}, Baud: 9600, Fam: at5189Fam{},
		Notes: "Veicolare per i 4 metri: collega il cavo di programmazione, poi accendi la radio. " + icmobSlots(250, 1, 250, 8) + chirpExpNote})
}

func (at5189Fam) layout(m *genModel) *bwEl { return at5189Mem }
func (at5189Fam) rec(i int) *bwEl          { return at5189Mem.F("memory").I(i) }
func (at5189Fam) flag(i int) *bwEl         { return at5189Mem.F("flags").I(i) }

func (at5189Fam) Match(m *genModel, img []byte) bool {
	return len(img) == at5189Size && bytes.HasPrefix(img[0x10:], []byte("QX-589"))
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (at5189Fam) noIdent()  {}
func (at5189Fam) fitBySet() {}

func (at5189Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && at778ToneIdx(g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(at5189DCS, g.Code) < 0 {
			return false
		}
	}
	return true
}

func (f at5189Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.flag(i).Raw(img)...), f.rec(i).Raw(img)...)
}

func (f at5189Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 33 {
		f.flag(i).SetRaw(img, raw[:1])
		f.rec(i).SetRaw(img, raw[1:])
	}
}

func (f at5189Fam) empty(img []byte, i int) bool { return f.flag(i).Raw(img)[0] == 0xFF }

// tono di un verso («tx» o «rx»): il codice DCS vince sul subtono
func (f at5189Fam) tone(img []byte, r *bwEl, p string) string {
	switch {
	case r.F(p + "_dcs_en").Bool(img):
		k := int(r.F(p+"_dcs_highbit").Int(img))*256 + int(r.F(p+"_dcs").Int(img))
		return genTone{Mode: "DTCS", Code: at5189DCS[k], Inv: r.F(p + "_dcs_invert").Bool(img)}.String()
	case r.F(p + "_ctcss_en").Bool(img):
		if k := int(r.F(p + "_ctcss").Int(img)); k < len(at778Tones) {
			return fmtTone(at778Tones[k])
		}
	}
	return ""
}

func (f at5189Fam) setTone(img []byte, r *bwEl, p string, t genTone) {
	var ctcss, dcs, hi int64
	switch t.Mode {
	case "Tone":
		ctcss = int64(at778ToneIdx(t.Hz10))
	case "DTCS":
		k := icomIndex(at5189DCS, t.Code)
		dcs, hi = int64(k&0xFF), int64(k>>8&1)
	}
	r.F(p+"_ctcss_en").SetBool(img, t.Mode == "Tone")
	r.F(p+"_dcs_en").SetBool(img, t.Mode == "DTCS")
	r.F(p+"_ctcss").SetInt(img, ctcss)
	r.F(p+"_dcs").SetInt(img, dcs)
	r.F(p+"_dcs_highbit").SetInt(img, hi)
	r.F(p+"_dcs_invert").SetBool(img, t.Mode == "DTCS" && t.Inv)
}

func (f at5189Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img) * 100, Narrow: r.F("narrow").Bool(img), Scan: !f.flag(i).F("skip").Bool(img)}
	c.Tx = c.Rx
	switch off := r.F("offset").Int(img) * 100; r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - off
	case 3:
		c.Tx = c.Rx + off
	}
	if c.Tx <= 0 {
		c.Tx = c.Rx
	}
	c.Name = strings.TrimRight(r.F("name").Str(img), " \x00")
	p := int(r.F("txpower").Int(img))
	if p >= len(m.Powers) {
		p = len(m.Powers) - 1
	}
	c.Power = m.Powers[p].Sem
	c.TxTone, c.RxTone = f.tone(img, r, "tx"), f.tone(img, r, "rx")
	return c
}

func (f at5189Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, fl := f.rec(i), f.flag(i)
	if c == nil {
		fl.Fill(img, 0xFF)
		r.Fill(img, 0)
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
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	if c.Rx <= 0 || c.Rx%100 != 0 || c.Rx/100 > 99999999 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	d := c.Tx - c.Rx
	if c.Tx <= 0 || d%100 != 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if f.empty(img, i) {
		// canale nuovo come lo scrive CHIRP: passo da 5 kHz
		r.Fill(img, 0)
		fl.SetRaw(img, []byte{0xCF})
		r.F("unknown8").SetInt(img, 1)
	} else if r.F("step").Int(img) > 8 {
		r.F("step").SetInt(img, 0)
	}
	r.F("freq").SetInt(img, c.Rx/100)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	switch {
	case d == 0:
		r.F("duplex").SetInt(img, 0)
		r.F("offset").SetInt(img, 0)
	case d > 0:
		r.F("duplex").SetInt(img, 3)
		r.F("offset").SetInt(img, d/100)
	default:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, -d/100)
	}
	r.F("txpower").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("narrow").SetBool(img, c.Narrow)
	fl.F("skip").SetBool(img, !c.Scan)
	f.setTone(img, r, "tx", t)
	f.setTone(img, r, "rx", rt)
	return nil
}

// at5189Enter: programmazione, poi modello e versione («QX-589», «V101» F0)
func (s *rawSess) at5189Enter() error {
	_ = s.p.Purge()
	b, err := s.at778Cmd([]byte("PROGRAM"), 3)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return rErr("la radio non risponde")
	}
	if !bytes.Equal(b, []byte{'Q', 'X', 0x06}) {
		return rErr("risposta inattesa della radio")
	}
	v, err := s.at778Cmd([]byte{0x02}, 16)
	if err != nil {
		return err
	}
	if len(v) != 16 || v[0] != 'I' || v[15] != 0x06 {
		return rErr("risposta inattesa della radio")
	}
	clean := func(x []byte) string { return strings.TrimSpace(strings.ReplaceAll(string(x), "\x00", "")) }
	if model, ver := clean(v[1:8]), clean(v[9:15]); model != "QX-589" || ver != "V101\xF0" {
		s.at778End()
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", printable(v[1:8])+" "+printable(v[9:15]), "QX-589 V101")
	}
	return nil
}

func (f at5189Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, at5189Size, "Collegamento con la radio…")
	if err := s.at5189Enter(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.at778End()
	data := make([]byte, 0, at5189Size)
	for a := 0; a < at5189Size; a += at778Block {
		prog(a, at5189Size, "Lettura…")
		b, err := s.at778Read(a)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(at5189Size, at5189Size, "Lettura completata")
	return data, "", nil
}

func (f at5189Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != at5189Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, at5189Size, "Collegamento con la radio…")
	if err := s.at5189Enter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.at778End()
	for a := at5189First; a < at5189Size; a += at778Block {
		prog(a, at5189Size, "Scrittura…")
		cmd := append([]byte{'W', byte(a >> 8), byte(a), at778Block}, img[a:a+at778Block]...)
		cmd = append(cmd, at778Sum(cmd[1:]), 0x06)
		b, err := s.at778Cmd(cmd, 1)
		if err != nil {
			return "", err
		}
		if len(b) != 1 || b[0] != 0x06 {
			return "", genFail("Scrittura", rErr("la radio non ha accettato il blocco 0x%04X", a))
		}
	}
	prog(at5189Size, at5189Size, "Scrittura completata")
	return "", nil
}
