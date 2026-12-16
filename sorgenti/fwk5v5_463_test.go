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
	"crypto/cipher"
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

// Valore noto: tre blocchi AES-128-CBC calcolati a parte con Python
// (cryptography, chiave e vettore numero 0 con le parole rovesciate) per il
// testo 00 01 02 … 2F.
func TestK5v5CifraturaNota463(t *testing.T) {
	blk, iv := k5v5Block()
	if hex.EncodeToString(k5v5Words(k5v5Key0)) != "290d6ee11834c8e033947f980e62fff5" || hex.EncodeToString(iv) != "bea2b71459e22302886d06b2367e9786" {
		t.Fatalf("chiave o vettore: %x %x", k5v5Words(k5v5Key0), iv)
	}
	plain := make([]byte, 48)
	for i := range plain {
		plain[i] = byte(i)
	}
	out := make([]byte, 48)
	cipher.NewCBCEncrypter(blk, iv).CryptBlocks(out, plain)
	if got := hex.EncodeToString(out); got != k5v5Known {
		t.Fatalf("cifratura diversa dal valore noto:\n%s\n%s", got, k5v5Known)
	}
}

func TestK5v5FirmwareUpdate463(t *testing.T) {
	ow, ob := k5BootWait, k5BlockWait
	k5BootWait, k5BlockWait = 3*time.Second, 500*time.Millisecond
	t.Cleanup(func() { k5BootWait, k5BlockWait = ow, ob })
	attach := func(e *k5v5BootEmu) {
		old := openPortFunc
		t.Cleanup(func() { openPortFunc = old })
		identAttachRaw(func(p Port) { _ = e.serve(p) }, "")
	}
	noProg := func(int, int, string) {}
	// dimensione non multipla di 256: l'ultimo blocco si completa con FF
	packed, fw := k5TestFirmware("5.00.05", 0xE3A7)
	img := analyzeK5("k5_v5.00.05_publish.bin", "prova", packed)
	if !img.Info.Valid {
		t.Fatalf("file 5.00.05 non accettato: %+v", img.Info)
	}
	e := newK5v5BootEmu("5.00.01")
	attach(e)
	started := false
	var log []string
	sent, err := k5Update(context.Background(), "COM5", img.Ver, img.Dec, noProg, func(s string) { log = append(log, s) }, func() { started = true })
	if err != nil || !started || sent != int64(len(fw)) {
		t.Fatalf("aggiornamento: %v (inviati %d)", err, sent)
	}
	e.mu.Lock()
	want := append(append([]byte{}, fw...), bytes.Repeat([]byte{0xFF}, 0xE400-len(fw))...)
	if !bytes.Equal(e.flash[:0xE400], want) || e.blocks != 0xE4 || e.total != 0xE4 || e.used != 0xA7 || e.ver != "5.00.05" || e.key != 0 || e.bad != "" {
		t.Fatalf("radio: blocchi %d di %d, ultimo %d, versione %q, chiave %d, %s", e.blocks, e.total, e.used, e.ver, e.key, e.bad)
	}
	e.mu.Unlock()
	if !strings.Contains(strings.Join(log, "\n"), "5.00.01") {
		t.Fatalf("registro senza la versione del caricatore: %v", log)
	}

	// versione «*» (firmware non originali): accettata
	pS, fwS := k5TestFirmware("*PROVA", 0x2000)
	imgS := analyzeK5("prova_k5.bin", "prova", pS)
	eS := newK5v5BootEmu("5.00.01")
	attach(eS)
	if _, err := k5Update(context.Background(), "COM5", imgS.Ver, imgS.Dec, noProg, func(string) {}, func() {}); err != nil || !bytes.Equal(eS.flash[:len(fwS)], fwS) {
		t.Fatalf("versione *: %v", err)
	}

	// firmware 2.x o 7.x su un caricatore 5: rifiutato prima di scrivere
	for _, v := range []string{"2.01.26", "7.00.16"} {
		_, raw := k5TestFirmware(v, 0x9000)
		img2 := &fwImage{Ver: []byte(v), Dec: raw}
		e2 := newK5v5BootEmu("5.00.01")
		attach(e2)
		started = false
		_, err = k5Update(context.Background(), "COM5", img2.Ver, img2.Dec, noProg, func(string) {}, func() { started = true })
		if err == nil || started || e2.blocks != 0 || e2.key != -1 || !strings.Contains(err.Error(), "non è per questa radio") {
			t.Fatalf("firmware %s su caricatore 5: %v (avviato %v, blocchi %d)", v, err, started, e2.blocks)
		}
	}

	// il caricatore rifiuta il primo blocco: errore chiaro
	e3 := newK5v5BootEmu("5.00.01")
	e3.reject = true
	attach(e3)
	_, err = k5Update(context.Background(), "COM5", img.Ver, img.Dec, noProg, func(string) {}, func() {})
	if err == nil || !strings.Contains(err.Error(), "ha rifiutato il blocco 0x0000") {
		t.Fatalf("blocco rifiutato: %v", err)
	}

	// il caricatore 2.x continua a funzionare come prima (nessuna cifratura)
	p2, fw2 := k5TestFirmware("2.01.26", 0x3234)
	img2 := analyzeK5("k5_v2.01.26_publish.bin", "prova", p2)
	e4 := newK5BootEmu("2.00.06")
	k5Attach(t, e4)
	if _, err := k5Update(context.Background(), "COM5", img2.Ver, img2.Dec, noProg, func(string) {}, func() {}); err != nil || !bytes.Equal(e4.flash[:len(fw2)], fw2) {
		t.Fatalf("caricatore 2.x: %v", err)
	}
}

// calcolato con Python (cryptography), non con questo programma
const k5v5Known = "7eae6f123f490ce4faed903ad407b78642aa8534a4589ee5890efc7a2e74ef9017b981386c68563c560dc432de59f0d2"
