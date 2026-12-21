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
	"bytes"
	"crypto/sha256"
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
	// 4.66: zone (record da 26 byte, nell'ordine); noZones = firmware che rifiuta la richiesta
	zones    [][]byte
	noZones  bool
	zwritten []int
	zdeleted []int
	// 4.71: posizione dei canali (8 byte per indice); noPos = firmware che rifiuta la richiesta
	pos      map[int][]byte
	noPos    bool
	pwritten []int
	pcleared []int
	posAsked []int // quanti canali chiede ogni richiesta di lettura delle posizioni
	// 4.66: modulo SSB. ssbKnown = impronta del solo modulo che la radio accetta
	// (nil = firmware senza il comando); ssb = modulo conservato; ssbAsm = in arrivo
	ssbKnown []byte
	ssb      []byte
	ssbAsm   []byte
	ssbWant  []byte
	ssbBegun int
	// 4.51: memoria esterna per la lettura e la scrittura diretta (0x61 / 0x62),
	// costruita dalla scheda: zone vietate rifiutate, la programmazione può solo
	// spegnere bit, il primo comando di scrittura lascia i dati «a metà» (255)
	// finché non arriva il segno finale
	chip           []byte
	layOwn, layFnd byte
	build          byte  // 4.62: tipo di compilazione nella risposta al saluto (0x40 = non ufficiale)
	eraseBusy      int   // risposte «occupato» dopo ogni cancellazione
	pending        int   // «occupato» ancora da dare
	refused        []int // indirizzi rifiutati
	stamps         int
	parts          [][2]byte
	// 4.51: record delle impostazioni (nil = la radio non lo dà: risponde «argomento sbagliato»)
	set          []byte
	setAsm       []byte
	setWrite     int // record completi ricevuti
	spoilProgram int // il comando di programmazione numero N scrive un byte sbagliato
	dropProgram  int // dal comando di programmazione numero N (1 = il primo) la radio non risponde più
	programs     int
}

func (e *ferEmu) rawOK(addr, n int) bool {
	if addr < 0 || n <= 0 || addr+n > 0x300000 {
		return false
	}
	return addr+n <= 0x00F000 || addr >= 0x010000
}

// raw: comandi 0x61 e 0x62; stato e dati della risposta (silent = nessuna risposta)
func (e *ferEmu) raw(typ byte, d []byte) (status byte, out []byte, silent bool) {
	le := binary.LittleEndian
	if e.chip == nil {
		e.chip = make([]byte, 0x400000)
		for i := range e.chip {
			e.chip[i] = 0xFF
		}
	}
	if len(d) < 1 {
		return 3, nil, false
	}
	if e.pending > 0 {
		e.pending--
		return 7, nil, false
	}
	moving := func() {
		if e.layFnd != ferLayoutMoving {
			e.layFnd = ferLayoutMoving
			rec := make([]byte, 16)
			le.PutUint32(rec, 0x564D5246)
			le.PutUint16(rec[4:], uint16(e.layOwn))
			le.PutUint32(rec[12:], ferEmuCRC32(rec[:12]))
			copy(e.chip[0x00E000:], rec)
		}
	}
	if typ == 0x61 {
		switch {
		case d[0] == 0 && len(d) == 6:
			a, n := int(le.Uint32(d[1:])), int(d[5])
			if n > 232 || !e.rawOK(a, n) {
				e.refused = append(e.refused, a)
				return 4, nil, false
			}
			return 0, append([]byte{}, e.chip[a:a+n]...), false
		case d[0] == 1 && len(d) == 9:
			a, n := int(le.Uint32(d[1:])), int(le.Uint32(d[5:]))
			if !e.rawOK(a, n) {
				e.refused = append(e.refused, a)
				return 4, nil, false
			}
			out := make([]byte, 4)
			le.PutUint32(out, ferEmuCRC32(e.chip[a:a+n]))
			return 0, out, false
		}
		return 3, nil, false
	}
	switch {
	case d[0] == 3 && len(d) == 3:
		e.parts = append(e.parts, [2]byte{d[1], d[2]})
		return 0, nil, false
	case d[0] == 0 && len(d) == 5:
		a := int(le.Uint32(d[1:]))
		if a%4096 != 0 || !e.rawOK(a, 4096) {
			e.refused = append(e.refused, a)
			return 4, nil, false
		}
		moving()
		for i := a; i < a+4096; i++ {
			e.chip[i] = 0xFF
		}
		e.pending = e.eraseBusy
		return 0, nil, false
	case d[0] == 1 && len(d) > 5 && len(d) <= 5+64:
		a, data := int(le.Uint32(d[1:])), d[5:]
		if !e.rawOK(a, len(data)) || a/256 != (a+len(data)-1)/256 {
			e.refused = append(e.refused, a)
			return 4, nil, false
		}
		e.programs++
		if e.dropProgram > 0 && e.programs >= e.dropProgram {
			return 0, nil, true
		}
		moving()
		for i, b := range data {
			e.chip[a+i] &= b
		}
		if e.spoilProgram == e.programs {
			e.chip[a] &= 0x0F
		}
		return 0, nil, false
	case d[0] == 2 && len(d) == 3:
		if byte(le.Uint16(d[1:])) != e.layOwn {
			return 3, nil, false
		}
		for i := 0x00E000; i < 0x00F000; i++ {
			e.chip[i] = 0xFF
		}
		e.layFnd = e.layOwn
		e.stamps++
		return 0, nil, false
	}
	return 3, nil, false
}

func ferEmuCRC32(b []byte) uint32 {
	crc := ^uint32(0)
	for _, x := range b {
		crc ^= uint32(x)
		for k := 0; k < 8; k++ {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0xEDB88320
			} else {
				crc >>= 1
			}
		}
	}
	return ^crc
}

func (ferFam) emu(m *genModel, img []byte) genEmu {
	e := &ferEmu{chans: map[int][]byte{}, pos: map[int][]byte{}, proto: 1}
	f := ferFam{}
	if ferIsHiram(m) {
		e.build = ferUnofficial // 4.65: la radio simulata della scheda Hiram risponde come un firmware derivato
	}
	if f.Match(m, img) {
		for i := 0; i < ferMaxChan; i++ {
			if s := f.slot(img, i); s[0] == 1 {
				e.chans[i] = append([]byte{}, s[1:]...)
			}
		}
		if n, ok := ferZoneCount(img); ok {
			for z := 0; z < n; z++ {
				e.zones = append(e.zones, append([]byte{}, ferZoneRec(img, z)...))
			}
		}
		if ferHasPos(img) { // 4.71
			for i := range e.chans {
				if p := ferPosRec(img, i); p[0] == 1 {
					e.pos[i] = append([]byte{}, p[1:]...)
				}
			}
		}
	}
	return e
}

func (e *ferEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	img := ferBlank()
	if e.build&ferUnofficial != 0 {
		img[ferDerivedAt] = 1
	}
	for i, r := range e.chans {
		s := ferFam{}.slot(img, i)
		s[0] = 1
		copy(s[1:], r)
	}
	if !e.noZones {
		ferPutZones(img, append([][]byte{}, e.zones...))
	}
	ferPutPositions(img, e.pos)
	return img
}

// ferEmuPosOK (4.71): la radio accetta una posizione solo dentro il mondo:
// latitudine fino a 90° e longitudine fino a 180°, in decimilionesimi di grado
func ferEmuPosOK(r []byte) bool {
	lat := int64(int32(uint32(r[0]) | uint32(r[1])<<8 | uint32(r[2])<<16 | uint32(r[3])<<24))
	lon := int64(int32(uint32(r[4]) | uint32(r[5])<<8 | uint32(r[6])<<16 | uint32(r[7])<<24))
	return lat >= -900000000 && lat <= 900000000 && lon >= -1800000000 && lon <= 1800000000
}

// ferEmuZoneCheck: motivo del rifiuto di una zona ("" = accettata), con le
// regole della radio: nome da 1 a 16 caratteri stampabili, ripresa fino a 12,
// canali prioritari che esistono come numero
func ferEmuZoneCheck(r []byte) string {
	if len(r) != 26 {
		return "length"
	}
	n := 0
	for n < 16 && r[n] != 0 {
		if r[n] < 0x20 || r[n] > 0x7E {
			return "name"
		}
		n++
	}
	for _, c := range r[n:16] {
		if c != 0 {
			return "name"
		}
	}
	if n == 0 {
		return "name"
	}
	if r[19] > 12 {
		return "resume"
	}
	for _, at := range []int{22, 24} {
		if v := binary.LittleEndian.Uint16(r[at:]); v != 0xFFFF && v >= 4000 {
			return "priority"
		}
	}
	return ""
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
			if len(d) < 9 { // la radio vera non guarda il numero mandato dal programma
				reply(typ, seq, 3, nil)
				break
			}
			ver := "v0.9.12" // sette caratteri, come nella risposta vista sulla radio di Daniele (01 F0 01 07)
			out := []byte{e.proto, 240, 1, byte(len(ver))}
			out = append(out, ver...)
			// tipo di compilazione, capacità (un byte), disposizione usata, disposizione
			// in cui sono i dati, generazione degli elenchi (2 byte)
			if e.layOwn == 0 {
				e.layOwn, e.layFnd = 3, 3
			}
			out = append(out, e.build, 0x02, e.layOwn, e.layFnd, 1, 0)
			reply(typ, seq, 0, out)
		case 0x10: // READ: cosa, indice, posizione, quanti
			if len(d) < 6 || d[0] != 1 || d[1] != 0 || d[2] != 0 || e.set == nil {
				reply(typ, seq, 3, nil)
				break
			}
			off, n := int(binary.LittleEndian.Uint16(d[3:])), int(d[5])
			if off > len(e.set) {
				reply(typ, seq, 3, nil)
				break
			}
			n = min(n, 237, len(e.set)-off)
			out := []byte{byte(len(e.set)), byte(len(e.set) >> 8)}
			reply(typ, seq, 0, append(out, e.set[off:off+n]...))
		case 0x11: // WRITE: cosa, indice, posizione, totale, dati (i pezzi in ordine)
			if len(d) < 7 || d[0] != 1 || d[1] != 0 || d[2] != 0 || e.set == nil {
				reply(typ, seq, 3, nil)
				break
			}
			off, total := int(binary.LittleEndian.Uint16(d[3:])), int(binary.LittleEndian.Uint16(d[5:]))
			data := d[7:]
			if off == 0 {
				e.setAsm = nil
			}
			if off != len(e.setAsm) || off+len(data) > total || total > 1024 {
				reply(typ, seq, 3, nil)
				break
			}
			e.setAsm = append(e.setAsm, data...)
			if len(e.setAsm) == total {
				// come la radio: il record nuovo sopra quello vecchio (uno più corto lascia il
				// resto), valori fuori posto riportati a quelli di fabbrica, voci protette conservate
				nw := append([]byte{}, e.set...)
				copy(nw, e.setAsm)
				if nw[75] > 1 {
					nw[75] = 0
				}
				if nw[398] < 1 || nw[398] > 12 {
					nw[398] = 6
				}
				if nw[399] < 1 || nw[399] > 20 {
					nw[399] = 4
				}
				for _, at := range []int{71, 72, 73, 80, 81, 82, 83, 84, 85, 86, 87, 88, 96, 251, 375} {
					nw[at] = e.set[at]
				}
				e.set = nw
				e.setWrite++
				e.setAsm = nil
			}
			reply(typ, seq, 0, nil)
		case 0x61, 0x62: // lettura e scrittura diretta
			st, data, silent := e.raw(typ, d)
			if !silent {
				reply(typ, seq, st, data)
			}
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
			if len(d) == 5 && d[0] == 3 && !e.noZones { // 4.66: zone
				i := int(binary.LittleEndian.Uint16(d[1:]))
				end := min(i+int(binary.LittleEndian.Uint16(d[3:])), len(e.zones))
				var recs []byte
				for n := 0; i < end && n < 7; i, n = i+1, n+1 {
					recs = append(recs, byte(i), byte(i>>8), 26)
					recs = append(recs, e.zones[i]...)
				}
				first := int(binary.LittleEndian.Uint16(d[1:]))
				reply(typ, seq, 0, append([]byte{byte(max(i, first)), byte(max(i, first) >> 8)}, recs...))
				break
			}
			if len(d) == 5 && d[0] == 7 && !e.noPos { // 4.71: posizioni, solo dei canali che ne hanno una
				first := int(binary.LittleEndian.Uint16(d[1:]))
				e.posAsked = append(e.posAsked, int(binary.LittleEndian.Uint16(d[3:])))
				i, end := first, min(first+int(binary.LittleEndian.Uint16(d[3:])), 4000)
				var recs []byte
				for ; i < end; i++ {
					p, ok := e.pos[i]
					if _, used := e.chans[i]; !ok || !used {
						continue
					}
					if 2+len(recs)+3+len(p) > 240 { // il pacchetto è pieno: si riparte da qui
						break
					}
					recs = append(recs, byte(i), byte(i>>8), byte(len(p)))
					recs = append(recs, p...)
				}
				reply(typ, seq, 0, append([]byte{byte(max(i, first)), byte(max(i, first) >> 8)}, recs...))
				break
			}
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
			if len(d) >= 1 && d[0] == 3 && !e.noZones { // 4.66: zone
				applied, why := 0, ""
				for r := d[1:]; len(r) > 0 && why == ""; {
					if len(r) < 3 || len(r) < 3+int(r[2]) {
						why = "truncated"
						break
					}
					idx, n := int(binary.LittleEndian.Uint16(r)), int(r[2])
					rec := r[3 : 3+n]
					r = r[3+n:]
					if idx > len(e.zones) || idx >= 512 {
						why = "index"
					} else if why = ferEmuZoneCheck(rec); why == "" {
						if idx == len(e.zones) {
							e.zones = append(e.zones, nil)
						}
						e.zones[idx] = append([]byte{}, rec...)
						e.zwritten = append(e.zwritten, idx)
						applied++
					}
				}
				if why != "" {
					reply(typ, seq, 9, append([]byte{byte(applied)}, why...))
					break
				}
				reply(typ, seq, 0, []byte{byte(applied)})
				break
			}
			if len(d) >= 1 && d[0] == 7 && !e.noPos { // 4.71: posizioni (8 byte) o cancellazioni (0 byte)
				applied, why := 0, ""
				for r := d[1:]; len(r) > 0 && why == ""; {
					if len(r) < 3 || len(r) < 3+int(r[2]) {
						why = "truncated"
						break
					}
					idx, n := int(binary.LittleEndian.Uint16(r)), int(r[2])
					rec := r[3 : 3+n]
					r = r[3+n:]
					_, used := e.chans[idx]
					switch {
					case idx >= 4000:
						why = "index"
					case n == 0:
						if used { // senza canale non cambia niente
							delete(e.pos, idx)
							e.pcleared = append(e.pcleared, idx)
						}
						applied++
					case n != 8:
						why = "length"
					case !ferEmuPosOK(rec):
						why = "position"
					default:
						if used {
							if e.pos == nil {
								e.pos = map[int][]byte{}
							}
							e.pos[idx] = append([]byte{}, rec...)
							e.pwritten = append(e.pwritten, idx)
						}
						applied++
					}
				}
				if why != "" {
					reply(typ, seq, 9, append([]byte{byte(applied)}, why...))
					break
				}
				reply(typ, seq, 0, []byte{byte(applied)})
				break
			}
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
				why = ferEmuCheck(idx, rec)
				if z := binary.LittleEndian.Uint16(rec[min(2, len(rec)):]); why == "" && z != 0xFFFF {
					members := 0
					for k, c := range e.chans {
						if k != idx && binary.LittleEndian.Uint16(c[2:]) == z {
							members++
						}
					}
					switch {
					case int(z) >= len(e.zones):
						why = "zone: no such zone"
					case members >= 256:
						why = "zone: full"
					}
				}
				if why == "" {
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
			if len(d) == 3 && d[0] == 3 && !e.noZones { // 4.66: zona: i suoi canali restano senza zona; solo l'ultima sparisce
				z := int(binary.LittleEndian.Uint16(d[1:]))
				if z >= len(e.zones) {
					reply(typ, seq, 8, nil)
					break
				}
				for _, c := range e.chans {
					if int(binary.LittleEndian.Uint16(c[2:])) == z {
						c[2], c[3] = 0xFF, 0xFF
					}
				}
				if z == len(e.zones)-1 {
					e.zones = e.zones[:z]
				}
				e.zdeleted = append(e.zdeleted, z)
				reply(typ, seq, 0, nil)
				break
			}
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
			delete(e.pos, idx) // 4.71: con il canale va via la sua posizione
			e.deleted = append(e.deleted, idx)
			reply(typ, seq, 0, nil)
		case 0x64: // 4.66: modulo SSB
			if e.ssbKnown == nil {
				reply(typ, seq, 2, nil)
				break
			}
			switch {
			case len(d) == 1 && d[0] == 3: // controllo
				if e.ssb == nil {
					reply(typ, seq, 0, []byte{0})
					break
				}
				sum := sha256.Sum256(e.ssb)
				reply(typ, seq, 0, append([]byte{1}, sum[:]...))
			case len(d) == 37 && d[0] == 0: // inizio
				n := int(binary.LittleEndian.Uint32(d[1:]))
				if n%8 != 0 || n < 4000 || n > 60000 {
					reply(typ, seq, 3, nil)
					break
				}
				if !bytes.Equal(d[5:], e.ssbKnown) {
					reply(typ, seq, 9, []byte("ssb: not the stock patch Ferrite knows"))
					break
				}
				if sum := sha256.Sum256(e.ssb); e.ssb != nil && bytes.Equal(sum[:], d[5:]) {
					reply(typ, seq, 0, []byte{1})
					break
				}
				e.ssb, e.ssbAsm, e.ssbWant = nil, bytes.Repeat([]byte{0xFF}, n), append([]byte{}, d[5:]...)
				e.ssbBegun++
				reply(typ, seq, 0, []byte{0})
			case len(d) >= 11 && d[0] == 1 && e.ssbAsm != nil: // pezzo
				off, b := int(binary.LittleEndian.Uint16(d[1:])), d[3:]
				ok := off%8 == 0 && len(b)%8 == 0 && len(b) <= 64 && off+len(b) <= len(e.ssbAsm) && (off != 0 || b[0] == 0x15)
				for i := 0; ok && i < len(b); i += 8 {
					ok = b[i] == 0x15 || b[i] == 0x16
				}
				if !ok {
					reply(typ, seq, 3, nil)
					break
				}
				copy(e.ssbAsm[off:], b)
				reply(typ, seq, 0, nil)
			case len(d) == 1 && d[0] == 2 && e.ssbAsm != nil: // fine: conservato solo se l'impronta torna
				if sum := sha256.Sum256(e.ssbAsm); bytes.Equal(sum[:], e.ssbWant) {
					e.ssb = e.ssbAsm
				}
				e.ssbAsm = nil
				reply(typ, seq, 0, nil)
			default:
				reply(typ, seq, 3, nil)
			}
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
