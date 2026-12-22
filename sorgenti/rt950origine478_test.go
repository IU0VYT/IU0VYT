//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 4.78 (decisione di Daniele del 22/12/2026): il programma ricorda con quale
// firmware nella radio è stata fatta una copia intera (scheda da cui è stata
// fatta, oppure detto dall'utente per una copia indicata a mano)
func TestRT950Origine478(t *testing.T) {
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: st}
	write := func(name string, flip int) (string, []byte) {
		img := spiTestMem()
		img[0x2000+flip] ^= 0x55
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, img, 0o644); err != nil {
			t.Fatal(err)
		}
		return p, img
	}
	origin := func(from string) *rt950CopyInfo {
		r := httptest.NewRequest("POST", "/api/fw/fullcopy/origin", strings.NewReader(`{"from":"`+from+`"}`))
		v, err := app.apiFwCopyOrigin(r)
		if err != nil {
			return nil
		}
		return v.(*rt950CopyInfo)
	}
	// copia fatta dalla scheda originale
	pa, a := write("a.950spi", 1)
	if err := app.rt950RememberCopy(pa, a, true, "orig"); err != nil {
		t.Fatal(err)
	}
	if s := app.rt950CopyState(); s.From != "orig" {
		t.Fatalf("copia dalla scheda originale: %+v", s)
	}
	// copia fatta dalla scheda Ferrite: si vede, e l'utente non può dichiararla originale
	pb, b := write("b.950spi", 2)
	_ = app.rt950RememberCopy(pb, b, true, "ferrite")
	if s := app.rt950CopyState(); s.From != "ferrite" {
		t.Fatalf("copia dalla scheda Ferrite: %+v", s)
	}
	if s := origin("orig"); s == nil || s.From != "ferrite" {
		t.Fatalf("la dichiarazione dell'utente non deve coprire ciò che il programma ha visto: %+v", s)
	}
	// la prima copia indicata di nuovo a mano: il programma se la ricorda
	_ = app.rt950RememberCopy(pa, a, false, "")
	if s := app.rt950CopyState(); s.From != "orig" || s.Made {
		t.Fatalf("copia originale indicata a mano: %+v", s)
	}
	// la stessa memoria copiata di nuovo da un'altra scheda resta originale
	_ = app.rt950RememberCopy(pa, a, true, "bara")
	if s := app.rt950CopyState(); s.From != "orig" {
		t.Fatalf("stessa copia da un'altra scheda: %+v", s)
	}
	// copia sconosciuta indicata a mano: origine vuota, poi detta dall'utente
	pc, c := write("c.950spi", 3)
	_ = app.rt950RememberCopy(pc, c, false, "")
	if s := app.rt950CopyState(); s.From != "" {
		t.Fatalf("copia sconosciuta: %+v", s)
	}
	if origin("ferrite") != nil || origin("") != nil {
		t.Fatal("origine non valida accettata")
	}
	if s := origin("other"); s == nil || s.From != "other" {
		t.Fatalf("origine detta dall'utente: %+v", s)
	}
	if s := origin("orig"); s == nil || s.From != "other" {
		t.Fatalf("l'origine detta una volta non si cambia da qui: %+v", s)
	}
	// il programma la vede poi fatta dalla scheda originale: vale quello
	_ = app.rt950RememberCopy(pc, c, true, "orig")
	if s := app.rt950CopyState(); s.From != "orig" {
		t.Fatalf("visto dal programma dopo la dichiarazione: %+v", s)
	}
	// un'origine inventata non si registra; il ripristino conserva l'origine
	pd, d := write("d.950spi", 4)
	_ = app.rt950RememberCopy(pd, d, true, "qualcosa")
	if s := app.rt950CopyState(); s.From != "" {
		t.Fatalf("origine inventata: %+v", s)
	}
	app.rt950RememberRestore(pa, a)
	if s := app.rt950CopyState(); s.From != "orig" || !s.Restored {
		t.Fatalf("dopo il ripristino: %+v", s)
	}
	// resta scritto nelle impostazioni
	st2, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s := (&App{store: st2}).rt950CopyState(); s == nil || s.From != "orig" || len(st2.Get().RT950Origins) != 3 {
		t.Fatalf("dopo il riavvio: %+v, origini %v", s, st2.Get().RT950Origins)
	}
}
