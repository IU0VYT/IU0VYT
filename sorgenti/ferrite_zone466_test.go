//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// zone di Ferrite e di Hiram (4.66): radio simulata con tre zone
func ferZoneRadio(t *testing.T, id string) (*genModel, *ferEmu) {
	t.Helper()
	m := genByID[id]
	f := ferFam{}
	radio := ferBlankFor(m)
	z2 := ferZoneNew("Ponti")
	z2[16], z2[19], z2[22], z2[23] = 0, 7, 5, 0 // scelte cambiate sulla radio: devono restare
	ferPutZones(radio, [][]byte{ferZoneNew("Casa"), z2, ferZoneNew("PMR")})
	for i, z := range []int{1, 2, 2, 0, 3} {
		c := &Chan{Rx: 145000000 + int64(i)*12500, Tx: 145000000 + int64(i)*12500, Name: fmt.Sprintf("C%d", i+1), Scan: true, Zone: z}
		if err := f.Set(m, radio, i, c); err != nil {
			t.Fatal(err)
		}
	}
	return m, f.emu(m, radio).(*ferEmu)
}

func ferZoneOf(e *ferEmu, i int) int {
	r, ok := e.chans[i]
	if !ok {
		return -2
	}
	if z := binary.LittleEndian.Uint16(r[2:]); z != 0xFFFF {
		return int(z) + 1
	}
	return 0
}

func TestFerriteZone466(t *testing.T) {
	for _, id := range []string{ferriteID, hiramID} {
		t.Run(id, func(t *testing.T) {
			m, e := ferZoneRadio(t, id)
			f := ferFam{}
			var img []byte
			emuRun(e, func() {
				var err error
				if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
					t.Fatal(err)
				}
			})
			names, max, ok := f.ZoneNames(m, img)
			if !ok || max != 16 || strings.Join(names, ",") != "Casa,Ponti,PMR" {
				t.Fatalf("zone lette: %v %d %v", names, max, ok)
			}
			for i, z := range []int{1, 2, 2, 0, 3} {
				if c := f.Get(m, img, i); c == nil || c.Zone != z {
					t.Fatalf("canale %d: %+v (zona attesa %d)", i+1, c, z)
				}
			}
			// senza modifiche non si scrive niente
			e.log = nil
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if bytes.ContainsAny(e.log, "\x13\x18\x12") {
				t.Fatalf("scrittura senza modifiche: % X", e.log)
			}
			// la prova B6 di Daniele: un canale nuovo, messo in una zona nuova
			if err := f.SetZoneNames(m, img, []string{"Casa", "Ripetitori", "PMR", "Prova"}); err != nil {
				t.Fatal(err)
			}
			nc := &Chan{Rx: 145500000, Tx: 145500000, Name: "PROVA", Scan: true, Zone: 4}
			if err := f.Set(m, img, 10, nc); err != nil {
				t.Fatal(err)
			}
			if g := f.Get(m, img, 10); g == nil || *g != *nc {
				t.Fatalf("canale nuovo riletto diverso: %+v", g)
			}
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if fmt.Sprint(e.zwritten) != "[1 3]" || len(e.zdeleted) != 0 || len(e.zones) != 4 {
				t.Fatalf("zone scritte %v, cancellate %v, zone nella radio %d", e.zwritten, e.zdeleted, len(e.zones))
			}
			if ferZoneNameOf(e.zones[1]) != "Ripetitori" || e.zones[1][16] != 0 || e.zones[1][19] != 7 || e.zones[1][22] != 5 {
				t.Errorf("zona rinominata: le scelte della radio non sono rimaste (% X)", e.zones[1])
			}
			if !bytes.Equal(e.zones[3], ferZoneNew("Prova")) || ferZoneOf(e, 10) != 4 || fmt.Sprint(e.written) != "[10]" {
				t.Errorf("zona nuova % X, canale nuovo in zona %d, scritti %v", e.zones[3], ferZoneOf(e, 10), e.written)
			}
			if got := e.image(); !bytes.Equal(got, img) {
				t.Fatal("la radio non ha quello che è stato scritto")
			}
			// zone tolte dalla coda: i loro canali restano senza zona, nel file e nella radio
			e.written, e.zwritten = nil, nil
			if err := f.SetZoneNames(m, img, []string{"Casa"}); err != nil {
				t.Fatal(err)
			}
			for i, z := range []int{1, 0, 0, 0, 0} {
				if c := f.Get(m, img, i); c == nil || c.Zone != z {
					t.Fatalf("dopo aver tolto le zone, canale %d: %+v", i+1, c)
				}
			}
			emuRun(e, func() {
				if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
					t.Fatal(err)
				}
			})
			if fmt.Sprint(e.zdeleted) != "[3 2 1]" || len(e.zones) != 1 || len(e.zwritten) != 0 {
				t.Fatalf("zone cancellate %v, rimaste %d, scritte %v", e.zdeleted, len(e.zones), e.zwritten)
			}
			if got := e.image(); !bytes.Equal(got, img) {
				t.Fatal("dopo la cancellazione la radio è diversa dal file")
			}
			// zona che non esiste, nome non valido, troppe zone
			if err := f.Set(m, img, 11, &Chan{Rx: 145500000, Tx: 145500000, Name: "X", Zone: 2}); err == nil {
				t.Error("accettata una zona che non esiste")
			}
			for _, bad := range [][]string{{"Casa", ""}, {"Casa", "àè"}, {"Casa", "12345678901234567"}, make([]string, 513)} {
				if err := f.SetZoneNames(m, append([]byte{}, img...), bad); err == nil {
					t.Errorf("accettato un elenco non valido: %q", bad)
				}
			}
		})
	}
}

// una zona non può avere più di 256 canali: il programma si ferma prima di scrivere
func TestFerriteZoneFull466(t *testing.T) {
	m, e := ferZoneRadio(t, hiramID)
	f := ferFam{}
	var img []byte
	emuRun(e, func() { img, _, _ = f.Download(context.Background(), m, "EMU", noProg) })
	for i := 100; i < 100+256; i++ {
		if err := f.Set(m, img, i, &Chan{Rx: 433000000, Tx: 433000000, Name: "P", Scan: true, Zone: 3}); err != nil {
			t.Fatal(err)
		}
	}
	e.log = nil
	emuRun(e, func() {
		_, err := f.Upload(context.Background(), m, "EMU", img, noProg)
		if err == nil || !strings.Contains(err.Error(), "troppi canali") {
			t.Fatalf("errore atteso, ottenuto %v", err)
		}
	})
	if bytes.ContainsAny(e.log, "\x13\x18\x12") {
		t.Fatalf("scritto qualcosa nonostante l'errore: % X", e.log)
	}
}

// file salvato con una versione precedente (senza zone) e file nuovo: le zone
// della radio non si toccano, i canali tengono la loro zona
func TestFerriteZoneOldFile466(t *testing.T) {
	m, e := ferZoneRadio(t, ferriteID)
	f := ferFam{}
	var img []byte
	emuRun(e, func() { img, _, _ = f.Download(context.Background(), m, "EMU", noProg) })
	old := append([]byte{}, img[:ferImgFull]...)
	if !f.Match(m, old) {
		t.Fatal("il file della 4.65 non si apre più")
	}
	if _, _, ok := f.ZoneNames(m, old); ok {
		t.Fatal("zone inventate per un file che non le ha")
	}
	if c := f.Get(m, old, 1); c == nil || c.Zone != 2 {
		t.Fatalf("zona del canale non letta dal file vecchio: %+v", c)
	}
	// la tabella manda il canale com'è (zona 2) o cambiato in un altro campo: la zona resta
	c := f.Get(m, old, 1)
	c.Name, c.Zone = "NUOVO", 0
	if err := f.Set(m, old, 1, c); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, old, 1); g.Zone != 2 || g.Name != "NUOVO" {
		t.Fatalf("zona persa con un file senza zone: %+v", g)
	}
	if err := f.Set(m, old, 20, &Chan{Rx: 145500000, Tx: 145500000, Name: "N", Scan: true, Zone: 3}); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, old, 20); g.Zone != 0 {
		t.Fatalf("canale nuovo in un file senza zone: zona %d", g.Zone)
	}
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", old, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if len(e.zwritten)+len(e.zdeleted) != 0 || len(e.zones) != 3 || ferZoneOf(e, 1) != 2 || ferZoneOf(e, 20) != 0 {
		t.Fatalf("zone toccate (%v, %v) o canali fuori posto (%d, %d)", e.zwritten, e.zdeleted, ferZoneOf(e, 1), ferZoneOf(e, 20))
	}
	// un file senza zone scritto in una radio che non ha quella zona: errore chiaro, niente scritto
	e.zones = e.zones[:1]
	for _, c := range e.chans {
		if binary.LittleEndian.Uint16(c[2:]) != 0 {
			c[2], c[3] = 0xFF, 0xFF
		}
	}
	e.log = nil
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", old, noProg); err == nil || !strings.Contains(err.Error(), "non esiste") {
			t.Fatalf("errore atteso, ottenuto %v", err)
		}
	})
	if bytes.ContainsAny(e.log, "\x13\x18\x12") {
		t.Fatalf("scritto qualcosa nonostante l'errore: % X", e.log)
	}
}

// canale che nomina una zona sparita e firmware che non dà le zone
func TestFerriteZoneOrphan466(t *testing.T) {
	m, e := ferZoneRadio(t, hiramID)
	f := ferFam{}
	e.chans[3][2], e.chans[3][3] = 9, 0 // zona 10, che non c'è
	var img []byte
	emuRun(e, func() { img, _, _ = f.Download(context.Background(), m, "EMU", noProg) })
	if c := f.Get(m, img, 3); c == nil || c.Zone != 0 {
		t.Fatalf("zona sparita non riportata a «nessuna»: %+v", c)
	}
	e.noZones = true
	emuRun(e, func() {
		var err error
		if img, _, err = f.Download(context.Background(), m, "EMU", noProg); err != nil {
			t.Fatal(err)
		}
	})
	if _, ok := ferZoneCount(img); ok {
		t.Fatal("zone «lette» da un firmware che non le dà")
	}
	if c := f.Get(m, img, 1); c == nil || c.Zone != 2 {
		t.Fatalf("canale: %+v", c)
	}
	// i canali si scrivono lo stesso, con la zona che hanno
	c := f.Get(m, img, 1)
	c.Name = "ALTRO"
	if err := f.Set(m, img, 1, c); err != nil {
		t.Fatal(err)
	}
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if ferZoneOf(e, 1) != 2 || len(e.zwritten)+len(e.zdeleted) != 0 {
		t.Fatalf("zona del canale %d, zone toccate %v %v", ferZoneOf(e, 1), e.zwritten, e.zdeleted)
	}
}
