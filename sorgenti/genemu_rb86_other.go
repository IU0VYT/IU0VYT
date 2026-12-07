// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata della Retevis RB86 (4.52), scritta dalla scheda
// ANALISI_Retevis_RB86.md: comandi della TH-UV88 con indirizzo, lunghezza, dati
// e somma in testo esadecimale maiuscolo. Controlla la sigla, le somme, le
// lunghezze, rifiuta le cifre minuscole, le scritture nell'area dei limiti di
// frequenza e i comandi fuori sequenza.

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sync"
)

type rb86Emu struct {
	pw    string // password di programmazione impostata (8 caratteri; "" = nessuna)
	mu    sync.Mutex
	img   []byte
	read  int
	wrote int
	ended bool
}

func (f rb86Fam) emu(m *genModel, img []byte) genEmu {
	mem := f.blankImg(m)
	if len(img) == thuv88MemSize {
		copy(mem, img)
	}
	return &rb86Emu{img: mem}
}

func (e *rb86Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// frame: un comando fino a FD (i dati sono testo: FD non può comparire prima)
func (e *rb86Emu) frame(p Port) ([]byte, error) {
	var b []byte
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil, err
		}
		b = append(b, c)
		if c == 0xFD {
			return b, nil
		}
		if len(b) > 100 {
			return nil, fmt.Errorf("comando troppo lungo")
		}
	}
}

func (e *rb86Emu) serve(p Port) error {
	mode, unlocked := byte(0), false
	e.mu.Lock()
	e.read, e.wrote, e.ended = 0, 0, false
	e.mu.Unlock()
	for {
		b, err := e.frame(p)
		if err != nil {
			return nil
		}
		if len(b) < 6 || !bytes.HasPrefix(b, []byte{0xFE, 0xFE, 0xEE, 0xEF}) {
			return fmt.Errorf("comando sconosciuto % X", b)
		}
		cmd, body := b[4], b[5:len(b)-1]
		switch cmd {
		case 0xE0, 0xE2, 0xE3, 0xE5:
			if !bytes.Equal(body, rb86Tag) {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
		}
		switch {
		case cmd == 0xE0:
			id := make([]byte, 36)
			copy(id, []byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE1})
			copy(id[5:], rb86Tag)
			id[29], id[30] = '4', '3'
			if e.pw != "" {
				id[30] = '5'
			}
			id[35] = 0xFD
			p.Write(id)
			mode = 1
		case cmd == 0xE7 && mode == 1 && e.pw != "":
			if string(body) != e.pw {
				p.Write([]byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0x01, 0xFD}) // password sbagliata
				return nil
			}
			unlocked = true
			p.Write(thuv88Ack)
		case (cmd == 0xE2 || cmd == 0xE3) && mode == 1:
			if e.pw != "" && !unlocked {
				return fmt.Errorf("ingresso senza la password")
			}
			mode = cmd
			p.Write(thuv88Ack)
		case cmd == 0xE5:
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			if mode == 0xE2 || mode == 0xE3 {
				p.Write(thuv88Ack)
			}
			return nil
		case cmd == 0xEB && mode == 0xE2:
			if len(body) != 6 || !bytes.Equal(body, bytes.ToUpper(body)) {
				return fmt.Errorf("richiesta di lettura malformata %q", body)
			}
			h := make([]byte, 3)
			if _, err := hex.Decode(h, body); err != nil {
				return fmt.Errorf("richiesta di lettura malformata %q", body)
			}
			a, n := int(h[0])<<8|int(h[1]), int(h[2])
			if n != thuv88Block || a%thuv88Block != 0 || a+n > thuv88MemSize {
				return fmt.Errorf("lettura fuori posto (0x%04X, %d)", a, n)
			}
			e.mu.Lock()
			out := append(h, e.img[a:a+n]...)
			e.read++
			e.mu.Unlock()
			out = append(out, thuv88Sum(out))
			p.Write(append(append([]byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE4}, rb86Hex(out)...), 0xFD))
		case cmd == 0xE4 && mode == 0xE3:
			if len(body) != 2*(3+thuv88Block+1) || !bytes.Equal(body, bytes.ToUpper(body)) {
				return fmt.Errorf("scrittura malformata (%d caratteri)", len(body))
			}
			raw := make([]byte, 3+thuv88Block+1)
			if _, err := hex.Decode(raw, body); err != nil {
				return fmt.Errorf("scrittura malformata")
			}
			a, n := int(raw[0])<<8|int(raw[1]), int(raw[2])
			if n != thuv88Block || a%thuv88Block != 0 || a+n > thuv88MemSize {
				return fmt.Errorf("scrittura fuori posto (0x%04X, %d)", a, n)
			}
			if thuv88Sum(raw[:3+n]) != raw[3+n] {
				return fmt.Errorf("somma errata nella scrittura a 0x%04X", a)
			}
			if a >= 0x1680 && a < 0x1940 {
				return fmt.Errorf("scrittura nell'area riservata (0x%04X)", a)
			}
			e.mu.Lock()
			copy(e.img[a:], raw[3:3+n])
			e.wrote++
			e.mu.Unlock()
			p.Write(thuv88Ack)
		default:
			return fmt.Errorf("comando %02X fuori sequenza", cmd)
		}
	}
}
