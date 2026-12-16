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

// 4.62: un firmware derivato da Ferrite (compilazione non ufficiale, per esempio
// Hiram) si gestisce per i soli canali: il record delle impostazioni non viene
// letto, la tabella non viene offerta e in scrittura le impostazioni di un file
// preso da un Ferrite ufficiale non vengono mandate.
func TestFerriteDerivati462(t *testing.T) {
	m := genByID["rtl-rt950pro-ferrite"]
	f := m.Fam.(ferFam)
	rec := ferSetTestRec(414)
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...), build: 0x41}
	defer ferSetOpen(e)()
	img, note, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if note != ferUnofficialNote {
		t.Errorf("avviso del firmware derivato assente: %q", note)
	}
	if len(ferGetSettings(img)) != 0 || settingsFor(m.ID, img) != nil {
		t.Fatal("da un firmware derivato le impostazioni non vanno lette né offerte")
	}
	// un file letto da un Ferrite ufficiale, con le impostazioni cambiate, scritto
	// su una radio con il firmware derivato: il record della radio non cambia
	e2 := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...)}
	undo := ferSetOpen(e2)
	off, _, err := f.Download(context.Background(), m, "EMU", noProg)
	undo()
	if err != nil {
		t.Fatal(err)
	}
	r := ferGetSettings(off)
	if len(r) != 414 {
		t.Fatal("record ufficiale non letto")
	}
	r2 := append([]byte(nil), r...)
	r2[100] ^= 0x01
	ferPutSettings(off, r2)
	wnote, err := f.Upload(context.Background(), m, "EMU", off, noProg)
	if err != nil {
		t.Fatal(err)
	}
	if wnote != ferUnofficialNote {
		t.Errorf("avviso in scrittura assente: %q", wnote)
	}
	if !bytes.Equal(e.set, rec) {
		t.Fatal("le impostazioni sono state scritte in un firmware derivato")
	}
}
