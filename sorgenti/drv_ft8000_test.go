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
func (ft8kFam) chirpNoLayout() {}

// 4.64: Yaesu FT-8000R (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano)
func TestYaesuFT8000x464(t *testing.T) {
	good := []*Chan{
		{Rx: 145500000, Tx: 145500000, Scan: true, Power: 0},
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 1},
		{Rx: 145612500, Tx: 145012500, TxTone: "250.3", RxTone: "250.3", Scan: false, Power: 2},
		{Rx: 118100000, Tx: 118100000, Scan: true},
		{Rx: 146520000, Tx: 433500000, Scan: true}, // trasmissione su una frequenza separata
		{Rx: 430700000, Tx: 435700000, TxTone: "67.0", Scan: true},
		{Rx: 433502500, Tx: 433502500, Scan: true, Power: 2},
		{Rx: 439975000, Tx: 438375000, TxTone: "100.0", RxTone: "100.0", Scan: true},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
		{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D023N"},
		{Rx: 145500000, Tx: 145500000, TxTone: "159.8"}, // non è fra i 39 subtoni
		{Rx: 145501000, Tx: 145501000},
		{Rx: 145500000, Tx: 145601000},
	}
	m, img := giro455(t, "ys-ft8000", 10, good, bad)
	f := m.Fam.(ft8kFam)
	if img[ft8kSize-1] != ft8kSum(img) {
		t.Error("somma di controllo non aggiornata")
	}
	// 145,600 MHz −600 kHz, subtono 88,5 Hz, potenza media: byte del canale 12
	if r := f.rec(11).Raw(img); !bytes.Equal(r, []byte{0x20, 0x48, 0x16, 0x37, 0x80, 0x00, 0x17, 0x70, 0x40}) {
		t.Errorf("canale 12: % X", r)
	}
	// canale cancellato: nascosto, con la frequenza di riposo del suo lato
	for _, n := range []int{3, 77} {
		if err := f.Set(m, img, n, good[0]); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, img, n, nil); err != nil || f.Get(m, img, n) != nil {
			t.Fatalf("canale %d non cancellato", n+1)
		}
		r := f.rec(n)
		if !r.F("masked").Bool(img) || r.F("freq").Int(img)*100 != ft8kRest[n/50] {
			t.Errorf("canale %d cancellato: % X", n+1, r.Raw(img))
		}
	}
	// copia «working»: si aggiorna solo se il ricevitore mostra proprio quel canale
	st := ft8kMem.F("left")
	st.F("memory_mode").SetInt(img, 1)
	st.F("memory_tune").SetInt(img, 0)
	st.F("home_mode").SetInt(img, 0)
	st.F("current_memory").SetInt(img, 20)
	w := append([]byte{}, st.F("working").Raw(img)...)
	nc := &Chan{Rx: 144800000, Tx: 144800000, Scan: true}
	if err := f.Set(m, img, 19, nc); err != nil || !bytes.Equal(w, st.F("working").Raw(img)) {
		t.Error("copia «working» cambiata scrivendo un altro canale")
	}
	if err := f.Set(m, img, 20, nc); err != nil || !bytes.Equal(f.rec(20).Raw(img), st.F("working").Raw(img)) {
		t.Error("copia «working» non aggiornata")
	}
	st.F("memory_tune").SetInt(img, 1)
	w = append([]byte{}, st.F("working").Raw(img)...)
	if err := f.Set(m, img, 20, good[1]); err != nil || !bytes.Equal(w, st.F("working").Raw(img)) {
		t.Error("copia «working» cambiata con la sintonia da memoria attiva")
	}
	// impostazioni: dopo una modifica la somma di controllo torna giusta
	if settingsFor("ys-ft8000", img) == nil {
		t.Error("mancano le impostazioni")
	}
	img[0x0F] ^= 0x01
	if f.afterSettings(img); img[ft8kSize-1] != ft8kSum(img) {
		t.Error("somma di controllo non aggiornata dopo le impostazioni")
	}
	// ogni lato accetta solo la sua banda
	if f.Locked(m, 3, nil, good[5]) == nil || f.Locked(m, 60, nil, good[0]) == nil || f.Locked(m, 3, nil, good[0]) != nil ||
		f.Locked(m, 60, nil, good[5]) != nil || f.trySlot(m, good[0]) != 0 || f.trySlot(m, good[5]) != 50 {
		t.Error("controllo della banda dei due lati")
	}
	// lettura con i due byte 00 FC davanti
	ctx := context.Background()
	e := f.emu(m, img).(*ft8kEmu)
	e.prefix = true
	var got []byte
	goSession(t, m, e, func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if !bytes.Equal(got, e.image()) {
		t.Error("lettura con 00 FC diversa dalla memoria della radio")
	}
	// cavo che non rimanda indietro i byte: la scrittura si ferma subito e la radio non cambia
	u := f.emu(m, img).(*ft8kEmu)
	u.noEcho = true
	a, b := newPipe()
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	go u.serve(b)
	_, err := f.Upload(ctx, m, "EMU", got, func(int, int, string) {})
	openPortFunc = old
	a.Close()
	if err == nil || !strings.Contains(err.Error(), "non conferma i dati") || u.writes != 0 {
		t.Errorf("scrittura senza eco: %v", err)
	}
}
