// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: anytone.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Veicolari AnyTone AT-5888UV, Intek HR-2040, Polmar DB-50M e Powerwerx DB-750X
// (4.52, punto 5): protocollo e mappa del driver di CHIRP anytone.py.
//
// Collegamento a 9600 baud; il cavo rimanda l'eco di ogni byte inviato.
// «PROGRAM» → «QX» 06; 02 → 16 byte (il nome del modello nei byte 1-7).
// Lettura: 'R' indirizzo(2) 16 → 'W' indirizzo(2) 16 + 16 byte + somma + 06.
// Scrittura: 'W' indirizzo(2) 16 + 16 byte + somma + 06 → 06. Fine: «END» → 06.
// La somma è quella dei byte dall'indirizzo all'ultimo dato.
// Memoria di 32768 byte. I primi 256 byte non si scrivono mai. I canali stanno
// da 0x2000 (32 byte l'uno); un byte ogni due canali a 0x0100 dice se sono in
// uso e se la scansione li salta: i blocchi dei canali di una coppia vuota non
// si leggono e non si scrivono.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

const at5888Format = `
#seekto 0x0100;
struct {
  u8 even_unknown:2,
     even_pskip:1,
     even_skip:1,
     odd_unknown:2,
     odd_pskip:1,
     odd_skip:1;
} flags[379];

struct memory {
  bbcd freq[4];
  bbcd offset[4];
  u8 unknownA:4,
     tune_step:4;
  u8 rxdcsextra:1,
     txdcsextra:1,
     rxinv:1,
     txinv:1,
     channel_width:2,
     rev:1,
     txoff:1;
  u8 talkaround:1,
     compander:1,
     unknown8:1,
     is_am:1,
     power:2,
     duplex:2;
  u8 dtmfSlotNum:4,
     rxtmode:2,
     txtmode:2;
  u8 unknown5:2,
     txtone:6;
  u8 unknown6:2,
     rxtone:6;
  u8 txcode;
  u8 rxcode;
  u8 unknown10:2,
     pttid:2,
     unknown11:2,
     bclo:2;
  u8 unknown7;
  u8 unknown9:5,
     sqlMode:3;
  u8 unknown21:6,
     optsig:2;
  u8 unknown22:3,
     twotone:5;
  u8 unknown23:1,
     fivetone:7;
  u8 unknown24:4,
     scramble:4;
  char name[7];
  ul16 custtone;
};

#seekto 0x0030;
struct {
  char serial[16];
} serial_no;

#seekto 0x0050;
struct {
  char date[16];
} version;

#seekto 0x0280;
struct {
  u8 unknown1:6,
     display:2;
  u8 unknown2[11];
  u8 unknown3:3,
     apo:5;
  u8 unknown4a[2];
  u8 unknown4b:6,
     mute:2;
  u8 unknown4;
  u8 unknown5:5,
     beep:1,
     unknown6:2;
  u8 unknown[334];
  char welcome[8];
} settings;

#seekto 0x0400;
struct {
    u8 code[12];
    u8 len;
    u8 unknown2[3];
} dtmf_codes[16];

#seekto 0x0540;
struct memory memblk1[12];

#seekto 0x2000;
struct memory memory[758];

#seekto 0x7ec0;
struct memory memblk2[10];
`

const (
	at5888Size     = 0x8000
	at5888Block    = 16
	at5888FirstWr  = 0x0100 // prima di qui non si scrive mai
	at5888Flags    = 0x0100
	at5888FlagsEnd = 0x19F0 // dopo questo blocco si sa quali canali sono in uso
	at5888Mem      = 0x2000
	at5888MemEnd   = 0x7EC0
	at5888Rec      = 32
	at5888Slots    = 758
)

var at5888Wait = time.Second

// at5888Opt: nomi con cui la radio si presenta e scritte che la distinguono
// nell'immagine (fra 0x20 e 0x40)
type at5888Opt struct {
	ident string
	file  []string
}

type at5888Fam struct{}

func at5888o(m *genModel) *at5888Opt { return m.Opt.(*at5888Opt) }

func init() {
	note := "Veicolare: collega il cavo di programmazione, poi accendi la radio. 758 canali (1-758). AM, compander, " +
		"inversione, «talk around», PTT ID, blocco su canale occupato e segnalazioni dei canali si conservano; il subtono " +
		"personalizzato e lo scrambler di un canale modificato si perdono, come in CHIRP. " +
		"Driver di CHIRP (sperimentale), provato con una radio simulata: prima la sola lettura."
	mk := func(id, vendor, model, rclass, ident string, file ...string) *genModel {
		return &genModel{ID: id, Vendor: vendor, Model: model, RClass: rclass, Name: vendor + " " + model,
			Slots: at5888Slots, First: 1, NameMax: 7,
			Charset: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-*#",
			Powers:  []genPower{{"Alta 50 W", 50, 0}, {"Media 25 W", 25, 1}, {"Bassa 10 W", 10, 2}, {"Minima 5 W", 5, 3}},
			Bands:   []band{{108000000, 500000000}},
			Narrow:  true, HasScan: true, DCS: dtcs512(), Baud: 9600, Fam: at5888Fam{},
			Opt: &at5888Opt{ident: ident, file: file}, Notes: note}
	}
	genRegister(
		mk("at-5888uv", "AnyTone", "5888UV", "AnyTone5888UVRadio", "QX588UV", "QX588UV", "588UVN"),
		mk("intek-hr2040", "Intek", "HR-2040", "IntekHR2040Radio", "HR-2040", "HR-2040"),
		mk("polmar-db50m", "Polmar", "DB-50M", "PolmarDB50MRadio", "DB-50M\x00", "DB-50M"),
		mk("pwx-db750x", "Powerwerx", "DB-750X", "PowerwerxDB750XRadio", "DB-750X", "DB-750X"),
	)
}

func (at5888Fam) mem() *bwEl                 { return bwMust(at5888Format) }
func (f at5888Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f at5888Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

// at5888Flag: i quattro bit del canale i (0 = primo) nel byte della sua coppia:
// 8 e 4 «in uso» (tutti e due a 1 con i due salti = canale vuoto), 2 salto
// della scansione prioritaria, 1 salto della scansione. I canali pari stanno
// nei quattro bit bassi, i dispari negli alti.
func at5888Flag(img []byte, i int) byte {
	b := img[at5888Flags+i/2]
	if i%2 == 1 {
		return b >> 4
	}
	return b & 0x0F
}

func at5888SetFlag(img []byte, i int, v byte) {
	p := at5888Flags + i/2
	if i%2 == 1 {
		img[p] = img[p]&0x0F | v<<4
	} else {
		img[p] = img[p]&0xF0 | v&0x0F
	}
}

func (f at5888Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), at5888Flag(img, i))
}

func (f at5888Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != at5888Rec+1 {
		return
	}
	f.rec(i).SetRaw(img, raw[:at5888Rec])
	at5888SetFlag(img, i, raw[at5888Rec])
}

func (f at5888Fam) Match(m *genModel, img []byte) bool {
	if len(img) != at5888Size {
		return false
	}
	for _, s := range at5888o(m).file {
		if bytes.Contains(img[0x20:0x40], []byte(s)) {
			return true
		}
	}
	return false
}

func (f at5888Fam) Get(m *genModel, img []byte, i int) *Chan {
	fl := at5888Flag(img, i)
	if fl == 0x0F {
		return nil
	}
	r := f.rec(i)
	raw := r.F("freq").Int(img)
	c := &Chan{Rx: raw * 100, Scan: fl&1 == 0}
	if d := raw % 10; d == 2 || d == 7 { // passi da 6,25 e 12,5 kHz: mancano 50 Hz
		c.Rx += 50
	}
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
	c.Name = strings.TrimRight(strings.ReplaceAll(pyName(r.F("name").Raw(img), false), "\x00", ""), " ")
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
	c.TxTone = tone("txtmode", "txtone", "txcode", "txdcsextra", "txinv")
	// il tono in ricezione vale solo con lo squelch a toni (non con «portante»
	// né con «solo segnalazione»)
	if sq := r.F("sqlMode").Int(img); sq != 0 && sq != 2 {
		c.RxTone = tone("rxtmode", "rxtone", "rxcode", "rxdcsextra", "rxinv")
	}
	return c
}

func at5888Tone(t genTone) (mode, idx, code int64, err error) {
	switch t.Mode {
	case "Tone":
		k := at778ToneIdx(t.Hz10)
		if k < 0 {
			return 0, 0, 0, fmt.Errorf("tono non disponibile su questa radio")
		}
		return 1, int64(k), 0, nil
	case "DTCS":
		if t.Code < 0 || t.Code > 777 || t.Code%10 > 7 || t.Code/10%10 > 7 {
			return 0, 0, 0, fmt.Errorf("tono non disponibile su questa radio")
		}
		return 2, 0, int64(t.Code/100*64 + t.Code/10%10*8 + t.Code%10), nil
	}
	return 0, 0, 0, nil
}

// Set scrive il canale come set_memory di CHIRP: il record riparte da zero e
// del canale di prima restano il passo, lo scostamento (in simplex) e le voci
// che CHIRP mostra fra le «extra». In più qui restano l'AM e il salto della
// scansione prioritaria, che CHIRP toglie a ogni modifica.
func (f at5888Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		at5888SetFlag(img, i, 0x0F)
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
	keep := map[string]int64{"tune_step": 1, "offset": 6000} // canale nuovo: passo 5 kHz, scostamento 600 kHz
	used := at5888Flag(img, i) != 0x0F
	var pskip byte
	if used {
		for _, k := range []string{"tune_step", "offset", "rev", "compander", "talkaround", "pttid", "bclo", "optsig",
			"dtmfSlotNum", "twotone", "fivetone", "sqlMode", "is_am"} {
			keep[k] = r.F(k).Int(img)
		}
		pskip = at5888Flag(img, i) & 2
	}
	r.Fill(img, 0)
	r.F("freq").SetInt(img, c.Rx/100)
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
	name := []byte(c.Name)
	if len(name) > 7 {
		name = name[:7]
	}
	r.F("name").SetRaw(img, append(name, bytes.Repeat([]byte{' '}, 7-len(name))...))
	if c.Narrow {
		r.F("channel_width").SetInt(img, 2)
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
	for _, k := range []string{"rev", "compander", "talkaround", "pttid", "bclo", "optsig", "dtmfSlotNum", "twotone", "fivetone", "is_am"} {
		r.F(k).SetInt(img, keep[k])
	}
	// squelch: a toni se c'è un tono in ricezione, altrimenti a portante; una
	// scelta «con segnalazione» del canale di prima resta
	sq := int64(0)
	if rm != 0 {
		sq = 1
	}
	if keep["sqlMode"] >= 2 && keep["sqlMode"] <= 4 {
		sq = keep["sqlMode"]
	}
	r.F("sqlMode").SetInt(img, sq)
	fl := pskip
	if !c.Scan {
		fl = 1
	}
	at5888SetFlag(img, i, fl)
	return nil
}

// ---------------------------------------------------------------- via cavo

func (s *rawSess) at5888Enter(m *genModel) error {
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
	if len(v) != 16 {
		return rErr("risposta inattesa della radio")
	}
	id := string(v[1:8])
	if id == at5888o(m).ident {
		return nil
	}
	s.at778End()
	for _, x := range genModels {
		if _, same := x.Fam.(at5888Fam); same && x != m && at5888o(x).ident == id {
			return rErr("la radio è un altro modello: apri la scheda «%s»", x.Name)
		}
	}
	return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(v[1:8]), m.Name)
}

// at5888Skip: blocco dei canali di una coppia vuota (non si legge e non si scrive)
func at5888Skip(img []byte, a int) bool {
	if a < at5888Mem || a >= at5888MemEnd {
		return false
	}
	return img[at5888Flags+(a-at5888Mem)/at5888Rec/2] == 0xFF
}

func (f at5888Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, at5888Size, "Collegamento con la radio…")
	if err := s.at5888Enter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, at5888Size)
	for a := 0; a < at5888Size; a += at5888Block {
		prog(a, at5888Size, "Lettura…")
		if a > at5888FlagsEnd && at5888Skip(data, a) {
			data = append(data, bytes.Repeat([]byte{0xFF}, at5888Block)...)
			continue
		}
		b, err := s.at778Cmd([]byte{'R', byte(a >> 8), byte(a), at5888Block}, at5888Block+6)
		if err != nil {
			return nil, "", err
		}
		if len(b) == 0 {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("la radio non risponde"))
		}
		if len(b) != at5888Block+6 || int(b[1])<<8|int(b[2]) != a || b[at5888Block+5] != 0x06 {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		if at778Sum(b[1:at5888Block+4]) != b[at5888Block+4] {
			s.at778End()
			return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", a))
		}
		data = append(data, b[4:at5888Block+4]...)
	}
	if err := s.at5888Finish(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(at5888Size, at5888Size, "Lettura completata")
	return data, "", nil
}

func (s *rawSess) at5888Finish() error {
	b, err := s.at778Cmd([]byte("END"), 1)
	if err != nil {
		return err
	}
	if len(b) != 1 || b[0] != 0x06 {
		return rErr("la radio non ha confermato")
	}
	return nil
}

func (f at5888Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, at5888Size, "Collegamento con la radio…")
	if err := s.at5888Enter(m); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := at5888FirstWr; a < at5888Size; a += at5888Block {
		prog(a, at5888Size, "Scrittura…")
		if at5888Skip(img, a) {
			continue
		}
		cmd := append([]byte{'W', byte(a >> 8), byte(a), at5888Block}, img[a:a+at5888Block]...)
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
	prog(at5888Size, at5888Size, "Scrittura completata")
	return "", nil
}

// crossband: uno scostamento oltre 70 MHz qui è un normale «+» o «−»; per
// CHIRP sarebbe «split», che questa radio non ha (prove di confronto)
func (at5888Fam) crossband() bool { return true }

// noIdent: veicolare, la scheda si sceglie a mano («Identifica» resta rapida)
func (at5888Fam) noIdent() {}
