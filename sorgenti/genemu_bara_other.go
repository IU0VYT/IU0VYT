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
	// 4.76: testi della lingua (zona 0x080A8000-0x080EFFFF) e collegamento binario
	ext *baraEmuExt
	// 4.78: righe che la console manda in ritardo dopo la risposta a «info»
	// (una per risposta) e rifiuti passeggeri del comando «link» (uno per comando)
	afterInfo []string
	linkErr   []string
	links     int // comandi «link» ricevuti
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
				if len(e.afterInfo) > 0 {
					p.Write([]byte(e.afterInfo[0]))
					e.afterInfo = e.afterInfo[1:]
				}
			case "link":
				e.links++
				if len(e.linkErr) > 0 {
					p.Write([]byte(e.linkErr[0]))
					e.linkErr = e.linkErr[1:]
					break
				}
				if e.ext == nil {
					p.Write([]byte("err unknown command\r\n"))
					break
				}
				p.Write([]byte("ok link v1\r\n"))
				if err := e.ext.serve(p); err != nil {
					return nil
				}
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

// ---------------------------------------------------------------- lingua (4.76)

// baraEmuExt: la parte della radio che tiene i testi della lingua, costruita
// dalla scheda (APPOGGIO\ANALISI_BARA_lingua_2026-12-22.md): la radio cancella e
// scrive da sola, solo nella sua zona, e accetta la testata per ultima
type baraEmuExt struct {
	mu       sync.Mutex
	flash    []byte // da 0x080A8000 a 0x080EFFFF
	needed   bool
	lang     byte
	ownID    uint32
	expected uint32
	lowBatt  bool
	tx       bool
	open     bool
	dropAck  int // perde la risposta alla scrittura numero N (una volta sola)
	begins   int
	erases   int
	writes   int
	ends     int
	hello    string
}

func newBaraEmuExt(ownID, expected uint32, lang byte) *baraEmuExt {
	return &baraEmuExt{flash: bytes.Repeat([]byte{0xFF}, baraExtEnd-baraExtHdrAt), needed: true, lang: lang, ownID: ownID, expected: expected}
}

// stato come lo calcola la radio dalla testata e dai dati
func (x *baraEmuExt) state() byte {
	if !x.needed {
		return 0
	}
	h := x.flash[:baraExtHdrLen]
	le := binary.LittleEndian
	if string(h[:4]) != "BEXT" || le.Uint32(h[28:]) != crc32.ChecksumIEEE(h[:28]) {
		return 2
	}
	if le.Uint32(h[20:]) != x.ownID {
		return 4
	}
	n := le.Uint32(h[12:])
	if n != x.expected {
		return 5
	}
	if crc32.ChecksumIEEE(x.flash[baraExtSector:baraExtSector+int(n)]) != le.Uint32(h[16:]) {
		return 3
	}
	return 1
}

func (x *baraEmuExt) keyOK(k1, k2 uint32) bool {
	h := uint32(2166136261)
	for _, b := range binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32([]byte("BARA-EXT"), k1), k2) {
		h = (h ^ uint32(b)) * 16777619
	}
	return h == 3961102047
}

func (x *baraEmuExt) serve(p Port) error {
	seq := byte(0)
	send := func(payload []byte) {
		p.Write(baraFrame(0, seq, payload))
		seq++
	}
	ack := func(about, code byte, v uint32) {
		send(binary.LittleEndian.AppendUint32([]byte{baraExtAck, about, code}, v))
	}
	var enc []byte
	for {
		b, err := emuByte(p)
		if err != nil {
			return err
		}
		if b != 0 {
			enc = append(enc, b)
			continue
		}
		if len(enc) == 0 {
			continue
		}
		// uscita di riserva: 00 + «exit»
		if bytes.Equal(enc, []byte("exit\r\n")) {
			p.Write([]byte("ok text\r\n"))
			return nil
		}
		ch, m, ok := baraUnframe(enc)
		enc = enc[:0]
		if !ok || ch != 0 || len(m) == 0 {
			continue
		}
		le := binary.LittleEndian
		x.mu.Lock()
		switch m[0] {
		case baraMsgHello:
			if len(m) >= 3 {
				x.hello = string(m[3:])
			}
		case baraMsgBye:
			x.open = false
			x.mu.Unlock()
			p.Write([]byte("ok text\r\n"))
			return nil
		case baraExtStatusReq:
			r := make([]byte, 32)
			r[0], r[2], r[3] = baraExtStatus, x.state(), x.lang
			if x.needed {
				r[1] = 1
			}
			h := x.flash[:baraExtHdrLen]
			le.PutUint32(r[4:], x.ownID)
			le.PutUint32(r[8:], x.expected)
			le.PutUint32(r[12:], le.Uint32(h[12:]))
			le.PutUint32(r[16:], le.Uint32(h[16:]))
			le.PutUint32(r[20:], le.Uint32(h[20:]))
			le.PutUint32(r[24:], baraExtDataAt)
			le.PutUint32(r[28:], baraExtEnd)
			send(r)
		case baraExtBegin:
			x.begins++
			switch {
			case !x.needed:
				ack(m[0], baraCodeNotNeeded, 0)
			case len(m) != 9 || !x.keyOK(le.Uint32(m[1:]), le.Uint32(m[5:])):
				ack(m[0], baraCodeKey, 0)
			case x.lowBatt:
				ack(m[0], baraCodeSupply, 0)
			case x.tx:
				ack(m[0], baraCodeTx, 0)
			default:
				x.open = true
				// la testata vecchia non vale più: va per ultima
				for i := 0; i < baraExtSector; i++ {
					x.flash[i] = 0xFF
				}
				ack(m[0], baraCodeOK, 0)
			}
		case baraExtErase:
			a := int64(-1)
			if len(m) == 5 {
				a = int64(le.Uint32(m[1:])) - baraExtHdrAt
			}
			switch {
			case !x.open:
				ack(m[0], 1, 0)
			case a < baraExtSector || a%baraExtSector != 0 || a >= int64(len(x.flash)):
				ack(m[0], 13, 0)
			default:
				x.erases++
				for i := a; i < a+baraExtSector; i++ {
					x.flash[i] = 0xFF
				}
				ack(m[0], baraCodeOK, 0)
			}
		case baraExtWrite:
			n := len(m) - 5
			a := int64(-1)
			if n > 0 {
				a = int64(le.Uint32(m[1:])) - baraExtHdrAt
			}
			switch {
			case !x.open:
				ack(m[0], 1, 0)
			case n < 4 || n > baraExtRow || n%4 != 0:
				ack(m[0], 14, 0)
			case a < baraExtSector || a+int64(n) > int64(len(x.flash)):
				ack(m[0], 13, 0)
			default:
				x.writes++
				bad := false
				for i := 0; i < n; i++ {
					x.flash[a+int64(i)] &= m[5+i] // la memoria flash può solo azzerare bit
					bad = bad || x.flash[a+int64(i)] != m[5+i]
				}
				if x.dropAck > 0 && x.writes == x.dropAck {
					x.dropAck = 0
					break
				}
				if bad {
					ack(m[0], 6, 0)
				} else {
					ack(m[0], baraCodeOK, 0)
				}
			}
		case baraExtRead:
			if len(m) == 6 {
				a, n := int64(le.Uint32(m[1:]))-baraExtHdrAt, int64(m[5])
				if a < 0 || a+n > int64(len(x.flash)) {
					ack(m[0], 13, 0)
				} else {
					send(append(le.AppendUint32([]byte{baraExtData}, le.Uint32(m[1:])), x.flash[a:a+n]...))
				}
			}
		case baraExtCRC:
			if len(m) == 9 {
				a, n := int64(le.Uint32(m[1:]))-baraExtHdrAt, int64(le.Uint32(m[5:]))
				if a < 0 || a+n > int64(len(x.flash)) {
					ack(m[0], 13, 0)
				} else {
					ack(m[0], baraCodeOK, crc32.ChecksumIEEE(x.flash[a:a+n]))
				}
			}
		case baraExtCommit:
			h := m[1:]
			switch {
			case !x.open:
				ack(m[0], 1, 0)
			case len(h) != baraExtHdrLen || string(h[:4]) != "BEXT" || le.Uint32(h[28:]) != crc32.ChecksumIEEE(h[:28]):
				ack(m[0], baraCodeHeader, 0)
			case le.Uint32(h[20:]) != x.ownID:
				ack(m[0], baraCodeBuild, 0)
			case le.Uint32(h[12:]) != x.expected:
				ack(m[0], baraCodeSize, 0)
			case crc32.ChecksumIEEE(x.flash[baraExtSector:baraExtSector+int(x.expected)]) != le.Uint32(h[16:]):
				ack(m[0], 8, 0)
			default:
				copy(x.flash, h)
				ack(m[0], baraCodeOK, uint32(x.state()))
			}
		case baraExtEndMsg:
			x.open = false
			x.ends++
			ack(m[0], baraCodeOK, 0)
		default:
			send([]byte{baraMsgError, 1, m[0]})
		}
		x.mu.Unlock()
	}
}
