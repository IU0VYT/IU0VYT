// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.103: famiglia Kydera (Retevis RT73 e RB22). Vettori scritti a mano dalla scheda
// dei fatti e dialogo completo con la radio simulata.

import (
	"bytes"
	"context"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

func kdrWithEmu(t *testing.T, e *kdrEmu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		if baud != 115200 {
			t.Errorf("velocità %d", baud)
		}
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

func TestKdrTabelle4103(t *testing.T) {
	if len(kdrCTCSS) != 51 || len(kdrDCS) != 108 {
		t.Fatalf("toni %d (attesi 51), codici %d (attesi 108)", len(kdrCTCSS), len(kdrDCS))
	}
	if !sort.IntsAreSorted(kdrCTCSS) || !sort.IntsAreSorted(kdrDCS) {
		t.Fatal("elenchi non in ordine")
	}
	// posizioni controllate a mano sull'elenco della scheda
	for idx, v := range map[int]int{0: 625, 1: 670, 9: 885, 13: 1000, 26: 1567, 27: 1598, 50: 2541} {
		if kdrCTCSS[idx] != v {
			t.Errorf("tono %d = %d, atteso %d", idx, kdrCTCSS[idx], v)
		}
	}
	for idx, v := range map[int]int{0: 17, 1: 23, 9: 50, 17: 74, 18: 114, 95: 645, 107: 754} {
		if kdrDCS[idx] != v {
			t.Errorf("codice %d = %d, atteso %d", idx, kdrDCS[idx], v)
		}
	}
	// tutti i codici comuni ci sono
	for _, c := range dtcsCodes {
		if k := sort.SearchInts(kdrDCS, c); k == len(kdrDCS) || kdrDCS[k] != c {
			t.Errorf("manca il codice %03d", c)
		}
	}
}

func TestKdrMappa4103(t *testing.T) {
	// inizio delle zone, calcolato a mano: 111616 + spazio dei contatti
	for _, v := range []struct{ contacts, zoneAt int }{
		{0, 112640},    // 0 → 0 blocchi da 1024 (pari) → 1024
		{1, 112640},    // 16 byte → 1024 (1, dispari)
		{64, 112640},   // 1024 esatti
		{65, 114688},   // 2048 (2, pari) → 3072
		{192, 114688},  // 3072 esatti
		{193, 116736},  // 4096 (pari) → 5120
		{1000, 129024}, // 16000 → 16384 (16, pari) → 17408
	} {
		mem := kdrSynth(v.contacts, [][]kdrEmuChan{{{"A", 145000000, 145000000, 0, 0, 0, 0, 0}}})
		l, err := kdrCheck(mem)
		if err != nil {
			t.Fatalf("%d contatti: %v", v.contacts, err)
		}
		if l.zoneAt != v.zoneAt || l.chanAt != v.zoneAt+32 || l.zones != 1 || l.chans != 1 || l.contacts != v.contacts || l.zoneAt%2048 != 0 {
			t.Fatalf("%d contatti: %+v, zone attese a %d", v.contacts, l, v.zoneAt)
		}
	}
	mem := kdrFactory()
	l, err := kdrCheck(mem)
	if err != nil || l.zones != 2 || l.chans != 5 || l.contacts != 3 {
		t.Fatalf("%+v %v", l, err)
	}
	// struttura che non torna: ogni caso deve essere rifiutato
	for name, f := range map[string]func(b []byte){
		"zona spostata":         func(b []byte) { b[l.zoneAt+32+13]++ },
		"somma dei canali":      func(b []byte) { b[l.zoneAt+15]-- },
		"canali dichiarati":     func(b []byte) { b[kdrChanCnt]++ },
		"frequenza impossibile": func(b []byte) { copy(b[l.chanAt+32*2+12:], []byte{0xFF, 0xFF, 0xFF, 0xFF}) },
		"troppi canali":         func(b []byte) { b[kdrChanCnt+1] = 0xFF },
		"zone fuori memoria":    func(b []byte) { b[kdrZoneCnt+1] = 0x40 },
	} {
		bad := append([]byte{}, mem...)
		f(bad)
		if _, err := kdrCheck(bad); err == nil {
			t.Errorf("%s: accettata", name)
		}
	}
}

func kdrImg(mem []byte) []byte {
	e := &kdrEmu{mem: mem}
	return e.image()
}

func TestKdrVettori4103(t *testing.T) {
	m := genByID["kyd-rt73"]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	f := m.Fam.(kdrFam)
	img := kdrImg(kdrFactory())
	mem := kdrMem(img)
	l, _ := kdrCheck(mem)
	if l.zoneAt != 112640 || l.chanAt != 112704 {
		t.Fatalf("%+v", l)
	}
	// canale 1 come sta nella memoria: scritto a mano dalla scheda
	// numero 1; «PONTE VHF»; 145,600 MHz = 08ADAE00h; 145,000 MHz = 08A48640h
	want := "0100" + hex.EncodeToString([]byte("PONTE VHF\x00")) + "00aead08" + "4086a408" + "20410001" + "02000509" + "09100350"
	if got := hex.EncodeToString(kdrRow(mem, l, 0)); got != want {
		t.Fatalf("riga del canale 1\n%s\nattesa\n%s", got, want)
	}
	type cv struct {
		name          string
		rx, tx        int64
		rt, tt        string
		pw            int
		nar, off, dig bool
	}
	for i, v := range []cv{
		{"PONTE VHF", 145600000, 145000000, "88.5", "88.5", 0, true, false, false},
		{"DIRETTA", 145500000, 145500000, "", "", 2, false, false, false},
		{"DMR UHF", 430100000, 435100000, "", "", 0, true, false, true},
		{"ASCOLTO", 433500000, 433500000, "D023N", "D754I", 2, true, true, false},
		{"MISTO", 433000000, 433000000, "", "", 0, true, false, true},
	} {
		c := f.Get(m, img, i)
		if c == nil || c.Name != v.name || c.Rx != v.rx || c.Tx != v.tx || c.RxTone != v.rt || c.TxTone != v.tt || c.Power != v.pw || c.Narrow != v.nar || c.TxOff != v.off || c.Dig != v.dig {
			t.Fatalf("canale %d: %+v, atteso %+v", i+1, c, v)
		}
	}
	if f.Get(m, img, 5) != nil || f.Get(m, img, kdrSlots-1) != nil || f.Get(m, img, -1) != nil {
		t.Fatal("canale oltre quelli dichiarati")
	}
	// modifica del canale 2: nome, frequenze, potenza alta, banda stretta, toni
	before := append([]byte{}, mem...)
	if err := f.Set(m, img, 1, &Chan{Name: "R0 ROMA", Rx: 145600000, Tx: 145000000, RxTone: "D754I", TxTone: "67.0", Power: 0, Narrow: true}); err != nil {
		t.Fatal(err)
	}
	// byte 20: 10h (larga, bassa) → 20h (alta, stretta); byte 26: trasmissione CTCSS (1 → 04h) + ricezione DCS invertito (3) = 07h;
	// byte 27 = 107 (6Bh), byte 28 = 1
	want = "0200" + hex.EncodeToString([]byte("R0 ROMA\x00\x00\x00")) + "00aead08" + "4086a408" + "20410001" + "0200076b" + "01100350"
	if got := hex.EncodeToString(kdrRow(mem, l, 1)); got != want {
		t.Fatalf("riga del canale 2\n%s\nattesa\n%s", got, want)
	}
	for o := range mem {
		if (o < l.chanAt+32 || o >= l.chanAt+64) && mem[o] != before[o] {
			t.Fatalf("byte %d cambiato fuori dal canale 2", o)
		}
	}
	// sola ricezione messa e tolta: cambia solo il bit 10h del byte 25
	c := f.Get(m, img, 1)
	c.TxOff = true
	if err := f.Set(m, img, 1, c); err != nil || kdrRow(mem, l, 1)[25] != 0x10 || hex.EncodeToString(kdrRow(mem, l, 1)[16:20]) != "4086a408" {
		t.Fatalf("sola ricezione: %v % X", err, kdrRow(mem, l, 1))
	}
	c = f.Get(m, img, 1)
	if !c.TxOff || c.Tx != c.Rx {
		t.Fatalf("%+v", c)
	}
	c.TxOff, c.Tx = false, 145000000
	if err := f.Set(m, img, 1, c); err != nil || hex.EncodeToString(kdrRow(mem, l, 1)) != want {
		t.Fatalf("ritorno: %v", err)
	}
	// un canale riscritto uguale non cambia nemmeno un byte (anche con tono sconosciuto nella radio)
	kdrRow(mem, l, 0)[27] = 200
	snap := append([]byte{}, mem...)
	for i := 0; i < 5; i++ {
		if err := f.Set(m, img, i, f.Get(m, img, i)); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	if !bytes.Equal(snap, mem) {
		t.Fatal("riscrittura identica: memoria cambiata")
	}
	// un canale che la radio ha già fuori dalle gamme dichiarate (220 MHz) si può rinominare, ma non spostare su un'altra frequenza fuori gamma
	odd := kdrImg(kdrSynth(0, [][]kdrEmuChan{{{"FUORI", 220000000, 220000000, 0, 0, 0, 0, 0}}}))
	oc := f.Get(m, odd, 0)
	oc.Name = "FUORI 2"
	if err := f.Set(m, odd, 0, oc); err != nil || f.Get(m, odd, 0).Name != "FUORI 2" || f.Get(m, odd, 0).Rx != 220000000 {
		t.Fatalf("canale fuori gamma rinominato: %v", err)
	}
	oc.Rx, oc.Tx = 221000000, 221000000
	if err := f.Set(m, odd, 0, oc); err == nil {
		t.Fatal("frequenza nuova fuori gamma accettata")
	}
	// rifiuti
	ok := *f.Get(m, img, 2)
	for name, v := range map[string]struct {
		i int
		c *Chan
	}{
		"creazione":        {5, &Chan{Rx: 145000000, Tx: 145000000}},
		"cancellazione":    {0, nil},
		"cambio di tipo":   {2, &Chan{Name: "X", Rx: 430100000, Tx: 430100000}},
		"tono su digitale": {2, func() *Chan { c := ok; c.RxTone = "88.5"; return &c }()},
		"fuori gamma":      {1, &Chan{Rx: 200000000, Tx: 200000000}},
		"nome lungo":       {1, &Chan{Name: "ABCDEFGHIJK", Rx: 145500000, Tx: 145500000}},
		"nome accentato":   {1, &Chan{Name: "CITTÀ", Rx: 145500000, Tx: 145500000}},
		"tono non ammesso": {1, &Chan{Rx: 145500000, Tx: 145500000, RxTone: "150.0"}},
		"fuori memoria":    {kdrSlots, &Chan{Rx: 145500000, Tx: 145500000}},
	} {
		snap := append([]byte{}, mem...)
		if err := f.Set(m, img, v.i, v.c); err == nil {
			t.Errorf("%s: accettato", name)
		}
		if !bytes.Equal(snap, mem) {
			t.Errorf("%s: memoria cambiata dopo il rifiuto", name)
		}
	}
	if f.LockedImg(m, img, 5, nil, &Chan{}) == nil || f.LockedImg(m, img, 0, &ok, nil) == nil || f.LockedImg(m, img, 2, &ok, &Chan{}) == nil || f.LockedImg(m, img, 2, &ok, &ok) != nil {
		t.Error("LockedImg")
	}
	// LockedImg dice le stesse cose di Set e non tocca la memoria
	snapL := append([]byte{}, mem...)
	c1 := f.Get(m, img, 1)
	for name, w := range map[string]*Chan{
		"fuori gamma": {Rx: 200000000, Tx: 200000000}, "tono non ammesso": {Rx: c1.Rx, Tx: c1.Tx, RxTone: "150.0"}, "nome lungo": {Name: "ABCDEFGHIJK", Rx: c1.Rx, Tx: c1.Tx},
	} {
		if f.LockedImg(m, img, 1, c1, w) == nil {
			t.Errorf("LockedImg, %s: accettato", name)
		}
	}
	if f.LockedImg(m, img, 1, c1, &Chan{Name: "OK", Rx: 145500000, Tx: 145500000, RxTone: "88.5"}) != nil || !bytes.Equal(snapL, mem) {
		t.Error("LockedImg: canale valido rifiutato o memoria cambiata")
	}
	// file non nostro o vuoto
	if f.Match(m, make([]byte, kdrHdr+kdrMinMem)) || !f.Match(m, f.blankImg(m)) || f.Get(m, f.blankImg(m), 0) != nil {
		t.Error("Match / blankImg")
	}
	if _, err := kdrCheck(kdrMem(f.blankImg(m))); err != nil {
		t.Error(err)
	}
}

func TestKdrDialogo4103(t *testing.T) {
	m := genByID["kyd-rt73"]
	f := m.Fam.(kdrFam)
	ctx := context.Background()
	for _, lastAck := range []bool{false, true} {
		e := newKdrEmu(nil)
		e.lastAck = lastAck
		restore := kdrWithEmu(t, e)
		img, _, err := f.Download(ctx, m, "COM7", noProg)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(img, e.image()) || img[7] != 1 {
			t.Fatal("lettura diversa dalla memoria della radio")
		}
		// niente da scrivere: una sola sessione di lettura in più, nessuna scrittura
		if _, err := f.Upload(ctx, m, "COM7", img, noProg); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(e.sessions, ""); got != "RR" {
			t.Fatalf("sessioni %s", got)
		}
		orig := append([]byte{}, e.mem...)
		c := f.Get(m, img, 3)
		c.Name, c.Rx, c.Tx, c.TxOff, c.RxTone, c.TxTone, c.Power = "R5 UHF", 431225000, 432825000, false, "", "D017N", 0
		if err := f.Set(m, img, 3, c); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(ctx, m, "COM7", img, noProg); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(e.sessions, ""); got != "RRRW" {
			t.Fatalf("sessioni %s", got)
		}
		if !bytes.Equal(e.image(), img) || e.wrote != len(orig)/2048 {
			t.Fatal("memoria della radio diversa da quella scritta")
		}
		l, _ := kdrCheck(orig)
		diff := 0
		for o := range orig {
			if orig[o] != e.mem[o] {
				if o < l.chanAt+32*3 || o >= l.chanAt+32*4 {
					t.Fatalf("byte %d cambiato fuori dal canale 4", o)
				}
				diff++
			}
		}
		if diff == 0 {
			t.Fatal("nessun byte cambiato")
		}
		if g := f.Get(m, e.image(), 3); g.Name != "R5 UHF" || g.Rx != 431225000 || g.Tx != 432825000 || g.TxOff || g.RxTone != "" || g.TxTone != "D017N" || g.Power != 0 {
			t.Fatalf("%+v", g)
		}
		restore()
	}
}

func TestKdrRifiuti4103(t *testing.T) {
	m, rb := genByID["kyd-rt73"], genByID["kyd-rb22"]
	f := m.Fam.(kdrFam)
	ctx := context.Background()
	read := func(e *kdrEmu, mm *genModel) ([]byte, error) {
		defer kdrWithEmu(t, e)()
		img, _, err := f.Download(ctx, mm, "COM7", noProg)
		return img, err
	}
	write := func(e *kdrEmu, mm *genModel, img []byte) error {
		defer kdrWithEmu(t, e)()
		_, err := f.Upload(ctx, mm, "COM7", img, noProg)
		return err
	}
	has := func(err error, s string) bool { return err != nil && strings.Contains(err.Error(), s) }
	edited := func(img []byte) []byte {
		out := append([]byte{}, img...)
		c := f.Get(m, out, 1)
		c.Name = "NUOVO"
		if err := f.Set(m, out, 1, c); err != nil {
			t.Fatal(err)
		}
		return out
	}
	noWrite := func(name string, e *kdrEmu, before []byte) {
		if strings.Contains(strings.Join(e.sessions, ""), "W") || !bytes.Equal(e.mem, before) {
			t.Errorf("%s: la radio è stata scritta", name)
		}
	}

	// lettura
	e := newKdrEmu(nil)
	e.mute = true
	if _, err := read(e, m); !has(err, "non risponde") {
		t.Errorf("radio muta: %v", err)
	}
	e = newKdrEmu(nil)
	e.badHead = true
	if _, err := read(e, m); !has(err, "non riconosciuta") {
		t.Errorf("risposta sbagliata: %v", err)
	}
	e = newKdrEmu(nil)
	e.tag = "+DR-855+400-480MHZ+"
	if _, err := read(e, m); !has(err, "DR-855") || !has(err, "RT73") {
		t.Errorf("altra radio sulla scheda RT73: %v", err)
	}
	e = newKdrEmu(nil)
	if _, err := read(e, rb); !has(err, "DRS-300UV") || !has(err, "RB22") {
		t.Errorf("RT73 sulla scheda RB22: %v", err)
	}
	e = newKdrEmu(nil)
	l, _ := kdrCheck(e.mem)
	e.mem[l.zoneAt+13] = 9
	if _, err := read(e, m); !has(err, "struttura") {
		t.Errorf("struttura non valida: %v", err)
	}
	// un blocco con 2B fra i numeri dell'intestazione non confonde la sigla: 44 blocchi non bastano, 100 sì
	e = newKdrEmu(nil)
	big := kdrSynth(5000, [][]kdrEmuChan{{{"A", 145000000, 145000000, 0, 0, 0, 0, 0}}})
	e.mem = big
	if img, err := read(e, m); err != nil || !bytes.Equal(kdrMem(img), big) {
		t.Errorf("memoria grande (%d blocchi): %v", len(big)/2048, err)
	}

	// scrittura
	good := newKdrEmu(nil)
	img, err := read(good, m)
	if err != nil {
		t.Fatal(err)
	}
	mod := edited(img)
	before := append([]byte{}, good.mem...)

	unread := append([]byte{}, mod...)
	unread[7] = 0
	e = newKdrEmu(nil)
	if err := write(e, m, unread); !has(err, "non è stata letta") || len(e.sessions) != 0 {
		t.Errorf("file non letto: %v", err)
	}
	e = newKdrEmu(nil)
	copy(e.mem[16:], "SN9999999999")
	b := append([]byte{}, e.mem...)
	if err := write(e, m, mod); !has(err, "non è quella") {
		t.Errorf("altra radio: %v", err)
	}
	noWrite("altra radio", e, b)
	e = newKdrEmu(nil)
	e.mem = kdrSynth(3, [][]kdrEmuChan{{{"A", 145000000, 145000000, 0, 0, 0, 0, 0}}})
	b = append([]byte{}, e.mem...)
	if err := write(e, m, mod); !has(err, "cambiati") {
		t.Errorf("zone cambiate: %v", err)
	}
	noWrite("zone cambiate", e, b)
	e = newKdrEmu(nil)
	l, _ = kdrCheck(e.mem)
	e.mem[l.chanAt+32] = 7 // il canale 2 ha un altro numero
	b = append([]byte{}, e.mem...)
	if err := write(e, m, mod); !has(err, "non è più quello") {
		t.Errorf("canale cambiato: %v", err)
	}
	noWrite("canale cambiato", e, b)
	bad := append([]byte{}, mod...)
	bad[kdrHdr+kdrChanCnt]++
	e = newKdrEmu(nil)
	if err := write(e, m, bad); !has(err, "struttura valida") || len(e.sessions) != 0 {
		t.Errorf("file rovinato: %v", err)
	}
	e = newKdrEmu(nil)
	e.failAt = 3
	if err := write(e, m, mod); !has(err, "blocco 3") || !has(err, "incompleta") {
		t.Errorf("blocco non confermato: %v", err)
	}
	// RB22: sola lettura
	er := rb.Fam.(kdrFam).emu(rb, nil).(*kdrEmu)
	ri, err := read(er, rb)
	if err != nil || rb.Fam.Get(rb, ri, 1) == nil || rb.Fam.Get(rb, ri, 1).Rx != 446006250 {
		t.Fatalf("RB22: %v", err)
	}
	b = append([]byte{}, er.mem...)
	if err := write(er, rb, ri); !has(err, "sola lettura") {
		t.Errorf("RB22 scrittura: %v", err)
	}
	noWrite("RB22", er, b)
	// interruzione
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	func() {
		defer kdrWithEmu(t, newKdrEmu(nil))()
		if _, _, err := f.Download(cctx, m, "COM7", noProg); err == nil {
			t.Error("lettura interrotta: nessun errore")
		}
	}()
	// la scrittura buona, alla fine, sulla radio di partenza
	if err := write(good, m, mod); err != nil || bytes.Equal(good.mem, before) || !bytes.Equal(good.image(), mod) {
		t.Fatalf("scrittura: %v", err)
	}
}

// un ponte adattato a queste radio non viene scartato in partenza: decide la
// scrittura vera, sulla memoria letta (un canale nuovo su una memoria vuota non
// si può creare, ma un canale esistente si può sostituire)
func TestKdrPonte4103(t *testing.T) {
	for id, f := range map[string]int64{"kyd-rt73": 145600000, "kyd-rb22": 430100000, "rt-ra619": 446006250} {
		m := genByID[id]
		rep := &Report{}
		c := genAdapt(&Chan{Rx: f, Tx: f, Name: "PONTE", Narrow: true}, m, "ponte", rep)
		if c == nil {
			t.Errorf("%s: ponte scartato: %v", id, rep.Warnings)
		}
	}
	// sulla memoria letta il ponte prende il posto di un canale analogico esistente
	m := genByID["kyd-rt73"]
	img := kdrImg(kdrFactory())
	chs := genChans(m, img)
	chs[1] = genAdapt(&Chan{Rx: 145750000, Tx: 145150000, TxTone: "88.5", Name: "R6", Narrow: true}, m, "ponte", &Report{})
	out, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	if g := m.Fam.Get(m, out, 1); g == nil || g.Rx != 145750000 || g.Tx != 145150000 || g.TxTone != "88.5" || g.Name != "R6" {
		t.Fatalf("%+v", g)
	}
	// su un canale digitale il ponte analogico viene rifiutato con un messaggio, senza toccare la memoria
	chs = genChans(m, img)
	chs[2] = genAdapt(&Chan{Rx: 145750000, Tx: 145150000, Name: "R6", Narrow: true}, m, "ponte", &Report{})
	if _, err := genWrite(m, img, chs, &Report{}); err == nil || !strings.Contains(err.Error(), "analogico a digitale") {
		t.Fatalf("ponte su canale digitale: %v", err)
	}
}
