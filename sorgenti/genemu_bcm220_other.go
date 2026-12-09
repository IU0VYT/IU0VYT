//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.58: radio simulata BridgeCom BCM-220. Dopo gli AA di sveglia accetta un
// solo comando (lettura o scrittura), rifiuta i blocchi oltre il 39, le
// scritture con la somma sbagliata e i dati arrivati nel modo di lettura.

import (
	"fmt"
	"sync"
)

type bcmEmu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	exits  int
}

func (bcmFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, bcmSize)
	if len(img) == bcmSize {
		copy(mem, img)
	}
	return &bcmEmu{img: mem}
}

func (e *bcmEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *bcmEmu) serve(p Port) error {
	// sveglia: AA ripetuti, poi il comando seguito da AA
	var cmd byte
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		if c == 0x37 || c == 0x36 {
			cmd = c
			break
		}
		if c != 0xAA {
			return nil // saluto di un'altra famiglia
		}
	}
	if err := emuExpect(p, "\xAA"); err != nil {
		return err
	}
	p.Write([]byte{0x55})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0xEE:
			e.mu.Lock()
			e.exits++
			e.mu.Unlock()
			p.Write([]byte{0x00})
			return nil
		case 0xBB:
			h, err := emuRead(p, 2)
			if err != nil {
				return err
			}
			blk := int(h[0]) | int(h[1])<<8
			if blk >= bcmSize/256 {
				return fmt.Errorf("blocco %d fuori dalla memoria", blk)
			}
			p.Write([]byte{0xAA})
			if cmd == 0x37 {
				if err := emuExpect(p, "\xAA"); err != nil {
					return err
				}
				e.mu.Lock()
				d := append([]byte{}, e.img[blk*256:blk*256+256]...)
				e.mu.Unlock()
				p.Write(append(d, sum8(d)))
				continue
			}
			d, err := emuRead(p, 257)
			if err != nil {
				return err
			}
			if sum8(d) != 0 {
				return fmt.Errorf("somma errata nel blocco %d", blk)
			}
			e.mu.Lock()
			copy(e.img[blk*256:], d[:256])
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0xAA})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
