// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// retevis_rt98.py (4.56).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.56 (punto 5): veicolare Retevis RT98 (versioni VHF, UHF e 66-88 MHz; è
// anche la AnyTone AT-779 a una banda), con il driver di CHIRP. Stesso
// collegamento della famiglia AnyTone 778UV (drv_at778.go), altra memoria:
// 0x3E00 byte, 199 canali da 32 byte, mappe dei canali occupati e di quelli
// in scansione a 0x3240 e 0x3260, dati di fabbrica a 0x3D00 (tipo di radio e
// «modo»: 0 = PMR446 o Freenet, con i canali fissi). Si scrivono le zone
// 0x0000-0x330F e 0x3320-0x338F, senza la lettura iniziale a 0x3B10; la
// scrittura si ferma se il tipo o il modo della radio non sono quelli del file.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

type rt98Fam struct{}

const rt98Format = `
// #seekto 0x0000;
struct {
  bbcd freq[4];
  bbcd offset[4];
  u8 unknown0;
  u8 reverse:1,
     tx_off:1,
     txpower:2,
     duplex:2,
     channel_width:2;
  u8 unknown1:2,
     talkaround:1,
     squelch_mode:1,
     rxdcsextra:1,
     rxinv:1,
     txdcsextra:1,
     txinv:1;
  u8 unknown2:4,
     rxtmode:2,
     txtmode:2;
  u8 unknown3:2,
     txtone:6;
  u8 unknown4:2,
     rxtone:6;
  u8 txcode;
  u8 rxcode;
  u8 unknown5:6,
     busychannellockout:1,
     unknown6:1;
  char name[6];
  u8 unknown7[9];
} memory[199];

#seekto 0x3240;
struct {
   bit c[8];
} csetflag[32];

// #seekto 0x3260;
struct {
   bit c[8];
} cskipflag[32];


#seekto 0x3300;
struct {
    char startname[6];
} slabel;

#seekto 0x3310;
struct {
    u8 bandlimit;
    u8 ch_number;
    u8 unknown_3312:7,
       vfomr:1;
} settings3;

#seekto 0x3340;
struct {
  u8 unknown_3340:4,
     tuning_step:4;
  u8 unknown_3341:7,
     beep:1;
  u8 unknown_3342:3,
     timeout_timer:5;
  u8 unknown_3343:6,
     auto_power_off:2;
  u8 unknown_3344:4,
     squelch:4;
  u8 unknown_3345:3,
     volume:5;
  u8 unknown_3346:6,
     scan_resume:2;
  u8 unknown_3347;
  u8 unknown_3348:6,
     display_mode:2;
  u8 unknown_3349:7,
     auto_power_on:1;
  u8 unknown_334A:3,
     mic_gain:5;
  u8 unknown_334B;
  u8 unknown_334C:5,
     ste_type:3;
  u8 unknown_334D:6,
     ste_frequency:2;
  u8 unknown_334E:1,
     forbid_setting:1,
     unknown1:1,
     forbid_initialize:1,
     save_chan_param:1,
     forbid_chan_menu:1,
     sql_key_function:1,
     unknown2:1;
} settings;

#seekto 0x3380;
struct {
  u8 unknown_3380:7,
     scan_mode:1;
  u8 unknown_3381:6,
     priority_ch:2;
  u8 priority_ch1;
  u8 priority_ch2;
  u8 unknown_3384:4,
     revert_ch:4;
  u8 look_back_time_a;
  u8 look_back_time_b;
  u8 dropout_delay_time;
  u8 dwell_time;
} settings2;

#seekto 0x3D00;
struct {
char radio_type[7];
char mcu_version[4];
u8 unknown2[2];
u8 mode;
u8 unknown3;
u8 unused1[10];
u8 unknown4[4];
u8 unused2[3];
u8 unknown5[16];
char date_mfg[10];
} embedded_msg;
`

const (
	rt98Size  = 0x3E00
	rt98Slots = 199
	rt98Occ   = 0x3240
	rt98Scan  = 0x3260
	rt98Type  = 0x3D00 // tipo di radio, 7 caratteri
	rt98Mode  = 0x3D0D
)

var (
	rt98Mem    = bwMust(rt98Format)
	rt98Ranges = [][2]int{{0x0000, 0x3310}, {0x3320, 0x3390}}
	// tipi e versioni ammessi (risposta al comando 02)
	rt98Types = map[string][]string{"RT98V": {"V100", "V101"}, "RT98U": {"V100", "V101"}, "RT98W": {"V100"},
		"AT-779V": {"V100"}, "AT-779U": {"V100"}, "AT-779W": {"V100"}}
	rt98PMR     = []int64{446006250, 446018750, 446031250, 446043750, 446056250, 446068750, 446081250, 446093750, 446106250, 446118750, 446131250, 446143750, 446156250, 446168750, 446181250, 446193750}
	rt98Freenet = []int64{149025000, 149037500, 149050000, 149087500, 149100000, 149112500}
)

func init() {
	genRegister(&genModel{ID: "rt-rt98", Vendor: "Retevis", Model: "RT98", RClass: "Rt98Radio", Name: "Retevis RT98",
		Slots: rt98Slots, First: 1, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-",
		Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Media 10 W", 10, 1}, {"Alta 15 W", 15, 0}},
		Bands:  []band{{66000000, 88000000}, {136000000, 174000000}, {400000000, 470000000}},
		Narrow: true, HasScan: true, DCS: dtcs512(), Baud: 9600, Fam: rt98Fam{},
		Notes: icmobSlots(199, 1, 199, 6) + "Veicolare: collega il cavo di programmazione, poi accendi la radio. Le gamme di frequenza " +
			"dipendono dal limite di banda impostato nella radio. " + "Nelle versioni PMR446 e Freenet i primi canali hanno la frequenza fissa, " +
			"la potenza bassa e la banda stretta, gli altri sono di sola ricezione (come in CHIRP). " + chirpExpNote})
}

func (rt98Fam) layout(m *genModel) *bwEl { return rt98Mem }
func (rt98Fam) rec(i int) *bwEl          { return rt98Mem.F("memory").I(i) }

func (f rt98Fam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, f.rec(i).Raw(img)...)
	var fl byte
	if at778Bit(img, rt98Occ, i) {
		fl |= 1
	}
	if at778Bit(img, rt98Scan, i) {
		fl |= 2
	}
	return append(out, fl)
}

func (f rt98Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	at778SetBit(img, rt98Occ, i, raw[32]&1 != 0)
	at778SetBit(img, rt98Scan, i, raw[32]&2 != 0)
}

// rt98Kind: tipo di radio scritto nella memoria («RT98U», «AT-779V»…)
func rt98Kind(img []byte) string {
	return strings.TrimRight(string(img[rt98Type:rt98Type+7]), "\x00")
}

func (rt98Fam) Match(m *genModel, img []byte) bool {
	if len(img) != rt98Size {
		return false
	}
	_, ok := rt98Types[rt98Kind(img)]
	return ok
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (rt98Fam) noIdent() {}

// fixed: canali fissi del modo 0 (PMR446 sulla versione UHF, Freenet sulla
// VHF); ok dice se la radio è in quel modo
func (rt98Fam) fixed(img []byte) (freqs []int64, ok bool) {
	if len(img) != rt98Size || img[rt98Mode] != 0 {
		return nil, false
	}
	switch rt98Kind(img) {
	case "RT98U":
		return rt98PMR, true
	case "RT98V":
		return rt98Freenet, true
	}
	return nil, true
}

// Bands: le gamme secondo il tipo di radio e il limite di banda scritti nella memoria
func (f rt98Fam) Bands(m *genModel, img []byte) []band {
	if len(img) != rt98Size {
		return m.Bands
	}
	mode := img[rt98Mode]
	switch k := rt98Kind(img); {
	case k == "RT98U" || k == "AT-779U":
		switch mode {
		case 0:
			return []band{{446000000, 446200000}}
		case 2:
			return []band{{450000000, 470000000}}
		}
		return []band{{400000000, 470000000}}
	case k == "RT98V" || k == "AT-779V":
		switch mode {
		case 0:
			return []band{{149000000, 149200000}}
		case 2:
			return []band{{147000000, 174000000}}
		}
		return []band{{136000000, 174000000}}
	case k == "RT98W" || k == "AT-779W":
		return []band{{66000000, 88000000}}
	}
	return m.Bands
}

func (rt98Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && at778ToneIdx(g.Hz10) < 0 {
			return false
		}
		if g.Mode == "DTCS" && (g.Code < 0 || g.Code > 777 || g.Code%10 > 7 || g.Code/10%10 > 7) {
			return false
		}
	}
	return true
}
func (rt98Fam) fitBySet() {}

func (f rt98Fam) empty(img []byte, i int) bool {
	r := f.rec(i)
	return r.F("freq").Int(img) == 0 || !at778Bit(img, rt98Occ, i) || r.Raw(img)[0] == 0xFF
}

func (f rt98Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(i)
	_, mode0 := f.fixed(img)
	c := &Chan{Rx: r.F("freq").Int(img) * 10, Scan: at778Bit(img, rt98Scan, i)}
	off := r.F("offset").Int(img) * 10
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx + off
	case 2:
		c.Tx = c.Rx - off
	}
	if r.F("tx_off").Bool(img) {
		c.TxOff, c.Tx = true, c.Rx
	}
	c.Name = strings.TrimRight(pyName(r.F("name").Raw(img), false), " ")
	c.Narrow = mode0 || r.F("channel_width").Int(img) == 0
	switch p := r.F("txpower").Int(img); {
	case mode0 || p == 0:
		c.Power = m.powerSem(0)
	case p == 1:
		c.Power = m.powerSem(1)
	default:
		c.Power = m.powerSem(2)
	}
	tone := func(tm, val, code, extra, inv string) string {
		switch r.F(tm).Int(img) {
		case 1:
			if v := int(r.F(val).Int(img)); v < len(at778Tones) {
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

func (f rt98Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		at778SetBit(img, rt98Occ, i, false)
		at778SetBit(img, rt98Scan, i, false)
		r.Fill(img, 0xFF)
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
	fixed, mode0 := f.fixed(img)
	if mode0 && i < len(fixed) && c.Rx != fixed[i] {
		return fmt.Errorf("il canale %d è un canale fisso a %s MHz: frequenza non modificabile", i+1, fmtMHz(fixed[i]))
	}
	// da qui in poi nessun errore. Come CHIRP: del canale di prima restano le
	// voci che qui non si vedono e, in simplex, lo scostamento memorizzato
	// (un canale nuovo in simplex ha lo scostamento predefinito di CHIRP, 600 kHz)
	keep := map[string]int64{}
	oldOff := int64(60000)
	if !f.empty(img, i) {
		for _, k := range []string{"busychannellockout", "reverse", "talkaround", "squelch_mode"} {
			keep[k] = r.F(k).Int(img)
		}
		oldOff = r.F("offset").Int(img)
	}
	at778SetBit(img, rt98Occ, i, true)
	at778SetBit(img, rt98Scan, i, c.Scan)
	r.Fill(img, 0)
	r.F("freq").SetInt(img, c.Rx/10)
	d := c.Tx - c.Rx
	switch {
	case mode0:
		// PMR446 e Freenet: niente scostamento; fuori dai canali fissi sola ricezione
		r.F("tx_off").SetBool(img, c.TxOff || i >= len(fixed))
	case c.TxOff:
		r.F("tx_off").SetBool(img, true)
	case d == 0:
		r.F("offset").SetInt(img, oldOff)
	case d > 0:
		r.F("duplex").SetInt(img, 1)
		r.F("offset").SetInt(img, d/10)
	default:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, -d/10)
	}
	name := m.cleanName(c.Name)
	if len(name) > 6 {
		name = name[:6]
	}
	r.F("name").SetRaw(img, []byte(fmt.Sprintf("%-6s", name)))
	if !c.Narrow && !mode0 {
		r.F("channel_width").SetInt(img, 2)
	}
	if !mode0 {
		r.F("txpower").SetInt(img, int64(m.powerIndex(c.Power)))
	}
	side := func(t genTone, tm, val, code, extra, inv string) {
		switch t.Mode {
		case "Tone":
			r.F(tm).SetInt(img, 1)
			r.F(val).SetInt(img, int64(at778ToneIdx(t.Hz10)))
		case "DTCS":
			v := t.Code/100*64 + t.Code/10%10*8 + t.Code%10
			r.F(tm).SetInt(img, 2)
			r.F(code).SetInt(img, int64(v&0xFF))
			r.F(extra).SetInt(img, int64(v>>8))
			r.F(inv).SetBool(img, t.Inv)
		}
	}
	side(tt, "txtmode", "txtone", "txcode", "txdcsextra", "txinv")
	side(rt, "rxtmode", "rxtone", "rxcode", "rxdcsextra", "rxinv")
	r.F("squelch_mode").SetBool(img, rt.Mode != "")
	for k, v := range keep {
		r.F(k).SetInt(img, v)
	}
	return nil
}

// rt98Enter: programmazione e versione; kind sono i 7 byte del tipo di
// radio, band il limite di banda
func (s *rawSess) rt98Enter(m *genModel) (kind []byte, band byte, err error) {
	_ = s.p.Purge()
	b, err := s.at778Cmd([]byte("PROGRAM"), 3)
	switch {
	case err != nil:
		return nil, 0, err
	case len(b) == 0:
		return nil, 0, rErr("la radio non risponde")
	case !bytes.Equal(b, []byte{'Q', 'X', 0x06}):
		s.at778End()
		return nil, 0, rErr("risposta inattesa della radio")
	}
	v, err := s.at778Cmd([]byte{0x02}, 16)
	if err != nil {
		return nil, 0, err
	}
	if len(v) != 16 || v[0] != 'I' || v[15] != 0x06 {
		s.at778End()
		return nil, 0, rErr("risposta inattesa della radio")
	}
	clean := func(x []byte) string { return strings.TrimSpace(strings.ReplaceAll(string(x), "\x00", "")) }
	model, ver := clean(v[1:8]), clean(v[9:15])
	for _, a := range rt98Types[model] {
		if a == ver {
			return v[1:8], v[8], nil
		}
	}
	s.at778End()
	return nil, 0, rErr("modello errato: la radio si identifica come %s (attesa %s)", model+" "+ver, m.Name)
}

func (f rt98Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt98Size, "Collegamento con la radio…")
	if _, _, err := s.rt98Enter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.at778End()
	data := make([]byte, 0, rt98Size)
	for a := 0; a < rt98Size; a += at778Block {
		prog(a, rt98Size, "Lettura…")
		b, err := s.at778Read(a)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(rt98Size, rt98Size, "Lettura completata")
	return data, "", nil
}

func (f rt98Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, rt98Size, "Collegamento con la radio…")
	kind, band, err := s.rt98Enter(m)
	if err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.at778End()
	// come CHIRP: il tipo e il limite di banda della radio devono essere quelli del file
	if !bytes.Equal(kind, img[rt98Type:rt98Type+7]) {
		return "", rErr("modello errato: la radio si identifica come %s (attesa %s)", strings.TrimRight(string(kind), "\x00"), rt98Kind(img))
	}
	if band != img[rt98Mode] {
		return "", rErr("il limite di banda della radio è diverso da quello del file: scrittura non eseguita")
	}
	for _, z := range rt98Ranges {
		for a := z[0]; a < z[1]; a += at778Block {
			prog(a, rt98Size, "Scrittura…")
			cmd := append([]byte{'W', byte(a >> 8), byte(a), at778Block}, img[a:a+at778Block]...)
			cmd = append(cmd, at778Sum(cmd[1:]), 0x06)
			b, err := s.at778Cmd(cmd, 1)
			if err != nil {
				return "", err
			}
			if len(b) != 1 || b[0] != 0x06 {
				return "", rErr("la radio non ha confermato il blocco 0x%04X", a)
			}
		}
	}
	prog(rt98Size, rt98Size, "Scrittura completata")
	return "", nil
}
