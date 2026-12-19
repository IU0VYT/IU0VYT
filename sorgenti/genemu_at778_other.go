//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.50: radio simulata della famiglia AnyTone AT-778UV. Risponde solo dopo
// «PROGRAM», controlla le somme delle scritture, rifiuta i blocchi che non sono
// da 16 byte o fuori dalla memoria e le scritture prima della lettura a 0x3B10
// (quella che fanno il programma del costruttore e CHIRP).

import (
	"fmt"
	"sync"
)

type at778Emu struct {
	// echo: il cavo rimanda al PC ogni byte inviato (filo unico). Il driver di
	// CHIRP conta su questa eco per riconoscere la fine di una risposta: senza,
	// aspetta mezzo secondo a ogni blocco
	echo  bool
	mu    sync.Mutex
	img   []byte
	model string
	ver   string
	band  byte
	wrote int // blocchi scritti nell'ultima sessione
	// 4.56, Retevis RT98: memoria più lunga e nessuna lettura iniziale a 0x3B10
	size    int // 0 = at778Size
	noPrime bool
	// 4.57, AnyTone 5888UVIII: i primi byte non si scrivono mai
	firstWr int
}

func (at778Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, at778Size)
	copy(mem, img)
	e := &at778Emu{img: mem, band: mem[at778Band], echo: true}
	for k, v := range at778o(m).types {
		if e.model == "" || k < e.model {
			e.model, e.ver = k, v[0]
		}
	}
	return e
}

func (e *at778Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *at778Emu) serve(p Port) error {
	if err := emuWaitFor(p, "PROGRAM"); err != nil {
		return nil
	}
	back := func(b ...byte) {
		if e.echo {
			p.Write(b)
		}
	}
	back([]byte("PROGRAM")...)
	p.Write([]byte{'Q', 'X', 0x06})
	primed := false
	e.mu.Lock()
	e.wrote = 0
	e.mu.Unlock()
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x02:
			back(c)
			v := make([]byte, 16)
			v[0] = 'I'
			copy(v[1:8], e.model)
			v[8] = e.band
			copy(v[9:15], e.ver)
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
			back('E', 'N', 'D')
			p.Write([]byte{0x06})
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != at778Block {
				return fmt.Errorf("blocco di %d byte", n)
			}
			if c == 'R' {
				back(c, h[0], h[1], h[2])
				d := make([]byte, n)
				if a == 0x3B10 && !e.noPrime {
					primed = true
				} else if a%at778Block != 0 || a+n > e.sz() {
					return fmt.Errorf("lettura fuori dalla memoria (0x%04X)", a)
				} else {
					e.mu.Lock()
					copy(d, e.img[a:a+n])
					e.mu.Unlock()
				}
				r := append([]byte{'W', h[0], h[1], h[2]}, d...)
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
			back(append([]byte{c, h[0], h[1], h[2]}, d...)...)
			var sum byte
			for _, x := range append(append([]byte{}, h...), d[:n]...) {
				sum += x
			}
			if sum != d[n] || d[n+1] != 0x06 {
				return fmt.Errorf("somma errata nella scrittura a 0x%04X", a)
			}
			if !primed && !e.noPrime {
				return fmt.Errorf("scrittura senza la lettura iniziale a 0x3B10")
			}
			if a%at778Block != 0 || a+n > e.sz() || a < e.firstWr {
				return fmt.Errorf("scrittura fuori dalla memoria (0x%04X)", a)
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

func (e *at778Emu) sz() int {
	if e.size > 0 {
		return e.size
	}
	return at778Size
}

// 4.56: Retevis RT98 (tipo, versione e limite di banda presi dai dati di fabbrica dell'immagine)
func (rt98Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, rt98Size)
	copy(mem, img)
	if len(img) != rt98Size {
		copy(mem[rt98Type:], "RT98V\x00\x00V100")
		mem[rt98Mode] = 1
	}
	return &at778Emu{img: mem, band: mem[rt98Mode], echo: true, size: rt98Size, noPrime: true,
		model: rt98Kind(mem), ver: string(mem[rt98Type+7 : rt98Type+11])}
}

// 4.57: AnyTone 5888UVIII (risponde «I588UVP»; i primi 256 byte sono di sola lettura)
func (at5888iiiFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, at3Size)
	if len(img) == at3Size {
		copy(mem, img)
	} else {
		copy(mem[0x40:], "588UVP")
		for i := 0; i < at3Slots+10; i++ {
			mem[at3Flags+i] = 0x4A // canale vuoto, nessun gruppo
		}
	}
	return &at778Emu{img: mem, echo: true, size: at3Size, noPrime: true, firstWr: 0x0100, model: "588UVP"}
}

// 4.68: AnyTone AT-5189 (risponde «IQX-589»; i primi 256 byte non si scrivono)
func (at5189Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, at5189Size)
	if len(img) == at5189Size {
		copy(mem, img)
	} else {
		copy(mem[0x10:], "QX-589V")
		for i := 0; i < 256; i++ {
			mem[0x0100+i] = 0xFF
		}
	}
	return &at778Emu{img: mem, echo: true, size: at5189Size, noPrime: true, firstWr: at5189First, model: "QX-589", ver: "V101\xF0"}
}
