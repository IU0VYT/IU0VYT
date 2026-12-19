// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:

package main

// 4.68: Wouxun KG-989G (GMRS), dal driver di CHIRP kg989g.py (12/2026), che
// dichiara di averlo ricavato dalle catture del collegamento e provato su una
// radio vera. 400 canali con nomi di 6 caratteri.
//
// Cavo, 9600 baud: 02 «RWITF» FF FF per leggere (02 «WRITF» FF FF per scrivere),
// ripetuto finché la radio risponde 06; poi 16 byte a scelta del computer (qui
// zeri, come CHIRP) → 12 byte che cominciano con «P»; 06 → 18 byte; 06 → 06.
// Blocchi da 16 byte: 57 + (00, indirizzo, 10 [e i 16 byte in scrittura]) →
// 57 + (un byte, indirizzo, 10, 16 byte) in lettura, 06 in scrittura. I byte
// dopo il 57 passano da un solo byte di chiave K, comune ai due versi per tutta
// la sessione: K parte da (secondo byte XOR quarto byte) dei 16 mandati, ogni
// byte viaggia come c = p XOR K e poi K = K + c. Alla fine «T».
//
// Si legge tutta la memoria (0x4000 byte); si scrive fino a 0x27D0, saltando
// fra 0x0100 e 0x1A00 i blocchi dei canali vuoti, come il programma del costruttore.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type kg989Fam struct{}

const kg989Format = `
#seekto 0x0020;
struct {
  u8 squelch;
  u8 unknown21[2];
  u8 beep;
} settings;
#seekto 0x0100;
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  u8 rxtone_type;
  u8 rxtone;
  u8 txtone_type;
  u8 txtone;
  u8 power;
  u8 unknown13:7,
     bcl:1;
  u8 wide;
  u8 scan;
} memory[401];
#seekto 0x1B00;
struct {
  u8 chars[6];
} names[401];
#seekto 0x2500;
lbit used[408];
#seekto 0x2600;
lbit scan_bits[408];
`

const (
	kg989Size     = 0x4000
	kg989WriteEnd = 0x27D0
	kg989Chars    = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-=+*_ "
)

var kg989Mem = bwMust(kg989Format)

func init() {
	genRegister(&genModel{ID: "wx-kg989g", Vendor: "Wouxun", Model: "KG-989G", RClass: "KG989GRadio", Name: "Wouxun KG-989G",
		Slots: 400, First: 1, NameMax: 6, Charset: kg989Chars, Narrow: true, HasScan: true, DCS: dtcsCodes,
		Powers: []genPower{{"Bassa 1 W", 1, 2}, {"Alta 5 W", 5, 0}},
		Bands:  []band{{400000000, 480000000}}, Baud: 9600, Fam: kg989Fam{},
		Notes: "Radio GMRS: 400 canali con nomi di 6 caratteri. La radio trasmette solo sulle frequenze GMRS. " + chirpExpNote})
}

func (kg989Fam) layout(m *genModel) *bwEl { return kg989Mem }

// i canali sono numerati da 1: la posizione 0 della memoria non si usa
func (kg989Fam) rec(i int) *bwEl  { return kg989Mem.F("memory").I(i + 1) }
func (kg989Fam) name(i int) *bwEl { return kg989Mem.F("names").I(i + 1).F("chars") }
func (kg989Fam) used(i int) *bwEl { return kg989Mem.F("used").I(i + 1) }
func (kg989Fam) scan(i int) *bwEl { return kg989Mem.F("scan_bits").I(i + 1) }

func (kg989Fam) Match(m *genModel, img []byte) bool { return false }

// noIdent: la radio risponde solo al suo saluto; la scheda si sceglie a mano
func (kg989Fam) noIdent()  {}
func (kg989Fam) fitBySet() {}

func (kg989Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(chirpTones, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}

func (f kg989Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.name(i).Raw(img)...)
}

func (f kg989Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 22 {
		f.rec(i).SetRaw(img, raw[:16])
		f.name(i).SetRaw(img, raw[16:])
	}
}

// tono: tipo 1 subtono, 2 DCS, 3 DCS invertito; il valore è la posizione
// nell'elenco, contata da 1
func kg989ToneDec(typ, idx int64) string {
	switch {
	case typ == 1 && idx >= 1 && int(idx) <= len(chirpTones):
		return fmtTone(chirpTones[idx-1])
	case (typ == 2 || typ == 3) && idx >= 1 && int(idx) <= len(dtcsCodes):
		return genTone{Mode: "DTCS", Code: dtcsCodes[idx-1], Inv: typ == 3}.String()
	}
	return ""
}

func kg989ToneEnc(t genTone) (typ, idx int64) {
	switch t.Mode {
	case "Tone":
		return 1, int64(icomIndex(chirpTones, t.Hz10) + 1)
	case "DTCS":
		if t.Inv {
			return 3, int64(icomIndex(dtcsCodes, t.Code) + 1)
		}
		return 2, int64(icomIndex(dtcsCodes, t.Code) + 1)
	}
	return 0, 0
}

func (f kg989Fam) getName(img []byte, i int) string {
	var b []byte
	for _, c := range f.name(i).Raw(img) {
		if int(c) >= len(kg989Chars) {
			break
		}
		b = append(b, kg989Chars[c])
	}
	return strings.TrimRight(string(b), " ")
}

func (f kg989Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	raw := r.Raw(img)
	ff := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	if !f.used(i).Bool(img) || bytes.Equal(raw[:4], ff) {
		return nil
	}
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Name: f.getName(img, i), Narrow: r.F("wide").Int(img) == 0,
		Scan: r.F("scan").Int(img) != 0, Power: m.Powers[0].Sem}
	c.Tx = c.Rx
	if bytes.Equal(raw[4:8], ff) {
		c.TxOff = true
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	if r.F("power").Int(img) != 0 {
		c.Power = m.Powers[1].Sem
	}
	c.TxTone = kg989ToneDec(r.F("txtone_type").Int(img), r.F("txtone").Int(img))
	c.RxTone = kg989ToneDec(r.F("rxtone_type").Int(img), r.F("rxtone").Int(img))
	return c
}

func (f kg989Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	was := f.used(i).Bool(img)
	if c == nil {
		if was {
			r.Fill(img, 0xFF)
			f.name(i).Fill(img, 0xFF)
		}
		f.used(i).SetBool(img, false)
		f.scan(i).SetBool(img, false)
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
	if c.Rx <= 0 || c.Rx%10 != 0 || c.Rx/10 > 99999999 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if !c.TxOff && (c.Tx <= 0 || c.Tx%10 != 0 || c.Tx/10 > 99999999) {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !was {
		r.Fill(img, 0)
		r.F("unknown13").SetInt(img, 0x04)
	}
	f.used(i).SetBool(img, true)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").Fill(img, 0xFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	// il nome si riscrive solo se cambia (come CHIRP)
	if name := strings.TrimRight(strings.ToUpper(c.Name), " "); name != f.getName(img, i) {
		b := bytes.Repeat([]byte{byte(strings.IndexByte(kg989Chars, ' '))}, 6)
		for k := 0; k < len(name) && k < 6; k++ {
			if p := strings.IndexByte(kg989Chars, name[k]); p >= 0 {
				b[k] = byte(p)
			}
		}
		f.name(i).SetRaw(img, b)
	}
	typ, idx := kg989ToneEnc(t)
	r.F("txtone_type").SetInt(img, typ)
	r.F("txtone").SetInt(img, idx)
	typ, idx = kg989ToneEnc(rt)
	r.F("rxtone_type").SetInt(img, typ)
	r.F("rxtone").SetInt(img, idx)
	r.F("power").SetBool(img, m.powerIndex(c.Power) == 1)
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("scan").SetBool(img, c.Scan)
	f.scan(i).SetBool(img, c.Scan)
	return nil
}

// kg989Key: il byte di chiave del collegamento, comune ai due versi
type kg989Key struct{ k byte }

func (x *kg989Key) enc(p []byte) []byte {
	out := make([]byte, len(p))
	for i, b := range p {
		out[i] = b ^ x.k
		x.k += out[i]
	}
	return out
}

func (x *kg989Key) dec(c []byte) []byte {
	out := make([]byte, len(c))
	for i, b := range c {
		out[i] = b ^ x.k
		x.k += b
	}
	return out
}

// kg989Start: saluto (ripetuto per 8 secondi finché la radio si sveglia) e
// scambio iniziale
func (s *rawSess) kg989Start(write bool) (*kg989Key, error) {
	magic := []byte("\x02RWITF\xFF\xFF")
	if write {
		magic = []byte("\x02WRITF\xFF\xFF")
	}
	deadline := time.Now().Add(8 * time.Second)
	for {
		if err := s.send(magic); err != nil {
			return nil, err
		}
		ack := readUpTo(s.ctx, s.p, 1, time.Second)
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(ack) == 1 && ack[0] == 0x06 {
			break
		}
		if len(ack) == 1 {
			return nil, rErr("la radio ha rifiutato la modalità di programmazione")
		}
		if time.Now().After(deadline) {
			return nil, rErr("la radio non risponde")
		}
	}
	key := make([]byte, 16)
	x := &kg989Key{k: key[1] ^ key[3]}
	if err := s.send(key); err != nil {
		return nil, err
	}
	b, err := s.read(12, 2*time.Second)
	if err != nil {
		return nil, err
	}
	if b[0] != 'P' {
		return nil, rErr("risposta inattesa della radio (%02X)", b[0])
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, err
	}
	if _, err := s.read(18, 2*time.Second); err != nil {
		return nil, err
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, err
	}
	if b, err = s.read(1, 2*time.Second); err != nil {
		return nil, err
	}
	if b[0] != 0x06 {
		return nil, rErr("risposta inattesa della radio (%02X)", b[0])
	}
	return x, nil
}

func (f kg989Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, kg989Size, "Collegamento con la radio…")
	x, err := s.kg989Start(false)
	if err != nil {
		return nil, "", genFail("Collegamento", err)
	}
	defer s.send([]byte("T"))
	img := make([]byte, 0, kg989Size)
	for a := 0; a < kg989Size; a += 16 {
		req := []byte{0, byte(a >> 8), byte(a), 16}
		if err := s.send(append([]byte{0x57}, x.enc(req)...)); err != nil {
			return nil, "", err
		}
		b, err := s.read(21, 2*time.Second)
		if err != nil {
			return nil, "", err
		}
		if b[0] != 0x57 {
			return nil, "", rErr("risposta inattesa della radio (%02X)", b[0])
		}
		p := x.dec(b[1:])
		if !bytes.Equal(p[1:4], req[1:4]) {
			return nil, "", rErr("risposta inattesa della radio (% X)", p[:4])
		}
		img = append(img, p[4:]...)
		prog(len(img), kg989Size, "Lettura…")
	}
	prog(kg989Size, kg989Size, "Lettura completata")
	return img, "", nil
}

func (f kg989Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < kg989Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, kg989WriteEnd, "Collegamento con la radio…")
	x, err := s.kg989Start(true)
	if err != nil {
		return "", genFail("Collegamento", err)
	}
	defer s.send([]byte("T"))
	for a := 0; a < kg989WriteEnd; a += 16 {
		d := img[a : a+16]
		if a >= 0x0100 && a <= 0x1A00 && d[3] > 0x99 {
			continue // canale vuoto: non si scrive
		}
		pkt := append([]byte{0, byte(a >> 8), byte(a), 16}, d...)
		if err := s.send(append([]byte{0x57}, x.enc(pkt)...)); err != nil {
			return "", err
		}
		b, err := s.read(1, 2*time.Second)
		if err != nil {
			return "", err
		}
		if b[0] != 0x06 {
			return "", rErr("risposta inattesa della radio (%02X) durante la scrittura", b[0])
		}
		prog(a+16, kg989WriteEnd, "Scrittura…")
	}
	prog(kg989WriteEnd, kg989WriteEnd, "Scrittura completata")
	return "", nil
}
