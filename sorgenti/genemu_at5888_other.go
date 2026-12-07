// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della famiglia AnyTone AT-5888UV (4.52), scritta dalla
// descrizione del collegamento in testa a drv_at5888.go. Rimanda l'eco come il
// cavo, risponde solo dopo «PROGRAM», controlla le somme, rifiuta i blocchi che
// non sono da 16 byte, quelli fuori dalla memoria e le scritture nei primi 256
// byte.

import (
	"fmt"
	"sync"
)

type at5888Emu struct {
	mu    sync.Mutex
	img   []byte
	ident string
	read  int // blocchi letti nell'ultima sessione
	wrote int // blocchi scritti nell'ultima sessione
	ended bool
}

func (at5888Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, at5888Size)
	if len(img) == at5888Size {
		copy(mem, img)
	} else {
		for i := at5888Flags; i < at5888Flags+at5888Slots/2; i++ {
			mem[i] = 0xFF // nessun canale in uso
		}
		for i := at5888Mem; i < at5888MemEnd; i++ {
			mem[i] = 0xFF
		}
		copy(mem[0x30:], at5888o(m).file[0])
	}
	return &at5888Emu{img: mem, ident: at5888o(m).ident}
}

func (e *at5888Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *at5888Emu) serve(p Port) error {
	if err := emuWaitFor(p, "PROGRAM"); err != nil {
		return nil
	}
	p.Write([]byte("PROGRAM"))
	p.Write([]byte{'Q', 'X', 0x06})
	e.mu.Lock()
	e.read, e.wrote, e.ended = 0, 0, false
	e.mu.Unlock()
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x02:
			p.Write([]byte{c})
			v := make([]byte, 16)
			v[0] = 'I'
			copy(v[1:8], e.ident)
			v[15] = 0x06
			p.Write(v)
		case 'E':
			b, err := emuRead(p, 2)
			if err != nil {
				return nil
			}
			if string(b) != "ND" {
				return fmt.Errorf("comando sconosciuto E%s", b)
			}
			p.Write([]byte("END"))
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			p.Write([]byte{0x06})
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != at5888Block || a%at5888Block != 0 || a+n > at5888Size {
				return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
			}
			if c == 'R' {
				p.Write([]byte{c, h[0], h[1], h[2]})
				e.mu.Lock()
				r := append([]byte{'W', h[0], h[1], h[2]}, e.img[a:a+n]...)
				e.read++
				e.mu.Unlock()
				var sum byte
				for _, x := range r[1:] {
					sum += x
				}
				p.Write(append(r, sum, 0x06))
				continue
			}
			d, err := emuRead(p, n+2)
			if err != nil {
				return err
			}
			p.Write(append([]byte{c, h[0], h[1], h[2]}, d...))
			var sum byte
			for _, x := range append(append([]byte{}, h...), d[:n]...) {
				sum += x
			}
			if sum != d[n] || d[n+1] != 0x06 {
				return fmt.Errorf("somma errata nella scrittura a 0x%04X", a)
			}
			if a < at5888FirstWr {
				return fmt.Errorf("scrittura nell'area riservata (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d[:n])
			e.wrote++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
