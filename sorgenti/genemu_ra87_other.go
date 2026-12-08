// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.57: radio simulata Retevis RA87. Rimanda l'eco di ogni byte (cavo a filo
// unico), risponde solo dopo «PROGRAM», rifiuta i blocchi che non sono da 64
// byte o fuori dalla memoria e le scritture senza la lettura di 0x1F05.

import (
	"bytes"
	"fmt"
	"sync"
)

type ra87Emu struct {
	mu     sync.Mutex
	img    []byte
	id     []byte
	writes int
	exits  int
}

func (ra87Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ra87Size)
	if len(img) == ra87Size {
		copy(mem, img)
	} else {
		for i := range mem {
			mem[i] = 0xFF
		}
		copy(mem[ra87Lim:], "04000480")
	}
	return &ra87Emu{img: mem, id: ra87IDs[0]}
}

func (e *ra87Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ra87Emu) serve(p Port) error {
	if err := emuWaitFor(p, "PROGRAM"); err != nil {
		return nil
	}
	p.Write([]byte("PROGRAM"))
	p.Write([]byte{0x06})
	unlocked := false
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x02:
			p.Write([]byte{c})
			p.Write(e.id)
		case 0x06:
			p.Write([]byte{c, 0x06})
		case 'E':
			b, err := emuRead(p, 6)
			if err != nil {
				return nil
			}
			if !bytes.Equal(b, ra87Exit[1:]) {
				return fmt.Errorf("comando sconosciuto E% X", b)
			}
			p.Write(ra87Exit)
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
			if c == 'R' && a == 0x1F05 && n == 1 {
				p.Write([]byte{c, h[0], h[1], h[2]})
				p.Write([]byte{'W', h[0], h[1], h[2], 0xA5})
				unlocked = true
				continue
			}
			if n != ra87Block || a%ra87Block != 0 || a+n > ra87Size {
				return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
			}
			if c == 'R' {
				p.Write([]byte{c, h[0], h[1], h[2]})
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
			p.Write(append([]byte{c, h[0], h[1], h[2]}, d...))
			if !unlocked {
				return fmt.Errorf("scrittura senza la lettura di 0x1F05")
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
