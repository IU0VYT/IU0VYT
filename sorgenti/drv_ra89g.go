// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.81 (punto 4): Retevis RA89G e RA89R, con il protocollo ricavato dal
// programma del costruttore «RA89G V1.0» / «RA89R V1.0» (lo stesso programma per
// le due radio), scheda ANALISI_Retevis_RA89G_RA89R.md.
//
// Sono parenti della RA89 (famiglia TYT TH-UV88, drv_thuv88.go) con una memoria
// più grande (12160 byte) e disposta in un altro modo: 200 canali di 21 byte da
// 0x0000 (gli stessi campi della famiglia), le altre 10 lettere dei nomi da
// 0x1140, canali in uso a 0x1F00, canali in scansione a 0x1F20, nome del
// modello a 0x1F80 («RA89G» o «RA89R»). Secondo il programma del costruttore il
// DCS invertito in ricezione è il bit 14 e quello in trasmissione il bit 15
// della parola del tono di trasmissione.
//
// Collegamento a 57600 baud. I comandi sono quelli della famiglia (E0 saluto,
// E2 lettura, E3 scrittura, EB blocco da leggere, E4 blocco, E5 fine, E6
// conferma, E7 password), con la sigla «RA89», ma dopo i cinque byte di testa
// tutto viaggia «in codice»: ai dati si aggiunge la somma (somma dei byte, un
// byte), a ogni byte si aggiunge 0x80, e un risultato da 0xFA a 0xFF diventa la
// coppia FF + cifra bassa; così nei dati non compare mai FD, che chiude ogni
// pacchetto. Non è una protezione: non c'è nessuna chiave.
//   saluto: E0 «RA89» → E1 «RA89» + altri byte; i due caratteri «45» sette byte
//   prima della fine dicono che c'è una password di programmazione (allora E7 +
//   4 byte → conferma); i due caratteri seguenti dicono se la radio è stata
//   bloccata a distanza («4B», «S3»);
//   lettura: E2 + 00000000 + 00002F80 → conferma; per ogni blocco di 512 byte
//   EB + indirizzo (4 byte) + lunghezza (2 byte) → E4 + indirizzo + lunghezza +
//   dati;
//   scrittura: E3 + 00000000 + 00002F80 → conferma; per ogni blocco E4 +
//   indirizzo + lunghezza + dati → conferma;
//   fine: E5 «RA89» → conferma.

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

const ra89gFormat = `
struct {
  ul32 rxfreq;
  ul32 txfreq;
  ul16 scramble:4,
       rxtone:12;
  ul16 txinv:1,
       rxinv:1,
       unk1:1,
       unk2:1,
       txtone:12;
  u8   power:2,
       wide:2,
       b_lock:2,
       unk3:2;
  u8   unk4:3,
       signal:2,
       displayName:1,
       unk5:2;
  u8   unk6:2,
       pttid:2,
       step:4;
  u8   name[6];
} chan_mem[200];
#seekto 0x1140;
struct {
  u8 extra_name[10];
} chan_name[200];
#seekto 0x1F00;
struct {
  u8 bitmap[25];
} chan_avail;
#seekto 0x1F20;
struct {
  u8 bitmap[25];
} chan_skip;
#seekto 0x1F80;
char model[16];
`

const (
	ra89gSize  = 0x2F80
	ra89gBlock = 512
)

var (
	ra89gMem  = bwMust(ra89gFormat)
	ra89gTag  = []byte("RA89")
	ra89gWait = 3 * time.Second
	// nomi dei modelli come stanno nella memoria (a 0x1F80)
	ra89gNames = []string{"RA89G", "RA89R"}
)

type ra89gFam struct{}

func init() {
	cs := "ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz0123456789!\"#$%&'()*+,-./:;<=>?@[]^_"
	add := func(id, model, kind string) {
		genRegister(&genModel{ID: id, Vendor: "Retevis", Model: model, RClass: "RA89", Name: "Retevis " + model,
			Slots: 200, First: 1, NameMax: 16, Charset: cs,
			Powers: []genPower{{"Alta", 10, 0}, {"Media", 5, 1}, {"Bassa", 1, 2}},
			Bands:  []band{{136000000, 174000000}, {400000000, 520000000}}, Narrow: true, HasScan: true, NoChirp: true,
			DCS: dtcsCodes, Baud: 57600, Fam: ra89gFam{}, Notes: kind + ra89gNote})
	}
	add("rt-ra89g", "RA89G", ra89gKindG)
	add("rt-ra89r", "RA89R", ra89gKindR)
}

const (
	ra89gKindG = "Palmare GMRS, parente della RA89."
	ra89gKindR = "Palmare bibanda, parente della RA89."
	ra89gNote  = " Collega il cavo e accendi la radio. Protocollo ricavato dal programma del costruttore: 200 canali con il nome; " +
		"le impostazioni e i limiti di frequenza restano quelli della radio. Non provata su una radio vera: prima la sola lettura."
)

func (ra89gFam) layout(m *genModel) *bwEl { return ra89gMem }

// blankImg: memoria senza canali, con il nome del modello
func (ra89gFam) blankImg(m *genModel) []byte {
	mem := bytes.Repeat([]byte{0xFF}, ra89gSize)
	for i := 0; i < 25; i++ {
		mem[0x1F00+i], mem[0x1F20+i] = 0, 0
	}
	ra89gMem.F("model").SetStr(mem, m.Model, ' ')
	return mem
}

// model: nome del modello scritto nella memoria
func (ra89gFam) model(img []byte) string {
	return strings.TrimRight(ra89gMem.F("model").Str(img), " \x00\xff")
}

// Match: la memoria di una delle due radio; quando il nome scritto dentro è
// quello dell'altra, no
func (f ra89gFam) Match(m *genModel, img []byte) bool {
	if len(img) != ra89gSize {
		return false
	}
	name := f.model(img)
	for _, n := range ra89gNames {
		if name == n {
			return n == m.Model
		}
	}
	return true
}

func (ra89gFam) recs(i int) (*bwEl, *bwEl) {
	return ra89gMem.F("chan_mem").I(i), ra89gMem.F("chan_name").I(i)
}

func (ra89gFam) bit(mapName string, i int) (int, byte) {
	return ra89gMem.F(mapName).F("bitmap").Off + i/8, byte(1) << (i % 8)
}

func (f ra89gFam) getBit(img []byte, mapName string, i int) bool {
	off, msk := f.bit(mapName, i)
	return img[off]&msk != 0
}

func (f ra89gFam) setBit(img []byte, mapName string, i int, v bool) {
	off, msk := f.bit(mapName, i)
	if v {
		img[off] |= msk
	} else {
		img[off] &^= msk
	}
}

// il record e il nome; i due bit (in uso, scansione) in un byte finale
func (f ra89gFam) Rec(m *genModel, img []byte, i int) []byte {
	r, n := f.recs(i)
	var st byte
	if f.getBit(img, "chan_avail", i) {
		st |= 1
	}
	if f.getBit(img, "chan_skip", i) {
		st |= 2
	}
	return append(append(append([]byte{}, r.Raw(img)...), n.Raw(img)...), st)
}

func (f ra89gFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 32 {
		return
	}
	r, n := f.recs(i)
	r.SetRaw(img, raw[:21])
	n.SetRaw(img, raw[21:31])
	f.setBit(img, "chan_avail", i, raw[31]&1 != 0)
	f.setBit(img, "chan_skip", i, raw[31]&2 != 0)
}

func (ra89gFam) toneOK(t, r genTone) bool {
	for _, x := range []genTone{t, r} {
		if x.Mode == "Tone" && (x.Hz10 < 600 || x.Hz10 > 2600) {
			return false
		}
	}
	return true
}
func (ra89gFam) fitBySet() {}

func (f ra89gFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.getBit(img, "chan_avail", i) {
		return nil
	}
	r, n := f.recs(i)
	rx := r.F("rxfreq").Int(img)
	if rx == 0 || rx == 0xFFFFFFFF {
		return nil
	}
	c := &Chan{Rx: rx * 10, Scan: f.getBit(img, "chan_skip", i)}
	if tx := r.F("txfreq").Int(img); tx == 0xFFFFFFFF || tx == 0 {
		c.TxOff, c.Tx = true, c.Rx
	} else {
		c.Tx = tx * 10
	}
	c.Name = strings.TrimRight(latin1Str(string(r.F("name").Raw(img))+string(n.F("extra_name").Raw(img))), " \x00\xff")
	c.TxTone = thuv88ToneDec(r.F("txtone").Int(img), r.F("txinv").Bool(img))
	c.RxTone = thuv88ToneDec(r.F("rxtone").Int(img), r.F("rxinv").Bool(img))
	pw := int(r.F("power").Int(img))
	if pw >= len(m.Powers) {
		pw = 0
	}
	c.Power = m.powerSem(pw)
	c.Narrow = r.F("wide").Int(img) == 2
	return c
}

func (f ra89gFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if c == nil {
		f.setBit(img, "chan_avail", i, false)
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
	txv, err := thuv88ToneEnc(tt)
	if err != nil {
		return err
	}
	rxv, err := thuv88ToneEnc(rt)
	if err != nil {
		return err
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr%10 != 0 || fr/10 >= 0xFFFFFFFF {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	r, n := f.recs(i)
	if !f.getBit(img, "chan_avail", i) {
		// canale nuovo, come quelli di fabbrica: senza toni, banda larga,
		// passo 12,5 kHz, niente blocco, niente segnalazione
		r.SetRaw(img, append([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0xFF, 0x0F, 0xFF, 0x0F, 0x00, 0x04, 0x04}, "      "...))
	}
	f.setBit(img, "chan_avail", i, true)
	f.setBit(img, "chan_skip", i, c.Scan)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	nb := []byte(latin1Bytes(c.Name))
	if len(nb) > 16 {
		nb = nb[:16]
	}
	nb = append(nb, bytes.Repeat([]byte{' '}, 16-len(nb))...)
	r.F("name").SetRaw(img, nb[:6])
	n.F("extra_name").SetRaw(img, nb[6:])
	r.F("displayName").SetBool(img, strings.TrimSpace(c.Name) != "")
	r.F("rxtone").SetInt(img, rxv)
	r.F("rxinv").SetBool(img, rt.Mode == "DTCS" && rt.Inv)
	r.F("txtone").SetInt(img, txv)
	r.F("txinv").SetBool(img, tt.Mode == "DTCS" && tt.Inv)
	// banda: stretta = 2; larga = il valore che il canale ha già (0 o 1), 0 per
	// un canale nuovo come nei canali di fabbrica
	switch w := r.F("wide"); {
	case c.Narrow:
		w.SetInt(img, 2)
	case w.Int(img) > 1:
		w.SetInt(img, 0)
	}
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	return nil
}

// ---------------------------------------------------------------- via cavo

// ra89gEnc: pacchetto «in codice»: testa di 5 byte in chiaro, poi dati e somma
// con 0x80 aggiunto a ogni byte (da 0xFA a 0xFF: FF + cifra bassa), poi FD
func ra89gEnc(cmd byte, data []byte) []byte {
	out := []byte{0xFE, 0xFE, 0xEE, 0xEF, cmd}
	var sum byte
	put := func(b byte) {
		if v := b + 0x80; v > 0xF9 {
			out = append(out, 0xFF, v&0x0F)
		} else {
			out = append(out, v)
		}
	}
	for _, b := range data {
		sum += b
		put(b)
	}
	put(sum)
	return append(out, 0xFD)
}

// ra89gDec: toglie il codice a un pacchetto (testa di 5 byte, dati, somma, FD)
// e controlla la somma; restituisce il comando e i dati
func ra89gDec(fr []byte) (cmd byte, data []byte, ok bool) {
	if len(fr) < 7 || fr[len(fr)-1] != 0xFD {
		return 0, nil, false
	}
	body := fr[5 : len(fr)-1]
	for k := 0; k < len(body); k++ {
		v := body[k]
		if v == 0xFF {
			k++
			if k == len(body) || body[k] > 0x0F {
				return 0, nil, false
			}
			v = 0xF0 | body[k]
		}
		data = append(data, v+0x80)
	}
	if len(data) == 0 {
		return 0, nil, false
	}
	var sum byte
	for _, b := range data[:len(data)-1] {
		sum += b
	}
	if sum != data[len(data)-1] {
		return 0, nil, false
	}
	return fr[4], data[:len(data)-1], true
}

// ra89gFrame: un pacchetto della radio, fino a FD (max = byte al massimo)
func (s *rawSess) ra89gFrame(max int) ([]byte, error) {
	var fr []byte
	for len(fr) < max {
		b := readUpTo(s.ctx, s.p, 1, ra89gWait)
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(b) == 0 {
			if len(fr) == 0 {
				return nil, rErr("la radio non risponde")
			}
			return nil, rErr("risposta inattesa della radio")
		}
		fr = append(fr, b[0])
		if b[0] == 0xFD {
			return fr, nil
		}
	}
	return nil, rErr("risposta inattesa della radio")
}

// ra89gReply: risposta della radio con la testa FE FE EF EE e il comando atteso
func (s *rawSess) ra89gReply(want byte, max int) ([]byte, error) {
	fr, err := s.ra89gFrame(max)
	if err != nil {
		return nil, err
	}
	cmd, data, ok := ra89gDec(fr)
	if !ok || !bytes.HasPrefix(fr, []byte{0xFE, 0xFE, 0xEF, 0xEE}) {
		return nil, rErr("risposta inattesa della radio")
	}
	if cmd != want {
		return nil, rErr("risposta inattesa della radio (%02X)", cmd)
	}
	return data, nil
}

func (s *rawSess) ra89gAck() error {
	d, err := s.ra89gReply(0xE6, 16)
	if err != nil {
		return err
	}
	if len(d) != 1 || d[0] != 0 {
		return rErr("la radio non ha confermato")
	}
	return nil
}

// ra89gPw: la password come la manda il programma del costruttore: 8 cifre
// esadecimali (4 byte), con gli zeri davanti
func ra89gPw(pw string) ([]byte, bool) {
	pw = strings.ToUpper(strings.TrimSpace(pw))
	if pw == "" || len(pw) > 8 {
		return nil, false
	}
	b, err := hex.DecodeString(strings.Repeat("0", 8-len(pw)) + pw)
	return b, err == nil
}

func (ra89gFam) progPwLen(m *genModel) int { return 8 }

// ra89gStart: saluto, controllo dello stato della radio e della password,
// ingresso in lettura (E2) o in scrittura (E3)
func (s *rawSess) ra89gStart(cmd byte) error {
	_ = s.p.Purge()
	if err := s.send(ra89gEnc(0xE0, ra89gTag)); err != nil {
		return err
	}
	id, err := s.ra89gReply(0xE1, 96)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(id, ra89gTag) || len(id) < 10 {
		return rErr("risposta inattesa al saluto (% X): è il modello giusto?", id[:min(len(id), 12)])
	}
	// in coda: 2 caratteri per la password, 2 per il blocco a distanza, 2 byte
	tail := id[len(id)-6:]
	if st := string(tail[2:4]); st == "4B" || st == "S3" {
		_ = s.send(ra89gEnc(0xE5, ra89gTag))
		return rErr("la radio dice di essere stata bloccata a distanza: va sbloccata prima di leggerla o scriverla")
	}
	if string(tail[:2]) == "45" {
		pw, ok := ra89gPw(progPw(s.ctx))
		if !ok {
			_ = s.send(ra89gEnc(0xE5, ra89gTag))
			return rErr("sulla radio è impostata una password di programmazione: scrivila nella finestra del cavo")
		}
		if err := s.send(ra89gEnc(0xE7, pw)); err != nil {
			return err
		}
		if err := s.ra89gAck(); err != nil {
			if err == errCancelled {
				return err
			}
			return rErr("la password di programmazione non è quella della radio")
		}
	}
	if err := s.send(ra89gEnc(cmd, []byte{0, 0, 0, 0, 0, 0, ra89gSize >> 8, ra89gSize & 0xFF})); err != nil {
		return err
	}
	return s.ra89gAck()
}

func (s *rawSess) ra89gEnd() error {
	if err := s.send(ra89gEnc(0xE5, ra89gTag)); err != nil {
		return err
	}
	return s.ra89gAck()
}

// ra89gHead: indirizzo (4 byte) e lunghezza (2 byte) di un blocco
func ra89gHead(a, n int) []byte {
	return []byte{byte(a >> 24), byte(a >> 16), byte(a >> 8), byte(a), byte(n >> 8), byte(n)}
}

func (f ra89gFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ra89gSize, "Collegamento con la radio…")
	if err := s.ra89gStart(0xE2); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, ra89gSize)
	for a := 0; a < ra89gSize; a += ra89gBlock {
		prog(a, ra89gSize, "Lettura…")
		n := min(ra89gBlock, ra89gSize-a)
		head := ra89gHead(a, n)
		if err := s.send(ra89gEnc(0xEB, head)); err != nil {
			return nil, "", err
		}
		d, err := s.ra89gReply(0xE4, 2*(n+16))
		if err == nil && (len(d) != 6+n || !bytes.Equal(d[:6], head)) {
			err = rErr("lettura del blocco 0x%04X incompleta", a)
		}
		if err != nil {
			_ = s.send(ra89gEnc(0xE5, ra89gTag))
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, d[6:]...)
	}
	if err := s.ra89gEnd(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(ra89gSize, ra89gSize, "Lettura completata")
	note := ""
	if name := f.model(data); name != "" && isPrintableASCII(name) {
		note = fmt.Sprintf("modello «%s»", name)
	}
	return data, note, nil
}

func (f ra89gFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != ra89gSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ra89gSize, "Collegamento con la radio…")
	if err := s.ra89gStart(0xE3); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a < ra89gSize; a += ra89gBlock {
		prog(a, ra89gSize, "Scrittura…")
		n := min(ra89gBlock, ra89gSize-a)
		if err := s.send(ra89gEnc(0xE4, append(ra89gHead(a, n), img[a:a+n]...))); err != nil {
			return "", err
		}
		if err := s.ra89gAck(); err != nil {
			_ = s.send(ra89gEnc(0xE5, ra89gTag))
			return "", genFail(fmt.Sprintf("Scrittura (0x%04X)", a), err)
		}
	}
	if err := s.ra89gEnd(); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(ra89gSize, ra89gSize, "Scrittura completata")
	return "", nil
}

// identLast: saluto nuovo, in coda a «Identifica» (dopo quelli già provati)
func (ra89gFam) identLast() {}
