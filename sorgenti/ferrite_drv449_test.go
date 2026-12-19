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
	"encoding/hex"
	"strings"
	"testing"
)

func (ferFam) blankImg(m *genModel) []byte { return ferBlankFor(m) }

// record dell'esempio della documentazione dell'autore (canale 1, 146.520 MHz, «Calling 2 m», NFM)
const ferDocRec = "000000006092df0043616c6c696e672032206d000000000001010000000000000000000a0a00000000"

func ferTestRadio(t *testing.T) (*genModel, *ferEmu, []byte) {
	m := genByID["rtl-rt950pro-ferrite"]
	f := ferFam{}
	radio := ferBlank()
	doc, _ := hex.DecodeString(ferDocRec)
	s := f.slot(radio, 0)
	s[0] = 1
	copy(s[1:], doc)
	// canali sparsi, oltre la prima pagina della mappa (1880) e in fondo
	for _, i := range []int{1, 7, 8, 9, 10, 11, 12, 500, 1879, 1880, 1881, 3999} {
		c := &Chan{Rx: 430000000 + int64(i)*12500, Tx: 430000000 + int64(i)*12500 + 1600000, TxTone: "88.5", Name: "CH" + strings.Repeat("x", i%5), Scan: true}
		if err := f.Set(m, radio, i, c); err != nil {
			t.Fatal(err)
		}
	}
	// 4.66: il canale dell'esempio sta nella prima zona, che quindi esiste
	ferPutZones(radio, [][]byte{ferZoneNew("Zona 1")})
	return m, f.emu(m, radio).(*ferEmu), radio
}

func TestFerriteDocRecord449(t *testing.T) {
	m, _, radio := ferTestRadio(t)
	c := ferFam{}.Get(m, radio, 0)
	if c == nil || c.Rx != 146520000 || c.Tx != 146520000 || c.Name != "Calling 2 m" || !c.Narrow || c.Power != 2 || !c.Scan || c.TxOff {
		t.Fatalf("esempio della documentazione letto male: %+v", c)
	}
}

func TestFerriteClone449(t *testing.T) {
	m, e, radio := ferTestRadio(t)
	f := ferFam{}
	var img []byte
	emuRun(e, func() {
		var err error
		if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	if !bytes.Equal(img, radio) {
		t.Fatal("lettura diversa dalla radio")
	}
	// senza modifiche non si scrive niente e non si apre nemmeno la scrittura
	e.log = nil
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if bytes.ContainsAny(e.log, "\x13\x18\x12\x14") {
		t.Fatalf("scrittura senza modifiche: richieste % X", e.log)
	}
	// un canale cambiato, sette nuovi (due pacchetti), due cancellati
	want := []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 Monte", Scan: true, Zone: 1}, // 4.66: la zona è un dato del canale
		{Rx: 433500000, Tx: 433500000, TxTone: "D754I", RxTone: "D023N", Name: "DCS", Narrow: true, Power: 2},
		{Rx: 446006250, Tx: 446006250, RxTone: "123.0", Name: "PMR 1", Power: 1, Scan: true, TxOff: true},
	}
	pos := []int{0, 20, 21}
	for k, c := range want {
		if err := f.Set(m, img, pos[k], c); err != nil {
			t.Fatal(err)
		}
		if g := f.Get(m, img, pos[k]); g == nil || *g != *c {
			t.Fatalf("canale riletto diverso:\n %+v\n %+v", g, c)
		}
	}
	for i := 30; i < 35; i++ {
		c := *want[0]
		if err := f.Set(m, img, i, &c); err != nil {
			t.Fatal(err)
		}
	}
	f.Set(m, img, 500, nil)
	f.Set(m, img, 3999, nil)
	// il canale dell'esempio era NFM con la zona 1: la zona resta, lo stretto no
	if s := f.slot(img, 0); s[1+2] != 0 || s[1+3] != 0 || s[1+24] != 0 || s[1+25] != 0 || s[1+35] != 10 {
		t.Errorf("record del canale 1 dopo la modifica: % X", s[1:])
	}
	e.busy = 3 // la radio risponde «occupato» tre volte: si riprova
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if got := e.image(); !bytes.Equal(got, img) {
		t.Fatal("la radio non ha i canali scritti")
	}
	if len(e.written) != 8 || len(e.deleted) != 2 || e.open {
		t.Errorf("scritti %v, cancellati %v, scrittura rimasta aperta %v", e.written, e.deleted, e.open)
	}
	if n := bytes.Count(e.log, []byte{0x18}); n != 2 {
		t.Errorf("pacchetti di scrittura: %d (attesi 2)", n)
	}
}

func TestFerriteRefusals449(t *testing.T) {
	m, e, _ := ferTestRadio(t)
	f := ferFam{}
	var img []byte
	emuRun(e, func() { img, _, _ = f.Download(context.Background(), m, "EMU", noProg) })
	// un canale che la radio non accetta (passo fuori elenco): il motivo arriva
	// all'utente e la scrittura viene chiusa lo stesso
	f.Set(m, img, 40, &Chan{Rx: 145000000, Tx: 145000000, Name: "A", Scan: true})
	f.slot(img, 40)[1+35] = 99
	emuRun(e, func() {
		_, err := f.Upload(context.Background(), m, "EMU", img, noProg)
		if err == nil || !strings.Contains(err.Error(), "step") {
			t.Fatalf("errore atteso con il motivo della radio, ottenuto %v", err)
		}
	})
	if e.open || len(e.written) != 0 {
		t.Errorf("dopo il rifiuto: scrittura aperta %v, scritti %v", e.open, e.written)
	}
	// una radio con un'altra versione del collegamento non si legge
	e.proto = 4
	emuRun(e, func() {
		if _, _, err := f.Download(context.Background(), m, "EMU", noProg); err == nil || !strings.HasPrefix(err.Error(), "Identificazione") {
			t.Fatalf("errore atteso, ottenuto %v", err)
		}
	})
	// immagine di un'altra radio
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", make([]byte, ferImgSize), noProg); err == nil {
			t.Fatal("immagine non valida accettata")
		}
	})
	// limiti del canale
	for _, c := range []*Chan{{Rx: 145000005, Tx: 145000000}, {Rx: 145000000, Tx: 17000000}, {Rx: 145000000, Tx: 145000000, TxTone: "D999N"}} {
		if err := f.Set(m, ferBlank(), 0, c); err == nil {
			t.Errorf("canale non valido accettato: %+v", c)
		}
	}
}
