//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"testing"
)

// 4.52: veicolari Kenwood TK-760 / TK-860 (tk760.py). CHIRP non ha un'immagine
// di prova di questa serie: si parte da una memoria vuota del modello con tre
// canali scritti a mano (byte per byte, senza passare da Set).
func kwm60TestImg(m *genModel) []byte {
	v := kwtkTestVar(m)
	img := kwm60Blank(m)
	for k := 0; k < 8; k++ {
		img[kwm60ID+7-k] = v.id[k]
	}
	lbcd := func(at int, v int64, n int) {
		for k := 0; k < n; k++ {
			img[at+k] = byte(v%10) | byte(v/10%10)<<4
			v /= 100
		}
	}
	f0 := v.lo*1000000 + 2500000
	// canale 1: simplex, tono 88,5 in trasmissione, banda larga, potenza alta
	lbcd(0, f0/10, 4)
	lbcd(4, f0/10, 4)
	lbcd(0x100+2, 885, 2)
	img[0x180] = 0xFF
	// canale 2: ponte a +600 kHz... entro i limiti, DCS 023 normale nei due versi, banda stretta, potenza bassa
	lbcd(8, (f0+12500)/10, 4)
	lbcd(12, (f0+612500)/10, 4)
	img[0x104], img[0x105] = 0x23, 0x80
	img[0x106], img[0x107] = 0x23, 0x80
	img[0x181] = 0xCF
	// canale 2 del modello a due canali compreso; canale 3 solo ricezione
	n := 2
	if m.Slots > 2 {
		lbcd(16, (f0+25000)/10, 4)
		n = 3
	}
	img[kwm60Active] = 1<<n - 1
	img[kwm60Scan] = 0x05
	return img
}

func init() {
	chirpFamilyImage["main.kwm60Fam"] = "Kenwood_TK-278.img"
	for _, m := range genModels {
		if _, ok := m.Fam.(kwm60Fam); ok {
			mm := m
			chirpImagePatch[m.ID] = func(b []byte) { copy(b, kwm60TestImg(mm)) }
		}
	}
}

func (kwm60Fam) chirpInvalid(m *genModel, c *Chan) bool { return kwtkOut(m, c) }

func TestKwm60Cable452(t *testing.T) {
	m := genByID["kw-tk860"]
	f := m.Fam.(kwm60Fam)
	base := kwm60TestImg(m)
	if !f.Match(m, base) || f.Match(genByID["kw-tk760"], base) || f.Match(genByID["kw-tk270"], base) {
		t.Fatal("riconoscimento dell'immagine")
	}
	c := f.Get(m, base, 1)
	if c == nil || c.TxTone != "D023N" || c.RxTone != "D023N" || !c.Narrow || c.Tx-c.Rx != 600000 || c.Scan {
		t.Fatalf("canale 2: %+v", c)
	}
	if c := f.Get(m, base, 2); c == nil || !c.TxOff || !c.Scan || c.Narrow {
		t.Fatalf("canale 3: %+v", c)
	}
	e := f.emu(m, base).(*kwp60Emu)
	var fin, want []byte
	emuRun(e, func() {
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		// la scheda di un altro modello si ferma all'identificazione
		o := genByID["kw-tk760"]
		if _, _, err := o.Fam.Download(context.Background(), o, "COM7", noProg); err == nil {
			t.Fatal("la TK-760 ha letto una TK-860")
		}
		img := append([]byte{}, got...)
		if err := f.Set(m, img, 5, &Chan{Rx: 452000000, Tx: 457000000, TxTone: "100.0", Power: 0}); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, img, 0, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(context.Background(), m, "COM7", img, noProg); err != nil {
			t.Fatal(err)
		}
		want = append([]byte{}, img...)
		f.prep(m, want)
	})
	fin = e.image()
	if !bytes.Equal(fin[:kwm60ID+8], want[:kwm60ID+8]) || !bytes.Equal(fin[kwm60ID+8:], base[kwm60ID+8:]) {
		t.Fatal("memoria della radio dopo la scrittura")
	}
	// tre canali attivi: tre record 00 F0 FF FF FF, poi FF
	if !bytes.Equal(fin[kwm60Flags:kwm60Flags+16], []byte{0, 0xF0, 0xFF, 0xFF, 0xFF, 0, 0xF0, 0xFF, 0xFF, 0xFF, 0, 0xF0, 0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatalf("tabella dei canali attivi: % X", fin[kwm60Flags:kwm60Flags+16])
	}
	if f.Get(m, fin, 0) != nil || f.Get(m, fin, 5) == nil {
		t.Fatal("canali dopo la scrittura")
	}
}
