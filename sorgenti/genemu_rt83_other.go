//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"fmt"
	"sync"
)

// 4.88: Retevis RT83 simulata, scritta dalla scheda del protocollo
// (ANALISI_Retevis_RT83) e non dal driver: la somma di controllo qui è
// calcolata byte per byte in un altro modo. Controlla testa, coda, lunghezza e
// somma di ogni pacchetto; vuole l'identificativo, poi l'ingresso; in lettura
// vuole «primo blocco» e poi «blocco successivo»; in scrittura vuole
// l'ingresso «01», blocchi interi nell'ordine con il numero giusto e non
// accetta niente oltre la fine della memoria.
type rt83Emu struct {
	id      string // identificativo dichiarato (vuoto = TYT368)
	echo    bool   // cavo che rimanda indietro ogni pacchetto del PC
	deaf    int    // richieste dell'identificativo a cui non risponde
	garble  int    // blocco letto che la prima volta arriva con la somma sbagliata (-1 = mai)
	again   int    // blocco scritto a cui la prima volta risponde «ripeti» (-1 = mai)
	refuse  int    // blocco scritto rifiutato con F0 (-1 = mai)
	stall   int    // blocco letto a cui non risponde mai (-1 = mai)
	mu      sync.Mutex
	mem     []byte
	clock   []byte // ultimo orologio ricevuto
	reads   int    // blocchi consegnati (tutte le sessioni)
	writes  int    // blocchi scritti
	repeats int    // richieste «ripeti» ricevute
	modes   []byte // ingressi ricevuti
}

func (f rt83Fam) emu(m *genModel, img []byte) genEmu {
	e := &rt83Emu{mem: make([]byte, rt83Size), garble: -1, again: -1, refuse: -1, stall: -1}
	if len(img) == rt83Size {
		copy(e.mem, img)
	}
	return e
}

func (e *rt83Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.mem...)
}

// sum: somma a 16 bit con il riporto rimesso in coda a ogni passo, poi complemento
func (e *rt83Emu) sum(p []byte) (hi, lo byte) {
	acc := 0
	for i, b := range p {
		v := int(b)
		if i == 4 || i == 5 {
			v = 0
		}
		if i%2 == 0 {
			v <<= 8
		}
		acc += v
		if acc > 0xFFFF {
			acc = acc - 0x10000 + 1
		}
	}
	acc = 0xFFFF - acc
	return byte(acc >> 8), byte(acc)
}

func (e *rt83Emu) pkt(cmd, op, rr byte, data []byte) []byte {
	p := []byte{0x68, cmd, op, rr, 0, 0, byte(len(data) % 256), byte(len(data) / 256)}
	p = append(p, data...)
	p = append(p, 0x10)
	p[4], p[5] = e.sum(p)
	return p
}

func (e *rt83Emu) serve(p Port) error {
	const blocks = (rt83Size + 63) / 64
	state := 0 // 0 niente, 1 identificata, 2 dentro in lettura, 3 dentro in scrittura
	next := 0  // prossimo blocco
	deaf := e.deaf
	garbled, againDone := false, false
	for {
		head, err := emuRead(p, 8)
		if err != nil {
			return nil
		}
		n := int(head[6]) + int(head[7])*256
		if head[0] != 0x68 || head[1] != 0x0F || n > 65 {
			return fmt.Errorf("pacchetto malformato % X", head)
		}
		rest, err := emuRead(p, n+1)
		if err != nil {
			return nil
		}
		full := append(append([]byte{}, head...), rest...)
		if hi, lo := e.sum(full); rest[n] != 0x10 || hi != head[4] || lo != head[5] {
			return fmt.Errorf("coda o somma del pacchetto sbagliate % X", head)
		}
		if e.echo {
			p.Write(full)
		}
		op, rr, data := head[2], head[3], rest[:n]
		switch {
		case op == 1 && rr == 0xAA && n == 0:
			if deaf > 0 {
				deaf--
				continue
			}
			id := e.id
			if id == "" {
				id = "TYT368"
			}
			state, next = 1, 0
			p.Write(e.pkt(0x0F, 1, 0, []byte(id)))
		case op == 1 && rr == 0x04 && n == 1 && (data[0] == 1 || data[0] == 2):
			if state == 0 {
				return fmt.Errorf("ingresso senza identificativo")
			}
			e.mu.Lock()
			e.modes = append(e.modes, data[0])
			d := make([]byte, 58)
			copy(d[1:], e.mem[:50])
			at := 78 // password di lettura
			if data[0] == 1 {
				at = 71 // di scrittura
			}
			d[51] = e.mem[at]
			copy(d[52:], e.mem[at+1:at+7])
			e.mu.Unlock()
			state, next = 4-int(data[0]), 0
			p.Write(e.pkt(0x0F, 1, 0, d))
		case n == 0 && (op == 1 && rr == 2 || op == 4 && rr == 1 || rr == 0xFF):
			// lettura: primo blocco, blocco successivo, ripeti l'ultimo
			if state != 2 {
				return fmt.Errorf("lettura senza ingresso")
			}
			switch {
			case rr == 0xFF:
				if next == 0 {
					return fmt.Errorf("«ripeti» senza un blocco prima")
				}
				e.mu.Lock()
				e.repeats++
				e.mu.Unlock()
				next--
			case op == 1 && next != 0, op == 4 && next == 0:
				return fmt.Errorf("richiesta fuori sequenza al blocco %d", next)
			}
			if next >= blocks {
				return fmt.Errorf("lettura oltre la fine della memoria")
			}
			if e.stall == next {
				continue
			}
			a := next * 64
			z := a + 64
			if z > rt83Size {
				z = rt83Size
			}
			e.mu.Lock()
			out := e.pkt(0x0F, 4, 0, append([]byte{byte(next)}, e.mem[a:z]...))
			e.reads++
			e.mu.Unlock()
			if e.garble == next && !garbled {
				garbled = true
				out[9] ^= 0x55
			}
			next++
			p.Write(out)
		case op == 1 && rr == 0x88 && n == 7:
			if state != 3 {
				return fmt.Errorf("orologio senza ingresso in scrittura")
			}
			e.mu.Lock()
			e.clock = append([]byte{}, data...)
			e.mu.Unlock()
			p.Write(e.pkt(0x0F, 1, 1, nil))
		case op == 1 && (rr == 0 || rr == 0xFF) && n >= 2:
			if state != 3 {
				return fmt.Errorf("scrittura senza ingresso in scrittura")
			}
			if rr == 0xFF {
				e.mu.Lock()
				e.repeats++
				e.mu.Unlock()
			}
			if next >= blocks {
				return fmt.Errorf("scrittura oltre la fine della memoria")
			}
			want := 64
			if next == blocks-1 {
				want = rt83Size - next*64
			}
			if int(data[0]) != next%256 || n-1 != want {
				return fmt.Errorf("blocco %d: numero %d, %d byte", next, data[0], n-1)
			}
			if e.refuse == next {
				p.Write(e.pkt(0x0F, 1, 0xF0, nil))
				continue
			}
			if e.again == next && !againDone {
				againDone = true
				p.Write(e.pkt(0x0F, 1, 0xFF, nil))
				continue
			}
			e.mu.Lock()
			copy(e.mem[next*64:], data[1:])
			e.writes++
			e.mu.Unlock()
			next++
			p.Write(e.pkt(0x0F, 1, 1, nil))
		default:
			return fmt.Errorf("comando sconosciuto op %02X rr %02X (%d dati)", op, rr, n)
		}
	}
}
