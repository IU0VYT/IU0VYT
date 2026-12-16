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
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func spiTestMem() []byte {
	mem := bytes.Repeat([]byte{0xFF}, spiSize)
	x := uint32(950)
	for i := 0; i < 3<<20; i++ { // come nella copia di una radio nuova: l'ultimo MiB è vuoto
		x = x*1664525 + 1013904223
		mem[i] = byte(x >> 24)
	}
	return mem
}

// spiRun: apre la radio simulata e dà anche il capo del programma (per vedere la velocità)
func spiRun(e *spiEmu, fn func()) *pipeEnd {
	old := openPortFunc
	defer func() { openPortFunc = old }()
	var end *pipeEnd
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		end = a
		go e.serve(b)
		return a, nil
	}
	fn()
	return end
}

func TestRT950FullCopy449(t *testing.T) {
	mem := spiTestMem()
	e := &spiEmu{mem: mem, badAt: -1}
	var got []byte
	end := spiRun(e, func() {
		var err error
		if got, err = spiReadAll(context.Background(), "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	if !bytes.Equal(got, mem) {
		t.Fatal("copia diversa dalla memoria della radio")
	}
	if e.reads != spiBlocks || e.baud != spiBaudFast || end.baud != spiBaudFast || len(e.other) != 0 {
		t.Errorf("blocchi letti %d, velocità chiesta %d, velocità della porta %d, altri comandi % X", e.reads, e.baud, end.baud, e.other)
	}
	// somma di controllo sbagliata a metà: la copia si ferma, non si inventa niente
	e = &spiEmu{mem: mem, badAt: 500}
	spiRun(e, func() {
		if _, err := spiReadAll(context.Background(), "EMU", noProg); err == nil || !strings.Contains(err.Error(), "0x1F4000") {
			t.Fatalf("errore atteso al blocco 500, ottenuto %v", err)
		}
	})
	// memoria vuota: non è una copia
	e = &spiEmu{mem: bytes.Repeat([]byte{0xFF}, spiSize), badAt: -1}
	spiRun(e, func() {
		if _, err := spiReadAll(context.Background(), "EMU", noProg); err == nil {
			t.Fatal("memoria vuota accettata come copia")
		}
	})
	if spiSum([]byte{0x00, 0x10, 0x00, 0x00}, []byte{0xF0, 0x01}) != 0x01 {
		t.Error("somma di controllo")
	}
}

// la radio non conferma la velocità alta: si resta a 38400 dopo l'attesa
func TestRT950FullCopySlow449(t *testing.T) {
	if testing.Short() {
		t.Skip("attesa di 5,5 secondi")
	}
	mem := spiTestMem()
	e := &spiEmu{mem: mem, badAt: -1, noFast: true}
	t0 := time.Now()
	var got []byte
	end := spiRun(e, func() {
		var err error
		if got, err = spiReadAll(context.Background(), "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	if !bytes.Equal(got, mem) || end.baud != spiBaud0 || time.Since(t0) < 5*time.Second {
		t.Errorf("copia giusta %v, velocità della porta %d, tempo %v", bytes.Equal(got, mem), end.baud, time.Since(t0))
	}
}

// la copia intera dalla finestra del firmware: lavoro, file salvato, niente scritto nella radio
func TestRT950FullCopyAPI449(t *testing.T) {
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	app := newApp(st)
	h := app.handler()
	call := func(name string, body interface{}) (map[string]interface{}, int) {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/api/"+name, bytes.NewReader(b))
		req.Header.Set("X-Token", app.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var out map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &out)
		return out, w.Code
	}
	if r, code := call("fw/fullcopy", map[string]string{"port": " "}); code == 200 {
		t.Fatalf("copia avviata senza porta: %v", r)
	}
	wait := func() map[string]interface{} {
		var stt map[string]interface{}
		for i := 0; i < 400; i++ {
			if stt, _ = call("cable/status", nil); stt["state"] != "running" {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		return stt
	}
	mem := spiTestMem()
	e := &spiEmu{mem: mem, badAt: -1}
	var stt map[string]interface{}
	spiRun(e, func() {
		if r, code := call("fw/fullcopy", map[string]string{"port": "COM7"}); code != 200 {
			t.Fatalf("%d %v", code, r)
		}
		stt = wait()
	})
	if stt["state"] != "done" {
		t.Fatalf("%v", stt["error"])
	}
	p, _ := stt["result"].(map[string]interface{})["fullCopy"].(string)
	got, err := os.ReadFile(p)
	if err != nil || !bytes.Equal(got, mem) || !strings.HasSuffix(p, ".950spi") || filepath.Dir(p) != app.backupDir() {
		t.Fatalf("file della copia %q: %v, uguale alla radio %v", p, err, bytes.Equal(got, mem))
	}
	if len(e.other) != 0 {
		t.Errorf("comandi diversi dalla lettura: % X", e.other)
	}
	// radio con un altro firmware (non risponde): errore chiaro, nessun file in più
	e2 := &spiEmu{mem: nil, badAt: -1, deaf: true}
	spiRun(e2, func() {
		call("fw/fullcopy", map[string]string{"port": "COM7"})
		stt = wait()
	})
	if stt["state"] != "error" || !strings.Contains(stt["error"].(string), "firmware di servizio «Backup & Restore»") {
		t.Fatalf("errore atteso, ottenuto %v", stt)
	}
	if fs, _ := filepath.Glob(filepath.Join(app.backupDir(), "*.950spi")); len(fs) != 1 {
		t.Errorf("file di copia: %v", fs)
	}
	// un file già presente non si sovrascrive
	now := time.Now()
	if _, err := spiSave(dir, mem, now); err != nil {
		t.Fatal(err)
	}
	if _, err := spiSave(dir, mem, now); err == nil {
		t.Error("copia già presente sovrascritta")
	}
}
