// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.99: radio simulata per la Retevis RT27, costruita dalla scheda dei fatti (non dal
// driver): tre byte e «PROGRAM», una lettera di risposta secondo la versione della
// memoria, letture e scritture solo da 16 byte; si scrivono soltanto le impostazioni
// (4000h-402Fh) e i canali (8080h-81CFh), mai la taratura.

import (
	"bytes"
	"fmt"
	"sync"
)

type rt27Emu struct {
	mu     sync.Mutex
	img    []byte // nella forma del driver
	pwd    [32]byte
	letter byte // risposta al saluto: 'S' versione 2, 'B' versione 3, 'C' versione 1
	wrote  []int
	pwdRd  int // letture dei blocchi a 4040h
}

// rt27EmuCal: taratura inventata (cinque punti fra 400 e 480 MHz, due tabelle da 12)
func rt27EmuCal() []byte {
	cal := make([]byte, rt27CalLen)
	for k, p := range [][4]int{{400, 0xB0, 0x48, 0x20}, {420, 0xB8, 0x50, 0x1C}, {440, 0xC4, 0x58, 0x18}, {460, 0xBC, 0x4C, 0x22}, {480, 0xA6, 0x40, 0x2A}} {
		copy(cal[5*k:], []byte{byte(p[0] >> 8), byte(p[0]), byte(p[1]), byte(p[2]), byte(p[3])})
	}
	for i := 0; i < 12; i++ {
		cal[0x42+i], cal[0x4E+i] = byte(0x60+i), byte(0x30+i)
	}
	return cal
}

func newRt27Emu(ver int, img []byte) *rt27Emu {
	e := &rt27Emu{img: make([]byte, rt27Size), letter: map[int]byte{1: 'C', 2: 'S', 3: 'B'}[ver]}
	e.img[rt27VerOff] = byte(ver)
	copy(e.img[rt27CalOff:], rt27EmuCal())
	for i := range e.pwd {
		e.pwd[i] = 0xFF
	}
	if len(img) == rt27Size {
		// una scheda nuova non ha taratura: la radio simulata, come una vera, tiene la sua
		if bytes.Equal(img[rt27CalOff:rt27CalOff+rt27CalLen], make([]byte, rt27CalLen)) {
			copy(e.img[:rt27CalOff], img[:rt27CalOff])
		} else {
			copy(e.img, img)
			e.letter = map[byte]byte{2: 'S', 3: 'B'}[img[rt27VerOff]]
		}
	}
	return e
}

func (rt27Fam) emu(m *genModel, img []byte) genEmu { return newRt27Emu(2, img) }

func (e *rt27Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// at: i 16 byte all'indirizzo a della radio (nil = indirizzo che non esiste) e se si
// possono scrivere
func (e *rt27Emu) at(a int) (b []byte, writable bool) {
	switch {
	case a%16 != 0:
		return nil, false
	case a >= 0x4000 && a < 0x4000+rt27SetLen:
		return e.img[a-0x4000 : a-0x4000+16], true
	case a == 0x4040 || a == 0x4050:
		return e.pwd[a-0x4040 : a-0x4040+16], false
	case a >= 0x8080 && a < 0x81D0:
		return e.img[a-0x8080+rt27ChanOff : a-0x8080+rt27ChanOff+16], true
	case a >= 0x81D0 && a < 0x81D0+rt27CalLen:
		return e.img[a-0x81D0+rt27CalOff : a-0x81D0+rt27CalOff+16], false
	}
	return nil, false
}

func (e *rt27Emu) serve(p Port) error {
	h, err := emuRead(p, 10)
	if err != nil {
		return err
	}
	if string(h[3:]) != "PROGRAM" {
		return fmt.Errorf("saluto non valido % X", h)
	}
	p.Write([]byte{e.letter})
	for {
		c, err := emuByte(p)
		if err != nil || c == 'E' {
			return nil
		}
		q, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(q[0])<<8|int(q[1]), int(q[2])
		e.mu.Lock()
		b, wr := e.at(a)
		switch {
		case c == 'R' && n == 16 && b != nil:
			if a == 0x4040 || a == 0x4050 {
				e.pwdRd++
			}
			d := append([]byte{'W', q[0], q[1], q[2]}, b...)
			e.mu.Unlock()
			p.Write(d)
		case c == 'W' && n == 16 && b != nil && wr:
			e.mu.Unlock()
			d, err := emuRead(p, 16)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(b, d)
			e.wrote = append(e.wrote, a)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			e.mu.Unlock()
			return fmt.Errorf("comando non valido %02X %04X %02X", c, a, n)
		}
	}
}
