//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.50: segnalazioni di un utente (RadioReference, 30/11 e 01/12/2026).
//   - porta che non si apre (cavo su un hub USB): la ricerca passava tutti i
//     tentativi in un istante e finiva con «Nessuna radio riconosciuta dopo 175
//     tentativi (0 s)»; ora si ferma subito e dice perché;
//   - «Interrompi» mentre la ricerca aspettava la porta occupata da un'altra
//     ricerca: rispondeva «la scrittura non si può interrompere» e la ricerca
//     non finiva più; ora si interrompe;
//   - «Interrompi» a operazione finita: non è un errore.

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestIdentPortaNonSiApre450(t *testing.T) {
	identFast(t)
	old := openPortFunc
	t.Cleanup(func() { openPortFunc = old })
	opens := 0
	openPortFunc = func(name string, baud int) (Port, error) {
		opens++
		return nil, errors.New("impossibile aprire COM5: periferica non pronta")
	}
	identDiagReset()
	identSpontReset()
	c := newAPIClient(t)
	c.must("identify/start", map[string]interface{}{"port": "COM5"})
	st := identWait(c)
	if st["state"] != "error" {
		t.Fatalf("stato %v (atteso un errore): %v", st["state"], st["result"])
	}
	msg, _ := st["error"].(string)
	if !strings.Contains(msg, "impossibile aprire COM5") || !strings.Contains(msg, "hub") {
		t.Fatalf("messaggio: %q", msg)
	}
	if opens > 12 {
		t.Fatalf("la porta è stata aperta %d volte: la ricerca doveva fermarsi dopo %d tentativi", opens, identOpenFails)
	}
	// a ricerca finita «Interrompi» non è un errore
	if _, err := c.call("cable/cancel", nil); err != nil {
		t.Fatalf("interrompi a ricerca finita: %v", err)
	}
}

func TestIdentInterrompiInAttesa450(t *testing.T) {
	identFast(t)
	old := openPortFunc
	t.Cleanup(func() { openPortFunc = old })
	openPortFunc = func(name string, baud int) (Port, error) { return nil, errors.New("non deve arrivare qui") }
	// un'altra ricerca tiene la porta e non la lascia
	l := identPortLock("COM9")
	l.Lock()
	released := false
	t.Cleanup(func() {
		if !released {
			l.Unlock()
		}
	})
	c := newAPIClient(t)
	c.must("identify/start", map[string]interface{}{"port": "COM9"})
	time.Sleep(200 * time.Millisecond)
	st := c.must("cable/status", nil)
	if st["state"] != "running" || st["canStop"] != true {
		t.Fatalf("in attesa della porta: stato %v, canStop %v", st["state"], st["canStop"])
	}
	if _, err := c.call("cable/cancel", nil); err != nil {
		t.Fatalf("interrompi in attesa della porta: %v", err)
	}
	st = identWait(c)
	if st["state"] != "cancelled" {
		t.Fatalf("stato %v (atteso «cancelled»): %v", st["state"], st["error"])
	}
	l.Unlock()
	released = true
}
