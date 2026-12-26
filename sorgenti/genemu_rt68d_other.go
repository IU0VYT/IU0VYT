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
	"encoding/binary"
	"fmt"
	"sync"
)

// 4.87: Retevis RT68D / RT668D simulata, scritta dalla scheda del protocollo
// (ANALISI_Retevis_RT68D_RT668D) e non dal driver. Controlla la forma di ogni
// pacchetto (5F 5F, lunghezze, mittente, destinatario, coda FF FF 55 AA),
// vuole il collegamento prima di tutto, risponde alla richiesta del modello
// solo se seguita da 0D 0A, rifiuta la scrittura dei blocchi di sola lettura
// e dei blocchi di lunghezza sbagliata.
type rt68dEmu struct {
	deaf   int    // tentativi di collegamento a cui non risponde
	mute   uint16 // blocco scritto a cui non risponde (0 = mai)
	bad    uint16 // blocco letto restituito con lo stato 01 (0 = mai)
	noEnd  bool   // non conferma la chiusura
	end18  bool   // conferma la chiusura con 18 byte (senza AA)
	echo   bool   // cavo che rimanda indietro ogni byte del PC, prima della risposta
	mu     sync.Mutex
	blocks map[uint16][]byte
	reads  []uint16 // blocchi letti, nell'ordine (tutte le sessioni)
	writes []uint16 // blocchi scritti, nell'ordine
	ended  int      // sessioni chiuse
}

func (f rt68dFam) emu(m *genModel, img []byte) genEmu {
	mem := f.blankImg(m)
	if len(img) == rt68dSize {
		copy(mem, img)
	}
	e := &rt68dEmu{blocks: map[uint16][]byte{}}
	a := 0
	for _, b := range []struct {
		id uint16
		n  int
	}{{1, 256}, {2, 2168}, {3, 32}, {4, 10304}, {5, 772}, {6, 2880}, {7, 1088}, {8, 18432}, {0xFFFF, 600}, {0x32, 32}, {0x0A, 34},
		{0x100, 24}, {0x101, 16512}} {
		e.blocks[b.id] = append([]byte{}, mem[a:a+b.n]...)
		a += b.n
	}
	return e
}

func (e *rt68dEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []byte
	for _, id := range []uint16{1, 2, 3, 4, 5, 6, 7, 8, 0xFFFF, 0x32, 0x0A, 0x100, 0x101} {
		out = append(out, e.blocks[id]...)
	}
	return out
}

func (e *rt68dEmu) take(p Port, n int) ([]byte, error) {
	b := make([]byte, 0, n)
	for len(b) < n {
		c, err := emuByte(p)
		if err != nil {
			return nil, err
		}
		b = append(b, c)
	}
	return b, nil
}

// reply: pacchetto della radio verso «to» (0x23 il PC, 0x32 il programma che chiede il modello)
func (e *rt68dEmu) reply(to byte, c0, c1 byte, body []byte) []byte {
	total := 14 + len(body) + 4
	out := []byte{0x5F, 0x5F, byte(total - 6), byte((total - 6) >> 8), 0x00, 0x26, 0x00, to, 0x02, 0x00, c0, c1, byte(len(body)), byte(len(body) >> 8)}
	out = append(out, body...)
	return append(out, 0xFF, 0xFF, 0x55, 0xAA)
}

func (e *rt68dEmu) serve(p Port) error {
	linked := false
	deaf := e.deaf
	for {
		head, err := e.take(p, 14)
		if err != nil {
			return nil
		}
		total := int(binary.LittleEndian.Uint16(head[2:])) + 6
		n := int(binary.LittleEndian.Uint16(head[12:]))
		if head[0] != 0x5F || head[1] != 0x5F || total != 14+n+4 || head[4] != 0 || head[6] != 0 || head[7] != 0x26 || head[8] != 2 || head[9] != 0 {
			return fmt.Errorf("pacchetto malformato % X", head)
		}
		rest, err := e.take(p, n+4)
		if err != nil {
			return nil
		}
		if !bytes.Equal(rest[n:], []byte{0xFF, 0xFF, 0x55, 0xAA}) {
			return fmt.Errorf("coda del pacchetto % X", rest[n:])
		}
		body := rest[:n]
		cmd := [2]byte{head[10], head[11]}
		if e.echo {
			p.Write(append(append([]byte{}, head...), rest...))
		}
		if head[5] == 0x32 {
			// richiesta del modello
			if cmd != [2]byte{0x00, 0x07} || n != 34 || !linked {
				return fmt.Errorf("richiesta del modello fuori posto")
			}
			tail, err := e.take(p, 2)
			if err != nil || tail[0] != 0x0D || tail[1] != 0x0A {
				return fmt.Errorf("richiesta del modello senza 0D 0A")
			}
			if e.echo {
				p.Write(tail)
			}
			b := make([]byte, 34)
			copy(b[2:], "RT68")
			copy(b[14:], "1.0.0.0")
			copy(b[30:], []byte{0x20, 0x25, 0x07, 0x19})
			p.Write(e.reply(0x32, 0x07, 0x00, b))
			continue
		}
		if head[5] != 0x23 {
			return fmt.Errorf("mittente sconosciuto %02X", head[5])
		}
		switch cmd {
		case [2]byte{0x40, 0x11}:
			if n != 18 {
				return fmt.Errorf("collegamento di %d byte", n)
			}
			if deaf > 0 {
				deaf--
				continue
			}
			linked = true
			p.Write(e.reply(0x23, 0x50, 0x11, make([]byte, 131)))
		case [2]byte{0x4D, 0x11}:
			if !linked || n != 2 {
				return fmt.Errorf("lettura fuori sequenza")
			}
			id := binary.LittleEndian.Uint16(body)
			e.mu.Lock()
			d, ok := e.blocks[id]
			e.reads = append(e.reads, id)
			e.mu.Unlock()
			if !ok {
				return fmt.Errorf("blocco %04X sconosciuto", id)
			}
			st := byte(0)
			if e.bad == id {
				st = 1
			}
			p.Write(e.reply(0x23, 0x55, 0x11, append([]byte{st}, d...)))
		case [2]byte{0x44, 0x11}:
			if !linked || n < 2 {
				return fmt.Errorf("scrittura fuori sequenza")
			}
			id := binary.LittleEndian.Uint16(body)
			e.mu.Lock()
			d, ok := e.blocks[id]
			e.mu.Unlock()
			if !ok || id == 0xFFFF || id == 0x32 || len(d) != n-2 {
				return fmt.Errorf("scrittura rifiutata: blocco %04X di %d byte", id, n-2)
			}
			if e.mute == id {
				continue
			}
			e.mu.Lock()
			e.blocks[id] = append([]byte{}, body[2:]...)
			e.writes = append(e.writes, id)
			e.mu.Unlock()
			p.Write([]byte{0x5F, 0x5F, 0x0D, 0x00, 0x00, 0x26, 0x00, 0x23, 0x02, 0x00, 0x54, 0x11, 0x01, 0x00, 0x00, 0xFF, 0xFF, 0x55, 0xAA})
		case [2]byte{0x41, 0x11}:
			if n != 4 {
				return fmt.Errorf("chiusura di %d byte", n)
			}
			linked = false
			e.mu.Lock()
			e.ended++
			e.mu.Unlock()
			if e.noEnd {
				continue
			}
			out := []byte{0x5F, 0x5F, 0x0D, 0x00, 0x00, 0x26, 0x00, 0x23, 0x02, 0x00, 0x51, 0x11, 0x01, 0x00, 0x00, 0xFF, 0xFF, 0x55, 0xAA}
			if e.end18 {
				out = out[:18]
			}
			p.Write(out)
		default:
			return fmt.Errorf("comando sconosciuto % X", cmd)
		}
	}
}
