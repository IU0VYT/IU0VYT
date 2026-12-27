//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: protocolli dei driver indicati in AUTORI_E_LICENZE.txt.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// ottobre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Radio simulate per i driver generici: il lato radio dei protocolli, così
// come risulta da CHIRP. Servono ai test (confronto dei byte inviati da CHIRP
// e da questo programma) e alla prova dell'interfaccia su Linux
// (GESTIONE_CANALI_EMU=1).

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"time"
)

// recPort registra i byte ricevuti dalla radio simulata (cioè inviati dal PC).
type recPort struct {
	Port
	mu  sync.Mutex
	rx  bytes.Buffer
	ops []string
}

func (r *recPort) unwrapPort() Port { return r.Port }

func (r *recPort) ReadFull(ctx context.Context, b []byte, timeout time.Duration) error {
	err := r.Port.ReadFull(ctx, b, timeout)
	if err == nil {
		r.mu.Lock()
		r.rx.Write(b)
		r.mu.Unlock()
	}
	return err
}

func (r *recPort) got() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]byte{}, r.rx.Bytes()...)
}

// radio simulata generica
type genEmu interface {
	serve(p Port) error // una sessione completa (fino alla chiusura)
	image() []byte      // memoria della radio nel formato dell'immagine
}

func emuByte(p Port) (byte, error) {
	b, err := emuRead(p, 1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

// ---------------------------------------------------------------- UV-5R

type uv5rEmu struct {
	mu      sync.Mutex
	img     []byte   // identificativo + principale + ausiliaria (formato CHIRP)
	magic   [][]byte // identificazioni accettate
	ident   []byte   // risposta al comando 0x02 (8 o 12 byte)
	aux     bool
	dropped bool // la radio "perde" il byte 0x1FCF nelle letture da 0x40
}

func newUV5REmu(m *genModel, img []byte) *uv5rEmu {
	o := uv5ro(m)
	e := &uv5rEmu{img: append([]byte{}, img...), magic: [][]byte{o.idents[0]}, ident: append([]byte{}, img[:8]...), aux: o.aux}
	if len(e.img) < uv5rFullSize && o.aux {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, uv5rFullSize-len(e.img))...)
	}
	return e
}

func (e *uv5rEmu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *uv5rEmu) memAt(addr int) []byte {
	switch {
	case addr < 0x1800:
		return e.img[8+addr:]
	case addr >= 0x1EC0 && addr < 0x2000 && e.aux:
		return e.img[0x1808+addr-0x1EC0:]
	}
	return nil
}

func (e *uv5rEmu) serve(p Port) error {
	// identificazione: 7 byte
	var got []byte
	for {
		b, err := emuByte(p)
		if err != nil {
			return err
		}
		got = append(got, b)
		if len(got) < 7 {
			continue
		}
		ok := false
		for _, m := range e.magic {
			if bytes.Equal(got[len(got)-7:], m) {
				ok = true
			}
		}
		if ok {
			break
		}
		if len(got) > 7 {
			got = got[1:]
		}
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write(e.ident)
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		switch c {
		case 'S':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			addr, size := int(h[0])<<8|int(h[1]), int(h[2])
			data := bytes.Repeat([]byte{0xFF}, size)
			e.mu.Lock()
			if src := e.memAt(addr); src != nil {
				copy(data, src)
			}
			if e.dropped && size == 0x40 && addr == 0x1FC0 {
				data = append(append(append([]byte{}, data[:15]...), 0xFF), data[15:63]...)
			}
			e.mu.Unlock()
			p.Write(append([]byte{'X', h[0], h[1], h[2]}, data...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma 0x06 attesa")
			}
			p.Write([]byte{0x06})
		case 'X':
			h, err := emuRead(p, 3)
			if err != nil {
				return err
			}
			addr, size := int(h[0])<<8|int(h[1]), int(h[2])
			d, err := emuRead(p, size)
			if err != nil {
				return err
			}
			e.mu.Lock()
			if dst := e.memAt(addr); dst != nil {
				copy(dst, d)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- UV-17Pro

type uv17Emu struct {
	mu  sync.Mutex
	m   *genModel
	img []byte
}

func (uv17Fam) emu(m *genModel, img []byte) genEmu {
	o := uv17o(m)
	e := &uv17Emu{m: m, img: append([]byte{}, img...)}
	if len(e.img) < o.total {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, o.total-len(e.img))...)
	}
	e.img = e.img[:o.total]
	return e
}

func (e *uv17Emu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

// posizione nell'immagine di un indirizzo della radio
func (e *uv17Emu) pos(addr int) int {
	o := uv17o(e.m)
	p := 0
	for k, s := range o.starts {
		if addr >= s && addr < s+o.sizes[k] {
			return p + addr - s
		}
		p += o.sizes[k]
	}
	return -1
}

func (e *uv17Emu) serve(p Port) error {
	o := uv17o(e.m)
	id, err := emuRead(p, 16)
	if err != nil {
		return err
	}
	if !bytes.Equal(id, o.idents[0]) {
		return fmt.Errorf("identificazione inattesa %q", id)
	}
	p.Write([]byte{0x06})
	for _, mg := range o.magics {
		got, err := emuRead(p, len(mg.cmd))
		if err != nil {
			return err
		}
		if !bytes.Equal(got, mg.cmd) {
			return fmt.Errorf("comando %x atteso, ricevuto %x", mg.cmd, got)
		}
		resp := bytes.Repeat([]byte{0x06}, mg.resp)
		if mg.resp > 1 {
			copy(resp, []byte("SIMULATA-"+e.m.Model))
		}
		if mg.cmd[0] == 'M' && o.modelIDs != nil {
			resp = []byte(o.modelIDs[0])
		}
		p.Write(resp)
	}
	key := []byte(btSymbols[o.encrsym])
	for {
		h, err := emuRead(p, 4)
		if err != nil {
			return nil
		}
		addr, n := int(h[1])<<8|int(h[2]), int(h[3])
		switch h[0] {
		case 'R':
			d := bytes.Repeat([]byte{0xFF}, n)
			e.mu.Lock()
			if q := e.pos(addr); q >= 0 {
				copy(d, e.img[q:])
			}
			e.mu.Unlock()
			if o.encr {
				btCrypt(d, key)
			}
			p.Write(append(append([]byte{}, h...), d...))
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			if o.encr {
				btCrypt(d, key)
			}
			e.mu.Lock()
			if q := e.pos(addr); q >= 0 {
				copy(e.img[q:q+n], d)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", h[0])
		}
	}
}

// ---------------------------------------------------------------- BaofengCommonHT (UV-9R, BF-A58…)

type bfcEmu struct {
	mu     sync.Mutex
	img    []byte // 0x2000 di memoria + identificativo
	magic  []byte
	noAck  bool
	identN int
}

func (bfcFam) emu(m *genModel, img []byte) genEmu {
	n := bfco(m).identN
	e := &bfcEmu{img: append([]byte{}, img...), magic: bfco(m).magics[0], noAck: bfco(m).noAck, identN: n}
	if len(e.img) < 0x2000+n {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, 0x2000+n-len(e.img))...)
	}
	e.img = e.img[:0x2000+n]
	if e.img[0x2000] != 0xAA || e.img[0x2000+n-1] != 0xDD {
		for k := 0; k < n; k++ {
			e.img[0x2000+k] = byte(0x30 + k)
		}
		e.img[0x2000], e.img[0x2000+n-1] = 0xAA, 0xDD
	}
	return e
}

func (e *bfcEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img[:0x2000]...)
}

func (e *bfcEmu) serve(p Port) error {
	mg, err := emuRead(p, len(e.magic))
	if err != nil {
		return err
	}
	if !bytes.Equal(mg, e.magic) {
		return fmt.Errorf("identificazione inattesa % X", mg)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write(e.img[0x2000 : 0x2000+e.identN])
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		addr, size := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'S':
			d := bytes.Repeat([]byte{0xFF}, size)
			e.mu.Lock()
			if addr < 0x2000 {
				copy(d, e.img[addr:0x2000])
			}
			e.mu.Unlock()
			p.Write(append([]byte{'X', h[0], h[1], h[2]}, d...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			if !e.noAck {
				p.Write([]byte{0x06})
			}
		case 'X':
			d, err := emuRead(p, size)
			if err != nil {
				return err
			}
			e.mu.Lock()
			if addr+size <= 0x2000 {
				copy(e.img[addr:], d)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- BF-888S

type h777Emu struct {
	mu    sync.Mutex
	m     *genModel
	img   []byte
	ident []byte
}

func (h777Fam) emu(m *genModel, img []byte) genEmu {
	o := h777o(m)
	e := &h777Emu{m: m, img: append([]byte{}, img...)}
	if len(e.img) < o.memsize {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, o.memsize-len(e.img))...)
	}
	e.img = e.img[:o.memsize]
	e.ident = append([]byte{}, o.idents[0]...)
	for len(e.ident) < 8 {
		e.ident = append(e.ident, 0xF4)
	}
	return e
}

func (e *h777Emu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *h777Emu) serve(p Port) error {
	o := h777o(e.m)
	done := false
start:
	if b, err := emuByte(p); err != nil || b != 0x02 {
		if done && err != nil {
			return nil // collegamento chiuso dopo la fine della sessione
		}
		return fmt.Errorf("0x02 atteso")
	}
	cmd, err := emuRead(p, len(o.cmd))
	// Retevis H777: risponde anche al comando della V4 provato per primo da CHIRP
	if err != nil || !(bytes.Equal(cmd, o.cmd) || (o.detect != nil && bytes.Equal(cmd, o.detect))) {
		return fmt.Errorf("comando di programmazione inatteso %q", cmd)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write(e.ident[:8])
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		if c == 0x05 && o.za758 {
			// 4.9 ZA-758: password di lettura
			p.Write([]byte("000000"))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("0x06 atteso dopo la password")
			}
			p.Write([]byte{0x06})
			continue
		}
		if c == 'E' {
			if o.endF {
				// GT-22: 'F', poi il programma ripete la presentazione
				p.Write([]byte{'F'})
			}
			// la radio torna in attesa di una nuova sessione
			done = true
			goto start
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		addr, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'R':
			d := bytes.Repeat([]byte{0xFF}, n)
			e.mu.Lock()
			if addr < len(e.img) {
				copy(d, e.img[addr:])
			}
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			p.Write([]byte{0x06})
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			if addr+n <= len(e.img) {
				copy(e.img[addr:], d)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- UV-17 (pagine numerate)

type uv17lEmu struct {
	mu    sync.Mutex
	m     *genModel
	pages map[int][]byte // indice fisico (1…) -> 4 KB
	num   map[int]byte   // indice fisico -> numero di pagina (BCD); 0xFF libera
	n     int
}

func (uv17lFam) emu(m *genModel, img []byte) genEmu {
	o := m.Opt.(*uv17lOpt)
	e := &uv17lEmu{m: m, pages: map[int][]byte{}, num: map[int]byte{}}
	e.n = (o.memsize + 0x1000 - 0x1FFF + 0xFFF) / 0x1000
	// pagine in ordine sparso (come dopo l'usura), le altre libere
	phys := []int{3, 1, 7, 2, 9, 5, 4, 11, 6, 13}
	for k := 1; k <= e.n; k++ {
		e.num[k] = 0xFF
		e.pages[k] = bytes.Repeat([]byte{0xFF}, 0x1000)
	}
	for bi, bn := range o.rblocks() {
		p := phys[bi]
		e.num[p] = byte(bn/10)<<4 | byte(bn%10)
		if (bi+1)*0x1000 <= len(img) {
			copy(e.pages[p], img[bi*0x1000:(bi+1)*0x1000])
		}
	}
	return e
}

func (e *uv17lEmu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []byte
	for _, bn := range e.m.Opt.(*uv17lOpt).rblocks() {
		for k := 1; k <= e.n; k++ {
			if e.num[k] == byte(bn/10)<<4|byte(bn%10) {
				out = append(out, e.pages[k]...)
			}
		}
	}
	return out
}

func (e *uv17lEmu) serve(p Port) error {
	o := e.m.Opt.(*uv17lOpt)
	expect := func(want []byte, resp []byte) error {
		got, err := emuRead(p, len(want))
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("atteso % X, ricevuto % X", want, got)
		}
		p.Write(resp)
		return nil
	}
	if err := expect([]byte("PSEARCH"), o.fp()); err != nil {
		return err
	}
	for _, mg := range o.mg() {
		if err := expect(mg.cmd, bytes.Repeat([]byte{0x06}, mg.resp)); err != nil {
			return err
		}
	}
	if !o.noMemsize {
		ms := make([]byte, 11)
		binary.LittleEndian.PutUint32(ms[7:], uint32(o.memsize))
		if err := expect(uv17lMemsizeCmd, ms); err != nil {
			return err
		}
	}
	for _, mg := range o.mg2() {
		if err := expect(mg.cmd, bytes.Repeat([]byte{0x06}, mg.resp)); err != nil {
			return err
		}
	}
	for {
		h, err := emuRead(p, 5)
		if err != nil {
			return nil
		}
		addr := int(h[1]) | int(h[2])<<8 | int(h[3])<<16
		n := int(h[4])
		pg, off := addr/0x1000, addr%0x1000
		switch h[0] {
		case 'R':
			e.mu.Lock()
			var d []byte
			if n == 1 && off == 0xFFF {
				// numero della pagina nell'ultimo byte della pagina stessa (come
				// _get_memory_map di CHIRP: indirizzo 0x1FFF → pagina 1, letta da 0x1000)
				d = []byte{e.num[pg]}
			} else if pd, ok := e.pages[pg]; ok {
				d = append([]byte{}, pd[off:off+n]...)
			} else {
				d = bytes.Repeat([]byte{0xFF}, n)
			}
			e.mu.Unlock()
			p.Write(append(append([]byte{}, h...), d...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			p.Write([]byte{0x06})
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			if pd, ok := e.pages[pg]; ok {
				copy(pd[off:], d)
			}
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", h[0])
		}
	}
}

// ---------------------------------------------------------------- UV-B5

type uvb5Emu struct {
	mu  sync.Mutex
	img []byte // 0x1030 (intestazione + memoria)
	th  bool   // TYT TH-350
}

func (uvb5Fam) emu(m *genModel, img []byte) genEmu {
	e := &uvb5Emu{img: append([]byte{}, img...), th: uvb5o(m).th350}
	if len(e.img) < 0x1030 {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, 0x1030-len(e.img))...)
	}
	e.img = e.img[:0x1030]
	return e
}

func (e *uvb5Emu) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img[0x30:]...)
}

func (e *uvb5Emu) serve(p Port) error {
	hello := "\x05PROGRAM"
	if e.th {
		hello = "\x05TROGRAM"
	}
	if got, err := emuRead(p, 8); err != nil || string(got) != hello {
		return fmt.Errorf("comando di programmazione atteso")
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write([]byte("HKT511\x00\x01"))
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'R':
			e.mu.Lock()
			d := append([]byte{}, e.img[0x30+a:0x30+a+n]...)
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
			if e.th {
				continue // TH-350: nessuna conferma dei blocchi letti
			}
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			p.Write([]byte{0x06})
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[0x30+a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- BF-T1

type bft1Emu struct {
	mu  sync.Mutex
	img []byte // 0x800
}

func (bft1Fam) emu(m *genModel, img []byte) genEmu {
	e := &bft1Emu{img: append([]byte{}, img...)}
	if len(e.img) < 0x800 {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, 0x800-len(e.img))...)
	}
	e.img = e.img[:0x800]
	return e
}

func (e *bft1Emu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *bft1Emu) serve(p Port) error {
	if got, err := emuRead(p, 8); err != nil || string(got) != "\x05PROGRAM" {
		return fmt.Errorf("comando di programmazione atteso")
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write([]byte(" BF9100S"))
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil || c == 0x62 {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'R':
			e.mu.Lock()
			if a+n > len(e.img) {
				// indirizzo fuori dalla memoria (richiesta del driver di un altro
				// modello, ad esempio durante l'identificazione): la radio tace
				e.mu.Unlock()
				return fmt.Errorf("indirizzo 0x%04X fuori dalla memoria", a)
			}
			d := append([]byte{}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- protocollo 'R'/'W' con conferma (BF-T8…)

type rbEmu struct {
	mu  sync.Mutex
	sp  *rbSpec
	img []byte
	// 4.47, per le prove: ident sostituisce l'identificativo mandato dalla radio;
	// ackW la conferma dei blocchi scritti (0: 06; un valore diverso da 06 e da 86 è
	// un rifiuto: il blocco non viene scritto); log tiene gli indirizzi chiesti
	ident []byte
	ackW  byte
	log   []string
}

func newRBEmu(sp *rbSpec, img []byte) *rbEmu {
	e := &rbEmu{sp: sp, img: append([]byte{}, img...)}
	if len(e.img) < sp.memsize {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, sp.memsize-len(e.img))...)
	}
	e.img = e.img[:sp.memsize]
	return e
}

func (bft8Fam) emu(m *genModel, img []byte) genEmu { return newRBEmu(bft8o(m).spec, img) }
func (t18Fam) emu(m *genModel, img []byte) genEmu  { return newRBEmu(t18o(m).spec, img) }

// 4.47: Retevis RB65 (stesso dialogo dei modelli da 8 byte della famiglia della T18)
func (rb65Fam) emu(m *genModel, img []byte) genEmu { return newRBEmu(rb65o(m).spec, img) }
func (rb65Fam) blankImg(m *genModel) []byte {
	return bytes.Repeat([]byte{0xFF}, rb65o(m).spec.memsize)
}

// chirpInvalid: canali di prova che la RB65 non può contenere (trasmissione su
// un'altra frequenza, toni diversi nei due versi)
func (f rb65Fam) chirpInvalid(m *genModel, c *Chan) bool { ok, _ := f.fit(m, c); return !ok }

// 4.47: lo stesso per RB66 e RB66P (una frequenza e un tono per canale)
func (f rb66Fam) chirpInvalid(m *genModel, c *Chan) bool { ok, _ := f.fit(m, c); return !ok }
func (rt21Fam) emu(m *genModel, img []byte) genEmu {
	// RB28B/RB628B: memoria di 0x1F0 byte letta a blocchi di 0x20 (CHIRP legge
	// anche l'ultimo blocco intero)
	sp := *rt21o(m).spec
	sp.memsize = (sp.memsize + sp.block - 1) / sp.block * sp.block
	return newRBEmu(&sp, img)
}

func (e *rbEmu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *rbEmu) serve(p Port) error {
	// rd: byte ricevuti; con i cavi che li restituiscono (echo) tornano indietro
	rd := func(n int) ([]byte, error) {
		b, err := emuRead(p, n)
		if err == nil && e.sp.echo {
			p.Write(b)
		}
		return b, err
	}
	one := func() (byte, error) {
		b, err := rd(1)
		if err != nil {
			return 0, err
		}
		return b[0], nil
	}
	if got, err := rd(len(e.sp.magic)); err != nil || !bytes.Equal(got, e.sp.magic) {
		return fmt.Errorf("comando di programmazione atteso (%q)", got)
	}
	p.Write([]byte{0x06})
	if b, err := one(); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	if e.ident != nil {
		p.Write(e.ident)
	} else if e.sp.anyID {
		p.Write([]byte("SMP558\x00\x00")) // 4.47: identificativo che il programma non controlla
	} else if e.sp.fingers != nil {
		id := append(append([]byte{}, e.sp.fingers[0]...), make([]byte, 8)...)[:8]
		p.Write(id)
	} else {
		p.Write(e.sp.finger)
	}
	if b, err := one(); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	if e.sp.enterAck != 0 {
		p.Write([]byte{e.sp.enterAck})
	} else {
		p.Write([]byte{0x06})
	}
	if e.sp.pwStep {
		// Retevis RT18: password di programmazione (6 byte, come a 0x03B0)
		if b, err := one(); err != nil || b != 0x05 {
			return fmt.Errorf("0x05 atteso")
		}
		e.mu.Lock()
		pw := append([]byte{}, e.img[0x03B0:0x03B6]...)
		e.mu.Unlock()
		p.Write(pw)
		if b, err := one(); err != nil || b != 0x06 {
			return fmt.Errorf("0x06 atteso dopo la password")
		}
		p.Write([]byte{0x06})
	}
	exit := e.sp.exitCmd()
	for {
		c, err := one()
		if err != nil || (len(exit) > 0 && c == exit[0]) {
			return nil
		}
		h, err := rd(3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		e.mu.Lock()
		e.log = append(e.log, fmt.Sprintf("%c%04X", c, a))
		e.mu.Unlock()
		switch c {
		case 'R':
			e.mu.Lock()
			if a+n > len(e.img) {
				// indirizzo fuori dalla memoria (richiesta del driver di un altro
				// modello, ad esempio durante l'identificazione): la radio tace
				e.mu.Unlock()
				return fmt.Errorf("indirizzo 0x%04X fuori dalla memoria", a)
			}
			d := append([]byte{}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
			if !e.sp.noAck && (a != 0 || !e.sp.noAckFirst) {
				if b, err := one(); err != nil || b != 0x06 {
					return fmt.Errorf("conferma attesa")
				}
				p.Write([]byte{0x06})
			}
		case 'W':
			d, err := rd(n)
			if err != nil {
				return err
			}
			if e.ackW != 0 && e.ackW != 0x06 && e.ackW != 0x86 {
				p.Write([]byte{e.ackW}) // blocco rifiutato: non si scrive
				continue
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.mu.Unlock()
			if e.ackW != 0 {
				p.Write([]byte{e.ackW})
			} else {
				p.Write([]byte{0x06})
			}
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- UV-3R (protocollo Wouxun)

type uv3rEmu struct {
	mu  sync.Mutex
	img []byte
}

func (uv3rFam) emu(m *genModel, img []byte) genEmu {
	e := &uv3rEmu{img: append([]byte{}, img...)}
	if len(e.img) < 0xE40 {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, 0xE40-len(e.img))...)
	}
	e.img = e.img[:0xE40]
	return e
}

func (e *uv3rEmu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *uv3rEmu) serve(p Port) error {
	if got, err := emuRead(p, 8); err != nil || string(got) != "\x05PROGRAM" {
		return fmt.Errorf("comando di programmazione atteso")
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write([]byte("UV3R\x00\x01\x02\x03"))
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'R':
			e.mu.Lock()
			if a+n > len(e.img) {
				// indirizzo fuori dalla memoria (richiesta del driver di un altro
				// modello, ad esempio durante l'identificazione): la radio tace
				e.mu.Unlock()
				return fmt.Errorf("indirizzo 0x%04X fuori dalla memoria", a)
			}
			d := append([]byte{}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			p.Write([]byte{0x06})
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// ---------------------------------------------------------------- BF-T20, W31E

type rt22Emu struct {
	mu  sync.Mutex
	m   *genModel
	img []byte
}

func (rt22Fam) emu(m *genModel, img []byte) genEmu {
	o := rt22o(m)
	e := &rt22Emu{m: m, img: append([]byte{}, img...)}
	if len(e.img) < o.memsize {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, o.memsize-len(e.img))...)
	}
	e.img = e.img[:o.memsize]
	return e
}

func (e *rt22Emu) image() []byte { e.mu.Lock(); defer e.mu.Unlock(); return append([]byte{}, e.img...) }

func (e *rt22Emu) serve(p Port) error {
	o := rt22o(e.m)
	got, err := emuRead(p, 7)
	if err == nil && got[0] == 0x02 {
		// 4.32: con 0x02 davanti, come il programma del costruttore della T22
		var b byte
		b, err = emuByte(p)
		got = append(got[1:], b)
	}
	if err != nil || string(got) != string(o.hello()) {
		return fmt.Errorf("comando di programmazione atteso")
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	id := []byte("P3T22\xF8")
	if len(o.fileid) > 0 {
		id = append([]byte{}, o.fileid[0]...)
	}
	for len(id) < 8 {
		id = append(id, 0xFF)
	}
	p.Write(id[:8])
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	if !o.noMode {
		if b, err := emuByte(p); err != nil || b != 0x07 {
			return fmt.Errorf("0x07 atteso")
		}
		p.Write([]byte{0x4E})
	}
	for {
		c, err := emuByte(p)
		if err != nil || c == 'E' {
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		switch c {
		case 'R':
			e.mu.Lock()
			if a+n > len(e.img) {
				// indirizzo fuori dalla memoria (richiesta del driver di un altro
				// modello, ad esempio durante l'identificazione): la radio tace
				e.mu.Unlock()
				return fmt.Errorf("indirizzo 0x%04X fuori dalla memoria", a)
			}
			d := append([]byte{}, e.img[a:a+n]...)
			e.mu.Unlock()
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, d...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("conferma attesa")
			}
			p.Write([]byte{0x06})
		case 'W':
			d, err := emuRead(p, n)
			if err != nil {
				return err
			}
			e.mu.Lock()
			copy(e.img[a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando sconosciuto %02X", c)
		}
	}
}

// genEmuFor: radio simulata per un modello generico
func genEmuFor(m *genModel, img []byte) genEmu {
	switch m.Fam.(type) {
	case uv5rFam:
		return newUV5REmu(m, img)
	}
	if f, ok := m.Fam.(interface {
		emu(m *genModel, img []byte) genEmu
	}); ok {
		return f.emu(m, img)
	}
	return nil
}

// 4.93: Radtel RT-493 (stesso dialogo della famiglia «PHOGR»; l'identificativo finisce
// con FF, come vuole il programma del costruttore)
func (rt493Fam) emu(m *genModel, img []byte) genEmu {
	e := newRBEmu(rt493Spec, img)
	e.ident = []byte("P3207\x00\x00\xFF")
	return e
}

// 4.94: Radtel RT518 e Retevis RT97L (famiglia «PHOGR»; identificativi come li vogliono i
// programmi dei costruttori: il primo byte «P» — «P3» sulla RT97L — e l'ultimo FF)
func (f ph494Fam) emu(m *genModel, img []byte) genEmu {
	e := newRBEmu(f.o.spec, img)
	e.ident = []byte("P3207\x00\x00\xFF")
	if f.o == rt518Opt {
		e.ident = []byte("P5180\x00\x00\xFF")
	}
	return e
}
