//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"time"
)

// 4.81: Yaesu FT-7100M simulata, con il cavo che rimanda indietro tutto quello
// che il PC scrive. Se entro un secondo e mezzo non arriva nulla è la radio a
// inviare (come quando si preme [TONE]): il blocco con il nome, il blocco di 16
// byte e i 248 blocchi della memoria, ognuno dopo il 06 del PC, e alla fine
// aspetta un ultimo 06. Se arrivano dati li riceve nello stesso ordine e
// conferma ogni blocco con 06.
type ft71Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	noEcho bool // cavo che non rimanda indietro i byte
	noAck  int  // blocco dopo il quale la radio smette di confermare (0 = mai)
}

func (f ft71Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft71Size)
	copy(mem, img)
	return &ft71Emu{img: mem}
}

func (e *ft71Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// get: n byte dal PC, rimandati indietro lungo il cavo
func (e *ft71Emu) get(p Port, first []byte, n int) ([]byte, error) {
	buf := append([]byte{}, first...)
	if len(first) > 0 && !e.noEcho {
		p.Write(first)
	}
	for len(buf) < n {
		b, err := emuRead(p, 1)
		if err != nil {
			return nil, err
		}
		if !e.noEcho {
			p.Write(b)
		}
		buf = append(buf, b[0])
	}
	return buf, nil
}

func (e *ft71Emu) wantAck(p Port) error {
	b, err := e.get(p, nil, 1)
	if err != nil {
		return err
	}
	if b[0] != 0x06 {
		return fmt.Errorf("atteso 06, ricevuto %02X", b[0])
	}
	return nil
}

func (e *ft71Emu) serve(p Port) error {
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		img := e.image()
		parts := [][]byte{ft71ID, ft71Magic}
		for a := 0; a < ft71Size; a += ft71Block {
			parts = append(parts, img[a:a+ft71Block])
		}
		for _, b := range parts {
			p.Write(b)
			if err := e.wantAck(p); err != nil {
				return err
			}
		}
		return e.wantAck(p)
	}
	head, err := e.get(p, first, ft71Block)
	if err != nil {
		return err
	}
	if !bytes.Equal(head, ft71ID) {
		return fmt.Errorf("intestazione % X", head[:8])
	}
	p.Write([]byte{0x06})
	magic, err := e.get(p, nil, 16)
	if err != nil {
		return err
	}
	if !bytes.Equal(magic, ft71Magic) {
		return fmt.Errorf("blocco di 16 byte inatteso: % X", magic)
	}
	p.Write([]byte{0x06})
	buf := make([]byte, 0, ft71Size)
	for k := 1; len(buf) < ft71Size; k++ {
		b, err := e.get(p, nil, ft71Block)
		if err != nil {
			return err
		}
		buf = append(buf, b...)
		if e.noAck != 0 && k >= e.noAck {
			return nil
		}
		p.Write([]byte{0x06})
	}
	e.mu.Lock()
	copy(e.img, buf)
	e.writes++
	e.mu.Unlock()
	return nil
}
