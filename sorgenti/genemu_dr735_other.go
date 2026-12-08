// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Radio simulata dell'Alinco DR-735T (4.55), scritta dalla descrizione del
// collegamento in testa a drv_dr735.go. Rimanda indietro ogni riga; accetta
// le scritture solo dopo «AL~DR735J».

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
)

type dr735Emu struct {
	mu     sync.Mutex
	img    []byte
	who    string
	writes int
	reset  bool
}

func (dr735Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, dr735Size)
	if len(img) == dr735Size {
		copy(mem, img)
	}
	return &dr735Emu{img: mem, who: "DR735TN"}
}

func (e *dr735Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *dr735Emu) serve(p Port) error {
	wr := false
	for {
		var l []byte
		for !bytes.HasSuffix(l, []byte("\r\n")) {
			c, err := emuByte(p)
			if err != nil {
				return nil
			}
			l = append(l, c)
		}
		p.Write(l)
		cmd := strings.TrimSuffix(string(l), "\r\n")
		switch {
		case cmd == "AL~WHO":
			p.Write([]byte(e.who + "\r\n"))
		case cmd == "AL~DR735J":
			wr = true
			p.Write([]byte("OK\r\n"))
		case cmd == "AL~RESET":
			e.mu.Lock()
			e.reset = true
			e.mu.Unlock()
			p.Write([]byte("OK\r\n"))
			return nil
		case strings.HasPrefix(cmd, "AL~EEPEL") && len(cmd) >= 13:
			var a int
			if _, err := fmt.Sscanf(cmd[8:12], "%04X", &a); err != nil || a%64 != 0 || a+64 > dr735Size {
				return fmt.Errorf("indirizzo non valido in %q", cmd[:13])
			}
			switch {
			case cmd[12:] == "R":
				e.mu.Lock()
				h := strings.ToUpper(hex.EncodeToString(e.img[a : a+64]))
				e.mu.Unlock()
				p.Write([]byte(h + "\r\n"))
			case cmd[12] == 'W':
				d, err := hex.DecodeString(cmd[13:])
				if err != nil || len(d) != 64 || !wr || cmd[13:] != strings.ToUpper(cmd[13:]) {
					return fmt.Errorf("scrittura non valida a 0x%04X", a)
				}
				e.mu.Lock()
				copy(e.img[a:], d)
				e.writes++
				e.mu.Unlock()
				p.Write([]byte("OK\r\n"))
			default:
				return fmt.Errorf("comando sconosciuto %q", cmd)
			}
		default:
			return fmt.Errorf("comando sconosciuto %q", cmd)
		}
	}
}
