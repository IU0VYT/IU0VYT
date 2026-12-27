//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.92, Radtel RT-10: stessa memoria e stesso collegamento della WLN KD-C1; il
// programma del costruttore accetta ogni identificativo tranne quelli con il secondo
// byte «F» o zero.

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// rt10Fake: una radio che risponde al saluto e poi si presenta con l'identificativo dato
func rt10Fake(p Port, id []byte, m *genModel, mem []byte) {
	if got, err := emuRead(p, 7); err != nil || string(got) != "PROGRGS" {
		return
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x02 {
		return
	}
	p.Write(id)
	if b, err := emuByte(p); err != nil || b != 0x06 {
		return
	}
	p.Write([]byte{0x06})
	if b, err := emuByte(p); err != nil || b != 0x07 {
		return
	}
	p.Write([]byte{0x4E})
	for {
		c, err := emuByte(p)
		if err != nil || c == 'E' {
			return
		}
		h, err := emuRead(p, 3)
		if err != nil {
			return
		}
		a, n := int(h[0])<<8|int(h[1]), int(h[2])
		if a+n > len(mem) {
			return
		}
		if c == 'R' {
			p.Write(append([]byte{'W', h[0], h[1], h[2]}, mem[a:a+n]...))
			if b, err := emuByte(p); err != nil || b != 0x06 {
				return
			}
			p.Write([]byte{0x06})
		} else if c == 'W' {
			d, err := emuRead(p, n)
			if err != nil {
				return
			}
			copy(mem[a:], d)
			p.Write([]byte{0x06})
		} else {
			return
		}
	}
}

func TestRadtelRT10_492(t *testing.T) {
	m, k := genByID["rtl-rt10"], genByID["wln-kdc1"]
	if m == nil || k == nil {
		t.Fatal("modelli assenti")
	}
	o := rt22o(m)
	if !m.NoChirp || m.RClass != "KDC1" || m.Slots != 16 || m.Baud != 9600 || !o.anyID || len(o.fileid) != 0 || o.memsize != 0x400 ||
		string(o.hello()) != "PROGRGS" || o.noMode || !settingsAvailable("rtl-rt10") {
		t.Fatal("dati del modello errati")
	}
	if _, no := m.Fam.(interface{ noIdent() }); !no {
		t.Fatal("la RT-10 non deve entrare in «Identifica»: il suo identificativo non è noto")
	}
	var card *catItem
	for i := range catalog {
		if catalog[i].ID == "rtl-rt-10" {
			card = &catalog[i]
		}
	}
	if card == nil || len(card.Drivers) != 1 || card.Drivers[0] != "rtl-rt10" {
		t.Fatal("scheda di catalogo assente")
	}
	np := func(int, int, string) {}
	link := func(id string, mem []byte) func() {
		pa, pb := newPipe()
		old := openPortFunc
		openPortFunc = func(string, int) (Port, error) { return pa, nil }
		go rt10Fake(pb, []byte(id), m, mem)
		return func() { openPortFunc = old; _ = pa.Close(); _ = pb.Close() }
	}
	// identificativi rifiutati dal programma del costruttore: secondo byte «F» o zero
	for _, id := range []string{"PF2073\xF8\xFF", "P\x002073\xF8\xFF"} {
		mem := bytes.Repeat([]byte{0xFF}, 0x400)
		done := link(id, mem)
		_, _, err := m.Fam.Download(context.Background(), m, "EMU", np)
		done()
		if err == nil || !strings.Contains(err.Error(), "identificazione") {
			t.Fatalf("identificativo %q accettato: %v", id, err)
		}
	}
	// un identificativo mai visto va bene (alla KD-C1 di CHIRP no)
	mem := bytes.Repeat([]byte{0xFF}, 0x400)
	for i := 0x12F; i < 0x140; i++ {
		mem[i] = 0
	}
	done := link("P3\x11\x22\x33\x44\xF8\xFF", mem)
	img, _, err := m.Fam.Download(context.Background(), m, "EMU", np)
	done()
	if err != nil {
		t.Fatal("lettura:", err)
	}
	done = link("P3\x11\x22\x33\x44\xF8\xFF", mem)
	_, _, err = k.Fam.Download(context.Background(), k, "EMU", np)
	done()
	if err == nil {
		t.Fatal("la scheda KD-C1 non deve accettare un identificativo sconosciuto")
	}
	// i canali si scrivono come nella KD-C1: stessi byte
	twin := append([]byte{}, img...)
	edits := []*Chan{
		{Rx: 446006250, Tx: 446006250, TxTone: "88.5", RxTone: "88.5", Narrow: true, Power: m.Powers[0].Sem, Scan: true},
		{Rx: 433500000, Tx: 433500000, TxTone: "D023N", RxTone: "D754I", Power: m.Powers[1].Sem},
		{Rx: 430150000, Tx: 431750000, Power: m.Powers[1].Sem, Scan: true},
	}
	for i, c := range edits {
		a, b := *c, *c
		if err := m.Fam.Set(m, img, i, &a); err != nil {
			t.Fatal(err)
		}
		if err := k.Fam.Set(k, twin, i, &b); err != nil {
			t.Fatal(err)
		}
		g := m.Fam.Get(m, img, i)
		if g == nil || g.Rx != c.Rx || g.Tx != c.Tx || g.TxTone != c.TxTone || g.RxTone != c.RxTone || g.Narrow != c.Narrow || g.Power != c.Power || g.Scan != c.Scan {
			t.Fatalf("canale %d riletto: %+v", i+1, g)
		}
	}
	if !bytes.Equal(img[:0x400], twin[:0x400]) {
		t.Fatal("canali scritti in modo diverso dalla KD-C1")
	}
	// toni come li scrive il programma: CTCSS × 10, DCS 0x2800 + codice, 0x8000 se invertito
	if r := img[0x10:0x20]; r[8] != 0x75 || r[9] != 0x03 || !bytes.Equal(r[:4], []byte{0x25, 0x06, 0x60, 0x44}) {
		t.Fatalf("canale 1: % X", r)
	}
	if r := img[0x20:0x30]; r[10] != 0x13 || r[11] != 0x28 || r[8] != 0xEC || r[9] != 0xA9 {
		t.Fatalf("canale 2: % X", r)
	}
	// scrittura e rilettura dalla radio
	done = link("P3\x11\x22\x33\x44\xF8\xFF", mem)
	_, err = m.Fam.Upload(context.Background(), m, "EMU", img, np)
	done()
	if err != nil {
		t.Fatal("scrittura:", err)
	}
	if !bytes.Equal(mem[0x10:0x40], img[0x10:0x40]) {
		t.Fatal("canali non arrivati alla radio")
	}
	done = link("P3\x11\x22\x33\x44\xF8\xFF", mem)
	back, _, err := m.Fam.Download(context.Background(), m, "EMU", np)
	done()
	if err != nil || !bytes.Equal(back[:0x400], img[:0x400]) {
		t.Fatal("rilettura diversa:", err)
	}
}
