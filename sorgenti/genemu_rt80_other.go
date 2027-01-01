// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.104: radio simulata della Retevis RT80, costruita dalle schede dei fatti e non
// dal driver: richiamo AF → 05 prima di ogni comando, comandi di 18 byte più XOR,
// risposte di 6 byte, un byte qualsiasi prima dei dati. Conosce solo i comandi di
// lettura: ogni altro comando viene annotato in «vietati» e rifiutato. La memoria
// di prova è inventata; il testo di versione vero non è noto (qui «LD.V1.03.001»).

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
)

type rt80EmuChan struct {
	n      int // posizione da 0
	name   string
	rx, tx uint32
	rt, tt uint16
}

type rt80Emu struct {
	mu      sync.Mutex
	info    []byte
	secs    map[int][]byte
	ver     string
	mute    bool
	log     []string // comandi ricevuti, in ordine
	vietati []string
	began   bool
}

var rt80EmuTable = [][2]int{{12, 136}, {34, 4}, {1, 30129}, {35, 4}, {11, 292}, {37, 4}, {36, 4}, {38, 4}, {72, 24}, {39, 33},
	{48, 772}, {68, 652}, {73, 41}, {74, 68}, {144, 139}, {32, 4}, {33, 4}, {5, 2088}, {2, 64}, {4, 20}, {3, 16}, {6, 16},
	{9, 272}, {10, 16}, {76, 48}, {56, 32006}, {8, 17000}}

func rt80EmuFactory() []rt80EmuChan {
	return []rt80EmuChan{
		{0, "PONTE UNO", 430100000, 431700000, 0, 0x1375},        // CTCSS 88,5 in trasmissione
		{1, "DIRETTA", 433500000, 433500000, 0x2013, 0x31EC},     // DCS 023 e 754 invertito
		{2, "", 446006250, 446006250, 0, 0},                      // senza nome
		{5, "SEDICI CARATTERI", 438000000, 430400000, 0x14E7, 0}, // CTCSS 125,5 in ricezione
		{999, "ULTIMO", 479987500, 479987500, 0, 0},
	}
}

func newRT80Emu(chs []rt80EmuChan) *rt80Emu {
	e := &rt80Emu{secs: map[int][]byte{}, ver: "LD.V1.03.001"}
	e.info = bytes.Repeat([]byte{0xFF}, 128)
	copy(e.info[0x30:], "RT80-PROVA\x00")
	copy(e.info[0x38:], "UHF\x00")
	binary.LittleEndian.PutUint32(e.info[0x40:], 400000000)
	binary.LittleEndian.PutUint32(e.info[0x44:], 480000000)
	copy(e.info[0x48:], []byte{0xEA, 0x07, 12, 30}) // 2026-12-30
	for _, s := range rt80EmuTable {
		e.secs[s[0]] = bytes.Repeat([]byte{0xFF}, s[1])
	}
	s1, s8 := e.secs[1], e.secs[8]
	copy(s1[:129], make([]byte, 129))
	binary.LittleEndian.PutUint16(s1, uint16(len(chs)))
	for _, c := range chs {
		s1[2+c.n/8] |= 1 << (uint(c.n) % 8)
		r := s1[129+30*c.n:][:30]
		copy(r, make([]byte, 30))
		binary.LittleEndian.PutUint32(r, c.rx)
		binary.LittleEndian.PutUint32(r[4:], c.tx)
		binary.LittleEndian.PutUint16(r[8:], c.rt)
		binary.LittleEndian.PutUint16(r[10:], c.tt)
		r[14], r[21], r[22] = 1, 1, 1
		nm := s8[17*c.n:][:17]
		copy(nm, make([]byte, 17))
		copy(nm, c.name)
	}
	copy(e.secs[10], "12345678") // password di lettura impostata: non deve fermare la lettura
	return e
}

func (rt80Fam) emu(m *genModel, img []byte) genEmu {
	e := newRT80Emu(rt80EmuFactory())
	if len(img) == 16+128+83860 && bytes.HasPrefix(img, []byte("LD3800\x01")) {
		e.info = append([]byte{}, img[16:16+128]...)
		o := 16 + 128
		for _, s := range rt80EmuTable {
			e.secs[s[0]] = append([]byte{}, img[o:o+s[1]]...)
			o += s[1]
		}
	}
	return e
}

func (e *rt80Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := make([]byte, 16)
	copy(img, "LD3800\x01\x01")
	body := append([]byte{}, e.info...)
	for _, s := range rt80EmuTable {
		body = append(body, e.secs[s[0]]...)
	}
	binary.LittleEndian.PutUint32(img[8:], uint32(len(body)))
	return append(img, body...)
}

func (e *rt80Emu) note(s string) {
	e.mu.Lock()
	e.log = append(e.log, s)
	e.mu.Unlock()
}

func (e *rt80Emu) reply(p Port, st byte, n int) {
	r := []byte{st, 0, 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(r[2:], uint32(n))
	p.Write(r)
}

func (e *rt80Emu) data(p Port, d []byte) error {
	if _, err := emuRead(p, 1); err != nil { // un byte qualsiasi
		return err
	}
	p.Write(d)
	return nil
}

func (e *rt80Emu) serve(p Port) error {
	for {
		b, err := emuRead(p, 1)
		if err != nil {
			return nil // porta chiusa: fine della sessione
		}
		if e.mute {
			continue
		}
		if b[0] != 0xAF {
			return fmt.Errorf("atteso il richiamo AF, arrivato %02X", b[0])
		}
		p.Write([]byte{0x05})
		c, err := emuRead(p, 19)
		if err != nil {
			return nil
		}
		var x byte
		for _, v := range c[:18] {
			x ^= v
		}
		if x != c[18] {
			e.reply(p, 0x15, 0)
			continue
		}
		switch {
		case bytes.HasPrefix(c, []byte("key")):
			e.note(fmt.Sprintf("key %02X", c[3]))
			if c[3] != 0x81 || !bytes.Equal(c[4:18], bytes.Repeat([]byte{0xFF}, 14)) {
				e.vietati = append(e.vietati, fmt.Sprintf("% X", c))
				e.reply(p, 0x15, 0)
				continue
			}
			d := append(bytes.Repeat([]byte{0x00}, 12), e.ver...)
			d = append(d, make([]byte, 32-len(d))...)
			e.reply(p, 0x06, len(d))
			if err := e.data(p, d); err != nil {
				return nil
			}
		case bytes.HasPrefix(c, []byte("read")):
			addr := uint32(c[4]) | uint32(c[5])<<8 | uint32(c[11])<<16 | uint32(c[12])<<24
			n := int(binary.LittleEndian.Uint32(c[6:]))
			e.note(fmt.Sprintf("read %08X %d modo %d", addr, n, c[10]))
			if addr != 0x08070010 || n != 128 || c[10] != 2 || !bytes.Equal(c[13:18], bytes.Repeat([]byte{0xFF}, 5)) {
				e.vietati = append(e.vietati, fmt.Sprintf("% X", c))
				e.reply(p, 0x15, 0)
				continue
			}
			e.reply(p, 0x00, 0)
			if err := e.data(p, e.info); err != nil {
				return nil
			}
		case bytes.HasPrefix(c, []byte("map")):
			sec, n := int(binary.LittleEndian.Uint16(c[3:])), int(binary.LittleEndian.Uint32(c[6:]))
			e.note(fmt.Sprintf("map %c %d %d", c[5], sec, n))
			if !bytes.Equal(c[10:18], bytes.Repeat([]byte{0xFF}, 8)) {
				e.reply(p, 0x15, 0)
				continue
			}
			switch c[5] {
			case 's':
				e.began = true
				e.reply(p, 0x00, 0)
			case 'e':
				e.began = false
				e.reply(p, 0x00, 0)
			case 'r':
				d, ok := e.secs[sec]
				// la sezione 10 si legge anche prima dell'inizio (password)
				if !ok || len(d) != n || (!e.began && sec != 10) {
					e.reply(p, 0x15, 0)
					continue
				}
				e.reply(p, 0x00, 0)
				if err := e.data(p, d); err != nil {
					return nil
				}
			default:
				e.vietati = append(e.vietati, fmt.Sprintf("% X", c))
				e.reply(p, 0x15, 0)
			}
		default:
			e.note("altro")
			e.vietati = append(e.vietati, fmt.Sprintf("% X", c))
			e.reply(p, 0x15, 0)
		}
	}
}
