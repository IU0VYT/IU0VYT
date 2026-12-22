//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radio simulata: Radtel RT-950 Pro con BARA, costruita dalla scheda del
// collegamento (APPOGGIO\ANALISI_BARA_RT950Pro_2026-12-22.md) e non dal driver:
// console di testo, sessione di programmazione limitata ai canali 1-960 (15
// agli altri indirizzi), record delle impostazioni con la testata «BRS1» e la
// conferma con il CRC-32.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"sync"
)

// varianti per le prove
var (
	baraEmuBrand      = "BARA"
	baraEmuNoSettings = false // versione senza le impostazioni dal cavo
	baraEmuRecLen     = baraRecMin + 209
	baraEmuReply      = byte('W')    // lettera della risposta alla lettura dei canali
	baraEmuModel      = "RT-950 Pro" // risposta al comando «M» (non nota dalla scheda: si provano tutte e due)
)

type baraEmu struct {
	mu     sync.Mutex
	chans  []byte // 0x7800 byte
	rec    []byte
	noSet  bool
	brand  string
	reply  byte
	model  string
	wrote  []int  // indirizzi dei blocchi di canali scritti
	commit int    // conferme delle impostazioni accettate
	booted int    // comandi «boot» ricevuti
	refuse bool   // rifiuta la conferma delle impostazioni
	stage  []byte // record in arrivo, prima della conferma
}

func baraEmuRecord(n int) []byte {
	rec := make([]byte, n)
	rec[baraLayoutAt] = baraLayout
	return rec
}

func (baraFam) emu(m *genModel, img []byte) genEmu {
	e := &baraEmu{chans: bytes.Repeat([]byte{0xFF}, baraChanBytes), rec: baraEmuRecord(baraEmuRecLen),
		noSet: baraEmuNoSettings, brand: baraEmuBrand, reply: baraEmuReply, model: baraEmuModel}
	copy(e.chans, img[:min(len(img), baraChanBytes)])
	if _, rec, ok := baraRecord(img); ok {
		e.rec = append([]byte{}, rec...)
	}
	return e
}

func (e *baraEmu) header() []byte {
	h := make([]byte, baraBlock)
	copy(h, "BRS1")
	binary.LittleEndian.PutUint16(h[4:], uint16(len(e.rec)))
	binary.LittleEndian.PutUint32(h[6:], crc32.ChecksumIEEE(e.rec))
	return h
}

func (e *baraEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := bytes.Repeat([]byte{0xFF}, baraStock)
	img = append(img, make([]byte, baraImgSize-baraStock)...)
	copy(img, e.chans)
	if !e.noSet {
		copy(img[baraHdrAt:], e.header())
		copy(img[baraRecAt:], e.rec)
	}
	return img
}

func (e *baraEmu) serve(p Port) error {
	var line []byte
	for {
		b, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch b {
		case 0x15:
			line = line[:0]
			continue
		case '\r':
			continue
		case '\n':
			cmd := string(line)
			line = line[:0]
			switch cmd {
			case "":
			case "info":
				p.Write([]byte("hello radio\r\nversion=2.2.7 flavour=en brand=" + e.brand + " website=example.invalid\r\nok\r\n"))
			case "boot":
				e.mu.Lock()
				e.booted++
				e.mu.Unlock()
				p.Write([]byte("ok\r\n"))
			default:
				p.Write([]byte("err unknown command\r\n"))
			}
			continue
		}
		line = append(line, b)
		if bytes.Equal(line, baraHello) {
			line = line[:0]
			p.Write([]byte{0x06})
			if err := e.session(p); err != nil {
				return err
			}
		}
	}
}

func (e *baraEmu) session(p Port) error {
	key := []byte(nil)
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'E':
			return nil
		case 'F':
			p.Write([]byte{0x01, 0x36, 0x01, 0x80, 0x04, 0x00, 0x05, 0x20, 0x02, 0x00, 0x02, 0x60, 0x01, 0x03, 0x30, 0x04})
			continue
		case 'M':
			p.Write([]byte(fmt.Sprintf("%-12s", e.model)))
			continue
		case 'S':
			rest, err := emuRead(p, 24)
			if err != nil {
				return err
			}
			pkt := append([]byte{'S'}, rest...)
			if !bytes.Equal(pkt[:4], []byte("SEND")) {
				p.Write([]byte{0x15})
				continue
			}
			code := pkt[4]
			at := 5 + int(code&15)*2
			if code>>4 == 2 {
				at++
			}
			key = []byte(btSymbols[pkt[at]])
			p.Write([]byte{0x06})
			continue
		}
		if c != 'R' && c != 'W' && c != 'T' && c != 'U' {
			return fmt.Errorf("comando inatteso %q", c)
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		addr, n := int(h[0])<<8|int(h[1]), int(h[2])
		if key == nil || n != baraBlock {
			return fmt.Errorf("blocco fuori dalle regole (chiave %v, lunghezza %d)", key != nil, n)
		}
		var d []byte
		if c == 'W' || c == 'U' {
			if d, err = emuRead(p, n); err != nil {
				return err
			}
			btCrypt(d, key)
		}
		e.mu.Lock()
		var out []byte
		switch c {
		case 'R':
			if addr%baraBlock != 0 || addr >= baraChanBytes {
				out = []byte{0x15}
				break
			}
			blk := append([]byte{}, e.chans[addr:addr+n]...)
			btCrypt(blk, key)
			out = append([]byte{e.reply, h[0], h[1], h[2]}, blk...)
		case 'W':
			if addr%baraBlock != 0 || addr >= baraChanBytes {
				out = []byte{0x15}
				break
			}
			copy(e.chans[addr:], d)
			e.wrote = append(e.wrote, addr)
			out = []byte{0x06}
		case 'T':
			blk := make([]byte, n)
			switch {
			case e.noSet:
				out = []byte{0x15}
			case addr == baraMeta:
				copy(blk, e.header())
			case addr >= baraFirst && addr%baraBlock == 0 && addr-baraFirst < len(e.rec):
				copy(blk, e.rec[addr-baraFirst:])
			default:
				out = []byte{0x15}
			}
			if out == nil {
				btCrypt(blk, key)
				out = append([]byte{'U', h[0], h[1], h[2]}, blk...)
			}
		case 'U':
			switch {
			case e.noSet:
				out = []byte{0x15}
			case addr == baraMeta:
				// conferma: la lunghezza è quella del record, il CRC nuovo è nei byte 10-13
				ok := !e.refuse && len(e.stage) >= len(e.rec) && string(d[:4]) == "BRS1" &&
					int(binary.LittleEndian.Uint16(d[4:])) == len(e.rec) &&
					crc32.ChecksumIEEE(e.stage[:len(e.rec)]) == binary.LittleEndian.Uint32(d[10:14]) &&
					e.stage[baraLayoutAt] == baraLayout
				if ok {
					e.rec = append([]byte{}, e.stage[:len(e.rec)]...)
					e.commit++
					out = []byte{0x06}
				} else {
					out = []byte{0x15}
				}
				e.stage = nil
			case addr >= baraFirst && addr%baraBlock == 0 && addr < 0x10000:
				off := addr - baraFirst
				if len(e.stage) < off+n {
					e.stage = append(e.stage, make([]byte, off+n-len(e.stage))...)
				}
				copy(e.stage[off:], d)
				out = []byte{0x06}
			default:
				out = []byte{0x15}
			}
		}
		e.mu.Unlock()
		p.Write(out)
	}
}
