//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

// 4.78 (segnalazione di Daniele del 22/12/2026): dopo il passaggio da Ferrite a
// BARA i testi della lingua, che partono da soli appena la radio riparte,
// finivano con «il firmware BARA nella radio non usa il file della lingua
// (serve BARA 2.2 o successivo)»; pochi istanti dopo, a mano, andavano. Il
// programma prendeva per «firmware vecchio» una riga «err…» qualsiasi della
// console (BARA 2.2.9 ne ha tre per le righe arrivate male: «err damaged
// cable line», «err line too long», «err incomplete cable line»), anche se
// arrivata in ritardo dopo la risposta a «info»
func TestBaraLinguaDopoRiavvio478(t *testing.T) {
	m, f, radio := baraTestRadio(t)
	btf, ext := baraTestPack(5000, 4)
	pack, err := baraPackParse(ext)
	if err != nil {
		t.Fatal(err)
	}
	build, _ := baraBuildOf(btf)
	nop := func(int, int, string) {}
	find := func(b, n uint32) *baraPack {
		if pack.Build == b && pack.Length == n {
			return pack
		}
		return nil
	}
	run := func(set func(e *baraEmu), wait time.Duration) (*baraEmu, int, error, string) {
		e := f.emu(m, radio).(*baraEmu)
		e.ext = newBaraEmuExt(build, 5000, 4)
		set(e)
		var how int
		var log []string
		emuRun(e, func() {
			how, err = baraPackRun(context.Background(), "COMx", find, wait, nil, nop, func(f string, a ...interface{}) { log = append(log, f) })
		})
		return e, how, err, strings.Join(log, "|")
	}
	// 1) riga di errore in ritardo dopo «info»: non è la risposta a «link»
	for _, late := range []string{"err incomplete cable line\r\n", "err damaged cable line\r\n", "err line too long\r\n"} {
		e, how, err, _ := run(func(e *baraEmu) { e.afterInfo = []string{late} }, 0)
		if err != nil || how != baraPackWritten || e.ext.state() != baraStValid {
			t.Errorf("riga in ritardo %q: %v, esito %d", late, err, how)
		}
	}
	// 2) il comando «link» rifiutato due volte per una riga rovinata: si riprova
	e, how, err, log := run(func(e *baraEmu) { e.linkErr = []string{"err damaged cable line\r\n", "err busy\r\n"} }, 0)
	if err != nil || how != baraPackWritten || e.links != 3 || !strings.Contains(log, "ha risposto") {
		t.Errorf("rifiuti passeggeri: %v, esito %d, comandi %d, registro %q", err, how, e.links, log)
	}
	// 3) sempre rifiutato: errore «riprova», mai «firmware vecchio»; tre tentativi senza attesa
	e, _, err, _ = run(func(e *baraEmu) { e.linkErr = []string{"err busy\r\n", "err busy\r\n", "err busy\r\n", "err busy\r\n"} }, 0)
	if err == nil || err == errBaraPackOld || err.Error() != errBaraPackFail.Error() || e.links != baraLinkTries {
		t.Errorf("sempre rifiutato: %v, comandi %d", err, e.links)
	}
	// 4) con l'attesa della ripartenza si riprova finché dura
	old := baraPackWait
	defer func() { baraPackWait = old }()
	e, how, err, _ = run(func(e *baraEmu) { e.linkErr = []string{"err busy\r\n", "err busy\r\n", "err busy\r\n", "err busy\r\n"} }, 30*time.Second)
	if err != nil || how != baraPackWritten || e.links != 5 {
		t.Errorf("con l'attesa: %v, esito %d, comandi %d", err, how, e.links)
	}
	// 5) un firmware che non conosce il comando resta «firmware vecchio», subito
	e, _, err, _ = run(func(e *baraEmu) { e.ext = nil }, 30*time.Second)
	if err != errBaraPackOld || e.links != 1 {
		t.Errorf("BARA senza il collegamento: %v, comandi %d", err, e.links)
	}
}
