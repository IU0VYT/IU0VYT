// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.57: radio simulata Yaesu FTM-300DR. Se entro 0,4 secondi non arriva niente
// invia la memoria (la copia parte dalla radio) e vuole la conferma di ogni
// pacchetto; altrimenti riceve, e controlla ordine e somma dei pacchetti.

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type ftm300Emu struct {
	mu     sync.Mutex
	img    []byte
	model  string
	f150   bool // FTM-150E: image() mette a 0x7F la somma del file, come fa la lettura
	writes int
}

func (f ftm300Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ftm300Size)
	if len(img) == ftm300Size {
		copy(mem, img)
		// il blocco 0x0400 non passa mai sul cavo (un file preso dalla microSD lo ha pieno)
		for i := 0x0400; i < 0x0480; i++ {
			mem[i] = 0
		}
	} else {
		copy(mem, ftm300o(m).model+"$")
		for i := 0; i < ftm300Slots; i++ {
			f.rec(m, i).SetRaw(mem, ftm300o(m).empty)
			f.flag(m, i).Fill(mem, 0xFF)
			f.name(m, i).Fill(mem, 0xFF)
		}
	}
	if ftm300o(m).f150 {
		mem[0x7F] = 0 // sul cavo la somma del file passa a zero
	}
	return &ftm300Emu{img: mem, model: ftm300o(m).model, f150: ftm300o(m).f150}
}

func (e *ftm300Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := append([]byte{}, e.img...)
	if e.f150 {
		out[0x7F] = ftm350Sum(out[:0x7F])
	}
	return out
}

func (e *ftm300Emu) serve(p Port) error {
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 400*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio
		for _, z := range ftm300Addrs() {
			fr := []byte{byte(z[0] >> 8), byte(z[0])}
			if z[1] >= 0 {
				e.mu.Lock()
				fr = append(fr, e.img[z[1]:z[1]+128]...)
				e.mu.Unlock()
			} else {
				fr = append(fr, make([]byte, 128)...)
			}
			p.Write(append(fr, ftm350Sum(fr)))
			if c, err := emuByte(p); err != nil {
				return nil
			} else if c != 0x06 {
				return fmt.Errorf("pacchetto 0x%04X non confermato (%02X)", z[0], c)
			}
		}
		return nil
	}
	// ricezione
	for k, z := range ftm300Addrs() {
		fr := first
		if k > 0 {
			fr = nil
		}
		rest, err := emuRead(p, 131-len(fr))
		if err != nil {
			return fmt.Errorf("copia interrotta al pacchetto %d", k)
		}
		fr = append(fr, rest...)
		if got := int(fr[0])<<8 | int(fr[1]); got != z[0] {
			return fmt.Errorf("pacchetto 0x%04X al posto di 0x%04X", got, z[0])
		}
		if ftm350Sum(fr[:130]) != fr[130] {
			return fmt.Errorf("somma errata nel pacchetto 0x%04X", z[0])
		}
		if k == 0 && string(fr[2:7]) != e.model {
			return fmt.Errorf("modello errato nel primo pacchetto")
		}
		if z[1] >= 0 {
			e.mu.Lock()
			copy(e.img[z[1]:], fr[2:130])
			e.writes++
			e.mu.Unlock()
		}
		p.Write([]byte{0x06})
	}
	return nil
}
