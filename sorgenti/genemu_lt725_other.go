// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della famiglia Luiton LT-725UV / Baojie BJ-218 / BJ-318
// (4.56), scritta dalla descrizione del collegamento in testa a drv_lt725.go.
// Vuole il saluto prima di ogni altro comando e accetta solo blocchi interi
// di 0x40 byte dentro la memoria.

import (
	"fmt"
	"sync"
)

type lt725Emu struct {
	mu     sync.Mutex
	img    []byte
	tail   []byte
	writes int
	exits  int
}

func (lt725Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, lt725Size)
	if len(img) >= lt725Size {
		copy(mem, img)
	} else {
		for i := range mem {
			mem[i] = 0xFF
		}
	}
	return &lt725Emu{img: mem, tail: lt725Tail(m)}
}

func (e *lt725Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append(append([]byte{}, e.img...), e.tail...)
}

func (e *lt725Emu) serve(p Port) error {
	hello, err := emuRead(p, 8)
	if err != nil {
		return nil
	}
	if string(hello) != "PROM_LIN" {
		return fmt.Errorf("saluto sconosciuto %q", hello)
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuRead(p, 4)
		if err != nil {
			return nil
		}
		if string(c) == "EXIT" {
			e.mu.Lock()
			e.exits++
			e.mu.Unlock()
			return nil
		}
		h, err := emuRead(p, 4)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])<<8|int(h[3])
		if n != lt725Block || a%n != 0 || a+n > lt725Size {
			return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
		}
		switch string(c) {
		case "READ":
			e.mu.Lock()
			b := append([]byte{}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(b)
		case "WRIE":
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %q", c)
		}
	}
}
