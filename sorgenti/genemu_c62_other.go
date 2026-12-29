// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.98: radio simulata per Retevis C62, C22 e B64, costruita dalla scheda dei fatti.
// Rifiuta le tabelle che non esistono, le scritture di sistema e taratura, i blocchi
// di lunghezza sbagliata e una verifica che non segue la scrittura dello stesso blocco.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"time"
)

type c62Emu struct {
	mu    sync.Mutex
	f     c62Fam
	img   []byte
	wrote map[[2]byte]int // blocchi scritti: lunghezza
	done  bool            // chiusura ricevuta
}

func (f c62Fam) emu(m *genModel, img []byte) genEmu {
	e := &c62Emu{f: f, img: make([]byte, f.size()), wrote: map[[2]byte]int{}}
	for i, v := range []uint32{f.code, 1, uint32(f.cal), 1, uint32(f.n), 8, 8} {
		binary.LittleEndian.PutUint32(e.img[i*4:], v)
	}
	for i := 0; i < f.n; i++ {
		_ = c2Set(m, e.img, f.rec(i), nil, false)
	}
	if len(img) == len(e.img) {
		// una memoria mai letta da una radio (scheda nuova) ha la prima risposta a zero:
		// la radio simulata, come una vera, tiene la sua
		if bytes.Equal(img[:28], make([]byte, 28)) {
			copy(e.img[28:], img[28:])
		} else {
			copy(e.img, img)
		}
	}
	return e
}

func (e *c62Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// area: posizione, lunghezza letta e lunghezza scrivibile (0 = mai) di un blocco
func (e *c62Emu) area(tbl, idx byte) (off, n, wn int, ok bool) {
	f, i := e.f, int(idx)
	switch tbl {
	case 0x03:
		return 0x1C, 836, 836, i == 0
	case 0x04:
		return 0x360 + i*56, 56, 56, i < f.n
	case 0x05:
		return f.extraOff() + i*32, 32, 32, i < 8
	case 0x07:
		return f.finalOff(), 480, 448, i == 0
	case 0x01:
		return f.sysOff(), 1100, 0, i == 0
	case 0x02:
		return f.calOff() + i*36, 36, 0, i < f.cal
	}
	return 0, 0, 0, false
}

func (e *c62Emu) serve(p Port) error {
	ctx := context.Background()
	var last [2]byte
	pending := false
	for {
		in, err := c2ReadFrame(ctx, p, 30*time.Second)
		if err != nil || in == nil {
			return err
		}
		pl, err := c2Unframe(in)
		if err != nil || len(pl) < 4 || pl[0] != 0x01 {
			return fmt.Errorf("trama non valida")
		}
		cmd, tbl, idx := pl[1], pl[2], pl[3]
		resp := []byte{0x01, cmd, tbl, idx}
		switch cmd {
		case 0x01:
			resp = append(resp, e.image()[:28]...)
		case 0x02:
			off, n, _, ok := e.area(tbl, idx)
			if !ok {
				return fmt.Errorf("tabella %02X/%d sconosciuta", tbl, idx)
			}
			resp = append(resp, e.image()[off:off+n]...)
		case 0x03:
			off, _, wn, ok := e.area(tbl, idx)
			d := pl[4:]
			if !ok || wn == 0 || len(d) != wn {
				return fmt.Errorf("scrittura non valida nella tabella %02X/%d (%d byte)", tbl, idx, len(d))
			}
			e.mu.Lock()
			copy(e.img[off:], d)
			e.wrote[[2]byte{tbl, idx}] = len(d)
			e.mu.Unlock()
			last, pending = [2]byte{tbl, idx}, true
		case 0x04:
			if !pending || last != [2]byte{tbl, idx} {
				return fmt.Errorf("verifica senza scrittura della tabella %02X/%d", tbl, idx)
			}
			pending = false
		case 0x05:
			if pending {
				return fmt.Errorf("chiusura con una scrittura non verificata")
			}
			e.mu.Lock()
			e.done = true
			e.mu.Unlock()
			p.Write(c2Frame(resp))
			return nil
		default:
			return fmt.Errorf("comando sconosciuto %02X", cmd)
		}
		p.Write(c2Frame(resp))
	}
}
