//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.49: RT-950 Pro con il firmware Ferrite simulata per le prove. È scritta dalla
// scheda del protocollo (APPOGGIO\ANALISI_Ferrite_RT950Pro.md), non dal driver:
// controlla COBS e CRC, rifiuta i pacchetti e i canali sbagliati, risponde a
// cinque canali per volta e accetta le scritture solo fra BEGIN ed END.

import (
	"encoding/binary"
	"sync"
)

type ferEmu struct {
	mu      sync.Mutex
	chans   map[int][]byte // record di 41 byte per indice
	proto   byte
	open    bool   // fra BEGIN ed END
	busy    int    // quante volte rispondere «occupato» prima di servire
	log     []byte // tipi delle richieste servite, nell'ordine
	written []int
	deleted []int
}

func (ferFam) emu(m *genModel, img []byte) genEmu {
	e := &ferEmu{chans: map[int][]byte{}, proto: 3}
	f := ferFam{}
	if f.Match(m, img) {
		for i := 0; i < ferMaxChan; i++ {
			if s := f.slot(img, i); s[0] == 1 {
				e.chans[i] = append([]byte{}, s[1:]...)
			}
		}
	}
	return e
}

func (e *ferEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := ferBlank()
	for i, r := range e.chans {
		s := ferFam{}.slot(img, i)
		s[0] = 1
		copy(s[1:], r)
	}
	return img
}

// motivo del rifiuto di un record ("" = accettato)
func ferEmuCheck(idx int, r []byte) string {
	le := binary.LittleEndian
	switch {
	case len(r) != 41:
		return "length"
	case int(le.Uint16(r)) != idx || idx > 3999:
		return "index"
	case le.Uint16(r[2:]) > 511 && le.Uint16(r[2:]) != 0xFFFF:
		return "zone"
	case le.Uint32(r[4:]) < 1800000 || le.Uint32(r[4:]) > 130000000:
		return "frequency"
	case r[24] > 2 || r[25] > 1 || (r[24] == 1) != (r[25] == 1):
		return "mode"
	case r[34] > 2:
		return "power"
	case r[35] > 13:
		return "step"
	case r[36] > 10:
		return "squelch"
	}
	end := false
	for _, c := range r[8:24] {
		switch {
		case c == 0:
			end = true
		case end || c < 0x20 || c > 0x7E:
			return "name"
		}
	}
	return ""
}

func (e *ferEmu) serve(p Port) error {
	reply := func(typ, seq byte, status byte, data []byte) {
		pkt, _ := ferEmuFrame(typ|0x80, seq, append([]byte{status}, data...))
		p.Write(pkt)
	}
	var raw []byte
	for {
		c, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		if c[0] != 0 {
			raw = append(raw, c[0])
			continue
		}
		if len(raw) == 0 {
			continue // il byte 00 che prende la linea
		}
		body, ok := ferEmuUncobs(raw)
		raw = nil
		if !ok || len(body) < 4 || ferEmuCRC(body[:len(body)-2]) != binary.LittleEndian.Uint16(body[len(body)-2:]) {
			reply(0, 0, 1, nil)
			continue
		}
		typ, seq, d := body[0], body[1], body[2:len(body)-2]
		e.mu.Lock()
		if e.busy > 0 {
			e.busy--
			e.mu.Unlock()
			reply(typ, seq, 7, nil)
			continue
		}
		e.log = append(e.log, typ)
		switch typ {
		case 0x01: // HELLO
			if len(d) < 9 || d[0] != e.proto {
				reply(typ, seq, 3, nil)
				break
			}
			ver := "0.9.0-emu"
			out := []byte{e.proto, 240, 1, byte(len(ver))}
			out = append(out, ver...)
			out = append(out, 0, 0x08, 0, 3, 3)
			reply(typ, seq, 0, out)
		case 0x15: // USED
			if len(d) < 1 || d[0] != 2 {
				reply(typ, seq, 3, nil)
				break
			}
			first := 0
			if len(d) >= 3 {
				first = int(binary.LittleEndian.Uint16(d[1:]))
			}
			n := 4000 - first
			if n > 1880 {
				n = 1880
			}
			if n <= 0 {
				reply(typ, seq, 3, nil)
				break
			}
			bits := make([]byte, (n+7)/8)
			for i := 0; i < n; i++ {
				if _, ok := e.chans[first+i]; ok {
					bits[i/8] |= 1 << (i % 8)
				}
			}
			out := []byte{0xA0, 0x0F, byte(first), byte(first >> 8)}
			reply(typ, seq, 0, append(out, bits...))
		case 0x17: // READ_MANY
			if len(d) != 5 || d[0] != 2 {
				reply(typ, seq, 3, nil)
				break
			}
			i := int(binary.LittleEndian.Uint16(d[1:]))
			end := i + int(binary.LittleEndian.Uint16(d[3:]))
			if end > 4000 {
				end = 4000
			}
			var recs []byte
			for n := 0; i < end && n < 5; i++ {
				if r, ok := e.chans[i]; ok {
					recs = append(recs, byte(i), byte(i>>8), byte(len(r)))
					recs = append(recs, r...)
					n++
				}
			}
			reply(typ, seq, 0, append([]byte{byte(i), byte(i >> 8)}, recs...))
		case 0x13: // BEGIN
			if len(d) != 2 {
				reply(typ, seq, 3, nil)
				break
			}
			e.open = true
			reply(typ, seq, 0, nil)
		case 0x14: // END
			e.open = false
			reply(typ, seq, 0, nil)
		case 0x18: // WRITE_MANY
			if !e.open || len(d) < 1 || d[0] != 2 {
				reply(typ, seq, 4, nil)
				break
			}
			applied, why := 0, ""
			for r := d[1:]; len(r) > 0 && why == ""; {
				if len(r) < 3 || len(r) < 3+int(r[2]) {
					why = "truncated"
					break
				}
				idx, n := int(binary.LittleEndian.Uint16(r)), int(r[2])
				rec := r[3 : 3+n]
				r = r[3+n:]
				if why = ferEmuCheck(idx, rec); why == "" {
					e.chans[idx] = append([]byte{}, rec...)
					e.written = append(e.written, idx)
					applied++
				}
			}
			if why != "" {
				reply(typ, seq, 9, append([]byte{byte(applied)}, why...))
				break
			}
			reply(typ, seq, 0, []byte{byte(applied)})
		case 0x12: // DELETE
			if len(d) != 3 || d[0] != 2 {
				reply(typ, seq, 3, nil)
				break
			}
			idx := int(binary.LittleEndian.Uint16(d[1:]))
			if _, ok := e.chans[idx]; !ok {
				reply(typ, seq, 8, nil)
				break
			}
			delete(e.chans, idx)
			e.deleted = append(e.deleted, idx)
			reply(typ, seq, 0, nil)
		default:
			reply(typ, seq, 2, nil)
		}
		e.mu.Unlock()
	}
}

// CRC, COBS e pacchetto rifatti qui, in un altro modo, per non provare il driver
// con il suo stesso codice

func ferEmuCRC(b []byte) uint16 {
	var tab [256]uint16
	for i := range tab {
		c := uint16(i) << 8
		for k := 0; k < 8; k++ {
			if c&0x8000 != 0 {
				c = c<<1 ^ 0x1021
			} else {
				c <<= 1
			}
		}
		tab[i] = c
	}
	crc := uint16(0xFFFF)
	for _, x := range b {
		crc = crc<<8 ^ tab[byte(crc>>8)^x]
	}
	return crc
}

func ferEmuUncobs(in []byte) ([]byte, bool) {
	var out []byte
	for len(in) > 0 {
		n := int(in[0])
		if n == 0 || n > len(in) {
			return nil, false
		}
		out = append(out, in[1:n]...)
		in = in[n:]
		if n != 0xFF && len(in) > 0 {
			out = append(out, 0)
		}
	}
	return out, true
}

func ferEmuFrame(typ, seq byte, payload []byte) ([]byte, error) {
	body := append([]byte{typ, seq}, payload...)
	crc := ferEmuCRC(body)
	body = append(body, byte(crc), byte(crc>>8))
	// COBS: i byte fra due zeri, preceduti dalla loro distanza
	var out []byte
	for {
		n := 0
		for n < len(body) && body[n] != 0 && n < 254 {
			n++
		}
		out = append(out, byte(n+1))
		out = append(out, body[:n]...)
		if n == len(body) {
			break
		}
		if body[n] == 0 {
			body = body[n+1:]
			if len(body) == 0 {
				out = append(out, 1)
				break
			}
		} else {
			body = body[n:]
		}
	}
	return append(out, 0), nil
}
