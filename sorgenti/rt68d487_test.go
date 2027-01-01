//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// 4.87: Retevis RT68D / RT668D

// rt68dRadio487: memoria come quella di una radio, con i fatti del file di
// fabbrica: 8 canali digitali, 16 analogici, altri 8 digitali; zona 1 con i
// digitali, zona 2 con gli analogici; una lista di scansione con il solo
// «canale selezionato»; il resto riconoscibile.
func rt68dRadio487(t *testing.T) []byte {
	t.Helper()
	img := bytes.Repeat([]byte{0xFF}, rt68dSize)
	for _, id := range []uint16{1, 2, 3, 4, 5, 0xFFFF, 0x32, 0x0A, 0x100, 0x101} {
		a := rt68dOff[id]
		for k := 0; k < 24; k++ {
			img[a+k] = byte(int(id)*7 + k*3 + 1)
		}
	}
	rt68dPutStr(img[rt68dOff[1]:], 16, "RT68D")
	// impostazioni generali come nel file di fabbrica (dati 68-83 del blocco 2)
	copy(img[rt68dOff[2]+68:], []byte{0x05, 0x01, 0x01, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x02, 0x00, 0x11, 0x01, 0x01, 0x00, 0x01, 0x00})
	dig, _ := hex.DecodeString("00800200B4047C1BB4047C1B2400000002000100010100FD00F800C08000F000")
	ana, _ := hex.DecodeString("0180FF00B4047C1BB4047C1B240500000000000000F80040E0009E029E020000")
	put := func(pos int, body []byte, name string, ord int) {
		r := rt68dCh(img, pos)
		rt68dPutStr(r, 16, name)
		copy(r[32:], body)
		copy(r[64:], []byte{0, 0, byte(ord), 0, 0, 0, byte(pos + 1), 0})
		binary.LittleEndian.PutUint32(r[36:], uint32(446006250+12500*pos))
		binary.LittleEndian.PutUint32(r[40:], uint32(446006250+12500*pos))
	}
	for k := 0; k < 8; k++ {
		put(k, dig, "DCH "+string(rune('1'+k)), k+1)
		put(24+k, dig, "DCH "+string(rune('A'+k)), 9+k)
	}
	for k := 0; k < 16; k++ {
		put(8+k, ana, "ACH "+string(rune('a'+k)), k+1)
	}
	z := rt68dZone(img, 0)
	rt68dPutStr(z, rt68dZoneNm, "Zone 1")
	rt68dZonePut(img, 0, []int{1, 2, 3, 4, 5, 6, 7, 8, 25, 26, 27, 28, 29, 30, 31, 32})
	z = rt68dZone(img, 1)
	rt68dPutStr(z, rt68dZoneNm, "Zone 2")
	rt68dZonePut(img, 1, []int{9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24})
	sc := img[rt68dScOff:][:rt68dScanRec]
	rt68dPutStr(sc, 16, "Scan 1")
	copy(sc[32:], []byte{0xF0, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x08, 0x14, 0x06, 0x00, 0x86})
	copy(sc[53:], []byte{1, 1, 0, 1, 0, 0, 0})
	return img
}

func TestRT68D487(t *testing.T) {
	m := genByID["rt-rt68d"]
	f := m.Fam.(rt68dFam)
	if rt68dSize != 53134 || rt68dChOff != 256+2168+32+10304+772+2880+1088 {
		t.Fatalf("dimensioni: %d, canali a %d", rt68dSize, rt68dChOff)
	}
	base := f.blankImg(m)
	if !f.Match(m, base) || f.Match(m, base[:100]) || m.Slots != 256 || !rt68dFresh(base) {
		t.Error("riconoscimento dell'immagine")
	}
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, base, i) != nil {
			t.Fatal("canale in una memoria vuota")
		}
	}
	// canale analogico nella posizione 9: byte per byte il record «ACH 1» del file
	// di fabbrica (461,1125 MHz, 67,0 Hz nei due versi, potenza alta, 12,5 kHz)
	ach := &Chan{Rx: 461112500, Tx: 461112500, RxTone: "67.0", TxTone: "67.0", Narrow: true, Name: "ACH 1"}
	if err := f.Set(m, base, 8, ach); err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("410043004800200031000000" + strings.Repeat("FF", 20) +
		"0180FF00B4047C1BB4047C1B240500000000000000F80040E0009E029E020000" + "0000010000000900")
	if got := rt68dCh(base, 8); !bytes.Equal(got, want) {
		t.Errorf("canale analogico:\n% X\n% X", got, want)
	}
	if back := f.Get(m, base, 8); back == nil || *back != *ach {
		t.Errorf("riletto %+v", back)
	}
	// è entrato in una zona nuova, «Zone 1»
	if l, ok := rt68dZoneGet(base, 0); !ok || !reflect.DeepEqual(l, []int{9}) || rt68dZoneCount(base) != 1 {
		t.Errorf("zona %v %v", l, ok)
	}
	zw, _ := hex.DecodeString("5A006F006E00650020003100" + "0000" + strings.Repeat("FF", 16) + "01FF" + "0100" + "0100" + "0900" + strings.Repeat("FF", 30))
	if z := rt68dZone(base, 0); !bytes.Equal(z, zw) {
		t.Errorf("record della zona:\n% X\n% X", z, zw)
	}
	// canale digitale nuovo senza altri digitali: le scelte del programma del costruttore
	dch := &Chan{Rx: 446106250, Tx: 446106250, Dig: true, Narrow: true, Name: "DCH 1", Power: 2}
	if err := f.Set(m, base, 0, dch); err != nil {
		t.Fatal(err)
	}
	dw, _ := hex.DecodeString("00827C00" + "8A0A971A8A0A971A" + "24000000" + "01000100010100FD" + "0000" + "00C28001F0000000" + "01000000" + "0100")
	if got := rt68dCh(base, 0)[32:]; !bytes.Equal(got, dw) {
		t.Errorf("canale digitale:\n% X\n% X", got, dw)
	}
	dback := *dch
	dback.CC, dback.Slot = "1", 1 // 4.104: byte 52 = 01
	if back := f.Get(m, base, 0); back == nil || *back != dback {
		t.Errorf("riletto %+v", back)
	}
	if l, _ := rt68dZoneGet(base, 0); !reflect.DeepEqual(l, []int{9, 1}) {
		t.Errorf("zona %v", l)
	}
	// giro di valori
	for _, x := range []struct {
		i int
		c *Chan
	}{
		{20, &Chan{Rx: 400125000, Tx: 405125000, RxTone: "D023N", TxTone: "D754I", Name: "ABCDEFGHIJKLMNOP", Power: 2}},
		{21, &Chan{Rx: 469987500, Tx: 469987500, TxTone: "254.1", Narrow: true, TxOff: true, Name: "X"}},
		{255, &Chan{Rx: 430000000, Tx: 430000000, RxTone: "D645I", Name: "ultimo"}},
	} {
		i, c := x.i, x.c
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Errorf("canale %d: riletto %+v, scritto %+v", i+1, back, c)
		}
	}
	r := rt68dCh(base, 20)
	// D023 normale in ricezione = 19 con il bit 7; D754 invertito = 492 (0x1EC) con i bit 7 e 6; 25 kHz, potenza bassa
	if r[58] != 0x13 || r[59] != 0x80 || r[60] != 0xEC || r[61] != 0xC1 || r[33] != 0x8A || r[31] != 0 || r[30] != 'P' {
		t.Errorf("toni e opzioni: % X", r[30:62])
	}
	if r := rt68dCh(base, 21); r[33] != 0xC0 || r[58] != 0xFF || r[59] != 0xFF || r[60] != 0xED || r[61] != 0x09 {
		t.Errorf("sola ricezione: % X", r[32:62])
	}
	// numeri d'ordine: analogici 9, 21, 22, 256 = 1, 2, 3, 4; digitale 1 = 1
	for pos, ord := range map[int]int{8: 1, 20: 2, 21: 3, 255: 4, 0: 1} {
		if v := int(binary.LittleEndian.Uint16(rt68dCh(base, pos)[66:])); v != ord {
			t.Errorf("ordine del canale %d: %d, atteso %d", pos+1, v, ord)
		}
	}
	// toni fuori elenco e frequenze impossibili rifiutati
	for _, c := range []*Chan{
		{Rx: 446e6, Tx: 446e6, TxTone: "150.0"}, {Rx: 446e6, Tx: 446e6, RxTone: "D017N"}, {Rx: 446e6, Tx: 446e6, RxTone: "62.5"},
		{Rx: 0, Tx: 446e6}, {Rx: 446e6, Tx: 5e9},
	} {
		if err := f.Set(m, append([]byte{}, base...), 30, c); err == nil {
			t.Errorf("accettato %+v", c)
		}
	}
	if !f.toneOK(genTone{Mode: "Tone", Hz10: 693}, genTone{Mode: "DTCS", Code: 645}) || f.toneOK(genTone{Mode: "Tone", Hz10: 1598}, genTone{Mode: "DTCS", Code: 17}) {
		t.Error("toneOK")
	}
	// un tono mai visto nella radio si legge «nessuno»; FF 3F anche
	for _, x := range [][2]byte{{0xFF, 0x3F}, {0xFF, 0xFF}, {0x01, 0x00}, {0x11, 0x80}, {0x13, 0x40}} {
		if s := rt68dToneDec(x[0], x[1]); s != "" {
			t.Errorf("tono % X letto %q", x, s)
		}
	}
	// da analogico a digitale e ritorno: il nome resta, la zona resta, l'ordine va in coda al tipo nuovo
	if err := f.Set(m, base, 8, &Chan{Rx: 461112500, Tx: 461112500, Dig: true, Narrow: true, Name: "ACH 1"}); err != nil {
		t.Fatal(err)
	}
	r = rt68dCh(base, 8)
	if r[32] != 0 || !bytes.Equal(r[44:66], rt68dCh(base, 0)[44:66]) || binary.LittleEndian.Uint16(r[66:]) != 2 || rt68dStr(r, 16) != "ACH 1" {
		t.Errorf("diventato digitale: % X", r[32:])
	}
	if l, _ := rt68dZoneGet(base, 0); !reflect.DeepEqual(l, []int{9, 1, 21, 22, 256}) {
		t.Errorf("zona dopo il cambio di tipo %v", l)
	}
	if v := binary.LittleEndian.Uint16(rt68dCh(base, 20)[66:]); v != 1 {
		t.Errorf("gli analogici non sono stati rinumerati: %d", v)
	}
	if d := m.def(); d.Digital != "DMR" || !d.ZoneNames {
		t.Errorf("scheda: digitale %q, nomi delle zone %v", d.Digital, d.ZoneNames)
	}
	if o := genByID["rt-rt668d"]; o == nil || o.Bands[0] != (band{446000000, 446200000}) || o.Fam != m.Fam {
		t.Error("RT668D")
	}
}

// P4 e P64: stessa memoria, altre scelte per un canale nuovo (quelle del loro programma)
func TestRT68DP4487(t *testing.T) {
	for _, id := range []string{"rt-p4", "rt-p64"} {
		m := genByID[id]
		f := m.Fam.(rt68dFam)
		if !rt68dP4(m) || rt68dP4(genByID["rt-rt68d"]) || m.Slots != 256 {
			t.Fatal(id, "opzioni del modello")
		}
		img := f.blankImg(m)
		// analogico come «ACH 1» del file di fabbrica di P4 (potenza alta, 12,5 kHz, 67,0 Hz)
		ach := &Chan{Rx: 461112500, Tx: 461112500, RxTone: "67.0", TxTone: "67.0", Narrow: true, Name: "ACH 1"}
		if err := f.Set(m, img, 8, ach); err != nil {
			t.Fatal(err)
		}
		want, _ := hex.DecodeString("0180FF00B4047C1BB4047C1B240500000000000000F80040F0009E029E020000" + "0000010000000900")
		if got := rt68dCh(img, 8)[32:]; !bytes.Equal(got, want) {
			t.Errorf("%s analogico:\n% X\n% X", id, got, want)
		}
		// digitale nuovo: 7D, 0C, 01 07 (il programma parte dalla potenza bassa: qui si chiede alta)
		dch := &Chan{Rx: 461112500, Tx: 461112500, Dig: true, Narrow: true, Name: "DCH 1"}
		if err := f.Set(m, img, 0, dch); err != nil {
			t.Fatal(err)
		}
		dw, _ := hex.DecodeString("00807D00B4047C1BB4047C1B0C00000001000100010100FD010700C28001F0000000" + "010000000100")
		if got := rt68dCh(img, 0)[32:]; !bytes.Equal(got, dw) {
			t.Errorf("%s digitale:\n% X\n% X", id, got, dw)
		}
		dback := *dch
		dback.CC, dback.Slot = "1", 1 // 4.104: byte 52 = 01
		for i, c := range map[int]*Chan{8: ach, 0: &dback} {
			if back := f.Get(m, img, i); back == nil || *back != *c {
				t.Errorf("%s canale %d: %+v", id, i+1, back)
			}
		}
		// potenza bassa chiesta su un canale nuovo: resta il valore del programma (2)
		if err := f.Set(m, img, 1, &Chan{Rx: 461112500, Tx: 461112500, Name: "B", Power: 2}); err != nil || rt68dCh(img, 1)[33] != 0x8A {
			t.Errorf("%s potenza bassa: % X (%v)", id, rt68dCh(img, 1)[32:36], err)
		}
	}
}

func TestRT68DZone487(t *testing.T) {
	m := genByID["rt-rt68d"]
	f := m.Fam.(rt68dFam)
	img := rt68dRadio487(t)
	if rt68dFresh(img) || rt68dZoneCount(img) != 2 || rt68dCheck(img) != nil {
		t.Fatal("memoria di partenza")
	}
	n := 0
	for i := 0; i < m.Slots; i++ {
		if c := f.Get(m, img, i); c != nil {
			n++
			if c.Dig != (i < 8 || i >= 24) || c.Rx != int64(446006250+12500*i) || c.Power != 0 || !c.Narrow {
				t.Errorf("canale %d: %+v", i+1, c)
			}
			if !c.Dig && (c.RxTone != "67.0" || c.TxTone != "67.0") {
				t.Errorf("toni del canale %d: %+v", i+1, c)
			}
		}
	}
	if n != 32 {
		t.Fatalf("%d canali", n)
	}
	// una modifica non tocca niente fuori dal record
	mod := append([]byte{}, img...)
	c := f.Get(m, mod, 9)
	c.Rx, c.Tx, c.TxTone, c.Name = 446093750, 446093750, "D023N", "Ponte"
	if err := f.Set(m, mod, 9, c); err != nil {
		t.Fatal(err)
	}
	a := rt68dChOff + 9*rt68dRec
	if !bytes.Equal(mod[:a], img[:a]) || !bytes.Equal(mod[a+rt68dRec:], img[a+rt68dRec:]) {
		t.Error("la modifica di un canale ha toccato altro")
	}
	if r := rt68dCh(mod, 9); !bytes.Equal(r[44:58], rt68dCh(img, 9)[44:58]) || !bytes.Equal(r[62:], rt68dCh(img, 9)[62:]) {
		t.Error("cambiati byte del canale che il programma non gestisce")
	}
	// un canale digitale nuovo prende contatto, lista e codice colore dal primo digitale;
	// le zone sono piene (16 + 16): nasce «Zone 3»
	if err := f.Set(m, mod, 100, &Chan{Rx: 446e6, Tx: 446e6, Dig: true, Narrow: true, Name: "Nuovo"}); err != nil {
		t.Fatal(err)
	}
	if r := rt68dCh(mod, 100); !bytes.Equal(r[44:66], rt68dCh(img, 0)[44:66]) || r[34] != 2 || binary.LittleEndian.Uint16(r[66:]) != 17 {
		t.Errorf("digitale nuovo: % X", r[32:])
	}
	if l, ok := rt68dZoneGet(mod, 2); !ok || !reflect.DeepEqual(l, []int{101}) || rt68dStr(rt68dZone(mod, 2), 15) != "Zone 3" || rt68dZone(mod, 2)[30] != 3 {
		t.Errorf("zona nuova %v", l)
	}
	// cancellazione: il canale 3 esce dalla zona 1 e dalle liste di scansione
	sc := mod[rt68dScOff:][:rt68dScanRec]
	copy(sc[56:], []byte{3, 0, 0, 0, 3, 0, 10, 0})
	sc[33], sc[34], sc[35] = 1, 3, 0
	sc2 := mod[rt68dScOff+rt68dScanRec:][:rt68dScanRec]
	copy(sc2[56:], []byte{1, 0, 3, 0})
	if err := f.Set(m, mod, 2, nil); err != nil {
		t.Fatal(err)
	}
	if f.Get(m, mod, 2) != nil || !bytes.Equal(rt68dCh(mod, 2), bytes.Repeat([]byte{0xFF}, rt68dRec)) {
		t.Error("canale non cancellato")
	}
	if l, _ := rt68dZoneGet(mod, 0); !reflect.DeepEqual(l, []int{1, 2, 4, 5, 6, 7, 8, 25, 26, 27, 28, 29, 30, 31, 32}) {
		t.Errorf("zona 1 dopo la cancellazione %v", l)
	}
	if !bytes.Equal(sc[56:64], []byte{2, 0, 0, 0, 10, 0, 0xFF, 0xFF}) || sc[33] != 0 || sc[34] != 0xFF || sc[35] != 0xFF {
		t.Errorf("lista di scansione 1: % X / % X", sc[32:36], sc[56:66])
	}
	if !bytes.Equal(sc2[56:60], []byte{1, 0, 0, 0}) {
		t.Errorf("lista di scansione 2: % X", sc2[56:62])
	}
	// i digitali sono stati rinumerati senza buchi: il 4 è diventato il terzo
	if v := binary.LittleEndian.Uint16(rt68dCh(mod, 3)[66:]); v != 3 {
		t.Errorf("ordine dopo la cancellazione %d", v)
	}
	// cancellati tutti gli analogici: la zona 2 sparisce, «Zone 3» sale e prende il numero 2
	for i := 8; i < 24; i++ {
		if err := f.Set(m, mod, i, nil); err != nil {
			t.Fatal(err)
		}
	}
	if rt68dZoneCount(mod) != 2 || rt68dStr(rt68dZone(mod, 1), 15) != "Zone 3" || rt68dZone(mod, 1)[30] != 2 || rt68dZone(mod, 1)[32] != 2 {
		t.Errorf("zone dopo la cancellazione: %d, %q", rt68dZoneCount(mod), rt68dStr(rt68dZone(mod, 1), 15))
	}
	if !bytes.Equal(rt68dZone(mod, 2), bytes.Repeat([]byte{0xFF}, rt68dZoneRec)) || rt68dCheck(mod) != nil {
		t.Error("record della zona tolta non ripulito")
	}
	// nomi delle zone
	names, max, ok := f.ZoneNames(m, mod)
	if !ok || max != 15 || !reflect.DeepEqual(names, []string{"Zone 1", "Zone 3"}) {
		t.Errorf("nomi %v %d %v", names, max, ok)
	}
	if err := f.SetZoneNames(m, mod, []string{"Magazzino", "Zone 3"}); err != nil || rt68dStr(rt68dZone(mod, 0), 15) != "Magazzino" || rt68dZone(mod, 0)[30] != 1 {
		t.Errorf("rinomina: %v", err)
	}
	for _, bad := range [][]string{{"uno"}, {"", "x"}, {"sedici caratteri!", "x"}, {"città", "x"}} {
		if f.SetZoneNames(m, append([]byte{}, mod...), bad) == nil {
			t.Errorf("accettati i nomi %q", bad)
		}
	}
	// zone tutte piene: un canale nuovo è rifiutato e la memoria non cambia
	full := rt68dRadio487(t)
	for z := 0; z < rt68dZones; z++ {
		rt68dPutStr(rt68dZone(full, z), 15, "Z")
		rt68dZonePut(full, z, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})
	}
	was := append([]byte{}, full...)
	if err := f.Set(m, full, 200, &Chan{Rx: 446e6, Tx: 446e6}); err == nil || !strings.Contains(err.Error(), "non c'è posto in nessuna zona") || !bytes.Equal(full, was) {
		t.Errorf("zone piene: %v", err)
	}
	// spostamento con i dati grezzi: il record prende il numero della posizione nuova ed entra in una zona
	mv := rt68dRadio487(t)
	raw := f.Rec(m, mv, 9)
	if err := f.Set(m, mv, 9, nil); err != nil {
		t.Fatal(err)
	}
	f.PutRec(m, mv, 40, raw)
	if c := f.Get(m, mv, 40); c == nil || c.Name != "ACH b" || rt68dNum(rt68dCh(mv, 40)) != 41 {
		t.Errorf("spostato: %+v", c)
	}
	if l, _ := rt68dZoneGet(mv, 1); len(l) != 16 || l[15] != 41 || rt68dIn(l, 10) {
		t.Errorf("zona dopo lo spostamento %v", l)
	}
	if v := binary.LittleEndian.Uint16(rt68dCh(mv, 40)[66:]); v != 16 {
		t.Errorf("ordine del canale spostato %d", v)
	}
	// senza canali o con una zona che punta a un canale che non c'è non si scrive
	empty := f.blankImg(m)
	if rt68dCheck(empty) == nil {
		t.Error("memoria vuota accettata")
	}
	brk := rt68dRadio487(t)
	for k := range rt68dCh(brk, 4) {
		rt68dCh(brk, 4)[k] = 0xFF
	}
	if err := rt68dCheck(brk); err == nil || !strings.Contains(err.Error(), "la zona 1 contiene un canale che non esiste (5)") {
		t.Errorf("zona rotta: %v", err)
	}
}

func TestRT68DNorm487(t *testing.T) {
	m := genByID["rt-rt68d"]
	f := m.Fam.(rt68dFam)
	img := rt68dRadio487(t)
	// la radio può tenere un record fuori dalla sua posizione: il numero decide
	shuf := append([]byte{}, img...)
	copy(rt68dCh(shuf, 200), rt68dCh(img, 5))
	copy(rt68dCh(shuf, 5), bytes.Repeat([]byte{0xFF}, rt68dRec))
	// numeri d'ordine con un buco
	binary.LittleEndian.PutUint16(rt68dCh(shuf, 31)[66:], 40)
	if err := rt68dNorm(shuf); err != nil {
		t.Fatal(err)
	}
	want := append([]byte{}, img...)
	if !bytes.Equal(shuf, want) {
		t.Error("memoria non rimessa in ordine")
	}
	if c := f.Get(m, shuf, 5); c == nil || c.Name != "DCH 6" {
		t.Errorf("canale 6: %+v", c)
	}
	dup := append([]byte{}, img...)
	copy(rt68dCh(dup, 100), rt68dCh(img, 5))
	if err := rt68dNorm(dup); err == nil {
		t.Error("due record con lo stesso numero accettati")
	}
	bad := append([]byte{}, img...)
	rt68dCh(bad, 3)[32] = 2
	if err := rt68dNorm(bad); err == nil {
		t.Error("tipo di canale non valido accettato")
	}
}

func TestRT68DCable487(t *testing.T) {
	m := genByID["rt-rt68d"]
	f := m.Fam.(rt68dFam)
	oldW, oldA, oldH, oldP := rt68dWait, rt68dAckMax, rt68dHello, rt68dPause
	rt68dWait, rt68dAckMax, rt68dHello, rt68dPause = 400*time.Millisecond, 300*time.Millisecond, 150*time.Millisecond, 0
	defer func() { rt68dWait, rt68dAckMax, rt68dHello, rt68dPause = oldW, oldA, oldH, oldP }()
	base := rt68dRadio487(t)
	bg := context.Background()
	rdOrder := []uint16{2, 1, 3, 4, 5, 6, 7, 8, 0xFFFF, 0x32, 0x0A, 0x100, 0x101}
	wrOrder := []uint16{1, 2, 3, 4, 5, 6, 7, 8, 0x0A, 0x100, 0x101}
	e := f.emu(m, base).(*rt68dEmu)
	e.deaf = 2 // i primi due tentativi di collegamento cadono nel vuoto
	emuRun(e, func() {
		got, note, err := f.Download(bg, m, "COM7", noProg)
		if err != nil || note != "" || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		if !reflect.DeepEqual(e.reads, rdOrder) || e.ended != 1 || len(e.writes) != 0 {
			t.Errorf("blocchi letti %04X, chiusure %d", e.reads, e.ended)
		}
		mod := append([]byte{}, got...)
		if err := f.Set(m, mod, 9, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Name: "Nuovo nome"}); err != nil {
			t.Fatal(err)
		}
		if err := f.Set(m, mod, 2, nil); err != nil {
			t.Fatal(err)
		}
		// i blocchi di sola lettura non arrivano alla radio nemmeno se nella scheda sono diversi
		for _, id := range []uint16{0xFFFF, 0x32} {
			mod[rt68dOff[id]+3] ^= 0x55
		}
		e.reads = nil
		if _, err := f.Upload(bg, m, "COM7", mod, noProg); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
		if !reflect.DeepEqual(e.writes, wrOrder) || !reflect.DeepEqual(e.reads, []uint16{2}) || e.ended != 2 {
			t.Errorf("blocchi scritti %04X, letti %04X, chiusure %d", e.writes, e.reads, e.ended)
		}
		now := e.image()
		for _, b := range rt68dBlocks {
			a := rt68dOff[b.id]
			src := mod
			if !b.write {
				src = base
			}
			if !bytes.Equal(now[a:a+b.n], src[a:a+b.n]) {
				t.Errorf("blocco %04X diverso dopo la scrittura", b.id)
			}
		}
		if _, err := f.Upload(bg, m, "COM7", got[:100], noProg); err == nil {
			t.Error("scritta un'immagine corta")
		}
		// una memoria senza canali non parte nemmeno
		none := append([]byte{}, got...)
		for i := 0; i < 256; i++ {
			_ = f.Set(m, none, i, nil)
		}
		e.writes = nil
		if _, err := f.Upload(bg, m, "COM7", none, noProg); err == nil || !strings.Contains(err.Error(), "almeno un canale") || len(e.writes) != 0 {
			t.Errorf("memoria senza canali: %v", err)
		}
	})
	// scheda nuova: prima la lettura, poi canali e zone della scheda; identità,
	// contatti e impostazioni restano quelli della radio
	e = f.emu(m, base).(*rt68dEmu)
	emuRun(e, func() {
		card := f.blankImg(m)
		if err := f.Set(m, card, 0, &Chan{Rx: 446006250, Tx: 446006250, RxTone: "88.5", TxTone: "88.5", Narrow: true, Name: "Uno"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(bg, m, "COM7", card, noProg); err != nil {
			t.Fatalf("scheda nuova: %v", err)
		}
		now := e.image()
		for _, id := range []uint16{1, 2, 3, 4, 5, 0xFFFF, 0x32, 0x0A, 0x100, 0x101} {
			a := rt68dOff[id]
			n := 0
			for _, b := range rt68dBlocks {
				if b.id == id {
					n = b.n
				}
			}
			if !bytes.Equal(now[a:a+n], base[a:a+n]) {
				t.Errorf("scheda nuova: cambiato il blocco %04X", id)
			}
		}
		if c := f.Get(m, now, 0); c == nil || c.Name != "Uno" || c.Dig || f.Get(m, now, 1) != nil || rt68dZoneCount(now) != 1 {
			t.Errorf("scheda nuova: canale %+v, zone %d", c, rt68dZoneCount(now))
		}
		if len(e.reads) != 14 || len(e.writes) != 11 {
			t.Errorf("scheda nuova: %d letture, %d scritture", len(e.reads), len(e.writes))
		}
		// una scheda nuova senza canali non fa nemmeno la lettura
		e.reads = nil
		if _, err := f.Upload(bg, m, "COM7", f.blankImg(m), noProg); err == nil || len(e.reads) != 0 {
			t.Errorf("scheda nuova vuota: %v", err)
		}
	})
	for name, set := range map[string]func(e *rt68dEmu){
		"non risponde":                            func(e *rt68dEmu) { e.deaf = 99 },
		"lettura del blocco 0x0004 incompleta":    func(e *rt68dEmu) { e.bad = 4 },
		"non ha confermato la fine della lettura": func(e *rt68dEmu) { e.noEnd = true },
		"risposta inattesa della radio":           func(e *rt68dEmu) { copy(e.blocks[8][rt68dRec*50:], e.blocks[8][:rt68dRec]) },
	} {
		e = f.emu(m, base).(*rt68dEmu)
		set(e)
		emuRun(e, func() {
			if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s: %v", name, err)
			}
		})
	}
	e = f.emu(m, base).(*rt68dEmu)
	e.mute = 7
	emuRun(e, func() {
		if _, err := f.Upload(bg, m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non ha confermato il blocco 0x0007") {
			t.Errorf("blocco non confermato: %v", err)
		}
		if len(e.writes) != 6 {
			t.Errorf("dopo il blocco muto la scrittura è andata avanti: %04X", e.writes)
		}
	})
	e = f.emu(m, base).(*rt68dEmu)
	e.end18 = true // conferma di chiusura senza l'ultimo byte
	emuRun(e, func() {
		if got, _, err := f.Download(bg, m, "COM7", noProg); err != nil || !bytes.Equal(got, base) {
			t.Errorf("chiusura di 18 byte: %v", err)
		}
	})
	// cavo che rimanda indietro i dati: l'eco non è una risposta, lettura e scrittura riescono
	e = f.emu(m, base).(*rt68dEmu)
	e.echo = true
	emuRun(e, func() {
		got, _, err := f.Download(bg, m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura con l'eco: %v", err)
		}
		if _, err := f.Upload(bg, m, "COM7", got, noProg); err != nil || len(e.writes) != 11 {
			t.Errorf("scrittura con l'eco: %v (%d blocchi)", err, len(e.writes))
		}
	})
	// solo l'eco, nessuna radio: «non risponde», non una risposta sbagliata (in
	// «Identifica» il tentativo deve risultare muto)
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		go func() {
			for {
				c, err := emuByte(b)
				if err != nil {
					return
				}
				b.Write([]byte{c})
			}
		}()
		return a, nil
	}
	t0 := time.Now()
	_, _, err := f.Download(bg, m, "COM7", noProg)
	openPortFunc = old
	if err == nil || !strings.Contains(err.Error(), "non risponde") || time.Since(t0) < 5*rt68dHello {
		t.Errorf("solo eco: %v dopo %v", err, time.Since(t0))
	}
	// annullamento
	e = f.emu(m, base).(*rt68dEmu)
	e.deaf = 99
	emuRun(e, func() {
		ctx, cancel := context.WithCancel(bg)
		cancel()
		if _, _, err := f.Download(ctx, m, "COM7", noProg); err == nil {
			t.Error("lettura annullata senza errore")
		}
	})
	// pacchetti del PC: i quattro del programma del costruttore, byte per byte
	for want, got := range map[string][]byte{
		"5F5F1E0000230026020040111200" + strings.Repeat("00", 18) + "FFFF55AA": rt68dPkt(0x23, [2]byte{0x40, 0x11}, make([]byte, 18)),
		"5F5F1000002300260200411104000000" + "0000FFFF55AA":                    rt68dPkt(0x23, [2]byte{0x41, 0x11}, make([]byte, 4)),
		"5F5F0E000023002602004D110200" + "0001FFFF55AA":                        rt68dPkt(0x23, [2]byte{0x4D, 0x11}, []byte{0x00, 0x01}),
		"5F5F2E000023002602004411220032000102030405060708090A0B0C0D0E0F101112131415161718191A1B1C1D1E1F20FFFF55AA": rt68dPkt(0x23, [2]byte{0x44, 0x11},
			append([]byte{0x32, 0x00}, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}...)),
	} {
		if strings.ToUpper(hex.EncodeToString(got)) != want {
			t.Errorf("pacchetto % X", got)
		}
	}
	if p := rt68dPkt(0x32, [2]byte{0x00, 0x07}, rt68dModelAsk); len(p) != 52 || p[2] != 0x2E || p[5] != 0x32 || p[12] != 0x22 {
		t.Errorf("richiesta del modello % X", p[:14])
	}
}

// impostazioni generali: valori di fabbrica, ogni voce cambia solo i suoi bit
func TestRT68DImpostazioni487(t *testing.T) {
	img := rt68dRadio487(t)
	for id, n := range map[string]int{"rt-rt68d": 9, "rt-rt668d": 9, "rt-p4": 7, "rt-p64": 7} { // 4.89: più la password
		m := genByID[id]
		if settingsFor(id, m.Fam.(rt68dFam).blankImg(m)) != nil || !settingsAvailable(id) {
			t.Fatal(id, "impostazioni offerte in una scheda nuova, o non dichiarate")
		}
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != n {
			t.Fatalf("%s: tabella delle impostazioni mancante o di lunghezza sbagliata", id)
		}
		fab := map[string]struct {
			val  string
			off  int
			mask byte
			n    int
		}{
			"squelch": {"5", 68, 0xFF, 10}, "scanmode": {"1", 69, 0xFF, 2}, "voxsw": {"false", 70, 0x80, 2}, "voxlevel": {"0", 70, 0x0F, 9},
			"roger": {"0", 71, 0xFF, 2}, "save": {"1", 78, 0x0F, 4}, "savedelay": {"1", 78, 0xF0, 12}, "voice": {"1", 79, 0xFF, 3},
		}
		used := map[int]byte{}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			w, ok := fab[d.Key]
			if !ok && d.Key == "progpw" {
				continue // 4.89: rt68d489_test.go
			}
			if !ok {
				t.Fatalf("voce non prevista: %s", d.Key)
			}
			if used[w.off]&w.mask != 0 {
				t.Errorf("%s: bit già usati da un'altra voce", d.Key)
			}
			used[w.off] |= w.mask
			if got, err := readSetting(d, img); err != nil || got != w.val {
				t.Errorf("%s %s: valore di fabbrica %q (%v), atteso %q", id, d.Key, got, err, w.val)
			}
			if d.Type == "list" && len(d.Options) != w.n {
				t.Errorf("%s: %d scelte, attese %d", d.Key, len(d.Options), w.n)
			}
			vals := []string{"true", "false"}
			if d.Type == "list" {
				vals = d.Options
			}
			a := rt68dOff[2] + w.off
			for _, v := range vals {
				mod := append([]byte{}, img...)
				if err := writeSetting(d, mod, v); err != nil {
					t.Fatalf("%s = %s: %v", d.Key, v, err)
				}
				if got, _ := readSetting(d, mod); got != v {
					t.Errorf("%s: scritto %s, riletto %s", d.Key, v, got)
				}
				mod[a] = mod[a]&^w.mask | img[a]&w.mask
				if !bytes.Equal(mod, img) {
					t.Errorf("%s = %s: cambiati byte fuori dai bit della voce", d.Key, v)
				}
			}
		}
		if id == "rt-p4" && (used[70] != 0 || len(used) != 5) {
			t.Errorf("P4: voci %v", used)
		}
	}
	// i valori scritti: ritardo di 60 s = 11 nei 4 bit alti, VOX al livello 9, guida vocale in cinese
	tb := settingsFor("rt-rt68d", img)
	mod := append([]byte{}, img...)
	for i := range tb.Settings {
		d := &tb.Settings[i]
		for k, v := range map[string]string{"savedelay": "11", "voxlevel": "8", "voxsw": "true", "voice": "2", "save": "3"} {
			if d.Key == k {
				if err := writeSetting(d, mod, v); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if b := mod[rt68dOff[2]+68:][:12]; !bytes.Equal(b, []byte{0x05, 0x01, 0x89, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x02, 0x00, 0xB3, 0x02}) {
		t.Errorf("byte scritti: % X", b)
	}
}

// Controprova con i file di fabbrica dei due programmi del costruttore (non
// sono nel progetto): RT68D_DAT=<cartella con RT68D.dat, RT668D.dat e P4.dat>,
// i tre NewLoad.dat rinominati.
func TestRT68DFabbrica487(t *testing.T) {
	dir := os.Getenv("RT68D_DAT")
	if dir == "" {
		t.Skip("RT68D_DAT non impostata")
	}
	ids := map[string]uint16{"01": 1, "02": 2, "03": 3, "04": 4, "05": 5, "06": 6, "07": 7, "08": 8, "0A": 0x0A, "KL": 0x100, "ML": 0x101}
	for _, id := range []string{"rt-rt68d", "rt-rt668d", "rt-p4"} {
		m := genByID[id]
		f := m.Fam.(rt68dFam)
		data, err := os.ReadFile(filepath.Join(dir, m.Model+".dat"))
		if os.IsNotExist(err) {
			t.Logf("%s: file di fabbrica non presente, saltato", id)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		img := f.blankImg(m)
		for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
			eq := strings.IndexByte(line, '=')
			if eq < 12 || len(line) < 2 {
				continue
			}
			blk, ok := ids[line[:2]]
			if !ok {
				t.Fatalf("blocco sconosciuto %q", line[:8])
			}
			var pos int
			for _, c := range strings.TrimSpace(line[6:eq]) {
				pos = pos*10 + int(c-'0')
			}
			b, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(line[eq+1:]), " ", ""))
			if err != nil {
				t.Fatal(line[:12], err)
			}
			copy(img[rt68dOff[blk]+pos-16:], b)
		}
		ref := append([]byte{}, img...)
		if err := rt68dNorm(img); err != nil || !bytes.Equal(img, ref) {
			t.Fatalf("%s: il file di fabbrica non è già in ordine (%v)", id, err)
		}
		if err := rt68dCheck(img); err != nil || rt68dFresh(img) {
			t.Fatalf("%s: %v", id, err)
		}
		n, nd := 0, 0
		for i := 0; i < m.Slots; i++ {
			c := f.Get(m, img, i)
			if c == nil {
				continue
			}
			n++
			if c.Dig {
				nd++
				// 4.104: nei file di fabbrica i canali digitali chiamano il secondo contatto, la chiamata a tutti
				if c.Contact != "*" {
					t.Errorf("%s canale %d: contatto %q", id, i+1, c.Contact)
				}
			}
			if c.Rx < m.Bands[0].Lo || c.Rx > m.Bands[0].Hi || c.Name == "" {
				t.Errorf("%s canale %d: %+v", id, i+1, c)
			}
			// riscritto uguale: nessun byte cambia
			if err := f.Set(m, img, i, c); err != nil {
				t.Errorf("%s canale %d: %v", id, i+1, err)
			}
		}
		if !bytes.Equal(img, ref) {
			t.Errorf("%s: riscrivere i canali letti cambia la memoria", id)
		}
		// 4.104: i due contatti di fabbrica (gruppo 1, chiamata a tutti); l'elenco è «in fila» e ne accetta un terzo
		if bk := rt68dBook(img); bk.text(1) != "1" || bk.text(2) != "*" || bk.text(3) != "" || bk.create == nil {
			t.Errorf("%s: contatti di fabbrica %q %q %q", id, bk.text(1), bk.text(2), bk.text(3))
		}
		// ogni voce delle impostazioni ha nel file di fabbrica un valore fra le sue scelte
		tb := settingsFor(id, img)
		if tb == nil {
			t.Fatalf("%s: memoria di fabbrica presa per una scheda nuova", id)
		}
		for k := range tb.Settings {
			// la password di programmazione nei file di fabbrica è vuota: è un valore ammesso
			if v, err := readSetting(&tb.Settings[k], img); err != nil || (v == "" && tb.Settings[k].Key != "progpw") {
				t.Errorf("%s, %s: %q %v", id, tb.Settings[k].Key, v, err)
			}
		}
		names, _, _ := f.ZoneNames(m, img)
		t.Logf("%s: %d canali (%d digitali), zone %q", id, n, nd, names)
		if n == 0 || len(names) == 0 {
			t.Errorf("%s: niente canali o niente zone", id)
		}
	}
}
