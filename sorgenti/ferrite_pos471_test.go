//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
)

// valori di riferimento calcolati a mano dalle regole pubbliche dei locatori
func TestLocatore471(t *testing.T) {
	for _, c := range []struct {
		lat, lon float64
		want     string
	}{
		{41.9028, 12.4964, "JN61FV"},   // Roma
		{45.4642, 9.1900, "JN45OL"},    // Milano
		{-33.8688, 151.2093, "QF56OD"}, // Sydney
		{40.7128, -74.0060, "FN20XR"},  // New York
		{-90, -180, "AA00AA"}, {90, 180, "RR99XX"}, {0, 0, "JJ00AA"},
	} {
		if g := locGrid(c.lat, c.lon); g != c.want {
			t.Errorf("locGrid(%v, %v) = %s, atteso %s", c.lat, c.lon, g, c.want)
		}
	}
	// centro: JN61FV = longitudine 12° + 5 × 5' + 2,5', latitudine 41° + 21 × 2,5' + 1,25'
	lat, lon, ok := locCentre("jn61fv")
	if !ok || math.Abs(lon-(12+5.0/12+1.0/24)) > 1e-9 || math.Abs(lat-(41+21.0/24+1.0/48)) > 1e-9 {
		t.Errorf("centro di JN61FV: %v %v %v", lat, lon, ok)
	}
	if lat, lon, ok = locCentre("JN61"); !ok || lat != 41.5 || lon != 13 {
		t.Errorf("centro di JN61: %v %v %v", lat, lon, ok)
	}
	if lat, lon, ok = locCentre("JN61FV55"); !ok || locGrid(lat, lon) != "JN61FV" || locGrid8(lat, lon) != "JN61FV55" {
		t.Errorf("JN61FV55: %v %v %v %s", lat, lon, ok, locGrid8(lat, lon))
	}
	for _, g := range []string{"JN61FV00", "JN61FV99", "AA00AA00", "RR99XX99", "IO91WM37"} {
		if la, lo, ok := locCentre(g); !ok || locGrid8(la, lo) != g {
			t.Errorf("%s → %s", g, locGrid8(la, lo))
		}
	}
	for _, bad := range []string{"", "JN6", "SN61FV", "JN61FY", "JNX1FV", "JN61F", "JN61FVAA", "12345678"} {
		if locValid(bad) {
			t.Errorf("%q accettato come locatore", bad)
		}
	}
	// ogni quadratino torna in se stesso passando dal suo centro
	for fx := 0; fx < 18; fx++ {
		for sy := 0; sy < 10; sy++ {
			for u := 0; u < 24; u++ {
				g := string([]byte{byte('A' + fx), byte('A' + (fx+sy)%18), byte('0' + sy), byte('0' + (sy+u)%10), byte('A' + u), byte('A' + (u+fx)%24)})
				la, lo, ok := locCentre(g)
				if !ok || locGrid(la, lo) != g {
					t.Fatalf("%s → %v, %v → %s", g, la, lo, locGrid(la, lo))
				}
			}
		}
	}
	if la, lo, isLoc, ok := posParse(" 41.9028 , 12.4964 "); !ok || isLoc || la != 41.9028 || lo != 12.4964 {
		t.Errorf("coordinate: %v %v %v %v", la, lo, isLoc, ok)
	}
	for _, bad := range []string{"91, 0", "0, 181", "41.9", "a, b", "41.9, 12.4, 3"} {
		if _, _, _, ok := posParse(bad); ok {
			t.Errorf("%q accettato come posizione", bad)
		}
	}
}

func ferMod471(t *testing.T) *genModel {
	m := genByID["rtl-rt950pro-ferrite"]
	if m == nil {
		t.Fatal("scheda Ferrite assente")
	}
	return m
}

// la posizione nell'immagine: locatore, coordinate precise, cancellazione, dati grezzi
func TestFerritePosImmagine471(t *testing.T) {
	m := ferMod471(t)
	f := ferFam{}
	img := ferBlank()
	base := &Chan{Rx: 145600000, Tx: 145000000, Name: "R0", TxTone: "88.5", Scan: true}
	c := *base
	c.Loc = "jn61fv"
	if err := f.Set(m, img, 9, &c); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, img, 9); g == nil || g.Loc != "JN61FV" {
		t.Fatalf("locatore riletto: %+v", g)
	}
	p := ferPosRec(img, 9)
	lat, lon := ferPosDeg(p[1:])
	if p[0] != 1 || math.Abs(lat-41.8958333) > 1e-6 || math.Abs(lon-12.4583333) > 1e-6 {
		t.Fatalf("byte della posizione: % x (%v, %v)", p, lat, lon)
	}
	// coordinate precise: restano tali e non vengono arrotondate rileggendo e riscrivendo
	c.Loc = "41.9028123, 12.4964321"
	if err := f.Set(m, img, 9, &c); err != nil {
		t.Fatal(err)
	}
	g := f.Get(m, img, 9)
	if g.Loc != "41.90281, 12.49643" {
		t.Fatalf("coordinate rilette: %q", g.Loc)
	}
	before := append([]byte{}, ferPosRec(img, 9)...)
	if err := f.Set(m, img, 9, g); err != nil || !bytes.Equal(before, ferPosRec(img, 9)) {
		t.Fatalf("riscrivere il canale letto ha cambiato la posizione: % x → % x (%v)", before, ferPosRec(img, 9), err)
	}
	// i dati grezzi portano la posizione con sé
	raw := f.Rec(m, img, 9)
	f.PutRec(m, img, 20, raw)
	if g := f.Get(m, img, 20); g == nil || g.Loc != "41.90281, 12.49643" || !bytes.Equal(ferPosRec(img, 20), before) {
		t.Fatalf("canale spostato: %+v", g)
	}
	// testo sbagliato: errore e canale non toccato
	bad := *base
	bad.Name, bad.Loc = "ALTRO", "ROMA"
	if err := f.Set(m, img, 9, &bad); err == nil || f.Get(m, img, 9).Name != "R0" {
		t.Fatalf("posizione sbagliata accettata (%v)", err)
	}
	// senza posizione e cancellazione del canale
	if err := f.Set(m, img, 9, base); err != nil || f.Get(m, img, 9).Loc != "" || ferPosRec(img, 9)[0] != 0 {
		t.Fatalf("posizione non tolta (%v)", err)
	}
	if err := f.Set(m, img, 20, nil); err != nil || ferPosRec(img, 20)[0] != 0 {
		t.Fatalf("posizione rimasta dopo la cancellazione (%v)", err)
	}
	// un file di una versione precedente si apre, ma non può ricevere posizioni
	old := append([]byte{}, img[:ferImgZ]...)
	if !f.Match(m, old) || f.Get(m, old, 9) == nil || f.Get(m, old, 9).Loc != "" {
		t.Fatal("immagine della 4.66 non letta")
	}
	if err := f.Set(m, old, 9, &c); err == nil || !strings.Contains(err.Error(), "leggi di nuovo la radio") {
		t.Fatalf("errore atteso, avuto %v", err)
	}
	if err := f.Set(m, old, 9, base); err != nil {
		t.Fatal(err)
	}
}

// via cavo, con Ferrite e con Hiram: lettura, nessuna scrittura senza modifiche,
// posizione nuova, cambiata, tolta, canale nuovo con posizione, canale cancellato
func TestFerritePosCavo471(t *testing.T) {
	for _, id := range []string{ferriteID, hiramID} {
		t.Run(id, func(t *testing.T) {
			m, e := ferZoneRadio(t, id)
			f := ferFam{}
			// sulla radio: il canale 1 con il centro di JN61FV, il 3 con coordinate precise
			la, lo, _ := locCentre("JN61FV")
			a, b := ferPosE7(la, lo)
			e.pos[0] = []byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24), byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24)}
			e.pos[2] = []byte{0x7B, 0x15, 0xFA, 0x18, 0x21, 0xD0, 0x72, 0x07} // 41.9042683, 12.4964897
			e.pos[777] = e.pos[0]                                             // posizione senza canale: non esiste per la radio
			var img []byte
			emuRun(e, func() {
				var err error
				if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
					t.Fatal(err)
				}
			})
			for _, n := range e.posAsked {
				if n > ferPosAsk {
					t.Fatalf("chiesti %d canali in una volta", n)
				}
			}
			want := []string{"JN61FV", "", "41.90427, 12.49649", "", ""}
			for i, w := range want {
				if c := f.Get(m, img, i); c == nil || c.Loc != w {
					t.Fatalf("canale %d: %+v (posizione attesa %q)", i+1, c, w)
				}
			}
			e.log = nil
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if bytes.ContainsAny(e.log, "\x13\x18\x12") {
				t.Fatalf("scrittura senza modifiche: % X", e.log)
			}
			set := func(i int, loc string, c *Chan) {
				t.Helper()
				if c == nil {
					c = f.Get(m, img, i)
				}
				c.Loc = loc
				if err := f.Set(m, img, i, c); err != nil {
					t.Fatal(err)
				}
			}
			set(1, "JN45OL", nil)        // posizione nuova
			set(0, "jn61gw", nil)        // cambiata
			set(2, "", nil)              // tolta
			set(3, "45.4642, 9.19", nil) // coordinate
			set(60, "JN61FV37", &Chan{Rx: 433100000, Tx: 433100000, Name: "FINE", Scan: true})
			set(50, "JN63", &Chan{Rx: 433000000, Tx: 433000000, Name: "NUOVO", Scan: true})
			if err := f.Set(m, img, 4, nil); err != nil { // canale cancellato
				t.Fatal(err)
			}
			e.log, e.pwritten, e.pcleared = nil, nil, nil
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if fmt.Sprint(e.pwritten) != "[0 1 3 50 60]" || fmt.Sprint(e.pcleared) != "[2]" {
				t.Fatalf("posizioni scritte %v, tolte %v", e.pwritten, e.pcleared)
			}
			back := e.image()
			for i, w := range map[int]string{0: "JN61GW", 1: "JN45OL", 2: "", 3: "45.46420, 9.19000", 50: "JN63", 60: "JN61FV37"} {
				c := f.Get(m, back, i)
				if c == nil || c.Loc != w {
					t.Fatalf("dopo la scrittura, canale %d: %+v (attesa %q)", i+1, c, w)
				}
			}
			if f.Get(m, back, 4) != nil || len(e.pos[4]) != 0 {
				t.Fatal("canale 5 non cancellato")
			}
			// seconda scrittura della stessa memoria: niente da fare
			e.log = nil
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if bytes.ContainsAny(e.log, "\x13\x18\x12") {
				t.Fatalf("seconda scrittura non vuota: % X", e.log)
			}
			// un canale sostituito da un altro senza posizione: la radio terrebbe quella vecchia, va tolta
			if err := f.Set(m, img, 1, &Chan{Rx: 430000000, Tx: 430000000, Name: "ALTRO", Scan: true}); err != nil {
				t.Fatal(err)
			}
			e.pwritten, e.pcleared = nil, nil
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if len(e.pwritten) != 0 || fmt.Sprint(e.pcleared) != "[1]" {
				t.Fatalf("canale sostituito: scritte %v, tolte %v", e.pwritten, e.pcleared)
			}
		})
	}
}

// molte posizioni: più pacchetti in lettura e in scrittura
func TestFerritePosMolte471(t *testing.T) {
	m, e := ferZoneRadio(t, ferriteID)
	f := ferFam{}
	var img []byte
	emuRun(e, func() { img, _, _ = f.Download(context.Background(), m, "EMU", noProg) })
	for i := 100; i < 400; i++ {
		loc := string([]byte{'J', 'N', byte('0' + i%10), byte('0' + i/10%10), byte('A' + i%24), byte('A' + i/24%24)})
		if err := f.Set(m, img, i, &Chan{Rx: 145000000, Tx: 145000000, Name: "P", Scan: true, Loc: loc}); err != nil {
			t.Fatal(err)
		}
	}
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if len(e.pwritten) != 300 {
		t.Fatalf("posizioni scritte: %d", len(e.pwritten))
	}
	var back []byte
	emuRun(e, func() {
		var err error
		if back, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	if !bytes.Equal(back[ferPosBase:], img[ferPosBase:]) {
		t.Fatal("le posizioni rilette non sono quelle scritte")
	}
}

// firmware che non dà le posizioni, e file di una versione precedente
func TestFerritePosSenza471(t *testing.T) {
	m, e := ferZoneRadio(t, ferriteID)
	f := ferFam{}
	e.noPos = true
	var img []byte
	emuRun(e, func() {
		var err error
		if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	c := f.Get(m, img, 0)
	c.Loc = "JN61FV"
	if err := f.Set(m, img, 0, c); err != nil {
		t.Fatal(err)
	}
	emuRun(e, func() {
		note, err := f.Upload(context.Background(), m, "EMU", img, noProg)
		if err != nil || !strings.Contains(note, "posizioni dei canali non sono state scritte") {
			t.Fatalf("nota %q, errore %v", note, err)
		}
	})
	// file vecchio: le posizioni della radio restano
	e.noPos = false
	e.pos[0] = []byte{1, 0, 0, 0, 2, 0, 0, 0}
	old := append([]byte{}, img[:ferImgZ]...)
	e.log, e.pwritten, e.pcleared = nil, nil, nil
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", old, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if len(e.pwritten)+len(e.pcleared) != 0 || len(e.pos[0]) != 8 {
		t.Fatalf("file vecchio: scritte %v, tolte %v", e.pwritten, e.pcleared)
	}
}

// la posizione passa solo alle radio che la tengono
func TestPosizioneFraRadio471(t *testing.T) {
	c := &Chan{Rx: 145600000, Tx: 145000000, Name: "R0", TxTone: "88.5", Scan: true, Loc: "JN61FV"}
	for id, want := range map[string]string{hiramID: "JN61FV", ferriteID: "JN61FV", "ogd77": "JN61FV", "rtl-rt950pro-nicfw": "", "ys-vx1": ""} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("scheda %s assente", id)
		}
		if got := modelChanLoc(m); got != (want != "") || m.def().ChanLoc != got {
			t.Fatalf("%s: colonna del locatore %v", id, got)
		}
		rep := &Report{}
		n := genAdapt(c, m, "R0", rep)
		if n == nil || n.Loc != want {
			t.Fatalf("%s: canale adattato %+v", id, n)
		}
		bad := *c
		bad.Loc = "ROMA" // un locatore sbagliato dell'archivio non ferma l'inoltro
		if n := genAdapt(&bad, m, "R0", rep); n == nil || n.Loc != "" {
			t.Fatalf("%s: locatore sbagliato passato: %+v", id, n)
		}
	}
}

// posizione fissa fra le impostazioni: byte della posizione e byte «in uso»
func TestFerritePosFissa471(t *testing.T) {
	for _, derived := range []bool{false, true} {
		tab := ferSetTable(424, derived)
		var d *setDef
		for i := range tab.Settings {
			if tab.Settings[i].Key == "fixedpos" {
				d = &tab.Settings[i]
			}
			if tab.Settings[i].Key == "fixedon" {
				t.Fatal("la vecchia casella è rimasta")
			}
		}
		if d == nil || d.Group != "Posizione" {
			t.Fatalf("voce assente (%+v)", d)
		}
		img := ferBlank()
		rec := img[ferSetBase:]
		if v, err := readSetting(d, img); err != nil || v != "" {
			t.Fatalf("senza posizione: %q %v", v, err)
		}
		if err := writeSetting(d, img, " 41.9028123, 12.4964321 "); err != nil {
			t.Fatal(err)
		}
		// 419028123 = 0x18F9DC9B, 124964321 = 0x0772CDE1, byte meno significativo per primo
		if rec[253] != 1 || !bytes.Equal(rec[254:262], []byte{0x9B, 0xDC, 0xF9, 0x18, 0xE1, 0xCD, 0x72, 0x07}) {
			t.Fatalf("byte: %d % X", rec[253], rec[254:262])
		}
		v, _ := readSetting(d, img)
		if v != "41.90281, 12.49643" {
			t.Fatalf("riletta %q", v)
		}
		// riscrivere il testo letto non arrotonda la posizione
		if err := writeSetting(d, img, v); err != nil || rec[254] != 0x9B {
			t.Fatalf("posizione arrotondata (%v)", err)
		}
		if err := writeSetting(d, img, "jn61fv"); err != nil {
			t.Fatal(err)
		}
		if v, _ := readSetting(d, img); v != "JN61FV" {
			t.Fatalf("locatore riletto %q", v)
		}
		if err := writeSetting(d, img, "ROMA"); err == nil {
			t.Fatal("testo sbagliato accettato")
		}
		if err := writeSetting(d, img, ""); err != nil || rec[253] != 0 {
			t.Fatalf("posizione fissa non tolta (%v)", err)
		}
		// record troppo corto: la voce non c'è
		for _, s := range ferSetTable(260, derived).Settings {
			if s.Key == "fixedpos" {
				t.Fatal("voce offerta con un record di 260 byte")
			}
		}
	}
}
