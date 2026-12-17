//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// 4.64: Yaesu FT-8000R simulata. Se entro un secondo e mezzo non arriva nulla
// è la radio a inviare la sua memoria (come quando si preme il tasto), tutta di
// seguito e senza aspettare conferme; se arrivano dati li riceve: ogni byte
// torna indietro lungo il cavo, e dopo i 1860 byte la radio aspetta il 06.
type ft8kEmu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	prefix bool // prima della memoria manda i due byte 00 FC
	noEcho bool // cavo che non rimanda indietro i byte
}

func (f ft8kFam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft8kSize)
	copy(mem, img)
	mem[ft8kSize-1] = ft8kSum(mem) // la radio manda sempre la somma giusta
	return &ft8kEmu{img: mem}
}

func (e *ft8kEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft8kEmu) serve(p Port) error {
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		if e.prefix {
			p.Write([]byte{0x00, 0xFC})
		}
		p.Write(e.image())
		return nil
	}
	buf := make([]byte, 0, ft8kSize+1)
	b := first
	for {
		if !e.noEcho {
			p.Write(b)
		}
		buf = append(buf, b[0])
		if len(buf) == ft8kSize+1 {
			break
		}
		var err error
		if b, err = emuRead(p, 1); err != nil {
			return err
		}
	}
	if string(buf[:5]) != string(ft8kHead) {
		return fmt.Errorf("intestazione % X", buf[:5])
	}
	if buf[ft8kSize] != 0x06 {
		return fmt.Errorf("atteso 06 alla fine, ricevuto %02X", buf[ft8kSize])
	}
	if buf[ft8kSize-1] != ft8kSum(buf[:ft8kSize]) {
		return fmt.Errorf("somma di controllo errata")
	}
	e.mu.Lock()
	copy(e.img, buf[:ft8kSize])
	e.writes++
	e.mu.Unlock()
	return nil
}
