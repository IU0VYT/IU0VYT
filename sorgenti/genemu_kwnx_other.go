//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radio simulata Kenwood NX-700 / NX-800: ingresso a 9600 baud con due bit di
// stop, passaggio a 19200 baud, sigla di 48 byte, chiave del collegamento (ogni
// byte che segue è in XOR con quella chiave, nei due versi), blocchi di 256 byte
// per numero e per indirizzo (drv_kwnx.go). I blocchi da 0x8300 a 0x8A00 si
// leggono soltanto: una scrittura lì è un errore.

import (
	"bytes"
	"fmt"
	"sync"
)

type kwnxEmu struct {
	mu  sync.Mutex
	img []byte
	id  string
}

func (kwnxFam) emu(m *genModel, img []byte) genEmu {
	mem := bytes.Repeat([]byte{0xFF}, kwnxSize)
	copy(mem, img)
	return &kwnxEmu{img: mem[:kwnxSize], id: kwnxo(m).id}
}

func (e *kwnxEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *kwnxEmu) serve(p Port) error {
	emuRequireLine(p, false, true)
	for {
		if err := emuWaitFor(p, "PROGRAM"); err != nil {
			return nil
		}
		if b := kwx180PeerBaud(p); b != 0 && b != 9600 {
			return fmt.Errorf("«PROGRAM» a %d baud", b)
		}
		p.Write([]byte{0x16})
		p.Write([]byte{0x06})
		if err := emuExpect(p, "\x02"); err != nil {
			return err
		}
		if b := kwx180PeerBaud(p); b != 0 && b != 19200 {
			return fmt.Errorf("dopo l'ingresso il PC è a %d baud", b)
		}
		id := bytes.Repeat([]byte{0xFF}, 48)
		copy(id, e.id)
		p.Write(id)
		kb, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		if kb[0] == 'E' {
			// il PC ha rinunciato dopo la sigla (modello sbagliato): si ricomincia
			continue
		}
		k2, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		if kb = append(kb, k2...); kb[1] != 0x06 {
			return fmt.Errorf("chiave del collegamento non seguita da 06: % X", kb)
		}
		key := kb[0] ^ 0xB2
		p.Write([]byte{0x06})
		x := func(b []byte) []byte {
			o := make([]byte, len(b))
			for i, v := range b {
				o[i] = v ^ key
			}
			return o
		}
		rd := func(n int) ([]byte, error) {
			b, err := emuRead(p, n)
			if err != nil {
				return nil, err
			}
			return x(b), nil
		}
		wr := func(b []byte) { p.Write(x(b)) }
		// conferma dopo ogni blocco letto: 06 → 06
		conf := func() (bool, error) {
			b, err := rd(1)
			if err != nil {
				return false, nil
			}
			if b[0] != 0x06 {
				return false, fmt.Errorf("attesa la conferma 06, arrivato %02X", b[0])
			}
			wr([]byte{0x06})
			return true, nil
		}
	session:
		for {
			c, err := rd(1)
			if err != nil {
				return nil
			}
			switch c[0] {
			case 'E':
				wr([]byte{0x06})
				break session
			case 'P':
				wr(make([]byte, 12))
				if ok, err := conf(); !ok {
					return err
				}
			case 'U':
				if b, err := rd(2); err != nil || string(b) != "RK" {
					return fmt.Errorf("comando sconosciuto U% X", b)
				}
				wr(make([]byte, 34))
				if ok, err := conf(); !ok {
					return err
				}
			case 'R', 'W', 'Z':
				h, err := rd(2)
				if err != nil {
					return nil
				}
				blk := int(h[0])<<8 | int(h[1])
				if blk >= kwnxBlocks {
					return fmt.Errorf("blocco non valido % X", h)
				}
				if c[0] == 'R' {
					e.mu.Lock()
					d := append([]byte{}, e.img[blk*256:blk*256+256]...)
					e.mu.Unlock()
					if bytes.Equal(d, bytes.Repeat([]byte{0xFF}, 256)) {
						wr([]byte{'Z', 0xFF})
					} else {
						wr(append(append([]byte{'W'}, d...), kwtkSum(d)))
					}
					if ok, err := conf(); !ok {
						return err
					}
					continue
				}
				var d []byte
				if c[0] == 'W' {
					b, err := rd(257)
					if err != nil {
						return nil
					}
					if kwtkSum(b[:256]) != b[256] {
						wr([]byte{0x15})
						continue
					}
					d = b[:256]
				} else {
					b, err := rd(1)
					if err != nil {
						return nil
					}
					d = bytes.Repeat(b, 256)
				}
				e.mu.Lock()
				copy(e.img[blk*256:], d)
				e.mu.Unlock()
				wr([]byte{0x06})
			case 'S', 'X':
				h, err := rd(3)
				if err != nil {
					return nil
				}
				a, k := int(h[0])<<8|int(h[1]), -1
				for i, v := range kwnxSAddr {
					if v == a {
						k = i
					}
				}
				if h[2] != 0x00 || k < 0 {
					return fmt.Errorf("indirizzo non valido % X", h)
				}
				off := kwnxSBase + k*256
				if c[0] == 'S' {
					e.mu.Lock()
					wr(append([]byte{'X'}, e.img[off:off+256]...))
					e.mu.Unlock()
					if ok, err := conf(); !ok {
						return err
					}
					continue
				}
				b, err := rd(256)
				if err != nil {
					return nil
				}
				if !kwnxWritable(a) {
					return fmt.Errorf("scrittura in un blocco di sola lettura (0x%04X)", a)
				}
				e.mu.Lock()
				copy(e.img[off:], b)
				e.mu.Unlock()
				wr([]byte{0x06})
			default:
				return fmt.Errorf("comando sconosciuto %02X", c[0])
			}
		}
	}
}
