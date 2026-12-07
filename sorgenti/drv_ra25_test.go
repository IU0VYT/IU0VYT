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

// 4.52: Retevis RA25, AnyTone AT-779UV, Radioddity DB20-G (retevis_ra25.py).
// CHIRP ha l'immagine della RA25: per le altre due la stessa con la sigla AT779UV.
func init() {
	chirpFamilyImage["main.ra25Fam"] = "Retevis_RA25.img"
	// L'immagine di CHIRP è di una radio in versione GMRS (trasmette solo fra
	// 462,55 e 467,725 MHz), e le modifiche di prova sono a 145 e 430 MHz: nel
	// confronto si usa la versione a banda intera (la versione GMRS è provata in
	// TestRA25Cable452)
	chirpImagePatch["rt-ra25"] = func(b []byte) { b[8] = 0x00 }
	for _, id := range []string{"at-779uv", "rd-db20g"} {
		chirpImagePatch[id] = func(b []byte) { b[8] = 0x00; copy(b[1:8], "AT779UV") }
	}
}

// La trasmissione disabilitata sul canale: in CHIRP è una voce «extra» del
// canale, che il confronto non usa; il bit resta quello scritto qui
func (f ra25Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, out, i) != nil && ra25Bit(ref, ra25Present, i) {
			f.rec(i).F("tx_off").SetInt(ref, f.rec(i).F("tx_off").Int(out))
		}
	}
}

func TestRA25Cable452(t *testing.T) {
	if ra25Total(true)+16 != ra25Size {
		t.Fatalf("zone lette: %d byte, attesi %d", ra25Total(true)+16, ra25Size)
	}
	m := genByID["rt-ra25"]
	f := m.Fam.(ra25Fam)
	base := ra25Blank(m)
	if !f.Match(m, base) || f.Match(genByID["at-779uv"], base) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0:   {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 0, Name: "R0"},
		7:   {Rx: 433506250, Tx: 433506250, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2, Name: "Ab-12 z"},
		255: {Rx: 145212500, Tx: 145812500, RxTone: "62.5", TxTone: "254.1", Scan: true, Power: 1},
		256: {Rx: 446006250, Tx: 446006250, Power: 0, Name: "PMR 1"},
		499: {Rx: 136000000, Tx: 136000000, Scan: true, Power: 0, Name: "LAST", TxTone: "D000N", RxTone: "D777N"},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	if f.Get(m, base, 1) != nil || f.Get(m, base, 257) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	if base[ra25Present] != 0x81 || base[ra25Present+31] != 0x80 || base[ra25Present+32] != 0x01 || base[ra25Present+62] != 0x08 ||
		base[ra25Scanned] != 0x01 || base[ra25Scanned+32] != 0 {
		t.Errorf("bit dei canali: % X / % X", base[ra25Present:ra25Present+64], base[ra25Scanned:ra25Scanned+64])
	}
	// versione GMRS (10): a 145 MHz si riceve soltanto, a 462,5625 MHz si trasmette
	us := append([]byte{}, base...)
	us[8] = 0x10
	if c := f.Get(m, us, 0); c == nil || !c.TxOff || c.Tx != c.Rx {
		t.Errorf("versione GMRS, canale a 145 MHz: %+v", c)
	}
	if err := f.Set(m, us, 21, &Chan{Rx: 462562500, Tx: 467562500, TxTone: "141.3"}); err != nil {
		t.Fatal(err)
	}
	if c := f.Get(m, us, 21); c == nil || c.TxOff || c.Tx != 467562500 {
		t.Errorf("versione GMRS, canale GMRS: %+v", c)
	}
	// versione di banda 3 (144-146 / 430-440): fuori si riceve soltanto
	eu := append([]byte{}, base...)
	eu[8] = 0x03
	if err := f.Set(m, eu, 20, &Chan{Rx: 156800000, Tx: 156800000}); err != nil {
		t.Fatal(err)
	}
	if c := f.Get(m, eu, 20); c == nil || !c.TxOff || f.rec(20).F("tx_off").Int(eu) != 1 {
		t.Errorf("canale fuori banda: %+v", c)
	}
	// le opzioni del canale restano
	r := f.rec(255)
	r.F("compander").SetInt(base, 1)
	r.F("busychannellockout").SetInt(base, 2)
	r.F("step").SetInt(base, 4)
	c2 := *chs[255]
	c2.Name = "NEW"
	if err := f.Set(m, base, 255, &c2); err != nil || r.F("compander").Int(base) != 1 || r.F("busychannellockout").Int(base) != 2 || r.F("step").Int(base) != 4 {
		t.Error("opzioni del canale perse")
	}
	e := f.emu(m, base).(*ra25Emu)
	emuRun(e, func() {
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		o := genByID["at-779uv"]
		if _, _, err := o.Fam.Download(context.Background(), o, "COM7", noProg); err == nil {
			t.Fatal("la scheda AT-779UV ha letto una RA25")
		}
		img := append([]byte{}, got...)
		if err := f.Set(m, img, 300, &Chan{Rx: 439000000, Tx: 431400000, TxTone: "100.0"}); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, img, 0, nil); err != nil {
			t.Fatal(err)
		}
		// le zone non scritte restano quelle della radio
		img[0x4200] ^= 0x5A
		if _, err := f.Upload(context.Background(), m, "COM7", img, noProg); err != nil {
			t.Fatal(err)
		}
		fin := e.image()
		img[0x4200] ^= 0x5A
		if !bytes.Equal(fin, img) {
			t.Fatal("memoria della radio dopo la scrittura")
		}
		// un'immagine con un'altra versione di banda non si scrive
		img[8] = 0x03
		if _, err := f.Upload(context.Background(), m, "COM7", img, noProg); err == nil {
			t.Fatal("scritta un'immagine di un'altra versione di banda")
		}
	})
}
