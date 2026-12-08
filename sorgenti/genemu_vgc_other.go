// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.57: radio simulata BTECH UV-50X3. Risponde solo dopo «V66LINK», rifiuta i
// blocchi che non sono da 64 byte, fuori dalla memoria o scritti oltre 0x7000.

import (
	"fmt"
	"sync"
)

type vgcEmu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	exits  int
}

func (vgcFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, vgcSize)
	if len(img) == vgcSize {
		copy(mem, img)
	} else {
		for i := range mem {
			mem[i] = 0xFF
		}
		for i := 0x6000; i < 0x6100; i++ {
			mem[i] = 0
		}
		copy(mem[vgcIDPos:], vgcIdent)
	}
	return &vgcEmu{img: mem}
}

func (e *vgcEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *vgcEmu) serve(p Port) error {
	if err := emuWaitFor(p, "V66LINK"); err != nil {
		return nil
	}
	p.Write([]byte(vgcIdent))
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'E':
			e.mu.Lock()
			e.exits++
			e.mu.Unlock()
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != vgcBlock || a%vgcBlock != 0 || a+n > vgcSize {
				return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
			}
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{'W', h[0], h[1], h[2]}, e.img[a:a+n]...)
				e.mu.Unlock()
				p.Write(d)
				continue
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			if a >= vgcWrSize {
				return fmt.Errorf("scrittura fuori dalla zona ammessa (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
