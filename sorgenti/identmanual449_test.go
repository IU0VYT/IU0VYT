//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.49: «Identifica» premuto a mano con la scheda della radio già aperta
// (segnalazione di Daniele del 30/11/2026, Bajeton BJ-9000): il programma
// rileggeva tutta la memoria. Ora fa il controllo breve, come la ricerca
// automatica, e la radio della scheda aperta è la prima che prova.

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestIdentManualOpenTab449(t *testing.T) {
	identFast(t)
	identFirstWait, identSilentMax = 80*time.Millisecond, 250*time.Millisecond
	identSpontListen, identSpontListen9600 = 100*time.Millisecond, 100*time.Millisecond
	m, om := genByID["bj-9000"], genByID["rt-rt900"]
	mem, omem := identModelBase(t, m), identModelBase(t, om)
	if mem == nil || omem == nil {
		t.Skip("manca l'immagine di prova di CHIRP (CHIRP_DIR)")
	}
	type radio struct {
		m   *genModel
		mem []byte
	}
	var rmu sync.Mutex
	cur := &radio{m, mem}
	var sent atomic.Int64
	old := openPortFunc
	t.Cleanup(func() { openPortFunc = old })
	openPortFunc = func(name string, baud int) (Port, error) {
		x, y := newPipe()
		x.baud = baud
		rmu.Lock()
		r := cur
		rmu.Unlock()
		go genEmuFor(r.m, append([]byte{}, r.mem...)).serve(countPort{y, &sent})
		return x, nil
	}
	identDiagReset()
	identSpontReset()
	identQuickReset()
	c := newAPIClient(t)
	run := func(open []string) (map[string]interface{}, int64) {
		t.Helper()
		before := sent.Load()
		c.must("identify/start", map[string]interface{}{"port": "COM6", "open": open})
		st := identWait(c)
		if st["state"] != "done" {
			t.Fatalf("stato %v: %v\n%s", st["state"], st["error"], identDiag.text())
		}
		return st["result"].(map[string]interface{}), sent.Load() - before
	}
	// 1. scheda non aperta: lettura intera, come sempre
	r, full := run(nil)
	if r["kind"] != "bj-9000" || r["already"] == true {
		t.Fatalf("senza scheda aperta: %v già=%v", r["kind"], r["already"])
	}
	// 2. scheda aperta: controllo breve, primo tentativo, memoria non riletta
	r, quick := run([]string{"bj-9000"})
	if r["kind"] != "bj-9000" || r["already"] != true || r["tried"].(float64) != 1 {
		t.Fatalf("con la scheda aperta: %v già=%v tentativi=%v\n%s", r["kind"], r["already"], r["tried"], identDiag.text())
	}
	if quick*10 > full {
		t.Fatalf("il controllo breve ha fatto mandare alla radio %d byte, la lettura intera %d", quick, full)
	}
	// 3. scheda aperta ma sul cavo c'è un'altra radio: niente «già aperta», si
	// trova quella vera con la lettura normale
	rmu.Lock()
	cur = &radio{om, omem}
	rmu.Unlock()
	r, _ = run([]string{"bj-9000"})
	if r["already"] == true || r["found"] != true || r["kind"] == "bj-9000" {
		t.Fatalf("altra radio sul cavo: %v già=%v", r["kind"], r["already"])
	}
}

// «Dimentica le radio già riconosciute»: le due liste si svuotano
func TestIdentForget449(t *testing.T) {
	c := newAPIClient(t)
	a := c.app
	a.rememberRadio("COM6", "bj-9000")
	a.rememberRadio("COM6", "rtl-rt880g")
	if st := a.store.Get(); len(st.KnownRadios) != 2 || len(st.PortRadios["COM6"]) != 2 {
		t.Fatalf("prima: %v %v", st.KnownRadios, st.PortRadios)
	}
	r := c.must("identify/forget", map[string]interface{}{})
	if r["forgotten"].(float64) != 4 {
		t.Fatalf("voci dimenticate: %v", r["forgotten"])
	}
	if st := a.store.Get(); len(st.KnownRadios) != 0 || len(st.PortRadios) != 0 {
		t.Fatalf("dopo: %v %v", st.KnownRadios, st.PortRadios)
	}
	if r := c.must("identify/forget", map[string]interface{}{}); r["forgotten"].(float64) != 0 {
		t.Fatalf("seconda volta: %v", r["forgotten"])
	}
}
