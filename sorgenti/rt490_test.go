//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

// mem490: memoria di una radio «PHOGR» con due canali scritti a mano dalla scheda:
// canale 1 446,00625 MHz, 114,8 Hz; canale 2 462,5750 MHz, DCS 743 invertito
func mem490(size int) []byte {
	mem := bytes.Repeat([]byte{0xFF}, size)
	copy(mem[0x00:], []byte{0x25, 0x06, 0x60, 0x44, 0x25, 0x06, 0x60, 0x44})
	copy(mem[0x10:], []byte{0x00, 0x75, 0x25, 0x46, 0x00, 0x75, 0x25, 0x46})
	// 114,8 Hz e DCS 743 invertito
	copy(mem[0x08:], []byte{0x7C, 0x04, 0x7C, 0x04})
	copy(mem[0x18:], []byte{0xE3, 0xA9, 0xE3, 0xA9})
	mem[0x0C], mem[0x1C] = 0x00, 0x30
	mem[0x0D], mem[0x0E], mem[0x0F] = 0x11, 0x22, 0x33
	mem[0x1D], mem[0x1E], mem[0x1F] = 0x44, 0x55, 0x66
	return mem
}

// 4.90: modelli «PHOGR» dai programmi del costruttore: collegamento, canali, posto della
// scansione e della potenza, byte che non si toccano, lettura e scrittura con la radio simulata
func TestPHOGR490(t *testing.T) {
	for _, c := range []struct {
		id    string
		magic string
		slots int
		end   int // fine dell'area scritta
		skip  int
		level int // 0: potenza nel bit 0x20 del canale
		three bool
	}{
		{"rt-rb37", "PHOGR\x01\x30", 30, 0x320, 0x1F0, 0, false},
		{"rt-rb637", "PHOGR\x01\x30", 30, 0x320, 0x1F0, 0, false},
		{"rt-rb689", "PHOGR\x01\x30", 30, 0x340, 0x1F0, 0, false},
		{"rt-rt86s-eu", "PHOGR\xB8\xA7", 16, 0x350, 0x1F0, 0x330, true},
		{"rt-rt86a-eu", "PHOGR\x68\x62", 32, 0x350, 0x200, 0x290, true},
		{"rt-rt48h", "PHOGR\x48\x46", 22, 0x350, 0x200, 0x290, false},
		{"rt-rt648h", "PHOGR\x64\x68", 16, 0x350, 0x200, 0x290, false},
		{"rt-c5b", "PHOGR\xC5\x5B", 30, 0x360, 0x2C0, 0, false},
		{"rt-c65b", "PHOGR\x5B\xC5", 32, 0x360, 0x2C0, 0, false},
	} {
		m := genByID[c.id]
		if m == nil {
			t.Fatalf("%s non registrato", c.id)
		}
		sp := rt21o(m).spec
		if string(sp.magic) != c.magic || m.Slots != c.slots || !m.NoChirp {
			t.Fatalf("%s: collegamento diverso dalla scheda (%q, %d canali)", c.id, sp.magic, m.Slots)
		}
		if e := sp.ranges[len(sp.ranges)-1][1]; e != c.end {
			t.Fatalf("%s: scrive fino a %X, non %X", c.id, e, c.end)
		}
		mem := mem490(sp.memsize)
		if c.level > 0 {
			mem[c.level], mem[c.level+1] = 0, 2
		}
		mem[c.skip] = 0xFD // canale 2 fuori dalla scansione
		f := m.Fam
		a, b := f.Get(m, mem, 0), f.Get(m, mem, 1)
		if a == nil || a.Rx != 446006250 || a.Tx != 446006250 || a.TxTone != "114.8" || a.RxTone != "114.8" || !a.Narrow || a.Power != 2 || !a.Scan {
			t.Fatalf("%s: canale 1 letto %+v", c.id, a)
		}
		if b == nil || b.Rx != 462575000 || b.TxTone != "D743I" || b.Narrow || b.Power != 0 || b.Scan {
			t.Fatalf("%s: canale 2 letto %+v", c.id, b)
		}
		if f.Get(m, mem, 2) != nil {
			t.Fatalf("%s: canale vuoto letto come pieno", c.id)
		}
		out := append([]byte{}, mem...)
		for i, x := range []*Chan{a, b} {
			if err := f.Set(m, out, i, x); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(out, mem) {
			t.Fatalf("%s: canali riscritti diversi: %v", c.id, diffRanges(mem, out))
		}
		// opzioni ignote del canale: restano anche cambiando il tono
		out[0x0C] |= 0xC7
		x := *a
		x.TxTone, x.RxTone = "", ""
		if err := f.Set(m, out, 0, &x); err != nil || out[0x0C] != 0xC7 {
			t.Fatalf("%s: byte delle opzioni %02X (%v)", c.id, out[0x0C], err)
		}
		if c.three {
			x.Power = 1
			if err := f.Set(m, out, 0, &x); err != nil || out[c.level] != 1 {
				t.Fatalf("%s: potenza media scritta %d (%v)", c.id, out[c.level], err)
			}
		}
		// il collegamento: lettura, modifica, scrittura e rilettura
		el := f.(rt21Fam).emu(m, mem)
		img, err := cable490(t, m, el, nil)
		if err != nil {
			t.Fatalf("%s: lettura %v", c.id, err)
		}
		if !bytes.Equal(img[:c.end], mem[:c.end]) {
			t.Fatalf("%s: memoria letta diversa: %v", c.id, diffRanges(mem[:c.end], img[:c.end]))
		}
		if err := f.Set(m, img, 5, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Scan: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
		if _, err := cable490(t, m, el, img); err != nil {
			t.Fatalf("%s: scrittura %v", c.id, err)
		}
		if g := f.Get(m, el.image(), 5); g == nil || g.Rx != 446093750 || g.Power != 2 || !g.Scan {
			t.Fatalf("%s: canale 6 riletto %+v", c.id, g)
		}
		if tb := settingsFor(c.id, img); tb == nil || len(tb.Settings) < 7 {
			t.Fatalf("%s: senza impostazioni", c.id)
		}
	}
}

// cable490: legge (img nil) o scrive la radio simulata
func cable490(t *testing.T, m *genModel, el genEmu, img []byte) (out []byte, err error) {
	t.Helper()
	nop := func(int, int, string) {}
	emuRun(el, func() {
		if img == nil {
			out, _, err = m.Fam.Download(context.Background(), m, "EMU", nop)
		} else {
			_, err = m.Fam.Upload(context.Background(), m, "EMU", img, nop)
		}
	})
	return
}

// 4.90: RT86A, scansione a 0x0200 e potenza a 0x0290 (programma del costruttore e
// immagine di prova di CHIRP, letta da una radio vera), non a 0x01F0 e nel bit 0x20
func TestRT86A490(t *testing.T) {
	m := genByID["rt-rt86a"]
	mem := mem490(rt21o(m).spec.memsize)
	mem[0x200], mem[0x290], mem[0x291] = 0xFE, 1, 2
	mem[0x0C] |= 0x20
	a, b := m.Fam.Get(m, mem, 0), m.Fam.Get(m, mem, 1)
	if a.Power != 1 || a.Scan || b.Power != 0 || !b.Scan {
		t.Fatalf("letti %+v %+v", a, b)
	}
	a.Power, a.Scan, b.Power, b.Scan = 2, true, 1, false
	want := append([]byte{}, mem...)
	want[0x200], want[0x290], want[0x291] = 0xFD, 0, 1
	for i, c := range []*Chan{a, b} {
		if err := m.Fam.Set(m, mem, i, c); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(mem, want) {
		t.Fatalf("scritto diverso: %v", diffRanges(want, mem))
	}
	if d := chirpFile490(t, "Retevis_RT86A.img"); d != nil {
		if !bytes.Equal(d[0x200:0x204], []byte{0xFF, 0xFF, 0xFF, 0x3F}) {
			t.Fatalf("immagine vera: %X", d[0x200:0x204])
		}
		for i := 0; i < 30; i++ {
			c := m.Fam.Get(m, d, i)
			if c == nil || !c.Scan || c.Power != map[bool]int{true: 2, false: 1}[i >= 7 && i < 14] {
				t.Fatalf("immagine vera, canale %d: %+v", i+1, c)
			}
		}
	}
}

// 4.90: VOX della RT86S a 0x31E e 0x31F
func TestRT86SVox490(t *testing.T) {
	m := genByID["rt-rt86s"]
	img := bytes.Repeat([]byte{0x00}, rt21o(m).spec.memsize)
	tb := settingsFor(m.ID, img)
	n := 0
	for _, d := range tb.Settings {
		if at := map[string]int{"voxl": 0x31E, "voxd": 0x31F}[d.Key]; at > 0 {
			offs, _, err := d.Enc.fields()
			if n++; err != nil || len(offs) != 1 || offs[0] != at {
				t.Fatalf("%s a %X (%v)", d.Key, offs, err)
			}
		}
	}
	if n != 2 || len(tb.Settings) != len(chirpSettings()["RT86SRadio"].Settings) {
		t.Fatalf("voci: %d di %d", n, len(tb.Settings))
	}
	if d := chirpFile490(t, "Retevis_RT86S.img"); d != nil && (d[0x31F] != 2 || d[0x3F] != 0) {
		t.Fatalf("immagine vera: %d %d", d[0x31F], d[0x3F])
	}
}

func chirpFile490(t *testing.T, name string) []byte {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		return nil
	}
	d, err := os.ReadFile(dir + "/tests/images/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// 4.90: famiglia T18 dai programmi nativi e .NET: sigla, conferma dopo i blocchi letti,
// canali, impostazioni e password
func TestT18Nativi490(t *testing.T) {
	for _, c := range []struct {
		id, magic string
		ack       bool
		voci      int // con la password
	}{
		{"rt-rt46", "GTOGRAM", true, 10}, {"rtl-kdc70", "9COGRAM", false, 10}, {"rtl-rt12", "KAOGRAM", true, 9},
		{"rtl-rt67", "H300H30", true, 12}, {"rtl-a09", "A09GRAM", false, 9}, {"rtl-n1", "HZ3GRAN", false, 11},
		{"rt-rb68", "GTOGRAM", true, 14}, {"rt-rb668", "GTOGRAM", true, 14},
	} {
		m := genByID[c.id]
		if m == nil {
			t.Fatalf("%s non registrato", c.id)
		}
		sp := t18o(m).spec
		if string(sp.magic) != "\x02"+c.magic || sp.noAck == c.ack || !sp.anyID || !sp.pwStep || sp.block != 8 {
			t.Fatalf("%s: collegamento diverso dalla scheda", c.id)
		}
		mem := rb68Mem485()
		copy(mem[0x3B0:], []byte{1, 2, 3, 4, 5, 6})
		f := m.Fam
		a, b := f.Get(m, mem, 0), f.Get(m, mem, 1)
		if a == nil || a.Rx != 446006250 || a.TxTone != "114.8" || !a.Narrow || a.Power != 2 || b == nil || b.TxTone != "D743I" || b.Power != 0 {
			t.Fatalf("%s: canali letti %+v %+v", c.id, a, b)
		}
		pwThrough447(t, m, f.(t18Fam).emu(m, mem), 0x3B0, []byte{1, 2, 3, 4, 5, 6}, func(img []byte) {
			if err := f.Set(m, img, 5, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Scan: true, Power: 2}); err != nil {
				t.Fatal(err)
			}
		})
		tb := settingsFor(c.id, mem)
		if tb == nil || len(tb.Settings) != c.voci || tb.Settings[c.voci-1].Key != "progpw" {
			t.Fatalf("%s: impostazioni %+v", c.id, tb)
		}
	}
	// tabella della password della N1: nessun byte ripetuto, posizioni della scheda
	seen := map[int]bool{}
	for i := range rtvPwChars {
		b := rtvPwByte('D', i)
		if seen[b] || b < 2 || b > 63 {
			t.Fatalf("%c = %d", rtvPwChars[i], b)
		}
		seen[b] = true
	}
	for ch, want := range map[string]int{"0": 11, "9": 20, "A": 2, "I": 10, "J": 63, "Z": 47, "a": 46, "z": 21} {
		if g := rtvPwByte('D', strings.Index(rtvPwChars, ch)); g != want {
			t.Fatalf("%s = %d, atteso %d", ch, g, want)
		}
	}
}

// I codeplug di fabbrica distribuiti con i programmi (non sono nel repository: la cartella
// si indica con RTV_CODEPLUG): canali sensati e, riscritti, memoria identica
func TestCodeplugFabbrica490(t *testing.T) {
	dir := os.Getenv("RTV_CODEPLUG")
	if dir == "" {
		t.Skip("RTV_CODEPLUG non impostata")
	}
	for name, c := range map[string]struct {
		id     string
		n      int
		lo, hi int64
	}{
		"RB37-Codeplug-20221209.txt": {"rt-rb37", 22, 462550000, 467725000}, "RB637-Codeplug-20221209.txt": {"rt-rb637", 16, 446006250, 446193750},
		"RB689codeplug.txt": {"rt-rb689", 16, 400000000, 480000000}, "RB89 codeplug.txt": {"rt-rb89", 30, 462550000, 467725000},
	} {
		d, err := os.ReadFile(dir + "/" + name)
		if err != nil || len(d) != 2048 {
			t.Fatalf("%s: %v (%d byte)", name, err, len(d))
		}
		m := genByID[c.id]
		mem := d[:rt21o(m).spec.memsize]
		out := append([]byte{}, mem...)
		n := 0
		for i := 0; i < m.Slots; i++ {
			ch := m.Fam.Get(m, mem, i)
			if ch == nil {
				continue
			}
			n++
			if ch.Rx < c.lo || ch.Rx > c.hi {
				t.Errorf("%s: canale %d a %d Hz", name, i+1, ch.Rx)
			}
			if err := m.Fam.Set(m, out, i, ch); err != nil {
				t.Fatal(err)
			}
		}
		if n != c.n || !bytes.Equal(out, mem) {
			t.Errorf("%s: %d canali; riscritto: %v", name, n, diffRanges(mem, out))
		}
		tb := settingsFor(c.id, mem)
		for i := range tb.Settings {
			if _, err := readSetting(&tb.Settings[i], mem); err != nil {
				t.Errorf("%s: %s non letta: %v", name, tb.Settings[i].Key, err)
			}
		}
	}
}
