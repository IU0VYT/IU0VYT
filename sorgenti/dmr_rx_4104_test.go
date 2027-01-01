//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: gruppi di ricezione dei canali DMR (colonna «Gruppi RX») per le due
// famiglie TYT e per le Ailunce HD1 e HD2

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func TestDmrRxParse4104(t *testing.T) {
	for _, c := range []struct{ in, out string }{
		{"", ""}, {"  ", ""}, {"222", "222"}, {"2221, 222", "222,2221"}, {"222;222 91", "91,222"},
		{"16777215,1", "1,16777215"}, {"0222", "222"},
	} {
		nums, norm, err := dmrRxParse(c.in, 32)
		if err != nil || norm != c.out || dmrRxJoin(nums) != c.out {
			t.Fatalf("%q: %q %v %v", c.in, norm, nums, err)
		}
	}
	for _, bad := range []string{"0", "16777216", "P222", "*", "22a", "+5", "1.5", "-3"} {
		if _, _, err := dmrRxParse(bad, 32); err == nil {
			t.Fatalf("%q accettato", bad)
		}
	}
	if _, _, err := dmrRxParse("1,2,3", 2); err == nil {
		t.Fatal("tre gruppi accettati con il massimo a due")
	}
	if _, _, err := dmrRxParse("1,2,2,1", 2); err != nil {
		t.Fatalf("i doppioni non contano: %v", err)
	}
}

func TestTytRx4104(t *testing.T) {
	ids := []string{"bf-dm1701", "tyt-mduv380", "tyt-mduv390", "tyt-md2017", "tyt-md9600",
		"tyt-md380", "tyt-md390", "zt-d900", "zt-dp880", "rtl-rt27d"}
	for _, id := range ids {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		if d := m.def(); d.DmrRx != 32 {
			t.Fatalf("%s: scheda senza la colonna dei gruppi di ricezione (%d)", id, d.DmrRx)
		}
		img, ct, rec := tytDmrTestImg(m)
		mk := func(k int, kind byte, n uint32, name string) {
			r := ct.rec(img, k)
			r[0], r[1], r[2], r[3] = byte(n), byte(n>>8), byte(n>>16), kind|0xC0
			tytPutStr(r[4:], 16, name)
		}
		// contatti: 1 = gruppo 91, 2 = gruppo 92, 3 libera, 4 = privata 2221001, 5 = gruppo 222
		mk(0, 1, 91, "Mondo")
		mk(1, 1, 92, "Europa")
		mk(3, 2, 2221001, "Amico")
		mk(4, 1, 222, "Italia")
		// liste: 1 = «Tutti» (222, 91, la privata e un contatto che non c'è), 2 libera,
		// 3 = «Vuota» (nome senza membri)
		gl := func(k int, name string, refs ...uint16) {
			g := tytGLRec(img, k)
			tytPutStr(g, 16, name)
			for j, r := range refs {
				binary.LittleEndian.PutUint16(g[32+2*j:], r)
			}
		}
		gl(0, "Tutti", 5, 1, 4, 9)
		gl(2, "Vuota")
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		// canale DMR nuovo senza gruppi: nessuna lista
		set(0, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
		if c := get(0); c.RxGroups != "" || rec(img, 0)[12] != 0 {
			t.Fatalf("%s: canale nuovo: %q, byte 12 = %d", id, c.RxGroups, rec(img, 0)[12])
		}
		// gruppi di una lista che c'è (in un altro ordine): si usa quella, niente altro cambia
		before := append([]byte{}, img...)
		c := get(0)
		c.RxGroups = "222,91"
		set(0, c)
		if rec(img, 0)[12] != 1 || get(0).RxGroups != "91,222" {
			t.Fatalf("%s: lista 1 non usata: byte 12 = %d, %q", id, rec(img, 0)[12], get(0).RxGroups)
		}
		rec(before, 0)[12] = 1
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: usare una lista che c'è cambia altro", id)
		}
		// riscritto com'è: niente cambia
		set(0, get(0))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria", id)
		}
		// la lista «Vuota» e una lista che non c'è si vedono vuote, e il canale riscritto resta com'è
		for _, ref := range []byte{3, 2, 251 & 0xFF} {
			rec(img, 0)[12] = ref
			if get(0).RxGroups != "" {
				t.Fatalf("%s: lista %d mostrata come %q", id, ref, get(0).RxGroups)
			}
			set(0, get(0))
			if rec(img, 0)[12] != ref {
				t.Fatalf("%s: lista %d persa nella riscrittura", id, ref)
			}
		}
		// lista nuova: 92 c'è, 2222 e 31 no → contatti nelle voci libere 3 e 6, lista nella 2
		c = get(0)
		c.RxGroups = "2222, 92,31"
		set(0, c)
		r := rec(img, 0)
		g := tytGLRec(img, 1)
		if r[12] != 2 || tytStr(g, 16) != "RX 31,92,2222" {
			t.Fatalf("%s: lista nuova: byte 12 = %d, nome %q", id, r[12], tytStr(g, 16))
		}
		want := []uint16{3, 2, 6, 0}
		for j, w := range want {
			if v := binary.LittleEndian.Uint16(g[32+2*j:]); v != w {
				t.Fatalf("%s: membro %d della lista nuova = %d, atteso %d", id, j+1, v, w)
			}
		}
		if tytContText(ct.rec(img, 2)) != "31" || tytContText(ct.rec(img, 5)) != "2222" || tytStr(ct.rec(img, 2)[4:], 16) != "TG 31" {
			t.Fatalf("%s: contatti nuovi: %q %q", id, tytContText(ct.rec(img, 2)), tytContText(ct.rec(img, 5)))
		}
		if get(0).RxGroups != "31,92,2222" {
			t.Fatalf("%s: riletto %q", id, get(0).RxGroups)
		}
		// un secondo canale con gli stessi gruppi usa la stessa lista
		set(1, &Chan{Name: "DMR2", Rx: 430200000, Tx: 435200000, Narrow: true, Dig: true, RxGroups: "92,31,2222"})
		if rec(img, 1)[12] != 2 || tytGLUsed(tytGLRec(img, 3)) {
			t.Fatalf("%s: seconda lista creata senza motivo", id)
		}
		// contatto di trasmissione nuovo e lista nuova con lo stesso gruppo: una voce sola
		set(2, &Chan{Name: "DMR3", Rx: 430300000, Tx: 435300000, Narrow: true, Dig: true, Contact: "505", RxGroups: "505,91"})
		r = rec(img, 2)
		cref := binary.LittleEndian.Uint16(r[6:])
		g = tytGLRec(img, 3)
		if cref != 7 || r[12] != 4 || binary.LittleEndian.Uint16(g[32:]) != 1 || binary.LittleEndian.Uint16(g[34:]) != 7 || binary.LittleEndian.Uint16(g[36:]) != 0 {
			t.Fatalf("%s: contatto %d, lista %d, membri %d %d", id, cref, r[12], binary.LittleEndian.Uint16(g[32:]), binary.LittleEndian.Uint16(g[34:]))
		}
		if tytContUsed(ct.rec(img, 7)) {
			t.Fatalf("%s: il gruppo 505 è stato creato due volte", id)
		}
		// svuotare la colonna toglie la lista dal canale, e la lista resta nella radio
		c = get(2)
		c.RxGroups = ""
		set(2, c)
		if rec(img, 2)[12] != 0 || !tytGLUsed(tytGLRec(img, 3)) {
			t.Fatalf("%s: lista non tolta dal canale, o cancellata dalla radio", id)
		}
		// canale analogico: i gruppi non contano
		set(3, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000, RxGroups: "222"})
		if get(3).RxGroups != "" {
			t.Fatalf("%s: gruppi su un canale analogico", id)
		}
		// rifiuti: la memoria non cambia
		before = append([]byte{}, img...)
		for _, bad := range []string{"0", "P222", "1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33"} {
			c = get(0)
			c.RxGroups = bad
			if err := m.Fam.Set(m, img, 0, c); err == nil || !strings.Contains(err.Error(), "gruppi di ricezione non validi") {
				t.Fatalf("%s: %q: %v", id, bad, err)
			}
		}
		// senza liste libere e senza contatti liberi
		full := append([]byte{}, img...)
		for k := 0; k < tytGLCount; k++ {
			if !tytGLUsed(tytGLRec(full, k)) {
				tytPutStr(tytGLRec(full, k), 16, "X")
			}
		}
		c = get(0)
		c.RxGroups = "7777"
		if err := m.Fam.Set(m, full, 0, c); err == nil || !strings.Contains(err.Error(), "non c'è posto per aggiungerla") {
			t.Fatalf("%s: liste piene: %v", id, err)
		}
		full = append([]byte{}, img...)
		for k := 0; k < ct.n; k++ {
			if !tytContUsed(ct.rec(full, k)) {
				r := ct.rec(full, k)
				r[0], r[3] = 1, 2|0xC0
				tytPutStr(r[4:], 16, "P")
			}
		}
		keep := append([]byte{}, full...)
		if err := m.Fam.Set(m, full, 0, c); err == nil || !strings.Contains(err.Error(), "il gruppo 7777 non è fra i contatti") {
			t.Fatalf("%s: contatti pieni: %v", id, err)
		}
		if !bytes.Equal(before, img) || !bytes.Equal(keep, full) {
			t.Fatalf("%s: un rifiuto ha cambiato la memoria", id)
		}
	}
}

func TestHd1Rx4104(t *testing.T) {
	for _, id := range []string{"rt-hd1", "rt-hd2"} {
		m := genByID[id]
		o := hd1o(m)
		e := newHd1Emu()
		if id == "rt-hd2" {
			e = newHd2Emu()
		}
		img := e.image()
		if d := m.def(); d.DmrRx != 32 {
			t.Fatalf("%s: scheda senza la colonna dei gruppi di ricezione", id)
		}
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		// contatti della radio simulata: quali sono gruppi
		groups := map[uint32]int{}
		firstFree := -1
		for k := 0; k < hd1NCont; k++ {
			c := o.contact(img, k)
			if !hd1Used(c) {
				if firstFree < 0 {
					firstFree = k
				}
				continue
			}
			if c[4] == 4 {
				groups[binary.LittleEndian.Uint32(c)] = k
			}
		}
		k91, ok1 := groups[91]
		k92, ok2 := groups[92]
		if !ok1 || !ok2 || firstFree < 0 {
			t.Fatalf("%s: la radio simulata non ha i gruppi 91 e 92: %v", id, groups)
		}
		// canale 3 (DMR): elenco con il gruppo 92, una voce che non è un gruppo e un riferimento che non c'è
		r := o.row(img, 2)
		priv := -1
		for k := 0; k < hd1NCont; k++ {
			if c := o.contact(img, k); hd1Used(c) && c[4] == 5 {
				priv = k
				break
			}
		}
		binary.LittleEndian.PutUint32(r[0:], 100000+uint32(k92))
		if priv >= 0 {
			binary.LittleEndian.PutUint32(r[4:], 100000+uint32(priv))
		}
		binary.LittleEndian.PutUint32(r[8:], 100000+999)
		if c := get(2); c.RxGroups != "92" {
			t.Fatalf("%s canale 3: %q", id, c.RxGroups)
		}
		if c := get(0); c.RxGroups != "" {
			t.Fatalf("%s: gruppi su un canale analogico: %q", id, c.RxGroups)
		}
		// riscritto com'è: niente cambia (anche le voci che non si mostrano)
		before := append([]byte{}, img...)
		if err := m.Fam.Set(m, img, 2, get(2)); err != nil || !bytes.Equal(before, img) {
			t.Fatalf("%s: riscrittura: %v", id, err)
		}
		// gruppi che ci sono e uno nuovo: 91, 92, 3344 → riferimenti in ordine di numero, il resto FF
		c := get(2)
		c.RxGroups = "3344, 92, 91"
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		want := []uint32{100000 + uint32(k91), 100000 + uint32(k92), 100000 + uint32(firstFree)}
		for k := 0; k < 32; k++ {
			w := uint32(0xFFFFFFFF)
			if k < len(want) {
				w = want[k]
			}
			if v := binary.LittleEndian.Uint32(r[4*k:]); v != w {
				t.Fatalf("%s: riferimento %d = %d, atteso %d", id, k+1, v, w)
			}
		}
		nc := o.contact(img, firstFree)
		if binary.LittleEndian.Uint32(nc) != 3344 || nc[4] != 4 || string(nc[5:12]) != "TG 3344" {
			t.Fatalf("%s: contatto nuovo: % X", id, nc[:16])
		}
		p := o.bulkAt(hd1ContBits/hd1Page) + hd1ContBits%hd1Page
		if img[p+firstFree/8]&(1<<(firstFree%8)) != 0 {
			t.Fatalf("%s: bit del contatto nuovo non azzerato", id)
		}
		if binary.LittleEndian.Uint32(r[0x80:]) != 0xFFFFFFFF {
			t.Fatalf("%s: i quattro byte dopo l'elenco sono cambiati", id)
		}
		if get(2).RxGroups != "91,92,3344" {
			t.Fatalf("%s: riletto %q", id, get(2).RxGroups)
		}
		// contatto di trasmissione nuovo che è anche uno dei gruppi: una voce sola
		c = get(2)
		c.Contact, c.RxGroups = "7788", "7788"
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		tx := binary.LittleEndian.Uint32(r[0x9C:])
		if rx := binary.LittleEndian.Uint32(r[0:]); tx < 100001 || rx != tx-1 || binary.LittleEndian.Uint32(r[4:]) != 0xFFFFFFFF {
			t.Fatalf("%s: contatto %d, primo gruppo %d", id, tx, rx)
		}
		n7788 := 0
		for k := 0; k < hd1NCont; k++ {
			if c := o.contact(img, k); hd1Used(c) && c[4] == 4 && binary.LittleEndian.Uint32(c) == 7788 {
				n7788++
			}
		}
		if n7788 != 1 {
			t.Fatalf("%s: il gruppo 7788 è nei contatti %d volte", id, n7788)
		}
		// svuotare la colonna svuota l'elenco
		c = get(2)
		c.RxGroups = ""
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		for k := 0; k < 32; k++ {
			if binary.LittleEndian.Uint32(r[4*k:]) != 0xFFFFFFFF {
				t.Fatalf("%s: elenco non svuotato", id)
			}
		}
		// canale DMR nuovo con i gruppi
		free := -1
		for i := 0; i < m.Slots; i++ {
			if get(i) == nil {
				free = i
				break
			}
		}
		if err := m.Fam.Set(m, img, free, &Chan{Name: "NUOVO", Rx: 430500000, Tx: 430500000, Narrow: true, Dig: true, RxGroups: "91"}); err != nil {
			t.Fatal(err)
		}
		if c := get(free); c.RxGroups != "91" || c.CC != "1" {
			t.Fatalf("%s: canale nuovo: %+v", id, c)
		}
		// rifiuto: la memoria non cambia
		before = append([]byte{}, img...)
		c = get(2)
		c.RxGroups = "P91"
		if err := m.Fam.Set(m, img, 2, c); err == nil || !bytes.Equal(before, img) {
			t.Fatalf("%s: rifiuto: %v", id, err)
		}
	}
}

// la copia fra radio: i gruppi passano solo dove la scheda li gestisce
func TestGenAdaptRx4104(t *testing.T) {
	src := &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true, CC: "1", Slot: 1, RxGroups: "2221, 222"}
	var rep Report
	if n := genAdapt(src, genByID["tyt-mduv380"], "x", &rep); n == nil || n.RxGroups != "222,2221" {
		t.Fatalf("verso una TYT: %+v", n)
	}
	if n := genAdapt(src, genByID["rt-hd1"], "x", &rep); n == nil || n.RxGroups != "222,2221" {
		t.Fatalf("verso la HD1: %+v", n)
	}
	for _, id := range []string{"at-d878uv", "bf-dm32uv", "bf-uv5r"} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		if m.def().DmrRx != 0 {
			t.Fatalf("%s ha la colonna dei gruppi di ricezione", id)
		}
		if n := genAdapt(src, m, "x", &rep); n != nil && n.RxGroups != "" {
			t.Fatalf("verso %s: %q", id, n.RxGroups)
		}
	}
	an := *src
	an.Dig = false
	if n := genAdapt(&an, genByID["tyt-mduv380"], "x", &rep); n == nil || n.RxGroups != "" {
		t.Fatalf("canale analogico: %+v", n)
	}
}

// i gruppi passano dalla scrittura generale (genWrite) e tornano uguali; dove la
// scheda non li gestisce non contano
func TestDmrRxScrittura4104(t *testing.T) {
	for _, id := range []string{"bf-dm1701", "tyt-md380"} {
		m := genByID[id]
		img, ct, _ := tytDmrTestImg(m)
		chs := make([]*Chan, m.Slots)
		chs[0] = &Chan{Name: "FM", Rx: 145500000, Tx: 145500000, RxGroups: "7"} // analogico: si ignorano
		chs[1] = &Chan{Name: "DMR 1", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true, CC: "4", Slot: 2, Contact: "2222", RxGroups: "2222, 91"}
		chs[2] = &Chan{Name: "DMR 2", Rx: 430200000, Tx: 435200000, Narrow: true, Dig: true, CC: "4", Slot: 1, RxGroups: "91;2222"}
		var rep Report
		out, err := genWrite(m, img, chs, &rep)
		if err != nil {
			t.Fatal(id, err)
		}
		back := make([]*Chan, m.Slots)
		for i := range back {
			back[i] = genGet(m, out, i)
		}
		if back[0].hasDmr() || back[1].RxGroups != "91,2222" || back[2].RxGroups != "91,2222" || back[1].Contact != "2222" {
			t.Fatalf("%s: %+v %+v %+v", id, back[0], back[1], back[2])
		}
		used, lists := 0, 0
		for q := 0; q < ct.n; q++ {
			if tytContUsed(ct.rec(out, q)) {
				used++
			}
		}
		for q := 0; q < tytGLCount; q++ {
			if tytGLUsed(tytGLRec(out, q)) {
				lists++
			}
		}
		if used != 2 || lists != 1 {
			t.Fatalf("%s: %d contatti e %d liste invece di 2 e 1", id, used, lists)
		}
		// scritta due volte, anche con i gruppi in un altro ordine: la memoria non cambia più
		back[1].RxGroups = "2222,91"
		out2, err := genWrite(m, out, back, &rep)
		if err != nil || !bytes.Equal(out, out2) {
			t.Fatalf("%s: seconda scrittura diversa (%v)", id, err)
		}
	}
	// una radio DMR senza la colonna: il dato del file non conta e non ferma la scrittura
	m := genByID["at-d878uv"]
	if m == nil {
		t.Fatal("at-d878uv non registrato")
	}
	if !modelDmr(m) || modelDmrRx(m) != 0 {
		t.Fatal("la famiglia AnyTone non è più «senza gruppi di ricezione»: aggiorna la prova")
	}
}

// RD-5R e DM-1801: liste a 1D620h (un byte per lista: contatti più uno; poi le liste)
func TestRdtyRx4104(t *testing.T) {
	for _, id := range []string{"bf-rd5r", "bf-dm1801"} {
		m := genByID[id]
		o := rdtyo(m)
		wantMax, slots, nGL := 15, 16, 64
		if id == "bf-dm1801" {
			wantMax, slots, nGL = 32, 32, 76
		}
		if d := m.def(); d.DmrRx != wantMax || o.glSlots != slots || o.nGL != nGL {
			t.Fatalf("%s: gruppi per canale %d, posti %d, liste %d", id, d.DmrRx, o.glSlots, o.nGL)
		}
		size := 16 + 2*slots
		img := make([]byte, rdtyMemSize)
		copy(img, o.hdr)
		crec := func(k int) []byte { return img[o.contOff+k*rdtyContSize:][:rdtyContSize] }
		mk := func(k int, typ byte, n uint32, name string) {
			r := crec(k)
			for q := 0; q < 16; q++ {
				r[q] = 0xFF
			}
			copy(r, name)
			dmrPutBCD8(r[16:], n)
			r[20] = typ
		}
		// contatti: 1 = gruppo 91, 2 = gruppo 92, 3 libera, 4 = privata 2221001, 5 = gruppo 222
		mk(0, 0, 91, "Mondo")
		mk(1, 0, 92, "Europa")
		mk(3, 1, 2221001, "Amico")
		mk(4, 0, 222, "Italia")
		grec := func(k int) []byte { return img[rdtyGLOff+128+k*size:][:size] }
		// lista 1 = 222, 91 e la privata; lista 3 usata ma senza contatti
		g := grec(0)
		copy(g, "Tutti\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")
		binary.LittleEndian.PutUint16(g[16:], 5)
		binary.LittleEndian.PutUint16(g[18:], 1)
		binary.LittleEndian.PutUint16(g[20:], 4)
		img[rdtyGLOff] = 4
		img[rdtyGLOff+2] = 1
		rec := func(i int) []byte { return img[rdtyRecOff(i):][:rdtyChSize] }
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		set(0, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
		if c := get(0); c.RxGroups != "" || rec(0)[43] != 0 {
			t.Fatalf("%s: canale nuovo: %q, byte 43 = %d", id, c.RxGroups, rec(0)[43])
		}
		// una lista che c'è
		before := append([]byte{}, img...)
		c := get(0)
		c.RxGroups = "222, 91"
		set(0, c)
		before[rdtyRecOff(0)+43] = 1
		if !bytes.Equal(before, img) || get(0).RxGroups != "91,222" {
			t.Fatalf("%s: lista 1 non usata o altro cambiato (%q)", id, get(0).RxGroups)
		}
		set(0, get(0))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria", id)
		}
		// lista nuova nella seconda (libera), con un contatto nuovo nella voce 3
		c.RxGroups = "92,4455"
		set(0, c)
		g = grec(1)
		if rec(0)[43] != 2 || img[rdtyGLOff+1] != 3 || string(g[:10]) != "RX 92,4455" || g[10] != 0xFF || g[15] != 0xFF {
			t.Fatalf("%s: lista nuova: byte 43 = %d, conteggio %d, nome % X", id, rec(0)[43], img[rdtyGLOff+1], g[:16])
		}
		if binary.LittleEndian.Uint16(g[16:]) != 2 || binary.LittleEndian.Uint16(g[18:]) != 3 || binary.LittleEndian.Uint16(g[20:]) != 0 {
			t.Fatalf("%s: contatti della lista nuova: % X", id, g[16:24])
		}
		if n, ok := dmrBCD8(crec(2)[16:20]); !ok || n != 4455 || crec(2)[20] != 0 || string(crec(2)[:7]) != "TG 4455" {
			t.Fatalf("%s: contatto nuovo: % X", id, crec(2))
		}
		if get(0).RxGroups != "92,4455" {
			t.Fatalf("%s: riletto %q", id, get(0).RxGroups)
		}
		// contatto di trasmissione nuovo e lista nuova con lo stesso gruppo: una voce sola (la 6)
		set(1, &Chan{Name: "DMR2", Rx: 430200000, Tx: 435200000, Narrow: true, Dig: true, Contact: "505", RxGroups: "505"})
		r := rec(1)
		g = grec(3)
		if binary.LittleEndian.Uint16(r[46:]) != 6 || r[43] != 4 || binary.LittleEndian.Uint16(g[16:]) != 6 || img[rdtyGLOff+3] != 2 {
			t.Fatalf("%s: contatto %d, lista %d, primo contatto della lista %d", id, binary.LittleEndian.Uint16(r[46:]), r[43], binary.LittleEndian.Uint16(g[16:]))
		}
		if crec(6)[0] != 0 {
			t.Fatalf("%s: il gruppo 505 è stato creato due volte", id)
		}
		// troppi gruppi per questa scheda; analogico; rifiuti senza cambiamenti
		before = append([]byte{}, img...)
		var many []uint32
		for n := uint32(1); n <= uint32(wantMax)+1; n++ {
			many = append(many, 7000+n)
		}
		c = get(0)
		c.RxGroups = dmrRxJoin(many)
		if err := m.Fam.Set(m, img, 0, c); err == nil || !strings.Contains(err.Error(), "gruppi di ricezione non validi") {
			t.Fatalf("%s: %d gruppi accettati: %v", id, len(many), err)
		}
		// senza liste libere
		full := append([]byte{}, img...)
		for k := 0; k < nGL; k++ {
			if full[rdtyGLOff+k] == 0 {
				full[rdtyGLOff+k] = 1
			}
		}
		c.RxGroups = "7777"
		if err := m.Fam.Set(m, full, 0, c); err == nil || !strings.Contains(err.Error(), "non c'è posto per aggiungerla") {
			t.Fatalf("%s: liste piene: %v", id, err)
		}
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: un rifiuto ha cambiato la memoria", id)
		}
		// il massimo esatto si scrive, e il conteggio è il numero dei contatti più uno
		c.RxGroups = dmrRxJoin(many[:wantMax])
		set(0, c)
		if k := int(rec(0)[43]) - 1; img[rdtyGLOff+k] != byte(wantMax+1) || get(0).RxGroups != dmrRxJoin(many[:wantMax]) {
			t.Fatalf("%s: lista piena: conteggio %d", id, img[rdtyGLOff+k])
		}
		set(2, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000, RxGroups: "222"})
		if get(2).RxGroups != "" {
			t.Fatalf("%s: gruppi su un canale analogico", id)
		}
	}
	// le OpenGD77 usano la stessa rubrica ma non hanno (ancora) la colonna
	for _, id := range []string{"ogd77", "ogd77-uv380"} {
		if genByID[id] == nil || genByID[id].def().DmrRx != 0 {
			t.Fatalf("%s: colonna dei gruppi di ricezione non prevista", id)
		}
	}
}
