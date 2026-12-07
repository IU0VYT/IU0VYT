//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.53: segnalazione di George Yaremchuk (03/12/2026, cavo Prolific senza
// driver, porta COM3 che non si apre) con l'identificazione automatica:
//   - la ricerca ripartiva ogni 0,3 s e il registro della diagnosi si riempiva
//     in pochi secondi (le righe più vecchie si perdevano);
//   - la riga di stato diceva «In ascolto su COM3».
// Ora la ricerca si ferma, lo stato dice che la porta non si apre e, finché
// resta così, si prova solo ad aprirla ogni autoRetryBlocked senza scrivere
// altro nella diagnosi; quando la porta torna, la ricerca riprende da sola.

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAutoIdentPortaNonSiApre453(t *testing.T) {
	identFast(t)
	oldS, oldF, oldB, oldL, oldQ := autoSettle, autoRetryFast, autoRetryBlocked, listPortsFunc, autoQuiet
	autoSettle, autoRetryFast, autoRetryBlocked, autoQuiet = 10*time.Millisecond, 20*time.Millisecond, 60*time.Millisecond, 10*time.Millisecond
	old := openPortFunc
	t.Cleanup(func() {
		autoSettle, autoRetryFast, autoRetryBlocked, listPortsFunc, autoQuiet = oldS, oldF, oldB, oldL, oldQ
		openPortFunc = old
	})
	listPortsFunc = func() []PortInfo { return []PortInfo{{"COM3", "Prolific USB-to-Serial Comm Port (COM3)"}} }
	var mu sync.Mutex
	dead, opens := true, 0
	openPortFunc = func(name string, baud int) (Port, error) {
		mu.Lock()
		defer mu.Unlock()
		opens++
		if dead {
			return nil, errors.New("impossibile aprire COM3: un dispositivo collegato al sistema non è in funzione")
		}
		x, _ := newPipe()
		x.baud = baud
		return x, nil
	}
	identDiagReset()
	identSpontReset()
	c := newAPIClient(t)
	a := c.app
	t.Cleanup(func() { st := a.store.Get(); st.AutoIdent = false; _ = a.store.SaveSettings(st); a.yieldAuto() })
	c.must("identify/auto", map[string]interface{}{"enabled": true})
	port := func() (blocked bool, tries int) {
		a.auto.mu.Lock()
		defer a.auto.mu.Unlock()
		if p := a.auto.ports["COM3"]; p != nil {
			return p.blocked, p.tries
		}
		return false, -1
	}
	status := func() string { s, _ := c.must("identify/auto", nil)["status"].(string); return s }
	step := func(d time.Duration, cond func() bool) bool {
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(15 * time.Millisecond) {
			a.autoStep(time.Now())
			if cond != nil && cond() {
				return true
			}
		}
		return cond == nil
	}
	if !step(10*time.Second, func() bool { b, _ := port(); return b }) {
		t.Fatalf("la porta non risulta «non si apre» (stato %q)", status())
	}
	if s := status(); !strings.Contains(s, "La porta COM3 non si apre") || strings.Contains(s, "In ascolto") {
		t.Fatalf("stato: %q", s)
	}
	// da qui: nessun giro di ricerca e nessuna riga nuova nella diagnosi, solo
	// qualche apertura di controllo
	_, tries0 := port()
	lines0 := identDiag.count()
	mu.Lock()
	opens0 := opens
	mu.Unlock()
	step(600*time.Millisecond, nil)
	_, tries1 := port()
	mu.Lock()
	opens1 := opens
	mu.Unlock()
	if tries1 != tries0 || identDiag.count() != lines0 {
		t.Fatalf("porta che non si apre: giri %d → %d, righe della diagnosi %d → %d", tries0, tries1, lines0, identDiag.count())
	}
	if n := opens1 - opens0; n < 2 || n > 14 {
		t.Fatalf("aperture di controllo in 0,6 s: %d (attese circa 10, una ogni 60 ms)", n)
	}
	if diagCount("la ricerca automatica aspetta") != 1 {
		t.Fatalf("avviso nella diagnosi: %d volte", diagCount("la ricerca automatica aspetta"))
	}
	// la porta torna: la ricerca riprende da sola e lo stato torna «In ascolto»
	mu.Lock()
	dead = false
	mu.Unlock()
	running := func() bool {
		a.auto.mu.Lock()
		defer a.auto.mu.Unlock()
		p := a.auto.ports["COM3"]
		return p != nil && !p.blocked && p.run != nil
	}
	if !step(10*time.Second, running) {
		t.Fatalf("la ricerca non è ripresa (stato %q)", status())
	}
	if s := status(); strings.Contains(s, "non si apre") || !strings.Contains(s, "In ascolto su COM3") {
		t.Fatalf("stato dopo il ritorno della porta: %q", s)
	}
	if diagCount("la porta si apre di nuovo") != 1 {
		t.Fatal("manca la riga «la porta si apre di nuovo»")
	}
}
