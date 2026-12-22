//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radio simulata Bajeton BJ-8300 con il firmware TEMPRA (4.72), costruita dalla
// descrizione del collegamento in drv_tempra.go: parte di serie come la BJ-7800,
// più il comando esteso a 24 bit con le sue regole (blocchi da 64 byte in
// chiaro, scrittura accettata solo nei settori dei banchi e dei record, il primo
// blocco cancella il settore, versione a 0x3F0000).

import (
	"bytes"
	"fmt"
	"sync"
)

// varianti per le prove
var (
	tpEmuVer     = "V4.6T" // versione dichiarata ("" = TEMPRA vecchio, senza versione)
	tpEmuStock   = false   // radio con il firmware di serie
	tpEmuNoExtra = false   // versione che conferma ma non esegue la scrittura di XTR1
)

type tempraEmu struct {
	mu    sync.Mutex
	m     *genModel
	img   []byte         // 64 KB del collegamento di serie
	sect  map[int][]byte // settori da 4 KB della memoria dati
	ver   string
	stock bool
	noXtr bool
	wrote []int // indirizzi estesi scritti
}

func (tempraFam) emu(m *genModel, img []byte) genEmu {
	e := &tempraEmu{m: m, img: bytes.Repeat([]byte{0xFF}, 0x10000), sect: map[int][]byte{},
		ver: tpEmuVer, stock: tpEmuStock, noXtr: tpEmuNoExtra}
	copy(e.img, img[:min(len(img), tpStock)])
	if tpFull(img) {
		for k, a := range tpSectorAddrs() {
			copy(e.sector(a), img[tpBlobBase+k*tpSector:tpBlobBase+(k+1)*tpSector])
		}
		copy(e.sector(tpWatchAddr), img[tpWatchBase:tpWatchBase+tpBlock])
		copy(e.sector(tpVfcAddr), img[tpVfcBase:tpVfcBase+2*tpBlock])
		copy(e.sector(tpMorseAddr), img[tpMorseBase:tpMorseBase+tpBlock])
		copy(e.sector(tpAprsAddr), img[tpAprsBase:tpAprsBase+tpBlock])
		copy(e.sector(tpExtraAddr), img[tpExtraBase:tpExtraBase+tpBlock])
	}
	return e
}

func (e *tempraEmu) sector(addr int) []byte {
	a := addr &^ 0xFFF
	s := e.sect[a]
	if s == nil {
		s = bytes.Repeat([]byte{0xFF}, 0x1000)
		if a == tpVerAddr && e.ver != "" {
			copy(s, "TEMPRA "+e.ver)
			s[7+len(e.ver)] = 0
		}
		e.sect[a] = s
	}
	return s
}

func (e *tempraEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := append([]byte{}, e.img[:tpStock]...)
	if e.stock {
		return out
	}
	for _, a := range tpSectorAddrs() {
		out = append(out, e.sector(a)[:tpSector]...)
	}
	out = append(out, e.sector(tpWatchAddr)[:tpBlock]...)
	out = append(out, e.sector(tpVfcAddr)[:2*tpBlock]...)
	out = append(out, e.sector(tpMorseAddr)[:tpBlock]...)
	out = append(out, e.sector(tpAprsAddr)[:tpBlock]...)
	out = append(out, e.sector(tpExtraAddr)[:tpBlock]...)
	return out
}

func (e *tempraEmu) serve(p Port) error {
	o := rt900o(e.m)
	mg, err := emuRead(p, len(o.magic))
	if err != nil {
		return err
	}
	if !bytes.Equal(mg, o.magic) {
		return fmt.Errorf("identificazione inattesa %q", mg)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 'F' {
		return fmt.Errorf("comando F atteso (%v)", err)
	}
	p.Write(append(append([]byte{}, o.fp1[0]...), o.fp2[0]...))
	cs, err := emuRead(p, len(o.crypt))
	if err != nil {
		return err
	}
	// 4.73: come la radio vera accetta anche il pacchetto «SEND» con la chiave
	// scelta a caso dal programma della BJ-8300 di serie (btproto.go)
	if string(cs[:4]) != "SEND" {
		return fmt.Errorf("pacchetto di cifratura inatteso % X", cs)
	}
	idx := 2*int(cs[4]&0x0F) + 1
	if cs[4]&0x20 != 0 {
		idx++
	}
	p.Write([]byte{0x06})
	key := []byte(btSymbols[cs[4+idx]])
	for {
		c, err := emuByte(p)
		if err != nil || c == 'E' {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		if c != 'R' && c != 'W' {
			return fmt.Errorf("comando inatteso %q", c)
		}
		if h[2]&0x80 != 0 && !e.stock {
			addr := int(h[2]&0x7F)<<16 | int(h[0])<<8 | int(h[1])
			if addr%tpBlock != 0 {
				return fmt.Errorf("indirizzo esteso non allineato %06X", addr)
			}
			if c == 'R' {
				e.mu.Lock()
				d := append([]byte{}, e.sector(addr)[addr&0xFFF:addr&0xFFF+tpBlock]...)
				e.mu.Unlock()
				p.Write(append([]byte{'R', h[0], h[1], tpBlock}, d...))
				continue
			}
			d, err := emuRead(p, tpBlock)
			if err != nil {
				return err
			}
			e.mu.Lock()
			ok := addr >= tpHdrAddr && addr < 0x0D6000 || addr >= tpExtraAddr && addr < tpExtraAddr+0x1000 && !e.noXtr
			if ok {
				s := e.sector(addr)
				if addr&0xFFF == 0 {
					for i := range s {
						s[i] = 0xFF
					}
				}
				copy(s[addr&0xFFF:], d)
				e.wrote = append(e.wrote, addr)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
			continue
		}
		addr, n := int(h[0])<<8|int(h[1]), int(h[2])
		if c == 'R' {
			// il firmware di serie, davanti a un comando esteso, ripete il byte
			// ricevuto e manda quel numero di byte
			d := bytes.Repeat([]byte{0xFF}, n)
			e.mu.Lock()
			copy(d, e.img[addr:])
			e.mu.Unlock()
			if addr < 0xF000 {
				btCrypt(d, key)
			}
			p.Write(append([]byte{'R', h[0], h[1], h[2]}, d...))
			continue
		}
		d, err := emuRead(p, n&0x7F)
		if err != nil {
			return err
		}
		if n&0x80 != 0 {
			return fmt.Errorf("scrittura estesa su una radio con il firmware di serie (%04X)", addr)
		}
		if addr < 0xF000 {
			btCrypt(d, key)
		}
		e.mu.Lock()
		copy(e.img[addr:], d)
		e.mu.Unlock()
		p.Write([]byte{0x06})
	}
}
