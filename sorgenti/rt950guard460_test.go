//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// btfTestFile: un .btf come lo descrive la documentazione (primi 0x400 byte in
// chiaro, blocco della chiave, resto cifrato tranne l'ultimo blocco)
func btfTestFile(img, key []byte) []byte {
	f := append([]byte{}, img[:0x400]...)
	kb := make([]byte, 0x400)
	copy(kb, key)
	f = append(f, kb...)
	f = append(f, img[0x400:]...)
	rt950BtfXor(f, rt950KeyExpand(key), rt950BtfEncFrom, len(f)-rt950BtfBlock)
	return f
}

// btfTestImage: l'immagine che il caricatore scrive nella radio da un .btf
func btfTestImage(f []byte) []byte {
	g := append([]byte{}, f...)
	rt950BtfXor(g, rt950KeyExpand(f[rt950BtfKeyAt:rt950BtfKeyAt+16]), rt950BtfEncFrom, len(g)-rt950BtfBlock)
	return append(g[:0x400:0x400], g[0x800:]...)
}

func TestRT950PadStock460(t *testing.T) {
	rnd := rand.New(rand.NewSource(460))
	img := make([]byte, 300*1024)
	rnd.Read(img)
	copy(img[0x3E0:], "RT-950      ")
	copy(img[0x7E0:], "RT-950      ")
	key := make([]byte, 16)
	rnd.Read(key)
	f := btfTestFile(img, key)
	if !bytes.Equal(btfTestImage(f), img) {
		t.Fatal("il file di prova non torna all'immagine")
	}
	p, err := rt950PadStock(f)
	if err != nil {
		t.Fatal(err)
	}
	got := btfTestImage(p)
	if len(got) != rt950MarkerEnd || !bytes.Equal(got[:len(img)], img) || bytes.Count(got[len(img):], []byte{0xFF}) != len(got)-len(img) {
		t.Fatalf("immagine allungata sbagliata: %d byte", len(got))
	}
	// l'inizio del file (tutto tranne il vecchio ultimo blocco) non cambia
	if !bytes.Equal(p[:len(f)-rt950BtfBlock], f[:len(f)-rt950BtfBlock]) {
		t.Fatal("cambiati byte che non dovevano cambiare")
	}
	// un file già lungo torna com'è; un file di forma sconosciuta è rifiutato
	if q, err := rt950PadStock(p); err != nil || !bytes.Equal(q, p) {
		t.Fatal("un file già lungo deve tornare com'è")
	}
	// 4.67: i file veri di Radtel finiscono con un blocco corto (prima erano rifiutati per errore);
	// la forma con il blocco corto è provata in TestPadStockBloccoCorto467
	if _, err := rt950PadStock(f[:rt950BtfEncFrom+rt950BtfBlock]); err == nil {
		t.Fatal("file troppo corto accettato")
	}
	bad := append([]byte{}, f...)
	bad[0x3E0] = 'X'
	if _, err := rt950PadStock(bad); err == nil {
		t.Fatal("file senza la sigla accettato")
	}
}

func TestRT950SwapGuard460(t *testing.T) {
	ok := &rt950CopyInfo{OK: true}
	type c struct {
		card, file string
		cp         *rt950CopyInfo
		ok         bool
	}
	for _, x := range []c{
		{"orig", "ferrite", nil, false}, {"orig", "ferrite", &rt950CopyInfo{Why: "x"}, false},
		{"orig", "ferrite", ok, true}, {"nicfw", "ferrite", ok, true},
		{"orig", "ferrite", &rt950CopyInfo{OK: true, Pending: true}, false},
		{"ferrite", "orig", ok, false}, {"ferrite", "nicfw", ok, false},
		{"ferrite", "orig", &rt950CopyInfo{OK: true, Restored: true}, true}, {"ferrite", "nicfw", &rt950CopyInfo{OK: true, Restored: true}, true},
		{"ferrite", "orig", &rt950CopyInfo{OK: true, Restored: true, Pending: true}, true},
		{"orig", "nicfw", nil, true}, {"nicfw", "orig", nil, true}, {"ferrite", "ferrite", nil, true}, {"ferrite", "service", nil, true},
	} {
		if err := rt950SwapCheck(x.card, x.file, true, x.cp); (err == nil) != x.ok {
			t.Errorf("scheda %q, file %q, copia %+v: %v", x.card, x.file, x.cp, err)
		}
		// fuori dalle versioni di prova niente che tocchi Ferrite, qualunque copia ci sia
		if x.card != x.file && (x.card == "ferrite" || x.file == "ferrite") && x.file != "service" {
			if rt950SwapCheck(x.card, x.file, false, &rt950CopyInfo{OK: true, Restored: true}) == nil {
				t.Errorf("scheda %q, file %q: ammesso fuori dalle versioni di prova", x.card, x.file)
			}
		}
	}
}

func TestRT950CopyState460(t *testing.T) {
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: st}
	if app.rt950CopyState() != nil {
		t.Fatal("nessuna copia registrata: atteso nil")
	}
	img := spiTestMem()
	p := filepath.Join(dir, "copia.950spi")
	if err := os.WriteFile(p, img, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := app.rt950RememberCopy(p, img, true, ""); err != nil {
		t.Fatal(err)
	}
	if s := app.rt950CopyState(); s == nil || !s.OK || s.Pending || s.Restored || !s.Made {
		t.Fatalf("copia appena registrata: %+v", s)
	}
	app.rt950RememberRestore(p, img)
	if s := app.rt950CopyState(); !s.OK || !s.Restored {
		t.Fatalf("dopo il ripristino: %+v", s)
	}
	// ripristino vecchio di due giorni: non vale più
	x := st.Get()
	x.RT950Restored = time.Now().Add(-48 * time.Hour).Format(time.RFC3339)
	_ = st.SaveSettings(x)
	if s := app.rt950CopyState(); s.Restored {
		t.Fatal("un ripristino di due giorni fa non deve valere")
	}
	// file cambiato dopo il controllo
	img2 := append([]byte{}, img...)
	img2[0x1234] ^= 1
	_ = os.WriteFile(p, img2, 0o644)
	if s := app.rt950CopyState(); s.OK || s.Why == "" {
		t.Fatalf("file cambiato: %+v", s)
	}
	// aggiornamento in sospeso
	img[rt950PendingAt], img[rt950PendingAt+1] = 0xA5, 0x5A
	_ = os.WriteFile(p, img, 0o644)
	_ = app.rt950RememberCopy(p, img, false, "")
	if s := app.rt950CopyState(); !s.OK || !s.Pending {
		t.Fatalf("aggiornamento in sospeso non visto: %+v", s)
	}
	// una copia vuota non si registra
	if app.rt950RememberCopy(p, make([]byte, spiSize), true, "") == nil {
		t.Fatal("copia vuota registrata")
	}
	_ = os.Remove(p)
	if s := app.rt950CopyState(); s.OK {
		t.Fatal("file sparito: la copia non deve valere")
	}
}

// 4.61: un ripristino vale per un solo caricamento. Con la 4.60 restava buono
// per 24 ore anche dopo che un altro firmware era stato caricato (ripristino al
// ritorno da nicFW950, poi Ferrite, poi ritorno da Ferrite senza ripristino).
func TestRT950RestoreUnaVolta461(t *testing.T) {
	a := newApp(mustStore(t))
	img := spiTestMem()
	p := filepath.Join(t.TempDir(), "copia.950spi")
	if err := os.WriteFile(p, img, 0o644); err != nil {
		t.Fatal(err)
	}
	a.rt950RememberRestore(p, img)
	if c := a.rt950CopyState(); c == nil || !c.Restored {
		t.Fatalf("dopo il ripristino: %+v", c)
	}
	// il firmware di servizio non consuma il ripristino (si carica PRIMA di farlo)
	a.rt950AfterLoad("COM7", "service")
	if c := a.rt950CopyState(); !c.Restored {
		t.Fatal("il firmware di servizio ha consumato il ripristino")
	}
	// da Ferrite al firmware di arrivo: ammesso, e poi il ripristino non vale più
	if err := rt950SwapCheck("ferrite", "nicfw", true, a.rt950CopyState()); err != nil {
		t.Fatal(err)
	}
	a.rt950AfterLoad("COM7", "nicfw")
	c := a.rt950CopyState()
	if c == nil || !c.OK || c.Restored {
		t.Fatalf("dopo il caricamento: %+v", c)
	}
	if err := rt950SwapCheck("ferrite", "orig", true, c); err == nil {
		t.Fatal("secondo ritorno da Ferrite senza un ripristino nuovo: doveva essere rifiutato")
	}
	// la radio di quella porta è ricordata con il firmware appena caricato
	if l := a.store.Get().PortRadios[probeKey("COM7")]; len(l) == 0 || l[0] != nicfw950ID {
		t.Fatalf("radio ricordata sulla porta: %v", l)
	}
	a.rt950AfterLoad("COM7", "ferrite")
	if l := a.store.Get().PortRadios[probeKey("COM7")]; l[0] != ferriteID {
		t.Fatalf("radio ricordata sulla porta: %v", l)
	}
}
