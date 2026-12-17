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

// 4.64: ripetitore Retevis RT97S simulato (dialogo di retevis_rt97s.py)
type rt97sEmu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	ident  string // identificativo mandato dopo 02 (otto byte)
}

func (f rt97sFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, rt97sSize)
	copy(mem, img)
	return &rt97sEmu{img: mem, ident: "P3118\x00\x00\x00"}
}

func (e *rt97sEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *rt97sEmu) serve(p Port) error {
	b, err := emuRead(p, 7)
	if err != nil {
		return nil
	}
	if string(b) != "PROGRAM" {
		return fmt.Errorf("saluto %q", b)
	}
	p.Write([]byte{0x06})
	for _, st := range []struct {
		in  byte
		out []byte
	}{{0x02, []byte(e.ident)}, {0x06, []byte{0x06}}, {0x07, []byte{0x4E}}} {
		if b, err = emuRead(p, 1); err != nil {
			return err
		}
		if b[0] != st.in {
			return fmt.Errorf("atteso %02X, ricevuto %02X", st.in, b[0])
		}
		p.Write(st.out)
	}
	for {
		c, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		switch c[0] {
		case 'E':
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a := int(h[0])<<8 | int(h[1])
			if h[2] != 16 || a%16 != 0 || a+16 > rt97sSize {
				return fmt.Errorf("blocco %04X lungo %d", a, h[2])
			}
			if c[0] == 'R' {
				e.mu.Lock()
				d := append([]byte{}, e.img[a:a+16]...)
				e.mu.Unlock()
				p.Write(append(append([]byte{'W', h[0], h[1], 16}, d...), rt97sSum(d)))
				continue
			}
			d, err := emuRead(p, 17)
			if err != nil {
				return err
			}
			ok := rt97sSum(d[:16]) == d[16]
			in := false
			for _, w := range rt97sWrite {
				in = in || (a >= w[0] && a < w[1])
			}
			if !ok || !in {
				p.Write([]byte{0x15})
				return fmt.Errorf("blocco %04X rifiutato", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d[:16])
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando %02X", c[0])
		}
	}
}
