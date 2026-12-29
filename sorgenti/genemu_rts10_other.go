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
	"bytes"
	"fmt"
	"sync"
)

type rts10Emu struct {
	mu    sync.Mutex
	img   []byte
	slots int
	set   []int
	wrote int // pezzi scritti
	wset  int // pezzi scritti nelle impostazioni
}

func (f rts10Fam) emu(m *genModel, img []byte) genEmu {
	e := &rts10Emu{img: make([]byte, 0x2C00), slots: m.Slots, set: f.setAddrs()}
	for i := range e.img {
		e.img[i] = 0xFF
	}
	copy(e.img, img[:min(len(img), rts10Size)])
	for i, a := range e.set {
		// le impostazioni di una radio vera sono valori piccoli: zero se la memoria non le porta
		blk := make([]byte, 64)
		if rts10HasSet(img) {
			copy(blk, img[rts10Set+64*i:])
		}
		copy(e.img[a:], blk)
	}
	return e
}

func (e *rts10Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	// come la legge il programma: canali e nomi al loro posto, il resto FF, le impostazioni in coda
	out := bytes.Repeat([]byte{0xFF}, rts10Full)
	n := e.slots * 16
	copy(out, e.img[:n])
	copy(out[rts10Names:], e.img[rts10Names:rts10Names+n])
	for i, a := range e.set {
		copy(out[rts10Set+64*i:], e.img[a:a+64])
	}
	out[rts10SetMark], out[rts10SetMark+1] = 'S', '1'
	return out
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
			inSet := false
			for _, b := range e.set {
				inSet = inSet || a >= b && a < b+64
			}
			if !(a < lim || a >= rts10Names && a < rts10Names+lim || inSet) {
				return fmt.Errorf("scrittura fuori dai canali, dai nomi e dalle impostazioni (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.wrote++
			if inSet {
				e.wset++
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando non valido %02X %04X %02X", c, a, n)
		}
	}
}
