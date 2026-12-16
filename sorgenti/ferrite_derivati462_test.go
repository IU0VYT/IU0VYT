//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// 4.62: un firmware derivato da Ferrite (compilazione non ufficiale, per esempio
// Hiram) si gestisce per i soli canali: il record delle impostazioni non viene
// letto, la tabella non viene offerta e in scrittura le impostazioni di un file
// preso da un Ferrite ufficiale non vengono mandate.
func TestFerriteDerivati462(t *testing.T) {
	m := genByID["rtl-rt950pro-ferrite"]
	f := m.Fam.(ferFam)
	rec := ferSetTestRec(414)
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...), build: 0x41}
	undoE := ferSetOpen(e)
	img, note, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if note != ferUnofficialNote || !ferDerived(img) {
		t.Errorf("firmware derivato non segnalato: %q", note)
	}
	// 4.63: le impostazioni in comune si leggono; il tema ha quattro scelte
	tab := settingsFor(m.ID, img)
	if len(ferGetSettings(img)) != 414 || tab == nil || !strings.HasSuffix(tab.Class, "-414-d") {
		t.Fatalf("impostazioni del firmware derivato non offerte (%v)", tab)
	}
	themes := 0
	for _, it := range tab.Settings {
		if it.Key == "theme" {
			themes = len(it.Options)
		}
	}
	if themes != 4 {
		t.Fatalf("temi del firmware derivato: %d invece di 4", themes)
	}
	// modifica di una voce in comune e scrittura sulla stessa radio: arriva
	r := append([]byte(nil), ferGetSettings(img)...)
	r[75] ^= 0x01 // formato dell'ora
	ferPutSettings(img, r)
	if wnote, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil || wnote == ferMixNote {
		t.Fatalf("scrittura sul firmware derivato: %v %q", err, wnote)
	}
	if !bytes.Equal(e.set, r) {
		t.Fatal("le impostazioni in comune non sono arrivate al firmware derivato")
	}
	undoE()
	// un file letto da un Ferrite ufficiale, con le impostazioni cambiate, scritto
	// su una radio con il firmware derivato: il record della radio non cambia
	e2 := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...)}
	undo := ferSetOpen(e2)
	off, _, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if t2 := settingsFor(m.ID, off); ferDerived(off) || t2 == nil || strings.HasSuffix(t2.Class, "-d") {
		t.Fatal("un Ferrite ufficiale preso per derivato")
	}
	r2 := append([]byte(nil), ferGetSettings(off)...)
	r2[75] ^= 0x01
	ferPutSettings(off, r2)
	// file derivato su radio ufficiale: non scritto
	before := append([]byte(nil), e2.set...)
	if wnote, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil || wnote != ferMixNote || !bytes.Equal(e2.set, before) {
		t.Fatalf("file derivato su Ferrite ufficiale: %v %q", err, wnote)
	}
	undo()
	e3 := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...), build: 0x41}
	defer ferSetOpen(e3)()
	if wnote, err := f.Upload(context.Background(), m, "EMU", off, noProg); err != nil || wnote != ferMixNote || !bytes.Equal(e3.set, rec) {
		t.Fatalf("file ufficiale su firmware derivato: %v %q", err, wnote)
	}
}
