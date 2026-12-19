//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"strings"
	"testing"
)

// file .BTF di prova con la forma di quello di Radtel (intestazione, chiave,
// cifratura, ultimo blocco in chiaro) e dentro un «modulo» inventato di n record
func ssbTestStock(n, at int) (raw, patch []byte) {
	img := make([]byte, 0x40000)
	for i := range img {
		img[i] = byte(i*7 + i>>8)
	}
	// una serie corta che NON è il modulo, prima di quello vero
	for i := 0; i < 100; i++ {
		img[0x3000+i*8] = 0x16 - byte(btoi(i%40 == 0))
	}
	for i := 0; i < n; i++ {
		rec := []byte{0x16, byte(i), byte(i >> 8), 0xA5, byte(i * 3), 0x5A, byte(i * 5), 0x01}
		if i%32 == 0 {
			rec[0] = 0x15
		}
		patch = append(patch, rec...)
	}
	copy(img[at:], patch)
	img[at-8], img[at+len(patch)] = 0x33, 0x44 // subito prima e subito dopo: altro
	copy(img[0x3E0:], "RT-950      ")
	for i := 0; i < 16; i++ {
		img[rt950BtfKeyAt+i] = byte(0x31 + i*9)
	}
	raw = append([]byte{}, img...)
	rt950BtfXor(raw, rt950KeyExpand(raw[rt950BtfKeyAt:rt950BtfKeyAt+16]), rt950BtfEncFrom, len(raw)-rt950BtfBlock)
	return raw, patch
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestSsbFromStock466(t *testing.T) {
	for _, at := range []int{0x12000, 0x12003, 0x2FFF5} { // anche non allineato a 8 byte
		raw, patch := ssbTestStock(2000, at)
		got, err := ssbFromStock(raw)
		if err != nil || !bytes.Equal(got, patch) {
			t.Fatalf("modulo a 0x%X non trovato: %v (%d byte, attesi %d)", at, err, len(got), len(patch))
		}
	}
	// file senza il modulo, file con una serie troppo corta, file che non è un .BTF
	raw, _ := ssbTestStock(300, 0x12000)
	if _, err := ssbFromStock(raw); err == nil {
		t.Error("presa per modulo una serie corta")
	}
	raw, _ = ssbTestStock(2000, 0x12000)
	bad := append([]byte{}, raw...)
	copy(bad[0x3E0:], "XX-000")
	if _, err := ssbFromStock(bad); err == nil {
		t.Error("accettato un file che non è della RT-950 Pro")
	}
	if _, err := ssbFromStock(raw[:5000]); err == nil {
		t.Error("accettato un file troncato")
	}
	if _, err := ssbFromStock(nil); err == nil {
		t.Error("accettato un file vuoto")
	}
}

func TestFerriteSsb466(t *testing.T) {
	raw, _ := ssbTestStock(2000, 0x12003)
	patch, err := ssbFromStock(raw)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(patch)
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, build: ferUnofficial, ssbKnown: sum[:]}
	defer ferSetOpen(e)()
	wrote := 0
	e.busy = 3 // «occupato» si riprova
	already, err := ferSsbInstall(context.Background(), "EMU", patch, func() { wrote++ }, noProg)
	if err != nil || already || wrote != 1 || !bytes.Equal(e.ssb, patch) || e.ssbBegun != 1 {
		t.Fatalf("installazione: %v, già presente %v, avvisi %d, inizi %d, modulo nella radio %d byte", err, already, wrote, e.ssbBegun, len(e.ssb))
	}
	// seconda volta: la radio ha già il modulo, non si cancella e non si scrive niente
	e.log = nil
	already, err = ferSsbInstall(context.Background(), "EMU", patch, func() { wrote++ }, noProg)
	if err != nil || !already || wrote != 1 || e.ssbBegun != 1 || bytes.Count(e.log, []byte{0x64}) != 1 {
		t.Fatalf("seconda volta: %v, già presente %v, avvisi %d, inizi %d, richieste % X", err, already, wrote, e.ssbBegun, e.log)
	}
	// un modulo che la radio non conosce: rifiuto con il suo motivo, prima di cancellare
	other, _ := ssbTestStock(1900, 0x12000)
	op, _ := ssbFromStock(other)
	e.ssbBegun = 0
	if _, err := ferSsbInstall(context.Background(), "EMU", op, func() { wrote++ }, noProg); err == nil || !strings.Contains(err.Error(), "not the stock patch") {
		t.Fatalf("errore atteso con il motivo della radio, ottenuto %v", err)
	}
	if e.ssbBegun != 0 || wrote != 1 || !bytes.Equal(e.ssb, patch) {
		t.Fatal("dopo il rifiuto il modulo di prima non c'è più")
	}
	// firmware senza il comando: errore chiaro
	e.ssbKnown = nil
	if _, err := ferSsbInstall(context.Background(), "EMU", patch, func() {}, noProg); err == nil || !strings.Contains(err.Error(), "aggiorna prima il firmware") {
		t.Fatalf("errore atteso, ottenuto %v", err)
	}
}
