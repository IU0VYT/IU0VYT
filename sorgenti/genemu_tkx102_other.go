// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata delle veicolari Kenwood TK-7102 / TK-8102 / TK-7108 / TK-8108
// (4.51), scritta dalla descrizione del collegamento in testa a drv_tkx102.go.

import (
	"fmt"
	"sync"
)

type tkx102Emu struct {
	mu    sync.Mutex
	mem   []byte // i 1024 byte della radio (senza l'intestazione dell'immagine)
	code  string
	wrote int
	ended bool
}

func (tkx102Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, tkx102Mem)
	for i := range mem {
		mem[i] = 0xFF
	}
	if len(img) == tkx102Size {
		copy(mem, img[tkx102Head:])
	}
	code := m.Opt.(*tkx102Opt).code
	copy(mem[tkx102Model-tkx102Head:], code)
	return &tkx102Emu{mem: mem, code: code}
}

func (e *tkx102Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append(append([]byte("EX3402\xff\xff"), 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF), e.mem...)
}

func (e *tkx102Emu) serve(p Port) error {
	if err := emuWaitFor(p, "PROGRAM"); err != nil {
		return nil
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("02 atteso dopo PROGRAM")
	}
	p.Write(append(append([]byte{'M'}, e.code...), 0, 0, 0))
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("06 atteso dopo l'identificazione")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'E':
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			return nil
		case 'R':
			h, err := emuRead(p, 3)
			if err != nil {
				return nil
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != tkx102Block || a%tkx102Block != 0 || a+n > tkx102Mem {
				return fmt.Errorf("lettura fuori posto (0x%04X, %d)", a, n)
			}
			e.mu.Lock()
			out := append([]byte{'W', h[0], h[1], h[2]}, e.mem[a:a+n]...)
			e.mu.Unlock()
			p.Write(out)
			for k := 0; k < 2; k++ { // il programma conferma due volte
				if b, err := emuByte(p); err != nil || b != 0x06 {
					return fmt.Errorf("06 atteso dopo il blocco 0x%04X", a)
				}
			}
			p.Write([]byte{0x06})
		case 'W':
			h, err := emuRead(p, 3+tkx102Block)
			if err != nil {
				return nil
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != tkx102Block || a%tkx102Block != 0 || a+n > tkx102Mem {
				return fmt.Errorf("scrittura fuori posto (0x%04X, %d)", a, n)
			}
			e.mu.Lock()
			copy(e.mem[a:], h[3:])
			e.wrote++
			e.mu.Unlock()
			p.Write([]byte{0x06})
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("06 atteso dopo la scrittura del blocco 0x%04X", a)
			}
		default:
			return fmt.Errorf("comando inatteso %02X", c)
		}
	}
}
