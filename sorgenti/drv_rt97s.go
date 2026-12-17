// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// retevis_rt97s.py (4.64).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.64 (punto 5): ripetitore GMRS Retevis RT97S, con il driver di CHIRP.
// 16 canali senza nome. Le frequenze sono quelle viste dal ripetitore: la
// ricezione è uno degli otto ingressi GMRS (da 467,550 a 467,725 MHz) e la
// trasmissione è sempre 5 MHz più in basso. Toni: subtono o codice DCS, in
// ricezione e in trasmissione, anche diversi (0xFFFF = nessuno; subtono in
// decimi di Hz scritto in cifre decimali; DCS con il bit 0x8000, invertito con
// 0x4000).
//
// Cavo: «PROGRAM» → 06; 02 → otto byte che cominciano con «P3118»; 06 → 06;
// 07 → 4E. Lettura «R» + indirizzo + 10: la radio risponde «W» + indirizzo + 10,
// 16 byte e la loro somma. Scrittura «W» + indirizzo + 10 + 16 byte + somma →
// 06. Si scrivono solo le zone 0x0000-0x034F e 0x0380-0x03BF. Alla fine «E».

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"time"
)

type rt97sFam struct{}

const rt97sFormat = `
#seekto 0x0010;
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  ul16 rxtone;
  ul16 txtone;
  u8 unknown12;
  u8 unknown13;
  u8 unknown_hi:3,
     highpower:1,
     narrow:1,
     unknown_lo:3;
  u8 unknown15;
} memory[16];
#seekto 0x0330;
struct {
  u8 unknown0_hi:7,
     tail:1;
  u8 opt_bit7:1,
     transit:1,
     opt_bit5:1,
     keylock:1,
     opt_lo:4;
  u8 unknown1;
  u8 unknown2;
  u8 squelch;
  u8 unknown3;
  u8 relay;
} settings;
`

const (
	rt97sSize  = 0x03C0
	rt97sShift = 5000000 // la trasmissione del ripetitore è sempre 5 MHz sotto la ricezione
)

var (
	rt97sMem    = bwMust(rt97sFormat)
	rt97sWrite  = [][2]int{{0x0000, 0x0350}, {0x0380, 0x03C0}}
	rt97sInputs = []int64{467550000, 467575000, 467600000, 467625000, 467650000, 467675000, 467700000, 467725000}
)

func init() {
	genRegister(&genModel{ID: "rt-rt97s", Vendor: "Retevis", Model: "RT97S", RClass: "RT97SRadio", Name: "Retevis RT97S",
		Slots: 16, First: 1, NameMax: 0, Narrow: true, NoTxOff: true, DCS: dtcsCodes,
		Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Alta 10 W", 10, 0}},
		Bands:  []band{{462550000, 462750000}, {467550000, 467750000}}, Baud: 9600, Fam: rt97sFam{},
		Notes: "Ripetitore GMRS: 16 canali senza nome. Le frequenze sono quelle viste dal ripetitore: la ricezione è uno degli otto ingressi GMRS " +
			"(da 467,550 a 467,725 MHz) e la trasmissione è sempre 5 MHz più in basso. Chi usa il ripetitore fa il contrario: ascolta sull'uscita e trasmette sull'ingresso. " +
			"«Identifica» non lo cerca, la scheda si sceglie a mano. Driver di CHIRP, provato con una radio simulata: prima la sola lettura."})
}

func (rt97sFam) layout(m *genModel) *bwEl { return rt97sMem }
func (rt97sFam) rec(i int) *bwEl          { return rt97sMem.F("memory").I(i) }

func (rt97sFam) Match(m *genModel, img []byte) bool { return len(img) == rt97sSize }

// noIdent: il saluto «PROGRAM» è lo stesso di altre famiglie; la scheda si sceglie a mano
func (rt97sFam) noIdent() {}

func (rt97sFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(ctcssList, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (rt97sFam) fitBySet() {}

func (f rt97sFam) used(img []byte, i int) bool {
	return !bytes.Equal(f.rec(i).Raw(img), bytes.Repeat([]byte{0xFF}, 16))
}

// rt97sToneDec, rt97sToneEnc: _get_tone_val e _set_tone_val di KenwoodToneModel
// con cifre decimali scritte come esadecimali, per i subtoni e per i codici DCS
func rt97sToneDec(v int64) string {
	if v == 0xFFFF || v == 0 {
		return ""
	}
	if v&0x8000 != 0 {
		code, err := strconv.Atoi(fmt.Sprintf("%03x", v&0x07FF))
		if err != nil {
			return ""
		}
		return genTone{Mode: "DTCS", Code: code, Inv: v&0x4000 != 0}.String()
	}
	hz10, err := strconv.Atoi(fmt.Sprintf("%04x", v&0x7FFF))
	if err != nil {
		return ""
	}
	return fmtTone(hz10)
}

func rt97sToneEnc(t genTone) int64 {
	switch t.Mode {
	case "DTCS":
		v, _ := strconv.ParseInt(strconv.Itoa(t.Code), 16, 64)
		v |= 0x8000
		if t.Inv {
			v += 0x4000
		}
		return v
	case "Tone":
		v, _ := strconv.ParseInt(strconv.Itoa(t.Hz10), 16, 64)
		return v
	}
	return 0xFFFF
}

// Locked: la ricezione è uno degli otto ingressi GMRS e la trasmissione è sempre
// 5 MHz più in basso; un canale di sola ricezione non esiste
func (rt97sFam) Locked(m *genModel, i int, old, want *Chan) error {
	if want == nil {
		return nil
	}
	ok := false
	for _, x := range rt97sInputs {
		ok = ok || want.Rx == x
	}
	if !ok {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(want.Rx))
	}
	if want.TxOff || want.Tx != want.Rx-rt97sShift {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(want.Tx))
	}
	return nil
}

func (f rt97sFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f rt97sFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 16 {
		f.rec(i).SetRaw(img, raw)
	}
}

func (f rt97sFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Tx: r.F("txfreq").Int(img) * 10, Scan: true,
		Narrow: r.F("narrow").Bool(img), Power: 2}
	if r.F("highpower").Bool(img) {
		c.Power = 0
	}
	c.TxTone = rt97sToneDec(r.F("txtone").Int(img))
	c.RxTone = rt97sToneDec(r.F("rxtone").Int(img))
	return c
}

func (f rt97sFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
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
	if err := f.Locked(m, i, nil, c); err != nil {
		return err
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !f.used(img, i) {
		r.Fill(img, 0x00)
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	r.F("txfreq").SetInt(img, c.Tx/10)
	r.F("txtone").SetInt(img, rt97sToneEnc(t))
	r.F("rxtone").SetInt(img, rt97sToneEnc(rt))
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("highpower").SetBool(img, m.powerIndex(c.Power) == 1)
	return nil
}

func (s *rawSess) rt97sEnter() error {
	if err := s.send([]byte("PROGRAM")); err != nil {
		return err
	}
	b, err := s.read(1, 2*time.Second)
	if err != nil {
		return err
	}
	if b[0] != 0x06 {
		return rErr("risposta inattesa della radio (%02X)", b[0])
	}
	if err := s.send([]byte{0x02}); err != nil {
		return err
	}
	id, err := s.read(8, 2*time.Second)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(id, []byte("P3118")) {
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", printable(id), "P3118")
	}
	for _, st := range [][2]byte{{0x06, 0x06}, {0x07, 0x4E}} {
		if err := s.send([]byte{st[0]}); err != nil {
			return err
		}
		if b, err = s.read(1, 2*time.Second); err != nil {
			return err
		}
		if b[0] != st[1] {
			return rErr("risposta inattesa della radio (%02X)", b[0])
		}
	}
	return nil
}

func rt97sSum(d []byte) byte {
	var s byte
	for _, c := range d {
		s += c
	}
	return s
}

func (f rt97sFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt97sSize, "Collegamento con la radio…")
	if err := s.rt97sEnter(); err != nil {
		return nil, "", genFail("Collegamento", err)
	}
	img := make([]byte, 0, rt97sSize)
	for a := 0; a < rt97sSize; a += 16 {
		head := []byte{'R', byte(a >> 8), byte(a), 16}
		if err := s.send(head); err != nil {
			return nil, "", err
		}
		b, err := s.read(21, 2*time.Second)
		if err != nil {
			return nil, "", err
		}
		head[0] = 'W'
		if !bytes.Equal(b[:4], head) {
			return nil, "", rErr("risposta inattesa della radio (% X)", b[:4])
		}
		if rt97sSum(b[4:20]) != b[20] {
			return nil, "", rErr("somma di controllo errata: ripeti la lettura")
		}
		img = append(img, b[4:20]...)
		prog(len(img), rt97sSize, "Lettura…")
	}
	_ = s.send([]byte("E"))
	prog(rt97sSize, rt97sSize, "Lettura completata")
	return img, "", nil
}

func (f rt97sFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, rt97sSize, "Collegamento con la radio…")
	if err := s.rt97sEnter(); err != nil {
		return "", genFail("Collegamento", err)
	}
	total, done := 0, 0
	for _, w := range rt97sWrite {
		total += w[1] - w[0]
	}
	for _, w := range rt97sWrite {
		for a := w[0]; a < w[1]; a += 16 {
			d := img[a : a+16]
			pkt := append([]byte{'W', byte(a >> 8), byte(a), 16}, d...)
			if err := s.send(append(pkt, rt97sSum(d))); err != nil {
				return "", err
			}
			b, err := s.read(1, 2*time.Second)
			if err != nil {
				return "", err
			}
			if b[0] != 0x06 {
				return "", rErr("risposta inattesa della radio (%02X) durante la scrittura", b[0])
			}
			done += 16
			prog(done, total, "Scrittura…")
		}
	}
	_ = s.send([]byte("E"))
	prog(total, total, "Scrittura completata")
	return "", nil
}
