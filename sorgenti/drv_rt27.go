// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.99: Retevis RT27 (PMR446), dal programma del costruttore «RETEVIS RT27 CE» 1.0
// (scheda dei fatti: ANALISI_Retevis_RT27_2026-12-29.md). Collegamento a 9600 baud:
// tre byte e «PROGRAM», la radio risponde con una lettera che dice la versione della
// sua memoria; blocchi da 16 byte. Ogni canale occupa 21 byte e gli ultimi tre
// dipendono dalla taratura di fabbrica di quella radio: per questo una memoria si
// scrive solo nella radio da cui è stata letta. Si leggono e si scrivono i canali e
// la parola «in scansione»; il resto delle impostazioni e la taratura non si toccano.

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"time"
)

const (
	rt27Size    = 0x250
	rt27SetLen  = 0x30 // impostazioni (indirizzo 4000h della radio)
	rt27ChanOff = 0x80 // canali (indirizzo 8080h)
	rt27RecLen  = 21
	rt27CalOff  = 0x1D0 // taratura (indirizzo 81D0h), sola lettura
	rt27CalLen  = 0x70
	rt27VerOff  = 0x240 // versione della memoria dichiarata dalla radio (2 o 3)
	rt27ScanOff = 0x0F  // parola «in scansione»: un bit per canale, prima il byte alto
	rt27BandMin = 400000000
)

type rt27Fam struct{}

const rt27Note = "Accendi la radio con il cavo collegato (9600 baud). Si leggono e si scrivono i canali; le altre " +
	"impostazioni e la taratura restano quelle della radio. Un file si scrive solo nella radio da cui è stato letto: " +
	"una scheda nuova non si scrive. Non provata su una radio vera: prima la sola lettura."

func init() {
	genRegister(&genModel{ID: "rt-rt27", Vendor: "Retevis", Model: "RT27", Name: "Retevis RT27 (PMR446)", NoChirp: true,
		Slots: 16, First: 1, NameMax: 0, Powers: []genPower{{"Alta 0,5 W", 0.5, 0}, {"Bassa", 0.2, 2}},
		Bands:  []band{{400000000, 480000000}},
		Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: rt27Fam{}, Notes: rt27Note})
}

func (rt27Fam) blankImg(m *genModel) []byte {
	img := make([]byte, rt27Size)
	img[rt27VerOff] = 2
	return img
}
func (rt27Fam) Match(m *genModel, img []byte) bool { return false }
func (rt27Fam) crossband() bool                    { return true }

// noIdent: la radio dichiara solo la versione della memoria, non il modello
func (rt27Fam) noIdent()  {}
func (rt27Fam) fitBySet() {}

func (rt27Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(ctcssList, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}

func rt27Rec(img []byte, i int) []byte {
	o := rt27ChanOff + i*rt27RecLen
	return img[o : o+rt27RecLen]
}

// Rec / PutRec: i 21 byte del canale e, in coda, il suo bit «in scansione»
func (rt27Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, rt27Rec(img, i)...), byte(rt27Scan(img)>>uint(i)&1))
}
func (rt27Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < rt27RecLen+1 {
		return
	}
	copy(rt27Rec(img, i), raw[:rt27RecLen])
	rt27SetScan(img, i, raw[rt27RecLen] != 0)
}

func rt27Scan(img []byte) int { return int(img[rt27ScanOff])<<8 | int(img[rt27ScanOff+1]) }
func rt27SetScan(img []byte, i int, on bool) {
	w := rt27Scan(img) &^ (1 << uint(i))
	if on {
		w |= 1 << uint(i)
	}
	img[rt27ScanOff], img[rt27ScanOff+1] = byte(w>>8), byte(w)
}

func rt27Ver(img []byte) int {
	if img[rt27VerOff] == 3 {
		return 3
	}
	return 2
}

// ---- codice DCS: parola di 23 bit (9 bit di codice, 100, 11 bit di controllo)

func rt27Golay(code int) uint32 {
	d := uint32(0x800 | code&0x1FF)
	r := d << 11
	for b := uint(22); b >= 11; b-- {
		if r>>b&1 != 0 {
			r ^= 0xC75 << (b - 11)
		}
	}
	return r&0x7FF<<12 | d
}

func rt27Rev23(v uint32) uint32 {
	var o uint32
	for i := uint(0); i < 23; i++ {
		o = o<<1 | v>>i&1
	}
	return o
}

// rt27DcsEnc: i 4 byte del tono per un codice DCS. rev: bit in ordine rovesciato
// (versione 2, e versione 3 con il bit 5 delle opzioni); split: parola divisa in 11 e
// 12 bit su due coppie di byte (versione 3)
func rt27DcsEnc(code int, inv, rev, split bool) []byte {
	w := rt27Golay(code)
	if rev {
		w = rt27Rev23(w)
	}
	if inv {
		w ^= 0x7FFFFF
	}
	if split {
		return []byte{byte(w >> 20), byte(w >> 12), byte(w >> 8 & 0x0F), byte(w)}
	}
	return []byte{0, byte(w >> 16), byte(w >> 8), byte(w)}
}

func rt27DcsDec(b []byte, inv, rev, split bool) int {
	w := uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	if split {
		w = (uint32(b[0])<<8|uint32(b[1]))&0x7FF<<12 | (uint32(b[2])<<8|uint32(b[3]))&0xFFF
	}
	if inv {
		w ^= 0x7FFFFF
	}
	if rev {
		w = rt27Rev23(w)
	}
	n, _ := strconv.Atoi(strconv.FormatInt(int64(w&0x1FF), 8))
	return n
}

func rt27Octal(code int) int {
	n, _ := strconv.ParseInt(strconv.Itoa(code), 8, 32)
	return int(n)
}

// ---- i tre byte finali del canale, dalla taratura della radio

// rt27Interp: valore della colonna idx (2 potenza alta, 3 potenza bassa, 4 accordo)
// fra i cinque punti di taratura (frequenza in MHz su 2 byte e tre valori), con
// l'aritmetica a 8 bit del programma del costruttore
func rt27Interp(cal []byte, hz int64, idx int) byte {
	mhz := int(hz / 1000000)
	pf := func(k int) int { return int(cal[5*k])<<8 | int(cal[5*k+1]) }
	k := 0
	for k < 5 && mhz > pf(k) {
		k++
	}
	if k == 5 {
		k = 4
	}
	if k == 0 {
		return cal[idx]
	}
	fh, fl := pf(k), pf(k-1)
	vh, vl := int(cal[5*k+idx]), int(cal[5*(k-1)+idx])
	if fh == fl {
		return byte(vh)
	}
	var base, span, d int
	if vl <= vh {
		base, span, d = vl, vh-vl, (mhz-fl)&0xFF
	} else {
		base, span, d = vh, vl-vh, (fh-mhz)&0xFF
	}
	return byte(d*span/(fh-fl) + base)
}

// rt27BandIdx: posizione nella tabella di 12 valori per gamma (passi di 10 MHz dalla
// prima decina sopra l'inizio della gamma del programma, 400 MHz)
func rt27BandIdx(hz int64) int {
	t := int64(rt27BandMin/10000000)*10000000 + 10000000
	n := 0
	for n < 12 && t <= hz {
		t += 10000000
		n++
	}
	if n >= 12 {
		n = 11
	}
	return n
}

func rt27Tail(cal []byte, rx, tx int64, high, wide bool) []byte {
	pi, tab := 3, cal[0x4E:0x5A]
	if high {
		pi = 2
	}
	if wide {
		tab = cal[0x42:0x4E]
	}
	return []byte{rt27Interp(cal, tx, pi), rt27Interp(cal, rx, 4), tab[rt27BandIdx(rx)]}
}

// ---- frequenze della versione 3: parte intera e frazione (16 + 16 bit) del valore
// del sintetizzatore, con passo 8125 × 50 / 32 Hz

func rt27Freq3Enc(hz int64) []byte {
	e := hz / 50 * 32
	hi, lo := e/8125, e%8125<<16/8125
	return []byte{byte(hi >> 8), byte(hi), byte(lo >> 8), byte(lo)}
}

func rt27Freq3Dec(b []byte) int64 {
	hi, lo := int64(b[0])<<8|int64(b[1]), int64(b[2])<<8|int64(b[3])
	v := hi*8125/4/8*50 + lo*8125/4/8*50>>16
	q := v / 1250
	if v%1250 >= 625 {
		q++
	}
	return q * 1250
}

func (f rt27Fam) Get(m *genModel, img []byte, i int) *Chan {
	if i < 0 || i >= m.Slots || len(img) < rt27Size {
		return nil
	}
	r := rt27Rec(img, i)
	if r[0] == 0 || r[0] == 0xFF {
		return nil
	}
	v3 := rt27Ver(img) == 3
	c := &Chan{Scan: rt27Scan(img)>>uint(i)&1 != 0}
	var high, wide, alt bool
	if v3 {
		c.Rx, c.Tx = rt27Freq3Dec(r[0:4]), rt27Freq3Dec(r[4:8])
		high, wide, alt = r[17]&0x10 != 0, r[17]&0x08 != 0, r[17]&0x20 != 0
	} else {
		c.Rx = (int64(r[0])<<16 | int64(r[1])<<8 | int64(r[2])) * 125 / 2
		c.Tx = (int64(r[4])<<16 | int64(r[5])<<8 | int64(r[6])) * 125 / 2
		high, wide = r[17]&0x20 != 0, r[17]&0x10 != 0
	}
	tone := func(b []byte, ty byte, tx bool) string {
		switch ty {
		case 0:
			return ""
		case 1:
			return genTone{Mode: "Tone", Hz10: int(b[0])<<8 | int(b[1])}.String()
		}
		inv := ty == 3
		if !v3 {
			return genTone{Mode: "DTCS", Code: rt27DcsDec(b, inv, true, false), Inv: inv}.String()
		}
		return genTone{Mode: "DTCS", Code: rt27DcsDec(b, inv != tx, alt, true), Inv: inv}.String()
	}
	c.RxTone, c.TxTone = tone(r[8:12], r[16]&3, false), tone(r[12:16], r[16]>>2&3, true)
	c.Power = 2
	if high {
		c.Power = 0
	}
	c.Narrow = !wide
	return c
}

func (f rt27Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if i < 0 || i >= m.Slots || len(img) < rt27Size {
		return fmt.Errorf("posizione %d fuori dalla memoria", i+1)
	}
	r := rt27Rec(img, i)
	if c == nil {
		for k := range r {
			r[k] = 0
		}
		rt27SetScan(img, i, false)
		return nil
	}
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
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
	v3 := rt27Ver(img) == 3
	for _, hz := range []int64{c.Rx, c.Tx} {
		ok := hz*2%125 == 0 && hz*2/125 < 1<<24
		if v3 {
			ok = rt27Freq3Dec(rt27Freq3Enc(hz)) == hz
		}
		if hz <= 0 || !ok {
			return fmt.Errorf("frequenza %s non impostabile su questa radio", fmtMHz(hz))
		}
	}
	old := append([]byte{}, r...)
	if old[0] == 0 || old[0] == 0xFF { // posizione vuota: nessuna opzione da conservare
		old = make([]byte, rt27RecLen)
	}
	high, wide := m.powerSem(m.powerIndex(c.Power)) == 0, !c.Narrow
	ty := func(t genTone) byte {
		switch {
		case t.Mode == "Tone":
			return 1
		case t.Mode == "DTCS" && t.Inv:
			return 3
		case t.Mode == "DTCS":
			return 2
		}
		return 0
	}
	n := make([]byte, rt27RecLen)
	n[16] = ty(rt) | ty(tt)<<2
	var alt bool
	if v3 {
		copy(n[0:4], rt27Freq3Enc(c.Rx))
		copy(n[4:8], rt27Freq3Enc(c.Tx))
		n[16] |= old[16] & 0xF0
		n[17] = old[17] & 0x27 // bit 5, blocco con canale occupato (bit 1-2) e bit 0: come sono
		alt = n[17]&0x20 != 0
		if high {
			n[17] |= 0x10
		}
		if wide {
			n[17] |= 0x08
		}
	} else {
		a, b := c.Rx*2/125, c.Tx*2/125
		n[0], n[1], n[2] = byte(a>>16), byte(a>>8), byte(a)
		n[4], n[5], n[6] = byte(b>>16), byte(b>>8), byte(b)
		n[17] = old[17] & 0x4C // bit 6 e blocco con canale occupato (bit 2-3): come sono
		if high {
			n[17] |= 0x20
		}
		if wide {
			n[17] |= 0x10
		}
	}
	tone := func(t genTone, tx bool) []byte {
		switch t.Mode {
		case "Tone":
			v := t.Hz10
			if !v3 {
				return []byte{byte(v >> 8), byte(v), byte(v * 10 >> 8), byte(v * 10)}
			}
			reg := uint32(v) << 18 / 0x2D154
			if !tx {
				reg *= 2
			}
			return []byte{byte(v >> 8), byte(v), byte(reg >> 8), byte(reg)}
		case "DTCS":
			if !v3 {
				return rt27DcsEnc(rt27Octal(t.Code), t.Inv, true, false)
			}
			return rt27DcsEnc(rt27Octal(t.Code), t.Inv != tx, alt, true)
		}
		return make([]byte, 4)
	}
	copy(n[8:12], tone(rt, false))
	copy(n[12:16], tone(tt, true))
	copy(n[18:21], rt27Tail(img[rt27CalOff:rt27CalOff+rt27CalLen], c.Rx, c.Tx, high, wide))
	copy(r, n)
	rt27SetScan(img, i, c.Scan)
	return nil
}

// ---- collegamento

// rt27Blocks: indirizzi nella radio e posizione nella nostra memoria dei blocchi da
// 16 byte: impostazioni, canali, taratura
func rt27Blocks(from, to, radio int) (out [][2]int) {
	for o := from; o < to; o += 16 {
		out = append(out, [2]int{radio + o - from, o})
	}
	return
}

var (
	rt27SetBlocks  = rt27Blocks(0, rt27SetLen, 0x4000)
	rt27ChanBlocks = rt27Blocks(rt27ChanOff, rt27CalOff, 0x8080)
	rt27CalBlocks  = rt27Blocks(rt27CalOff, rt27CalOff+rt27CalLen, 0x81D0)
)

// open: saluto; restituisce la versione della memoria (2 o 3). Come il programma del
// costruttore, dopo il saluto legge i due blocchi a 4040h; il loro contenuto (la
// parola d'ordine di programmazione) non si conserva e non ferma la lettura
func (f rt27Fam) open(ctx context.Context, m *genModel, port string) (*rawSess, int, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, 0, err
	}
	fail := func(err error) (*rawSess, int, error) {
		_ = s.send([]byte{'E'})
		s.p.Close()
		return nil, 0, genFail("Identificazione", err)
	}
	time.Sleep(100 * time.Millisecond)
	var b []byte
	for try := 0; try < 3 && len(b) == 0; try++ {
		if err := s.send([]byte("\xFF\xFF\xFFPROGRAM")); err != nil {
			s.p.Close()
			return nil, 0, err
		}
		b = readUpTo(ctx, s.p, 1, time.Second)
		if ctx.Err() != nil {
			s.p.Close()
			return nil, 0, errCancelled
		}
	}
	ver := 0
	switch {
	case len(b) == 0:
		return fail(rErr("la radio non risponde"))
	case b[0] == 'S':
		ver = 2
	case b[0] == 'B':
		ver = 3
	case b[0] == 'C':
		return fail(rErr("questa radio usa la prima versione della memoria, che il programma non gestisce ancora: niente è stato letto né scritto"))
	default:
		return fail(rErr("risposta della radio non riconosciuta (%02X): non è una %s %s", b[0], m.Vendor, m.Model))
	}
	for _, a := range []int{0x4040, 0x4050} {
		if _, err := s.rt27Read(a); err != nil {
			return fail(err)
		}
	}
	return s, ver, nil
}

func (s *rawSess) rt27Read(a int) ([]byte, error) {
	var resp []byte
	for try := 0; try < 3; try++ {
		if err := s.send([]byte{'R', byte(a >> 8), byte(a), 16}); err != nil {
			return nil, err
		}
		resp = readUpTo(s.ctx, s.p, 20, 2*time.Second)
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(resp) == 20 {
			break
		}
	}
	if len(resp) != 20 || resp[0] != 'W' || int(resp[1])<<8|int(resp[2]) != a || resp[3] != 16 {
		return nil, rErr("lettura del blocco 0x%04X non riuscita", a)
	}
	time.Sleep(10 * time.Millisecond)
	return resp[4:], nil
}

func (f rt27Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, 1, "Collegamento con la radio…")
	s, ver, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	img := make([]byte, rt27Size)
	img[rt27VerOff] = byte(ver)
	var all [][2]int
	all = append(append(append(all, rt27SetBlocks...), rt27ChanBlocks...), rt27CalBlocks...)
	for k, b := range all {
		prog(k, len(all), "Lettura…")
		d, err := s.rt27Read(b[0])
		if err != nil {
			_ = s.send([]byte{'E'})
			return nil, "", err
		}
		copy(img[b[1]:], d)
	}
	_ = s.send([]byte{'E'})
	prog(len(all), len(all), "Lettura completata")
	return img, "", nil
}

func (f rt27Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < rt27Size {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(img), rt27Size)
	}
	prog(0, 1, "Collegamento con la radio…")
	s, ver, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	stop := func(err error) (string, error) {
		_ = s.send([]byte{'E'})
		return "", err
	}
	if int(img[rt27VerOff]) != ver {
		return stop(rErr("la radio collegata ha una versione della memoria diversa da quella di questo file: niente è stato scritto. Leggi prima la radio"))
	}
	// la taratura della radio: deve essere quella con cui sono stati calcolati i canali
	for _, b := range rt27CalBlocks {
		d, err := s.rt27Read(b[0])
		if err != nil {
			return stop(err)
		}
		if !bytes.Equal(d, img[b[1]:b[1]+16]) {
			return stop(rErr("questo file non è stato letto da questa radio (taratura diversa): niente è stato scritto. Leggi prima la radio e copia i canali nella sua scheda"))
		}
	}
	var all [][2]int
	all = append(append(all, rt27SetBlocks[:2]...), rt27ChanBlocks...)
	for k, b := range all {
		prog(k, len(all), "Scrittura…")
		ok := false
		for try := 0; try < 3 && !ok; try++ {
			if err := s.send(append([]byte{'W', byte(b[0] >> 8), byte(b[0]), 16}, img[b[1]:b[1]+16]...)); err != nil {
				return "", err
			}
			r := readUpTo(ctx, s.p, 1, 2*time.Second)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			ok = len(r) == 1 && r[0] == 0x06
		}
		if !ok {
			return stop(rErr("la radio non ha accettato il blocco 0x%04X", b[0]))
		}
	}
	_ = s.send([]byte{'E'})
	prog(len(all), len(all), "Scrittura completata")
	return "", nil
}
