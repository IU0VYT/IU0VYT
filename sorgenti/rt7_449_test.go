//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// rt7Emu449: radio simulata Retevis RT7 scritta dalla scheda del protocollo
// (ANALISI_Retevis_RT7.md) e non dal driver. Risponde solo a ciò che fa il
// programma del costruttore: 02 «PROGRAM» → 06; 02 → «P3107» F4 «AM»; 06 → 06;
// «R» indirizzo 08 → «W» indirizzo 08 + 8 byte, poi 06 → 06, solo nelle quattro
// zone che il programma legge; «W» indirizzo 08 + 8 byte → 06 solo nei canali e
// nelle zone 0x02B0-0x02BF e 0x03C0-0x03C7 (il tipo di modello a 0x03D0 il
// programma lo scrive, IU0VYT Flash non deve: qui è un errore); «E» chiude.
type rt7Emu449 struct {
	mu  sync.Mutex
	mem []byte
	log []string
	end bool
}

// done: aspetta la chiusura («E») e restituisce l'elenco dei comandi ricevuti
func (e *rt7Emu449) done() ([]string, bool) {
	for k := 0; k < 400; k++ {
		e.mu.Lock()
		end := e.end
		e.mu.Unlock()
		if end {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string{}, e.log...), e.end
}

func (e *rt7Emu449) reset() { e.mu.Lock(); e.log, e.end = nil, false; e.mu.Unlock() }

func (e *rt7Emu449) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.mem...)
}

func (e *rt7Emu449) serve(p Port) error {
	hello, err := emuRead(p, 8)
	if err != nil || string(hello) != "\x02PROGRAM" {
		return fmt.Errorf("saluto atteso (% X)", hello)
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return fmt.Errorf("0x02 atteso")
	}
	p.Write([]byte("P3107\xF4AM"))
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return fmt.Errorf("0x06 atteso")
	}
	p.Write([]byte{0x06})
	readOK := func(a int) bool {
		return a%8 == 0 && ((a >= 0x10 && a < 0x110) || a == 0x2B0 || a == 0x2B8 || a == 0x3C0 || a == 0x3D0)
	}
	for {
		c, err := emuByte(p)
		if err != nil {
			return nil
		}
		if c == 'E' {
			e.mu.Lock()
			e.end = true
			e.mu.Unlock()
			return nil
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return err
		}
		a := int(h[0])<<8 | int(h[1])
		switch {
		case c == 'R' && h[2] == 8 && readOK(a):
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("R%04X", a))
			d := append([]byte{'W', h[0], h[1], 8}, e.mem[a:a+8]...)
			e.mu.Unlock()
			p.Write(d)
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return fmt.Errorf("0x06 atteso dopo la lettura")
			}
			p.Write([]byte{0x06})
		case c == 'W' && h[2] == 8 && readOK(a) && a != 0x3D0:
			d, err := emuRead(p, 8)
			if err != nil {
				return err
			}
			e.mu.Lock()
			e.log = append(e.log, fmt.Sprintf("W%04X", a))
			copy(e.mem[a:], d)
			e.mu.Unlock()
			p.Write([]byte{0x06})
		default:
			return fmt.Errorf("comando non previsto %c %04X/%d", c, a, h[2])
		}
	}
}

// 4.49, Retevis RT7: memoria e dialogo scritti a mano dalla scheda
func TestRT7v449(t *testing.T) {
	nop := func(int, int, string) {}
	m := genByID["rt-rt7"]
	if m == nil || !m.NoChirp || m.Slots != 16 || m.Vendor != "Retevis" || len(m.Bands) != 1 || m.Bands[0] != (band{400000000, 470000000}) {
		t.Fatal("modello assente o con altri parametri")
	}
	mem := make([]byte, 0x3E0)
	for a := range mem {
		mem[a] = byte(a*3 + 7) // zone che il programma non legge: non devono arrivare nell'immagine
	}
	for a := 0x10; a < 0x110; a++ {
		mem[a] = 0xFF
	}
	// canale 1: 446,00625; ricezione 88,5 Hz (BCD 0885), trasmissione D023N (8023); byte 12 = EB: potenza alta (bit 3 a 1), larga (bit 2 a 0), in scansione (bit 4 a 0)
	copy(mem[0x10:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x85, 0x08, 0x23, 0x80, 0xEB, 0xFF, 0xFF, 0xFF})
	// canale 16: 400,0000 / 405,0000, D754I (C754), byte 12 = F7: potenza bassa, stretta, fuori dalla scansione
	copy(mem[0x100:], []byte{0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x50, 0x40, 0xFF, 0xFF, 0x54, 0xC7, 0xF7, 0xFF, 0xFF, 0xFF})
	// impostazioni: voce sì, lingua inglese, scansione sì, VOX no, livello 3 (2), VOX fermo in ricezione no,
	// blocco con tensione bassa sì, alta no; allarme no, radio FM sì
	copy(mem[0x2B0:], []byte{1, 0, 1, 0, 2, 0, 1, 0, 0, 1, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x99})
	// suono dei tasti sì + risparmio no (01), squelch 5, tasto laterale monitor, TOT 180 s (6)
	copy(mem[0x3C0:], []byte{0x01, 5, 1, 6, 0x11, 0x22, 0x33, 0x44})
	copy(mem[0x3D0:], []byte{0, 0, 0xF1, '7', '0', '1', '3', 'P'})
	e := &rt7Emu449{mem: append([]byte{}, mem...)}
	var tx, rx, wtx, wrx, img []byte
	step := func(send, reply []byte) {
		wtx = append(wtx, send...)
		wrx = append(wrx, reply...)
	}
	hello := func() {
		step([]byte("\x02PROGRAM"), []byte{0x06})
		step([]byte{0x02}, []byte("P3107\xF4AM"))
		step([]byte{0x06}, []byte{0x06})
	}
	var reads []int
	for a := 0x10; a < 0x110; a += 8 {
		reads = append(reads, a)
	}
	reads = append(reads, 0x2B0, 0x2B8, 0x3C0, 0x3D0)
	emuRunRec(e, &tx, &rx, func() {
		var err error
		if img, _, err = m.Fam.Download(context.Background(), m, "EMU", nop); err != nil {
			t.Fatalf("lettura: %v", err)
		}
	})
	hello()
	want := bytes.Repeat([]byte{0xFF}, 0x3E0)
	for _, a := range reads {
		step([]byte{'R', byte(a >> 8), byte(a), 8}, append([]byte{'W', byte(a >> 8), byte(a), 8}, mem[a:a+8]...))
		step([]byte{0x06}, []byte{0x06})
		copy(want[a:], mem[a:a+8])
	}
	step([]byte{'E'}, nil)
	if !bytes.Equal(img, want) {
		t.Fatal("immagine letta diversa dall'attesa (devono esserci solo le zone del programma)")
	}
	if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
		t.Fatalf("dialogo di lettura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", len(tx), len(wtx), len(rx), len(wrx))
	}
	c1, c16 := m.Fam.Get(m, img, 0), m.Fam.Get(m, img, 15)
	if c1 == nil || c1.Rx != 446006250 || c1.RxTone != "88.5" || c1.TxTone != "D023N" || c1.Power != 0 || c1.Narrow || !c1.Scan {
		t.Fatalf("canale 1: %+v", c1)
	}
	if c16 == nil || c16.Rx != 400000000 || c16.Tx != 405000000 || c16.RxTone != "" || c16.TxTone != "D754I" || c16.Power != 2 || !c16.Narrow || c16.Scan {
		t.Fatalf("canale 16: %+v", c16)
	}
	if m.Fam.Get(m, img, 1) != nil {
		t.Fatal("canale libero letto come occupato")
	}

	// impostazioni: le voci del programma, ai loro byte
	tb := settingsFor(m.ID, img)
	if !settingsAvailable(m.ID) || tb == nil || len(tb.Settings) != 15 {
		t.Fatalf("tabella delle impostazioni assente o con un altro numero di voci")
	}
	exp := append([]byte{}, img...)
	for _, r := range []struct {
		key, was, to string
		addr         int
		after        byte
	}{
		{"sql", "5", "9", 0x3C1, 9}, {"tot", "6", "10", 0x3C3, 10}, {"vox_on", "false", "true", 0x2B3, 1}, {"vox_level", "2", "4", 0x2B4, 4},
		{"vox_rx", "false", "true", 0x2B5, 1}, {"scan_on", "true", "false", 0x2B2, 0}, {"low_tx", "true", "false", 0x2B6, 0}, {"high_tx", "false", "true", 0x2B7, 1},
		{"voice", "true", "false", 0x2B0, 0}, {"lang", "0", "1", 0x2B1, 1}, {"beep", "true", "false", 0x3C0, 0x00}, {"save", "false", "true", 0x3C0, 0x02},
		{"side_key", "1", "3", 0x3C2, 3}, {"rx_emerg", "false", "true", 0x2B8, 1}, {"fm", "true", "false", 0x2B9, 0},
	} {
		d := set443(t, tb, r.key)
		if v, err := readSetting(d, img); err != nil || v != r.was {
			t.Fatalf("%s: letto %q (%v), atteso %q", r.key, v, err, r.was)
		}
		if err := writeSetting(d, img, r.to); err != nil {
			t.Fatalf("%s: %v", r.key, err)
		}
		exp[r.addr] = r.after
		if !bytes.Equal(img, exp) {
			t.Fatalf("%s: la modifica non ha cambiato solo il byte 0x%04X", r.key, r.addr)
		}
	}
	if d := set443(t, tb, "vox_level"); len(d.ItOpts) != 5 || d.ItOpts[0] != "1" || d.ItOpts[4] != "5" {
		t.Fatalf("livelli del VOX: %v", d.ItOpts)
	}

	// scrittura: canali, 0x02B0-0x02BF, 0x03C0-0x03C7; mai il tipo di modello a 0x03D0
	if err := m.Fam.Set(m, img, 1, &Chan{Rx: 446018750, Tx: 446018750, Power: 2, Narrow: true, Scan: true}); err != nil {
		t.Fatal(err)
	}
	e.reset()
	emuRun(e, func() {
		if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, nop); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
	})
	var wl []string
	for a := 0x10; a < 0x110; a += 8 {
		wl = append(wl, fmt.Sprintf("W%04X", a))
	}
	wl = append(wl, "W02B0", "W02B8", "W03C0")
	if lg, end := e.done(); strings.Join(lg, " ") != strings.Join(wl, " ") || !end {
		t.Fatalf("dialogo di scrittura: %v", lg)
	}
	got := e.image()
	for a := range got {
		in := (a >= 0x10 && a < 0x110) || (a >= 0x2B0 && a < 0x2C0) || (a >= 0x3C0 && a < 0x3C8)
		if in && got[a] != img[a] || !in && got[a] != mem[a] {
			t.Fatalf("byte 0x%04X della radio: %02X", a, got[a])
		}
	}

	// scheda nuova: niente impostazioni offerte, e si scrivono solo i canali
	nw := bytes.Repeat([]byte{0xFF}, 0x3E0)
	if settingsFor(m.ID, nw) != nil {
		t.Fatal("impostazioni offerte in una scheda nuova")
	}
	if err := m.Fam.Set(m, nw, 0, &Chan{Rx: 446006250, Tx: 446006250}); err != nil {
		t.Fatal(err)
	}
	before := e.image()
	e.reset()
	emuRun(e, func() {
		if _, err := m.Fam.Upload(context.Background(), m, "EMU", nw, nop); err != nil {
			t.Fatalf("scrittura della scheda nuova: %v", err)
		}
	})
	lg, _ := e.done()
	after := e.image()
	if len(lg) != 32 || !bytes.Equal(after[0x110:], before[0x110:]) || !bytes.Equal(after[0x10:0x110], nw[0x10:0x110]) {
		t.Fatalf("una scheda nuova ha scritto altro oltre ai canali (%v)", lg)
	}
}
