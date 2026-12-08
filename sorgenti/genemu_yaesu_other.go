//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.14: radio Yaesu simulate per le prove.

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// FT-4X / FT-65 (cavo SCU-35): ogni byte ricevuto torna indietro come eco
type ft4Emu struct {
	mu      sync.Mutex
	img     []byte
	id      []byte // 16 byte, l'ultimo è il sottotipo
	writes  int
	noEcho  bool // cavo senza eco
	badSum  int  // prime letture con la somma di controllo sbagliata
	program bool
}

func (ft4Fam) emu(m *genModel, img []byte) genEmu {
	o := ft4o(m)
	id := make([]byte, 16)
	copy(id, o.id)
	copy(id[9:], "V100")
	if o.sub3 {
		id[15] = 3
	}
	mem := make([]byte, ft4Size)
	copy(mem, img)
	return &ft4Emu{img: mem, id: id}
}

func (e *ft4Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft4Emu) serve(p Port) error {
	get := func(n int) ([]byte, error) {
		b, err := emuRead(p, n)
		if err == nil && !e.noEcho {
			p.Write(b)
		}
		return b, err
	}
	for {
		c, err := get(1)
		if err != nil {
			return nil
		}
		switch c[0] {
		case 'P':
			r, err := get(6)
			if err != nil {
				return err
			}
			if string(r) != "ROGRAM" {
				return fmt.Errorf("atteso PROGRAM, ricevuto P%q", r)
			}
			e.program = true
			p.Write([]byte("QX\x06"))
		case 0x02:
			if !e.program {
				continue
			}
			p.Write(append(append([]byte{}, e.id...), 0x06))
		case 'R':
			h, err := get(3)
			if err != nil {
				return err
			}
			a := int(h[0])<<8 | int(h[1])
			if !e.program || h[2] != 16 || a+16 > len(e.img) {
				continue
			}
			e.mu.Lock()
			body := append([]byte{h[0], h[1], 16}, e.img[a:a+16]...)
			sum := ft4Sum(body)
			if e.badSum > 0 {
				e.badSum--
				sum++
			}
			e.mu.Unlock()
			out := append([]byte{'W'}, body...)
			p.Write(append(out, sum, 0x06))
		case 'W':
			b, err := get(3 + 16 + 2)
			if err != nil {
				return err
			}
			a := int(b[0])<<8 | int(b[1])
			if !e.program || b[2] != 16 || a+16 > len(e.img) || a == 0 || ft4Sum(b[:19]) != b[19] || b[20] != 0x06 {
				continue // nessuna conferma
			}
			e.mu.Lock()
			copy(e.img[a:], b[3:19])
			e.writes++
			e.mu.Unlock()
			p.Write([]byte{0x06})
		case 'E':
			r, err := get(2)
			if err != nil {
				return err
			}
			if string(r) == "ND" {
				e.program = false
				p.Write([]byte{0x06})
			}
		}
	}
}

// yaesuEmuWait (4.34): quanto la radio simulata aspetta i primi dati prima di
// mettersi a inviare. Con 300 ms la scrittura fatta da CHIRP a volte arrivava
// tardi (il programma di confronto apre il collegamento e poi carica
// l'immagine) e la prova cadeva una volta su cinque.
const yaesuEmuWait = 1500 * time.Millisecond

// FT-60: la copia parte dalla radio. Se entro poco non arriva nulla la radio
// simulata invia la sua memoria (come dopo [PTT]); se arrivano dati li riceve
// (come dopo [MONI]). Ogni byte ricevuto torna indietro come eco.
type ft60Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
	silent bool // radio non in modalità clone: non invia e non conferma
}

func (ft60Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft60Size)
	copy(mem, img)
	return &ft60Emu{img: mem}
}

func (e *ft60Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft60Emu) serve(p Port) error {
	if e.silent {
		for {
			if _, err := emuRead(p, 1); err != nil {
				return nil
			}
		}
	}
	get := func(n int) ([]byte, error) {
		b, err := emuRead(p, n)
		if err == nil {
			p.Write(b)
		}
		return b, err
	}
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, yaesuEmuWait); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio
		src := e.image()
		wait := func() error {
			b, err := get(1)
			if err != nil {
				return err
			}
			if b[0] != 0x06 {
				return fmt.Errorf("attesa la conferma, ricevuto %02X", b[0])
			}
			return nil
		}
		p.Write(src[:8])
		if err := wait(); err != nil {
			return err
		}
		for a := 8; a < len(src); a += 64 {
			end := a + 64
			if end > len(src) {
				end = len(src)
			}
			p.Write(src[a:end])
			if err := wait(); err != nil {
				return err
			}
		}
		return nil
	}
	// ricezione
	p.Write(first)
	rest, err := get(7)
	if err != nil {
		return err
	}
	buf := append(first, rest...)
	if string(buf[:5]) != "AH017" {
		return fmt.Errorf("intestazione %q", buf[:5])
	}
	p.Write([]byte{0x06})
	for len(buf) < ft60Size {
		n := 64
		if ft60Size-len(buf) < n {
			n = ft60Size - len(buf)
		}
		b, err := get(n)
		if err != nil {
			return err
		}
		buf = append(buf, b...)
		p.Write([]byte{0x06})
	}
	var sum byte
	for _, b := range buf[:0x6FC8] {
		sum += b
	}
	if sum != buf[0x6FC8] {
		return fmt.Errorf("somma di controllo errata")
	}
	e.mu.Lock()
	copy(e.img, buf)
	e.writes++
	e.mu.Unlock()
	return nil
}

// 4.15: palmari Yaesu con la copia in due blocchi (VX-3, VX-6, FT-70D, FT1D…):
// come il cavo a un filo, ogni byte ricevuto torna indietro
type yaesuEmu struct {
	mu     sync.Mutex
	o      *yaesuOpt
	img    []byte
	writes int
	silent bool // radio non in modalità clone
	noEcho bool // cavo a due fili
}

func newYaesuEmu(o *yaesuOpt, img []byte) *yaesuEmu {
	mem := make([]byte, o.size)
	copy(mem, img)
	yaesuSums(o, mem) // la radio manda sempre le somme di controllo giuste
	return &yaesuEmu{o: o, img: mem}
}

func (e *yaesuEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *yaesuEmu) serve(p Port) error {
	if e.silent {
		for {
			if _, err := emuRead(p, 1); err != nil {
				return nil
			}
		}
	}
	get := func(n int) ([]byte, error) {
		if (e.o.byteEcho || e.o.ackLast) && !e.noEcho {
			// FT-50: ogni byte torna indietro appena arriva
			var out []byte
			for len(out) < n {
				b, err := emuRead(p, 1)
				if err != nil {
					return nil, err
				}
				p.Write(b)
				out = append(out, b[0])
			}
			return out, nil
		}
		b, err := emuRead(p, n)
		if err == nil && !e.noEcho {
			p.Write(b)
		}
		return b, err
	}
	first := make([]byte, 1)
	// la radio vera parte quando si preme il tasto: qui, se entro un secondo e mezzo
	// non arriva nulla, è la radio a inviare
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio: ogni blocco tranne l'ultimo aspetta la conferma
		src := e.image()
		lens := e.o.blockLens()
		pos := 0
		for k, n := range lens {
			p.Write(src[pos : pos+n])
			pos += n
			if k == len(lens)-1 && !e.o.ackLast {
				break
			}
			b, err := get(1)
			if err != nil {
				return err
			}
			if b[0] != 0x06 {
				return fmt.Errorf("attesa la conferma, ricevuto %02X", b[0])
			}
		}
		return nil
	}
	// ricezione
	if !e.noEcho {
		p.Write(first)
	}
	rest, err := get(e.o.head - 1)
	if err != nil {
		return err
	}
	buf := append(first, rest...)
	if string(buf[:len(e.o.model)]) != e.o.model {
		return fmt.Errorf("intestazione %q", buf[:5])
	}
	p.Write([]byte{0x06})
	// blocchi intermedi, ognuno confermato
	lens := e.o.blockLens()
	for _, n := range lens[1 : len(lens)-1] {
		b, err := get(n)
		if err != nil {
			return err
		}
		buf = append(buf, b...)
		p.Write([]byte{0x06})
	}
	for len(buf) < e.o.size {
		n := e.o.chunk
		if e.o.size-len(buf) < n {
			n = e.o.size - len(buf)
		}
		b, err := get(n)
		if err != nil {
			return err
		}
		buf = append(buf, b...)
	}
	if !yaesuSumsOK(e.o, buf) {
		return fmt.Errorf("somma di controllo errata")
	}
	e.mu.Lock()
	copy(e.img, buf)
	e.writes++
	e.mu.Unlock()
	if e.o.ackLast {
		p.Write([]byte{0x06})
	}
	return nil
}

func (f ft81Fam) emu(m *genModel, img []byte) genEmu { return newYaesuEmu(ft81Clone, img) } // 4.54

func (f vxFam) emu(m *genModel, img []byte) genEmu { return newYaesuEmu(f.opt(m).clone, img) }

func (f ysfFam) emu(m *genModel, img []byte) genEmu { return newYaesuEmu(f.opt(m).clone, img) }

// 4.34: VX-170 / VX-177, FT-7800, FT-8900: come la FT-60, con modello, lunghezza
// e blocchi propri. Se entro poco non arriva nulla la radio simulata invia la
// sua memoria; se arrivano dati li riceve. Ogni byte ricevuto torna indietro.
type ftxEmu struct {
	mu     sync.Mutex
	o      *ftxOpt
	img    []byte
	writes int
	silent bool // radio non in modalità clone: non invia e non conferma
}

func (ftxFam) emu(m *genModel, img []byte) genEmu {
	o := ftxo(m)
	mem := make([]byte, o.size)
	copy(mem, img)
	return &ftxEmu{o: o, img: mem}
}

func (e *ftxEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

// blocchi: 8 byte, poi blocchi interi, poi la somma di controllo
func (e *ftxEmu) next(a int) int {
	switch {
	case a == 0:
		return 8
	case a == e.o.size-1:
		return e.o.size
	case a+e.o.blk > e.o.size-1:
		return e.o.size - 1
	}
	return a + e.o.blk
}

func (e *ftxEmu) serve(p Port) error {
	if e.silent {
		for {
			if _, err := emuRead(p, 1); err != nil {
				return nil
			}
		}
	}
	get := func(n int) ([]byte, error) {
		b, err := emuRead(p, n)
		if err == nil {
			p.Write(b)
		}
		return b, err
	}
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, yaesuEmuWait); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio
		src := e.image()
		for a := 0; a < len(src); {
			end := e.next(a)
			p.Write(src[a:end])
			b, err := get(1)
			if err != nil {
				return err
			}
			if b[0] != 0x06 {
				return fmt.Errorf("attesa la conferma, ricevuto %02X", b[0])
			}
			a = end
		}
		return nil
	}
	// ricezione
	p.Write(first)
	rest, err := get(7)
	if err != nil {
		return err
	}
	buf := append(first, rest...)
	if string(buf[:len(e.o.id)]) != e.o.id {
		return fmt.Errorf("intestazione %q", buf[:6])
	}
	p.Write([]byte{0x06})
	for len(buf) < e.o.size {
		b, err := get(e.next(len(buf)) - len(buf))
		if err != nil {
			return err
		}
		buf = append(buf, b...)
		p.Write([]byte{0x06})
	}
	if ftxSum(buf) != buf[e.o.size-1] {
		return fmt.Errorf("somma di controllo errata")
	}
	e.mu.Lock()
	copy(e.img, buf)
	e.writes++
	e.mu.Unlock()
	return nil
}

// 4.37: VX-5, VX-7, FT-50 (copia in più blocchi confermati) e VX-150 (scambio
// della FT-7800)
func (f vx5Fam) emu(m *genModel, img []byte) genEmu  { return newYaesuEmu(f.yaesu(m), img) }
func (f ft18Fam) emu(m *genModel, img []byte) genEmu { return newYaesuEmu(f.yaesu(m), img) } // 4.53
func (f vx7Fam) emu(m *genModel, img []byte) genEmu  { return newYaesuEmu(f.yaesu(m), img) }
func (f ft50Fam) emu(m *genModel, img []byte) genEmu { return newYaesuEmu(f.yaesu(m), img) }

func (vx150Fam) emu(m *genModel, img []byte) genEmu {
	o := m.Opt.(*ftxOpt)
	mem := make([]byte, o.size)
	copy(mem, img)
	// la radio manda sempre la somma di controllo giusta (quella dell'immagine
	// di prova di CHIRP non lo è: CHIRP in lettura non la controlla)
	mem[o.size-1] = ftxSum(mem)
	return &ftxEmu{o: o, img: mem}
}

// ---------------------------------------------------------------- FT-2800M (4.54)

// ft28Emu: Yaesu FT-2800M. Se entro un secondo e mezzo non arriva nulla è la
// radio a inviare (blocco del sottotipo, poi 240 blocchi da 38 byte, ognuno dopo
// la conferma); altrimenti riceve. Ogni byte ricevuto torna indietro come eco.
type ft28Emu struct {
	mu   sync.Mutex
	img  []byte
	id   []byte // blocco del sottotipo che la radio dichiara
	gotI []byte // blocco del sottotipo ricevuto in scrittura
	done bool   // chiusura ricevuta
}

func (f ft28Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft28Size)
	copy(mem, img)
	return &ft28Emu{img: mem, id: ft28Known[0]}
}

func (e *ft28Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft28Emu) serve(p Port) error {
	get := func(n int) ([]byte, error) {
		var out []byte
		for len(out) < n {
			b, err := emuRead(p, 1)
			if err != nil {
				return nil, err
			}
			p.Write(b)
			out = append(out, b[0])
		}
		return out, nil
	}
	ack := func() error {
		b, err := get(3)
		if err != nil {
			return err
		}
		if string(b) != string(ft28Ack) {
			return fmt.Errorf("attesa la conferma, ricevuto % X", b)
		}
		return nil
	}
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		// invio
		src := e.image()
		p.Write(e.id)
		if err := ack(); err != nil {
			return err
		}
		for blk := 0; blk < ft28Size/32; blk++ {
			d := append([]byte{0x0C, 0x03, 0x00, 0x00, byte(blk)}, src[blk*32:blk*32+32]...)
			p.Write(append(d, ft28Sum(d)))
			if err := ack(); err != nil {
				return err
			}
		}
		p.Write(ft28Trailer)
		return nil
	}
	// ricezione
	p.Write(first)
	rest, err := get(7)
	if err != nil {
		return err
	}
	id := append(first, rest...)
	if !ft28IDOK(id) {
		return fmt.Errorf("blocco del sottotipo non valido: % X", id)
	}
	e.mu.Lock()
	e.gotI = id
	e.mu.Unlock()
	p.Write(ft28Ack)
	for blk := 0; ; blk++ {
		h, err := get(2)
		if err != nil {
			return err
		}
		if h[1] == 0x02 { // chiusura
			t, err := get(6)
			if err != nil {
				return err
			}
			if string(append(h, t...)) != string(ft28Trailer) {
				return fmt.Errorf("chiusura non valida")
			}
			e.mu.Lock()
			e.done = true
			e.mu.Unlock()
			return nil
		}
		b, err := get(36)
		if err != nil {
			return err
		}
		d := append(h, b...)
		if d[0] != 0x0C || d[1] != 0x03 || int(d[4]) != blk || blk >= ft28Size/32 || ft28Sum(d[:37]) != d[37] {
			return fmt.Errorf("blocco %d non valido", blk)
		}
		e.mu.Lock()
		copy(e.img[blk*32:], d[5:37])
		e.mu.Unlock()
		p.Write(ft28Ack)
	}
}

// ---------------------------------------------------------------- FT-2900 / FT-1900 (4.54)

// ft29Emu: Yaesu FT-2900 / FT-1900. Se entro un secondo e mezzo non arriva
// nulla è la radio a inviare (blocco della versione, conferma, 8000 byte e la
// somma); altrimenti riceve. Ogni byte ricevuto torna indietro come eco.
type ft29Emu struct {
	mu   sync.Mutex
	img  []byte
	id   []byte // blocco della versione della radio (accetta solo il suo)
	done bool   // scrittura completa, con la somma giusta
}

func (f ft29Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft29Size)
	copy(mem, img)
	return &ft29Emu{img: mem, id: ft29IDs[0]}
}

func (e *ft29Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft29Emu) serve(p Port) error {
	get := func(n int) ([]byte, error) {
		var out []byte
		for len(out) < n {
			b, err := emuRead(p, 1)
			if err != nil {
				return nil, err
			}
			p.Write(b)
			out = append(out, b[0])
		}
		return out, nil
	}
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		src := e.image()
		p.Write(e.id)
		if b, err := get(1); err != nil || b[0] != 0x06 {
			return fmt.Errorf("attesa la conferma")
		}
		p.Write(src)
		p.Write([]byte{ft28Sum(e.id) + ft28Sum(src)})
		return nil
	}
	p.Write(first)
	rest, err := get(9)
	if err != nil {
		return err
	}
	if id := append(first, rest...); string(id) != string(e.id) {
		return nil // un'altra versione: la radio non conferma
	}
	p.Write([]byte{0x06})
	buf, err := get(ft29Size + 1)
	if err != nil {
		return err
	}
	if buf[ft29Size] != ft28Sum(e.id)+ft28Sum(buf[:ft29Size]) {
		return fmt.Errorf("somma di controllo errata")
	}
	e.mu.Lock()
	copy(e.img, buf[:ft29Size])
	e.done = true
	e.mu.Unlock()
	return nil
}

// ---------------------------------------------------------------- FT-90R (4.54)

// ft90Emu: Yaesu FT-90R. Se entro un secondo e mezzo non arriva nulla è la radio
// a inviare (21 blocchi: numero, dati, somma; ognuno aspetta la conferma);
// altrimenti riceve. Ogni byte ricevuto torna indietro come eco.
type ft90Emu struct {
	mu     sync.Mutex
	img    []byte
	writes int
}

func (f ft90Fam) emu(m *genModel, img []byte) genEmu {
	mem := make([]byte, ft90Size)
	copy(mem, img)
	return &ft90Emu{img: mem}
}

func (e *ft90Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *ft90Emu) serve(p Port) error {
	get := func(n int) ([]byte, error) {
		var out []byte
		for len(out) < n {
			b, err := emuRead(p, 1)
			if err != nil {
				return nil, err
			}
			p.Write(b)
			out = append(out, b[0])
		}
		return out, nil
	}
	first := make([]byte, 1)
	if err := p.ReadFull(context.Background(), first, 1500*time.Millisecond); err != nil {
		if err != errTimeout {
			return nil
		}
		src, pos := e.image(), 0
		for k, n := range ft90Blocks {
			d := append([]byte{byte(k)}, src[pos:pos+n]...)
			p.Write(append(d, ft28Sum(src[pos:pos+n])))
			pos += n
			if b, err := get(1); err != nil || b[0] != 0x06 {
				return fmt.Errorf("attesa la conferma del blocco %d", k)
			}
		}
		return nil
	}
	p.Write(first)
	buf := make([]byte, 0, ft90Size)
	for k, n := range ft90Blocks {
		num := first
		if k > 0 {
			var err error
			if num, err = get(1); err != nil {
				return err
			}
		}
		d, err := get(n + 1)
		if err != nil {
			return err
		}
		if int(num[0]) != k || ft28Sum(d[:n]) != d[n] {
			return fmt.Errorf("blocco %d non valido", k)
		}
		buf = append(buf, d[:n]...)
		p.Write([]byte{0x06})
	}
	e.mu.Lock()
	copy(e.img, buf)
	e.writes++
	e.mu.Unlock()
	return nil
}
