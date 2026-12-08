// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Retevis RA86 (4.55), scritta dalla descrizione del
// collegamento in testa a drv_ra86.go. Rimanda l'eco come il cavo; accetta
// solo blocchi da 16 byte e, in scrittura, solo nelle due zone scrivibili.
// Dopo un blocco scritto manda due volte 06 (CHIRP scarta il primo byte e
// vuole 06 nel secondo: quale sia il primo su una radio vera non è noto).

import (
	"fmt"
	"sync"
)

type ra86Emu struct {
	mu     sync.Mutex
	img    []byte
	ident  string
	writes int
	ended  bool
}

func (ra86Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ra86Size)
	if len(img) == ra86Size {
		copy(mem, img)
	} else {
		for i := range mem {
			mem[i] = 0xFF
		}
	}
	return &ra86Emu{img: mem, ident: "SMP558\x00\x00"}
}

func (e *ra86Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ra86Emu) serve(p Port) error {
	h, err := emuRead(p, 8)
	if err != nil {
		return nil
	}
	p.Write(h)
	if string(h) != "\x02PROGRAM" {
		return fmt.Errorf("saluto sconosciuto %q", h)
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x02:
			p.Write([]byte{c})
			p.Write([]byte(e.ident))
		case 0x06:
			p.Write([]byte{c, 0x06})
		case 'b':
			p.Write([]byte{c})
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != ra86Block || a%n != 0 || a+n > ra86Size {
				return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
			}
			p.Write([]byte{c, h[0], h[1], h[2]})
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{'R', h[0], h[1], h[2]}, e.img[a:a+n]...)
				e.mu.Unlock()
				p.Write(d)
				continue
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			p.Write(d)
			ok := false
			for _, z := range ra86Ranges {
				ok = ok || a >= z[0] && a < z[1]
			}
			if !ok {
				return fmt.Errorf("scrittura fuori dalle zone scrivibili (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06, 0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
