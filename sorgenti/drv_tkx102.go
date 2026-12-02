// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: tk8102.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Veicolari Kenwood TK-7102, TK-8102 (4 canali), TK-7108 e TK-8108 (8 canali)
// (4.51, punto 5): protocollo e mappa del driver di CHIRP tk8102.py.
//
// Collegamento a 9600 baud con parità pari: «PROGRAM» → 06; 02 → 8 byte (la
// sigla del modello nei byte 1-4); 06 → 06.
// Lettura: 'R' indirizzo(2) 8 → 'W' indirizzo(2) 8 + 8 byte; il programma
// risponde 06 due volte e la radio conferma con 06. Scrittura: 'W' indirizzo(2)
// 8 + 8 byte → 06, poi il programma manda 06. Alla fine 'E'.
// L'immagine ha 16 byte di intestazione davanti ai 1024 della radio.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

const tkx102Format = `
#seekto 0x0030;
struct {
  lbcd rx_freq[4];
  lbcd tx_freq[4];
  ul16 rxtone;
  ul16 txtone;
  u8 signaling:2,
     unknown1:3,
     bcl:1,
     wide:1,
     beatshift:1;
  u8 pttid:2,
     highpower:1,
     scan:1,
     unknown2:4;
  u8 unknown3[2];
} memory[8];
`

const (
	tkx102Head  = 16
	tkx102Mem   = 0x400
	tkx102Size  = tkx102Head + tkx102Mem
	tkx102Model = 0x03D1 // sigla del modello nell'immagine (quattro cifre)
	tkx102Block = 8
)

var tkx102Wait = time.Second

type tkx102Opt struct{ code string }

type tkx102Fam struct{}

func init() {
	mk := func(id, model, class string, n int, lo, hi int64) *genModel {
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: class, Name: "Kenwood " + model,
			Slots: n, First: 1, Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Alta 50 W", 50, 0}},
			Bands: []band{{lo, hi}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600,
			Fam: tkx102Fam{}, Opt: &tkx102Opt{code: model[3:]},
			Notes: "Canali senza nome. " + kwtkHow + "Blocco del canale occupato, «beat shift», PTT ID e segnalazione dei canali si conservano. " +
				"Driver di CHIRP (sperimentale)."}
	}
	genRegister(
		mk("kw-tk7102", "TK-7102", "KenwoodTK7102Radio", 4, 136000000, 174000000),
		mk("kw-tk8102", "TK-8102", "KenwoodTK8102Radio", 4, 400000000, 500000000),
		mk("kw-tk7108", "TK-7108", "KenwoodTK7108Radio", 8, 136000000, 174000000),
		mk("kw-tk8108", "TK-8108", "KenwoodTK8108Radio", 8, 400000000, 500000000),
	)
}

func (tkx102Fam) mem() *bwEl                 { return bwMust(tkx102Format) }
func (f tkx102Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f tkx102Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f tkx102Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}
func (f tkx102Fam) PutRec(m *genModel, img []byte, i int, raw []byte) { f.rec(i).SetRaw(img, raw) }

func (f tkx102Fam) Match(m *genModel, img []byte) bool {
	return len(img) == tkx102Size && string(img[tkx102Model:tkx102Model+4]) == m.Opt.(*tkx102Opt).code
}

func (f tkx102Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if bytes.Equal(r.Raw(img)[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		return nil
	}
	c := &Chan{Rx: r.F("rx_freq").Int(img) * 10, Tx: r.F("tx_freq").Int(img) * 10}
	c.TxTone = kenwoodToneDec(r.F("txtone").Int(img), 0x2800, 0x8000)
	c.RxTone = kenwoodToneDec(r.F("rxtone").Int(img), 0x2800, 0x8000)
	c.Power = m.powerSem(int(r.F("highpower").Int(img)))
	c.Narrow = !r.F("wide").Bool(img)
	c.Scan = r.F("scan").Bool(img)
	return c
}

// Set scrive solo i campi che scrive CHIRP: gli altri bit del canale restano
// quelli che c'erano (in un canale vuoto, tutti a 1)
func (f tkx102Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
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
	r.F("unknown3").SetRaw(img, []byte{0x07, 0x22})
	r.F("rx_freq").SetInt(img, c.Rx/10)
	r.F("tx_freq").SetInt(img, c.Tx/10)
	r.F("rxtone").SetInt(img, kenwoodToneEnc(rt, 0x2800, 0x8000, 0xFFFF))
	r.F("txtone").SetInt(img, kenwoodToneEnc(tt, 0x2800, 0x8000, 0xFFFF))
	r.F("highpower").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("scan").SetBool(img, c.Scan)
	return nil
}

// ---------------------------------------------------------------- via cavo

func (s *rawSess) tkx102Byte(what string) (byte, error) {
	b := readUpTo(s.ctx, s.p, 1, tkx102Wait)
	if s.ctx.Err() != nil {
		return 0, errCancelled
	}
	if len(b) == 0 {
		return 0, errTimeout
	}
	return b[0], nil
}

func (s *rawSess) tkx102Enter(m *genModel) error {
	if err := setEvenParity(s.p); err != nil {
		return err
	}
	var last error
	for try := 0; try < 2; try++ { // CHIRP prova due volte
		_ = s.p.Purge()
		if err := s.send([]byte("PROGRAM")); err != nil {
			return err
		}
		b, err := s.tkx102Byte("")
		if err != nil {
			if err == errCancelled {
				return err
			}
			last = err
			continue
		}
		if b != 0x06 {
			last = rErr("ingresso in programmazione rifiutato (% X)", []byte{b})
			continue
		}
		if err := s.send([]byte{0x02}); err != nil {
			return err
		}
		id := readUpTo(s.ctx, s.p, 8, tkx102Wait)
		if s.ctx.Err() != nil {
			return errCancelled
		}
		if len(id) != 8 {
			last = rErr("risposta inattesa della radio")
			continue
		}
		if got, want := string(id[1:5]), m.Opt.(*tkx102Opt).code; got != want {
			_ = s.send([]byte{'E'})
			return rErr("modello errato: la radio si identifica come %s (attesa %s)", "TK-"+ferText(id[1:5]), m.Name)
		}
		if err := s.send([]byte{0x06}); err != nil {
			return err
		}
		if _, err := s.tkx102Byte(""); err != nil && err == errCancelled {
			return err
		}
		return nil
	}
	return last
}

func (f tkx102Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, tkx102Mem, "Collegamento con la radio…")
	if err := s.tkx102Enter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.send([]byte{'E'})
	img := append([]byte("EX3402\xff\xff"), bytes.Repeat([]byte{0xFF}, 8)...)
	for a := 0; a < tkx102Mem; a += tkx102Block {
		prog(a, tkx102Mem, "Lettura…")
		if err := s.send([]byte{'R', byte(a >> 8), byte(a), tkx102Block}); err != nil {
			return nil, "", err
		}
		b := readUpTo(s.ctx, s.p, 4+tkx102Block, tkx102Wait)
		if s.ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) == 0 {
			return nil, "", genFail("Lettura", errTimeout)
		}
		if len(b) != 4+tkx102Block || int(b[1])<<8|int(b[2]) != a || b[3] != tkx102Block {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		img = append(img, b[4:]...)
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		ack, err := s.tkx102Byte("")
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		if ack != 0x06 {
			return nil, "", genFail("Lettura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	prog(tkx102Mem, tkx102Mem, "Lettura completata")
	return img, "", nil
}

func (f tkx102Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, tkx102Mem, "Collegamento con la radio…")
	if err := s.tkx102Enter(m); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.send([]byte{'E'})
	for a := 0; a < tkx102Mem; a += tkx102Block {
		prog(a, tkx102Mem, "Scrittura…")
		cmd := append([]byte{'W', byte(a >> 8), byte(a), tkx102Block}, img[tkx102Head+a:tkx102Head+a+tkx102Block]...)
		if err := s.send(cmd); err != nil {
			return "", err
		}
		ack, err := s.tkx102Byte("")
		if err != nil {
			return "", genFail("Scrittura", err)
		}
		if ack != 0x06 {
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
		if err := s.send([]byte{0x06}); err != nil {
			return "", err
		}
	}
	prog(tkx102Mem, tkx102Mem, "Scrittura completata")
	return "", nil
}
