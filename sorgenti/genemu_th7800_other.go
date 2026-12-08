// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della TYT TH-7800 (4.55), scritta dalla descrizione del
// collegamento in testa a drv_th7800.go. Accetta solo blocchi da 128 byte
// allineati, da 0x0100 in poi; in scrittura solo fino a 0xF3FF.

import (
	"bytes"
	"fmt"
	"sync"
)

type th78Emu struct {
	o      *th78Opt
	mu     sync.Mutex
	img    []byte
	writes int
	ended  string
	short  bool // manda solo 15 byte di sigla (alcune TH-9800)
}

func (th78Fam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, th78Size)
	if len(img) == th78Size {
		copy(mem, img)
	} else {
		copy(mem, "TH9800\xff\xffV14x\xff\xff\xff\xff")
		copy(mem[0xFE18:], "TH9800")
		copy(mem[0xFE40:], make([]byte, 16))
		if th78o(m).th98 {
			mem[0xFE41] = 0x60
		}
		copy(mem[th78Active:], make([]byte, 384))
	}
	return &th78Emu{o: th78o(m), img: mem}
}

func (e *th78Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *th78Emu) serve(p Port) error {
	h, err := emuRead(p, 7)
	if err != nil {
		return nil
	}
	if string(h) != "\x02"+e.o.hello {
		return fmt.Errorf("saluto sconosciuto %q", h)
	}
	p.Write([]byte("A"))
	if h, err = emuRead(p, 2); err != nil || string(h) != e.o.ask+"\x02" {
		return fmt.Errorf("richiesta della sigla non valida %q", h)
	}
	e.mu.Lock()
	id := append([]byte{}, e.img[:th78Head]...)
	e.mu.Unlock()
	if e.short {
		id = id[:th78Head-1]
	}
	p.Write(id)
	if c, err := emuByte(p); err != nil || c != 'A' {
		return fmt.Errorf("sigla non confermata")
	}
	p.Write([]byte("A"))
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'E':
			b, err := emuRead(p, 3)
			if err != nil || (string(b) != "NDR" && string(b) != "NDW") {
				return fmt.Errorf("chiusura non valida E%s", b)
			}
			e.mu.Lock()
			e.ended = "E" + string(b)
			e.mu.Unlock()
			if b[2] == 'W' {
				p.Write([]byte("A"))
			}
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != th78Block || a%n != 0 || a < 0x0100 || a+n > 0x10000 || c == 'W' && a >= 0xF400 {
				return fmt.Errorf("blocco fuori posto (%c 0x%04X, %d byte)", c, a, n)
			}
			pos := a + th78Head - 0x0100
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{'W', h[0], h[1], h[2]}, e.img[pos:pos+n]...)
				e.mu.Unlock()
				p.Write(d)
				if k, err := emuByte(p); err != nil || k != 'A' {
					return fmt.Errorf("lettura a 0x%04X non confermata", a)
				}
				p.Write([]byte("A"))
				continue
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[pos:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte("A"))
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
