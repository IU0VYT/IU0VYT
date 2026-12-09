// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// v8plus.py e v6.py (4.58).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.58: palmari UHF Weierwei VEV-V8 Plus e VEV-V6, con i driver di CHIRP.
// Nessuna delle due ha i nomi dei canali né il DCS (i driver di CHIRP non li
// conoscono).
//
// VEV-V8 Plus: 199 canali da 16 byte dall'inizio di una memoria di 0x2000
// byte. Frequenze in 3 byte BCD (kHz) più un byte con 0x08 = +500 Hz. Toni:
// posizione (da 1) in un elenco di 47, con un byte di presenza (0x81
// trasmissione, 0x82 ricezione). Collegamento della famiglia Leixen (9600
// baud, pacchetti con XOR), con un saluto suo e la risposta «Linton».
//
// VEV-V6: 128 canali da 14 byte in 8 pagine da 256 byte (18 canali e 4 byte
// di riempimento per pagina). Frequenza in passi da 100 kHz più una parte
// fine in passi da 5 o 6,25 kHz; scostamento allo stesso modo, fino a 25,5
// MHz. Collegamento a 2400 baud: «DONE», pausa, «FEIJIE» → 18 byte; 'R' 16
// indirizzo(2) → 06 + 16 byte; 'W' 16 indirizzo(2) + dati → 06; «DONE».
// Le pagine stanno a 0xA000 + n·0x200.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

const v8pFormat = `
#seekto 0x0310;
struct {
  u8 rx_freq[4];
  u8 tx_freq[4];
  u8 rx_tone;
  u8 rx_tone_flag;
  u8 tx_tone;
  u8 tx_tone_flag;
  u8 unknown12;
  u8 unknown13;
  u8 highpower:1,
     wide:1,
     unknown14:6;
  u8 unknown15;
} memory[199];
`

const v6Format = `
struct {
  struct {
    u16 freq;
    u8  unknown1:1,
        wide:1,
        unknown2:1,
        fine:5;
    u8  unknown3;
    u8  offset;
    u8  offset_down:1,
        offset_up:1,
        unknown4:1,
        offset_fine:5;
    u8  rtone;
    u8  ttone;
    u8  unknown8:6,
        high_power:1,
        unknown8b:1;
    u8  unknown9:1,
        unknown9b:1,
        step_5k:1,
        unknown9c:1,
        unknown9d:1,
        no_tx_tone:2,
        rx_tone:1;
    u8  unknown10[4];
  } ch[18];
  u8 pad[4];
} page[8];
`

const (
	v8pSize  = 0x2000
	v8pSlots = 199
	v6Size   = 0x0800
	v6Slots  = 128
	v6Page   = 18
	v6Block  = 16
)

var (
	v8pMem = bwMust(v8pFormat)
	v6Mem  = bwMust(v6Format)
	// toni della V8 Plus: 63,0 Hz e poi quelli di CHIRP fino a 229,1 Hz, nell'ordine del driver
	v8pTones = []int{630, 670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273, 1318, 1365, 1413,
		1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966, 1995, 2035, 2065, 2107, 2181, 2257, 2291}
	v8pHello    = []byte{0x02, 0x06, 0x46, 0x4C, 0x74, 0x06, 0x45, 0x04, 0x3D} // l'ultimo byte è lo XOR degli altri
	v8pHelloAck = []byte("\x06\x06Linton\x3E")
)

type v8pFam struct{}
type v6Fam struct{}

func init() {
	pw := []genPower{{"Alta 5 W", 5, 0}, {"Bassa 1 W", 1, 2}}
	genRegister(&genModel{ID: "ww-vev-v8plus", Vendor: "Weierwei", Model: "VEV-V8 Plus", RClass: "VEVV8PlusRadio", Name: "Weierwei VEV-V8 Plus",
		Slots: v8pSlots, First: 1, NameMax: 0, Powers: pw, Bands: []band{{400000000, 470000000}}, Narrow: true, Baud: 9600, Fam: v8pFam{},
		Notes: "199 canali senza nome e senza DCS; frequenze a passi di 500 Hz. " + chirpExpNote},
		&genModel{ID: "ww-vev-v6", Vendor: "Weierwei", Model: "VEV-V6", RClass: "VEVV6Radio", Name: "Weierwei VEV-V6",
			Slots: v6Slots, First: 1, NameMax: 0, Powers: pw, Bands: []band{{400000000, 470000000}}, Narrow: true, NoTxOff: true, Baud: 2400, Fam: v6Fam{},
			Notes: "128 canali senza nome e senza DCS; passi di 5 o 6,25 kHz, scostamento fino a 25,5 MHz. " + chirpExpNote})
}

// ---------------------------------------------------------------- VEV-V8 Plus

func (v8pFam) layout(m *genModel) *bwEl { return v8pMem }
func (v8pFam) rec(i int) *bwEl          { return v8pMem.F("memory").I(i) }
func (f v8pFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}
func (f v8pFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 16 {
		f.rec(i).SetRaw(img, raw)
	}
}

// Match: CHIRP riconosce i suoi file solo dai dati aggiuntivi; qui la
// lunghezza e, nei canali, solo frequenze in BCD o posizioni vuote
func (f v8pFam) Match(m *genModel, img []byte) bool {
	if len(img) != v8pSize {
		return false
	}
	some := false
	for i := 0; i < v8pSlots; i++ {
		raw := f.rec(i).Raw(img)
		if _, ok := v8pFreq(raw[:4]); ok {
			some = true
		} else if !bytes.Equal(raw[:3], []byte{0xFF, 0xFF, 0xFF}) {
			return false
		}
	}
	return some
}

func (v8pFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "DTCS" || g.Mode == "Tone" && icomIndex(v8pTones, g.Hz10) < 0 {
			return false
		}
	}
	return true
}
func (v8pFam) fitBySet() {}
func (v8pFam) noIdent()  {}

// v8pFreq: 3 byte BCD di kHz più il bit dei 500 Hz; falso se non è BCD
func v8pFreq(raw []byte) (int64, bool) {
	var khz int64
	for _, b := range raw[:3] {
		if b>>4 > 9 || b&0x0F > 9 {
			return 0, false
		}
		khz = khz*100 + int64(b>>4)*10 + int64(b&0x0F)
	}
	hz := khz * 1000
	if raw[3]&0x08 != 0 {
		hz += 500
	}
	return hz, true
}

func v8pFreqEnc(hz int64) []byte {
	khz := hz / 1000
	out := make([]byte, 4)
	for k := 2; k >= 0; k-- {
		out[k] = byte(khz/10%10<<4 | khz%10)
		khz /= 100
	}
	if hz%1000 != 0 {
		out[3] = 0x08
	}
	return out
}

func (f v8pFam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	rx, ok := v8pFreq(r.F("rx_freq").Raw(img))
	if !ok || rx == 0 {
		return nil
	}
	c := &Chan{Rx: rx, Tx: rx, Scan: true, Narrow: !r.F("wide").Bool(img)}
	if tx, ok := v8pFreq(r.F("tx_freq").Raw(img)); !ok || tx == 0 {
		c.TxOff = true
	} else {
		c.Tx = tx
	}
	if !r.F("highpower").Bool(img) {
		c.Power = 2
	}
	tone := func(s string, flag int64) string {
		p := int(r.F(s+"_tone").Int(img)) - 1
		if r.F(s+"_tone_flag").Int(img) != flag || p == 0xFE || p < 0 || p >= len(v8pTones) {
			return ""
		}
		return fmtTone(v8pTones[p])
	}
	c.TxTone, c.RxTone = tone("tx", 0x81), tone("rx", 0x82)
	return c
}

// Set come set_memory di CHIRP: il record non riparte da capo (i byte non
// conosciuti restano), l'ultimo byte diventa 0x70 se era 0x00 o 0xFF
func (f v8pFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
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
	if c.Rx <= 0 || c.Rx%500 != 0 || c.Rx >= 1000000000 || !c.TxOff && (c.Tx <= 0 || c.Tx%500 != 0 || c.Tx >= 1000000000) {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	r.F("rx_freq").SetRaw(img, v8pFreqEnc(c.Rx))
	if c.TxOff {
		r.F("tx_freq").Fill(img, 0xFF)
	} else {
		r.F("tx_freq").SetRaw(img, v8pFreqEnc(c.Tx))
	}
	side := func(t genTone, s string, flag int64) {
		if t.Mode == "Tone" {
			r.F(s+"_tone").SetInt(img, int64(icomIndex(v8pTones, t.Hz10)+1))
			r.F(s+"_tone_flag").SetInt(img, flag)
		} else {
			r.F(s+"_tone").SetInt(img, 0xFF)
			r.F(s+"_tone_flag").SetInt(img, 0)
		}
	}
	side(tt, "tx", 0x81)
	side(rt, "rx", 0x82)
	r.F("highpower").SetBool(img, m.powerIndex(c.Power) == 0)
	r.F("wide").SetBool(img, !c.Narrow)
	if u := r.F("unknown15"); u.Int(img) == 0x00 || u.Int(img) == 0xFF {
		u.SetInt(img, 0x70)
	}
	return nil
}

// v8pEnter: fino a 12 saluti a mezzo secondo l'uno dall'altro (la radio si
// sveglia con il primo), poi lo scambio di conferme della famiglia Leixen
func (s *rawSess) v8pEnter() error {
	var last error
	for k := 0; k < 12; k++ {
		if k > 0 {
			if err := s.sleep(500 * time.Millisecond); err != nil {
				return err
			}
			_ = s.p.Purge()
		}
		if err := s.send(v8pHello); err != nil {
			return err
		}
		b := readUpTo(s.ctx, s.p, len(v8pHelloAck), 250*time.Millisecond)
		if s.ctx.Err() != nil {
			return errCancelled
		}
		switch {
		case len(b) == 0:
			last = rErr("la radio non risponde")
			continue
		case len(b) != len(v8pHelloAck) || !bytes.Equal(b[:2], v8pHelloAck[:2]) || !bytes.EqualFold(b[2:8], v8pHelloAck[2:8]) || b[8] != xorSum(b[:8]):
			last = rErr("ingresso in programmazione rifiutato (% X)", b)
			continue
		}
		if last = s.leixenAck(); last == nil || last == errCancelled {
			return last
		}
	}
	return last
}

func xorSum(b []byte) byte {
	var x byte
	for _, v := range b {
		x ^= v
	}
	return x
}

func (f v8pFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, v8pSize, "Collegamento con la radio…")
	if err := s.v8pEnter(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.leixenFinish()
	data := make([]byte, 0, v8pSize)
	for a := 0; a < v8pSize; a += leixenBlock {
		prog(a, v8pSize, "Lettura…")
		b, err := s.leixenRead(a)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(v8pSize, v8pSize, "Lettura completata")
	return data, "", nil
}

func (f v8pFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != v8pSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, v8pSize, "Collegamento con la radio…")
	if err := s.v8pEnter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.leixenFinish()
	for a := 0; a < v8pSize; a += leixenBlock {
		prog(a, v8pSize, "Scrittura…")
		if err := s.send(leixenFrame('W', a, img[a:a+leixenBlock])); err != nil {
			return "", err
		}
		if err := s.leixenAck(); err != nil {
			if err == errCancelled {
				return "", err
			}
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	prog(v8pSize, v8pSize, "Scrittura completata")
	return "", nil
}

// ---------------------------------------------------------------- VEV-V6

func (v6Fam) layout(m *genModel) *bwEl { return v6Mem }
func (v6Fam) rec(i int) *bwEl          { return v6Mem.F("page").I(i / v6Page).F("ch").I(i % v6Page) }
func (f v6Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}
func (f v6Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 14 {
		f.rec(i).SetRaw(img, raw)
	}
}

// Match: la lunghezza e, canale per canale, una frequenza nella banda della
// radio oppure una posizione vuota
func (f v6Fam) Match(m *genModel, img []byte) bool {
	if len(img) != v6Size {
		return false
	}
	some := false
	for i := 0; i < v6Slots; i++ {
		c := f.Get(m, img, i)
		if c == nil {
			continue
		}
		if c.Rx < 300000000 || c.Rx > 600000000 {
			return false
		}
		some = true
	}
	return some
}

func (v6Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "DTCS" || g.Mode == "Tone" && icomIndex(chirpTones, g.Hz10) < 0 {
			return false
		}
	}
	return true
}
func (v6Fam) fitBySet() {}
func (v6Fam) noIdent()  {}

func (f v6Fam) empty(img []byte, i int) bool {
	raw := f.rec(i).Raw(img)
	return bytes.Equal(raw, bytes.Repeat([]byte{0xFF}, 14)) || raw[0] == 0xFF && raw[1] == 0xFF
}

func (f v6Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(i)
	step := int64(6250)
	if r.F("step_5k").Bool(img) {
		step = 5000
	}
	c := &Chan{Rx: r.F("freq").Int(img)*100000 + r.F("fine").Int(img)*step, Scan: true, Narrow: !r.F("wide").Bool(img)}
	mag := r.F("offset").Int(img)*100000 + r.F("offset_fine").Int(img)*step
	up, down := r.F("offset_up").Bool(img), r.F("offset_down").Bool(img)
	switch {
	case up && down:
		c.Tx = c.Rx
	case down:
		c.Tx = c.Rx - mag
	default:
		c.Tx = c.Rx + mag
	}
	if !r.F("high_power").Bool(img) {
		c.Power = 2
	}
	tone := func(f string) string {
		if p := int(r.F(f).Int(img)); p < len(chirpTones) {
			return fmtTone(chirpTones[p])
		}
		return ""
	}
	if r.F("rx_tone").Bool(img) {
		c.RxTone = tone("rtone")
	}
	if r.F("no_tx_tone").Int(img) != 3 {
		c.TxTone = tone("ttone")
	}
	return c
}

// v6Split: parte da 100 kHz e parte fine di una frequenza o di uno
// scostamento; falso se non è un multiplo esatto del passo
func v6Split(hz, step int64) (int64, int64, bool) {
	return hz / 100000, hz % 100000 / step, hz%100000%step == 0
}

// Set come set_memory di CHIRP: il record non riparte da capo. Il passo è di
// 5 kHz se ricezione e scostamento sono multipli di 5 kHz, altrimenti di
// 6,25 kHz; qui una frequenza o uno scostamento che non è un multiplo esatto
// del passo è un errore (CHIRP lo arrotonda).
func (f v6Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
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
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	d := c.Tx - c.Rx
	ad := d
	if ad < 0 {
		ad = -ad
	}
	step := int64(6250)
	if c.Rx%5000 == 0 && d%5000 == 0 {
		step = 5000
	}
	coarse, fine, ok := v6Split(c.Rx, step)
	oc, of, ok2 := v6Split(ad, step)
	if c.Rx <= 0 || coarse >= 0xFFFF || !ok {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if !ok2 || ad > 25500000 {
		return fmt.Errorf("la radio non può memorizzare lo scostamento fra ricezione e trasmissione di questo canale")
	}
	if d == 0 {
		oc, of = 0x0A, 0
	}
	r.F("freq").SetInt(img, coarse)
	r.F("fine").SetInt(img, fine)
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("offset").SetInt(img, oc)
	r.F("offset_fine").SetInt(img, of)
	r.F("offset_up").SetBool(img, d >= 0)
	r.F("offset_down").SetBool(img, d <= 0)
	r.F("unknown3").SetInt(img, 0)
	idx := func(t genTone) int64 {
		if t.Mode == "Tone" {
			return int64(icomIndex(chirpTones, t.Hz10))
		}
		return 0
	}
	r.F("rtone").SetInt(img, idx(rt))
	r.F("ttone").SetInt(img, idx(tt))
	r.F("high_power").SetBool(img, m.powerIndex(c.Power) == 0)
	r.F("unknown8b").SetInt(img, 0)
	r.F("unknown9").SetInt(img, 0)
	r.F("unknown9c").SetInt(img, 0)
	r.F("step_5k").SetBool(img, step == 5000)
	if tt.Mode == "Tone" {
		r.F("no_tx_tone").SetInt(img, 0)
	} else {
		r.F("no_tx_tone").SetInt(img, 3)
	}
	r.F("rx_tone").SetBool(img, rt.Mode == "Tone")
	r.F("unknown10").Fill(img, 0xFF)
	return nil
}

const v6Wait = 2 * time.Second

func v6Addr(a int) int { return 0xA000 + a/0x100*0x200 + a%0x100 }

// v6Enter: «DONE» (chiude una sessione rimasta aperta), pausa, «FEIJIE»; la
// radio risponde con 18 byte che CHIRP non controlla
func (s *rawSess) v6Enter() error {
	_ = s.p.Purge()
	if err := s.send([]byte("DONE")); err != nil {
		return err
	}
	if err := s.sleep(350 * time.Millisecond); err != nil {
		return err
	}
	if err := s.send([]byte("FEIJIE")); err != nil {
		return err
	}
	b := readUpTo(s.ctx, s.p, 18, v6Wait)
	switch {
	case s.ctx.Err() != nil:
		return errCancelled
	case len(b) == 0:
		return rErr("la radio non risponde")
	case len(b) != 18:
		return rErr("risposta inattesa della radio")
	}
	return nil
}

func (f v6Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, v6Size, "Collegamento con la radio…")
	if err := s.v6Enter(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.send([]byte("DONE"))
	data := make([]byte, 0, v6Size)
	for a := 0; a < v6Size; a += v6Block {
		prog(a, v6Size, "Lettura…")
		x := v6Addr(a)
		if err := s.send([]byte{'R', v6Block, byte(x >> 8), byte(x)}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 1+v6Block, v6Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != 1+v6Block || b[0] != 0x06 {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", x))
		}
		data = append(data, b[1:]...)
	}
	prog(v6Size, v6Size, "Lettura completata")
	return data, "", nil
}

func (f v6Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != v6Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, v6Size, "Collegamento con la radio…")
	if err := s.v6Enter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.send([]byte("DONE"))
	for a := 0; a < v6Size; a += v6Block {
		prog(a, v6Size, "Scrittura…")
		x := v6Addr(a)
		if err := s.send(append([]byte{'W', v6Block, byte(x >> 8), byte(x)}, img[a:a+v6Block]...)); err != nil {
			return "", err
		}
		b := readUpTo(ctx, s.p, 1, v6Wait)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		if len(b) != 1 || b[0] != 0x06 {
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", x))
		}
	}
	prog(v6Size, v6Size, "Scrittura completata")
	return "", nil
}
