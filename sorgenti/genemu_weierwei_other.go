//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.58: radio simulate Weierwei. La VEV-V8 Plus è la radio simulata della
// famiglia Leixen con il suo saluto; la VEV-V6 risponde solo dopo «FEIJIE»,
// accetta blocchi da 16 byte agli indirizzi delle sue otto pagine e rifiuta
// il resto.

import (
	"fmt"
	"sync"
)

func (v8pFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, v8pSize)
	for i := range mem {
		mem[i] = 0xFF
	}
	if len(img) == v8pSize {
		copy(mem, img)
	}
	return &leixenEmu{img: mem, hello: v8pHello, helloAck: v8pHelloAck}
}

type v6Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	dones  int
}

func (v6Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, v6Size)
	for i := range mem {
		mem[i] = 0xFF
	}
	if len(img) == v6Size {
		copy(mem, img)
	}
	return &v6Emu{img: mem}
}

func (e *v6Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// at: posizione nell'immagine di un indirizzo della radio (-1 se non è in una pagina)
func (e *v6Emu) at(a int) int {
	a -= 0xA000
	if a < 0 || a >= 8*0x200 || a%0x200 >= 0x100 || a%v6Block != 0 {
		return -1
	}
	return a/0x200*0x100 + a%0x200
}

func (e *v6Emu) serve(p Port) error {
	if err := emuWaitFor(p, "FEIJIE"); err != nil {
		return nil
	}
	p.Write([]byte("VEV-V6 simulata   "))
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'D':
			if err := emuExpect(p, "ONE"); err != nil {
				return err
			}
			e.mu.Lock()
			e.dones++
			e.mu.Unlock()
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			at := e.at(int(h[1])<<8 | int(h[2]))
			if h[0] != v6Block || at < 0 {
				return fmt.Errorf("blocco fuori posto (%d byte a 0x%02X%02X)", h[0], h[1], h[2])
			}
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{0x06}, e.img[at:at+v6Block]...)
				e.mu.Unlock()
				p.Write(d)
				continue
			}
			d, err := emuRead(p, v6Block)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[at:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
