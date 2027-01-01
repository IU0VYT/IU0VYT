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
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 4.88: Retevis RT83. La memoria di prova è scritta a mano con i byte dei file
// di fabbrica del programma del costruttore (scheda ANALISI_Retevis_RT83), non
// con il driver: zona 1 «Zone1» con un canale digitale (numero 1) e uno
// analogico (numero 2), zona 2 con il nome in cinese e un canale analogico con
// i toni, che ha il numero 3 ed è il primo dell'elenco.
func rt83SynthImage() []byte {
	img := make([]byte, rt83Size)
	copy(img, "12345\x00MD368")
	copy(img[50:], "MyRadio")
	img[78] = 1
	copy(img[79:], "123456") // password di lettura: non deve fermare niente
	f64 := func(b []byte, mhz float64) { binary.LittleEndian.PutUint64(b, math.Float64bits(mhz)) }
	z := img[rt83ZoneOff:]
	copy(z, "Zone1")
	z[10] = 1
	d := z[11:]
	d[0] = 1
	copy(d[1:], "DigCH-1")
	f64(d[11:], 401.025)
	d[19] = 0x81
	f64(d[20:], 401.025)
	d[28], d[30], d[31] = 1, 0x53, 0x04
	a := z[11+33:]
	a[0] = 2
	copy(a[1:], "AnaCH-2")
	f64(a[11:], 402.025)
	f64(a[20:], 402.025)
	a[30] = 0x03
	copy(img[rt83SupOff:], []byte{1, 0, 8, 0, 1, 0, 8, 0})
	z2 := img[rt83ZoneOff+rt83ZoneRec:]
	copy(z2, []byte{0xC7, 0xF8, 0xD3, 0xF2, 0xB6, 0xFE})
	z2[10] = 2
	t := z2[11:]
	t[0] = 3
	copy(t[1:], "Ponte")
	f64(t[11:], 430.0125)
	f64(t[20:], 431.6125)
	t[19] = 1                                       // ricezione CTCSS
	t[30] = 0x82 | 4<<3 | 1                         // larga, accesso 1, trasmissione DCS invertito, alta
	t[31], t[32] = 9, 82                            // 88,5 Hz; 754
	copy(img[rt83SupOff+16*4:], []byte{2, 1, 4, 0}) // sola ricezione
	copy(img[rt83GpsOff+16*2:], []byte{1, 5})
	copy(img[rt83MixOff+16*5:], []byte{1, 2, 3, 4, 5})
	return img
}

func rt83Fast(t *testing.T) {
	w, ww, st, g, r := rt83Wait, rt83WriteWait, rt83Settle, rt83Gap, rt83Retry
	rt83Wait, rt83WriteWait, rt83Settle, rt83Gap, rt83Retry = 150*time.Millisecond, 150*time.Millisecond, 0, 0, time.Millisecond
	now := rt83Now
	rt83Now = func() time.Time { return time.Date(2026, 12, 26, 3, 4, 5, 0, time.UTC) }
	t.Cleanup(func() { rt83Wait, rt83WriteWait, rt83Settle, rt83Gap, rt83Retry, rt83Now = w, ww, st, g, r, now })
}

func rt83Port(t *testing.T, e *rt83Emu) chan error {
	old := openPortFunc
	done := make(chan error, 8)
	openPortFunc = func(name string, baud int) (Port, error) {
		if baud != 57600 {
			t.Errorf("velocità %d", baud)
		}
		a, b := newPipe()
		a.baud = baud
		go func() { done <- e.serve(b) }()
		return a, nil
	}
	t.Cleanup(func() { openPortFunc = old })
	return done
}

func TestRT83Somma488(t *testing.T) {
	// fatto a mano: 680F + 01AA + 0000 + 0000 + 1000 = 79B9; complemento 8646
	if p := rt83Pkt(1, 0xAA, nil); !bytes.Equal(p, []byte{0x68, 0x0F, 0x01, 0xAA, 0x86, 0x46, 0x00, 0x00, 0x10}) {
		t.Fatalf("pacchetto % X", p)
	}
	// con riporto e con lunghezza dispari e pari, contro il calcolo della radio simulata
	e := &rt83Emu{}
	rnd := rand.New(rand.NewSource(488))
	for i := 0; i < 2000; i++ {
		d := make([]byte, rnd.Intn(66))
		rnd.Read(d)
		p := rt83Pkt(byte(rnd.Intn(5)), byte(rnd.Intn(256)), d)
		if hi, lo := e.sum(p); hi != p[4] || lo != p[5] {
			t.Fatalf("somma diversa per % X", p)
		}
	}
}

func TestRT83Lettura488(t *testing.T) {
	m := genByID["rt-rt83"]
	img := rt83SynthImage()
	want := map[int]Chan{
		0:  {Rx: 401025000, Tx: 401025000, Name: "DigCH-1", Dig: true, Narrow: true, Power: 0, CC: "1", Slot: 1}, // 4.104: byte 31 = 04,
		1:  {Rx: 402025000, Tx: 402025000, Name: "AnaCH-2", Narrow: true, Power: 0},
		18: {Rx: 430012500, Tx: 430012500, Name: "Ponte", RxTone: "88.5", TxTone: "D754I", TxOff: true, Power: 0},
	}
	n := 0
	for i := 0; i < m.Slots; i++ {
		c := m.Fam.Get(m, img, i)
		w, ok := want[i]
		if ok != (c != nil) {
			t.Fatalf("posizione %d: %+v", i+1, c)
		}
		if c == nil {
			continue
		}
		n++
		if *c != w {
			t.Errorf("posizione %d: letto %+v, atteso %+v", i+1, *c, w)
		}
		// riscrivere ciò che si è letto non cambia nemmeno un byte
		cp := append([]byte{}, img...)
		if err := m.Fam.Set(m, cp, i, c); err != nil {
			t.Fatal(err)
		}
		if i == 18 {
			// la trasmissione di un canale di sola ricezione si scrive uguale alla ricezione
			rt83PutHz(rt83Ch(cp, 1, 0)[20:], 431612500)
		}
		if !bytes.Equal(cp, img) {
			t.Errorf("posizione %d: la riscrittura cambia la memoria", i+1)
		}
	}
	if n != 3 {
		t.Fatalf("%d canali", n)
	}
	names, max, ok := rt83Fam{}.ZoneNames(m, img)
	if !ok || max != 10 || len(names) != 2 || names[0] != "Zone1" || names[1] != "??????" {
		t.Fatalf("zone %q %d %v", names, max, ok)
	}
}

func TestRT83Canali488(t *testing.T) {
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	img := rt83SynthImage()
	set := func(i int, c *Chan) {
		t.Helper()
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatalf("posizione %d: %v", i+1, err)
		}
	}
	// tutti i toni, nei due versi
	for k, hz := range rt83CTCSS {
		c := &Chan{Rx: 433500000, Tx: 433500000, Name: "T", RxTone: fmtTone(hz), TxTone: fmt.Sprintf("D%03dN", rt83DCS[k%len(rt83DCS)])}
		set(5, c)
		if g := f.Get(m, img, 5); g == nil || g.RxTone != c.RxTone || g.TxTone != c.TxTone {
			t.Fatalf("toni %+v → %+v", c, g)
		}
	}
	for _, code := range rt83DCS {
		c := &Chan{Rx: 433500000, Tx: 438500000, Name: "T", RxTone: fmt.Sprintf("D%03dI", code), TxTone: fmt.Sprintf("D%03dN", code)}
		set(5, c)
		if g := f.Get(m, img, 5); g == nil || g.RxTone != c.RxTone || g.TxTone != c.TxTone || g.Tx != c.Tx {
			t.Fatalf("toni %+v → %+v", c, g)
		}
	}
	// il canale nuovo è in coda all'elenco della zona 1 con il numero 6
	if r := rt83Ch(img, 0, 2); r[0] != 6 || r[30]&0x40 != 0 || r[30]&6 != 2 {
		t.Fatalf("canale nuovo % X", r)
	}
	// banda, potenza, sola ricezione
	set(5, &Chan{Rx: 433500000, Tx: 433500000, Name: "Largo", Narrow: false, Power: 2, TxOff: true})
	g := f.Get(m, img, 5)
	if g.Narrow || g.Power != 2 || !g.TxOff || g.Name != "Largo" || g.RxTone != "" || g.TxTone != "" {
		t.Fatalf("%+v", g)
	}
	if r := rt83Ch(img, 0, 2); r[30] != 0x82 || r[19] != 0 || r[31] != 0 || r[32] != 0 || rt83Extra(img, rt83SupOff, 4, 0, 2)[2] != 4 {
		t.Fatalf("byte % X", r)
	}
	// digitale nuovo: contatto, gruppo, codice colore e slot del primo digitale che c'è
	set(7, &Chan{Rx: 439987500, Tx: 430587500, Name: "DMR", Dig: true, Narrow: true})
	if r := rt83Ch(img, 0, 3); r[0] != 8 || r[19] != 0x81 || r[28] != 1 || r[30] != 0x53 || r[31] != 0x04 {
		t.Fatalf("digitale nuovo % X", r)
	}
	if g := f.Get(m, img, 7); g == nil || !g.Dig || g.Rx != 439987500 || g.Tx != 430587500 {
		t.Fatalf("%+v", g)
	}
	// cambio di tipo: i byte del tipo ripartono, il nome resta dove sta
	set(7, &Chan{Rx: 439987500, Tx: 439987500, Name: "FM", Narrow: true, Power: 2})
	if r := rt83Ch(img, 0, 3); r[0] != 8 || r[19] != 0 || r[28] != 0 || r[30] != 0x02 || r[31] != 0 {
		t.Fatalf("da digitale ad analogico % X", r)
	}
	// frequenze: il numero è quello che scrive il programma del costruttore (testo con 5 decimali)
	set(8, &Chan{Rx: 446006250, Tx: 446006250, Name: "PMR1", Narrow: true})
	if v := math.Float64frombits(binary.LittleEndian.Uint64(rt83Ch(img, 0, 4)[11:])); v != 446.00625 {
		t.Fatalf("frequenza %v", v)
	}
	for _, bad := range []int64{433501230, 446006300} {
		if err := f.Set(m, img, 9, &Chan{Rx: bad, Tx: bad}); err == nil || !strings.Contains(err.Error(), "non può memorizzare") {
			t.Fatalf("%d: %v", bad, err)
		}
	}
	// fuori da tutte le gamme della famiglia (i bordi sono esclusi): il canale non si compone
	for _, out := range []int64{470000000 + 10000000, 400000000, 27125000, 175000000, 300000000} {
		if err := f.Set(m, img, 9, &Chan{Rx: out, Tx: out}); err == nil || !strings.Contains(err.Error(), "non può memorizzare") {
			t.Fatalf("%d: %v", out, err)
		}
	}
	// dentro un'altra gamma della famiglia il canale si compone, ma prima di
	// scrivere si controlla la gamma che QUELLA radio dichiara
	cp := append([]byte{}, img...)
	if err := f.Set(m, cp, 9, &Chan{Rx: 145500000, Tx: 145500000, Name: "VHF", Narrow: true}); err != nil {
		t.Fatal(err)
	}
	if err := rt83Check(m, cp); err == nil || !strings.Contains(err.Error(), "canale 10: frequenza 145.50000 MHz fuori dalla gamma dichiarata dalla radio (400.00000-470.00000 MHz)") {
		t.Fatalf("controllo prima della scrittura: %v", err)
	}
	cp[rt83RangeAt] = 3 // radio 136-174: ora sono fuori gamma i canali UHF
	if err := rt83Check(m, cp); err == nil || !strings.Contains(err.Error(), "canale 1: ") {
		t.Fatalf("controllo prima della scrittura: %v", err)
	}
	if b := f.Bands(m, cp); len(b) != 1 || b[0].Lo != 136000000 || b[0].Hi != 174000000 {
		t.Fatalf("gamme %v", b)
	}
	if b := f.Bands(m, make([]byte, rt83Size)); len(b) != 1 || b[0].Hi != 480000000 {
		t.Fatalf("gamme di una memoria di lavoro %v", b)
	}
	if err := rt83Check(m, img); err != nil {
		t.Fatal(err)
	}
	set(9, &Chan{Rx: 475000000, Tx: 475000000, Name: "Alto", Narrow: true})
	if err := rt83Check(m, img); err == nil {
		t.Fatal("475 MHz accettati da una radio 400-470")
	}
	img[rt83RangeAt] = 1 // 400-480
	if err := rt83Check(m, img); err != nil {
		t.Fatal(err)
	}
	img[rt83RangeAt] = 0
	set(9, &Chan{Rx: 465000000, Tx: 465000000, Name: "Alto", Narrow: true})
	if err := f.Set(m, img, 10, &Chan{Rx: 433500000, Tx: 433500000, RxTone: "60.0"}); err == nil || !strings.Contains(err.Error(), "tono non disponibile") {
		t.Fatal(err)
	}
	if f.Get(m, img, 10) != nil || rt83Count(img, 0) != 6 {
		t.Fatal("un canale rifiutato ha lasciato tracce")
	}
	// nome: senza nome «CH n», troppo lungo tagliato, accenti tolti
	set(10, &Chan{Rx: 433500000, Tx: 433500000})
	set(11, &Chan{Rx: 433500000, Tx: 433500000, Name: "Città di Roma Nord"})
	if a, b := f.Get(m, img, 10).Name, f.Get(m, img, 11).Name; a != "CH 11" || b != "Citta di R" {
		t.Fatalf("%q %q", a, b)
	}
}

// cancellare un canale: l'elenco resta compatto, gli altri canali restano alla
// loro posizione e tengono i loro dati per posizione
func TestRT83Cancella488(t *testing.T) {
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	img := rt83SynthImage()
	if err := f.Set(m, img, 20, &Chan{Rx: 433500000, Tx: 433500000, Name: "Dopo", Narrow: true, TxOff: true}); err != nil {
		t.Fatal(err)
	}
	copy(rt83Extra(img, rt83GpsOff, 2, 1, 1), []byte{7, 7})
	before := *f.Get(m, img, 20)
	if err := f.Set(m, img, 18, nil); err != nil {
		t.Fatal(err)
	}
	if f.Get(m, img, 18) != nil || rt83Count(img, 1) != 1 {
		t.Fatal("canale non cancellato")
	}
	if g := f.Get(m, img, 20); g == nil || *g != before {
		t.Fatalf("il canale rimasto è cambiato: %+v", g)
	}
	if r := rt83Ch(img, 1, 0); r[0] != 5 {
		t.Fatalf("elenco non compatto % X", r)
	}
	if !bytes.Equal(rt83Extra(img, rt83GpsOff, 2, 1, 0), []byte{7, 7}) || rt83Extra(img, rt83SupOff, 4, 1, 0)[2] != 4 ||
		!bytes.Equal(rt83Extra(img, rt83MixOff, 5, 1, 0), make([]byte, 5)) {
		t.Fatal("i dati per posizione non hanno seguito il canale")
	}
	for _, e := range rt83Extras {
		if !bytes.Equal(rt83Extra(img, e[0], e[1], 1, 1), make([]byte, e[1])) {
			t.Fatal("dati per posizione rimasti dopo la fine dell'elenco")
		}
	}
	if !bytes.Equal(rt83Ch(img, 1, 1), make([]byte, rt83Rec)) {
		t.Fatal("record rimasto dopo la fine dell'elenco")
	}
	// cancellare una posizione vuota, o di una zona che non c'è, non fa niente
	cp := append([]byte{}, img...)
	for _, i := range []int{3, 500, 1023} {
		if err := f.Set(m, img, i, nil); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(cp, img) {
		t.Fatal("la cancellazione di una posizione vuota cambia la memoria")
	}
	// zona vuota: resta nell'elenco con il suo nome
	if err := f.Set(m, img, 20, nil); err != nil {
		t.Fatal(err)
	}
	if rt83ZoneCount(img) != 2 || rt83Count(img, 1) != 0 {
		t.Fatal("zona svuotata")
	}
}

func TestRT83Zone488(t *testing.T) {
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	img := rt83SynthImage()
	// un canale nella zona 5 crea le zone 3, 4 e 5
	if err := f.Set(m, img, 4*16+2, &Chan{Rx: 433500000, Tx: 433500000, Name: "Z5", Narrow: true}); err != nil {
		t.Fatal(err)
	}
	names, _, ok := f.ZoneNames(m, img)
	if !ok || strings.Join(names, "|") != "Zone1|??????|Zone 3|Zone 4|Zone 5" {
		t.Fatalf("%q", names)
	}
	for z := 0; z < 5; z++ {
		if rt83Zone(img, z)[10] != byte(z+1) {
			t.Fatalf("numero della zona %d", z+1)
		}
	}
	if g := f.Get(m, img, 4*16+2); g == nil || g.Name != "Z5" || rt83Ch(img, 4, 0)[0] != 3 {
		t.Fatalf("%+v", g)
	}
	// rinominare: il nome in cinese non toccato resta byte per byte
	names[0], names[3] = "Ponti", "Simplex"
	if err := f.SetZoneNames(m, img, names); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(rt83Zone(img, 1)[:10], []byte{0xC7, 0xF8, 0xD3, 0xF2, 0xB6, 0xFE, 0, 0, 0, 0}) {
		t.Fatal("nome in cinese cambiato")
	}
	got, _, _ := f.ZoneNames(m, img)
	if strings.Join(got, "|") != "Ponti|??????|Zone 3|Simplex|Zone 5" {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"", "Nome troppo lungo", "Città"} {
		n := append([]string{}, got...)
		n[2] = bad
		if err := f.SetZoneNames(m, img, n); err == nil {
			t.Fatalf("nome %q accettato", bad)
		}
	}
	if err := f.SetZoneNames(m, img, got[:3]); err == nil {
		t.Fatal("numero di nomi sbagliato accettato")
	}
	// tutte le 64 zone e tutti i 16 canali
	for i := 0; i < m.Slots; i++ {
		if err := f.Set(m, img, i, &Chan{Rx: 433500000 + int64(i)*12500, Tx: 433500000 + int64(i)*12500, Name: fmt.Sprintf("C%d", i+1), Narrow: true}); err != nil {
			t.Fatalf("posizione %d: %v", i+1, err)
		}
	}
	for i := 0; i < m.Slots; i++ {
		if g := f.Get(m, img, i); g == nil || g.Name != fmt.Sprintf("C%d", i+1) || g.Rx != 433500000+int64(i)*12500 {
			t.Fatalf("posizione %d: %+v", i+1, g)
		}
	}
	if rt83ZoneCount(img) != 64 {
		t.Fatal("zone")
	}
	// niente è uscito dalle quattro aree di zone e canali
	ref := rt83SynthImage()
	for _, r := range [][2]int{{0, rt83ZoneOff}, {rt83ZoneOff + 64*rt83ZoneRec, rt83SupOff}, {rt83SupOff + 4096, rt83GpsOff},
		{rt83GpsOff + 2048, rt83MixOff}, {rt83MixOff + 5120, rt83Size}} {
		if !bytes.Equal(img[r[0]:r[1]], ref[r[0]:r[1]]) {
			t.Fatalf("scritto fuori dalle zone: %d-%d", r[0], r[1])
		}
	}
}

// spostamento di un canale con i suoi dati (Rec / PutRec)
func TestRT83Sposta488(t *testing.T) {
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	img := rt83SynthImage()
	raw := f.Rec(m, img, 18)
	want := *f.Get(m, img, 18)
	f.PutRec(m, img, 40, raw) // zona 3, numero 9: la zona nasce
	f.PutRec(m, img, 18, f.Rec(m, img, 19))
	if f.Get(m, img, 18) != nil {
		t.Fatal("posizione di partenza non vuota")
	}
	if g := f.Get(m, img, 40); g == nil || *g != want {
		t.Fatalf("%+v", g)
	}
	if rt83Ch(img, 2, 0)[0] != 9 || !bytes.Equal(rt83Extra(img, rt83GpsOff, 2, 2, 0), []byte{1, 5}) ||
		!bytes.Equal(rt83Extra(img, rt83MixOff, 5, 2, 0), []byte{1, 2, 3, 4, 5}) || !bytes.Equal(rt83Extra(img, rt83SupOff, 4, 2, 0), []byte{2, 1, 4, 0}) {
		t.Fatal("dati del canale non spostati")
	}
}

func TestRT83Cavo488(t *testing.T) {
	rt83Fast(t)
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	base := rt83SynthImage()
	for _, tc := range []struct {
		name string
		prep func(e *rt83Emu)
	}{
		{"semplice", func(e *rt83Emu) {}},
		{"eco del cavo", func(e *rt83Emu) { e.echo = true }},
		{"due richieste senza risposta", func(e *rt83Emu) { e.deaf = 2 }},
		{"blocco rovinato", func(e *rt83Emu) { e.garble = 700 }},
		{"primo blocco rovinato, con eco", func(e *rt83Emu) { e.garble, e.echo = 0, true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := f.emu(m, base).(*rt83Emu)
			tc.prep(e)
			done := rt83Port(t, e)
			got, _, err := f.Download(context.Background(), m, "COM7", noProg)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, base) {
				t.Fatal("lettura diversa dalla memoria della radio")
			}
			if err := <-done; err != nil {
				t.Fatalf("radio simulata: %v", err)
			}
			wantRep := 0
			if e.garble >= 0 {
				wantRep = 1
			}
			if e.repeats != wantRep || e.reads != 1762+wantRep || string(e.modes) != "\x02\x02" {
				t.Fatalf("ripetizioni %d, blocchi %d, ingressi % X", e.repeats, e.reads, e.modes)
			}
			// modifica e scrittura
			if err := f.Set(m, got, 3, &Chan{Rx: 433500000, Tx: 433500000, Name: "Nuovo", Narrow: true}); err != nil {
				t.Fatal(err)
			}
			e.again = 1000
			if _, err := f.Upload(context.Background(), m, "COM7", got, noProg); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatalf("radio simulata: %v", err)
			}
			if !bytes.Equal(e.image(), got) {
				t.Fatal("memoria della radio diversa da quella scritta")
			}
			if e.writes != 1762 || e.repeats != wantRep+1 || !bytes.Equal(e.clock, []byte{26, 12, 26, 3, 4, 5, 6}) || e.modes[len(e.modes)-1] != 1 {
				t.Fatalf("blocchi scritti %d, ripetizioni %d, orologio %v", e.writes, e.repeats, e.clock)
			}
		})
	}
}

func TestRT83CavoErrori488(t *testing.T) {
	rt83Fast(t)
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	base := rt83SynthImage()
	run := func(prep func(e *rt83Emu)) (*rt83Emu, chan error) {
		e := f.emu(m, base).(*rt83Emu)
		prep(e)
		return e, rt83Port(t, e)
	}
	// un'altra radio
	e, _ := run(func(e *rt83Emu) { e.id = "ABC123" })
	if _, _, err := f.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "ABC123") {
		t.Fatalf("identificativo: %v", err)
	}
	if e.reads != 0 || len(e.modes) != 0 {
		t.Fatal("dopo un identificativo sbagliato la radio è stata toccata")
	}
	// radio muta
	_, _ = run(func(e *rt83Emu) { e.deaf = 99 })
	if _, _, err := f.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "non risponde") {
		t.Fatalf("radio muta: %v", err)
	}
	// la radio smette di rispondere a metà: la richiesta «blocco successivo» non si ripete
	e, done := run(func(e *rt83Emu) { e.stall = 30 })
	if _, _, err := f.Download(context.Background(), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "non risponde") {
		t.Fatalf("blocco senza risposta: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("la radio simulata ha visto una richiesta fuori sequenza: %v", err)
	}
	if e.reads != 30 {
		t.Fatalf("blocchi letti %d", e.reads)
	}
	// scrittura rifiutata dalla radio
	e, _ = run(func(e *rt83Emu) { e.refuse = 5 })
	if _, err := f.Upload(context.Background(), m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non ha confermato il blocco") {
		t.Fatalf("rifiuto: %v", err)
	}
	if e.writes != 5 {
		t.Fatalf("blocchi scritti %d", e.writes)
	}
	// una memoria non letta da una radio non si scrive (la porta non si apre nemmeno)
	old := openPortFunc
	openPortFunc = func(string, int) (Port, error) { t.Fatal("porta aperta"); return nil, nil }
	blank := make([]byte, rt83Size)
	if err := f.Set(m, blank, 0, &Chan{Rx: 433500000, Tx: 433500000}); err != nil {
		t.Fatal(err)
	}
	_, err := f.Upload(context.Background(), m, "COM7", blank, noProg)
	openPortFunc = old
	if err == nil || !strings.Contains(err.Error(), "non è stata letta da una radio") {
		t.Fatalf("memoria vuota: %v", err)
	}
	wrong := rt83SynthImage()
	if err := f.Set(m, wrong, 3, &Chan{Rx: 145500000, Tx: 145500000, Narrow: true}); err != nil {
		t.Fatal(err)
	}
	openPortFunc = func(string, int) (Port, error) { t.Fatal("porta aperta"); return nil, nil }
	_, err = f.Upload(context.Background(), m, "COM7", wrong, noProg)
	openPortFunc = old
	if err == nil || !strings.Contains(err.Error(), "canale 4: ") {
		t.Fatalf("canale fuori gamma: %v", err)
	}
	if _, err := f.Upload(context.Background(), m, "COM7", base[:100], noProg); err == nil {
		t.Fatal("memoria corta accettata")
	}
	// interruzione
	ctx, cancel := context.WithCancel(context.Background())
	_, _ = run(func(e *rt83Emu) {})
	n := 0
	_, _, err = f.Download(ctx, m, "COM7", func(done, total int, msg string) {
		if n++; n == 20 {
			cancel()
		}
	})
	if err != errCancelled {
		t.Fatalf("interruzione: %v", err)
	}
}

// controprova con i file di fabbrica del programma del costruttore (non sono nel
// repository): RT83_DAT=<cartella con def.dat, def2.dat, 134def.dat, 260def.dat,
// 350def.dat, 480def.dat>
func TestRT83Fabbrica488(t *testing.T) {
	dir := os.Getenv("RT83_DAT")
	if dir == "" {
		t.Skip("RT83_DAT non impostata")
	}
	m := genByID["rt-rt83"]
	f := rt83Fam{}
	for name, rng := range map[string]byte{"def.dat": 0, "def2.dat": 0, "134def.dat": 3, "260def.dat": 2, "350def.dat": 4, "480def.dat": 1} {
		d, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if len(d) != 48+rt83Size || !bytes.HasPrefix(d, []byte("HR HRC5000 PROGRAM DATA")) {
			t.Fatalf("%s: %d byte", name, len(d))
		}
		img := d[48:]
		if img[rt83RangeAt] != rng || rt83ZoneCount(img) != 3 {
			t.Fatalf("%s: gamma %d, zone %d", name, img[rt83RangeAt], rt83ZoneCount(img))
		}
		n := 0
		for i := 0; i < m.Slots; i++ {
			c := f.Get(m, img, i)
			if (c != nil) != (i < 48) {
				t.Fatalf("%s: posizione %d", name, i+1)
			}
			if c == nil {
				continue
			}
			n++
			dig := i/16 != 1
			pre := map[bool]string{true: "DigCH-", false: "AnaCH-"}[dig]
			if c.Dig != dig || c.Name != fmt.Sprintf("%s%d", pre, i%16+1) || c.Power != 0 || c.TxOff || c.RxTone != "" || c.TxTone != "" || !c.Narrow || c.Rx != c.Tx {
				t.Fatalf("%s: posizione %d: %+v", name, i+1, c)
			}
			if rng != 3 {
				if w := int64(401025000 + (i%16)*1000000 + (i/32)*30000000); c.Rx != w {
					t.Fatalf("%s: posizione %d: %d Hz, attesi %d", name, i+1, c.Rx, w)
				}
			} else if c.Rx != 173999500 {
				t.Fatalf("%s: posizione %d: %d Hz", name, i+1, c.Rx)
			}
			// i file delle altre gamme hanno frequenze fuori dalla gamma che dichiarano
			// (o sul bordo): si riscrivono solo i canali dei file 400-470 e 400-480
			if rng <= 1 {
				cp := append([]byte{}, img...)
				if err := f.Set(m, cp, i, c); err != nil {
					t.Fatalf("%s: posizione %d: %v", name, i+1, err)
				}
				if !bytes.Equal(cp, img) {
					t.Fatalf("%s: posizione %d: la riscrittura cambia la memoria", name, i+1)
				}
			}
		}
		if n != 48 {
			t.Fatalf("%s: %d canali", name, n)
		}
	}
}

// impostazioni: valori dei file di fabbrica (byte 69 = 03, 70 = 10; VOX 4,
// squelch 5, TOT 6), ogni scelta scritta e riletta, niente fuori dai bit della voce
func TestRT83Impostazioni488(t *testing.T) {
	const id = "rt-rt83"
	img := rt83SynthImage()
	img[69], img[70] = 0x03, 10
	copy(img[13764:], []byte{4, 5, 6})
	if !settingsAvailable(id) || settingsFor(id, make([]byte, rt83Size)) != nil {
		t.Fatal("impostazioni non dichiarate, o offerte per una memoria non letta da una radio")
	}
	tb := settingsFor(id, img)
	if tb == nil || len(tb.Settings) < 8 {
		t.Fatalf("tabella delle impostazioni %v", tb)
	}
	fab := map[string]struct {
		val  string
		off  int
		mask byte
		n    int
	}{
		"squelch": {"5", 13765, 0xFF, 10}, "voxlevel": {"3", 13764, 0xFF, 9}, "tot": {"6", 13766, 0xFF, 18},
		"save": {"true", 69, 0x01, 2}, "savedelay": {"0", 70, 0xFF, 51}, "backlight": {"false", 69, 0x04, 2},
		"keylock": {"false", 69, 0x08, 2}, "lang": {"0", 69, 0x10, 2},
	}
	used := map[int]byte{}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		w, ok := fab[d.Key]
		if !ok {
			continue // voci della 4.89: rt83_489_test.go
		}
		if used[w.off]&w.mask != 0 {
			t.Errorf("%s: bit già usati da un'altra voce", d.Key)
		}
		used[w.off] |= w.mask
		if got, err := readSetting(d, img); err != nil || got != w.val {
			t.Errorf("%s: valore di fabbrica %q (%v), atteso %q", d.Key, got, err, w.val)
		}
		if d.Type == "list" && len(d.Options) != w.n {
			t.Errorf("%s: %d scelte, attese %d", d.Key, len(d.Options), w.n)
		}
		vals := []string{"true", "false"}
		if d.Type == "list" {
			vals = d.Options
		}
		for _, v := range vals {
			mod := append([]byte{}, img...)
			if err := writeSetting(d, mod, v); err != nil {
				t.Fatalf("%s = %s: %v", d.Key, v, err)
			}
			if got, _ := readSetting(d, mod); got != v {
				t.Errorf("%s: scritto %s, riletto %s", d.Key, v, got)
			}
			mod[w.off] = mod[w.off]&^w.mask | img[w.off]&w.mask
			if !bytes.Equal(mod, img) {
				t.Errorf("%s = %s: cambiati byte fuori dai bit della voce", d.Key, v)
			}
		}
	}
	if used[69] != 0x1D { // il bit 1 (GPS, nascosto dal programma del costruttore) non è di nessuna voce
		t.Errorf("bit del byte 69: %02X", used[69])
	}
	// i valori scritti: TOT 510 s = 17, ritardo 60 s = 60, inglese = bit 4
	mod := append([]byte{}, img...)
	for k, v := range map[string]string{"tot": "17", "savedelay": "50", "lang": "1", "voxlevel": "8"} {
		for i := range tb.Settings {
			if d := &tb.Settings[i]; d.Key == k {
				if err := writeSetting(d, mod, v); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if mod[13766] != 17 || mod[70] != 60 || mod[69] != 0x13 || mod[13764] != 9 {
		t.Fatalf("byte scritti: %d %d %02X %d", mod[13766], mod[70], mod[69], mod[13764])
	}
	last := tb.Settings[2].ItOpts
	if last[0] != "Spento" || last[1] != "30 s" || last[17] != "510 s" {
		t.Fatalf("elenco del TOT %q", last)
	}
}

// dal programma, come dall'interfaccia: lettura via cavo, impostazioni, nomi delle
// zone, copia di un ponte adattato, scrittura con copia di sicurezza e verifica
func TestRT83API488(t *testing.T) {
	rt83Fast(t)
	fw := verifyFirstWait
	verifyFirstWait = 10 * time.Millisecond
	defer func() { verifyFirstWait = fw }()
	const id = "rt-rt83"
	m := genByID[id]
	c := newAPIClient(t)
	base := rt83SynthImage()
	base[69], base[70] = 0x03, 10
	copy(base[13764:], []byte{4, 5, 6})
	emu := rt83Fam{}.emu(m, base).(*rt83Emu)
	emu.echo = true
	rt83Port(t, emu)
	c.must("cable/start", map[string]interface{}{"op": "read", "radio": id, "port": "COM7"})
	st, _ := c.wait("")
	if st["state"] != "done" {
		t.Fatalf("lettura: %v", st["error"])
	}
	rd := chansFrom(t, st["result"].(map[string]interface{})["radio"].(map[string]interface{})["channels"])
	if len(rd) != 1024 || rd[0] == nil || rd[0].Name != "DigCH-1" || rd[18] == nil || rd[18].RxTone != "88.5" || rd[2] != nil {
		t.Fatalf("canali letti: %d %+v %+v", len(rd), rd[0], rd[18])
	}
	// impostazioni
	s := c.must("radio/settings", map[string]string{"kind": id})
	if s["available"] != true {
		t.Fatalf("impostazioni: %v", s)
	}
	c.must("radio/settings/set", map[string]interface{}{"kind": id, "values": map[string]string{"squelch": "7", "keylock": "true"}})
	// nomi delle zone
	z := c.must("radio/zonenames", map[string]interface{}{"kind": id})
	if z["available"] != true {
		t.Fatalf("zone: %v", z)
	}
	c.must("radio/zonenames", map[string]interface{}{"kind": id, "set": true, "names": []string{"Roma", "??????"}})
	// un ponte dell'Archivio adattato alla radio: non deve essere rifiutato
	rep := &Report{}
	ad := genAdapt(&Chan{Rx: 430012500, Tx: 431612500, TxTone: "88.5", Name: "R1 Monte Cavo", Narrow: true}, m, "ponte", rep)
	if ad == nil {
		t.Fatalf("ponte rifiutato: %v", rep.Warnings)
	}
	rd[5] = ad
	rd[1] = nil
	c.must("cable/start", map[string]interface{}{"op": "write", "radio": id, "port": "COM7", "channels": rd, "backup": true, "verify": true})
	st, _ = c.wait("")
	if st["state"] != "done" {
		t.Fatalf("scrittura: %v", st["error"])
	}
	res := st["result"].(map[string]interface{})
	if res["verified"] != true || res["backup"] == nil {
		t.Fatalf("scrittura: %v / note %v", res, st["notes"])
	}
	got := emu.image()
	if g := m.Fam.Get(m, got, 5); g == nil || g.Name != "R1MonteCav" || g.Tx != 431612500 || g.TxTone != "88.5" {
		t.Fatalf("radio simulata: canale 6 %+v", g)
	}
	if m.Fam.Get(m, got, 1) != nil || m.Fam.Get(m, got, 0) == nil || m.Fam.Get(m, got, 18) == nil {
		t.Fatal("radio simulata: canali")
	}
	if got[13765] != 7 || got[69] != 0x0B || string(got[rt83ZoneOff:rt83ZoneOff+5]) != "Roma\x00" || got[rt83ZoneOff+rt83ZoneRec] != 0xC7 {
		t.Fatalf("radio simulata: squelch %d, byte 69 %02X", got[13765], got[69])
	}
	// tutto il resto della memoria è rimasto quello della radio
	want := append([]byte{}, base...)
	want[13765], want[69] = 7, 0x0B
	for _, r := range [][2]int{{0, rt83ZoneOff}, {rt83ZoneOff + 64*rt83ZoneRec, rt83SupOff}, {rt83SupOff + 4096, rt83GpsOff},
		{rt83GpsOff + 2048, rt83MixOff}, {rt83MixOff + 5120, rt83Size}} {
		if !bytes.Equal(got[r[0]:r[1]], want[r[0]:r[1]]) {
			t.Fatalf("scritto fuori da zone e canali: %d-%d", r[0], r[1])
		}
	}
}
