// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Kenwood TM-D750 (4.55), scritta dalla descrizione del
// collegamento in testa a drv_tmd750.go. Accetta letture e scritture solo
// dopo «0M PROGRAM»; registra le scritture e come si è chiusa la sessione.
// failAt > 0: non conferma la scrittura numero failAt.

import (
	"bytes"
	"fmt"
	"sync"
)

type tmd750Emu struct {
	mu     sync.Mutex
	img    []byte
	id     string
	writes int
	failAt int
	end    byte // «E» o «F»
}

func (tmd750Fam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, tmd750Size)
	if len(img) == tmd750Size {
		copy(mem, img)
	}
	return &tmd750Emu{img: mem, id: "TM-D750"}
}

func (e *tmd750Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *tmd750Emu) serve(p Port) error {
	prog := false
	for !prog {
		var l []byte
		for len(l) == 0 || l[len(l)-1] != '\r' {
			c, err := emuByte(p)
			if err != nil {
				return nil
			}
			l = append(l, c)
		}
		switch string(l) {
		case "ID\r":
			p.Write([]byte("ID " + e.id + "\r"))
		case "TY\r":
			p.Write([]byte("TY K,2,1\r"))
		case "FV\r":
			p.Write([]byte("FV 1.03\r"))
		case "0M PROGRAM\r":
			p.Write([]byte("0M\r"))
			prog = true
		default:
			return fmt.Errorf("comando sconosciuto %q", l)
		}
	}
	for {
		c, err := emuByte(p)
		if err != nil {
			return fmt.Errorf("sessione chiusa senza uscire dalla programmazione")
		}
		switch c {
		case 'E', 'F':
			e.mu.Lock()
			e.end = c
			e.mu.Unlock()
			p.Write([]byte{0x06})
			return nil
		case 'R', 'W':
			h, err := emuRead(p, 4)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<16|int(h[1])<<8|int(h[2]), int(h[3])
			if n == 0 {
				n = 256
			}
			if a+n > tmd750Size {
				return fmt.Errorf("blocco fuori dalla memoria (0x%06X, %d byte)", a, n)
			}
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{'W', h[0], h[1], h[2], h[3]}, e.img[a:a+n]...)
				e.mu.Unlock()
				p.Write(d)
				if k, err := emuByte(p); err != nil || k != 0x06 {
					return fmt.Errorf("lettura a 0x%06X non confermata", a)
				}
				p.Write([]byte{0x06})
				continue
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			e.writes++
			fail := e.writes == e.failAt
			if !fail {
				copy(e.img[a:], d)
			}
			e.mu.Unlock()
			if !fail {
				p.Write([]byte{0x06})
			}
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
