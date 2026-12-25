//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"os"
	"testing"
)

// rb68Mem485: memoria di prova con due canali scritti come nei file di fabbrica
// del costruttore (PMR446 con 114,8 Hz, potenza bassa; FRS con DCS 743 invertito,
// potenza alta). Sono fatti ricavati dai file, non i file.
func rb68Mem485() []byte {
	mem := bytes.Repeat([]byte{0xFF}, 0x3F0)
	copy(mem[0x10:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44, 0x48, 0x11, 0x48, 0x11, 0xE7, 0xFF, 0xFF, 0xFF})
	copy(mem[0x20:], []byte{0x00, 0x75, 0x25, 0x46, 0x00, 0x75, 0x25, 0x46, 0x43, 0xC7, 0x43, 0xC7, 0xEF, 0xFF, 0xFF, 0xFF})
	return mem
}

// 4.85: Retevis RB68 / RB668 (programma nativo del costruttore, sigla «GTOGRAM»)
func TestRB68x485(t *testing.T) {
	for _, id := range []string{"rt-rb68", "rt-rb668"} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		sp := t18o(m).spec
		if string(sp.magic) != "\x02GTOGRAM" || !sp.anyID || !sp.pwStep || !sp.softAck || sp.noAck || sp.memsize != 0x3F0 {
			t.Fatalf("%s: collegamento diverso dalla scheda", id)
		}
		mem := rb68Mem485()
		f := m.Fam
		a, b := f.Get(m, mem, 0), f.Get(m, mem, 1)
		if a == nil || a.Rx != 446006250 || a.Tx != 446006250 || a.TxTone != "114.8" || a.RxTone != "114.8" || !a.Narrow || a.Power != 2 || !a.Scan {
			t.Fatalf("%s: canale 1 letto %+v", id, a)
		}
		if b == nil || b.Rx != 462575000 || b.TxTone != "D743I" || b.RxTone != "D743I" || b.Power != 0 {
			t.Fatalf("%s: canale 2 letto %+v", id, b)
		}
		if f.Get(m, mem, 2) != nil {
			t.Fatalf("%s: canale vuoto letto come pieno", id)
		}
		// riscritti uguali: la memoria non cambia
		out := append([]byte{}, mem...)
		for i, c := range []*Chan{a, b} {
			if err := f.Set(m, out, i, c); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(out, mem) {
			t.Fatalf("%s: canali riscritti diversi: %v", id, diffRanges(mem, out))
		}
		// una password già presente non ferma né la lettura né la scrittura
		locked := rb68Mem485()
		copy(locked[0x3B0:], []byte{1, 2, 3, 4, 5, 6})
		pwThrough447(t, m, f.(t18Fam).emu(m, locked), 0x3B0, []byte{1, 2, 3, 4, 5, 6}, func(img []byte) {
			if err := f.Set(m, img, 5, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Scan: true, Power: 2}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// rb68Muta485: radio che, come ammette il programma del costruttore, non risponde
// alle conferme 06 (identificativo, password, blocchi letti). Il resto del dialogo
// è quello della scheda. Restituisce la memoria dopo le scritture.
func rb68Muta485(t *testing.T, mem []byte) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		go func() {
			in := false
			for {
				c, err := emuRead(b, 1)
				if err != nil {
					return
				}
				switch {
				case !in && c[0] == 0x02:
					rest, err := emuRead(b, 7)
					if err != nil || string(rest) != "GTOGRAM" {
						return
					}
					in = true
					b.Write([]byte{0x06})
				case c[0] == 0x02:
					b.Write([]byte("SM\xFFP558\xFF"))
				case c[0] == 0x05:
					b.Write(mem[0x3B0:0x3B6])
				case c[0] == 'R' || c[0] == 'W':
					h, err := emuRead(b, 3)
					if err != nil || h[2] != 8 {
						return
					}
					at := int(h[0])<<8 | int(h[1])
					if at+8 > len(mem) {
						return
					}
					if c[0] == 'R' {
						b.Write(append([]byte{'W', h[0], h[1], 8}, mem[at:at+8]...))
						continue
					}
					d, err := emuRead(b, 8)
					if err != nil {
						return
					}
					copy(mem[at:], d)
					b.Write([]byte{0x06})
				}
			}
		}()
		return a, nil
	}
	return func() { openPortFunc = old }
}

func TestRB68ConfermeMute485(t *testing.T) {
	m := genByID["rt-rb68"]
	mem := rb68Mem485()
	defer rb68Muta485(t, mem)()
	nop := func(int, int, string) {}
	img, _, err := m.Fam.Download(context.Background(), m, "EMU", nop)
	if err != nil {
		t.Fatalf("lettura: %v", err)
	}
	if !bytes.Equal(img, mem) {
		t.Fatalf("memoria letta diversa: %v", diffRanges(mem, img))
	}
	if err := m.Fam.Set(m, img, 3, &Chan{Rx: 462562500, Tx: 462562500, Narrow: true, Scan: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, nop); err != nil {
		t.Fatalf("scrittura: %v", err)
	}
	if !bytes.Equal(img, mem) {
		t.Fatalf("memoria scritta diversa: %v", diffRanges(img, mem))
	}
	// senza softAck la stessa radio viene rifiutata: la prova distingue i due casi
	sp := *t18o(m).spec
	sp.softAck = false
	if _, err := rbDownload(context.Background(), "EMU", 9600, &sp, nop); err == nil {
		t.Fatal("senza softAck la radio muta doveva essere rifiutata")
	}
}

// Controprova con i file di fabbrica veri (RB68_DIG = cartella con i due .dig del
// pacchetto del costruttore; l'intestazione è di 0x30 byte)
func TestRB68Fabbrica485(t *testing.T) {
	dir := os.Getenv("RB68_DIG")
	if dir == "" {
		t.Skip("RB68_DIG non impostata")
	}
	m := genByID["rt-rb68"]
	es, _ := os.ReadDir(dir)
	n := 0
	for _, e := range es {
		d, err := os.ReadFile(dir + "/" + e.Name())
		if err != nil || len(d) != 4144 || !bytes.HasPrefix(d, []byte("KT558 Radio Program data")) {
			continue
		}
		n++
		mem := append([]byte{}, d[0x30:0x30+0x3F0]...)
		out := append([]byte{}, mem...)
		for i := 0; i < 16; i++ {
			c := m.Fam.Get(m, mem, i)
			if c == nil || c.Rx < 446000000 || c.Rx > 467800000 || c.TxTone == "" || !c.Narrow {
				t.Fatalf("%s: canale %d letto %+v", e.Name(), i+1, c)
			}
			if err := m.Fam.Set(m, out, i, c); err != nil {
				t.Fatalf("%s: canale %d: %v", e.Name(), i+1, err)
			}
		}
		// gli ultimi 3 byte di ogni canale nei file sono resti del programma: non contano
		for i := 0; i < 16; i++ {
			copy(out[0x10+i*16+13:0x10+i*16+16], mem[0x10+i*16+13:0x10+i*16+16])
		}
		if !bytes.Equal(out, mem) {
			t.Fatalf("%s: riscritto diverso: %v", e.Name(), diffRanges(mem, out))
		}
	}
	if n != 2 {
		t.Fatalf("file di fabbrica trovati: %d", n)
	}
}
