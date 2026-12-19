//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"fmt"
	"sync"
)

// 4.68: Wouxun KG-989G simulata (dialogo di kg989g.py)
type kg989Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
}

func (f kg989Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, kg989Size)
	copy(mem, img)
	return &kg989Emu{img: mem}
}

func (e *kg989Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *kg989Emu) serve(p Port) error {
	b, err := emuRead(p, 8)
	if err != nil {
		return nil
	}
	write := string(b) == "\x02WRITF\xFF\xFF"
	if !write && string(b) != "\x02RWITF\xFF\xFF" {
		return fmt.Errorf("saluto %q", b)
	}
	p.Write([]byte{0x06})
	key, err := emuRead(p, 16)
	if err != nil {
		return err
	}
	x := &kg989Key{k: key[1] ^ key[3]}
	p.Write(append([]byte("P"), make([]byte, 11)...))
	for _, n := range []int{18, 1} {
		if b, err = emuRead(p, 1); err != nil {
			return err
		}
		if b[0] != 0x06 {
			return fmt.Errorf("atteso 06, ricevuto %02X", b[0])
		}
		out := make([]byte, n)
		if n == 1 {
			out[0] = 0x06
		}
		p.Write(out)
	}
	for {
		c, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		switch c[0] {
		case 'T':
			return nil
		case 0x57:
			n := 4
			if write {
				n = 20
			}
			h, err := emuRead(p, n)
			if err != nil {
				return err
			}
			h = x.dec(h)
			a := int(h[1])<<8 | int(h[2])
			if h[3] != 16 || a%16 != 0 || a+16 > kg989Size {
				return fmt.Errorf("blocco %04X lungo %d", a, h[3])
			}
			if !write {
				e.mu.Lock()
				d := append([]byte{}, e.img[a:a+16]...)
				e.mu.Unlock()
				p.Write(append([]byte{0x57}, x.enc(append([]byte{0, h[1], h[2], 16}, d...))...))
				continue
			}
			if a >= kg989WriteEnd {
				p.Write([]byte{0x15})
				return fmt.Errorf("blocco %04X rifiutato", a)
			}
			e.mu.Lock()
			copy(e.img[a:], h[4:])
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando %02X", c[0])
		}
	}
}
