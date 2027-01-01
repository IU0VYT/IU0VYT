//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore e slot (senza la colonna «Contatto») per Retevis RT68D,
// RT668D, P4, P64, Radtel RT-5D e Bajeton DM-5000

import (
	"bytes"
	"strings"
	"testing"
)

func TestDmrSoli4104(t *testing.T) {
	type raw struct {
		rec  func(img []byte, i int) []byte
		at   int  // byte da guardare
		want byte // valore con codice colore 12 e slot 2
		mask byte
	}
	raws := map[string]raw{
		"rt68d": {func(img []byte, i int) []byte { return rt68dCh(img, i) }, 52, 0x2C, 0x2F},
	}
	n := 0
	for _, m := range genModels {
		var rw *raw
		switch m.Fam.(type) {
		case rt68dFam:
			r := raws["rt68d"]
			rw = &r
		default:
			continue
		}
		n++
		id := m.ID
		if d := m.def(); !d.DmrCols || d.DmrCont != "" {
			t.Fatalf("%s: colonne DMR %v, contatto %q", id, d.DmrCols, d.DmrCont)
		}
		img := append([]byte{}, genTryImg(m)...)
		if len(img) == 0 { // DM-5000: la memoria della radio simulata
			img = append([]byte{}, genEmuFor(m, nil).image()...)
		}
		lo := m.Bands[len(m.Bands)-1].Lo + 1000000
		if id == "rtl-rt5d" || lo < 400000000 {
			lo = 433000000
		}
		for _, b := range m.Bands {
			if lo < b.Lo || lo > b.Hi {
				continue
			}
		}
		if !m.inBands(lo) {
			lo = m.Bands[0].Lo + 100000
		}
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		set(0, &Chan{Name: "FM", Rx: lo, Tx: lo, Scan: true})
		if c := get(0); c == nil || c.Dig || c.CC != "" || c.Slot != 0 || c.Contact != "" {
			t.Fatalf("%s: canale analogico: %+v", id, c)
		}
		// canale DMR nuovo senza dati: i valori del programma del costruttore
		set(1, &Chan{Name: "DMR", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true})
		c := get(1)
		if c == nil || !c.Dig || c.CC == "" || c.Slot != 1 {
			t.Fatalf("%s: canale DMR nuovo: %+v", id, c)
		}
		before := append([]byte{}, img...)
		set(1, c)
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria: %s", id, diffRanges(before, img))
		}
		c.CC, c.Slot = "12", 2
		set(1, c)
		if g := get(1); g.CC != "12" || g.Slot != 2 {
			t.Fatalf("%s: riletto %+v", id, g)
		}
		if rw != nil {
			if b := rw.rec(img, 1)[rw.at]; b&rw.mask != rw.want {
				t.Fatalf("%s: byte %d = %02X", id, rw.at, b)
			}
		}
		// vuoti = restano
		c = get(1)
		c.CC, c.Slot = "", 0
		before = append(before[:0], img...)
		set(1, c)
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: i dati vuoti cambiano la memoria", id)
		}
		// slot 1 e codice colore 0
		c.CC, c.Slot = "0", 1
		set(1, c)
		if g := get(1); g.CC != "0" || g.Slot != 1 {
			t.Fatalf("%s: codice colore 0, slot 1: %+v", id, g)
		}
		// canale nuovo con i dati
		set(2, &Chan{Name: "DMR2", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, CC: "7", Slot: 2})
		if g := get(2); g == nil || g.CC != "7" || g.Slot != 2 {
			t.Fatalf("%s: canale DMR nuovo con i dati: %+v", id, g)
		}
		// errori: niente cambia
		before = append(before[:0], img...)
		for _, bad := range []*Chan{
			{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, CC: "16"},
			{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, CC: "x"},
			{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Slot: 3},
		} {
			for _, i := range []int{1, 9} {
				if err := m.Fam.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
				if !bytes.Equal(before, img) {
					t.Fatalf("%s: un errore ha cambiato la memoria (%+v): %s", id, bad, diffRanges(before, img))
				}
			}
		}
	}
	if n != 4 {
		t.Fatalf("%d schede provate invece di 4", n)
	}
}

// Bajeton DM-5000: codice colore, slot e contatto. L'elenco dei contatti è
// scritto a mano come lo salva il programma del costruttore (SaveData): voce
// 1 chiamata a tutti, poi un gruppo e una privata
func TestDm5kContatto4104(t *testing.T) {
	m := genByID["bj-dm5000"]
	if d := m.def(); !d.DmrCols || d.DmrCont != "" {
		t.Fatalf("colonne DMR %v, contatto %q", d.DmrCols, d.DmrCont)
	}
	img := append([]byte{}, genEmuFor(m, nil).image()...)
	ct := img[dm5kOff("contatti"):][:dm5kContacts*32]
	ff := func(n int) []byte { return bytes.Repeat([]byte{0xFF}, n) }
	voce := func(k int, typ byte, id [4]byte, name string) []byte {
		r := append([]byte{byte(k + 1), typ, id[0], id[1], id[2], id[3]}, ff(10)...)
		return append(append(r, name...), ff(16-len(name))...)
	}
	copy(ct, voce(0, 2, [4]byte{0xAA, 0xAA, 0xAA, 0xAA}, "All Call"))
	copy(ct[32:], voce(1, 1, [4]byte{0x91, 0, 0, 0}, "Mondo"))
	copy(ct[64:], voce(2, 0, [4]byte{0x01, 0x10, 0x22, 0x02}, "Amico")) // 2221001
	for k := 3; k < dm5kContacts; k++ {
		ct[k*32] = byte(k + 1) // come il programma: il numero della voce resta, il resto a FF
	}
	get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
	set := func(i int, c *Chan) {
		t.Helper()
		if err := m.Fam.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	rec := func(i int) []byte { return (dm5kFam{}).rec(img, i) }
	const f = 433000000
	set(0, &Chan{Name: "FM", Rx: f, Tx: f, Scan: true})
	if c := get(0); c.Dig || c.CC != "" || c.Slot != 0 || c.Contact != "" {
		t.Fatalf("canale analogico: %+v", c)
	}
	// canale DMR nuovo: i valori del programma (codice colore 0, slot 1, chiamata a tutti)
	set(1, &Chan{Name: "DMR", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true})
	if c := get(1); c.CC != "0" || c.Slot != 1 || c.Contact != "*" || rec(1)[24] != 0 || rec(1)[25] != 0 {
		t.Fatalf("canale DMR nuovo: %+v", c)
	}
	before := append([]byte{}, img...)
	set(1, get(1))
	if !bytes.Equal(before, img) {
		t.Fatalf("la riscrittura cambia la memoria: %s", diffRanges(before, img))
	}
	// contatti che la radio ha già: si usa la loro voce, l'elenco non cambia
	c := get(1)
	c.CC, c.Slot, c.Contact = "12", 2, "p2221001"
	set(1, c)
	if r := rec(1); r[4] != 12 || r[3] != 1 || r[24] != 2 || r[25] != 0 || get(1).Contact != "P2221001" {
		t.Fatalf("privata: % X", r[:26])
	}
	c.Contact = "91"
	set(1, c)
	if r := rec(1); r[24] != 1 || get(1).Contact != "91" {
		t.Fatalf("gruppo: % X", r[24:26])
	}
	if !bytes.Equal(ct, before[dm5kOff("contatti"):][:dm5kContacts*32]) {
		t.Fatal("l'elenco dei contatti è cambiato")
	}
	// il contatto vuoto resta quello che c'è (un valore «nessuno» la radio non lo ha)
	c = get(1)
	c.Contact, c.CC, c.Slot = "", "", 0
	before = append(before[:0], img...)
	set(1, c)
	if !bytes.Equal(before, img) || get(1).Contact != "91" {
		t.Fatal("i dati vuoti cambiano la memoria")
	}
	// il contatto che manca nasce in coda (quarta voce), scritto come lo salva il programma
	c.Contact = "2227"
	set(1, c)
	if want := voce(3, 1, [4]byte{0x27, 0x22, 0, 0}, "TG 2227"); !bytes.Equal(ct[96:128], want) || rec(1)[24] != 3 || get(1).Contact != "2227" {
		t.Fatalf("contatto aggiunto % X\ninvece di      % X", ct[96:128], want)
	}
	set(2, &Chan{Name: "DMR2", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true, CC: "7", Slot: 2, Contact: "P12345678"})
	set(3, &Chan{Name: "DMR3", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true, Contact: "2227"})
	if want := voce(4, 0, [4]byte{0x78, 0x56, 0x34, 0x12}, "ID 12345678"); !bytes.Equal(ct[128:160], want) || rec(2)[24] != 4 || rec(3)[24] != 3 || ct[160+1] != 0xFF {
		t.Fatalf("seconda aggiunta % X", ct[128:160])
	}
	// le prime tre voci e tutte quelle dopo la quinta sono rimaste com'erano
	if !bytes.Equal(ct[:96], before[dm5kOff("contatti"):][:96]) || !bytes.Equal(ct[160:], before[dm5kOff("contatti")+160:][:dm5kContacts*32-160]) {
		t.Fatal("l'aggiunta ha toccato altre voci")
	}
	// errori: niente cambia
	before = append(before[:0], img...)
	for _, bad := range []*Chan{
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, CC: "16"},
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Slot: 3},
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "P0"},
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "TG 5"},
	} {
		for _, i := range []int{1, 9} {
			if err := m.Fam.Set(m, img, i, bad); err == nil {
				t.Fatalf("accettato %+v", bad)
			}
			if !bytes.Equal(before, img) {
				t.Fatalf("un errore ha cambiato la memoria (%+v)", bad)
			}
		}
	}
	// elenco pieno
	full := append([]byte{}, img...)
	fc := full[dm5kOff("contatti"):]
	for k := 5; k < dm5kContacts; k++ {
		copy(fc[k*32:], voce(k, 1, [4]byte{byte(k%10) | byte(k/10%10)<<4, byte(k/100%10) | byte(k/1000)<<4, 0, 0x09}, "G"))
	}
	keep := append([]byte{}, full...)
	if err := m.Fam.Set(m, full, 1, &Chan{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "P999"}); err == nil || !strings.Contains(err.Error(), "non c'è posto") || !bytes.Equal(keep, full) {
		t.Fatalf("elenco pieno: %v", err)
	}
	// memoria senza contatti (tutta a FF): nasce prima la chiamata a tutti, poi il contatto
	empty := append([]byte{}, genEmuFor(m, nil).image()...)
	if err := m.Fam.Set(m, empty, 0, &Chan{Name: "E", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "222"}); err != nil {
		t.Fatal(err)
	}
	ec := empty[dm5kOff("contatti"):]
	if !bytes.Equal(ec[:32], voce(0, 2, [4]byte{0xAA, 0xAA, 0xAA, 0xAA}, "All Call")) || !bytes.Equal(ec[32:64], voce(1, 1, [4]byte{0x22, 0x02, 0, 0}, "TG 222")) ||
		(dm5kFam{}).rec(empty, 0)[24] != 1 || m.Fam.Get(m, empty, 0).Contact != "222" {
		t.Fatalf("memoria senza contatti: % X", ec[:64])
	}
	if err := m.Fam.Set(m, empty, 1, &Chan{Name: "E2", Rx: f, Tx: f, Dig: true, Scan: true}); err != nil || m.Fam.Get(m, empty, 1).Contact != "*" {
		t.Fatalf("canale nuovo dopo la prima aggiunta: %v", err)
	}
}

// Radtel RT-5D: codice colore, slot e contatto. La rubrica è scritta a mano come
// la salva il programma del costruttore (SetAddrBookList): tipo, 00, numero dal
// byte alto, nome di 10 caratteri con FF in coda, FF
func TestRT5DContatto4104(t *testing.T) {
	m := genByID["rtl-rt5d"]
	if d := m.def(); !d.DmrCols || d.DmrCont != "" {
		t.Fatalf("colonne DMR %v, contatto %q", d.DmrCols, d.DmrCont)
	}
	blank := func() []byte {
		b := append([]byte{}, genTryImg(m)...)
		if len(b) == 0 {
			b = append([]byte{}, genEmuFor(m, nil).image()...)
		}
		return b
	}
	img := blank()
	ct := img[rt5dOff("contatti"):][:rt5dContacts*16]
	for k := range ct {
		ct[k] = 0xFF
	}
	voce := func(typ byte, id [3]byte, name string) []byte {
		r := append([]byte{typ, 0, id[0], id[1], id[2]}, name...)
		return append(r, bytes.Repeat([]byte{0xFF}, 16-len(r))...)
	}
	copy(ct, voce(1, [3]byte{0, 0, 91}, "Mondo"))
	copy(ct[16:], voce(0, [3]byte{0x21, 0xE3, 0xC9}, "Amico")) // 2221001 = 21E3C9h
	copy(ct[32:], voce(2, [3]byte{0xFF, 0xFF, 0xFF}, "Tutti"))
	get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
	set := func(i int, c *Chan) {
		t.Helper()
		if err := m.Fam.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	rec := func(i int) []byte { return (rt5dFam{}).rec(img, i) }
	const f = 433000000
	// canale DMR nuovo: prima voce della rubrica, slot 1, codice colore 1
	set(1, &Chan{Name: "DMR", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true})
	if c := get(1); c.CC != "1" || c.Slot != 1 || c.Contact != "91" || rec(1)[44] != 0 || rec(1)[45] != 0 {
		t.Fatalf("canale DMR nuovo: %+v", c)
	}
	before := append([]byte{}, img...)
	set(1, get(1))
	if !bytes.Equal(before, img) {
		t.Fatalf("la riscrittura cambia la memoria: %s", diffRanges(before, img))
	}
	c := get(1)
	c.CC, c.Slot, c.Contact = "12", 2, "p2221001"
	set(1, c)
	if r := rec(1); r[22] != 12 || r[21] != 1 || r[44] != 1 || r[45] != 0 || get(1).Contact != "P2221001" {
		t.Fatalf("privata: % X", r[20:46])
	}
	c.Contact = "*"
	set(1, c)
	if rec(1)[44] != 2 || get(1).Contact != "*" {
		t.Fatal("chiamata a tutti")
	}
	if !bytes.Equal(ct, before[rt5dOff("contatti"):][:rt5dContacts*16]) {
		t.Fatal("la rubrica è cambiata")
	}
	// vuoto = resta
	c = get(1)
	c.Contact, c.CC, c.Slot = "", "", 0
	before = append(before[:0], img...)
	set(1, c)
	if !bytes.Equal(before, img) {
		t.Fatal("i dati vuoti cambiano la memoria")
	}
	// il contatto che manca nasce nella quarta voce; un nome troppo lungo diventa il numero
	c.Contact = "2227"
	set(1, c)
	if want := voce(1, [3]byte{0, 0x08, 0xB3}, "TG 2227"); !bytes.Equal(ct[48:64], want) || rec(1)[44] != 3 || get(1).Contact != "2227" {
		t.Fatalf("contatto aggiunto % X invece di % X", ct[48:64], want)
	}
	set(2, &Chan{Name: "DMR2", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true, CC: "7", Slot: 2, Contact: "P12345678"})
	set(3, &Chan{Name: "DMR3", Rx: f, Tx: f, Dig: true, Narrow: true, Scan: true, Contact: "2227"})
	if want := voce(0, [3]byte{0xBC, 0x61, 0x4E}, "12345678"); !bytes.Equal(ct[64:80], want) || rec(2)[44] != 4 || rec(3)[44] != 3 || ct[80] != 0xFF {
		t.Fatalf("seconda aggiunta % X", ct[64:80])
	}
	if !bytes.Equal(ct[:48], before[rt5dOff("contatti"):][:48]) || !bytes.Equal(ct[80:], before[rt5dOff("contatti")+80:][:rt5dContacts*16-80]) {
		t.Fatal("l'aggiunta ha toccato altre voci")
	}
	// errori: niente cambia
	before = append(before[:0], img...)
	for _, bad := range []*Chan{
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, CC: "16"},
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Slot: 3},
		{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "P0"},
	} {
		for _, i := range []int{1, 9} {
			if err := m.Fam.Set(m, img, i, bad); err == nil {
				t.Fatalf("accettato %+v", bad)
			}
			if !bytes.Equal(before, img) {
				t.Fatalf("un errore ha cambiato la memoria (%+v)", bad)
			}
		}
	}
	// rubrica con un buco (una voce dopo un posto vuoto): i contatti si leggono, non se ne aggiungono
	hole := append([]byte{}, img...)
	copy(hole[rt5dOff("contatti")+7*16:], voce(1, [3]byte{0, 0, 5}, "Dopo"))
	keep := append([]byte{}, hole...)
	err := m.Fam.Set(m, hole, 1, &Chan{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "P999"})
	if err == nil || !strings.Contains(err.Error(), "non aggiunge contatti") || !bytes.Equal(keep, hole) {
		t.Fatalf("rubrica con un buco: %v", err)
	}
	if err := m.Fam.Set(m, hole, 1, &Chan{Name: "X", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "5"}); err != nil || (rt5dFam{}).rec(hole, 1)[44] != 7 {
		t.Fatalf("contatto dopo il buco: %v", err)
	}
	// rubrica vuota: il primo contatto nasce nella prima voce
	empty := blank()
	ec := empty[rt5dOff("contatti"):][:rt5dContacts*16]
	for k := range ec {
		ec[k] = 0xFF
	}
	if err := m.Fam.Set(m, empty, 0, &Chan{Name: "E", Rx: f, Tx: f, Dig: true, Scan: true, Contact: "222"}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ec[:16], voce(1, [3]byte{0, 0, 222}, "TG 222")) || m.Fam.Get(m, empty, 0).Contact != "222" {
		t.Fatalf("rubrica vuota: % X", ec[:16])
	}
}

// Retevis RT68D, RT668D, P4, P64: colonna «Contatto». L'elenco è quello del file
// di fabbrica del costruttore (NewLoad.dat), scritto qui a mano: «Group 1»
// gruppo 1 e «Group 2» chiamata a tutti
func TestRT68DContatto4104(t *testing.T) {
	n := 0
	for _, m := range genModels {
		if _, ok := m.Fam.(rt68dFam); !ok {
			continue
		}
		n++
		id := m.ID
		img := append([]byte{}, genTryImg(m)...)
		ct := img[rt68dOff[4]:][:rt68dContacts*40]
		for k := range ct {
			ct[k] = 0xFF
		}
		g1 := []byte{0x47, 0, 0x72, 0, 0x6F, 0, 0x75, 0, 0x70, 0, 0x20, 0, 0x31, 0, 0, 0, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
			0x01, 0x00, 0x00, 0x00, 0x01, 0x01, 0x01, 0x00}
		g2 := append([]byte{}, g1...)
		g2[12] = 0x32
		copy(g2[32:], []byte{0xFF, 0xFF, 0xFF, 0x00, 0x02, 0x02, 0x02, 0x00})
		copy(ct, g1)
		copy(ct[40:], g2)
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		lo := m.Bands[len(m.Bands)-1].Lo + 1000000
		// canale DMR con il contatto indicato: chiamata a tutti = seconda voce, gruppo 1 = prima
		set(1, &Chan{Name: "DMR", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "*"})
		r := rt68dCh(img, 1)
		if r[48] != 2 || r[49] != 0 || get(1).Contact != "*" {
			t.Fatalf("%s: chiamata a tutti: % X", id, r[48:50])
		}
		before := append([]byte{}, img...)
		set(1, get(1))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria: %s", id, diffRanges(before, img))
		}
		c := get(1)
		c.Contact = "1"
		set(1, c)
		if r[48] != 1 || get(1).Contact != "1" || !bytes.Equal(ct, before[rt68dOff[4]:][:rt68dContacts*40]) {
			t.Fatalf("%s: gruppo 1: % X", id, r[48:50])
		}
		// contatto nuovo in coda: terza voce, come la scrive il programma
		c.Contact = "2227"
		set(1, c)
		w3 := bytes.Repeat([]byte{0xFF}, 40)
		copy(w3, []byte{'T', 0, 'G', 0, ' ', 0, '2', 0, '2', 0, '2', 0, '7', 0, 0, 0})
		copy(w3[32:], []byte{0x27, 0x22, 0x00, 0x00, 0x01, 0x03, 0x03, 0x00})
		if !bytes.Equal(ct[80:120], w3) || r[48] != 3 || get(1).Contact != "2227" {
			t.Fatalf("%s: contatto aggiunto\n% X\ninvece di\n% X", id, ct[80:120], w3)
		}
		set(2, &Chan{Name: "DMR2", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "P12345678"})
		w4 := bytes.Repeat([]byte{0xFF}, 40)
		copy(w4, []byte{'I', 0, 'D', 0, ' ', 0, '1', 0, '2', 0, '3', 0, '4', 0, '5', 0, '6', 0, '7', 0, '8', 0, 0, 0})
		copy(w4[32:], []byte{0x78, 0x56, 0x34, 0x12, 0x00, 0x04, 0x04, 0x00})
		if !bytes.Equal(ct[120:160], w4) || rt68dCh(img, 2)[48] != 4 || get(2).Contact != "P12345678" {
			t.Fatalf("%s: privata aggiunta % X", id, ct[120:160])
		}
		if !bytes.Equal(ct[:80], before[rt68dOff[4]:][:80]) || !bytes.Equal(ct[160:], before[rt68dOff[4]+160:][:rt68dContacts*40-160]) {
			t.Fatalf("%s: l'aggiunta ha toccato altre voci", id)
		}
		// un canale DMR nuovo senza contatto prende quello del primo canale digitale; il contatto si può togliere
		set(3, &Chan{Name: "DMR3", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true})
		if get(3).Contact == "" {
			t.Fatalf("%s: canale nuovo senza contatto", id)
		}
		c = get(1)
		c.Contact = ""
		set(1, c)
		if r[48] != 0 || r[49] != 0 || get(1).Contact != "" {
			t.Fatalf("%s: contatto non tolto", id)
		}
		// errori: niente cambia
		before = append(before[:0], img...)
		for _, bad := range []*Chan{
			{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "P0"},
			{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "16776416"},
		} {
			for _, i := range []int{1, 9} {
				if err := m.Fam.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
				if !bytes.Equal(before, img) {
					t.Fatalf("%s: un errore ha cambiato la memoria (%+v)", id, bad)
				}
			}
		}
		// elenco non in fila (una voce con il numero di elenco di un'altra posizione): si legge, non si aggiunge
		odd := append([]byte{}, img...)
		copy(odd[rt68dOff[4]+7*40:], g1)
		odd[rt68dOff[4]+7*40+32], odd[rt68dOff[4]+7*40+38] = 0x09, 9
		keep := append([]byte{}, odd...)
		err := m.Fam.Set(m, odd, 1, &Chan{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "P999"})
		if err == nil || !strings.Contains(err.Error(), "non aggiunge contatti") || !bytes.Equal(keep, odd) {
			t.Fatalf("%s: elenco non in fila: %v", id, err)
		}
		// quinta voce in uso nell'ordine del file = gruppo 9
		if err := m.Fam.Set(m, odd, 1, &Chan{Name: "X", Rx: lo, Tx: lo, Dig: true, Narrow: true, Scan: true, Contact: "9"}); err != nil || rt68dCh(odd, 1)[48] != 5 {
			t.Fatalf("%s: contatto fuori posto: %v", id, err)
		}
	}
	if n != 4 {
		t.Fatalf("%d schede invece di 4", n)
	}
}
