// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.93: Radtel RT-493. Non è in CHIRP: collegamento e memoria sono stati ricostruiti
// guardando come si comporta il programma del costruttore («RT493», scheda dei fatti:
// ANALISI_Radtel_RT493_2026-12-27.md, in APPOGGIO). Tutto il codice è scritto da zero.
//
// Collegamento (9600 baud, 8N1), quello della famiglia «PHOGR» di Retevis: saluto
// «PHOGR» + 89 83 → 06; 02 → identificativo di 8 byte (il primo «P», l'ultimo FF);
// 06 → 06; lettura 'R' indirizzo(2) 0x20 → 'W' indirizzo 0x20 + 32 byte, poi 06 → 06
// (non dopo il primo blocco); scrittura 'W' indirizzo 0x10 + 16 byte → 06; fine 'E'.
// Il programma legge da 0x0000 a 0x101F e scrive da 0x0000 a 0x100F.
//
// Memoria:
//   0x0000 + 16 × (n − 1)  canale n (199 canali): RX e TX in BCD, toni come la famiglia
//                          RT21, byte 12 = opzioni (0x80 compander, 0x60 salto di
//                          frequenza A / B / C, 0x10 banda larga, 4 bit bassi scrambler);
//                          i byte 13-15 di ogni riga NON sono del canale: nelle prime
//                          righe ci sono la password di programmazione (0x0D-0x0F,
//                          0x1D-0x1F) e le impostazioni generali (settings493.go)
//   0x0C70 + 4 × (n − 1)   codice speciale del canale (FF FF FF FF = nessuno)
//   0x0F90 / 0x0FA0        scansione, un bit per canale (1 = nella scansione): 16 byte
//                          per i canali 1-128, altri 16 per i canali 129-199
//   0x0FB0 / 0x0FC0        «learn code» del canale, 0x0FD0 / 0x0FE0 potenza (1 = alta),
//                          0x0FF0 / 0x1000 riduzione del rumore
//
// Password di programmazione: sei caratteri (0x0D-0x0F e 0x1D-0x1F). Entrato in
// programmazione, prima di scrivere il programma del costruttore chiede alla radio il
// blocco 0x0000 per confrontarla con quella scritta dall'utente. Qui la password non si
// chiede e non ferma né la lettura né la scrittura («come CHIRP» con le radio simili),
// ma la scrittura fa la stessa lettura e non cambia mai quei sei byte, qualunque file
// si stia scrivendo (rbSpec.keepFirst).

import (
	"bytes"
	"context"
	"time"
)

const rt493Format = `
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  ul16 rx_tone;
  ul16 tx_tone;
  u8 compander:1,
     hop:2,
     wide:1,
     scramble:4;
  u8 general[3];
} memory[199];
#seekto 0x0C70;
struct {
  u8 code[4];
} speccode[199];
#seekto 0x101F;
u8 last;
`

const (
	rt493Size  = 0x1020 // letto dalla radio
	rt493Wend  = 0x1010 // fine della zona scritta
	rt493Code  = 0x0C70
	rt493Scan  = 0x0F90
	rt493Learn = 0x0FB0
	rt493Pow   = 0x0FD0
	rt493Noise = 0x0FF0
)

// i sei byte della password di programmazione
var rt493Pw = []int{0x0D, 0x0E, 0x0F, 0x1D, 0x1E, 0x1F}

var rt493Spec = &rbSpec{magic: []byte("PHOGR\x89\x83"), fingers: [][]byte{[]byte("P")}, lastFF: true,
	block: 0x20, wblock: 0x10, noAckFirst: true, ackReads: 4, memsize: rt493Size, keepFirst: rt493Pw,
	ranges: [][2]int{{0, rt493Wend}}, tries: 1, to: time.Second, quiet: true}

type rt493Fam struct{}

// in coda a «Identifica»: un saluto in più a 9600 baud non deve rallentare il
// riconoscimento delle radio più diffuse
func (rt493Fam) identLast() {}

func init() {
	// Modelli «PHOGR» della 4.90: i loro programmi hanno la stessa password di
	// programmazione negli stessi sei byte e, prima di scrivere, la stessa lettura del
	// primo blocco (verificato programma per programma: scheda del 27/12/2026). Le
	// classi di CHIRP della famiglia (RB26, RB89, RT86A, RT86S…) scrivono come CHIRP
	for _, id := range []string{"rt-rb37", "rt-rb637", "rt-rb689", "rt-rt86s-eu", "rt-rt86a-eu", "rt-rt48h", "rt-rt648h", "rt-c5b", "rt-c65b", "rt-rt48", "rt-rt648"} {
		if m := genByID[id]; m != nil {
			rt21o(m).spec.keepFirst = rt493Pw
		}
	}
	genRegister(&genModel{ID: "rtl-rt493", Vendor: "Radtel", Model: "RT-493", RClass: "IU0VYT_Radtel_RT493", NoChirp: true,
		Name: "Radtel RT-493", Slots: 199, First: 1,
		Powers: []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}},
		// le nove gamme che il programma del costruttore fa scegliere («Model Type»)
		Bands:  []band{{136000000, 174000000}, {200000000, 300000000}, {330000000, 560000000}},
		Narrow: true, HasScan: true, DCS: withCodes(dtcsCodes, 645), Baud: 9600, Fam: rt493Fam{}, Notes: rt21Note490})
}

func (rt493Fam) mem() *bwEl { return bwMust(rt493Format) }

func (f rt493Fam) layout(m *genModel) *bwEl { return f.mem() }

func (f rt493Fam) rec(i int) *bwEl { return f.mem().F("memory").I(i) }

// rt493Bit: posto del bit del canale i (0 = primo) in una tabella di bit
func rt493Bit(table, i int) (int, byte) {
	if i >= 128 {
		table, i = table+0x10, i-128
	}
	return table + i>>3, 1 << uint(i&7)
}

func rt493Get(img []byte, table, i int) bool {
	o, b := rt493Bit(table, i)
	return img[o]&b != 0
}

func rt493Put(img []byte, table, i int, on bool) {
	o, b := rt493Bit(table, i)
	if on {
		img[o] |= b
	} else {
		img[o] &^= b
	}
}

// rt493Tables: le quattro tabelle con un bit per canale
var rt493Tables = []int{rt493Scan, rt493Learn, rt493Pow, rt493Noise}

// Rec / PutRec: i 13 byte del canale, il codice speciale e i suoi quattro bit; i byte
// 13-15 della riga restano dove sono (password e impostazioni generali)
func (f rt493Fam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, img[i*16:i*16+13]...)
	out = append(out, img[rt493Code+4*i:rt493Code+4*i+4]...)
	var bits byte
	for k, t := range rt493Tables {
		if rt493Get(img, t, i) {
			bits |= 1 << uint(k)
		}
	}
	return append(out, bits)
}

func (f rt493Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < 18 {
		return
	}
	copy(img[i*16:i*16+13], raw[:13])
	copy(img[rt493Code+4*i:], raw[13:17])
	for k, t := range rt493Tables {
		rt493Put(img, t, i, raw[17]&(1<<uint(k)) != 0)
	}
}

func (f rt493Fam) Match(m *genModel, img []byte) bool { return false }

// rt493BCD: quattro byte BCD validi e non tutti a zero
func rt493BCD(b []byte) bool {
	zero := true
	for _, x := range b {
		if x>>4 > 9 || x&0x0F > 9 {
			return false
		}
		zero = zero && x == 0
	}
	return !zero
}

func (f rt493Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if !rt493BCD(r.F("rxfreq").Raw(img)) {
		return nil // posizione vuota: zeri (file nuovo del programma) o FF (canale cancellato)
	}
	rx := r.F("rxfreq").Int(img) * 10
	c := &Chan{Rx: rx, Tx: rx}
	if tx := r.F("txfreq").Raw(img); !rt493BCD(tx) {
		c.TxOff = true
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	c.TxTone = rt21ToneDec(r.F("tx_tone").Int(img))
	c.RxTone = rt21ToneDec(r.F("rx_tone").Int(img))
	c.Narrow = !r.F("wide").Bool(img)
	c.Scan = rt493Get(img, rt493Scan, i)
	if !rt493Get(img, rt493Pow, i) {
		c.Power = 2
	}
	return c
}

func (f rt493Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		// come il programma del costruttore: frequenze e toni a FF, opzioni al valore di
		// un canale nuovo, codice speciale tolto, bit del canale spenti
		copy(img[i*16:i*16+12], bytes.Repeat([]byte{0xFF}, 12))
		img[i*16+12] = 0x10
		copy(img[rt493Code+4*i:], ff4)
		for _, t := range rt493Tables {
			rt493Put(img, t, i, false)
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
		// canale nuovo: banda larga e nessuna opzione, nessun codice speciale
		img[i*16+12] = 0x10
		copy(img[rt493Code+4*i:], ff4)
		rt493Put(img, rt493Learn, i, false)
		rt493Put(img, rt493Noise, i, false)
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetRaw(img, ff4)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	r.F("tx_tone").SetInt(img, txv)
	r.F("rx_tone").SetInt(img, rxv)
	r.F("wide").SetBool(img, !c.Narrow)
	rt493Put(img, rt493Scan, i, c.Scan)
	rt493Put(img, rt493Pow, i, c.Power != 2)
	return nil
}

// toneOK: CTCSS e DCS liberi nei due versi
func (rt493Fam) toneOK(t, r genTone) bool { return true }

func (rt493Fam) fitBySet() {}

// blankImg: il file nuovo del programma del costruttore (posizioni vuote a zero con
// le opzioni a 0x38, impostazioni di fabbrica, codici speciali a FF, gamma 400-480 MHz)
func (rt493Fam) blankImg(m *genModel) []byte {
	img := make([]byte, rt493Size)
	for a := 0x0C; a < rt493Code; a += 0x10 {
		img[a] = 0x38
	}
	for a := rt493Code; a < rt493Scan; a++ {
		img[a] = 0xFF
	}
	for a, v := range map[int]byte{0x2D: 0x0D, 0x2E: 5, 0x2F: 4, 0x3E: 5, 0x3F: 2, 0x4D: 2, 0x5F: 1, 0x6E: 1, 0x7D: 2, 0x7F: 1,
		0x8E: 0x81, 0xAF: 1, 0xCD: 1, 0xCE: 6, 0xDD: 2, 0xDE: 3, 0xEE: 5} {
		img[a] = v
	}
	return img
}

func (f rt493Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	d, err := rbDownload(ctx, port, m.Baud, rt493Spec, prog)
	return d, "", err
}

func (f rt493Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	return "", rbUpload(ctx, port, m.Baud, rt493Spec, img, prog)
}
