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
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// chirpEncodeFix (solo prove): in un canale nuovo CHIRP lascia nelle voci non
// note i byte che trova in memoria (tutti a 1 nell'immagine di prova); qui il
// canale nuovo ha i due bit bassi del byte 61 a 01, come il canale di fabbrica
func (f kwnxFam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	zb, _ := f.zones(base)
	zr, ok1 := f.zones(ref)
	zo, ok2 := f.zones(out)
	if !ok1 || !ok2 || len(zr) != len(zo) {
		return
	}
	for z := range zr {
		for k := 0; k < zr[z].count && k < zo[z].count; k++ {
			n := int(zr[z].rec(ref, k)[0])
			if z < len(zb) && zb[z].find(base, n) >= 0 {
				continue
			}
			if r, o := zr[z].rec(ref, k), zo[z].rec(out, k); r[0] == o[0] && r[61]|0x02 == o[61]|0x02 {
				r[61] = o[61]
			}
		}
	}
}

// memoria di prova con tre zone vuote
func kwnxTestImg() []byte {
	img := bytes.Repeat([]byte{0xFF}, kwnxSize)
	for z := 0; z < 3; z++ {
		a := kwnxSys + z*kwnxHdr
		binary.LittleEndian.PutUint16(img[kwnxStarts+2*z:], uint16(a))
		h := img[a : a+kwnxHdr]
		h[0], h[1], h[4] = byte(z+1), 0x31, 0
		binary.LittleEndian.PutUint16(h[2:], 1)
		copy(h[6:20], fmt.Sprintf("Zona %d", z+1))
	}
	copy(img[kwnxSkip:kwnxSkip+64], make([]byte, 64))
	return img
}

// Kenwood NX-700 / NX-800: aggiunte e cancellazioni spostano le zone che seguono
// senza cambiare gli altri canali; canali NXDN e misti; limiti e rifiuti
func TestKwnxZones483(t *testing.T) {
	m := genByID["kw-nx800"]
	f := m.Fam.(kwnxFam)
	img := kwnxTestImg()
	if !f.Match(m, img) || !f.Match(genByID["kw-nx700"], img) || f.Match(m, img[1:]) {
		t.Fatal("riconoscimento di una memoria senza canali")
	}
	want := map[int]*Chan{}
	put := func(i int, c *Chan) {
		t.Helper()
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatalf("posizione %d: %v", i, err)
		}
		if c == nil {
			delete(want, i)
		} else {
			want[i] = c
		}
		zs, ok := f.zones(img)
		if !ok || len(zs) != 3 {
			t.Fatalf("zone non più leggibili dopo la posizione %d", i)
		}
		addr, scan, n := kwnxSys, 1, 0
		for _, z := range zs {
			if z.addr != addr || z.flagOff(img) != scan {
				t.Fatalf("zona a 0x%X (attesa 0x%X), primo bit %d (atteso %d)", z.addr, addr, z.flagOff(img), scan)
			}
			for k := 1; k < z.count; k++ {
				if z.rec(img, k-1)[0] >= z.rec(img, k)[0] {
					t.Fatalf("canali della zona non in ordine")
				}
			}
			addr += kwnxHdr + z.count*kwnxMem
			scan += z.count
			n += z.count
		}
		if n != len(want) {
			t.Fatalf("%d canali in memoria, attesi %d", n, len(want))
		}
		for j, w := range want {
			if g := f.Get(m, img, j); g == nil || *g != *w {
				t.Fatalf("dopo la posizione %d il canale %d è %+v, atteso %+v", i, j, g, w)
			}
		}
	}
	ch := func(k int) *Chan {
		c := &Chan{Rx: 440000000 + int64(k)*6250, Tx: 445000000 + int64(k)*6250, TxTone: "88.5", Name: fmt.Sprintf("CH %d", k),
			Power: m.Powers[k%2].Sem, Narrow: k%3 == 0, Scan: k%4 != 0}
		if k%5 == 4 {
			c.Dig, c.Narrow, c.TxTone = true, true, ""
		}
		return c
	}
	for k, i := range []int{250 + 9, 250 + 2, 0 + 249, 0 + 0, 500 + 5, 250 + 4, 0 + 100, 500 + 0} {
		put(i, ch(k))
	}
	if !f.Match(m, img) || f.Match(genByID["kw-nx700"], img) {
		t.Fatal("riconoscimento dalla banda del primo canale")
	}
	put(250+2, &Chan{Rx: 446006250, Tx: 446006250, TxOff: true, RxTone: "D023I", Name: "PMR 14 caratt.", Power: 0, Scan: false})
	put(0+0, nil)
	put(500+5, nil)
	put(250+4, nil)
	put(0+0, ch(20))
	before := append([]byte{}, img...)
	if err := f.Set(m, img, 0+7, nil); err != nil || !bytes.Equal(img, before) {
		t.Fatalf("cancellazione di una posizione vuota: %v", err)
	}
	if err := f.Set(m, img, 3*250+1, nil); err != nil || !bytes.Equal(img, before) {
		t.Fatalf("cancellazione in una zona che non c'è: %v", err)
	}
	if err := f.Set(m, img, 3*250, ch(1)); err == nil || !bytes.Equal(img, before) {
		t.Fatalf("canale in una zona che non c'è: %v", err)
	}
	if err := f.Set(m, img, 5, &Chan{Rx: 440000000, Tx: 440000000, TxTone: "xx"}); err == nil || !bytes.Equal(img, before) {
		t.Fatalf("tono non valido: %v", err)
	}
	if !f.lockedSlotImg(m, img, 3*250) || f.lockedSlotImg(m, img, 3*250-1) || f.LockedImg(m, img, 3*250, nil, ch(1)) == nil {
		t.Fatal("posizioni bloccate")
	}

	// canale NXDN: record come lo scrive CHIRP (tipo NXDN, 12,5 kHz, RAN 0),
	// poi RAN e larghezza messi dal programma del costruttore restano
	zs, _ := f.zones(img)
	k := zs[1].find(img, 10) // posizione 250+9, canale 0 dell'elenco: analogico
	r := zs[1].rec(img, k)
	if kwnxType(r) != 0 || r[16] != 0xFF || r[18] != 0xFF || r[63]&0xE0 != 0xE0 || r[63]&0x0C != 0 {
		t.Fatalf("canale analogico: % X", r)
	}
	dig := &Chan{Rx: 440100000, Tx: 445100000, Name: "NXDN", Dig: true, Narrow: true, Power: 0, Scan: true}
	put(250+9, dig)
	zs, _ = f.zones(img)
	r = zs[1].rec(img, zs[1].find(img, 10))
	if kwnxType(r) != 1 || r[60]&0x07 != 0 || r[16] != 0 || r[18] != 0 || r[63] != 0x1D || !bytes.Equal(r[12:16], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatalf("canale NXDN nuovo: % X", r)
	}
	r[16], r[18] = 12, 34
	r[63] &^= 0x10 // 6,25 kHz
	dig2 := *dig
	dig2.Name, dig2.Power = "NXDN 2", 2
	put(250+9, &dig2)
	zs, _ = f.zones(img)
	r = zs[1].rec(img, zs[1].find(img, 10))
	if r[16] != 12 || r[18] != 34 || r[63] != 0x0D || r[61]&0x04 != 0 {
		t.Fatalf("RAN e larghezza del canale NXDN non conservati: % X", r)
	}
	// canale misto: resta misto, in analogico e in NXDN; la larghezza analogica
	// resta quando si passa a NXDN
	r[60] = r[60]&^0x07 | 0x02 | 0x04
	r[63] |= 0x02
	mixA := &Chan{Rx: 440100000, Tx: 445100000, Name: "MISTO", TxTone: "100.0", RxTone: "D754N", Power: 0, Scan: true}
	put(250+9, mixA)
	zs, _ = f.zones(img)
	r = zs[1].rec(img, zs[1].find(img, 10))
	if kwnxType(r) != 2 || r[60]&0x04 == 0 || r[63]&0x02 == 0 || r[16] != 12 || r[18] != 34 {
		t.Fatalf("canale misto in analogico: % X", r)
	}
	mixD := *dig
	put(250+9, &mixD)
	zs, _ = f.zones(img)
	r = zs[1].rec(img, zs[1].find(img, 10))
	if kwnxType(r) != 2 || r[60]&0x04 != 0 || r[63]&0x02 == 0 || r[16] != 12 || r[18] != 34 {
		t.Fatalf("canale misto in NXDN: % X", r)
	}
	// da NXDN ad analogico: RAN tolto
	zs[1].rec(img, zs[1].find(img, 10))[60] &^= 0x02
	put(250+9, ch(0))
	zs, _ = f.zones(img)
	r = zs[1].rec(img, zs[1].find(img, 10))
	if kwnxType(r) != 0 || r[16] != 0xFF || r[18] != 0xFF {
		t.Fatalf("canale tornato analogico: % X", r)
	}

	// 512 canali in tutto
	for k := 0; len(want) < kwnxMax; k++ {
		if _, ok := want[k]; !ok {
			put(k, ch(k))
		}
	}
	before = append([]byte{}, img...)
	free := 0
	for want[free] != nil {
		free++
	}
	if err := f.Set(m, img, free, ch(1)); err == nil || !bytes.Equal(img, before) {
		t.Fatalf("canale oltre i %d: %v", kwnxMax, err)
	}
	// zona non convenzionale: niente lettura dei canali, niente modifiche
	bad := append([]byte{}, img...)
	zs, _ = f.zones(bad)
	bad[zs[1].addr+1] = 0x32
	if f.Get(m, bad, 0) != nil || f.Set(m, bad, 0, ch(1)) == nil || !f.lockedSlotImg(m, bad, 0) {
		t.Fatal("zona non convenzionale accettata")
	}
}

// Kenwood NX-700 / NX-800 via cavo: lettura uguale alla memoria, scrittura che
// riporta ogni blocco all'indirizzo da cui è stato letto, blocchi di sola
// lettura mai scritti, modello sbagliato, zona non convenzionale
func TestKwnxCavo483(t *testing.T) {
	ctx := context.Background()
	for _, id := range []string{"kw-nx700", "kw-nx800"} {
		m := genByID[id]
		f := m.Fam.(kwnxFam)
		img := kwnxTestImg()
		lo := m.Bands[0].Lo
		for k := 0; k < 40; k++ {
			c := &Chan{Rx: lo + 1000000 + int64(k)*12500, Tx: lo + 1600000 + int64(k)*12500, TxTone: "88.5", Name: fmt.Sprintf("C%d", k), Scan: k%2 == 0, Dig: k%7 == 6}
			if c.Dig {
				c.TxTone, c.Narrow = "", true
			}
			if err := f.Set(m, img, (k%3)*250+k, c); err != nil {
				t.Fatal(err)
			}
		}
		// ogni blocco della coda con un contenuto suo
		for k := range kwnxSAddr {
			if k == 4 || k == 5 {
				continue // 0x27A00 e 0x27B00 hanno un significato (squelch, bit di scansione)
			}
			for j := 0; j < 256; j++ {
				img[kwnxSBase+k*256+j] = byte(k*7 + j)
			}
		}
		e := emuFor(m, img)
		if e == nil {
			t.Fatal("manca la radio simulata")
		}
		radio := e.image()
		var got []byte
		goSession(t, m, e, func() error {
			var err error
			got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
			return err
		})
		if !bytes.Equal(got, radio) {
			t.Fatalf("%s: lettura diversa dalla memoria della radio: %s", id, diffRanges(radio, got))
		}
		// lettura e scrittura senza modifiche: la radio resta com'era
		u := emuFor(m, img)
		goSession(t, m, u, func() error {
			_, err := f.Upload(ctx, m, "EMU", got, func(int, int, string) {})
			return err
		})
		if fin := u.image(); !bytes.Equal(fin, radio) {
			t.Fatalf("%s: scrittura senza modifiche: %s", id, diffRanges(radio, fin))
		}
		// modifica: arriva nella radio; i blocchi di sola lettura non cambiano anche
		// se nell'immagine sono diversi (la radio simulata rifiuta chi li scrive)
		mod := append([]byte{}, got...)
		nc := &Chan{Rx: lo + 2000000, Tx: lo + 2000000, Name: "NEW", Scan: true}
		if err := f.Set(m, mod, 500+200, nc); err != nil {
			t.Fatal(err)
		}
		for k, a := range kwnxSAddr {
			if !kwnxWritable(a) {
				mod[kwnxSBase+k*256] ^= 0xFF
			}
		}
		mod[kwnxSBase+24*256+3] ^= 0xFF // blocco 0x2D00
		u = emuFor(m, img)
		goSession(t, m, u, func() error {
			_, err := f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
			return err
		})
		fin := u.image()
		if g := f.Get(m, fin, 500+200); g == nil || *g != *nc {
			t.Errorf("%s: canale nuovo non arrivato nella radio: %+v", id, g)
		}
		for k, a := range kwnxSAddr {
			at := kwnxSBase + k*256
			if kwnxWritable(a) != bytes.Equal(fin[at:at+256], mod[at:at+256]) {
				t.Errorf("%s: blocco 0x%04X: scrivibile %v ma nella radio uguale all'immagine = %v", id, a, kwnxWritable(a), !kwnxWritable(a))
			}
		}
		// l'altro modello: rifiutato con il nome della scheda giusta, radio intatta
		other := genByID[map[string]string{"kw-nx700": "kw-nx800", "kw-nx800": "kw-nx700"}[id]]
		w := emuFor(other, img)
		for k := 0; k < 2; k++ {
			goSession(t, other, w, func() error {
				var err error
				if k == 0 {
					_, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
				} else {
					_, err = f.Upload(ctx, m, "EMU", mod, func(int, int, string) {})
				}
				if err == nil || !strings.Contains(err.Error(), other.Name) {
					return fmt.Errorf("errore del modello sbagliato (%d): %v", k, err)
				}
				return nil
			})
		}
		if !bytes.Equal(w.image(), radio) {
			t.Errorf("%s: la radio del modello sbagliato è cambiata", id)
		}
		// zona non convenzionale: la lettura è rifiutata, la scrittura non parte
		bad := append([]byte{}, img...)
		zs, _ := f.zones(bad)
		bad[zs[0].addr+1] = 0x32
		b := emuFor(m, bad)
		goSession(t, m, b, func() error {
			if _, _, err := f.Download(ctx, m, "EMU", func(int, int, string) {}); err == nil {
				return fmt.Errorf("zona non convenzionale letta")
			}
			return nil
		})
		if _, err := f.Upload(ctx, m, "EMU-ASSENTE", bad, func(int, int, string) {}); err == nil || strings.Contains(err.Error(), "EMU") {
			t.Errorf("%s: scrittura di una memoria con zone non convenzionali: %v", id, err)
		}
		if _, _, err := f.Download(ctx, m, "EMU-ASSENTE", func(int, int, string) {}); err == nil {
			t.Errorf("%s: lettura da una porta che non esiste: nessun errore", id)
		}
	}
}
