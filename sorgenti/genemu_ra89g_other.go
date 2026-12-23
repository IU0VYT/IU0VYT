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
	"fmt"
	"sync"
)

// 4.81: Retevis RA89G / RA89R simulata, scritta dalla scheda del protocollo
// (ANALISI_Retevis_RA89G_RA89R.md) e non dal driver: toglie il codice per conto
// suo, controlla le somme, la sigla, l'ordine dei comandi e i confini dei blocchi.
type ra89gEmu struct {
	pw     []byte // password di programmazione impostata (4 byte; nil = nessuna)
	stun   string // «4B» o «S3»: radio bloccata a distanza
	badSum int    // numero del blocco letto mandato con la somma sbagliata (0 = mai)
	mu     sync.Mutex
	img    []byte
	read   int
	wrote  int
	ended  bool
}

func (f ra89gFam) emu(m *genModel, img []byte) genEmu {
	mem := f.blankImg(m)
	if len(img) == ra89gSize {
		copy(mem, img)
	}
	return &ra89gEmu{img: mem}
}

func (e *ra89gEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// pack: risposta della radio; ogni byte dei dati e la somma con 0x80 in più
func (e *ra89gEmu) pack(cmd byte, data []byte, spoil bool) []byte {
	out := []byte{0xFE, 0xFE, 0xEF, 0xEE, cmd}
	sum := 0
	for _, b := range data {
		sum += int(b)
	}
	if spoil {
		sum++
	}
	for _, b := range append(append([]byte{}, data...), byte(sum)) {
		v := (int(b) + 128) % 256
		if v >= 250 {
			out = append(out, 0xFF, byte(v-240))
		} else {
			out = append(out, byte(v))
		}
	}
	return append(out, 0xFD)
}

// unpack: comando del PC; errore se il codice o la somma non tornano
func (e *ra89gEmu) unpack(fr []byte) (byte, []byte, error) {
	if len(fr) < 7 || !bytes.HasPrefix(fr, []byte{0xFE, 0xFE, 0xEE, 0xEF}) {
		return 0, nil, fmt.Errorf("comando sconosciuto % X", fr[:min(len(fr), 12)])
	}
	var data []byte
	body := fr[5 : len(fr)-1]
	for k := 0; k < len(body); k++ {
		v := int(body[k])
		switch {
		case v == 255:
			k++
			if k == len(body) || body[k] < 10 || body[k] > 15 {
				return 0, nil, fmt.Errorf("coppia FF malformata")
			}
			v = 240 + int(body[k])
		case v >= 250:
			return 0, nil, fmt.Errorf("byte %02X in chiaro nei dati", v)
		}
		data = append(data, byte((v+128)%256))
	}
	sum := 0
	for _, b := range data[:len(data)-1] {
		sum += int(b)
	}
	if byte(sum) != data[len(data)-1] {
		return 0, nil, fmt.Errorf("somma errata nel comando %02X", fr[4])
	}
	return fr[4], data[:len(data)-1], nil
}

func (e *ra89gEmu) frame(p Port) ([]byte, error) {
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
		if len(b) > 2*ra89gBlock+64 {
			return nil, fmt.Errorf("comando troppo lungo")
		}
	}
}

func (e *ra89gEmu) serve(p Port) error {
	mode, unlocked := byte(0), false
	e.mu.Lock()
	e.read, e.wrote, e.ended = 0, 0, false
	e.mu.Unlock()
	ack := e.pack(0xE6, []byte{0}, false)
	for {
		fr, err := e.frame(p)
		if err != nil {
			return nil
		}
		cmd, body, err := e.unpack(fr)
		if err != nil {
			return err
		}
		blk := func() (a, n int, err error) {
			if len(body) < 6 {
				return 0, 0, fmt.Errorf("blocco senza indirizzo")
			}
			a = int(body[0])<<24 | int(body[1])<<16 | int(body[2])<<8 | int(body[3])
			n = int(body[4])<<8 | int(body[5])
			if a%ra89gBlock != 0 || a+n > ra89gSize || (n != ra89gBlock && a+n != ra89gSize) {
				return 0, 0, fmt.Errorf("blocco fuori posto (0x%04X, %d)", a, n)
			}
			return a, n, nil
		}
		switch {
		case cmd == 0xE0:
			if string(body) != "RA89" {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
			id := make([]byte, 30)
			copy(id, "RA89")
			copy(id[24:], "434E")
			if e.pw != nil {
				id[25] = '5'
			}
			if e.stun != "" {
				copy(id[26:], e.stun)
			}
			p.Write(e.pack(0xE1, id, false))
			mode = 1
		case cmd == 0xE7 && mode == 1 && e.pw != nil:
			if !bytes.Equal(body, e.pw) {
				p.Write(e.pack(0xE6, []byte{1}, false)) // password sbagliata
				return nil
			}
			unlocked = true
			p.Write(ack)
		case (cmd == 0xE2 || cmd == 0xE3) && mode == 1:
			if e.pw != nil && !unlocked {
				return fmt.Errorf("ingresso senza la password")
			}
			if e.stun != "" {
				return fmt.Errorf("ingresso con la radio bloccata")
			}
			if !bytes.Equal(body, []byte{0, 0, 0, 0, 0, 0, 0x2F, 0x80}) {
				return fmt.Errorf("limiti sbagliati % X", body)
			}
			mode = cmd
			p.Write(ack)
		case cmd == 0xE5:
			if string(body) != "RA89" {
				return fmt.Errorf("sigla sbagliata % X", body)
			}
			e.mu.Lock()
			e.ended = true
			e.mu.Unlock()
			if mode == 0xE2 || mode == 0xE3 {
				p.Write(ack)
			}
			return nil
		case cmd == 0xEB && mode == 0xE2:
			a, n, err := blk()
			if err != nil || len(body) != 6 {
				return fmt.Errorf("richiesta di lettura malformata: %v", err)
			}
			e.mu.Lock()
			out := append(append([]byte{}, body...), e.img[a:a+n]...)
			e.read++
			spoil := e.read == e.badSum
			e.mu.Unlock()
			p.Write(e.pack(0xE4, out, spoil))
		case cmd == 0xE4 && mode == 0xE3:
			a, n, err := blk()
			if err != nil || len(body) != 6+n {
				return fmt.Errorf("scrittura malformata: %v", err)
			}
			e.mu.Lock()
			copy(e.img[a:], body[6:])
			e.wrote++
			e.mu.Unlock()
			p.Write(ack)
		default:
			return fmt.Errorf("comando %02X fuori sequenza", cmd)
		}
	}
}
