// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della famiglia Leixen VV-898 (4.52), scritta dalla descrizione
// del collegamento in testa a drv_leixen.go. Controlla il saluto, lo XOR di
// ogni pacchetto, la conferma dopo ogni scrittura e rifiuta i blocchi che non
// sono da 16 byte o fuori dalla memoria.

import (
	"bytes"
	"fmt"
	"sync"
)

type leixenEmu struct {
	mu    sync.Mutex
	img   []byte
	read  int
	wrote []int // indirizzi scritti nell'ultima sessione
	ended bool
	// 4.58: saluto e risposta di una radio con lo stesso collegamento e un
	// saluto suo (Weierwei VEV-V8 Plus); vuoti = quelli della famiglia Leixen
	hello, helloAck []byte
}

func (leixenFam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, leixenSize)
	if len(img) == leixenSize {
		copy(mem, img)
	} else {
		o := leixeno(m)
		copy(mem[leixenBrand:], o.brand)
		copy(mem[leixenModel:], o.ident())
	}
	return &leixenEmu{img: mem}
}

func (e *leixenEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *leixenEmu) serve(p Port) error {
	hello, helloAck := leixenHello, leixenHelloAck
	if e.hello != nil {
		hello, helloAck = e.hello, e.helloAck
	}
	if err := emuWaitFor(p, string(hello)); err != nil {
		return nil
	}
	p.Write(helloAck)
	if b, err := emuRead(p, 3); err != nil || !bytes.Equal(b, leixenAck) {
		return fmt.Errorf("conferma del saluto mancante")
	}
	p.Write(leixenAck)
	e.mu.Lock()
	e.read, e.wrote, e.ended = 0, nil, false
	e.mu.Unlock()
	for {
		h, err := emuRead(p, 4)
		if err != nil {
			return nil
		}
		if bytes.Equal(h, leixenEnd) {
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			p.Write([]byte{0x64, 0x05, 0x06, 0x06, 0x06, 0x06, 0x06, 0x61})
			return nil
		}
		n := int(h[1]) - 2
		a := int(h[2])<<8 | int(h[3])
		if n < 1 {
			return fmt.Errorf("pacchetto troppo corto")
		}
		d, err := emuRead(p, n+1)
		if err != nil {
			return err
		}
		var x byte
		for _, v := range append(append([]byte{}, h...), d[:n]...) {
			x ^= v
		}
		if x != d[n] {
			return fmt.Errorf("XOR errato nel pacchetto a 0x%04X", a)
		}
		switch h[0] {
		case 'R':
			if n != 1 || d[0] != leixenBlock || a+leixenBlock > leixenSize {
				return fmt.Errorf("lettura fuori posto (0x%04X)", a)
			}
			e.mu.Lock()
			out := leixenFrame('W', a, e.img[a:a+leixenBlock])
			e.read++
			e.mu.Unlock()
			p.Write(out)
		case 'W':
			if n != leixenBlock || a+leixenBlock > leixenSize {
				return fmt.Errorf("scrittura fuori posto (0x%04X, %d byte)", a, n)
			}
			if b, err := emuRead(p, 3); err != nil || !bytes.Equal(b, leixenAck) {
				return fmt.Errorf("conferma mancante dopo la scrittura a 0x%04X", a)
			}
			e.mu.Lock()
			copy(e.img[a:], d[:n])
			e.wrote = append(e.wrote, a)
			e.mu.Unlock()
			p.Write(leixenAck)
		default:
			return fmt.Errorf("comando sconosciuto %02X", h[0])
		}
	}
}
