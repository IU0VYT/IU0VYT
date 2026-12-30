// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: radio simulata per la Retevis RA619, costruita dalla scheda dei fatti (non
// dal driver): saluto «PROT82» confermato con 06, «M» 02 → 8 byte, letture e
// scritture solo da 16 byte, «E» per finire. La memoria è di 256 righe; dei canali
// il driver vede solo le prime 16. Valori inventati: identificazione, opzioni dei
// canali (byte 12-15), parola d'ordine.

import (
	"bytes"
	"fmt"
	"sync"
)

type ra619Emu struct {
	mu    sync.Mutex
	mem   []byte // 0x1000 byte, come nella radio
	id    []byte
	echo  bool // il cavo restituisce i byte ricevuti
	nak   bool // la radio rifiuta le scritture
	ack   byte // risposta al saluto
	mute  bool // la radio non risponde al saluto
	wrote []int
	reads []int
}

func newRa619Emu(img []byte) *ra619Emu {
	e := &ra619Emu{mem: bytes.Repeat([]byte{0xFF}, 0x1000), id: []byte("P61900\x00\xFF"), ack: 0x06}
	for i := 0; i < ra619Slots; i++ {
		r := e.mem[16*i : 16*i+16]
		ra619FreqEnc(r[0:4], t18PMR[i])
		ra619FreqEnc(r[4:8], t18PMR[i])
		copy(r[12:], []byte{0xE8, 0x11 + byte(i), 0x5A, 0xFF})
	}
	copy(e.mem[ra619PwdRow:], "000000")
	if len(img) >= ra619Size && img[ra619MarkAt] == 1 {
		copy(e.id, img[:ra619IDLen])
		copy(e.mem, img[ra619ChanAt:ra619Size])
	}
	return e
}

func (ra619Fam) emu(m *genModel, img []byte) genEmu { return newRa619Emu(img) }

func (e *ra619Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := make([]byte, ra619Size)
	copy(img, e.id)
	img[ra619MarkAt] = 1
	copy(img[ra619ChanAt:], e.mem[:16*ra619Slots])
	return img
}

func (e *ra619Emu) get(p Port, n int) ([]byte, error) {
	b, err := emuRead(p, n)
	if err == nil && e.echo {
		p.Write(b)
	}
	return b, err
}

func (e *ra619Emu) serve(p Port) error {
	h, err := e.get(p, 6)
	if err != nil {
		return err
	}
	if string(h) != "PROT82" {
		return fmt.Errorf("saluto non valido % X", h)
	}
	if e.mute {
		return nil
	}
	p.Write([]byte{e.ack})
	for {
		cb, err := e.get(p, 1)
		if err != nil || cb[0] == 'E' {
			return nil
		}
		switch c := cb[0]; c {
		case 'M':
			q, err := e.get(p, 1)
			if err != nil {
				return err
			}
			if q[0] != 0x02 {
				return fmt.Errorf("richiesta di identificazione non valida %02X", q[0])
			}
			p.Write(e.id)
		case 'R', 'W':
			q, err := e.get(p, 3)
			if err != nil {
				return err
			}
			a, n := int(q[0])<<8|int(q[1]), int(q[2])
			if n != 16 || a%16 != 0 || a >= len(e.mem) {
				return fmt.Errorf("comando non valido %c %04X %02X", c, a, n)
			}
			if c == 'R' {
				e.mu.Lock()
				e.reads = append(e.reads, a)
				d := append([]byte{'W', q[0], q[1], q[2]}, e.mem[a:a+16]...)
				e.mu.Unlock()
				p.Write(d)
				continue
			}
			d, err := e.get(p, 16)
			if err != nil {
				return err
			}
			if e.nak {
				p.Write([]byte{0x15})
				continue
			}
			e.mu.Lock()
			copy(e.mem[a:], d)
			e.wrote = append(e.wrote, a)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando non valido %02X", c)
		}
	}
}
