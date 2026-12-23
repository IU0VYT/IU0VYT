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
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 4.81: Retevis RA89G / RA89R, canali
func TestRA89Gx481(t *testing.T) {
	m := genByID["rt-ra89g"]
	f := m.Fam.(ra89gFam)
	base := f.blankImg(m)
	if !f.Match(m, base) || f.Match(genByID["rt-ra89r"], base) || !f.Match(genByID["rt-ra89r"], f.blankImg(genByID["rt-ra89r"])) {
		t.Error("riconoscimento dal nome del modello")
	}
	unknown := append([]byte{}, base...)
	copy(unknown[0x1F80:], "ALTRO           ")
	if !f.Match(m, unknown) || !f.Match(genByID["rt-ra89r"], unknown) || f.Match(m, base[:100]) {
		t.Error("riconoscimento con un nome non noto")
	}
	chs := map[int]*Chan{
		0:   {Rx: 462562500, Tx: 462562500, TxTone: "67.0", RxTone: "67.0", Scan: true, Power: 0, Name: "GMRS-01"},
		3:   {Rx: 462725000, Tx: 467725000, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2, Name: "Sedici caratteri"},
		4:   {Rx: 145212500, Tx: 145212500, TxTone: "254.1", Scan: true, Power: 1},
		199: {Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Power: 0, Name: "WX"},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	if f.Get(m, base, 1) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	// canale 1 come nel file di fabbrica: 462,5625 MHz, banda larga, potenza alta, nome in due pezzi
	r0, _ := f.recs(0)
	want := append([]byte{0x7A, 0xD0, 0xC1, 0x02, 0x7A, 0xD0, 0xC1, 0x02, 0x9E, 0x02, 0x9E, 0x02, 0x00, 0x04, 0x04}, "GMRS-0"...)
	if raw := r0.Raw(base); !bytes.Equal(raw, want) || string(base[0x1140:0x114A]) != "1         " || base[0x1F00] != 0x19 || base[0x1F18] != 0x80 || base[0x1F20] != 0x11 {
		t.Errorf("canale 1: % X / %q / mappe %02X %02X %02X", raw, base[0x1140:0x114A], base[0x1F00], base[0x1F18], base[0x1F20])
	}
	// canale 4: ricezione D754I = 0x1EC con il bit 14 della parola di trasmissione; trasmissione D023N = 0x013
	r3, _ := f.recs(3)
	if raw := r3.Raw(base); raw[8] != 0xEC || raw[9] != 0x01 || raw[10] != 0x13 || raw[11] != 0x40 || raw[12] != 0xA0 {
		t.Errorf("canale 4: % X", raw)
	}
	// banda larga: il valore 1 di un canale già presente resta; stretta = 2
	r4, _ := f.recs(4)
	r4.F("wide").SetInt(base, 1)
	if err := f.Set(m, base, 4, chs[4]); err != nil || r4.F("wide").Int(base) != 1 {
		t.Error("banda larga 1 non conservata")
	}
	// il canale spostato resta uguale; la cancellazione toglie solo il bit
	out := append([]byte{}, base...)
	f.PutRec(m, out, 10, f.Rec(m, base, 3))
	if g := f.Get(m, out, 10); g == nil || *g != *chs[3] {
		t.Errorf("canale spostato: %+v", g)
	}
	if err := f.Set(m, out, 10, nil); err != nil || f.Get(m, out, 10) != nil {
		t.Error("cancellazione")
	}
	for _, bad := range []*Chan{{Rx: 145500005, Tx: 145500005}, {Rx: 145500000, Tx: 145500000, TxTone: "30.0"}} {
		if err := f.Set(m, out, 20, bad); err == nil {
			t.Errorf("accettato %+v", bad)
		}
	}
	// fuori dai canali, dai nomi e dalle due mappe non cambia niente
	for a := range base {
		in := a < 200*21 || (a >= 0x1140 && a < 0x1140+2000) || (a >= 0x1F00 && a < 0x1F19) || (a >= 0x1F20 && a < 0x1F39) || (a >= 0x1F80 && a < 0x1F90)
		if !in && base[a] != 0xFF {
			t.Fatalf("byte 0x%04X cambiato", a)
		}
	}
}

// il codice dei pacchetti: valori di confine, somma, pacchetti rovinati
func TestRA89GCodice481(t *testing.T) {
	// dati 79 7A 7B FF 80 → +0x80: F9, FA→FF 0A, FB→FF 0B, 7F, 00; somma 0x7B+0x7A+0x79+0xFF+0x80 = 0xED → 6D
	fr := ra89gEnc(0xEB, []byte{0x79, 0x7A, 0x7B, 0xFF, 0x80})
	want := []byte{0xFE, 0xFE, 0xEE, 0xEF, 0xEB, 0xF9, 0xFF, 0x0A, 0xFF, 0x0B, 0x7F, 0x00, 0x6D, 0xFD}
	if !bytes.Equal(fr, want) {
		t.Fatalf("pacchetto % X", fr)
	}
	cmd, data, ok := ra89gDec(fr)
	if !ok || cmd != 0xEB || !bytes.Equal(data, []byte{0x79, 0x7A, 0x7B, 0xFF, 0x80}) {
		t.Errorf("ritorno % X %v", data, ok)
	}
	// tutti i byte: andata e ritorno, e mai FD o FE dentro
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	fr = ra89gEnc(0xE4, all)
	if in := fr[5 : len(fr)-1]; bytes.IndexByte(in, 0xFD) >= 0 || bytes.IndexByte(in, 0xFE) >= 0 {
		t.Error("FD o FE nei dati in codice")
	}
	if _, data, ok = ra89gDec(fr); !ok || !bytes.Equal(data, all) {
		t.Error("andata e ritorno di tutti i byte")
	}
	for _, bad := range [][]byte{
		{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0x80, 0x81, 0xFD}, // somma sbagliata
		{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0xFF, 0xFD},       // coppia FF tronca
		{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0xFF, 0x20, 0xFD}, // coppia FF con un valore non ammesso
		{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0xFD},             // senza dati
		{0xFE, 0xFE, 0xEF, 0xEE, 0xE6, 0x80, 0x80},       // senza FD
	} {
		if _, _, ok := ra89gDec(bad); ok {
			t.Errorf("accettato % X", bad)
		}
	}
}

// via cavo con la radio simulata: lettura, scrittura, password, blocco a
// distanza, somma sbagliata, modello sbagliato
func TestRA89GCable481(t *testing.T) {
	old := ra89gWait
	ra89gWait = 300 * time.Millisecond
	defer func() { ra89gWait = old }()
	m := genByID["rt-ra89r"]
	f := m.Fam.(ra89gFam)
	base := f.blankImg(m)
	for i := range base { // tutti i valori di byte, anche quelli con la coppia FF
		if i < 0x1F00 || i >= 0x1FA0 {
			base[i] = byte(i*7 + i>>9)
		}
	}
	noProg := func(int, int, string) {}
	bg := context.Background()
	e := f.emu(m, base).(*ra89gEmu)
	emuRun(e, func() {
		got, note, err := f.Download(bg, m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) || !strings.Contains(note, "RA89R") {
			t.Fatalf("lettura: %v %q", err, note)
		}
		if e.read != 24 || !e.ended {
			t.Errorf("blocchi letti %d, fine %v", e.read, e.ended)
		}
		for i := range got {
			got[i] ^= 0xA5
		}
		if _, err := f.Upload(bg, m, "COM7", got, noProg); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(e.image(), got) || e.wrote != 24 || !e.ended {
			t.Errorf("scrittura: blocchi %d, fine %v", e.wrote, e.ended)
		}
		if _, err := f.Upload(bg, m, "COM7", got[:100], noProg); err == nil {
			t.Error("immagine corta accettata")
		}
	})
	e = f.emu(m, base).(*ra89gEmu)
	e.badSum = 3
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil {
			t.Error("blocco con la somma sbagliata accettato")
		}
	})
	e = f.emu(m, base).(*ra89gEmu)
	e.stun = "4B"
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "bloccata a distanza") {
			t.Errorf("radio bloccata: %v", err)
		}
	})
	e = f.emu(m, base).(*ra89gEmu)
	e.pw = []byte{0x00, 0x12, 0xAB, 0xCD}
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "scrivila nella finestra") {
			t.Errorf("senza password: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "999"), m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non è quella della radio") {
			t.Errorf("password sbagliata: %v", err)
		}
		if _, _, err := f.Download(withProgPw(bg, "12G4"), m, "COM7", noProg); err == nil {
			t.Error("password con caratteri non ammessi accettata")
		}
		got, _, err := f.Download(withProgPw(bg, "12abcd"), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Errorf("lettura con la password: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "0012ABCD"), m, "COM7", base, noProg); err != nil {
			t.Errorf("scrittura con la password: %v", err)
		}
	})
	if d := m.def(); d.ProgPw != 8 {
		t.Error("casella della password nella finestra del cavo")
	}
	// una RA89 (sigla «UV99») non risponde a questo saluto
	ra := genByID["rt-ra89"]
	emuRun(ra.Fam.(thuv88Fam).emu(ra, nil), func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil {
			t.Error("letta una RA89 con la scheda RA89R")
		}
	})
}

// TestRA89GFabbrica481: i file di fabbrica del programma del costruttore
// (RA89G_ICF e RA89R_ICF = percorsi dei DefaulFile.icf; non sono nel pacchetto)
// letti come memoria devono dare i canali giusti e riscriversi uguali.
func TestRA89GFabbrica481(t *testing.T) {
	for id, env := range map[string]string{"rt-ra89g": "RA89G_ICF", "rt-ra89r": "RA89R_ICF"} {
		p := os.Getenv(env)
		if p == "" {
			t.Skip("servono RA89G_ICF e RA89R_ICF")
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		m := genByID[id]
		f := m.Fam.(ra89gFam)
		img := bytes.Repeat([]byte{0xFF}, ra89gSize)
		lines := strings.FieldsFunc(string(raw), func(r rune) bool { return r == '\r' || r == '\n' })
		for _, l := range lines[3:] {
			if len(l) < 6 {
				continue
			}
			a, e1 := strconv.ParseUint(l[:4], 16, 32)
			n, e2 := strconv.ParseUint(l[4:6], 16, 32)
			if e1 != nil || e2 != nil || len(l) < 6+2*int(n) || int(a)+int(n) > len(img) {
				continue
			}
			for k := 0; k < int(n); k++ {
				v, _ := strconv.ParseUint(l[6+2*k:8+2*k], 16, 8)
				img[int(a)+k] = byte(v)
			}
		}
		if !f.Match(m, img) || f.model(img) != m.Model {
			t.Errorf("%s: modello nella memoria %q", id, f.model(img))
		}
		n := 0
		var first, last *Chan
		for i := 0; i < m.Slots; i++ {
			c := f.Get(m, img, i)
			if c == nil {
				continue
			}
			n++
			if first == nil {
				first = c
			}
			last = c
			if !m.inBands(c.Rx) || !m.inBands(c.Tx) || c.Name == "" || c.TxTone != "" || c.RxTone != "" {
				t.Errorf("%s canale %d: %+v", id, i+1, c)
			}
			out := append([]byte{}, img...)
			if err := f.Set(m, out, i, c); err != nil || !bytes.Equal(out, img) {
				t.Errorf("%s canale %d riscritto diverso: %v %s", id, i+1, err, diffRanges(img, out))
			}
		}
		t.Logf("%s: %d canali, primo %+v, ultimo %+v", id, n, first, last)
		switch id {
		case "rt-ra89g": // 22 canali GMRS e 24 dei ponti
			if n != 46 || first.Name != "GMRS-01" || first.Rx != 462562500 || last.Name != "RPT-24" || last.Tx != last.Rx+5000000 {
				t.Errorf("RA89G: %d canali", n)
			}
		case "rt-ra89r":
			if n != 4 || first.Name != "CH-01" || first.Rx != 144975000 {
				t.Errorf("RA89R: %d canali", n)
			}
		}
	}
}
