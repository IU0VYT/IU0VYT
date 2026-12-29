// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.97: radio simulata per Radtel RT-S10 e RT-790, costruita dalla scheda dei fatti
// (non dal driver): due bit di stop, saluto, letture solo da 64 byte, scritture solo da
// 16 byte e solo nelle zone dei canali e dei nomi

import (
	"fmt"
	"sync"
)

type rts10Emu struct {
	mu    sync.Mutex
	img   []byte
	slots int
	wrote int // pezzi scritti
}

func (f rts10Fam) emu(m *genModel, img []byte) genEmu {
	e := &rts10Emu{img: make([]byte, 0x2C00), slots: m.Slots}
	for i := range e.img {
		e.img[i] = 0xFF
	}
	copy(e.img, img)
	return e
}

func (e *rts10Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img[:rts10Size]...)
}

func (e *rts10Emu) serve(p Port) error {
	emuRequireLine(p, false, true)
	if err := emuWaitFor(p, "IiNHSG0N"); err != nil {
		return err
	}
	p.Write([]byte{0x06})
	if err := emuExpect(p, "\x02"); err != nil {
		return err
	}
	p.Write([]byte("RADIO\x00\x00\x00"))
	if err := emuExpect(p, "\x06"); err != nil {
		return err
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil || c == 0x45 {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch {
		case c == 'R' && n == 64 && a%64 == 0 && a+n <= len(e.img):
			e.mu.Lock()
			d := append([]byte{'W', h[0], h[1], h[2]}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(d)
			if err := emuExpect(p, "\x06"); err != nil {
				return err
			}
			p.Write([]byte{0x06})
		case c == 'W' && n == 16 && a%16 == 0:
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			lim := e.slots * 16
			if !(a < lim || a >= rts10Names && a < rts10Names+lim) {
				return fmt.Errorf("scrittura fuori dai canali e dai nomi (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.wrote++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando non valido %02X %04X %02X", c, a, n)
		}
	}
}
