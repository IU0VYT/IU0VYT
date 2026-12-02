// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: anytone778uv.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.50: veicolari della famiglia AnyTone AT-778UV (anytone778uv.py di CHIRP):
// AnyTone AT-778UV e AT-778UV VOX, Retevis RT95 e RT95 VOX, CRT Micron UV e
// Micron UV V2, Midland DBR2500, Yedro YC-M04VUS. 200 canali (1-200).
//
// 9600 baud. «PROGRAM» → «QX» 06; 02 → 16 byte: «I», modello (7), limite di
// banda, versione (6), 06. Lettura: «R», indirizzo (2 byte), 0x10 → «W»,
// indirizzo, 0x10, 16 byte, somma (di indirizzo, lunghezza e dati), 06.
// Scrittura: «W», indirizzo, 0x10, 16 byte, somma, 06 → 06. Fine: «END».
// Memoria da 0x0000 a 0x329F; canali da 32 byte, mappe dei canali occupati e
// di quelli in scansione a 0x1940 e 0x1960, limite di banda a 0x326D.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

const at778Format = `
struct {
  bbcd freq[4];
  bbcd offset[4];
  u8 unknown1;
  u8 talkaround:1,
     scramble:1,
     unknown:2,
     txpower:2,
     duplex:2;
  u8 unknown_bits1:4,
     channel_width:2,
     reverse:1,
     tx_off:1;
  u8 unknown_bits2:4,
     dtcs_decode_en:1,
     ctcss_decode_en:1,
     dtcs_encode_en:1,
     ctcss_encode_en:1;
  u8 ctcss_dec_tone;
  u8 ctcss_enc_tone;
  u8 dtcs_decode_code;
  u8 unknown_bits6:6,
     dtcs_decode_invert:1,
     dtcs_decode_code_highbit:1;
  u8 dtcs_encode_code;
  u8 unknown_bits7:6,
     dtcs_encode_invert:1,
     dtcs_encode_code_highbit:1;
  u8 unknown_bits4:6,
     busy_channel_lockout:2;
  u8 unknown6;
  u8 unknown_bits5:7,
     tone_squelch_en:1;
  u8 unknown7;
  u8 unknown8;
  u8 unknown9;
  char name[6];
  ul16 customctcss;
} memory[200];
#seekto 0x1940;
struct {
  u8 occupied_bitfield[32];
  u8 scan_enabled_bitfield[32];
} memory_status;
`

const (
	at778Size  = 0x32A0
	at778Block = 0x10
	at778Band  = 0x326D
	at778Occ   = 0x1940
	at778Scan  = 0x1960
)

// attesa di una risposta (CHIRP aspetta mezzo secondo: qui più larga)
var at778Wait = time.Second

type at778Opt struct {
	types   map[string][]string // modello → versioni ammesse (risposta al comando 02)
	nameLen int                 // 5; 6 sui modelli con il VOX
}

type at778Fam struct{}

func at778o(m *genModel) *at778Opt { return m.Opt.(*at778Opt) }

// identGroup: «PROGRAM» a 9600 baud è anche il saluto dei palmari AnyTone e di
// alcune Kenwood TK, ma qui il cavo rimanda l'eco dei byte inviati e i loro
// driver si fermano all'eco: questa famiglia fa il suo tentativo a parte
func (o *at778Opt) identGroup() string { return "at778" }

// dtcs512: tutti i 512 codici (cifre da 0 a 7), come ALL_DTCS_CODES di CHIRP
func dtcs512() []int {
	out := make([]int, 0, 512)
	for a := 0; a < 8; a++ {
		for b := 0; b < 8; b++ {
			for c := 0; c < 8; c++ {
				out = append(out, a*100+b*10+c)
			}
		}
	}
	return out
}

// at778Tones: subtoni nell'ordine della radio (0 = 62,5 Hz, poi i 50 soliti)
var at778Tones = append([]int{625}, chirpTones...)

func init() {
	note := "Veicolare: collega il cavo di programmazione, poi accendi la radio. 200 canali (1-200); le gamme di frequenza " +
		"dipendono dal limite di banda impostato nella radio. Il blocco su canale occupato dei canali si conserva. Driver di " +
		"CHIRP (sperimentale), provato con una radio simulata: prima la sola lettura."
	mk := func(id, vendor, model, rclass string, nameLen int, types map[string][]string) *genModel {
		return &genModel{ID: id, Vendor: vendor, Model: model, RClass: rclass, Name: vendor + " " + model,
			Slots: 200, First: 1, NameMax: nameLen, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789- ",
			Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Media 10 W", 10, 1}, {"Alta 25 W", 25, 0}},
			Bands:  []band{{136000000, 174000000}, {400000000, 490000000}},
			Narrow: true, HasScan: true, DCS: dtcs512(), Baud: 9600, Fam: at778Fam{},
			Opt: &at778Opt{types: types, nameLen: nameLen}, Notes: note}
	}
	v1 := []string{"V100"}
	genRegister(
		mk("at-778uv", "AnyTone", "778UV", "AnyTone778UV", 5, map[string][]string{"AT778UV": {"V100", "V200"}}),
		mk("rt-rt95", "Retevis", "RT95", "RetevisRT95", 5, map[string][]string{"RT95": v1}),
		mk("crt-micronuv", "CRT", "Micron UV", "CRTMicronUV", 5, map[string][]string{"MICRON": v1}),
		mk("mid-dbr2500", "Midland", "DBR2500", "MidlandDBR2500", 5, map[string][]string{"DBR2500": v1}),
		mk("yed-ycm04vus", "Yedro", "YC-M04VUS", "YedroYCM04vus", 5, map[string][]string{"YCM04UV": v1}),
		mk("at-778uvvox", "AnyTone", "778UV VOX", "AnyTone778UVvox", 6, map[string][]string{"778UV-P": v1}),
		mk("rt-rt95vox", "Retevis", "RT95 VOX", "RetevisRT95vox", 6, map[string][]string{"RT95-P": v1}),
		mk("crt-micronuvv2", "CRT", "Micron UV V2", "CRTMicronUVvox", 6, map[string][]string{"MICRONP": v1}),
	)
}

func (at778Fam) mem() *bwEl                 { return bwMust(at778Format) }
func (f at778Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f at778Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

func at778Bit(img []byte, base, i int) bool { return img[base+i/8]&(1<<(i%8)) != 0 }
func at778SetBit(img []byte, base, i int, v bool) {
	if v {
		img[base+i/8] |= 1 << (i % 8)
	} else {
		img[base+i/8] &^= 1 << (i % 8)
	}
}

func (f at778Fam) Rec(m *genModel, img []byte, i int) []byte {
	raw := append([]byte{}, f.rec(i).Raw(img)...)
	var fl byte
	if at778Bit(img, at778Occ, i) {
		fl |= 1
	}
	if at778Bit(img, at778Scan, i) {
		fl |= 2
	}
	return append(raw, fl)
}

func (f at778Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	at778SetBit(img, at778Occ, i, raw[32]&1 != 0)
	at778SetBit(img, at778Scan, i, raw[32]&2 != 0)
}

// Match: la memoria non dice il modello (lo dice la radio al collegamento)
func (f at778Fam) Match(m *genModel, img []byte) bool { return len(img) == at778Size }

// Bands: le gamme secondo il limite di banda scritto nella memoria
func (f at778Fam) Bands(m *genModel, img []byte) []band {
	if len(img) > at778Band {
		switch img[at778Band] {
		case 0:
			return []band{{144000000, 148000000}, {430000000, 440000000}}
		case 2:
			return []band{{144000000, 146000000}, {430000000, 440000000}}
		}
	}
	return m.Bands
}

func (f at778Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !at778Bit(img, at778Occ, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img) * 10, Scan: at778Bit(img, at778Scan, i)}
	off := r.F("offset").Int(img) * 10
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx + off
	case 2:
		c.Tx = c.Rx - off
	case 3:
		c.Tx = off
	}
	if r.F("tx_off").Bool(img) {
		c.TxOff, c.Tx = true, c.Rx
	}
	name := r.F("name").Raw(img)
	if at778o(m).nameLen == 5 {
		name = name[1:]
	}
	c.Name = strings.TrimRight(pyName(name, false), " ")
	c.Narrow = r.F("channel_width").Int(img) == 0
	if p := int(r.F("txpower").Int(img)); p < len(m.Powers) {
		c.Power = m.powerSem(p)
	}
	// toni: come get_memory di CHIRP (un tono in ricezione vale solo con lo
	// squelch a toni acceso; un subtono «personalizzato», 0x33, non è gestito)
	tone := func(en, val string) (string, bool) {
		if !r.F(en).Bool(img) {
			return "", false
		}
		v := int(r.F(val).Int(img))
		if v >= len(at778Tones) {
			return "", false
		}
		return fmtTone(at778Tones[v]), true
	}
	code := func(en, lo, hi, inv string) (string, bool) {
		if !r.F(en).Bool(img) {
			return "", false
		}
		v := int(r.F(hi).Int(img))*256 + int(r.F(lo).Int(img))
		p := "N"
		if r.F(inv).Bool(img) {
			p = "I"
		}
		return fmt.Sprintf("D%d%d%d%s", v>>6&7, v>>3&7, v&7, p), true
	}
	tt, hasTT := tone("ctcss_encode_en", "ctcss_enc_tone")
	rt, hasRT := tone("ctcss_decode_en", "ctcss_dec_tone")
	tc, hasTC := code("dtcs_encode_en", "dtcs_encode_code", "dtcs_encode_code_highbit", "dtcs_encode_invert")
	rc, hasRC := code("dtcs_decode_en", "dtcs_decode_code", "dtcs_decode_code_highbit", "dtcs_decode_invert")
	tsql := r.F("tone_squelch_en").Bool(img)
	switch {
	case hasTT && hasTC, hasRT && hasRC: // combinazioni che CHIRP non riconosce
	case (hasRT || hasRC) && !tsql:
	default:
		c.TxTone, c.RxTone = tt+tc, rt+rc
	}
	return c
}

// at778ToneIdx: posizione del subtono nella tabella della radio (-1 se non c'è)
func at778ToneIdx(hz10 int) int {
	for k, x := range at778Tones {
		if x == hz10 {
			return k
		}
	}
	return -1
}

func (f at778Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		at778SetBit(img, at778Occ, i, false)
		at778SetBit(img, at778Scan, i, false)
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
	for _, t := range []genTone{tt, rt} {
		switch t.Mode {
		case "Tone":
			if at778ToneIdx(t.Hz10) < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		case "DTCS":
			if t.Code < 0 || t.Code > 777 || t.Code%10 > 7 || t.Code/10%10 > 7 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		}
	}
	// del canale di prima restano il blocco su canale occupato e, in simplex, lo
	// scostamento memorizzato (come nell'interfaccia di CHIRP)
	// (un canale nuovo in simplex ha lo scostamento predefinito di CHIRP, 600 kHz)
	var bcl int64
	oldOff := int64(60000)
	if at778Bit(img, at778Occ, i) {
		bcl, oldOff = r.F("busy_channel_lockout").Int(img), r.F("offset").Int(img)
	}
	at778SetBit(img, at778Occ, i, true)
	at778SetBit(img, at778Scan, i, c.Scan)
	r.Fill(img, 0)
	r.F("freq").SetInt(img, c.Rx/10)
	d := c.Tx - c.Rx
	switch {
	case c.TxOff:
		r.F("tx_off").SetBool(img, true)
	case d == 0:
		r.F("offset").SetInt(img, oldOff)
	case d > 70000000 || d < -70000000:
		r.F("duplex").SetInt(img, 3)
		r.F("offset").SetInt(img, c.Tx/10)
	case d > 0:
		r.F("duplex").SetInt(img, 1)
		r.F("offset").SetInt(img, d/10)
	default:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, -d/10)
	}
	o := at778o(m)
	name := []byte(c.Name)
	if len(name) > o.nameLen {
		name = name[:o.nameLen]
	}
	nb := bytes.Repeat([]byte{' '}, 6)
	if o.nameLen == 5 {
		nb[0] = 0
		copy(nb[1:], name)
	} else {
		copy(nb, name)
	}
	r.F("name").SetRaw(img, nb)
	if !c.Narrow {
		r.F("channel_width").SetInt(img, 2)
	}
	r.F("txpower").SetInt(img, int64(m.powerIndex(c.Power)))
	side := func(t genTone, en, val, cen, lo, hi, inv string) {
		switch t.Mode {
		case "Tone":
			r.F(en).SetBool(img, true)
			r.F(val).SetInt(img, int64(at778ToneIdx(t.Hz10)))
		case "DTCS":
			v := t.Code/100*64 + t.Code/10%10*8 + t.Code%10
			r.F(cen).SetBool(img, true)
			r.F(lo).SetInt(img, int64(v&0xFF))
			r.F(hi).SetInt(img, int64(v>>8&1))
			r.F(inv).SetBool(img, t.Inv)
		}
	}
	side(tt, "ctcss_encode_en", "ctcss_enc_tone", "dtcs_encode_en", "dtcs_encode_code", "dtcs_encode_code_highbit", "dtcs_encode_invert")
	side(rt, "ctcss_decode_en", "ctcss_dec_tone", "dtcs_decode_en", "dtcs_decode_code", "dtcs_decode_code_highbit", "dtcs_decode_invert")
	if rt.Mode != "" {
		r.F("tone_squelch_en").SetBool(img, true)
	}
	// come CHIRP: lo stesso subtono nei due versi è «TSQL», che scrive anche
	// il tono di trasmissione (già fatto sopra); un tono solo in trasmissione
	// non accende lo squelch a toni
	r.F("busy_channel_lockout").SetInt(img, bcl)
	return nil
}

// ---------------------------------------------------------------- collegamento

// cmd: comando e risposta di n byte; l'eco del cavo (la risposta comincia con
// il comando) si toglie, come fa CHIRP
func (s *rawSess) at778Cmd(cmd []byte, n int) ([]byte, error) {
	if err := s.send(cmd); err != nil {
		return nil, err
	}
	b := readUpTo(s.ctx, s.p, n, at778Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	k := min(len(b), len(cmd))
	if k > 0 && bytes.Equal(b[:k], cmd[:k]) {
		b = append(b, readUpTo(s.ctx, s.p, len(cmd)+n-len(b), at778Wait)...)
		if len(b) >= len(cmd) {
			b = b[len(cmd):]
		}
	}
	return b, nil
}

// at778Enter: programmazione e versione; band è il limite di banda della radio
func (s *rawSess) at778Enter(m *genModel) (band byte, err error) {
	_ = s.p.Purge()
	b, err := s.at778Cmd([]byte("PROGRAM"), 3)
	if err != nil {
		return 0, err
	}
	// nessuna risposta: la radio può essere già in programmazione (un tentativo
	// precedente di «Identifica» con lo stesso saluto): si chiede lo stesso la
	// versione, e solo se manca anche quella la radio «non risponde»
	already := len(b) == 0
	if !already && !bytes.Equal(b, []byte{'Q', 'X', 0x06}) {
		return 0, rErr("risposta inattesa della radio")
	}
	v, err := s.at778Cmd([]byte{0x02}, 16)
	if err != nil {
		return 0, err
	}
	if already && len(v) == 0 {
		return 0, rErr("la radio non risponde")
	}
	if len(v) != 16 || v[0] != 'I' || v[15] != 0x06 {
		return 0, rErr("risposta inattesa della radio")
	}
	clean := func(x []byte) string { return strings.TrimSpace(strings.ReplaceAll(string(x), "\x00", "")) }
	model, ver := clean(v[1:8]), clean(v[9:15])
	ok := func(x *genModel) bool {
		for _, a := range at778o(x).types[model] {
			if a == ver {
				return true
			}
		}
		return false
	}
	if ok(m) {
		return v[8], nil
	}
	// la sessione si chiude, così un'altra scheda può riprovare subito
	s.at778End()
	for _, x := range genModels {
		if _, same := x.Fam.(at778Fam); same && x != m && ok(x) {
			return 0, rErr("la radio è un altro modello: apri la scheda «%s»", x.Name)
		}
	}
	return 0, rErr("modello errato: la radio si identifica come %s (attesa %s)", model+" "+ver, m.Name)
}

func (s *rawSess) at778End() {
	_, _ = s.at778Cmd([]byte("END"), 1)
}

func at778Sum(b []byte) byte {
	var x byte
	for _, v := range b {
		x += v
	}
	return x
}

func (s *rawSess) at778Read(a int) ([]byte, error) {
	b, err := s.at778Cmd([]byte{'R', byte(a >> 8), byte(a), at778Block}, at778Block+6)
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return nil, rErr("la radio non risponde")
	}
	if len(b) != at778Block+6 {
		return nil, rErr("lettura del blocco 0x%04X incompleta", a)
	}
	if at778Sum(b[1:at778Block+4]) != b[at778Block+4] {
		return nil, rErr("somma di controllo errata nel blocco 0x%04X", a)
	}
	return b[4 : at778Block+4], nil
}

func (f at778Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, at778Size, "Collegamento con la radio…")
	if _, err := s.at778Enter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.at778End()
	data := make([]byte, 0, at778Size)
	for a := 0; a < at778Size; a += at778Block {
		prog(a, at778Size, "Lettura…")
		b, err := s.at778Read(a)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(at778Size, at778Size, "Lettura completata")
	return data, "", nil
}

func (f at778Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != at778Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, at778Size, "Collegamento con la radio…")
	band, err := s.at778Enter(m)
	if err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.at778End()
	note := ""
	if band != img[at778Band] {
		note = "Il limite di banda della radio è diverso da quello del file: alcuni canali potrebbero non funzionare."
	}
	// come il programma del costruttore e CHIRP: prima una lettura a 0x3B10
	// (la risposta non serve)
	if _, err := s.at778Cmd([]byte{'R', 0x3B, 0x10, at778Block}, at778Block+6); err != nil {
		return "", err
	}
	for a := 0; a < at778Size; a += at778Block {
		prog(a, at778Size, "Scrittura…")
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
	prog(at778Size, at778Size, "Scrittura completata")
	return note, nil
}
