// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// tmd750.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare Kenwood TM-D750, con il driver di CHIRP. La mappa
// dei canali è quella del palmare TH-D75 (drv_thd74.go) in una memoria più
// corta (0x05BE00 byte) e con un altro elenco dei passi di sintonia; il
// collegamento è suo.
//
// Collegamento a 115200 baud: «ID» → «ID TM-D750», «TY» e «FV» (tipo e
// versione: si leggono e basta), «0M PROGRAM» → «0M». Poi lettura «R» +
// indirizzo di tre byte + lunghezza (0 = 256) → «W» + indirizzo + lunghezza +
// dati, confermati da noi con 06 e dalla radio con 06; scrittura «W» +
// indirizzo + lunghezza + dati → 06. Si leggono e si scrivono solo le zone
// dell'elenco tmd750Requests (quelle che usa il programma del costruttore):
// il resto dell'immagine resta a FF.
// In scrittura, come CHIRP: si legge il primo byte della memoria, lo si mette
// a FF, si scrivono le zone, si rimette il byte com'era (anche se la scrittura
// si interrompe) e si chiude con «F»; dopo una lettura si chiude con «E».

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

// tmd750Fam: canali come la TH-D75, collegamento proprio
type tmd750Fam struct{ thd74Fam }

const tmd750Size = 0x05BE00

var (
	tmd750Wait = time.Second
	// zone lette e scritte, nell'ordine di CHIRP: indirizzo e lunghezza
	tmd750Requests = func() [][2]int {
		out := [][2]int{{0x000008, 0x28}, {0x000038, 0xC8}, {0x000100, 0xA0}, {0x0001E0, 0x20}}
		for _, z := range [][2]int{{0x000200, 0x015000}, {0x024D00, 0x04C000}, {0x04CD00, 0x04CF00}, {0x04E400, 0x04FF00}} {
			for a := z[0]; a < z[1]; a += 0x100 {
				out = append(out, [2]int{a, 256})
			}
		}
		for base := 0x050000; base < 0x05C000; base += 0x2000 {
			out = append(out, [2]int{base + 1, 0xFF})
			for a := base + 0x100; a < base+0x1100; a += 0x100 {
				out = append(out, [2]int{a, 256})
			}
			out = append(out, [2]int{base + 0x1400, 0x80})
			for a := base + 0x1800; a < base+0x1E00; a += 0x100 {
				out = append(out, [2]int{a, 256})
			}
		}
		return out
	}()
)

func init() {
	genRegister(&genModel{ID: "kw-tmd750", Vendor: "Kenwood", Model: "TM-D750", RClass: "TMD750Radio", Name: "Kenwood TM-D750A / TM-D750E",
		Slots: 1000, First: 0, NameMax: 16, Powers: []genPower{{"Unica", 50, 0}}, Bands: []band{{108000000, 524000000}},
		Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 115200, Fam: tmd750Fam{},
		Opt: &thd74Opt{id: "TM-D750", size: tmd750Size, d750: true}, Digital: "D-STAR",
		Notes: "1000 canali (da 0 a 999) con nomi di 16 caratteri, analogici o D-STAR. " + tmd750CableNote +
			"Un canale D-STAR nuovo nasce con «CQCQCQ». Driver di CHIRP."})
}

// tmd750CableNote: la frase sul cavo (il resto della nota è quello della TH-D75)
const tmd750CableNote = "Veicolare: cavo USB della radio (la radio compare come porta seriale), radio accesa normalmente. Driver sperimentale, provato con una radio simulata: prima la sola lettura. "

// noIdent: veicolare; a 115200 baud «Identifica» non la cerca
func (tmd750Fam) noIdent() {}

// tmd750Cmd: comando di testo; la risposta ha una lunghezza fissa e finisce con «a capo»
func (s *rawSess) tmd750Cmd(cmd string, n int) (string, error) {
	if err := s.send([]byte(cmd + "\r")); err != nil {
		return "", err
	}
	b := readUpTo(s.ctx, s.p, n, tmd750Wait)
	switch {
	case s.ctx.Err() != nil:
		return "", errCancelled
	case len(b) == 0:
		return "", genFail("Collegamento", rErr("la radio non risponde"))
	case len(b) != n || b[n-1] != '\r':
		return "", rErr("risposta inattesa della radio (%s)", cleanText(b))
	}
	return string(b[:n-1]), nil
}

func (s *rawSess) tmd750Enter() error {
	_ = s.p.Purge()
	id, err := s.tmd750Cmd("ID", 11)
	if err != nil {
		return err
	}
	if id != "ID TM-D750" {
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", cleanText([]byte(id)), "TM-D750")
	}
	if _, err := s.tmd750Cmd("TY", 9); err != nil {
		return err
	}
	if _, err := s.tmd750Cmd("FV", 8); err != nil {
		return err
	}
	if r, err := s.tmd750Cmd("0M PROGRAM", 3); err != nil {
		return err
	} else if r != "0M" {
		return rErr("risposta inattesa della radio (%s)", cleanText([]byte(r)))
	}
	return nil
}

func tmd750Head(cmd byte, a, n int) []byte {
	return []byte{cmd, byte(a >> 16), byte(a >> 8), byte(a), byte(n)}
}

func (s *rawSess) tmd750Read(a, n int) ([]byte, error) {
	if err := s.send(tmd750Head('R', a, n)); err != nil {
		return nil, err
	}
	h := readUpTo(s.ctx, s.p, 5, tmd750Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if !bytes.Equal(h, tmd750Head('W', a, n)) {
		return nil, rErr("blocco della radio non valido (0x%04X)", a)
	}
	d := readUpTo(s.ctx, s.p, n, 2*tmd750Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(d) != n {
		return nil, rErr("la radio ha smesso di inviare dati prima della fine (0x%04X)", a)
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, err
	}
	if k := readUpTo(s.ctx, s.p, 1, tmd750Wait); len(k) != 1 || k[0] != 0x06 {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, rErr("la radio non ha confermato il blocco 0x%04X", a)
	}
	return d, nil
}

func (s *rawSess) tmd750Write(a int, d []byte) error {
	if err := s.send(append(tmd750Head('W', a, len(d)), d...)); err != nil {
		return err
	}
	if k := readUpTo(s.ctx, s.p, 1, tmd750Wait); len(k) != 1 || k[0] != 0x06 {
		if s.ctx.Err() != nil {
			return errCancelled
		}
		return rErr("la radio non ha confermato il blocco 0x%04X", a)
	}
	return nil
}

// tmd750Exit: fine della programmazione («E» dopo una lettura, «F» dopo una scrittura)
func (s *rawSess) tmd750Exit(cmd byte) bool {
	if s.send([]byte{cmd}) != nil {
		return false
	}
	k := readUpTo(context.Background(), s.p, 1, tmd750Wait)
	return len(k) == 1 && k[0] == 0x06
}

func (f tmd750Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, len(tmd750Requests), "Collegamento con la radio…")
	if err := s.tmd750Enter(); err != nil {
		return nil, "", err
	}
	defer s.tmd750Exit('E')
	img := bytes.Repeat([]byte{0xFF}, tmd750Size)
	for k, q := range tmd750Requests {
		d, err := s.tmd750Read(q[0], q[1])
		if err != nil {
			return nil, "", err
		}
		copy(img[q[0]:], d)
		prog(k+1, len(tmd750Requests), "Lettura…")
	}
	prog(1, 1, "Lettura completata")
	return img, "", nil
}

func (f tmd750Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != tmd750Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, len(tmd750Requests), "Collegamento con la radio…")
	if err := s.tmd750Enter(); err != nil {
		return "", err
	}
	head, err := s.tmd750Read(0, 1)
	if err != nil {
		s.tmd750Exit('F')
		return "", err
	}
	err = s.tmd750Write(0, []byte{0xFF})
	for k := 0; err == nil && k < len(tmd750Requests); k++ {
		q := tmd750Requests[k]
		if err = s.tmd750Write(q[0], img[q[0]:q[0]+q[1]]); err == nil {
			prog(k+1, len(tmd750Requests), "Scrittura…")
		}
	}
	// il primo byte torna com'era anche se la scrittura si è interrotta
	// (l'annullamento non ferma questi ultimi due passi)
	s.ctx = context.Background()
	rerr := s.tmd750Write(0, head)
	closed := s.tmd750Exit('F')
	switch {
	case err != nil:
		return "", err
	case rerr != nil:
		return "", rerr
	case !closed:
		return "", rErr("la radio non ha confermato la fine della scrittura")
	}
	prog(1, 1, "Scrittura completata")
	return "", nil
}
