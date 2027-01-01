// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: radio simulata della famiglia Kydera (Retevis RT73, RB22), costruita dalla
// scheda dei fatti e non dal driver: comandi di 31 byte, intestazioni con la sigla
// fra i «+», blocchi da 2048 byte, «Read» per ogni blocco, «Write» dopo ogni blocco
// scritto, somme finali. La memoria di prova è inventata (zone, canali, contatti,
// dati dell'apparato). Il calcolo delle somme finali non è noto: qui è la somma dei byte.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
)

type kdrEmuChan struct {
	name   string
	rx, tx uint32
	b20    byte // tipo, potenza, banda
	b25    byte
	b26    byte
	rt, tt byte
}

// kdrSynth: una memoria con i contatti e le zone indicate (ogni zona con i suoi canali)
func kdrSynth(contacts int, zones [][]kdrEmuChan) []byte {
	cb := (contacts*16 + 1023) / 1024 * 1024
	if cb/1024%2 == 0 {
		cb += 1024
	}
	zoneAt := 111616 + cb
	total := 0
	for _, z := range zones {
		total += len(z)
	}
	size := (zoneAt + 32*len(zones) + 32*total + 2047) / 2048 * 2048
	mem := bytes.Repeat([]byte{0xFF}, size)
	copy(mem[111616:zoneAt], make([]byte, cb)) // lo spazio dei contatti è a zero dopo l'ultimo
	copy(mem[0:], "FN0000000001\x00\x00\x00\x00")
	copy(mem[16:], "SN2026123000\x00\x00\x00\x00")
	copy(mem[32:], "DRS-300UV\x00\x00\x00\x00\x00\x00\x00")
	copy(mem[48:], "109E.D4.EARSAB.007.Apr 19 2021\x00\x00")
	binary.LittleEndian.PutUint16(mem[5007:], uint16(len(zones)))
	binary.LittleEndian.PutUint16(mem[5009:], uint16(total))
	binary.LittleEndian.PutUint16(mem[5011:], uint16(contacts))
	for k := 0; k < contacts; k++ {
		r := mem[111616+16*k:][:16]
		// come in una memoria vera: numero da 1, tipo, nome di 10 caratteri, numero DMR
		copy(r, make([]byte, 16))
		binary.LittleEndian.PutUint16(r, uint16(k+1))
		kind, id := byte(4), uint32(220+k)
		switch k % 3 {
		case 1:
			kind, id = 5, 2221000+uint32(k)
		case 2:
			kind, id = 6, 16777200
		}
		r[2] = kind
		copy(r[3:13], fmt.Sprintf("C%d", k+1))
		r[13], r[14], r[15] = byte(id), byte(id>>8), byte(id>>16)
	}
	g := 0
	for zi, z := range zones {
		r := mem[zoneAt+32*zi:][:32]
		copy(r, make([]byte, 32))
		binary.LittleEndian.PutUint16(r[0:], uint16(zi+1))
		copy(r[3:13], fmt.Sprintf("Zona %d", zi+1))
		binary.LittleEndian.PutUint16(r[13:], uint16(len(zones)+1+g))
		binary.LittleEndian.PutUint16(r[15:], uint16(len(z)))
		for _, c := range z {
			cr := mem[zoneAt+32*len(zones)+32*g:][:32]
			copy(cr, make([]byte, 32))
			binary.LittleEndian.PutUint16(cr[0:], uint16(g+1))
			copy(cr[2:12], c.name)
			binary.LittleEndian.PutUint32(cr[12:], c.rx)
			binary.LittleEndian.PutUint32(cr[16:], c.tx)
			cr[20], cr[25], cr[26], cr[27], cr[28] = c.b20, c.b25, c.b26, c.rt, c.tt
			cr[21], cr[23], cr[24], cr[29], cr[30], cr[31] = 0x41, 1, 2, 0x10, 3, 0x50 // valori qualsiasi da conservare
			g++
		}
	}
	return mem
}

// kdrFactory: la memoria di prova comune (2 zone, 5 canali, 3 contatti)
func kdrFactory() []byte {
	return kdrSynth(3, [][]kdrEmuChan{
		{
			{"PONTE VHF", 145600000, 145000000, 0x20, 0, 0x05, 9, 9}, // analogico, alta, stretta, CTCSS 88.5 nei due versi
			{"DIRETTA", 145500000, 145500000, 0x10, 0, 0, 0, 0},      // analogico, bassa, larga
			{"DMR UHF", 430100000, 435100000, 0x61, 0, 0, 0, 0},      // DMR, alta
		},
		{
			{"ASCOLTO", 433500000, 433500000, 0x00, 0x10, 0x0E, 1, 107}, // sola ricezione; DCS 023 in ricezione, 754 invertito in trasmissione
			{"MISTO", 433000000, 433000000, 0xA0, 0, 0, 0, 0},
		},
	})
}

// kdrFactoryUHF: memoria di prova per una radio solo UHF (1 zona, 3 canali, nessun contatto)
func kdrFactoryUHF() []byte {
	return kdrSynth(0, [][]kdrEmuChan{{
		{"PONTE UHF", 430100000, 435100000, 0x20, 0, 0x05, 13, 13},
		{"PMR 1", 446006250, 446006250, 0x00, 0, 0, 0, 0},
		{"DMR", 433450000, 433450000, 0x61, 0, 0, 0, 0},
	}})
}

type kdrEmu struct {
	mu       sync.Mutex
	mem      []byte
	tag      string // sigla fra i «+»
	mute     bool
	badHead  bool // risponde con un testo che non è l'intestazione
	failAt   int  // blocco di scrittura (da 1) a cui la radio non conferma; 0 = mai
	badSum   bool // manda una somma di controllo sbagliata (lettura e scrittura)
	sumW     bool // somma sbagliata solo in scrittura
	lastAck  bool // dopo l'ultimo blocco manda anche «Write» prima della somma
	wrote    int  // blocchi scritti nell'ultima sessione di scrittura
	sessions []string
}

func newKdrEmu(img []byte) *kdrEmu {
	e := &kdrEmu{mem: kdrFactory(), tag: "+DRS-300UV+136-480MHZ+"}
	if m := kdrMem(img); m != nil && len(img) > 7 && img[7] == 1 {
		e.mem = append([]byte{}, m...)
	}
	return e
}

func (kdrFam) emu(m *genModel, img []byte) genEmu {
	e := newKdrEmu(img)
	if m.Opt.(*kdrOpt).tag == "" {
		e.tag = "+DR-855+400-480MHZ+" // sigla inventata: quella vera della RB22 non è nota
		if kdrMem(img) == nil {
			e.mem = kdrFactoryUHF()
		}
	}
	return e
}

func (e *kdrEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := make([]byte, 16, 16+len(e.mem))
	copy(img, "KYDERA\x01\x01")
	binary.LittleEndian.PutUint32(img[8:], uint32(len(e.mem)))
	return append(img, e.mem...)
}

func kdrEmuSum(b []byte) []byte {
	var s uint32
	for _, c := range b {
		s += uint32(c)
	}
	return binary.BigEndian.AppendUint32(nil, s) // dal byte alto, come nelle catture di radio vere
}

// info: versione, data e ora del firmware e sigla, riempite con FF
func (e *kdrEmu) info() []byte {
	b := append([]byte("109E.D4.EARSAB.007.Apr 19 2021"), make([]byte, 7)...)
	b = append(b, "20:44:29\x00\x00"...)
	b = append(b, e.tag...)
	return append(b, bytes.Repeat([]byte{0xFF}, 12)...)
}

func (e *kdrEmu) serve(p Port) error {
	cmd, err := emuRead(p, 31)
	if err != nil {
		return err
	}
	if cmd[12] != 0x3C {
		return fmt.Errorf("comando senza 3C alla posizione 12: % X", cmd)
	}
	if e.mute {
		return nil
	}
	if e.badHead {
		p.Write([]byte("  Error_2M_\x00"))
		return nil
	}
	e.mu.Lock()
	mem := append([]byte{}, e.mem...)
	e.mu.Unlock()
	nb := len(mem) / 2048
	switch {
	case bytes.HasPrefix(cmd, []byte("Flash Read ")):
		if cmd[18] != 0x37 || !bytes.Equal(cmd[19:], make([]byte, 12)) || !bytes.Equal(cmd[13:18], make([]byte, 5)) || cmd[11] != 0 {
			return fmt.Errorf("comando di lettura non valido: % X", cmd)
		}
		e.note("R")
		h := []byte("  Read_2M_\x00\x00")
		for _, v := range []int{1, 1, 8, nb - 1, 1} {
			h = binary.LittleEndian.AppendUint16(h, uint16(v))
		}
		p.Write(append(h, e.info()...))
		for b := 0; b < nb; b++ {
			q, err := emuRead(p, 4)
			if err != nil {
				return err
			}
			if string(q) != "Read" {
				return fmt.Errorf("atteso «Read», arrivato % X", q)
			}
			p.Write(mem[b*2048:][:2048])
		}
		sum := kdrEmuSum(mem)
		if e.badSum {
			sum[3]++
		}
		p.Write(append([]byte("ChecksumR"), sum...))
	case bytes.HasPrefix(cmd, []byte("Flash Write")):
		n := int(cmd[17])<<8 | int(cmd[18])
		if n != nb || !bytes.Equal(cmd[19:], make([]byte, 12)) || !bytes.Equal(cmd[13:17], make([]byte, 4)) || cmd[11] != 0 {
			return fmt.Errorf("comando di scrittura non valido (blocchi %d, memoria %d): % X", n, nb, cmd)
		}
		e.note("W")
		p.Write(append([]byte("  Write_2M_\x00"), e.info()...))
		e.mu.Lock()
		e.wrote = 0
		e.mu.Unlock()
		for b := 0; b < n; b++ {
			d, err := emuRead(p, 2048)
			if err != nil {
				return err
			}
			if e.failAt == b+1 {
				return nil
			}
			// una radio vera scrive ogni blocco appena lo riceve
			e.mu.Lock()
			copy(e.mem[b*2048:], d)
			e.wrote++
			e.mu.Unlock()
			if b < n-1 || e.lastAck {
				p.Write([]byte("Write"))
			}
		}
		e.mu.Lock()
		sum := kdrEmuSum(e.mem)
		e.mu.Unlock()
		if e.badSum || e.sumW {
			sum[3]++
		}
		p.Write(append([]byte("ChecksumW"), sum...))
	default:
		return fmt.Errorf("comando sconosciuto: % X", cmd)
	}
	return nil
}

func (e *kdrEmu) note(s string) {
	e.mu.Lock()
	e.sessions = append(e.sessions, s)
	e.mu.Unlock()
}
