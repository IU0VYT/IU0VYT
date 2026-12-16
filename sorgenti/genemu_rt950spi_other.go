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

import (
	"sync"
	"time"
)

type spiEmu struct {
	mu     sync.Mutex
	mem    []byte
	baud   uint32 // velocità chiesta con AA 70 (0 = mai chiesta)
	noFast bool   // la seconda conferma del cambio di velocità non arriva
	badAt  int    // blocco con la somma sbagliata (-1 = nessuno)
	reads  int
	deaf   bool   // radio con un altro firmware: non risponde a niente
	other  []byte // comandi diversi dalla lettura e dal cambio di velocità (non devono essercene)
	// 4.51: scrittura (ripristino della copia intera)
	writes  []int // indirizzi dei blocchi scritti, nell'ordine
	saved   int   // comandi «salva» ricevuti
	reboots int
	// 4.60: il firmware di servizio pubblico (deposito dell'autore, 25/10/2026) non
	// ha i comandi «salva» (48) e «riavvia» (50): li ignora, senza conferma
	noSave    bool
	lateSpoil int // questo blocco perde un bit dopo l'ultima scrittura (dati non rimasti nella radio); vedi spoilAt
	spoilAt   int // lateSpoil si guasta quando le scritture arrivano a questo numero
	// 4.61: il firmware vero torna a 38400 dopo 5 s di silenzio; il programma, che
	// parla ancora a 115200, da quel momento non riceve più niente (prove di Daniele
	// del 14/12: «la radio non risponde» al primo blocco riletto dopo l'attesa del «salva»)
	idleBack time.Duration // 0 = mai
	last     time.Time
	fell     bool        // è tornata alla velocità di partenza: sorda fino alla fine
	spoil    map[int]int // blocco → quante scritture arrivano rovinate nella memoria
	deadFrom int         // dalla scrittura numero N (1 = la prima) la radio non conferma più (0 = mai)
}

func (e *spiEmu) serve(p Port) error {
	// una porta appena aperta parla alla velocità di partenza: la radio sente di nuovo
	e.mu.Lock()
	e.fell, e.last = false, time.Time{}
	e.mu.Unlock()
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
		e.mu.Lock()
		if e.idleBack > 0 && e.baud != 0 && !e.last.IsZero() && time.Since(e.last) > e.idleBack {
			e.fell = true
		}
		e.last = time.Now()
		fell := e.fell
		e.mu.Unlock()
		if fell {
			continue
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
		case 0x20:
			b, err := emuRead(p, 4+4096+1)
			if err != nil {
				return nil
			}
			addr := int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24
			var sum byte
			for _, x := range b[:4+4096] {
				sum += x
			}
			e.mu.Lock()
			if sum != b[4+4096] || addr%4096 != 0 || addr+4096 > len(e.mem) {
				e.mu.Unlock()
				continue // somma o indirizzo sbagliati: nessuna conferma, niente scritto
			}
			e.writes = append(e.writes, addr)
			if e.deadFrom > 0 && len(e.writes) >= e.deadFrom {
				e.mu.Unlock()
				continue
			}
			copy(e.mem[addr:], b[4:4+4096])
			if e.spoil[addr/4096] > 0 {
				e.spoil[addr/4096]--
				e.mem[addr+7] ^= 0x10
			}
			if e.lateSpoil > 0 && len(e.writes) == e.spoilAt {
				e.mem[e.lateSpoil+3] ^= 1
			}
			e.mu.Unlock()
			p.Write([]byte{0xAA, 0x20})
		case 0x48:
			e.mu.Lock()
			e.saved++
			quiet := e.noSave
			e.mu.Unlock()
			if !quiet {
				p.Write([]byte{0xAA, 0x48})
			}
		case 0x50:
			e.mu.Lock()
			e.reboots++
			e.mu.Unlock()
		default:
			e.mu.Lock()
			e.other = append(e.other, c[0])
			e.mu.Unlock()
		}
	}
}

// spiEmuMem: memoria di una radio per le prove dell'interfaccia (l'ultimo MiB è
// vuoto, come nella copia di una radio nuova)
func spiEmuMem() []byte {
	mem := make([]byte, 4096*1024)
	x := uint32(950)
	for i := range mem {
		mem[i] = 0xFF
		if i < 3<<20 {
			x = x*1664525 + 1013904223
			mem[i] = byte(x >> 24)
		}
	}
	return mem
}
