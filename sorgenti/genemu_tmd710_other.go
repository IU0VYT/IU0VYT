//go:build !windows

// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
//
// Questo programma è software libero: puoi ridistribuirlo e/o modificarlo secondo
// i termini della GNU General Public License pubblicata dalla Free Software
// Foundation, versione 3 della licenza o (a tua scelta) qualsiasi versione
// successiva. È distribuito SENZA ALCUNA GARANZIA: vedi il file LICENSE.

package main

import (
	"bytes"
	"fmt"
	"sync"
)

// 4.70: Kenwood TM-D710 / TM-D710G simulate in modo clone. Comandi di testo
// («ID», «0M PROGRAM») finché la radio non è in programmazione; poi «R» e «W»
// con indirizzo di 2 byte (TM-D710, con conferma 06 dopo ogni lettura) o di
// 3 byte (TM-D710G), «Z» ed «E».
type tmd710Emu struct {
	mu  sync.Mutex
	g   bool
	id  string
	mem []byte // memoria della radio, per indirizzo
}

func (tmd710Fam) emu(m *genModel, img []byte) genEmu {
	o := tmd710o(m)
	e := &tmd710Emu{g: o.g, id: o.id}
	src := append([]byte{}, img...)
	if len(src) < o.size {
		src = append(src, bytes.Repeat([]byte{0xFF}, o.size-len(src))...)
	}
	if o.g {
		e.mem = bytes.Repeat([]byte{0xFF}, 0x20000)
		copy(e.mem, src[:0x7F00])
		e.mem[1], e.mem[2], e.mem[3] = 0x4B, 0x01, 0x32
		copy(e.mem[0x10000:], src[0x7F00:tmd710GSize])
		return e
	}
	e.mem = bytes.Repeat([]byte{0xFF}, 0x10000)
	copy(e.mem, src[:0x7F00])
	e.mem[0] = 0x03
	for k := 0x7F00; k < 0x8000; k++ {
		e.mem[k] = 0xFF
	}
	copy(e.mem[0x8000:], src[0x7F00:0x9B00])
	copy(e.mem[0xFEF0:], src[0x9B00:0x9BA0])
	return e
}

func (e *tmd710Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.g {
		out := append([]byte{}, e.mem[:0x7F00]...)
		out[1], out[2], out[3] = 0xFF, 0xFF, 0xFF
		return append(out, e.mem[0x10000:0x10000+0xFE00]...)
	}
	out := append([]byte{}, e.mem[:0x7F00]...)
	out[0] = out[1]
	out = append(out, e.mem[0x8000:0x9C00]...)
	return append(out, e.mem[0xFEF0:0xFF90]...)
}

func (e *tmd710Emu) serve(p Port) error {
	prog := false
	var line []byte
	hdr := 3
	if e.g {
		hdr = 4
	}
	for {
		b, err := emuByte(p)
		if err != nil {
			return nil
		}
		if !prog {
			if b != '\r' {
				line = append(line, b)
				continue
			}
			switch cmd := string(line); cmd {
			case "ID":
				p.Write([]byte("ID " + e.id + "\r"))
			case "0M PROGRAM":
				p.Write([]byte("0M\r"))
				prog = true
			default:
				p.Write([]byte("?\r"))
			}
			line = nil
			continue
		}
		switch b {
		case 'E':
			prog = false
		case 0x06:
			p.Write([]byte{0x06})
		case 'R', 'W', 'Z':
			h, err := emuRead(p, hdr)
			if err != nil {
				return err
			}
			addr, n := 0, int(h[hdr-1])
			for _, x := range h[:hdr-1] {
				addr = addr<<8 | int(x)
			}
			if b == 'Z' {
				d, err := emuRead(p, n)
				if err != nil {
					return err
				}
				e.mu.Lock()
				e.mem[0] = d[0]
				e.mu.Unlock()
				p.Write([]byte{0x06})
				continue
			}
			if n == 0 {
				n = 256
			}
			if addr+n > len(e.mem) {
				return fmt.Errorf("indirizzo 0x%06X fuori dalla memoria", addr)
			}
			if b == 'R' {
				e.mu.Lock()
				d := append([]byte{}, e.mem[addr:addr+n]...)
				e.mu.Unlock()
				p.Write(append(append([]byte{'W'}, h...), d...))
				continue
			}
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.mem[addr:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", b)
		}
	}
}
