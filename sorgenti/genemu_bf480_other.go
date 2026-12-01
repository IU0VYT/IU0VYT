//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radio simulata Retevis B3S / B63S (4.48), costruita dalla scheda del protocollo
// (ANALISI_Retevis_BF480.md) e non dal driver: saluto delle UV-5R, 02 → 8 byte,
// 06 → 06; «S» indirizzo 40 → intestazione di 4 byte + 64 byte, solo per i blocchi che
// il programma del costruttore chiede (per gli altri tace: non si sa che cosa farebbe
// la radio vera); ogni 06 riceve 06; «X» indirizzo lunghezza + dati → 06. Un «X» di un
// solo byte FF su un canale lo segna vuoto (primo byte a FF); su 0x1800 chiude. Le
// scritture accettate sono quelle che fa il programma: i 16 canali e le righe di
// 16 byte da 0x0E00 a 0x0E8F; ogni altra è un errore.

import (
	"bytes"
	"fmt"
	"sync"
)

type bf480Emu struct {
	mu     sync.Mutex
	mem    []byte // memoria della radio (0x1800 byte)
	ident  []byte
	log    []string
	closed bool
	h777d  bool // 4.49: blocchi letti e righe scritte della H777D (scheda ANALISI_Retevis_H777D.md)
}

// newH777DEmu: come la B3S, con i 40 blocchi che legge il programma della H777D e
// le righe che scrive (canali, 0x0800, 0x0A00-0x0CFF, 0x0E00-0x0E8F,
// 0x0F00-0x0F6F, nomi da 0x1000 a 0x1100)
func newH777DEmu(m *genModel, img []byte) *bf480Emu {
	e := newBF480Emu(m, img)
	e.h777d = true
	return e
}

func newBF480Emu(m *genModel, img []byte) *bf480Emu {
	e := &bf480Emu{mem: bytes.Repeat([]byte{0xFF}, 0x1800), ident: []byte{0xAA, 0x30, 0x76, 0x04, 0x00, 0x05, 0x20, 0xDD}}
	if len(img) >= 8 {
		if !bytes.Equal(img[:8], bytes.Repeat([]byte{0xFF}, 8)) {
			e.ident = append([]byte{}, img[:8]...)
		}
		copy(e.mem, img[8:])
	}
	return e
}

func (bf480Fam) emu(m *genModel, img []byte) genEmu { return newBF480Emu(m, img) }
func (h777dFam) emu(m *genModel, img []byte) genEmu { return newH777DEmu(m, img) }

// image: nel formato dell'immagine del driver (identificazione, memoria, FF fino in fondo)
func (e *bf480Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := bytes.Repeat([]byte{0xFF}, genMinSize(genByID["rt-b3s"]))
	copy(out, e.ident)
	copy(out[8:], e.mem)
	return out
}

func (e *bf480Emu) serve(p Port) error {
	magic, err := emuRead(p, 7)
	if err != nil || !bytes.Equal(magic, []byte{0x50, 0xBB, 0xFF, 0x20, 0x12, 0x07, 0x25}) {
		return fmt.Errorf("saluto atteso (% X)", magic)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write(e.ident)
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	allowed := map[int]bool{0x0000: true, 0x0040: true, 0x0080: true, 0x00C0: true, 0x0100: true, 0x0140: true, 0x0E00: true, 0x17C0: true}
	if e.h777d {
		allowed = map[int]bool{}
		for a := 0; a < 0x1100; a += 64 {
			if a < 0x0100 || a >= 0x0800 {
				allowed[a] = true
			}
		}
	}
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 0x06:
			p.Write([]byte{0x06})
		case 'S':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a := int(h[0])<<8 | int(h[1])
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("S%04X", a))
			if h[2] != 0x40 || !allowed[a] {
				e.mu.Unlock()
				continue // richiesta che il programma non fa: la radio simulata tace
			}
			d := append([]byte{'X', h[0], h[1], 0x40}, e.mem[a:a+64]...)
			e.mu.Unlock()
			p.Write(d)
		case 'X':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("X%04X/%d", a, n))
			switch {
			case a == 0x1800 && n == 1:
				e.closed = true
			case a%16 == 0 && a < 16*bf480Slots && (n == 16 || (n == 1 && d[0] == 0xFF)):
				copy(e.mem[a:], d)
			case a%16 == 0 && a >= 0x0E00 && a <= 0x0E80 && n == 16:
				copy(e.mem[a:], d)
			case e.h777d && a%16 == 0 && n == 16 && (a == 0x0800 || (a >= 0x0A00 && a < 0x0D00) || (a >= 0x0F00 && a < 0x0F70)):
				copy(e.mem[a:], d)
			case e.h777d && a%16 == 0 && a >= 0x1000 && a <= 0x1100 && (n == 16 || (n == 1 && d[0] == 0xFF)):
				copy(e.mem[a:], d)
			default:
				e.mu.Unlock()
				return fmt.Errorf("scrittura non prevista a %04X (%d byte)", a, n)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}
