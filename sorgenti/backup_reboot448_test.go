//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.48: radio che si riavviano dopo OGNI collegamento, anche dopo la sola
// lettura (Baofeng UV-5R III e UV-5R5, segnalazioni di VA7XHB e K4EET del
// 24-29/11/2026): con «prima leggi la radio e salva una copia di sicurezza» la
// scrittura partiva mentre la radio si stava riavviando e finiva subito con
// «la radio non risponde». Ora la scrittura, se dopo la copia di sicurezza la
// radio non ha ancora accettato niente, riprova con le attese della verifica.

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestWriteAfterBackupReboot448(t *testing.T) {
	// radio dei driver (UV-5R)
	m := genByID["bf-uv5r"]
	mem := identModelBase(t, m)
	if mem == nil {
		t.Skip("CHIRP_DIR non impostata: manca la memoria di prova della UV-5R")
	}
	emu := genEmuFor(m, mem)
	// aperture: 1 lettura, 2 copia di sicurezza, 3-4 radio in riavvio, 5 scrittura
	opens := withRebootingEmu(t, func(p Port) error { emu.serve(p); return nil }, 3, 4, false)
	c := newAPIClient(t)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": m.ID, "port": "COM7"})
	st := identWait(c)
	if st["state"] != "done" {
		t.Fatalf("UV-5R lettura: %v", st["error"])
	}
	chs := st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"]
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": m.ID, "port": "COM7", "backup": true, "verify": false, "channels": chs})
	st = identWait(c)
	if st["state"] != "done" || !strings.Contains(verifyNotes(st), "la scrittura è partita al tentativo 3") {
		t.Fatalf("UV-5R: %v %v / %s", st["state"], st["error"], verifyNotes(st))
	}
	if opens() != 5 {
		t.Fatalf("aperture %d", opens())
	}

	// senza la copia di sicurezza non c'è stato un collegamento appena prima:
	// la scrittura non riprova (come prima)
	emu = genEmuFor(m, mem)
	opens = withRebootingEmu(t, func(p Port) error { emu.serve(p); return nil }, 2, 0, false)
	c = newAPIClient(t)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": m.ID, "port": "COM7"})
	st = identWait(c)
	chs = st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"]
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": m.ID, "port": "COM7", "backup": false, "verify": false, "channels": chs})
	st = identWait(c)
	if st["state"] != "error" || opens() != 2 {
		t.Fatalf("senza copia: %v, aperture %d", st["state"], opens())
	}
}

// la radio non torna: la scrittura finisce con l'errore della radio, dopo le
// attese previste e non oltre
func TestWriteAfterBackupNotBack448(t *testing.T) {
	radio := newBtEmu(btSampleImage(t))
	// aperture: 1 lettura, 2 copia di sicurezza, dalla 3 la radio non c'è più
	withRebootingEmu(t, radio.serve, 3, 0, false)
	c := newAPIClient(t)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": "baj", "port": "COM4"})
	st, _ := c.wait("")
	chs := st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"]
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": "baj", "port": "COM4", "backup": true, "verify": false, "channels": chs})
	st, _ = c.wait("")
	if st["state"] != "error" || !strings.Contains(st["error"].(string), "non risponde") {
		t.Fatalf("%v %v", st["state"], st["error"])
	}
}

// Bajeton e K67 Pro (percorso di cable.go): stessa ripresa
func TestWriteAfterBackupRebootBajeton448(t *testing.T) {
	radio := newBtEmu(btSampleImage(t))
	opens := withRebootingEmu(t, radio.serve, 3, 3, false)
	c := newAPIClient(t)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": "baj", "port": "COM4"})
	st, _ := c.wait("")
	chs := st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"]
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": "baj", "port": "COM4", "backup": true, "verify": false, "channels": chs})
	st, _ = c.wait("")
	if st["state"] != "done" || !strings.Contains(verifyNotes(st), "la scrittura è partita al tentativo 2") || opens() != 4 {
		t.Fatalf("%v %v / %s, aperture %d", st["state"], st["error"], verifyNotes(st), opens())
	}
}

// la ripresa vale solo se la radio non ha ancora accettato niente: una scrittura
// che si interrompe dopo essere cominciata non si ripete da sola, e senza la
// copia di sicurezza c'è un solo tentativo
func TestWriteAfterBackupRules448(t *testing.T) {
	errNo := &portErr{"Identificazione: la radio non risponde"}
	run := func(afterBackup bool, progressAt, okAt int) (calls int, err error) {
		j := &cableJob{State: "running", Notes: []string{}, Log: []string{}}
		err = writeAfterBackup(context.Background(), j, verifyPlan{0, 20 * time.Millisecond, 2 * time.Second}, afterBackup, func(prog func(int, int, string)) error {
			calls++
			if calls == progressAt {
				prog(1, 10, "Scrittura…")
				return errNo
			}
			if calls >= okAt {
				prog(10, 10, "Scrittura…")
				return nil
			}
			prog(0, 10, "Scrittura…") // avanzamento a zero: la radio non ha accettato niente
			return errNo
		})
		return
	}
	if n, err := run(true, 0, 3); n != 3 || err != nil {
		t.Errorf("radio che torna al terzo tentativo: %d chiamate, %v", n, err)
	}
	if n, err := run(false, 0, 3); n != 1 || err == nil {
		t.Errorf("senza copia di sicurezza: %d chiamate, %v", n, err)
	}
	if n, err := run(true, 2, 5); n != 2 || err == nil {
		t.Errorf("scrittura interrotta dopo l'inizio: %d chiamate, %v", n, err)
	}
	// la radio non torna: ci si ferma entro il tempo massimo
	t0 := time.Now()
	if n, err := run(true, 0, 1000000); err == nil || n < 3 || time.Since(t0) > 4*time.Second {
		t.Errorf("radio che non torna: %d chiamate, %v, %v", n, err, time.Since(t0))
	}
	// annullato durante l'attesa
	ctx, cancel := context.WithCancel(context.Background())
	j := &cableJob{State: "running", Notes: []string{}, Log: []string{}}
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	err := writeAfterBackup(ctx, j, verifyPlan{0, 5 * time.Second, 30 * time.Second}, true, func(func(int, int, string)) error { return errNo })
	if err != errCancelled {
		t.Errorf("annullamento: %v", err)
	}
}
