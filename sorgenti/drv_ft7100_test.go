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
	"strings"
	"testing"
)

// (solo prove) in CHIRP i canali si leggono dalle due sotto-radio: la mappa non
// si confronta campo per campo
func (ft71Fam) chirpNoLayout() {}

// chirpEncodeFix (solo prove): la differenza voluta da ft7100.py. CHIRP lascia
// «mostra il nome» com'era prima della modifica (lo riscrive dalle opzioni del
// canale appena letto); qui un canale scritto mostra il nome se ne ha uno.
func (f ft71Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for k := 0; k < 260; k++ {
		r := ft71Mem.F("memory").I(k)
		if !r.F("is_used").Bool(ref) || bytes.Equal(r.Raw(base), r.Raw(ref)) {
			continue
		}
		r.F("show_name").SetBool(ref, strings.TrimSpace(r.F("name").Str(ref)) != "")
	}
}

// 4.81: Yaesu FT-7100M (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano)
func TestYaesuFT7100x481(t *testing.T) {
	m := genByID["ys-ft7100"]
	f := m.Fam.(ft71Fam)
	// radio con 3 canali VHF e 2 UHF: i limiti di scansione stanno fra le due bande
	img := make([]byte, ft71Size)
	copy(img[ft71IDAt:], ft71ID)
	img[0x20], img[0x22], img[0x24], img[0x26] = 3, 13, 2, 12
	if !f.Match(m, img) {
		t.Fatal("immagine non riconosciuta")
	}
	for i, want := range map[int]int{0: 0, 2: 2, 3: -1, 119: -1, 120: 13, 121: 14, 122: -1, 239: -1} {
		if got := f.idx(img, i); got != want {
			t.Errorf("posizione %d: canale %d della memoria, atteso %d", i+1, got, want)
		}
		if f.lockedSlotImg(m, img, i) != (want < 0) {
			t.Errorf("posizione %d: blocco sbagliato", i+1)
		}
	}
	vhf := &Chan{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0", Power: 0}
	uhf := &Chan{Rx: 430700000, Tx: 435700000, TxTone: "D023N", RxTone: "D023N", Scan: false, Name: "RU1", Power: 3}
	if err := f.Set(m, img, 2, vhf); err != nil {
		t.Fatal(err)
	}
	if err := f.Set(m, img, 121, uhf); err != nil {
		t.Fatal(err)
	}
	for i, c := range map[int]*Chan{2: vhf, 121: uhf} {
		if g := f.Get(m, img, i); g == nil || g.Rx != c.Rx || g.Tx != c.Tx || g.TxTone != c.TxTone || g.RxTone != c.RxTone ||
			g.Scan != c.Scan || g.Name != c.Name || g.Power != c.Power {
			t.Errorf("posizione %d riletta: %+v", i+1, g)
		}
	}
	// 145,600 MHz −600 kHz, subtono 88,5 Hz, potenza alta, con il nome: byte del canale 3
	want := []byte{0x82, 0x00, 0x00, 0xAE, 0xAD, 0x08, 0x40, 0x86, 0xA4, 0x08, 0x3C, 0x00, 0x00, 0x21, 0x08, 0x00, 0x03, 0x00, 'R', '0', ' ', ' ', ' ', ' ', 0, 0}
	if r := ft71Mem.F("memory").I(2).Raw(img); !bytes.Equal(r, want) {
		t.Errorf("canale 3: % X", r)
	}
	// un canale nuovo oltre quelli della radio non si scrive, e i contatori non cambiano
	if err := f.Set(m, img, 3, vhf); err == nil || !strings.Contains(err.Error(), "3 canali") {
		t.Errorf("canale oltre quelli della radio: %v", err)
	}
	if err := f.Set(m, img, 3, nil); err != nil {
		t.Errorf("cancellazione di una posizione che non esiste: %v", err)
	}
	if img[0x20] != 3 || img[0x22] != 13 || img[0x24] != 2 || img[0x26] != 12 {
		t.Error("contatori cambiati")
	}
	// banda sbagliata (controllo dell'interfaccia)
	if err := f.LockedImg(m, img, 0, nil, uhf); err == nil {
		t.Error("frequenza UHF accettata nella metà VHF")
	}
	if err := f.LockedImg(m, img, 120, nil, uhf); err != nil {
		t.Error(err)
	}
	// toni che la radio non ha; scostamento non in decine di kHz = frequenza separata
	for _, c := range []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D025N"},
	} {
		if err := f.Set(m, img, 0, c); err == nil {
			t.Errorf("accettato %+v", c)
		}
	}
	odd := &Chan{Rx: 145500000, Tx: 145512500, Scan: true}
	if err := f.Set(m, img, 0, odd); err != nil {
		t.Fatal(err)
	}
	r := ft71Mem.F("memory").I(0)
	if g := f.Get(m, img, 0); g == nil || g.Tx != odd.Tx || !r.F("is_split").Bool(img) {
		t.Errorf("scostamento di 12,5 kHz: %+v", g)
	}
	// cancellazione: il posto resta, vuoto
	if err := f.Set(m, img, 0, nil); err != nil || f.Get(m, img, 0) != nil || f.idx(img, 0) != 0 {
		t.Error("cancellazione")
	}
	// contatori non credibili: nessuna posizione
	bad := append([]byte{}, img...)
	bad[0x20] = 200
	if f.idx(bad, 0) >= 0 || f.Get(m, bad, 0) != nil {
		t.Error("contatori non credibili accettati")
	}
}

// via cavo: lettura e scrittura con la radio simulata, cavo senza ritorno, radio
// che smette di confermare
func TestYaesuFT7100Cable481(t *testing.T) {
	m := genByID["ys-ft7100"]
	f := m.Fam.(ft71Fam)
	radio := make([]byte, ft71Size)
	for i := range radio {
		radio[i] = byte(i*5 + i>>7)
	}
	copy(radio[ft71IDAt:], ft71ID)
	e := f.emu(m, radio).(*ft71Emu)
	nop := func(int, int, string) {}
	emuRun(e, func() {
		img, _, err := f.Download(context.Background(), m, "COMx", nop)
		if err != nil || !bytes.Equal(img, radio) {
			t.Fatalf("lettura: %v", err)
		}
		for i := range img {
			if i < ft71IDAt || i >= ft71IDAt+len(ft71ID) {
				img[i] ^= 0x3C
			}
		}
		if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(e.image(), img) || e.writes != 1 {
			t.Error("memoria della radio diversa da quella scritta")
		}
	})
	e.noEcho = true
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "COMx", radio, nop); err == nil || !strings.Contains(err.Error(), "cavo") {
			t.Errorf("cavo senza ritorno: %v", err)
		}
	})
	e.noEcho, e.noAck = false, 5
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "COMx", radio, nop); err == nil {
			t.Error("scrittura riuscita con la radio che non conferma")
		}
	})
	if e.writes != 1 {
		t.Error("memoria cambiata da una scrittura interrotta")
	}
	// un'immagine di un altro modello non parte
	if _, err := f.Upload(context.Background(), m, "COMx", make([]byte, ft71Size), nop); err == nil {
		t.Error("immagine senza il nome della radio accettata")
	}
}
