//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.49: striscia «Radio rilevata: ricerca del modello in corso» della ricerca
// automatica (richiesta di Daniele del 30/11/2026: durante il giro dei modelli
// il programma sembrava fermo). Qui si controlla lo stato che il programma
// passa all'interfaccia nelle quattro situazioni.

import (
	"testing"
)

func TestAutoDetectingStatus449(t *testing.T) {
	old := listPortsFunc
	t.Cleanup(func() { listPortsFunc = old })
	listPortsFunc = func() []PortInfo { return []PortInfo{{"COM6", "USB-SERIAL CH340 (COM6)"}} }
	c := newAPIClient(t)
	a := c.app
	j := &cableJob{Op: "identify", State: "running", Auto: true, Notes: []string{}, Log: []string{}}
	p := &autoPort{name: "COM6", run: &autoRun{job: j}}
	p.run.p = p
	a.auto.mu.Lock()
	a.auto.ports = map[string]*autoPort{"COM6": p}
	a.auto.mu.Unlock()
	t.Cleanup(func() {
		a.auto.mu.Lock()
		a.auto.ports = map[string]*autoPort{}
		a.auto.mu.Unlock()
	})
	state := func() (det []interface{}, searching bool) {
		t.Helper()
		a.auto.mu.Lock()
		a.auto.ports["COM6"] = p // la prova non fa partire ricerche vere: la porta resta questa
		a.auto.mu.Unlock()
		r := c.must("identify/auto", nil)
		det, _ = r["detecting"].([]interface{})
		return det, r["searching"] == true
	}
	// 1. il programma sta provando i protocolli ma nessuno ha risposto: niente striscia
	j.probeAt.Store(2)
	j.probeOf.Store(14)
	if det, s := state(); len(det) != 0 || s {
		t.Fatalf("nessuna risposta: %v %v", det, s)
	}
	// 2. una radio ha risposto, il modello non è ancora noto: striscia con il tentativo
	j.answered.Store(true)
	j.probeAt.Store(3)
	det, s := state()
	if len(det) != 1 || s {
		t.Fatalf("radio che risponde: %v %v", det, s)
	}
	if d := det[0].(map[string]interface{}); d["port"] != "COM6" || d["at"].(float64) != 3 || d["of"].(float64) != 14 {
		t.Fatalf("striscia: %v", d)
	}
	// 3. comincia la lettura: resta solo il riquadro di sempre, con la percentuale
	j.readStart("Bajeton BJ-9000")
	j.prog(10, 100, "Lettura…")
	if det, s := state(); len(det) != 0 || !s {
		t.Fatalf("in lettura: %v %v", det, s)
	}
	j.readStop()
	// 4. porta già segnata «risponde ma non si lascia leggere»: i nuovi tentativi in silenzio
	a.auto.mu.Lock()
	p.unknown = true
	a.auto.mu.Unlock()
	if det, s := state(); len(det) != 0 || s {
		t.Fatalf("dispositivo che non si lascia leggere: %v %v", det, s)
	}
}
