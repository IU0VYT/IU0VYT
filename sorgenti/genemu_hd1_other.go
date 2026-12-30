// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: Ailunce HD1 simulata, costruita dalla scheda dei fatti e non dal driver.
// Tiene per intero i due spazi di indirizzi (piccolo: 64 KiB; grande: pagine da
// 1024 byte, quelle dalla 1B00 alla 22FF) e controlla ogni trama: forma,
// lunghezze ammesse, ordine della sessione di scrittura (ora, tre letture, poi le
// trame), verso delle risposte. Dopo «END» manda un testo di avvio e, se chiesto,
// resta sorda alle prime richieste della sessione successiva. La memoria di prova
// è inventata.
// In modo HD2 (dalla stessa scheda): le trame valgono solo dopo «SLC7000», che deve
// essere il primo messaggio dopo un riavvio (altrimenti la radio resta sorda fino al
// riavvio successivo); «GetVer» dà il nome del firmware; ogni lettura deve portare il
// suo b5; la scrittura accetta alla fine i dati dell'apparato (comando 0E).

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
)

const (
	hd1EmuPage0 = 0x1B00
	hd1EmuPages = 0x800
)

type hd1Emu struct {
	mu     sync.Mutex
	small  []byte
	bulk   []byte
	info   []byte
	model  string
	deaf   int  // richieste ignorate all'inizio della prossima sessione
	failAt int  // trama di scrittura (da 1) che la radio non conferma; 0 = mai
	noEcho bool // non ripete la trama dell'ora
	// registro
	log    []string // «R», «W», «E» (END) nell'ordine
	b4     []byte   // b4 delle trame di scrittura dell'ultima sessione
	wrAddr []string // comando e indirizzo delle trame di scrittura dell'ultima sessione
	stamp  []byte
	// HD2
	hd2    bool
	fw     string
	fresh  bool           // appena riavviata: nessun messaggio ricevuto
	prog   bool           // in programmazione (dopo «SLC7000»)
	dead   bool           // sorda fino al prossimo riavvio
	extra  map[int][]byte // pagine fuori dal blocco 1B00-22FF
	wrInfo []byte         // dati dell'apparato scritti con il comando 0E
}

type hd1EmuChan struct {
	slot       int
	name       string
	rx, tx     uint32 // in decine di Hz
	a1, a9     byte
	rtone, ttn uint16
	dig        bool
}

func hd1EmuBCD(b []byte, v uint32) {
	for k := range b {
		b[k] = byte(v%10) | byte(v/10%10)<<4
		v /= 100
	}
}

func (e *hd1Emu) page(n int) []byte {
	if n >= hd1EmuPage0 && n < hd1EmuPage0+hd1EmuPages {
		return e.bulk[(n-hd1EmuPage0)*1024:][:1024]
	}
	if e.extra == nil {
		e.extra = map[int][]byte{}
	}
	if e.extra[n] == nil {
		e.extra[n] = bytes.Repeat([]byte{0xFF}, 1024)
	}
	return e.extra[n]
}

// pageOK: pagine che la radio accetta
func (e *hd1Emu) pageOK(n int) bool {
	return n >= hd1EmuPage0 && n < hd1EmuPage0+hd1EmuPages || e.hd2 && (n >= 0x4000 && n < 0x4004 || n >= 0x4280 && n < 0x4284)
}

// hd2EmuTag: b5 atteso in una richiesta di lettura della HD2 (dalla scheda)
func hd2EmuTag(cmd byte, addr, n int) byte {
	if cmd == 0x31 {
		return byte(0xFF - 0x15 - (addr-0x88)/256)
	}
	return byte(0xFF - 0x10 - addr/256 - (addr%256+n-1)/128)
}

func (e *hd1Emu) chanRow(slot int) []byte {
	return e.bulk[(0x1BCC-hd1EmuPage0)*1024+slot*176:][:176]
}

func (e *hd1Emu) putChan(c hd1EmuChan) {
	r := e.chanRow(c.slot)
	copy(r, make([]byte, 176))
	for k := 0; k < 0x84; k++ {
		r[k] = 0xFF
	}
	copy(r[0x84:0x92], c.name)
	hd1EmuBCD(r[0x94:0x98], c.rx)
	hd1EmuBCD(r[0x98:0x9C], c.tx)
	r[0xA1], r[0xA9] = c.a1, c.a9
	r[0xA3] = 5
	binary.LittleEndian.PutUint16(r[0xA4:], c.rtone)
	binary.LittleEndian.PutUint16(r[0xA6:], c.ttn)
	r[0xAA], r[0xAB] = 0x10, 0x60
	if c.dig {
		// dati da conservare: un membro, contatto 2, codice colore 7 e slot 2, ID 3
		binary.LittleEndian.PutUint32(r[0:], 100000)
		binary.LittleEndian.PutUint32(r[0x9C:], 100002)
		r[0xAA], r[0xAB] = 0x71, 0x83
	}
	e.small[0x2000+c.slot/8] &^= 1 << (c.slot % 8)
	if c.a1&1 != 0 {
		e.small[0x2177+c.slot/8] &^= 1 << (c.slot % 8)
	}
}

// newHd1Emu: radio con cinque canali (posizioni 1, 2, 3, 10 e 3000), due zone,
// tre contatti e impostazioni qualsiasi da ritrovare uguali
func newHd1Emu() *hd1Emu {
	e := &hd1Emu{small: bytes.Repeat([]byte{0xFF}, 0x10000), bulk: bytes.Repeat([]byte{0xFF}, hd1EmuPages*1024),
		model: "IHD8580", fresh: true}
	e.info = []byte{0x36, 0x01, 0x74, 0x01, 0x00, 0x04, 0x80, 0x04, 0, 0, 0, 0, 0, 0, 0, 0}
	copy(e.small[0xE800:], e.model)
	e.small[0xE807] = 0
	for k := 0; k < 0x180; k++ { // VFO: valori qualsiasi
		e.small[k] = byte(k * 7)
	}
	for k := 0x2900; k < 0x4280; k++ { // impostazioni e ID
		e.small[k] = byte(k*13 + 5)
	}
	for k := 0x5000; k < 0x5A00; k++ {
		e.small[k] = byte(k * 3)
	}
	copy(e.small[0xE000:], "20261230 prova")
	// aree fuori da quelle che il programma legge: non devono cambiare mai
	copy(e.small[0x6000:], "TARATURA")
	copy(e.page(0x1B00), "FUORI AREA")
	copy(e.page(0x1E03), "PAGINA 1E03")
	for _, c := range []hd1EmuChan{
		{0, "PONTE VHF", 14560000, 14500000, 0x80 | 0x20 | 2<<2 | 1, 0x00, 0x0885, 0x0885, false},
		{1, "DIRETTA", 14550000, 14550000, 0<<2 | 0, 0x40, 0xFFFF, 0xFFFF, false},
		{2, "DMR UHF", 43010000, 43510000, 0x80 | 0x40 | 0x10 | 1<<2 | 1, 0x80, 0xFFFF, 0xFFFF, true},
		{9, "DCS", 43350000, 43350000, 2<<2 | 1, 0x00, 0x8023, 0xC754, false},
		{2999, "ULTIMO CANALE!", 44600625, 44600625, 0<<2 | 1, 0x00, 0xFFFF, 0x1000, false},
	} {
		e.putChan(c)
	}
	// contatti
	for k, name := range []string{"Mondo", "Italia", "Locale"} {
		r := e.bulk[(0x1B84-hd1EmuPage0)*1024+k*0x48:][:0x48]
		copy(r, make([]byte, 0x45))
		binary.LittleEndian.PutUint32(r, uint32(91+k))
		r[4] = 4
		copy(r[5:], name)
		p := (0x1BCA-hd1EmuPage0)*1024 + 0x140
		e.bulk[p+k/8] &^= 1 << (k % 8)
	}
	// zone: la prima con i canali 1, 3 e 10; la seconda con il 3 e il 3000
	for z, list := range [][]uint16{{0, 2, 9}, {2, 2999}} {
		r := e.bulk[(0x2200-hd1EmuPage0)*1024+z*0x91:][:0x91]
		r[0] = byte(len(list))
		for k, v := range list {
			binary.LittleEndian.PutUint16(r[1+2*k:], v)
		}
		copy(r[0x81:], make([]byte, 16))
		copy(r[0x81:], fmt.Sprintf("Zona %d", z+1))
	}
	return e
}

// le aree della nostra immagine, scritte qui per esteso (dalla scheda)
var hd1EmuSmall = [][2]int{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x1980}, {0x5000, 0xA00}, {0xE000, 0x40}, {0xE800, 8}}
var hd1EmuBulk = [][2]int{{0x1B84, 0x24C}, {0x1DF8, 0x0B}, {0x21D8, 0x50}}

// e quelle della HD2
var hd2EmuSmall = [][2]int{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x3280}, {0xE000, 0x40}, {0xE800, 8}}
var hd2EmuBulk = [][2]int{{0x1B84, 0x24C}, {0x1DF8, 0x0C}, {0x21D8, 0x50}, {0x4000, 1}, {0x4280, 3}}

func (e *hd1Emu) areas() (string, [][2]int, [][2]int) {
	if e.hd2 {
		return "AILHD2\x01", hd2EmuSmall, hd2EmuBulk
	}
	return "AILHD1\x01", hd1EmuSmall, hd1EmuBulk
}

// newHd2Emu: la stessa memoria di prova in una HD2 (nomi al massimo di 12 caratteri,
// due byte propri della HD2 dopo il nome, una zona nella posizione 256, pagine in più)
func newHd2Emu() *hd1Emu {
	e := newHd1Emu()
	e.hd2, e.fw = true, "HD-GPS-HD2PA-C7000-V2.1.3-GPS.bin"
	for k := 0x4280; k < 0x5B80; k++ {
		e.small[k] = byte(k*5 + 1)
	}
	r := e.chanRow(2999)
	copy(r[0x84:0x92], make([]byte, 14))
	copy(r[0x84:], "ULTIMO CAN.!")
	e.chanRow(0)[0x90], e.chanRow(0)[0x91] = 0x5A, 0xA5
	z := e.bulk[(0x2200-hd1EmuPage0)*1024+255*0x91:][:0x91]
	z[0] = 1
	binary.LittleEndian.PutUint16(z[1:], 2)
	copy(z[0x81:], make([]byte, 16))
	copy(z[0x81:], "Zona 256")
	copy(e.page(0x4000), "PAGINA 4000")
	copy(e.page(0x4282), "PAGINA 4282")
	copy(e.page(0x1E03), "MESSAGGI")
	return e
}

func (f hd1Fam) emu(m *genModel, img []byte) genEmu {
	e := newHd1Emu()
	if m.ID == "rt-hd2" {
		e = newHd2Emu()
	}
	magic, small, bulk := e.areas()
	if len(img) > 8 && bytes.HasPrefix(img, []byte(magic)) && img[7] == 1 {
		p := 16
		copy(e.info, img[p:p+16])
		p += 16
		for _, a := range small {
			copy(e.small[a[0]:a[0]+a[1]], img[p:])
			p += a[1]
		}
		for _, a := range bulk {
			for k := 0; k < a[1]; k++ {
				copy(e.page(a[0]+k), img[p:p+1024])
				p += 1024
			}
		}
	}
	return e
}

func (e *hd1Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	magic, small, bulk := e.areas()
	img := append([]byte(magic+"\x01"), make([]byte, 8)...)
	img = append(img, e.info...)
	for _, a := range small {
		img = append(img, e.small[a[0]:a[0]+a[1]]...)
	}
	for _, a := range bulk {
		for k := 0; k < a[1]; k++ {
			img = append(img, e.page(a[0]+k)...)
		}
	}
	return img
}

func (e *hd1Emu) note(s string) {
	e.mu.Lock()
	e.log = append(e.log, s)
	e.mu.Unlock()
}

// serve: una sessione, fino a «END» o alla chiusura della porta
func (e *hd1Emu) serve(p Port) error {
	e.mu.Lock()
	deaf := e.deaf
	e.deaf = 0
	e.mu.Unlock()
	stage := 0 // scrittura: 0 niente, 1 ora ricevuta, 2 dati apparato, 3 sigla, 4 impostazioni lette
	frames := 0
	readNoted := false
	for {
		first, err := emuRead(p, 1)
		if err != nil {
			return err
		}
		if first[0] == 'E' {
			rest, err := emuRead(p, 2)
			if err != nil {
				return err
			}
			if string(rest) != "ND" {
				return fmt.Errorf("chiusura non valida")
			}
			e.note("E")
			e.mu.Lock()
			e.fresh, e.prog, e.dead = true, false, false
			e.mu.Unlock()
			stage, frames, readNoted = 0, 0, false
			p.Write([]byte("\r\nAilunce boot v1.0\r\n"))
			continue
		}
		if e.hd2 && (first[0] == 'S' || first[0] == 'G') {
			n := 6
			if first[0] == 'G' {
				n = 5
			}
			rest, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			dead, fresh, prog := e.dead, e.fresh, e.prog
			e.fresh = false
			switch word := string(first) + string(rest); {
			case dead:
			case word == "SLC7000" && fresh:
				e.prog = true
				p.Write([]byte("BJDR380"))
			case word == "SLC7000":
				e.dead = true
			case word == "GetVer" && prog && stage == 0 && !readNoted:
				p.Write(append([]byte(e.fw), make([]byte, 35-len(e.fw))...))
			default:
				e.mu.Unlock()
				return fmt.Errorf("messaggio non previsto: %q", word)
			}
			e.mu.Unlock()
			continue
		}
		if first[0] != 0x68 {
			return fmt.Errorf("trama che non comincia con 68: %02X", first[0])
		}
		h, err := emuRead(p, 2)
		if err != nil {
			return err
		}
		if h[0] == 0x0F && h[1] == 0x05 { // trama dell'ora
			rest, err := emuRead(p, 13)
			if err != nil {
				return err
			}
			if rest[12] != 0x10 {
				return fmt.Errorf("trama dell'ora senza 10 finale")
			}
			if deaf > 0 {
				deaf--
				continue
			}
			e.mu.Lock()
			e.stamp = append([]byte{}, rest[:12]...)
			e.b4, e.wrAddr = nil, nil
			e.mu.Unlock()
			stage, frames = 1, 0
			if !e.noEcho {
				p.Write(append([]byte{0x68, 0x0F, 0x05}, rest...))
			}
			continue
		}
		rest, err := emuRead(p, 7)
		if err != nil {
			return err
		}
		cmd, dir, b4, b5 := h[0], h[1], rest[1], rest[2]
		n := int(binary.LittleEndian.Uint16(rest[3:]))
		addr := int(binary.LittleEndian.Uint16(rest[5:]))
		if rest[0] != 0x01 {
			return fmt.Errorf("quarto byte %02X invece di 01", rest[0])
		}
		head := append([]byte{0x68, cmd, dir}, rest...)
		switch dir {
		case 0: // lettura
			end, err := emuRead(p, 1)
			if err != nil {
				return err
			}
			if end[0] != 0x10 {
				return fmt.Errorf("richiesta di lettura senza 10 finale")
			}
			if deaf > 0 {
				deaf--
				continue
			}
			if e.hd2 {
				e.mu.Lock()
				dead, prog := e.dead, e.prog
				e.fresh = false
				e.mu.Unlock()
				if dead {
					continue
				}
				if !prog {
					return fmt.Errorf("HD2: trama prima dell'avvio della programmazione")
				}
				if b5 != hd2EmuTag(cmd, addr, n) {
					return fmt.Errorf("HD2: lettura %02X %04X con b5 %02X, atteso %02X", cmd, addr, b5, hd2EmuTag(cmd, addr, n))
				}
			}
			var data []byte
			e.mu.Lock()
			switch {
			case cmd == 0x0D && n == 16 && addr == 0:
				data = append(data, e.info...)
				if stage == 1 {
					stage = 2
				}
			case cmd == 0x0F && n >= 1 && n <= 128 && addr+n <= 0x10000:
				data = append(data, e.small[addr:addr+n]...)
				if stage == 2 && addr == 0xE800 {
					stage = 3
				} else if stage == 3 && addr == 0x2950 && n == 0x40 {
					stage = 4
				}
			case cmd == 0x31 && n == 1024 && e.pageOK(addr):
				data = append(data, e.page(addr)...)
				head[2] = 2
			}
			e.mu.Unlock()
			if data == nil {
				return fmt.Errorf("lettura non ammessa: comando %02X, %d byte a %04X", cmd, n, addr)
			}
			if !readNoted && stage == 0 {
				readNoted = true
				e.note("R")
			}
			p.Write(append(append(head, data...), 0x10))
		case 1: // scrittura
			data, err := emuRead(p, n+1)
			if err != nil {
				return err
			}
			if data[n] != 0x10 {
				return fmt.Errorf("trama di scrittura senza 10 finale")
			}
			if stage != 4 {
				return fmt.Errorf("scrittura senza l'avvio previsto (passo %d)", stage)
			}
			if e.hd2 && !e.prog {
				return fmt.Errorf("HD2: scrittura prima dell'avvio della programmazione")
			}
			frames++
			e.mu.Lock()
			e.b4 = append(e.b4, b4)
			e.wrAddr = append(e.wrAddr, fmt.Sprintf("%02X:%04X", cmd, addr))
			fail := e.failAt == frames
			e.mu.Unlock()
			if fail {
				continue
			}
			e.mu.Lock()
			ok := false
			switch {
			case cmd == 0x0F && n == 128 && b5 == 0 && addr+n <= 0x10000:
				copy(e.small[addr:], data[:n])
				ok = true
			case cmd == 0x31 && n == 4096 && b5 == 0x31 && e.pageOK(addr) && e.pageOK(addr+3):
				for k := 0; k < 4; k++ {
					copy(e.page(addr+k), data[k*1024:])
				}
				head[2] = 2
				ok = true
			case e.hd2 && cmd == 0x0E && n == 16 && addr == 0 && b4 == 0x64 && b5 == 0x60:
				e.wrInfo = append([]byte{}, data[:n]...)
				copy(e.info, data[:n])
				ok = true
			}
			e.mu.Unlock()
			if !ok {
				return fmt.Errorf("scrittura non ammessa: comando %02X, %d byte a %04X, b5 %02X", cmd, n, addr, b5)
			}
			if frames == 1 {
				e.note("W")
			}
			p.Write(append(head, 0x10))
		default:
			return fmt.Errorf("verso %02X non previsto", dir)
		}
	}
}
