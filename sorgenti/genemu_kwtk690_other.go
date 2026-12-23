//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"fmt"
	"sync"
)

// 4.79: Kenwood TK-690 / TK-790 / TK-890 simulate (vedi drv_kwtk690.go per il
// collegamento). Un 06 arrivato da solo fra un blocco e l'altro viene ignorato:
// CHIRP in certi casi ne manda uno in più durante la scrittura.
type kwx90Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
}

func (kwx90Fam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, kwx90Size)
	copy(mem, img)
	return &kwx90Emu{img: mem[:kwx90Size]}
}

func (e *kwx90Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *kwx90Emu) put(at int, d []byte) {
	e.mu.Lock()
	copy(e.img[at:], d)
	e.writes++
	e.mu.Unlock()
}

func (e *kwx90Emu) serve(p Port) error {
	ff := func(n int) []byte { return bytes.Repeat([]byte{0xFF}, n) }
	for {
		if err := emuWaitFor(p, "PROGRAM"); err != nil {
			return nil
		}
		p.Write([]byte{0x06})
		if err := emuExpect(p, "\x02\x0F"); err != nil {
			return err
		}
		mem := e.image()
		p.Write(mem[kwx90ID : kwx90ID+10])
		if err := emuExpect(p, "\x06"); err != nil {
			return err
		}
		p.Write([]byte{0x06})
	session:
		for {
			c, err := emuRead(p, 1)
			if err != nil {
				return nil
			}
			mem = e.image()
			switch c[0] {
			case 'E':
				break session
			case 0x06:
			case 'R', 'W', 'Z':
				h, err := emuRead(p, 3)
				if err != nil {
					return nil
				}
				k := (int(h[1])<<8 | int(h[2])) - kwx90LowAddr
				if h[0] != 0x0F || k < 0 || k >= kwx90LowN {
					return fmt.Errorf("blocco non valido %c % X", c[0], h)
				}
				at := k * kwx90LowBlk
				switch c[0] {
				case 'R':
					d := mem[at : at+kwx90LowBlk]
					if bytes.Equal(d, ff(kwx90LowBlk)) {
						p.Write([]byte{0x5A, 0xFF})
					} else {
						p.Write(append(append([]byte{'W'}, d...), kwtkSum(d)))
					}
					if err := emuExpect(p, "\x06"); err != nil {
						return err
					}
				case 'W':
					b, err := emuRead(p, kwx90LowBlk+1)
					if err != nil {
						return nil
					}
					if kwtkSum(b[:kwx90LowBlk]) != b[kwx90LowBlk] {
						return fmt.Errorf("somma di controllo errata nel blocco 0x%04X", at)
					}
					e.put(at, b[:kwx90LowBlk])
				case 'Z':
					if err := emuExpect(p, "\xFF"); err != nil {
						return err
					}
					e.put(at, ff(kwx90LowBlk))
				}
				p.Write([]byte{0x06})
			case 'T', 'Y':
				h, err := emuRead(p, 2)
				if err != nil {
					return nil
				}
				if h[0] != 0x0F || h[1] < 1 || int(h[1]) > kwx90MidN {
					return fmt.Errorf("blocco non valido %c % X", c[0], h)
				}
				at := kwx90MidAt + (int(h[1])-1)*kwx90MidBlk
				if c[0] == 'T' {
					p.Write(append([]byte{'Y'}, mem[at:at+kwx90MidBlk]...))
					if err := emuExpect(p, "\x06"); err != nil {
						return err
					}
				} else {
					b, err := emuRead(p, kwx90MidBlk+1)
					if err != nil {
						return nil
					}
					if b[0] != 0 {
						return fmt.Errorf("blocco 'Y' senza lo zero iniziale")
					}
					e.put(at, b[1:])
				}
				p.Write([]byte{0x06})
			case 'S', 'X', '[':
				h, err := emuRead(p, 4)
				if err != nil {
					return nil
				}
				a := int(h[1])<<8 | int(h[2])
				if h[0] != 0x8F || h[3] != kwx90HiBlk || a%kwx90HiBlk != 0 || a >= kwx90HiBlk*kwx90HiN {
					return fmt.Errorf("blocco non valido %c % X", c[0], h)
				}
				at := kwx90HiAt + a
				switch c[0] {
				case 'S':
					d := mem[at : at+kwx90HiBlk]
					if bytes.Equal(d, ff(kwx90HiBlk)) {
						p.Write([]byte{0x5B, h[1], h[2], 0xFF})
					} else {
						p.Write(append([]byte{0x58, h[1], h[2]}, d...))
					}
					if err := emuExpect(p, "\x06"); err != nil {
						return err
					}
				case 'X':
					b, err := emuRead(p, kwx90HiBlk)
					if err != nil {
						return nil
					}
					e.put(at, b)
				case '[':
					if err := emuExpect(p, "\xFF"); err != nil {
						return err
					}
					e.put(at, ff(kwx90HiBlk))
				}
				p.Write([]byte{0x06})
			default:
				return fmt.Errorf("comando sconosciuto %02X", c[0])
			}
		}
	}
}
