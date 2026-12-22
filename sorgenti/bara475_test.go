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
	"slices"
	"strings"
	"testing"
	"time"
)

func baraTestRadio(t *testing.T) (*genModel, baraFam, []byte) {
	t.Helper()
	m := genByID[baraID]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	f := m.Fam.(baraFam)
	img := bytes.Repeat([]byte{0xFF}, baraStock)
	img = append(img, make([]byte, baraImgSize-baraStock)...)
	for _, c := range []struct {
		i int
		c Chan
	}{
		{0, Chan{Rx: 145500000, Tx: 145500000, Name: "SIMPLEX"}},
		{1, Chan{Rx: 145650000, Tx: 145050000, Name: "PONTE", TxTone: "88.5"}},
		{297, Chan{Rx: 27205000, Tx: 27205000, Name: "CB 20", TxOff: true}},
		{959, Chan{Rx: 433500000, Tx: 433500000, Name: "ULTIMO"}},
	} {
		ch := c.c
		if err := f.Set(m, img, c.i, &ch); err != nil {
			t.Fatal(err)
		}
	}
	return m, f, img
}

// il pacchetto della cifratura è quello della scheda: «SEND», codice 0x24,
// chiave 6 nel byte 14, 25 byte in tutto
func TestBaraChiave475(t *testing.T) {
	p := baraKeyPacket()
	want := append([]byte("SEND\x24"), make([]byte, 20)...)
	want[14] = 6
	if !bytes.Equal(p, want) {
		t.Fatalf("pacchetto % X", p)
	}
	if btSymbols[6] != "RVB " {
		t.Fatalf("chiave 6 = %q", btSymbols[6])
	}
}

// permesso di trasmettere: dentro le gamme della radio di serie sì, fuori no;
// un canale di solo ascolto resta tale e non perde la frequenza di trasmissione
func TestBaraTrasmissione475(t *testing.T) {
	m, f, img := baraTestRadio(t)
	txen := func(i int) bool { return f.b.rec(m, i).F("txen").Bool(img) }
	if !txen(0) || !txen(1) || !txen(959) {
		t.Error("canali nelle gamme di serie senza il permesso di trasmettere")
	}
	if txen(297) {
		t.Error("canale di solo ascolto con il permesso di trasmettere")
	}
	if c := f.Get(m, img, 297); c == nil || !c.TxOff {
		t.Errorf("canale di solo ascolto letto come %+v", c)
	}
	for _, c := range []struct {
		hz   int64
		want bool
	}{{17999990, false}, {18000000, true}, {63999990, true}, {64000000, false}, {137000000, false}, {137012500, true},
		{175000000, true}, {176000000, false}, {220000000, true}, {300000000, false}, {446006250, true}, {550000010, false}} {
		if got := baraTxAllowed(c.hz); got != c.want {
			t.Errorf("baraTxAllowed(%d) = %v", c.hz, got)
		}
	}
	// fuori gamma: il canale si scrive, ma di solo ascolto
	if err := f.Set(m, img, 5, &Chan{Rx: 300000000, Tx: 300000000, Name: "FUORI"}); err != nil {
		t.Fatal(err)
	}
	if txen(5) {
		t.Error("canale fuori gamma con il permesso di trasmettere")
	}
	// banda aerea: AM, solo ascolto
	if err := f.Set(m, img, 6, &Chan{Rx: 118100000, Tx: 118100000, Name: "TWR"}); err != nil {
		t.Fatal(err)
	}
	if txen(6) || !f.b.rec(m, 6).F("am_modulation").Bool(img) {
		t.Error("canale in banda aerea: atteso AM e solo ascolto")
	}
	// solo ascolto con la frequenza di trasmissione nel record: resta dopo una modifica del nome
	r := f.b.rec(m, 1)
	r.F("txen").SetInt(img, 0)
	c := f.Get(m, img, 1)
	if !c.TxOff {
		t.Fatal("atteso solo ascolto")
	}
	c.Name = "PONTE2"
	if err := f.Set(m, img, 1, c); err != nil {
		t.Fatal(err)
	}
	if r.F("txfreq").Int(img)*10 != 145050000 || txen(1) {
		t.Error("la frequenza di trasmissione del canale di solo ascolto è andata persa")
	}
}

func TestBaraCavo475(t *testing.T) {
	m, f, radio := baraTestRadio(t)
	nop := func(int, int, string) {}
	for _, reply := range []byte{'W', 'R'} {
		baraEmuReply = reply
		e := f.emu(m, radio).(*baraEmu)
		e.rec[10], e.rec[226] = 4, 2
		copy(e.rec[484:], "CASA")
		emuRun(e, func() {
			img, note, err := f.Download(context.Background(), m, "COMx", nop)
			if err != nil || note != "" {
				t.Fatalf("lettura: %v %q", err, note)
			}
			if !bytes.Equal(img, e.image()) {
				t.Fatal("la lettura non dà la memoria della radio")
			}
			for a := baraChanBytes; a < baraStock; a++ {
				if img[a] != 0xFF {
					t.Fatalf("byte fuori dai canali diverso da FF a 0x%X", a)
				}
			}
			// stessa immagine: non si scrive niente
			if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
				t.Fatal(err)
			}
			if len(e.wrote) != 0 || e.commit != 0 {
				t.Errorf("scritture senza modifiche: %X, conferme %d", e.wrote, e.commit)
			}
			// un canale e una voce cambiati: un blocco e una conferma
			if err := f.Set(m, img, 130, &Chan{Rx: 144800000, Tx: 144800000, Name: "APRS"}); err != nil {
				t.Fatal(err)
			}
			tb := settingsFor(baraID, img)
			if tb == nil {
				t.Fatal("impostazioni non offerte")
			}
			img[baraRecAt+10] = 7
			if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
				t.Fatal(err)
			}
			if len(e.wrote) != 1 || e.wrote[0] != 130*32/baraBlock*baraBlock || e.commit != 1 {
				t.Errorf("blocchi scritti %X, conferme %d", e.wrote, e.commit)
			}
			got := e.image()
			if !bytes.Equal(got[:baraChanBytes], img[:baraChanBytes]) || got[baraRecAt+10] != 7 || got[baraRecAt+226] != 2 {
				t.Error("la radio non ha ciò che è stato scritto")
			}
			// la radio rifiuta la conferma: errore chiaro
			img[baraRecAt+10] = 8
			e.refuse = true
			if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err == nil || !strings.Contains(err.Error(), "ha rifiutato le impostazioni") {
				t.Errorf("conferma rifiutata: %v", err)
			}
			e.refuse = false
			if err := f.quick(context.Background(), m, "COMx"); err != nil {
				t.Errorf("controllo breve: %v", err)
			}
		})
	}
	baraEmuReply = 'W'
}

// versioni e radio diverse: senza impostazioni dal cavo, altro firmware,
// record di un'altra lunghezza nel file
func TestBaraVarianti475(t *testing.T) {
	m, f, radio := baraTestRadio(t)
	nop := func(int, int, string) {}
	baraEmuNoSettings = true
	e := f.emu(m, radio).(*baraEmu)
	emuRun(e, func() {
		img, note, err := f.Download(context.Background(), m, "COMx", nop)
		if err != nil || !strings.Contains(note, "solo i canali") {
			t.Fatalf("lettura senza impostazioni: %v %q", err, note)
		}
		if settingsFor(baraID, img) != nil {
			t.Error("impostazioni offerte per un file che non le ha")
		}
		if err := f.Set(m, img, 3, &Chan{Rx: 145000000, Tx: 145000000, Name: "A"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
			t.Fatal(err)
		}
		if len(e.wrote) != 1 {
			t.Errorf("blocchi scritti %X", e.wrote)
		}
	})
	baraEmuNoSettings = false
	baraEmuBrand = "ALTRO"
	e = f.emu(m, radio).(*baraEmu)
	emuRun(e, func() {
		if _, _, err := f.Download(context.Background(), m, "COMx", nop); err == nil || !strings.Contains(err.Error(), "non ha il firmware BARA") {
			t.Errorf("altro firmware: %v", err)
		}
	})
	baraEmuBrand = "BARA"
	// file con un record di un'altra lunghezza: niente viene scritto
	baraEmuRecLen = baraRecMin
	e = f.emu(m, radio).(*baraEmu)
	baraEmuRecLen = baraRecMin + 209
	old := f.emu(m, radio).(*baraEmu).image()
	old[baraRecAt+10] = 3
	if err := f.Set(m, old, 3, &Chan{Rx: 145000000, Tx: 145000000, Name: "A"}); err != nil {
		t.Fatal(err)
	}
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "COMx", old, nop); err == nil || !strings.Contains(err.Error(), "altra versione di BARA") {
			t.Errorf("record di un'altra lunghezza: %v", err)
		}
		if len(e.wrote) != 0 || e.commit != 0 {
			t.Error("scritture nonostante il record diverso")
		}
	})
}

// tabella delle impostazioni: ogni voce sta dentro il record, nessuna posizione
// ripetuta con gli stessi bit, e le voci oltre la fine di un record corto mancano
func TestBaraImpostazioni475(t *testing.T) {
	type pos struct {
		at   int
		mask byte
	}
	seen := map[pos]string{}
	for _, d := range baraSetDefs {
		mask := byte(0xFF)
		if d.bits > 0 {
			mask = byte((1<<d.bits - 1) << d.shift)
		}
		for p, k := range seen {
			if p.at == d.at && p.mask&mask != 0 {
				t.Errorf("%s e %s sugli stessi bit del byte %d", k, d.key, d.at)
			}
		}
		seen[pos{d.at, mask}] = d.key
		if d.at >= baraRecMin+209 {
			t.Errorf("%s fuori dal record", d.key)
		}
	}
	long, short := baraSetTable(baraRecMin+209), baraSetTable(baraRecMin)
	has := func(tb *setTable, key string) bool {
		for _, s := range tb.Settings {
			if s.Key == key {
				return true
			}
		}
		return false
	}
	if !has(long, "hfvol") || has(baraSetTable(1500), "hfvol") || !has(short, "squelch") || !has(short, "zone10") {
		t.Error("voci offerte sbagliate per la lunghezza del record")
	}
	for _, s := range long.Settings {
		if s.Group == "" {
			t.Errorf("%s senza gruppo", s.Key)
		}
	}
	if baraKnown(baraRecMin) != baraRecMin || baraKnown(baraRecMin+4) != baraRecMin+4 || baraKnown(baraRecMin+100) != baraRecMin ||
		baraKnown(baraRecMin+204) != baraRecMin+204 || baraKnown(baraRecMin+209) != baraRecMin+209 || baraKnown(2000) != baraRecMin+209 {
		t.Error("baraKnown")
	}
}

// «Identifica»: una radio con BARA risponde anche alla scheda di serie (stesso
// saluto), che però non riesce a leggerla: il tentativo di BARA, in coda al
// giro, passa subito dopo e la radio è riconosciuta con la scheda giusta
func TestBaraIdentifica475(t *testing.T) {
	identFast(t)
	m, f, radio := baraTestRadio(t)
	a := newApp(mustStore(t))
	identPortMu.Lock()
	plan := a.identPlan(&identReq{Port: "COM7"})
	identPortMu.Unlock()
	var stock, bara, mid []identProbe
	last := ""
	for _, p := range plan {
		if len(p.kinds) == 0 {
			continue
		}
		last = p.kinds[0].ID
		switch {
		case p.kinds[0].ID == baraID:
			bara = append(bara, p)
		case p.kinds[0].ID == "bj-9000" || p.kinds[0].ID == "bj-9000-960":
			stock = append(stock, p)
		case len(mid) < 3 && (p.kinds[0].ID == "bf-uv5r" || p.kinds[0].ID == "bf-888s" || p.kinds[0].ID == "qs-uvk5"):
			mid = append(mid, p)
		}
	}
	if len(stock) != 1 || len(bara) != 1 || len(mid) == 0 {
		t.Fatalf("piano inatteso: %d %d %d", len(stock), len(bara), len(mid))
	}
	if _, ok := genByID[last].Fam.(interface{ identLast() }); !ok {
		t.Errorf("l'ultimo tentativo del giro è %s: atteso uno di quelli in coda", last)
	}
	for _, model := range []string{"RT-950 Pro", "RT-950"} {
		baraEmuModel = model
		grp := append(append(append([]identProbe{}, stock...), mid...), bara...)
		e := f.emu(m, radio)
		opens := 0
		old := openPortFunc
		identAttachRaw(func(p Port) { opens++; e.serve(p) }, "")
		j := &cableJob{Notes: []string{}, Log: []string{}}
		identPortMu.Lock()
		res, err := a.identRun(context.Background(), j, &identReq{Port: "COM7"}, grp, time.Now(),
			&identResult{Fields: []identField{}, Others: []identOther{}, Answers: []string{}})
		identPortMu.Unlock()
		openPortFunc = old
		if err != nil || !res.Found || res.Kind != baraID {
			t.Fatalf("%s: non riconosciuta come BARA: %v %+v\n%s", model, err, res, strings.Join(j.Log, "\n"))
		}
		if res.Count != 4 {
			t.Errorf("%d canali", res.Count)
		}
		// i modelli della scheda di serie e poi BARA: i tentativi di mezzo non partono
		if opens > len(stock[0].kinds)+1 {
			t.Errorf("%s: %d aperture della porta: il tentativo di BARA non è passato per primo\n%s", model, opens, strings.Join(j.Log, "\n"))
		}
	}
	baraEmuModel = "RT-950 Pro"
}

// file del firmware e regole di interscambio
func TestBaraFirmware475(t *testing.T) {
	b := fakeBJ9000(300000)
	if i := analyzeBJ9000("rt950-bara-2.2.7-en.btf", "", b).Info; !i.Valid || i.Flavor != "bara" || !slices.Contains(i.Models, baraID) {
		t.Errorf("dal nome: %+v", i)
	}
	marked := append([]byte{}, b...)
	copy(marked[5000:], "hello radio \x00 brand=\x00rf.jeyp.net")
	if i := analyzeBJ9000("firmware.btf", "", marked).Info; !i.Valid || i.Flavor != "bara" {
		t.Errorf("dai testi nel file: %+v", i)
	}
	if i := analyzeBJ9000("firmware.btf", "", b).Info; i.Flavor != "" {
		t.Errorf("file senza segni: %q", i.Flavor)
	}
	if fwOtherModel(&fwStartReq{Model: baraID}, analyzeBJ9000("RT_950Pro_V0.30.BTF", "", b)) {
		t.Error("la scheda BARA trattata come un'altra radio")
	}
	type c struct {
		card, file string
		exp, ok    bool
	}
	for _, x := range []c{
		{"bara", "bara", false, true}, {"orig", "bara", false, true}, {"bara", "orig", false, true},
		{"nicfw", "bara", false, true}, {"bara", "nicfw", false, true}, {"bara", "service", false, true},
		{"bara", "ferrite", false, false}, {"bara", "hiram", true, false}, // senza copia controllata no
		{"ferrite", "bara", false, false}, {"hiram", "bara", true, false},
	} {
		if err := rt950SwapCheck(x.card, x.file, x.exp, nil); (err == nil) != x.ok {
			t.Errorf("scheda %q, file %q, prova %v: %v", x.card, x.file, x.exp, err)
		}
	}
	// da Ferrite verso BARA: con la copia ripristinata sì
	if err := rt950SwapCheck("ferrite", "bara", true, &rt950CopyInfo{OK: true, Restored: true}); err != nil {
		t.Errorf("da Ferrite con la copia ripristinata: %v", err)
	}
}

// baraBootRadio: radio con BARA accesa. Al comando «boot» risponde «ok», resta
// sorda per il tempo del riavvio e poi il caricatore risponde alle sonde
func baraBootRadio(p Port, reboot time.Duration, answer bool, frames *[]byte) {
	var line []byte
	app := true
	var deaf time.Time
	for {
		b, err := emuByte(p)
		if err != nil {
			return
		}
		if app {
			if b == 0x15 {
				line = line[:0]
				continue
			}
			if b != '\n' {
				line = append(line, b)
				continue
			}
			if strings.TrimRight(string(line), "\r") == "boot" {
				p.Write([]byte("ok\r\n"))
				app, deaf = false, time.Now().Add(reboot)
			}
			line = line[:0]
			continue
		}
		if time.Now().Before(deaf) || b != 0xAA {
			continue
		}
		h, err := emuRead(p, 5)
		if err != nil {
			return
		}
		rest, err := emuRead(p, int(h[3])<<8|int(h[4])+3)
		if err != nil {
			return
		}
		*frames = append(*frames, h[0])
		if !answer || rest[len(rest)-1] != 0x55 {
			continue
		}
		r := []byte{0xAA, h[0], 0x00, 0x06, 0x00, 0x00, 0, 0, 0x55}
		c := crc16x(r[1:6])
		r[6], r[7] = byte(c>>8), byte(c)
		p.Write(r)
	}
}

func TestBaraBoot475(t *testing.T) {
	run := func(answer bool) (error, bool, []byte) {
		pc, radio := newPipe()
		var frames []byte
		go baraBootRadio(radio, 80*time.Millisecond, answer, &frames)
		started := false
		h := &kdh2Host{ctx: context.Background(), name: "COMx", p: pc, v: bj9000BaraProto, logf: func(string) {}, onStart: func() { started = true }}
		err := baraBootKick(h)
		if err == nil {
			// dopo l'ingresso il dialogo riparte pulito: la presentazione ha la sua conferma
			err = h.exchange(h.v.pack(h.v.GreetCmd, 0, []byte(h.v.Greet)))
		}
		pc.Close()
		time.Sleep(20 * time.Millisecond)
		return err, started, frames
	}
	err, started, frames := run(true)
	if err != nil || !started {
		t.Fatalf("ingresso nel caricatore: %v (avviato %v)", err, started)
	}
	if len(frames) < 2 || frames[0] != 0x42 || frames[len(frames)-1] != 0x0A {
		t.Errorf("pacchetti visti dal caricatore: % X", frames)
	}
	if testing.Short() {
		return
	}
	if err, started, _ := run(false); err == nil || started || !strings.Contains(err.Error(), "non è entrata nel caricatore") {
		t.Errorf("caricatore muto: %v (avviato %v)", err, started)
	}
}
