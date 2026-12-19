// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// Prove di Daniele del 18/12/2026 con la 4.66 (passo B1): con i file .BTF veri
// di Radtel (V0.27, V0.29, V0.30) il programma rispondeva «in questo file non
// c'è il modulo SSB». Causa: i file veri non sono lunghi un numero intero di
// blocchi da 1 KB (finiscono con un blocco corto, in chiaro) e il programma li
// scartava prima di cercare. Qui i file finti hanno la forma di quelli veri.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ssbTestStockTail: come ssbTestStock, ma il file finisce con un blocco di
// tail byte (0 < tail < 1024), in chiaro come nei file veri
func ssbTestStockTail(recs, at, tail int) (raw, patch []byte) {
	full, patch := ssbTestStock(recs, at)
	// ssbTestStock lascia in chiaro l'ultimo blocco intero: lo si cifra e si accoda il blocco corto
	raw = append([]byte{}, full...)
	rt950BtfXor(raw, rt950KeyExpand(raw[rt950BtfKeyAt:rt950BtfKeyAt+16]), len(raw)-rt950BtfBlock, len(raw))
	for i := 0; i < tail; i++ {
		raw = append(raw, byte(0x20+i%90))
	}
	return raw, patch
}

func TestSsbFromStockBloccoCorto467(t *testing.T) {
	for _, tail := range []int{588, 412, 800, 1, 1023} { // 588, 412, 800: i tre file veri
		for _, at := range []int{0x12000, 0x12003, 0x2FFF5} {
			raw, patch := ssbTestStockTail(1979, at, tail)
			got, err := ssbFromStock(raw)
			if err != nil || !bytes.Equal(got, patch) {
				t.Fatalf("blocco finale di %d byte, modulo a 0x%X: %v (%d byte, attesi %d)", tail, at, err, len(got), len(patch))
			}
		}
	}
	// il modulo a cavallo dell'ultimo blocco intero (cifrato) e mai dentro il blocco corto
	raw, patch := ssbTestStockTail(1979, 0x30000-1979*8, 588)
	if got, err := ssbFromStock(raw); err != nil || !bytes.Equal(got, patch) {
		t.Fatalf("modulo alla fine della parte cifrata: %v", err)
	}
}

// i due messaggi: file che non è della RT-950 Pro, file giusto senza modulo
func TestSsbFromStockMessaggi467(t *testing.T) {
	raw, _ := ssbTestStockTail(300, 0x12000, 588)
	_, err := ssbFromStock(raw)
	if err == nil || !strings.Contains(err.Error(), "non c'è il modulo SSB") {
		t.Fatalf("serie corta: %v", err)
	}
	raw, _ = ssbTestStockTail(1979, 0x12000, 588)
	copy(raw[0x3E0:], "XX-000")
	_, err = ssbFromStock(raw)
	if err == nil || !strings.Contains(err.Error(), "non è un firmware originale") {
		t.Fatalf("altro modello: %v", err)
	}
}

// rt950PadStock con un file che finisce con un blocco corto: l'immagine in
// chiaro resta la stessa, il resto è FF
func TestPadStockBloccoCorto467(t *testing.T) {
	for _, tail := range []int{0, 588, 1, 1023} {
		var raw []byte
		if tail == 0 {
			raw, _ = ssbTestStock(1979, 0x12000)
		} else {
			raw, _ = ssbTestStockTail(1979, 0x12000, tail)
		}
		out, err := rt950PadStock(raw)
		if err != nil {
			t.Fatalf("blocco finale di %d byte: %v", tail, err)
		}
		a, b := rt950BtfPlain(raw), rt950BtfPlain(out)
		if len(out) != rt950MarkerEnd+rt950BtfBlock || !bytes.Equal(b[:len(a)], a) {
			t.Fatalf("blocco finale di %d byte: immagine cambiata (lunghezza %d)", tail, len(out))
		}
		for _, x := range b[len(a):] {
			if x != 0xFF {
				t.Fatalf("blocco finale di %d byte: coda non a FF", tail)
			}
		}
	}
}

// con i file veri (IU0VYT_BTF_VERI = cartella con i .BTF originali): il modulo
// c'è in ognuno ed è lo stesso; il programma non ne contiene né i byte né l'impronta
func TestSsbFileVeri467(t *testing.T) {
	dir := os.Getenv("IU0VYT_BTF_VERI")
	if dir == "" {
		t.Skip("IU0VYT_BTF_VERI non impostata")
	}
	fs, _ := filepath.Glob(filepath.Join(dir, "*.BTF"))
	if len(fs) == 0 {
		t.Fatal("nessun file .BTF")
	}
	var first []byte
	for _, f := range fs {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		p, err := ssbFromStock(raw)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(f), err)
		}
		if len(p)/ssbRec < 1500 {
			t.Fatalf("%s: solo %d record", filepath.Base(f), len(p)/ssbRec)
		}
		if first == nil {
			first = p
		} else if !bytes.Equal(first, p) {
			t.Errorf("%s: modulo diverso dal primo file", filepath.Base(f))
		}
		out, err := rt950PadStock(raw)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(f), err)
		}
		a, b := rt950BtfPlain(raw), rt950BtfPlain(out)
		if !bytes.Equal(b[:len(a)], a) {
			t.Fatalf("%s: immagine cambiata dall'allungamento", filepath.Base(f))
		}
		t.Logf("%s: %d byte, modulo di %d record", filepath.Base(f), len(raw), len(p)/ssbRec)
	}
	// passi B1 e B3 del PDF con il modulo vero, su una radio simulata che conosce solo quello
	sum := sha256.Sum256(first)
	if os.Getenv("IU0VYT_BTF_IMPRONTA") != "" {
		t.Logf("impronta del modulo: %x", sum)
	}
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, build: ferUnofficial, ssbKnown: sum[:]}
	defer ferSetOpen(e)()
	already, err := ferSsbInstall(context.Background(), "EMU", first, func() {}, noProg)
	if err != nil || already || !bytes.Equal(e.ssb, first) {
		t.Fatalf("B1: %v, già presente %v", err, already)
	}
	if already, err = ferSsbInstall(context.Background(), "EMU", first, func() {}, noProg); err != nil || !already || e.ssbBegun != 1 {
		t.Fatalf("B3: %v, già presente %v, inizi %d", err, already, e.ssbBegun)
	}
}

// il passo B1 dalla parte del programma: la scelta del file nella finestra
func TestSsbPickApi467(t *testing.T) {
	store, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(store)
	raw, patch := ssbTestStockTail(1979, 0x2B64C-0x400, 588)
	p := filepath.Join(t.TempDir(), "RT_950Pro_ICON_V0.30_261117.BTF")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	old := fileDialog
	defer func() { fileDialog = old }()
	fileDialog = func(save bool, title, filter, initial, defExt string) (string, error) { return p, nil }
	res, err := a.apiFwSsbPick(httptest.NewRequest("POST", "/api/fw/ssb/pick", nil))
	if err != nil {
		t.Fatalf("scelta del file: %v", err)
	}
	if m := res.(map[string]interface{}); m["records"].(int) != 1979 || m["bytes"].(int) != len(patch) {
		t.Fatalf("modulo trovato: %v", m)
	}
	a.fw.mu.Lock()
	got := a.fw.ssb
	a.fw.mu.Unlock()
	if !bytes.Equal(got, patch) {
		t.Fatal("il modulo tenuto per la radio non è quello del file")
	}
}
