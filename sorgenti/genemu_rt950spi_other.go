//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.49: RT-950 Pro con il firmware «Backup & Restore» simulata per le prove,
// scritta dalla scheda (documento «Serial Protocol» di nicsure) e non dal
// codice della copia: risponde alla lettura da 4096 byte solo dopo il byte 00 di
// chiusura, somma indirizzo e dati, conferma due volte il cambio di velocità.

import "sync"

type spiEmu struct {
	mu     sync.Mutex
	mem    []byte
	baud   uint32 // velocità chiesta con AA 70 (0 = mai chiesta)
	noFast bool   // la seconda conferma del cambio di velocità non arriva
	badAt  int    // blocco con la somma sbagliata (-1 = nessuno)
	reads  int
	deaf   bool   // radio con un altro firmware: non risponde a niente
	other  []byte // comandi diversi dalla lettura e dal cambio di velocità (non devono essercene)
}

func (e *spiEmu) serve(p Port) error {
	for {
		c, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		if c[0] != 0xAA || e.deaf {
			continue
		}
		if c, err = emuRead(p, 1); err != nil {
			return nil
		}
		switch c[0] {
		case 0x70:
			b, err := emuRead(p, 5) // velocità e byte 00 di chiusura
			if err != nil {
				return nil
			}
			e.mu.Lock()
			e.baud = uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
			again := !e.noFast
			e.mu.Unlock()
			p.Write([]byte{0xAA, 0x70})
			if again {
				p.Write([]byte{0xAA, 0x70})
			}
		case 0x10:
			a, err := emuRead(p, 5)
			if err != nil {
				return nil
			}
			if a[4] != 0 {
				continue // senza il byte 00 la lettura non parte
			}
			addr := int(a[0]) | int(a[1])<<8 | int(a[2])<<16 | int(a[3])<<24
			e.mu.Lock()
			if addr%4096 != 0 || addr+4096 > len(e.mem) {
				e.mu.Unlock()
				continue
			}
			out := append([]byte{0xAA, 0x10}, a[:4]...)
			out = append(out, e.mem[addr:addr+4096]...)
			var sum byte
			for _, b := range out[2:] {
				sum += b
			}
			if e.badAt == addr/4096 {
				sum++
			}
			e.reads++
			e.mu.Unlock()
			p.Write(append(out, sum))
		default:
			e.mu.Lock()
			e.other = append(e.other, c[0])
			e.mu.Unlock()
		}
	}
}
