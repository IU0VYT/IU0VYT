// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// d9000.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare Zastone ZT-D9000 (Jishitong D9000), con il driver
// di CHIRP. La radio si presenta come «HRK-2820H».
//
// Memoria di 32768 byte: impostazioni e tabella delle bande fino a 0x1FFF
// (non si toccano), 512 canali da 32 byte a 0x2000, 512 nomi da 16 byte a
// 0x6000 (GBK, 12 byte utili seguiti da quattro FF).
// Canale: frequenza in tre byte, in unità da 5 o da 6,25 kHz (un byte dice
// quale); scostamento in due byte, anche lui in unità da 5 o da 6,25 kHz, e
// verso in un byte (00 simplex, 04 meno, 08 più); toni di ricezione e di
// trasmissione in 4 + 12 bit (tipo 1 = subtono in ricezione, 5 = subtono in
// trasmissione; valore in decimi di Hz); un byte 04 per la banda larga, 00 per
// la stretta; il canale c'è se il byte 16 vale 01 e il byte 6 vale 06.
// Il DCS non è stato riconosciuto dall'autore del driver: un tono di un tipo
// sconosciuto non si mostra e non si tocca. La potenza non è nel canale.
//
// Collegamento a 19200 baud, pacchetti fra 02 e 03: «collegati» (fino a 60
// tentativi, la radio risponde ACK), richiesta della banda (risposta di 21
// byte), lettura a blocchi di 64 byte (risposta con indirizzo, lunghezza, dati
// e somma: somma dei byte meno 25), scrittura a blocchi di 64 byte da 0x0400
// in poi, preceduta dai due byte a 0x000C, ogni blocco confermato con ACK
// (NAK = da ripetere); «fine» alla chiusura. Dopo la scrittura la radio si
// riavvia e per una decina di secondi non risponde.
//
// Come CHIRP: nella banda aeronautica una frequenza che sta 20 kHz sopra un
// canale da 25 kHz si legge come il canale successivo.
// Differenze volute: una frequenza o uno scostamento che la radio non può
// memorizzare esattamente sono rifiutati (CHIRP li arrotonda); se la memoria
// letta non comincia con «HRK-2820H» la lettura si ferma.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type d9000Fam struct{}

const d9000Format = `
#seekto 0x2000;
struct {
  u24 freq;
  u8  unknown3;
  u16 offset;
  u8  unknown6;
  u16 rxtone_type:4,
      rxtone_value:12;
  u16 txtone_type:4,
      txtone_value:12;
  u8  freq_unit;
  u8  offset_unit;
  u8  unknown13;
  u8  offset_dir;
  u8  band;
  u8  valid;
  u8  unknown17;
  u8  unknown18[8];
  u8  tail[6];
} memory[512];
#seekto 0x6000;
struct {
  char name[16];
} names[512];
`

const (
	d9000Size  = 0x8000
	d9000Block = 64
	d9000Magic = "HRK-2820H"
)

var (
	d9000Mem     = bwMust(d9000Format)
	d9000Connect = []byte{0x02, 0x23, 0xE0, 0xFB, 0x03}
	d9000GetBand = []byte{0x02, 0x23, 0xE1, 0xFA, 0x03}
	d9000Finish  = []byte{0x02, 0x23, 0xE7, 0xF4, 0x03}
	d9000Ack     = []byte{0x02, 0x41, 0x43, 0x4B, 0x03}
	d9000Band    = []byte{0x02, 0x23, 0xE2, 0xF9}
	d9000Rd      = []byte{0x02, 0x23, 0xE5, 0xF6}
	d9000Wr      = []byte{0x02, 0x23, 0xE6, 0xF5}
	// attese: quelle della porta di CHIRP (un quarto di secondo per tentativo
	// di collegamento); mezzo secondo per le risposte ai blocchi
	d9000TryWait = 250 * time.Millisecond
	d9000Wait    = 500 * time.Millisecond
)

func init() {
	genRegister(&genModel{ID: "zt-d9000", Vendor: "Zastone", Model: "ZT-D9000", RClass: "D9000Radio", Name: "Zastone ZT-D9000",
		Slots: 512, First: 1, NameMax: 12, Powers: []genPower{{"Unica", 50, 0}},
		Bands:  []band{{108000000, 174000000}, {400000000, 520000000}},
		Narrow: true, NoTxOff: true, Baud: 19200, Fam: d9000Fam{},
		Notes: icmobSlots(512, 1, 512, 12) + "Veicolare: collega il cavo di programmazione e accendi la radio. " +
			"Solo subtoni: il DCS e la potenza non si gestiscono (un DCS già nel canale resta com'è). Dopo la scrittura la radio si riavvia e per una decina di secondi non risponde. " +
			chirpExpNote})
}

func (d9000Fam) layout(m *genModel) *bwEl { return d9000Mem }
func (d9000Fam) rec(i int) *bwEl          { return d9000Mem.F("memory").I(i) }
func (d9000Fam) name(i int) *bwEl         { return d9000Mem.F("names").I(i).F("name") }

func (f d9000Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.name(i).Raw(img)...)
}

func (f d9000Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+f.name(i).ByteLen() {
		f.rec(i).SetRaw(img, raw[:n])
		f.name(i).SetRaw(img, raw[n:])
	}
}

func (d9000Fam) Match(m *genModel, img []byte) bool {
	return len(img) == d9000Size && bytes.HasPrefix(img, []byte(d9000Magic))
}

// noIdent: veicolare; il saluto è diverso da quello di tutte le altre radio
func (d9000Fam) noIdent() {}

func (d9000Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "DTCS" || g.Hz10 < 0 || g.Hz10 > 0xFFF {
			return false
		}
	}
	return true
}
func (d9000Fam) fitBySet() {}

// crossband: uno scostamento oltre 70 MHz per CHIRP sarebbe «split», che
// questa radio non ha (prove di confronto)
func (d9000Fam) crossband() bool { return true }

func d9000Unit(flag int64) int64 {
	if flag != 0 {
		return 6250
	}
	return 5000
}

// d9000Enc: valore e unità con cui CHIRP memorizza hz (frequenza o
// scostamento); ok se si rilegge uguale e sta in max
func d9000Enc(hz, max int64) (v, flag int64, ok bool) {
	khz := hz / 1000
	unit := int64(5000)
	if khz%5 != 0 {
		unit, flag = 6250, 1
	}
	v = (khz*2000 + unit) / (2 * unit) // arrotondato all'unità più vicina
	return v, flag, v*unit == hz && v <= max
}

// d9000Air: come CHIRP, nella banda aeronautica una frequenza 20 kHz sopra un
// canale da 25 kHz è il canale successivo
func d9000Air(hz int64) int64 {
	if hz >= 108000000 && hz < 137000000 && hz%25000 == 20000 {
		return hz + 5000
	}
	return hz
}

func (f d9000Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if r.F("valid").Int(img) != 1 || r.F("unknown6").Int(img) != 6 {
		return nil
	}
	c := &Chan{Rx: d9000Air(r.F("freq").Int(img) * d9000Unit(r.F("freq_unit").Int(img))), Scan: true}
	off := r.F("offset").Int(img)
	if off >= 0x8000 {
		off = 0x10000 - off
	}
	off *= d9000Unit(r.F("offset_unit").Int(img))
	c.Tx = c.Rx
	switch r.F("offset_dir").Int(img) {
	case 4:
		c.Tx = c.Rx - off
	case 8:
		c.Tx = c.Rx + off
	}
	c.Narrow = r.F("band").Int(img) == 0
	if v := int(r.F("rxtone_value").Int(img)); r.F("rxtone_type").Int(img) == 1 && v != 0 {
		c.RxTone = fmtTone(v)
	}
	if v := int(r.F("txtone_value").Int(img)); r.F("txtone_type").Int(img) == 5 && v != 0 {
		c.TxTone = fmtTone(v)
	}
	name := f.name(i).Raw(img)
	if k := bytes.IndexByte(name, 0xFF); k >= 0 {
		name = name[:k]
	}
	c.Name = gbkDec(bytes.TrimRight(name, " "))
	return c
}

func (f d9000Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0)
		f.name(i).Fill(img, 0xFF)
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
	fv, fu, ok := d9000Enc(c.Rx, 0xFFFFFF)
	if !ok || c.Rx <= 0 || d9000Air(c.Rx) != c.Rx {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	d := c.Tx - c.Rx
	if d < 0 {
		d = -d
	}
	ov, ou, ok := d9000Enc(d, 0x7FFF)
	if !ok {
		return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz", d)
	}
	// da qui in poi nessun errore
	r.F("freq").SetInt(img, fv)
	r.F("freq_unit").SetInt(img, fu)
	r.F("unknown3").SetInt(img, 0)
	r.F("unknown6").SetInt(img, 6)
	r.F("unknown13").SetInt(img, 0)
	r.F("unknown17").SetInt(img, 0)
	r.F("valid").SetInt(img, 1)
	band := int64(4)
	if c.Narrow {
		band = 0
	}
	r.F("band").SetInt(img, band)
	switch {
	case d == 0: // come CHIRP: simplex con lo scostamento di 5 MHz pronto
		r.F("offset").SetInt(img, 1000)
		r.F("offset_unit").SetInt(img, 0)
		r.F("offset_dir").SetInt(img, 0)
	default:
		r.F("offset").SetInt(img, ov)
		r.F("offset_unit").SetInt(img, ou)
		dir := int64(8)
		if c.Tx < c.Rx {
			dir = 4
		}
		r.F("offset_dir").SetInt(img, dir)
	}
	tone := func(g genTone, kind int64, typ, val string) {
		switch {
		case g.Mode == "Tone":
			r.F(typ).SetInt(img, kind)
			r.F(val).SetInt(img, int64(g.Hz10))
		case r.F(typ).Int(img) == 0 || r.F(typ).Int(img) == kind:
			r.F(typ).SetInt(img, 0)
			r.F(val).SetInt(img, 0)
		} // un tono di un tipo sconosciuto resta com'è
	}
	tone(rt, 1, "rxtone_type", "rxtone_value")
	tone(t, 5, "txtone_type", "txtone_value")
	name := gbkEnc(c.Name, 12)
	name = append(name, bytes.Repeat([]byte{' '}, 12-len(name))...)
	f.name(i).SetRaw(img, append(name, 0xFF, 0xFF, 0xFF, 0xFF))
	return nil
}

// d9000Sum: somma di controllo dei pacchetti (somma dei byte meno 25)
func d9000Sum(b []byte) byte {
	s := -25
	for _, x := range b {
		s += int(x)
	}
	return byte(s)
}

func (s *rawSess) d9000Enter() error {
	for try := 0; try < 60; try++ {
		_ = s.p.Purge()
		if err := s.send(d9000Connect); err != nil {
			return err
		}
		b := readUpTo(s.ctx, s.p, 5, d9000TryWait)
		if s.ctx.Err() != nil {
			return errCancelled
		}
		if bytes.Equal(b, d9000Ack) {
			if err := s.send(d9000GetBand); err != nil {
				return err
			}
			b = readUpTo(s.ctx, s.p, 21, d9000Wait)
			if s.ctx.Err() != nil {
				return errCancelled
			}
			if !bytes.HasPrefix(b, d9000Band) {
				return rErr("risposta inattesa della radio (%s)", fmt.Sprintf("% X", b))
			}
			return nil
		}
	}
	return genFail("Collegamento", rErr("la radio non risponde"))
}

func (s *rawSess) d9000End() {
	if s.send(d9000Finish) == nil {
		readUpTo(s.ctx, s.p, 5, d9000Wait)
	}
}

func (f d9000Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, d9000Size, "Collegamento con la radio…")
	if err := s.d9000Enter(); err != nil {
		return nil, "", err
	}
	img := make([]byte, d9000Size)
	for a := 0; a < d9000Size; a += d9000Block {
		frame := append(append([]byte{}, d9000Rd...), byte(a>>8), byte(a), d9000Block, 0x03)
		ok := false
		for try := 0; try < 4 && !ok; try++ {
			if err := s.send(frame); err != nil {
				return nil, "", err
			}
			g := readUpTo(ctx, s.p, d9000Block+9, d9000Wait)
			if ctx.Err() != nil {
				return nil, "", errCancelled
			}
			n := d9000Block
			if len(g) != n+9 || g[0] != 0x02 || g[1] != 0x23 || int(g[6]) != n || g[n+8] != 0x03 || g[n+7] != d9000Sum(g[4:7+n]) {
				continue
			}
			copy(img[a:], g[7:7+n])
			ok = true
		}
		if !ok {
			return nil, "", rErr("lettura incompleta: %d byte su %d", a, d9000Size)
		}
		if a == 0 && !bytes.HasPrefix(img, []byte(d9000Magic)) {
			s.d9000End()
			return nil, "", rErr("modello errato: la radio si identifica come %s (attesa %s)", pyName(img[:9], false), d9000Magic)
		}
		prog(a+d9000Block, d9000Size, "Lettura…")
	}
	s.d9000End()
	prog(d9000Size, d9000Size, "Lettura completata")
	return img, "", nil
}

func (f d9000Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, d9000Size, "Collegamento con la radio…")
	if err := s.d9000Enter(); err != nil {
		return "", err
	}
	blocks := [][2]int{{12, 2}}
	for a := 0x0400; a < d9000Size; a += d9000Block {
		blocks = append(blocks, [2]int{a, d9000Block})
	}
	for k, b := range blocks {
		body := append([]byte{byte(b[0] >> 8), byte(b[0]), byte(b[1])}, img[b[0]:b[0]+b[1]]...)
		frame := append(append(append([]byte{}, d9000Wr...), body...), d9000Sum(body), 0x03)
		ok := false
		for try := 0; try < 6 && !ok; try++ {
			if err := s.send(frame); err != nil {
				return "", err
			}
			g := readUpTo(ctx, s.p, 5, d9000Wait)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			ok = bytes.Equal(g, d9000Ack)
		}
		if !ok {
			return "", rErr("la radio non ha accettato il blocco 0x%04X", b[0])
		}
		prog((k+1)*d9000Size/len(blocks), d9000Size, "Scrittura…")
	}
	s.d9000End()
	prog(d9000Size, d9000Size, "Scrittura completata")
	return "", nil
}
