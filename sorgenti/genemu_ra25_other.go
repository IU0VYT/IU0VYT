// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della famiglia Retevis RA25 / AnyTone AT-779UV (4.52), scritta
// dalla descrizione del collegamento in testa a drv_ra25.go. Conosce solo gli
// indirizzi delle zone lette; scrive solo in quelle della tabella di
// scrittura; controlla le somme.

import (
	"fmt"
	"sync"
)

type ra25Emu struct {
	mu    sync.Mutex
	img   []byte
	rd    map[int]int // indirizzo → posizione nella memoria salvata
	wr    map[int]int
	wrote int
}

// ra25Blank: memoria vuota del modello, versione di banda 0 (136-174 / 400-490)
func ra25Blank(m *genModel) []byte {
	img := make([]byte, ra25Size)
	copy(img[1:], ra25o(m).ident)
	copy(img[9:], "V200")
	for i := 0; i < 504; i++ { // toni dei canali: nessuno
		r := 0xD0 + 32*i
		img[r+14], img[r+15], img[r+16], img[r+17] = 0xFF, 0xFF, 0xFF, 0xFF
	}
	return img
}

func (ra25Fam) blankImg(m *genModel) []byte { return ra25Blank(m) }

func (ra25Fam) emu(m *genModel, img []byte) genEmu {
	mem := ra25Blank(m)
	if len(img) == ra25Size {
		copy(mem, img)
	}
	e := &ra25Emu{img: mem, rd: map[int]int{}, wr: map[int]int{}}
	at := 16
	for _, z := range ra25Read {
		for a := z[0]; a <= z[1]; a += z[2] {
			e.rd[a] = at
			at += ra25Len(z[1])
		}
	}
	for _, z := range ra25Write {
		for a, k := z[0], 0; a <= z[1]; a, k = a+z[2], k+1 {
			e.wr[a] = z[3] + k*ra25Len(z[1])
		}
	}
	return e
}

func (e *ra25Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ra25Emu) serve(p Port) error {
	if err := emuWaitFor(p, "PROGRAM"); err != nil {
		return nil
	}
	p.Write([]byte{0x06})
	for {
		h, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		switch h[0] {
		case 0x02:
			e.mu.Lock()
			p.Write(e.img[:16])
			e.mu.Unlock()
		case 'E':
			if err := emuExpect(p, "ND"); err != nil {
				return err
			}
			p.Write([]byte{0x06})
			return nil
		case 'R', 'W':
			ab, err := emuRead(p, 4)
			if err != nil {
				return nil
			}
			a := int(ab[0])<<24 | int(ab[1])<<16 | int(ab[2])<<8 | int(ab[3])
			n := ra25Len(a)
			if h[0] == 'R' {
				at, ok := e.rd[a]
				if !ok {
					return fmt.Errorf("lettura di un indirizzo sconosciuto (0x%X)", a)
				}
				e.mu.Lock()
				out := append([]byte{'W', ab[0], ab[1], ab[2], ab[3]}, e.img[at:at+n]...)
				e.mu.Unlock()
				p.Write(append(out, at778Sum(out)))
				continue
			}
			d, err := emuRead(p, n+1)
			if err != nil {
				return nil
			}
			at, ok := e.wr[a]
			if !ok {
				return fmt.Errorf("scrittura di un indirizzo non scrivibile (0x%X)", a)
			}
			if at778Sum(append(append([]byte{'W'}, ab...), d[:n]...)) != d[n] {
				return fmt.Errorf("somma di controllo errata (0x%X)", a)
			}
			e.mu.Lock()
			copy(e.img[at:], d[:n])
			e.wrote++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", h[0])
		}
	}
}
