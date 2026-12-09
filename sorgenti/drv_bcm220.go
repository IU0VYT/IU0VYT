// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// bridgecom_bcm.py (4.58).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.58 (punto 5): veicolare BridgeCom BCM-220 (banda dei 220 MHz, Stati
// Uniti), con il driver di CHIRP. Memoria di 0x2800 byte in 40 blocchi da 256:
// impostazioni e bit «canale in uso» / «in scansione» nel primo blocco, 249
// canali da 40 byte da 0x0100 e un ultimo canale (il 250) più corto, con il
// nome di 12 caratteri invece di 16.
// Collegamento a 38400 baud: AA, un secondo di pausa, due volte; poi il
// comando (37 lettura, 36 scrittura) e AA → 55. Per ogni blocco: BB numero(2,
// prima il byte basso) → AA; in lettura AA → 256 byte + somma; in scrittura
// 256 byte + somma negata → AA. Fine: EE → 00.
// Fra 219 e 220 MHz i canali sono sempre «solo dati» (lo impone la radio);
// ricezione e trasmissione devono stare tutte e due lì o tutte e due fra 222
// e 225 MHz.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

const bcmFormat = `
struct {
  u8 unknown0;
  u8 unknown1:1,
     beeps:1,
     scan_unmute_carrier:1,   // 1: CARRIER, 0: DECODE
     vfo_wide:1,              // VFO defaults are not exposed
     cos_decode:1,            // 1: DECODE, 0: CARRIER
     unknown2:3;
  char password[10];
  u8 model;                   // 0: BCM-220, 1: BCM-144, 2: BCM-440
  u8 squelch;                 // 1-9
  u8 vfo_offset;              // 0: -1.6 MHz, 1: 0, 2: +1.6 MHz (VFO)
  u8 vfo_step;
  u8 vfo_rxtone;
  u8 vfo_txtone;
  ul16 tot;                   // seconds
  ul16 vfo_power;
  ul16 scan_speed;            // ms
  ul16 scan_hang;             // ms
  ul16 scan_wait;             // ms
  bit used[256];              // channel is in use
  bit scanlist[256];          // channel is in the scan list
  u8 apo;                     // hours - 1
  u8 radio_state;             // written by the radio itself
} settings;

#seekto 0x0100;
struct {
  ul32 rxfreq;                // Hz
  ul32 txfreq;                // Hz
  u8 rxtone;
  u8 txtone;
  u8 unknown1:1,
     wide:1,
     data:1,
     scan:1,
     unknown2:4;
  u8 power;
  char name[16];
  u8 unknown3[12];
} memory[249];

// The radio clones 0x2800 bytes, which ends 16 bytes short of the end of
// the 250th 40-byte record, so only 12 characters of its name exist.
struct {
  ul32 rxfreq;
  ul32 txfreq;
  u8 rxtone;
  u8 txtone;
  u8 unknown1:1,
     wide:1,
     data:1,
     scan:1,
     unknown2:4;
  u8 power;
  char name[12];
} last_memory;
`

var bcmDCS = []int{23, 25, 26, 31, 32, 43, 47, 51, 54, 65, 71, 72, 73, 74, 114, 115, 116, 125, 131, 132, 134, 143, 152, 155, 156, 162, 165, 172, 174, 205, 223, 226, 243, 244, 245, 251, 261, 263, 265, 271, 306, 311, 315, 331, 343, 346, 351, 364, 365, 371, 411, 412, 413, 423, 431, 432, 445, 464, 465, 466, 503, 506, 516, 532, 546, 565, 606, 612, 624, 627, 631, 632, 654, 662, 664, 703, 712, 723, 731, 732, 734, 743, 754}

const (
	bcmSize  = 0x2800
	bcmSlots = 250
	bcmWait  = 3 * time.Second
)

var (
	bcmMem   = bwMust(bcmFormat)
	bcmTones = []int{670, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273, 1318, 1365, 1413, 1462,
		1514, 1567, 1622, 1679, 1738, 1799, 1862, 1928, 2035, 2107, 2181, 2257, 2336, 2418, 2503}
	bcmPause = time.Second // pausa fra i due AA iniziali
)

type bcmFam struct{}

func init() {
	genRegister(&genModel{ID: "bc-bcm220", Vendor: "BridgeCom", Model: "BCM-220", RClass: "BCM220Radio", Name: "BridgeCom BCM-220",
		Slots: bcmSlots, First: 1, NameMax: 16, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890abcdefghijklmnopqrstuvwxyz-/",
		Powers: []genPower{{"Minima 5 W", 5, 3}, {"Bassa 10 W", 10, 2}, {"Media 20 W", 20, 1}, {"Alta 30 W", 30, 0}},
		Bands:  []band{{222000000, 225000000}, {219000000, 220000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: bcmDCS, Baud: 38400, Fam: bcmFam{},
		Notes: "250 canali con nomi di 16 caratteri (12 nel canale 250). Fra 219 e 220 MHz i canali sono sempre «solo dati»; " +
			"ricezione e trasmissione devono stare nella stessa banda. " + chirpExpNote})
}

func (bcmFam) layout(m *genModel) *bwEl { return bcmMem }
func (bcmFam) rec(i int) *bwEl {
	if i == bcmSlots-1 {
		return bcmMem.F("last_memory")
	}
	return bcmMem.F("memory").I(i)
}
func (bcmFam) bit(name string, i int) *bwEl { return bcmMem.F("settings").F(name).I(i) }

// Rec: il record e i due bit del canale (in uso, in scansione)
func (f bcmFam) Rec(m *genModel, img []byte, i int) []byte {
	raw := append([]byte{}, f.rec(i).Raw(img)...)
	var b byte
	if f.bit("used", i).Bool(img) {
		b |= 1
	}
	if f.bit("scanlist", i).Bool(img) {
		b |= 2
	}
	return append(raw, b)
}

func (f bcmFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	r := f.rec(i)
	n := r.ByteLen()
	if len(raw) < 25 {
		return
	}
	body, b := raw[:len(raw)-1], raw[len(raw)-1]
	// fra il canale 250 (24 byte) e gli altri (40) passano i primi 24 byte
	cur := r.Raw(img)
	copy(cur, body[:min(n, len(body))])
	r.SetRaw(img, cur)
	f.bit("used", i).SetBool(img, b&1 != 0)
	f.bit("scanlist", i).SetBool(img, b&2 != 0)
}

// Match: la lunghezza e il codice del modello (0 = BCM-220)
func (bcmFam) Match(m *genModel, img []byte) bool {
	return len(img) == bcmSize && img[0x0C] == 0
}

func (bcmFam) noIdent() {}

func (bcmFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(bcmTones, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(bcmDCS, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (bcmFam) fitBySet() {}

func bcmData(hz int64) bool { return hz >= 219000000 && hz <= 220000000 }

func (f bcmFam) used(img []byte, i int) bool {
	return f.bit("used", i).Bool(img) && f.rec(i).F("rxfreq").Int(img) != 0
}

func bcmToneDec(v int) string {
	nt, nd := len(bcmTones), len(bcmDCS)
	switch {
	case v >= 1 && v <= nt:
		return fmtTone(bcmTones[v-1])
	case v > nt && v <= nt+nd:
		return fmt.Sprintf("D%03dN", bcmDCS[v-nt-1])
	case v > nt+nd && v <= nt+2*nd:
		return fmt.Sprintf("D%03dI", bcmDCS[v-nt-nd-1])
	}
	return ""
}

func bcmToneEnc(t genTone) int64 {
	switch t.Mode {
	case "Tone":
		return int64(1 + icomIndex(bcmTones, t.Hz10))
	case "DTCS":
		base := 1 + len(bcmTones)
		if t.Inv {
			base += len(bcmDCS)
		}
		return int64(base) + int64(icomIndex(bcmDCS, t.Code))
	}
	return 0
}

func (f bcmFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img), Tx: r.F("txfreq").Int(img), Narrow: !r.F("wide").Bool(img), Scan: f.bit("scanlist", i).Bool(img)}
	c.Name = strings.TrimRight(pyName(r.F("name").Raw(img), false), " \x00")
	c.Power = m.powerSem(min(int(r.F("power").Int(img)), len(m.Powers)-1))
	c.TxTone, c.RxTone = bcmToneDec(int(r.F("txtone").Int(img))), bcmToneDec(int(r.F("rxtone").Int(img)))
	return c
}

// Set come set_memory di CHIRP: un canale nuovo parte da zero (con i quattro
// bit non conosciuti a 1001); di un canale già scritto resta «solo dati», che
// fra 219 e 220 MHz è sempre attivo
func (f bcmFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	was := f.used(img, i)
	if c == nil {
		if was {
			r.Fill(img, 0)
		}
		f.bit("used", i).SetBool(img, false)
		f.bit("scanlist", i).SetBool(img, false)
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
	if c.Rx <= 0 || c.Rx > 0xFFFFFFFE || c.Tx <= 0 || c.Tx > 0xFFFFFFFE {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if bcmData(c.Rx) != bcmData(c.Tx) {
		return fmt.Errorf("la radio non può memorizzare lo scostamento fra ricezione e trasmissione di questo canale")
	}
	if !was {
		r.Fill(img, 0)
		r.F("unknown2").SetInt(img, 0b1001)
	}
	r.F("rxfreq").SetInt(img, c.Rx)
	r.F("txfreq").SetInt(img, c.Tx)
	nm := r.F("name")
	name := m.cleanName(c.Name)
	if len(name) > nm.ByteLen() {
		name = name[:nm.ByteLen()]
	}
	nm.SetRaw(img, append([]byte(name), bytes.Repeat([]byte{' '}, nm.ByteLen()-len(name))...))
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("scan").SetBool(img, c.Scan)
	f.bit("scanlist", i).SetBool(img, c.Scan)
	f.bit("used", i).SetBool(img, true)
	r.F("txtone").SetInt(img, bcmToneEnc(tt))
	r.F("rxtone").SetInt(img, bcmToneEnc(rt))
	r.F("data").SetBool(img, was && r.F("data").Bool(img) || bcmData(c.Rx) || bcmData(c.Tx))
	return nil
}

func (s *rawSess) bcmExpect(want byte) error {
	b := readUpTo(s.ctx, s.p, 1, bcmWait)
	switch {
	case s.ctx.Err() != nil:
		return errCancelled
	case len(b) == 0:
		return rErr("la radio non risponde")
	case b[0] != want:
		return rErr("la radio non ha confermato")
	}
	return nil
}

// bcmEnter: due AA a un secondo l'uno dall'altro, poi il comando
func (s *rawSess) bcmEnter(cmd byte) error {
	_ = s.p.Purge()
	for k := 0; k < 2; k++ {
		if err := s.send([]byte{0xAA}); err != nil {
			return err
		}
		if err := s.sleep(bcmPause); err != nil {
			return err
		}
	}
	if err := s.send([]byte{cmd, 0xAA}); err != nil {
		return err
	}
	return s.bcmExpect(0x55)
}

func (s *rawSess) bcmAddr(blk int) error {
	if err := s.send([]byte{0xBB, byte(blk), byte(blk >> 8)}); err != nil {
		return err
	}
	return s.bcmExpect(0xAA)
}

func (s *rawSess) bcmExit() {
	if s.send([]byte{0xEE}) == nil {
		readUpTo(s.ctx, s.p, 1, bcmWait/6)
	}
}

func (f bcmFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, bcmSize, "Collegamento con la radio…")
	if err := s.bcmEnter(0x37); err != nil {
		if err == errCancelled {
			return nil, "", err
		}
		return nil, "", genFail("Identificazione", err)
	}
	defer s.bcmExit()
	data := make([]byte, 0, bcmSize)
	for blk := 0; blk < bcmSize/256; blk++ {
		prog(blk*256, bcmSize, "Lettura…")
		if err := s.bcmAddr(blk); err != nil {
			return nil, "", err
		}
		if err := s.send([]byte{0xAA}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 257, bcmWait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != 257 {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", blk*256))
		}
		if sum8(b[:256]) != b[256] {
			return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", blk*256))
		}
		// 1 = BCM-144, 2 = BCM-440: stessa memoria ma altre bande
		if blk == 0 && (b[0x0C] == 1 || b[0x0C] == 2) {
			return nil, "", genFail("Identificazione", rErr("modello errato: la radio si identifica come %s (attesa %s)", []string{"", "BCM-144", "BCM-440"}[b[0x0C]], m.Name))
		}
		data = append(data, b[:256]...)
	}
	prog(bcmSize, bcmSize, "Lettura completata")
	return data, "", nil
}

func (f bcmFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	// come CHIRP prima di scrivere: lo stato che la radio tiene per sé si azzera
	out := append([]byte{}, img...)
	bcmMem.F("settings").F("radio_state").SetInt(out, 0)
	for i := 0; i < bcmSlots-1; i++ {
		f.rec(i).F("unknown3").Fill(out, 0)
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, bcmSize, "Collegamento con la radio…")
	if err := s.bcmEnter(0x36); err != nil {
		if err == errCancelled {
			return "", err
		}
		return "", genFail("Identificazione", err)
	}
	defer s.bcmExit()
	for blk := 0; blk < bcmSize/256; blk++ {
		prog(blk*256, bcmSize, "Scrittura…")
		if err := s.bcmAddr(blk); err != nil {
			return "", err
		}
		chunk := out[blk*256 : blk*256+256]
		if err := s.send(append(append([]byte{}, chunk...), -sum8(chunk))); err != nil {
			return "", err
		}
		if err := s.bcmExpect(0xAA); err != nil {
			if err == errCancelled {
				return "", err
			}
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", blk*256))
		}
	}
	prog(bcmSize, bcmSize, "Scrittura completata")
	return "", nil
}
