// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
)

// rt27Vec: canali codificati dal programma del costruttore «RETEVIS RT27 CE» 1.0 con la
// taratura di rt27EmuCal (le sue funzioni di salvataggio eseguite sugli stessi dati): i
// 21 byte devono essere identici. alt: bit 5 delle opzioni nella versione 3.
var rt27Vec = []struct {
	ver             int
	rx, tx          int64
	rt, tt          string
	high, wide, alt bool
	rec             string
}{
	{2, 446006250, 446006250, "", "", true, false, false, "6ce364006ce3640000000000000000000020c11b34"},
	{2, 446018750, 446018750, "88.5", "88.5", false, false, false, "6ce42c006ce42c0003752292037522920500541b34"},
	{2, 446031250, 446031250, "D023N", "D023N", true, true, false, "6ce4f4006ce4f40000640e3700640e370a30c11b64"},
	{2, 446093750, 446093750, "D754I", "100.0", false, true, false, "6ce8dc006ce8dc000064307d03e827100710541b64"},
	{2, 433500000, 433500000, "254.1", "D411I", true, true, false, "69d5c00069d5c00009ed63420037b4880d30bf1963"},
	{2, 438700000, 431100000, "67.0", "", true, false, false, "6b1ac000693fc000029e1a2c000000000120be1833"},
	{2, 479987500, 470000000, "D754N", "D023I", false, false, false, "752f380072bf0000001bcf82001bf1c80e00462937"},
	{2, 400012500, 400012500, "", "131.8", true, true, false, "61a8c80061a8c800000000000526337c0430b02060"},
	{3, 446006250, 446006250, "", "", true, false, false, "893b91b9893b91b900000000000000000010c11b34"},
	{3, 446018750, 446018750, "88.5", "88.5", false, false, false, "893c8dc8893c8dc8037509d0037504e80500541b34"},
	{3, 446031250, 446031250, "D023N", "D023N", true, true, true, "893d89d8893d89d806400e3701bf01c80a38c11b64"},
	{3, 446093750, 446093750, "D754I", "100.0", false, true, true, "89427627894276270643007d03e8058b0728541b64"},
	{3, 433500000, 433500000, "254.1", "D411I", true, true, false, "856276278562762709ed1c2e077609090d18bf1963"},
	{3, 438700000, 431100000, "67.0", "", true, false, false, "86fc0fc084a56a56029e076e000000000110be1833"},
	{3, 479987500, 470000000, "D754N", "D023I", false, false, true, "93b03f03909d89d801bc0f8206400e370e20462937"},
	{3, 400012500, 400012500, "", "131.8", true, true, false, "7b14ad4a7b14ad4a000000000526074f0418b02060"},
}

func TestRt27Vettori499(t *testing.T) {
	m := genByID["rt-rt27"]
	f := m.Fam.(rt27Fam)
	for n, v := range rt27Vec {
		img := f.blankImg(m)
		img[rt27VerOff] = byte(v.ver)
		copy(img[rt27CalOff:], rt27EmuCal())
		if v.alt { // il bit 5 delle opzioni è della radio: si conserva
			r := rt27Rec(img, 3)
			r[0], r[17] = 1, 0x20
		}
		c := &Chan{Rx: v.rx, Tx: v.tx, RxTone: v.rt, TxTone: v.tt, Power: 2, Narrow: !v.wide, Scan: n%2 == 0}
		if v.high {
			c.Power = 0
		}
		if err := f.Set(m, img, 3, c); err != nil {
			t.Fatalf("vettore %d: %v", n, err)
		}
		if got := hex.EncodeToString(rt27Rec(img, 3)); got != v.rec {
			t.Errorf("vettore %d (versione %d):\n ottenuto %s\n atteso   %s", n, v.ver, got, v.rec)
		}
		if w := rt27Scan(img); (w == 8) != c.Scan || w&^8 != 0 {
			t.Errorf("vettore %d: parola di scansione %04X", n, w)
		}
		g := f.Get(m, img, 3)
		if g == nil || g.Rx != v.rx || g.Tx != v.tx || g.RxTone != v.rt || g.TxTone != v.tt || g.Power != c.Power || g.Narrow != c.Narrow || g.Scan != c.Scan {
			t.Errorf("vettore %d: riletto %+v", n, g)
		}
	}
}

// tutti i toni e tutti i codici, nei due versi, nelle due versioni e nei due formati
// della versione 3: quello che si scrive si rilegge; cancellare azzera i 21 byte
func TestRt27Toni499(t *testing.T) {
	m := genByID["rt-rt27"]
	f := m.Fam.(rt27Fam)
	var tones []string
	for _, v := range ctcssList {
		tones = append(tones, genTone{Mode: "Tone", Hz10: v}.String())
	}
	for _, c := range dtcsCodes {
		tones = append(tones, genTone{Mode: "DTCS", Code: c}.String(), genTone{Mode: "DTCS", Code: c, Inv: true}.String())
	}
	for _, ver := range []byte{2, 3} {
		for _, opt := range []byte{0, 0x20} {
			img := f.blankImg(m)
			img[rt27VerOff] = ver
			copy(img[rt27CalOff:], rt27EmuCal())
			for k, tn := range tones {
				r := rt27Rec(img, 0)
				for i := range r {
					r[i] = 0
				}
				// opzioni che sono della radio: versione 2 bit 2, 3 e 6; versione 3 bit 0, 1, 2 e 5
				keep, mask := byte(0x4C), byte(0x4C)
				if ver == 3 {
					r[16], keep, mask = 0x50, opt|0x07, 0x27
				}
				r[0], r[17] = 1, keep
				other := tones[(k*7+3)%len(tones)]
				c := &Chan{Rx: 446006250 + int64(k%16)*12500, Tx: 446006250, RxTone: tn, TxTone: other, Power: 0}
				if err := f.Set(m, img, 0, c); err != nil {
					t.Fatalf("%s: %v", tn, err)
				}
				g := f.Get(m, img, 0)
				if g == nil || g.RxTone != tn || g.TxTone != other || g.Rx != c.Rx || g.Tx != c.Tx {
					t.Fatalf("versione %d, opzioni %02X, %s / %s: riletto %+v", ver, opt, tn, other, g)
				}
				if r[17]&mask != keep {
					t.Fatalf("versione %d: opzioni della radio non conservate (%02X invece di %02X)", ver, r[17]&mask, keep)
				}
				if ver == 3 && r[16]&0xF0 != 0x50 {
					t.Fatalf("versione 3: mezzo byte alto del tipo dei toni non conservato (%02X)", r[16])
				}
			}
			if err := f.Set(m, img, 0, nil); err != nil || !bytes.Equal(rt27Rec(img, 0), make([]byte, rt27RecLen)) || f.Get(m, img, 0) != nil {
				t.Fatal("cancellazione: i 21 byte devono essere a zero")
			}
		}
	}
	img := f.blankImg(m)
	for _, bad := range []int64{446006251, 446006300} {
		if err := f.Set(m, img, 0, &Chan{Rx: bad, Tx: bad}); err == nil {
			t.Errorf("frequenza %d accettata", bad)
		}
	}
	img[rt27VerOff] = 3
	if err := f.Set(m, img, 0, &Chan{Rx: 446006300, Tx: 446006300}); err == nil {
		t.Error("versione 3: frequenza fuori passo accettata")
	}
	for hz := int64(400000000); hz <= 480000000; hz += 6250 {
		if rt27Freq3Dec(rt27Freq3Enc(hz)) != hz {
			t.Fatalf("versione 3: %d non torna", hz)
		}
	}
	for hz := int64(400000000); hz <= 480000000; hz += 5000 {
		if rt27Freq3Dec(rt27Freq3Enc(hz)) != hz {
			t.Fatalf("versione 3: %d non torna", hz)
		}
	}
}

func rt27WithEmu(t *testing.T, e *rt27Emu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

func TestRt27Cavo499(t *testing.T) {
	m := genByID["rt-rt27"]
	f := m.Fam.(rt27Fam)
	ctx := context.Background()
	for _, ver := range []int{2, 3} {
		e := newRt27Emu(ver, nil)
		e.img[0x05], e.img[0x22] = 0x5A, 0x77 // impostazioni della radio: non si devono perdere
		for i := 0; i < 3; i++ {
			_ = f.Set(m, e.img, i, &Chan{Rx: 446006250 + int64(i)*12500, Tx: 446006250 + int64(i)*12500, Scan: true})
		}
		done := rt27WithEmu(t, e)
		got, _, err := f.Download(ctx, m, "COM7", noProg)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, e.image()) || int(got[rt27VerOff]) != ver || e.pwdRd != 2 {
			t.Fatalf("versione %d: lettura diversa dalla memoria della radio", ver)
		}
		want := append([]byte{}, got...)
		if err := f.Set(m, want, 1, nil); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, want, 9, &Chan{Rx: 446093750, Tx: 446093750, RxTone: "D023N", TxTone: "D023N", Power: 2, Narrow: true}); err != nil {
			t.Fatal(err)
		}
		e.wrote = nil
		if _, err := f.Upload(ctx, m, "COM7", want, noProg); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(e.image(), want) {
			t.Fatalf("versione %d: memoria della radio diversa da quella scritta", ver)
		}
		// due blocchi di impostazioni (con la parola di scansione) e i 21 dei canali
		if len(e.wrote) != 23 || e.wrote[0] != 0x4000 || e.wrote[1] != 0x4010 || e.wrote[2] != 0x8080 || e.wrote[22] != 0x81C0 {
			t.Fatalf("versione %d: blocchi scritti % X", ver, e.wrote)
		}
		// file letto da un'altra radio (taratura diversa) o con un'altra versione: niente si scrive
		e.wrote = nil
		other := append([]byte{}, want...)
		other[rt27CalOff+2]++
		if _, err := f.Upload(ctx, m, "COM7", other, noProg); err == nil || !strings.Contains(err.Error(), "taratura") || len(e.wrote) != 0 {
			t.Fatalf("taratura diversa: %v, blocchi scritti %d", err, len(e.wrote))
		}
		other = append([]byte{}, want...)
		other[rt27VerOff] ^= 1
		if _, err := f.Upload(ctx, m, "COM7", other, noProg); err == nil || !strings.Contains(err.Error(), "versione") || len(e.wrote) != 0 {
			t.Fatalf("versione diversa: %v, blocchi scritti %d", err, len(e.wrote))
		}
		// una scheda nuova (senza taratura) non si scrive
		if _, err := f.Upload(ctx, m, "COM7", f.blankImg(m), noProg); err == nil || len(e.wrote) != 0 {
			t.Fatalf("scheda nuova: %v", err)
		}
		done()
	}
	// prima versione della memoria e risposta sconosciuta: ci si ferma con un messaggio
	for letter, word := range map[byte]string{'C': "prima versione", 'X': "non riconosciuta"} {
		e := newRt27Emu(2, nil)
		e.letter = letter
		done := rt27WithEmu(t, e)
		if _, _, err := f.Download(ctx, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), word) {
			t.Fatalf("risposta %c: %v", letter, err)
		}
		done()
	}
}
