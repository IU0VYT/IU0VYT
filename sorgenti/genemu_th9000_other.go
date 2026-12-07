// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della famiglia TYT TH-9000 (4.52), scritta dalla descrizione
// del collegamento in testa a drv_th9000.go. Rimanda l'eco come il cavo; la
// versione «Plus» accetta solo «PROGRA:», l'altra solo «PROGRAM» (al saluto
// sbagliato non risponde). Controlla le somme e rifiuta i blocchi che non sono
// da 16 byte, quelli fuori dalla memoria e le scritture nei primi 256 byte.

import (
	"fmt"
	"sync"
)

type th9000Emu struct {
	plus  bool
	mute  bool // non risponde a «END» (succede: CHIRP lo ammette)
	mu    sync.Mutex
	img   []byte
	tries int // saluti ricevuti nell'ultima sessione
	wrote int
	ended bool
}

func (th9000Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, th9000Size)
	if len(img) == th9000Size {
		copy(mem, img)
	} else {
		for i := 0; i < 32; i++ {
			mem[th9000Empty+i], mem[th9000SkipF+i] = 0xFF, 0xFF
		}
		copy(mem[0x10:], "TH-9000")
		lo, hi := m.Bands[0].Lo/1000000, m.Bands[0].Hi/1000000
		for _, p := range []int{0, 8} {
			mem[th9000Range+p], mem[th9000Range+p+1] = byte(lo/100), byte(lo/10%10<<4|lo%10)
			mem[th9000Range+p+4], mem[th9000Range+p+5] = byte(hi/100), byte(hi/10%10<<4|hi%10)
		}
	}
	return &th9000Emu{img: mem}
}

func (e *th9000Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *th9000Emu) serve(p Port) error {
	want := "PROGRAM"
	if e.plus {
		want = "PROGRA:"
	}
	e.mu.Lock()
	e.tries, e.wrote, e.ended = 0, 0, false
	e.mu.Unlock()
	for {
		b, err := emuRead(p, 7)
		if err != nil {
			return nil
		}
		p.Write(b)
		e.mu.Lock()
		e.tries++
		e.mu.Unlock()
		if string(b) == want {
			break
		}
		if s := string(b); s != "PROGRAM" && s != "PROGRA:" {
			return fmt.Errorf("saluto sconosciuto %q", b)
		}
	}
	p.Write([]byte{'Q', 'X', 0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x02:
			p.Write([]byte{c})
			v := make([]byte, 16)
			copy(v, "ITH-9000")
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
			if !e.mute {
				p.Write([]byte{0x06})
			}
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != th9000Block || a%th9000Block != 0 || a+n > th9000Size {
				return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
			}
			if c == 'R' {
				p.Write([]byte{c, h[0], h[1], h[2]})
				e.mu.Lock()
				r := append([]byte{'W', h[0], h[1], h[2]}, e.img[a:a+n]...)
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
			if a < th9000FirstWr {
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
