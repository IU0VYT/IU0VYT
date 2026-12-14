//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
	"time"
)

// 4.60: il firmware di servizio pubblico non conferma «salva» (non ha quel
// comando: scrive ogni blocco subito). Con la 4.59 il ripristino finiva sempre
// con un errore al primo tentativo, a scrittura già fatta, e riusciva al secondo
// (che non trovava più niente da scrivere): segnalazione di Daniele del 14/12.
func TestRT950RestoreSenzaSalva460(t *testing.T) {
	old := spiSaveWait
	spiSaveWait = 300 * time.Millisecond
	defer func() { spiSaveWait = old }()
	radio := spiTestMem()
	file := append([]byte{}, radio...)
	for _, a := range []int{0x001000, 0x200000, 0x3FE000} {
		file[a+9] ^= 0x5A
	}
	e := &spiEmu{mem: radio, badAt: -1, noSave: true}
	res, _, wr, err := restoreRun(t, e, file, false)
	if err != nil {
		t.Fatalf("un solo tentativo deve bastare: %v", err)
	}
	if !wr || res.Written != 3 || !res.NoSave || !bytes.Equal(e.mem, file) {
		t.Fatalf("scritti %d, senza salva %v, memoria uguale %v", res.Written, res.NoSave, bytes.Equal(e.mem, file))
	}
	// dopo il «salva» senza risposta i blocchi scritti sono stati riletti tutti
	if e.reads < spiBlocks+1+3+3 {
		t.Fatalf("letture %d: manca la rilettura finale dei blocchi scritti", e.reads)
	}
	// una radio che non conferma E non ha i dati giusti resta un errore
	radio2 := spiTestMem()
	e = &spiEmu{mem: radio2, badAt: -1, noSave: true, lateSpoil: 0x200000}
	if _, _, _, err := restoreRun(t, e, file, false); err == nil {
		t.Fatal("memoria diversa alla rilettura finale: errore atteso")
	}
}
