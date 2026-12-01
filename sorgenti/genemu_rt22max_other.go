//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radio simulata Retevis RT22MAX (4.49), costruita dalla scheda del protocollo
// (ANALISI_Retevis_RT22MAX.md) e non dal driver: «PROGRGS» → 06; 02 → 8 byte di
// identificazione; 06 → 06 (sempre); «R» indirizzo lunghezza → «W» indirizzo
// lunghezza + dati, solo per le due richieste che fa il programma del costruttore
// (16 byte a 0x0360, 64 byte a un multiplo di 64); «W» indirizzo 10 + 16 byte →
// 06; 62 chiude. Il byte 07 di CHIRP e ogni altro comando sono un errore.

import (
	"bytes"
	"fmt"
	"sync"
)

type rt22maxEmu struct {
	mu     sync.Mutex
	mem    []byte
	ident  []byte
	log    []string
	closed bool
}

func newRT22MaxEmu(img []byte) *rt22maxEmu {
	e := &rt22maxEmu{mem: bytes.Repeat([]byte{0xFF}, rt22maxSize), ident: []byte("P32073\xF8\xFF")}
	copy(e.mem, img)
	return e
}

func (rt22maxFam) emu(m *genModel, img []byte) genEmu { return newRT22MaxEmu(img) }

func (e *rt22maxEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.mem...)
}

func (e *rt22maxEmu) serve(p Port) error {
	magic, err := emuRead(p, 7)
	if err != nil || string(magic) != "PROGRGS" {
		return fmt.Errorf("saluto atteso (% X)", magic)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write(e.ident)
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x06:
			p.Write([]byte{0x06})
		case 'R':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("R%04X/%d", a, n))
			ok := (n == 16 && a == rt22maxPwAt) || (n == 64 && a%64 == 0 && a < rt22maxSize)
			if !ok {
				e.mu.Unlock()
				return fmt.Errorf("lettura non prevista a %04X (%d byte)", a, n)
			}
			d := append([]byte{'W', h[0], h[1], h[2]}, e.mem[a:a+n]...)
			e.mu.Unlock()
			p.Write(d)
		case 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != 16 || a%16 != 0 || a >= rt22maxSize {
				return fmt.Errorf("scrittura non prevista a %04X (%d byte)", a, n)
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("W%04X", a))
			copy(e.mem[a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		case 0x62:
			e.mu.Lock()
			e.closed = true
			e.mu.Unlock()
			return nil
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
