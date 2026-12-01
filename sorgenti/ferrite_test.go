// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"encoding/hex"
	"math/rand"
	"testing"
)

// valori di controllo indipendenti dal nostro codice: il CRC-16/CCITT-FALSE di
// «123456789» è 0x29B1 (valore di riferimento dell'algoritmo); l'esempio del
// canale è quello della pagina di documentazione di Ferrite
func TestFerriteCodec449(t *testing.T) {
	if c := ferCRC([]byte("123456789")); c != 0x29B1 {
		t.Fatalf("CRC %04X", c)
	}
	// COBS: esempi classici
	for _, c := range [][2]string{{"00", "0101"}, {"0000", "010101"}, {"11220033", "031122023300"[:10]}, {"11223344", "0511223344"}, {"11000000", "0211010101"}} {
		in, _ := hex.DecodeString(c[0])
		want, _ := hex.DecodeString(c[1])
		got := cobsEncode(in)
		if !bytes.Equal(got, want) {
			t.Errorf("COBS %s → %x, atteso %s", c[0], got, c[1])
		}
		back, err := cobsDecode(got)
		if err != nil || !bytes.Equal(back, in) {
			t.Errorf("COBS ritorno %s → %x %v", c[0], back, err)
		}
	}
	// andata e ritorno su dati a caso, anche con tratti di 254 e più byte senza zeri
	r := rand.New(rand.NewSource(7))
	for n := 0; n < 600; n++ {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Intn(256))
			if n%3 == 0 && b[i] == 0 {
				b[i] = 1
			}
		}
		e := cobsEncode(b)
		if bytes.IndexByte(e, 0) >= 0 {
			t.Fatalf("zero nel codificato, n=%d", n)
		}
		d, err := cobsDecode(e)
		if err != nil || !bytes.Equal(d, b) {
			t.Fatalf("andata e ritorno, n=%d: %v", n, err)
		}
	}
	// pacchetto
	f, err := ferFrame(0x17, 9, []byte{2, 0, 0, 5, 0})
	if err != nil || f[len(f)-1] != 0 || bytes.IndexByte(f[:len(f)-1], 0) >= 0 {
		t.Fatalf("pacchetto %x %v", f, err)
	}
	typ, seq, p, err := ferParse(f[:len(f)-1])
	if err != nil || typ != 0x17 || seq != 9 || !bytes.Equal(p, []byte{2, 0, 0, 5, 0}) {
		t.Fatalf("lettura %x %d %x %v", typ, seq, p, err)
	}
	bad := append([]byte{}, f[:len(f)-1]...)
	bad[3] ^= 0x40
	if _, _, _, err := ferParse(bad); err == nil {
		t.Error("pacchetto rovinato accettato")
	}
	if _, err := ferFrame(1, 0, make([]byte, 241)); err == nil {
		t.Error("dati troppo lunghi accettati")
	}
}

func TestFerriteChannel449(t *testing.T) {
	// esempio della documentazione: canale 1, 146.520 MHz, «Calling 2 m», NFM
	ex, _ := hex.DecodeString("000000006092df0043616c6c696e672032206d000000000001010000000000000000000a0a00000000")
	if len(ex) != ferChanLen {
		t.Fatalf("esempio di %d byte", len(ex))
	}
	c, err := ferChanDecode(ex)
	if err != nil {
		t.Fatal(err)
	}
	if c.Num != 1 || c.Zone != 1 || c.RxHz != 146520000 || c.Name != "Calling 2 m" || c.Mode != 1 || c.RxTone != 0 || c.TxTone != 0 || c.Offset != 0 || c.Power != 0 || c.Split {
		t.Fatalf("esempio letto male: %+v", *c)
	}
	// riscritto senza modifiche: identico byte per byte
	out, err := c.encode()
	if err != nil || !bytes.Equal(out, ex) {
		t.Fatalf("riscrittura: %x %v", out, err)
	}
	// modifiche: ponte a -600 kHz con tono 88,5 Hz, potenza alta, canale 4000 senza zona
	c.Num, c.Zone, c.RxHz, c.Name, c.Mode, c.TxTone, c.Offset, c.Power = 4000, 0, 145750000, "R6", 0, 885, -600000, 2
	out, err = c.encode()
	if err != nil {
		t.Fatal(err)
	}
	d, err := ferChanDecode(out)
	if err != nil || d.Num != 4000 || d.Zone != 0 || d.RxHz != 145750000 || d.Name != "R6" || d.Mode != 0 || d.TxTone != 885 || d.Offset != -600000 || d.Power != 2 {
		t.Fatalf("modifica: %+v %v", d, err)
	}
	if out[25] != 0 || out[35] != ex[35] || out[36] != ex[36] {
		t.Errorf("byte non nostri cambiati o «stretto» rimasto: %x", out)
	}
	// rifiuti
	for _, f := range []func(x *ferChan){
		func(x *ferChan) { x.Num = 4001 }, func(x *ferChan) { x.RxHz = 145750005 }, func(x *ferChan) { x.Name = "nome troppo lungo!" },
		func(x *ferChan) { x.Name = "è" }, func(x *ferChan) { x.Power = 3 }, func(x *ferChan) { x.Zone = 513 },
	} {
		x := *d
		f(&x)
		if _, err := x.encode(); err == nil {
			t.Errorf("accettato un canale non valido: %+v", x)
		}
	}
	if _, err := ferChanDecode(ex[:30]); err == nil {
		t.Error("record corto accettato")
	}
}
