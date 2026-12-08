// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Baojie BJ-9900 (4.55), scritta dalla descrizione del
// collegamento in testa a drv_bj9900.go. Accetta solo i blocchi delle sei zone
// note, con l'indirizzo e la lunghezza giusti.

import (
	"fmt"
	"sync"
)

type bj99Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
}

func (bj99Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, bj99Size)
	if len(img) == bj99Size {
		copy(mem, img)
	} else {
		for i := range mem {
			mem[i] = 0xFF
		}
	}
	// una radio vera chiude la memoria con «a capo» (l'immagine di prova di CHIRP no)
	mem[bj99Size-2], mem[bj99Size-1] = '\r', '\n'
	return &bj99Emu{img: mem}
}

func (e *bj99Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// pos: posizione nell'immagine del blocco all'indirizzo a (-1 se non esiste)
func bj99Pos(a, n int) int {
	pos := 0
	for _, z := range bj99Zones {
		if d := a - z[0]; d >= 0 && d < z[1]*z[2] && d%z[2] == 0 && n == z[2] {
			return pos + d
		}
		pos += z[1] * z[2]
	}
	return -1
}

func (e *bj99Emu) serve(p Port) error {
	for {
		h, err := emuRead(p, 8)
		if err != nil {
			return nil
		}
		a, n := int(h[4])<<8|int(h[5]), int(h[6])<<8|int(h[7])
		pos := bj99Pos(a, n)
		if pos < 0 {
			return fmt.Errorf("blocco fuori posto (0x%04X, %d byte)", a, n)
		}
		switch string(h[:4]) {
		case "READ":
			e.mu.Lock()
			b := append([]byte{}, e.img[pos:pos+n]...)
			e.mu.Unlock()
			p.Write(b)
		case "WRIE":
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[pos:], d)
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %q", h[:4])
		}
	}
}
