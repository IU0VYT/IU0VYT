//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.58: radio simulata Kenwood TH-K20. Controlla il byte della chiave
// ricavato dall'identificazione, lavora in XOR con 0x41 dopo lo scambio
// iniziale, rifiuta le letture fuori dalle tre zone e le scritture fuori da
// 0x0000-0x15C0 o non a blocchi di 16 byte.

import (
	"fmt"
	"sync"
)

type thk20Emu struct {
	mu     sync.Mutex
	img    []byte
	id     []byte
	writes int
	ended  bool
}

func (thk20Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, thk20Size)
	for i := range mem {
		mem[i] = 0xFF
	}
	if len(img) == thk20Size {
		copy(mem, img)
	} else {
		copy(mem[0x1E50:], "\x00TH-K20")
	}
	id := make([]byte, 44)
	for i := range id {
		id[i] = byte(0x20 + i)
	}
	copy(id[2:], "TH-K20")
	return &thk20Emu{img: mem, id: id}
}

func (e *thk20Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *thk20Emu) serve(p Port) error {
	if err := emuWaitFor(p, "$AMAPRG"); err != nil {
		return nil
	}
	p.Write([]byte{'&'})
	p.Write([]byte{thk20Syn})
	if err := emuExpect(p, "\x12"); err != nil {
		return err
	}
	p.Write(e.id)
	k, err := emuRead(p, 2)
	if err != nil {
		return err
	}
	var sum byte
	for _, v := range e.id[28:40] {
		sum += v
	}
	if k[0] != sum^byte(0x100-thk20Key) || k[1] != thk20Syn {
		return fmt.Errorf("chiave della sessione errata (% X)", k)
	}
	p.Write([]byte{thk20Syn})
	x := func(b []byte) []byte {
		o := make([]byte, len(b))
		for i, v := range b {
			o[i] = v ^ thk20Key
		}
		return o
	}
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c ^ thk20Key {
		case 'U':
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			p.Write(x([]byte{thk20Syn}))
			return nil
		case 'c', 'h':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			h = x(h)
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if c^thk20Key == 'c' {
				ok := false
				for _, rg := range thk20Read {
					ok = ok || a >= rg[0] && a+n <= rg[1]
				}
				if !ok || n == 0 {
					return fmt.Errorf("lettura fuori posto (0x%04X, %d byte)", a, n)
				}
				e.mu.Lock()
				d := append([]byte{'h'}, e.img[a:a+n]...)
				e.mu.Unlock()
				p.Write(x(d))
				if b, err := emuRead(p, 1); err != nil || b[0]^thk20Key != thk20Syn {
					return fmt.Errorf("conferma mancante dopo la lettura a 0x%04X", a)
				}
				p.Write(x([]byte{thk20Syn}))
				continue
			}
			if n != 0x10 || a%0x10 != 0 || a+n > 0x15C0 {
				return fmt.Errorf("scrittura fuori posto (0x%04X, %d byte)", a, n)
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[a:], x(d))
			e.writes++
			e.mu.Unlock()
			p.Write(x([]byte{thk20Syn}))
		default:
			return fmt.Errorf("comando sconosciuto %02X", c^thk20Key)
		}
	}
}
