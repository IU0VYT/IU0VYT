// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Yaesu FTM-350 (4.55), scritta dalla descrizione della
// copia in testa a drv_ftm350.go. La sessione comincia in ricezione: se entro
// 400 ms non arriva niente, è la radio a inviare la sua memoria (come quando
// si preme il tasto di invio). In ricezione controlla indirizzo, ordine e
// somma di ogni pacchetto.

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type ftm350Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	recv   bool // la prossima sessione è una ricezione dichiarata (vedi expectRecv)
}

func (ftm350Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ftm350Size)
	if len(img) == ftm350Size {
		copy(mem, img)
	} else {
		copy(mem, ftm350Model)
	}
	return &ftm350Emu{img: mem}
}

func (e *ftm350Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ftm350Emu) frames() []int {
	var out []int
	for _, z := range ftm350Ranges {
		for a := z[0]; a <= z[1]; a += 128 {
			out = append(out, a)
		}
	}
	return out
}

func (e *ftm350Emu) serve(p Port) error {
	first := make([]byte, 1)
	// 4.60: chi sa che la radio deve ricevere (expectRecv) le dà più tempo per il
	// primo byte; con la macchina carica CHIRP partiva dopo i 400 ms e la radio
	// simulata cominciava a inviare («pacchetto 0x0000 non confermato»)
	e.mu.Lock()
	wait := 400 * time.Millisecond
	if e.recv {
		wait, e.recv = 15*time.Second, false
	}
	e.mu.Unlock()
	if err := p.ReadFull(context.Background(), first, wait); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio
		for _, a := range e.frames() {
			e.mu.Lock()
			fr := append([]byte{byte(a >> 8), byte(a)}, e.img[a:a+128]...)
			e.mu.Unlock()
			p.Write(append(fr, ftm350Sum(fr)))
			if c, err := emuByte(p); err != nil {
				return nil
			} else if c != 0x06 {
				return fmt.Errorf("pacchetto 0x%04X non confermato (%02X)", a, c)
			}
		}
		return nil
	}
	// ricezione
	for k, a := range e.frames() {
		fr := first
		if k > 0 {
			fr = nil
		}
		rest, err := emuRead(p, 131-len(fr))
		if err != nil {
			if k == 0 || len(fr) == 0 {
				return fmt.Errorf("copia interrotta al pacchetto %d", k)
			}
			return err
		}
		fr = append(fr, rest...)
		if got := int(fr[0])<<8 | int(fr[1]); got != a {
			return fmt.Errorf("pacchetto 0x%04X al posto di 0x%04X", got, a)
		}
		if ftm350Sum(fr[:130]) != fr[130] {
			return fmt.Errorf("somma errata nel pacchetto 0x%04X", a)
		}
		e.mu.Lock()
		copy(e.img[a:], fr[2:130])
		e.writes++
		e.mu.Unlock()
		p.Write([]byte{0x06})
	}
	return nil
}

// expectRecv: la prossima sessione sarà una scrittura nella radio (la radio riceve)
func (e *ftm350Emu) expectRecv(on bool) {
	e.mu.Lock()
	e.recv = on
	e.mu.Unlock()
}
