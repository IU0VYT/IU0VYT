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

// 4.79: Kenwood TK-7160 / TK-8160 / TK-7162 simulate. Ingresso come le TK-x180
// («PROGRAM» a 9600 baud → 16, poi 06 a 19200 baud; 02 → sigla di 8 byte;
// 06 → 06). «hRDA» → 06 e poi è la radio a mandare tutta la memoria a blocchi
// da 0x40 byte ('W' indirizzo lunghezza dati, oppure 'Z' indirizzo lunghezza
// per un blocco tutto a FF), aspettando 06 dopo ognuno. In scrittura accetta
// 'W' indirizzo lunghezza dati solo dentro le due parti che il programma del
// costruttore scrive. 'E' → 06 chiude la sessione.
type kwx160Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
}

func (kwx160Fam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, kwx160Size)
	copy(mem, img)
	return &kwx160Emu{img: mem[:kwx160Size]}
}

func (e *kwx160Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *kwx160Emu) serve(p Port) error {
	emuRequireLine(p, false, true)
	for {
		if err := emuWaitFor(p, "PROGRAM"); err != nil {
			return nil
		}
		if b := kwx180PeerBaud(p); b != 0 && b != 9600 {
			return fmt.Errorf("«PROGRAM» a %d baud", b)
		}
		p.Write([]byte{0x16})
		p.Write([]byte{0x06})
		if err := emuExpect(p, "\x02"); err != nil {
			return err
		}
		if b := kwx180PeerBaud(p); b != 0 && b != 19200 {
			return fmt.Errorf("dopo l'ingresso il PC è a %d baud", b)
		}
		e.mu.Lock()
		id := append(append([]byte{}, e.img[kwx160ID:kwx160ID+6]...), 0xFF, 0xFF)
		e.mu.Unlock()
		p.Write(id)
		if err := emuExpect(p, "\x06"); err != nil {
			return err
		}
		p.Write([]byte{0x06})
	session:
		for {
			c, err := emuRead(p, 1)
			if err != nil {
				return nil
			}
			switch c[0] {
			case 'E':
				p.Write([]byte{0x06})
				break session
			case 'h':
				if err := emuExpect(p, "RDA"); err != nil {
					return err
				}
				p.Write([]byte{0x06})
				mem := e.image()
				for a := 0; a < kwx160Size; a += kwx160Blk {
					d := mem[a : a+kwx160Blk]
					h := []byte{'W', byte(a >> 8), byte(a), kwx160Blk}
					if bytes.Equal(d, bytes.Repeat([]byte{0xFF}, kwx160Blk)) {
						h[0] = 'Z'
						p.Write(h)
					} else {
						p.Write(append(h, d...))
					}
					if err := emuExpect(p, "\x06"); err != nil {
						return err
					}
				}
			case 'W':
				h, err := emuRead(p, 3)
				if err != nil {
					return nil
				}
				a, n := int(h[0])<<8|int(h[1]), int(h[2])
				ok := false
				for _, rg := range kwx160Ranges {
					if a >= rg[0] && a+n <= rg[1] && n > 0 && n <= kwx160Blk {
						ok = true
					}
				}
				if !ok {
					return fmt.Errorf("scrittura fuori dalle parti ammesse: 0x%04X, %d byte", a, n)
				}
				d, err := emuRead(p, n)
				if err != nil {
					return nil
				}
				e.mu.Lock()
				copy(e.img[a:], d)
				e.writes++
				e.mu.Unlock()
				p.Write([]byte{0x06})
			default:
				return fmt.Errorf("comando sconosciuto %02X", c[0])
			}
		}
	}
}
