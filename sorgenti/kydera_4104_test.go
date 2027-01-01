// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.104: famiglia Kydera, contatto dei canali DMR e somme di controllo.
// I fatti vengono da due memorie di radio vere (catture allegate alla
// segnalazione 165 di qdmr). Le memorie non sono nel repository: la prova
// TestKdrMemoriaVera4104 le usa solo se KYDERA_MEM indica il file (vedi
// verifica/LEGGIMI_VERIFICA.txt).

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestKdrContatto4104(t *testing.T) {
	m := genByID["kyd-rt73"]
	f := m.Fam.(kdrFam)
	img := kdrImg(kdrFactory())
	mem := kdrMem(img)
	l, _ := kdrCheck(mem)
	get := func(i int) *Chan { return f.Get(m, img, i) }
	r := kdrRow(mem, l, 2)
	cont := func(k int) []byte { return mem[kdrContAt+16*k:][:16] }
	count := func() int { return int(binary.LittleEndian.Uint16(mem[kdrContCnt:])) }

	// spazio dei contatti: 1024 byte fino a 64 contatti, 3072 da 65 a 192
	for n, want := range map[int]int{0: 1024, 1: 1024, 64: 1024, 65: 3072, 192: 3072, 193: 5120} {
		if g := kdrContSpace(n); g != want {
			t.Errorf("spazio di %d contatti: %d, atteso %d", n, g, want)
		}
	}
	// somma: tutti i byte
	if kdrSum([]byte{1, 2, 0xFF, 0xFF}) != 0x201 {
		t.Fatal("somma")
	}

	// i tre contatti della radio simulata: gruppo 220, privata 2221001, a tutti
	for i, want := range []string{"220", "P2221001", "*"} {
		c := get(2)
		c.Contact = want
		if err := f.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		if int(r[30]) != i+1 || count() != 3 || get(2).Contact != want {
			t.Fatalf("contatto %s: byte %d, contatti %d, riletto %q", want, r[30], count(), get(2).Contact)
		}
	}
	// un contatto che manca nasce in coda: numero 4, tipo 4, nome, numero dal byte basso
	c := get(2)
	c.Contact = "2222"
	before := append([]byte{}, img...)
	if err := f.LockedImg(m, img, 2, get(2), c); err != nil || !bytes.Equal(before, img) {
		t.Fatalf("il controllo prima della scrittura cambia la memoria o rifiuta: %v", err)
	}
	if err := f.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	want := []byte{4, 0, 4, 'T', 'G', ' ', '2', '2', '2', '2', 0, 0, 0, 0xAE, 0x08, 0x00}
	if r[30] != 4 || count() != 4 || !bytes.Equal(cont(3), want) {
		t.Fatalf("contatto nuovo: byte %d, contatti %d, voce % X", r[30], count(), cont(3))
	}
	if l2, err := kdrCheck(mem); err != nil || l2.zoneAt != l.zoneAt || l2.contacts != 4 {
		t.Fatalf("struttura dopo l'aggiunta: %v", err)
	}
	// chiamata privata con il numero più lungo: il nome «ID 16777215» non ci sta, resta il numero
	c = get(2)
	c.Contact = "p16777215"
	if err := f.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	if r[30] != 5 || cont(4)[2] != 5 || string(cont(4)[3:11]) != "16777215" || get(2).Contact != "P16777215" {
		t.Fatalf("privata: % X", cont(4))
	}
	// la casella vuota lascia il contatto che c'è
	c = get(2)
	c.Contact = ""
	before = append(before[:0], img...)
	if err := f.Set(m, img, 2, c); err != nil || !bytes.Equal(before, img) {
		t.Fatalf("contatto vuoto: %v", err)
	}
	// errori: niente cambia
	for _, bad := range []string{"0", "abc", "P", "16777216"} {
		c = get(2)
		c.Contact = bad
		if err := f.Set(m, img, 2, c); err == nil || !bytes.Equal(before, img) {
			t.Fatalf("accettato %q (%v)", bad, err)
		}
	}
	// un errore dopo il controllo del contatto (nome troppo lungo) non crea il contatto
	c = get(2)
	c.Contact, c.Name = "777", "NOME TROPPO LUNGO"
	if err := f.Set(m, img, 2, c); err == nil || !bytes.Equal(before, img) {
		t.Fatalf("nome lungo: %v", err)
	}
	// 64 contatti: il sessantacinquesimo sposterebbe le zone, quindi non si aggiunge
	full := kdrImg(kdrSynth(64, [][]kdrEmuChan{{{"DMR", 433450000, 433450000, 0x61, 0, 0, 0, 0}}}))
	keep := append([]byte{}, full...)
	c = f.Get(m, full, 0)
	c.Contact = "9999"
	if err := f.Set(m, full, 0, c); err == nil || !strings.Contains(err.Error(), "non c'è posto") || !bytes.Equal(keep, full) {
		t.Fatalf("elenco pieno: %v", err)
	}
	c.Contact = "220" // uno che c'è si può sempre scegliere
	if err := f.Set(m, full, 0, c); err != nil {
		t.Fatal(err)
	}
	// elenco con i numeri non in fila: si legge, non si aggiunge
	odd := kdrImg(kdrFactory())
	om := kdrMem(odd)
	binary.LittleEndian.PutUint16(om[kdrContAt+16:], 7)
	keep = append(keep[:0], odd...)
	c = f.Get(m, odd, 2)
	if c.Contact != "*" {
		t.Fatalf("elenco non in fila: %+v", c)
	}
	c.Contact = "555"
	if err := f.Set(m, odd, 2, c); err == nil || !bytes.Equal(keep, odd) {
		t.Fatalf("elenco non in fila: %v", err)
	}
	// un canale analogico non ha contatto
	if a := get(0); a.Contact != "" {
		t.Fatalf("analogico: %+v", a)
	}
}

func TestKdrContattoCavo4104(t *testing.T) {
	m := genByID["kyd-rt73"]
	f := m.Fam.(kdrFam)
	ctx := context.Background()
	has := func(err error, s string) bool { return err != nil && strings.Contains(err.Error(), s) }
	e := newKdrEmu(nil)
	restore := kdrWithEmu(t, e)
	img, _, err := f.Download(ctx, m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	c := f.Get(m, img, 2)
	c.Contact = "2222"
	if err := f.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	before := append([]byte{}, e.mem...)
	if _, err := f.Upload(ctx, m, "COM7", img, noProg); err != nil {
		t.Fatal(err)
	}
	restore()
	// nella radio: un contatto in più, il canale che lo usa, nient'altro
	if bytes.Equal(before, e.mem) || !bytes.Equal(e.mem, kdrMem(img)) {
		t.Fatal("la memoria della radio non è quella del file")
	}
	diff := 0
	for k := range before {
		if before[k] != e.mem[k] {
			diff++
		}
	}
	if g := f.Get(m, e.image(), 2); g.Contact != "2222" || diff > 18 {
		t.Fatalf("riletto %+v, %d byte cambiati", g, diff)
	}
	// i contatti della radio cambiano dopo la lettura: niente viene scritto
	e2 := newKdrEmu(e.image())
	e2.mem[kdrContAt+13] ^= 1
	keep := append([]byte{}, e2.mem...)
	c = f.Get(m, img, 2)
	c.Contact = "3333"
	if err := f.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	restore = kdrWithEmu(t, e2)
	_, err = f.Upload(ctx, m, "COM7", img, noProg)
	restore()
	if !has(err, "contatti della radio sono cambiati") || !bytes.Equal(keep, e2.mem) {
		t.Fatalf("contatti cambiati: %v", err)
	}
	// somma di controllo sbagliata in lettura e in scrittura
	e3 := newKdrEmu(nil)
	e3.badSum = true
	restore = kdrWithEmu(t, e3)
	_, _, err = f.Download(ctx, m, "COM7", noProg)
	restore()
	if !has(err, "somma di controllo") {
		t.Fatalf("somma in lettura: %v", err)
	}
	e4 := newKdrEmu(nil)
	restore = kdrWithEmu(t, e4)
	img4, _, err := f.Download(ctx, m, "COM7", noProg)
	restore()
	if err != nil {
		t.Fatal(err)
	}
	c = f.Get(m, img4, 1)
	c.Name = "ALTRO"
	if err := f.Set(m, img4, 1, c); err != nil {
		t.Fatal(err)
	}
	e5 := newKdrEmu(e4.image())
	e5.sumW = true
	restore = kdrWithEmu(t, e5)
	_, err = f.Upload(ctx, m, "COM7", img4, noProg)
	restore()
	if !has(err, "somma di controllo") {
		t.Fatalf("somma in scrittura: %v", err)
	}
}

// memoria di una radio vera (RT73, firmware del settembre 2021): 2 zone, 419
// canali, 18 contatti. Si controllano struttura, somma e contatti dei canali
func TestKdrMemoriaVera4104(t *testing.T) {
	p := os.Getenv("KYDERA_MEM")
	if p == "" {
		t.Skip("KYDERA_MEM non impostata")
	}
	mem, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	m := genByID["kyd-rt73"]
	f := m.Fam.(kdrFam)
	img := kdrImg(mem)
	l, err := kdrCheck(kdrMem(img))
	if err != nil {
		t.Fatal(err)
	}
	if l.zones != 2 || l.chans != 419 || l.contacts != 18 || kdrSum(mem) != 0xB8CD5 {
		t.Fatalf("%+v, somma %X", *l, kdrSum(mem))
	}
	for name, want := range map[string][3]string{
		"SMP GROUP": {"3100", "6", "1"}, "SMP PRVT": {"P9990", "6", "1"}, "DPL DISC 1": {"4000", "6", "1"},
		"DPL TS2": {"91", "6", "2"}, "AD5MT TS2": {"91", "7", "2"}, "RED TS1": {"3100", "3", "1"},
	} {
		found := false
		for i := 0; i < l.chans; i++ {
			c := f.Get(m, img, i)
			if c.Name != name {
				continue
			}
			found = true
			if !c.Dig || c.Contact != want[0] || c.CC != want[1] || c.Slot != int(want[2][0]-'0') {
				t.Errorf("%s: %+v", name, c)
			}
		}
		if !found {
			t.Errorf("canale %s non trovato", name)
		}
	}
	// ogni canale riscritto com'è non cambia la memoria
	before := append([]byte{}, img...)
	for i := 0; i < l.chans; i++ {
		if err := f.Set(m, img, i, f.Get(m, img, i)); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	if !bytes.Equal(before, img) {
		t.Fatal("la riscrittura dei canali cambia la memoria")
	}
	// un contatto nuovo diventa il diciannovesimo
	c := f.Get(m, img, 399)
	c.Contact = "222"
	if err := f.Set(m, img, 399, c); err != nil {
		t.Fatal(err)
	}
	if l2, err := kdrCheck(kdrMem(img)); err != nil || l2.contacts != 19 || f.Get(m, img, 399).Contact != "222" || f.Get(m, img, 400).Contact != "P9990" {
		t.Fatalf("contatto nuovo sulla memoria vera: %v", err)
	}
}
