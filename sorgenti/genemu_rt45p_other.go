//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"fmt"
	"sync"
)

// 4.82: Retevis RT45P simulata, scritta dalla scheda del protocollo
// (ANALISI_Retevis_RT45P.md) e non dal driver: pacchetti di lunghezza fissa,
// controlla sigla, somme, ordine dei comandi e confini dei blocchi; rifiuta
// ogni scrittura da 0x300 in su (dati di fabbrica).
type rt45pEmu struct {
	readAll int    // blocchi letti in tutte le sessioni (read riparte a ogni saluto)
	pw      []byte // password di programmazione impostata (4 byte; nil = nessuna)
	badSum  int    // numero del blocco letto mandato con la somma sbagliata (0 = mai)
	mute    int    // numero del blocco scritto a cui non risponde (0 = mai)
	mu      sync.Mutex
	img     []byte
	read    int
	wrote   int
	ended   bool
}

func (f rt45pFam) emu(m *genModel, img []byte) genEmu {
	mem := f.blankImg(m)
	if len(img) == rt45pSize {
		copy(mem, img)
	}
	return &rt45pEmu{img: mem}
}

func (e *rt45pEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// take: n byte dal PC
func (e *rt45pEmu) take(p Port, n int) ([]byte, error) {
	b := make([]byte, 0, n)
	for len(b) < n {
		c, err := emuByte(p)
		if err != nil {
			return nil, err
		}
		b = append(b, c)
	}
	return b, nil
}

func (e *rt45pEmu) sum(b []byte) byte {
	t := 0
	for _, x := range b {
		t += int(x)
	}
	return byte((256 - t%256) % 256)
}

func (e *rt45pEmu) serve(p Port) error {
	mode, unlocked := byte(0), false
	e.mu.Lock()
	e.read, e.wrote, e.ended = 0, 0, false
	e.mu.Unlock()
	ack := []byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0x00, 0xFD}
	for {
		head, err := e.take(p, 5)
		if err != nil {
			return nil
		}
		if !bytes.Equal(head[:4], []byte{0xFE, 0xFE, 0xEE, 0xEF}) {
			return fmt.Errorf("comando sconosciuto % X", head)
		}
		cmd := head[4]
		// lunghezza del resto del pacchetto, FD compreso
		rest := 5
		switch cmd {
		case 0xEB:
			rest = 7
		case 0xE4:
			rest = 6 + rt45pBlock + 2
		}
		body, err := e.take(p, rest)
		if err != nil {
			return nil
		}
		if body[rest-1] != 0xFD {
			return fmt.Errorf("comando %02X senza FD in coda", cmd)
		}
		body = body[:rest-1]
		blk := func(top int) (int, error) {
			a := int(body[0])<<24 | int(body[1])<<16 | int(body[2])<<8 | int(body[3])
			n := int(body[4])<<8 | int(body[5])
			if n != rt45pBlock || a%rt45pBlock != 0 || a+n > top {
				return 0, fmt.Errorf("blocco fuori posto (0x%04X, %d)", a, n)
			}
			return a, nil
		}
		switch {
		case cmd == 0xE0:
			if string(body) != "UV87" {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
			id := make([]byte, 36)
			copy(id, []byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE1})
			copy(id[5:], "UV87")
			copy(id[29:], "4300")
			if e.pw != nil {
				id[30] = '5'
			}
			id[35] = 0xFD
			p.Write(id)
			mode = 1
		case cmd == 0xE7 && mode == 1 && e.pw != nil:
			if !bytes.Equal(body, e.pw) {
				return nil // password sbagliata: la radio tace
			}
			unlocked = true
			p.Write(ack)
		case (cmd == 0xE2 || cmd == 0xE3) && mode == 1:
			if string(body) != "UV87" {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
			if e.pw != nil && !unlocked {
				return fmt.Errorf("ingresso senza la password")
			}
			mode = cmd
			p.Write(ack)
		case cmd == 0xE5:
			if string(body) != "UV87" {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			if mode == 0xE2 || mode == 0xE3 {
				p.Write(ack)
			}
			return nil
		case cmd == 0xEB && mode == 0xE2:
			a, err := blk(rt45pSize)
			if err != nil {
				return err
			}
			e.mu.Lock()
			out := append(append([]byte{}, body...), e.img[a:a+rt45pBlock]...)
			e.read++
			e.readAll++
			spoil := e.read == e.badSum
			e.mu.Unlock()
			s := e.sum(out)
			if spoil {
				s++
			}
			p.Write(append(append(append([]byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE4}, out...), s), 0xFD))
		case cmd == 0xE4 && mode == 0xE3:
			a, err := blk(0x300)
			if err != nil {
				return err
			}
			if e.sum(body[:6+rt45pBlock]) != body[6+rt45pBlock] {
				return fmt.Errorf("somma errata nel blocco 0x%04X", a)
			}
			e.mu.Lock()
			e.wrote++
			quiet := e.wrote == e.mute
			if !quiet {
				copy(e.img[a:], body[6:6+rt45pBlock])
			}
			e.mu.Unlock()
			if quiet {
				continue
			}
			p.Write(ack)
		default:
			return fmt.Errorf("comando %02X fuori sequenza", cmd)
		}
	}
}
