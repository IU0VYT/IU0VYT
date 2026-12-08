// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Zastone ZT-D9000 (4.55), scritta dalla descrizione del
// collegamento in testa a drv_d9000.go. Controlla la forma e le somme dei
// pacchetti; nak: numero di blocchi a cui risponde NAK la prima volta.

import (
	"fmt"
	"sync"
)

type d9000Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	nak    int
	deaf   int // tentativi di collegamento ignorati
	ended  bool
}

func (d9000Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, d9000Size)
	if len(img) == d9000Size {
		copy(mem, img)
	} else {
		copy(mem, d9000Magic)
		for i := 0x6000; i < d9000Size; i++ {
			mem[i] = 0xFF
		}
	}
	return &d9000Emu{img: mem}
}

func (e *d9000Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *d9000Emu) serve(p Port) error {
	for {
		h, err := emuRead(p, 4)
		if err != nil {
			return nil
		}
		if h[0] != 0x02 || h[1] != 0x23 || h[2]+h[3] != 0xDB {
			return fmt.Errorf("pacchetto sconosciuto % X", h)
		}
		switch h[2] {
		case 0xE0, 0xE1, 0xE7:
			if c, err := emuByte(p); err != nil || c != 0x03 {
				return fmt.Errorf("pacchetto senza chiusura")
			}
			switch h[2] {
			case 0xE0:
				if e.deaf > 0 {
					e.deaf--
					continue
				}
				p.Write(d9000Ack)
			case 0xE1:
				p.Write(append(append([]byte{}, d9000Band...), make([]byte, 17)...))
			default:
				e.mu.Lock()
				e.ended = true
				e.mu.Unlock()
				p.Write(d9000Ack)
				return nil
			}
		case 0xE5:
			b, err := emuRead(p, 4)
			if err != nil {
				return err
			}
			a, n := int(b[0])<<8|int(b[1]), int(b[2])
			if b[3] != 0x03 || n != d9000Block || a%n != 0 || a+n > d9000Size {
				return fmt.Errorf("lettura fuori posto (0x%04X, %d byte)", a, n)
			}
			e.mu.Lock()
			body := append([]byte{b[0], b[1], b[2]}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(append(append([]byte{0x02, 0x23, 0xE5, 0xF6}, body...), d9000Sum(body), 0x03))
		case 0xE6:
			b, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(b[0])<<8|int(b[1]), int(b[2])
			d, err := emuRead(p, n+2)
			if err != nil {
				return err
			}
			if !(a == 12 && n == 2) && !(n == d9000Block && a%n == 0 && a >= 0x0400 && a+n <= d9000Size) {
				return fmt.Errorf("scrittura fuori posto (0x%04X, %d byte)", a, n)
			}
			if d[n+1] != 0x03 || d[n] != d9000Sum(append(append([]byte{}, b...), d[:n]...)) {
				return fmt.Errorf("somma errata nella scrittura a 0x%04X", a)
			}
			if e.nak > 0 {
				e.nak--
				p.Write([]byte{0x02, 0x4E, 0x41, 0x4B, 0x03})
				continue
			}
			e.mu.Lock()
			copy(e.img[a:], d[:n])
			e.writes++
			e.mu.Unlock()
			p.Write(d9000Ack)
		default:
			return fmt.Errorf("comando sconosciuto %02X", h[2])
		}
	}
}
