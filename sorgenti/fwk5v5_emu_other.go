//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Caricatore della serie 5 simulato (per le prove, 4.63): annuncio 0x057A
// ripetuto, risposta a 0x057D, blocchi 0x057B decifrati e conferma 0x057C.

import (
	"context"
	"crypto/cipher"
	"fmt"
	"sync"
	"time"
)

type k5v5BootEmu struct {
	mu     sync.Mutex
	bl     string
	flash  []byte
	ver    string // versione presentata dal PC
	key    int    // numero della chiave chiesto dal PC
	blocks int
	total  int
	used   int  // lunghezza utile dell'ultimo blocco
	reject bool // il caricatore rifiuta i blocchi (esito 1)
	bad    string
}

func newK5v5BootEmu(bl string) *k5v5BootEmu {
	f := make([]byte, 0xF000)
	for i := range f {
		f[i] = 0xFF
	}
	return &k5v5BootEmu{bl: bl, flash: f, key: -1}
}

// annuncio come quello registrato da K5TOOL, con la versione del caricatore
func (e *k5v5BootEmu) beacon() []byte {
	b := []byte{0x7a, 0x05, 0x20, 0x00, 0x01, 0x02, 0x02, 0x06, 0x1c, 0x53, 0x50, 0x4a, 0x37, 0x47, 0xff, 0x10, 0x93, 0x00, 0x89, 0x00}
	v := make([]byte, 16)
	copy(v, e.bl)
	return append(b, v...)
}

func (e *k5v5BootEmu) serve(p Port) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wmu sync.Mutex
	write := func(b []byte) { wmu.Lock(); p.Write(k5BootPacket(b)); wmu.Unlock() }
	announcing := make(chan struct{})
	go func() {
		t := time.NewTicker(20 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-announcing:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				write(e.beacon())
			}
		}
	}()
	stopped := false
	var dec cipher.BlockMode
	for {
		f, _, err := k5EmuFrame(ctx, p)
		if err != nil {
			if !stopped {
				close(announcing)
			}
			return nil
		}
		switch {
		case len(f) == 24 && f[0] == 0x7D && f[1] == 0x05 && f[2] == 0x14:
			if !stopped {
				close(announcing)
				stopped = true
			}
			e.mu.Lock()
			e.ver = k5VerString(f[4:20])
			e.key = int(f[20])
			e.mu.Unlock()
			blk, iv := k5v5Block()
			dec = cipher.NewCBCDecrypter(blk, iv)
			write(e.beacon())
		case len(f) == 16+0x100 && f[0] == 0x7B && f[1] == 0x05:
			n := int(f[8]) | int(f[9])<<8
			e.mu.Lock()
			if dec == nil || n != e.blocks {
				e.bad = fmt.Sprintf("blocco %d fuori ordine o prima della versione", n)
			}
			if e.reject {
				e.mu.Unlock()
				write([]byte{0x7c, 0x05, 0x08, 0x00, f[4], f[5], f[6], f[7], f[8], f[9], 0x01, 0x00})
				continue
			}
			e.total = int(f[10]) | int(f[11])<<8
			e.used = int(f[12]) | int(f[13])<<8
			if dec != nil && (n+1)*0x100 <= len(e.flash) {
				dec.CryptBlocks(e.flash[n*0x100:(n+1)*0x100], f[16:16+0x100])
			}
			e.blocks++
			e.mu.Unlock()
			write([]byte{0x7c, 0x05, 0x08, 0x00, f[4], f[5], f[6], f[7], f[8], f[9], 0x00, 0x00})
		default:
			return fmt.Errorf("comando inatteso % X", f[:min(4, len(f))])
		}
	}
}
