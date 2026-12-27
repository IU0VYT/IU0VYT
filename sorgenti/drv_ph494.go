// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.94: Radtel RT518 e Retevis RT97L (programma «Custom»). Non sono in CHIRP:
// collegamento e memoria sono stati ricostruiti guardando come si comportano i
// programmi dei costruttori («RT518» e «RT97L-CUSTOM»; scheda dei fatti:
// ANALISI_Radtel_RT518_Retevis_RT97L_2026-12-27.md, in APPOGGIO). Tutto il codice è
// scritto da zero.
//
// Collegamento (9600 baud, 8N1), quello della famiglia «PHOGR» (vedi drv_rt493.go):
// saluto «PHOGR» + due byte → 06; 02 → identificativo di 8 byte; 06 → 06; lettura
// 'R' indirizzo(2) 0x20 → 'W' indirizzo 0x20 + 32 byte, poi 06 → 06 (non dopo il primo
// blocco); scrittura 'W' indirizzo 0x10 + 16 byte → 06; fine 'E'.
//
//   RT518   saluto 35 22; identificativo: primo byte «P», ultimo FF; il programma
//           legge e scrive 0x0000-0x01FF e 0x0400-0x2FFF (la zona 0x0200-0x03FF non
//           la chiede mai: nel file resta a FF)
//   RT97L   saluto 92 25; identificativo: «P3…», ultimo FF; memoria 0x0000-0x00FF
//
// Memoria: il canale n sta a 16 × (n − 1): RX e TX in BCD, toni come la famiglia
// RT21, byte 12 = opzioni; i byte 13-15 di ogni riga NON sono del canale (password di
// programmazione a 0x0D-0x0F e 0x1D-0x1F, impostazioni generali: settings494.go).
//
//   RT518   22 canali; opzioni: 0x80 compander, 0x40 salto di frequenza, 0x20 potenza
//           alta, 0x10 banda larga, 4 bit bassi scrambler; scansione: un bit per canale
//           a 0xBD (canali 1-8), 0xBE (9-16), 0xBF (17-22); «SPEC»: un bit per canale
//           a 0xAD-0xAF. Tutto il resto della memoria (da 0x0400 in su) si legge e si
//           riscrive com'è
//   RT97L   16 canali; opzioni: 0x20 potenza alta, 0x10 banda larga, 0x08 «Special
//           DQT»; gli altri bit si conservano; scansione: un bit per canale a 0x4E
//           (canali 1-8) e 0x4F (9-16)
//
// Password di programmazione: come nella RT-493, la scrittura legge prima il blocco
// 0x0000 e non cambia mai quei sei byte (rbSpec.keepFirst).

import (
	"bytes"
	"context"
	"strconv"
	"time"
)

// ph494: quello che cambia fra un modello e l'altro
type ph494 struct {
	spec   *rbSpec
	n      int   // canali
	scan   int   // primo byte dei bit di scansione
	extra  []int // altre tabelle con un bit per canale, spostate con il canale
	newOpt byte  // opzioni di un canale nuovo, come le mette il programma
	blank  func() []byte
}

var (
	rt518Spec = &rbSpec{magic: []byte("PHOGR\x35\x22"), fingers: [][]byte{[]byte("P")}, lastFF: true,
		block: 0x20, wblock: 0x10, noAckFirst: true, ackReads: 4, memsize: 0x3000, keepFirst: rt493Pw,
		rranges: [][2]int{{0, 0x200}, {0x400, 0x3000}}, ranges: [][2]int{{0, 0x200}, {0x400, 0x3000}},
		tries: 1, to: time.Second, quiet: true}
	rt97lSpec = &rbSpec{magic: []byte("PHOGR\x92\x25"), fingers: [][]byte{[]byte("P3")}, lastFF: true,
		block: 0x20, wblock: 0x10, noAckFirst: true, ackReads: 4, memsize: 0x100, keepFirst: rt493Pw,
		ranges: [][2]int{{0, 0x100}}, tries: 1, to: time.Second, quiet: true}

	rt518Opt = &ph494{spec: rt518Spec, n: 22, scan: 0xBD, extra: []int{0xAD}, newOpt: 0x70, blank: rt518Blank}
	rt97lOpt = &ph494{spec: rt97lSpec, n: 16, scan: 0x4E, newOpt: 0x38, blank: rt97lBlank}
)

type ph494Fam struct{ o *ph494 }

// in coda a «Identifica», come la RT-493
func (ph494Fam) identLast() {}

func init() {
	genRegister(&genModel{ID: "rtl-rt518", Vendor: "Radtel", Model: "RT518", RClass: "IU0VYT_Radtel_RT518", NoChirp: true,
		Name: "Radtel RT518", Slots: 22, First: 1,
		Powers: []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}},
		// le sette gamme che il programma del costruttore fa scegliere («Model Type»)
		Bands:  []band{{136000000, 174000000}, {350000000, 520000000}},
		Narrow: true, HasScan: true, DCS: withCodes(dtcsCodes, 645), Baud: 9600, Fam: ph494Fam{rt518Opt}, Notes: rt21Note490})
	genRegister(&genModel{ID: "rt-rt97l", Vendor: "Retevis", Model: "RT97L", RClass: "IU0VYT_Retevis_RT97L", NoChirp: true,
		Name: "Retevis RT97L", Slots: 16, First: 1,
		Powers: []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}},
		// le cinque gamme del programma del costruttore
		Bands:  []band{{136000000, 174000000}, {350000000, 390000000}, {400000000, 520000000}},
		Narrow: true, HasScan: true, DCS: withCodes(dtcsCodes, 645), Baud: 9600, Fam: ph494Fam{rt97lOpt}, Notes: rt21Note490})
}

func (f ph494Fam) layout(m *genModel) *bwEl {
	tail := ""
	if f.o.spec.memsize > f.o.n*16 {
		tail = "#seekto " + strconv.Itoa(f.o.spec.memsize-1) + ";\nu8 last;\n"
	}
	return bwMust(`
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  ul16 rx_tone;
  ul16 tx_tone;
  u8 options;
  u8 general[3];
} memory[` + strconv.Itoa(f.o.n) + `];
` + tail)
}

// ph494Bit: posto del bit del canale i (0 = primo) in una tabella che comincia a table
func ph494Bit(table, i int) (int, byte) { return table + i>>3, 1 << uint(i&7) }

func ph494Get(img []byte, table, i int) bool {
	o, b := ph494Bit(table, i)
	return img[o]&b != 0
}

func ph494Put(img []byte, table, i int, on bool) {
	o, b := ph494Bit(table, i)
	if on {
		img[o] |= b
	} else {
		img[o] &^= b
	}
}

// Rec / PutRec: i 13 byte del canale e i suoi bit (scansione e, sulla RT518, «SPEC»);
// i byte 13-15 della riga restano dove sono (password e impostazioni generali)
func (f ph494Fam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, img[i*16:i*16+13]...)
	var bits byte
	for k, t := range append([]int{f.o.scan}, f.o.extra...) {
		if ph494Get(img, t, i) {
			bits |= 1 << uint(k)
		}
	}
	return append(out, bits)
}

func (f ph494Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < 14 {
		return
	}
	copy(img[i*16:i*16+13], raw[:13])
	for k, t := range append([]int{f.o.scan}, f.o.extra...) {
		ph494Put(img, t, i, raw[13]&(1<<uint(k)) != 0)
	}
}

func (f ph494Fam) Match(m *genModel, img []byte) bool { return false }

func (f ph494Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := img[i*16 : i*16+13]
	if !rt493BCD(r[0:4]) {
		return nil // posizione vuota: zeri (file nuovo del programma) o FF (canale cancellato)
	}
	rx := ph494Bcd(r[0:4]) * 10
	c := &Chan{Rx: rx, Tx: rx}
	if !rt493BCD(r[4:8]) {
		c.TxOff = true
	} else {
		c.Tx = ph494Bcd(r[4:8]) * 10
	}
	c.RxTone = rt21ToneDec(int64(r[8]) | int64(r[9])<<8)
	c.TxTone = rt21ToneDec(int64(r[10]) | int64(r[11])<<8)
	c.Narrow = r[12]&0x10 == 0
	c.Scan = ph494Get(img, f.o.scan, i)
	if r[12]&0x20 == 0 {
		c.Power = 2
	}
	return c
}

// ph494Bcd: numero BCD con il byte basso per primo
func ph494Bcd(b []byte) int64 {
	var v int64
	for k := len(b) - 1; k >= 0; k-- {
		v = v*100 + int64(b[k]>>4)*10 + int64(b[k]&0x0F)
	}
	return v
}

func ph494PutBcd(b []byte, v int64) {
	for k := range b {
		d := v % 100
		b[k] = byte(d/10)<<4 | byte(d%10)
		v /= 100
	}
}

func (f ph494Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := img[i*16 : i*16+13]
	if c == nil {
		// come i programmi del costruttore: frequenze e toni a FF, bit del canale
		// spenti; le opzioni restano quelle che erano
		copy(r[:12], bytes.Repeat([]byte{0xFF}, 12))
		ph494Put(img, f.o.scan, i, false)
		for _, t := range f.o.extra {
			ph494Put(img, t, i, false)
		}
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
	txv, err := rt21ToneEnc(tt)
	if err != nil {
		return err
	}
	rxv, err := rt21ToneEnc(rt)
	if err != nil {
		return err
	}
	if f.Get(m, img, i) == nil {
		// canale nuovo: le opzioni che gli dà il programma del costruttore
		r[12] = f.o.newOpt
		for _, t := range f.o.extra {
			ph494Put(img, t, i, false)
		}
	}
	ph494PutBcd(r[0:4], c.Rx/10)
	if c.TxOff {
		copy(r[4:8], ff4)
	} else {
		ph494PutBcd(r[4:8], c.Tx/10)
	}
	r[8], r[9] = byte(rxv), byte(rxv>>8)
	r[10], r[11] = byte(txv), byte(txv>>8)
	r[12] &^= 0x30
	if !c.Narrow {
		r[12] |= 0x10
	}
	if c.Power != 2 {
		r[12] |= 0x20
	}
	ph494Put(img, f.o.scan, i, c.Scan)
	return nil
}

// toneOK: CTCSS e DCS liberi nei due versi
func (ph494Fam) toneOK(t, r genTone) bool { return true }

func (ph494Fam) fitBySet() {}

func (f ph494Fam) blankImg(m *genModel) []byte { return f.o.blank() }

// rt518Blank: il file nuovo del programma del costruttore (righe a zero con le
// opzioni a 0x38 fino a 0x0FFF, righe 0x0120-0x015F a FF, impostazioni di fabbrica,
// gamma 400-480 MHz); la zona che il programma non legge resta a FF
func rt518Blank() []byte {
	img := make([]byte, rt518Spec.memsize)
	for a := 0x0C; a < 0x1000; a += 0x10 {
		img[a] = 0x38
	}
	for a, v := range map[int]byte{0x2D: 0x0D, 0x2E: 5, 0x2F: 4, 0x3E: 5, 0x3F: 2, 0x4D: 2, 0x5D: 1, 0x5E: 2, 0x6D: 1, 0x6E: 1, 0x6F: 1,
		0x9D: 4, 0xBE: 1} {
		img[a] = v
	}
	for a := 0x120; a < 0x160; a++ {
		img[a] = 0xFF
	}
	for a := 0x200; a < 0x400; a++ {
		img[a] = 0xFF
	}
	return img
}

// rt97lBlank: il file nuovo del programma del costruttore (tutto a zero, impostazioni
// di fabbrica, gamma 400-480 MHz)
func rt97lBlank() []byte {
	img := make([]byte, rt97lSpec.memsize)
	for a, v := range map[int]byte{0x2D: 0x0D, 0x2E: 2, 0x2F: 4, 0x3E: 5, 0x3F: 2, 0x4D: 2, 0x5E: 2, 0x6D: 9, 0x6E: 3, 0x7D: 1, 0x7E: 1,
		0x7F: 1, 0x8D: 1, 0x8E: 1, 0xCD: 5} {
		img[a] = v
	}
	return img
}

func (f ph494Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	d, err := rbDownload(ctx, port, m.Baud, f.o.spec, prog)
	return d, "", err
}

func (f ph494Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	return "", rbUpload(ctx, port, m.Baud, f.o.spec, img, prog)
}
