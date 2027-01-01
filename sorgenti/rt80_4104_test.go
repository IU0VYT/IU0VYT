// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

// 4.104: Retevis RT80 in sola lettura. Vettori scritti a mano dalle schede dei
// fatti e dialogo completo con la radio simulata.

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func rt80WithEmu(t *testing.T, e *rt80Emu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		if baud != 38400 {
			t.Errorf("velocità %d", baud)
		}
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

// comandi calcolati a mano (XOR compreso) dalle posizioni della scheda
func TestRT80Comandi4104(t *testing.T) {
	for _, v := range []struct {
		what string
		got  []byte
		want string
	}{
		{"key 81", rt80KeyCmd(0x81), "6b657981ffffffffffffffffffffffffffffF6"},
		{"read dei dati dell'apparato", rt80ReadCmd(0x08070010, 128, 2), "7265616410008000000002" + "0708" + "ffffffffff" + "70"},
		{"map r della password", rt80MapCmd(10, 'r', 16), "6d61700a007210000000ffffffffffffffff14"},
		{"map r dei canali", rt80MapCmd(1, 'r', 30129), "6d6170010072b1750000ffffffffffffffffcb"},
		{"map s", rt80MapCmd(0, 's', 0), "6d6170000073" + "00000000" + "ffffffffffffffff" + "0f"},
		{"map e", rt80MapCmd(0, 'e', 0), "6d6170000065" + "00000000" + "ffffffffffffffff" + "19"},
	} {
		w, err := hex.DecodeString(v.want)
		if err != nil || len(w) != 19 {
			t.Fatalf("%s: vettore sbagliato (%v, %d byte)", v.what, err, len(w))
		}
		if !bytes.Equal(v.got, w) {
			t.Errorf("%s:\n  avuto  % X\n  atteso % X", v.what, v.got, w)
		}
	}
	// tabella delle sezioni: 27 voci, 83 860 byte (83 908 meno le due sezioni di sola scrittura, 32 e 16)
	if len(rt80Secs) != 27 || rt80SecTotal() != 83860 {
		t.Fatalf("sezioni %d, byte %d", len(rt80Secs), rt80SecTotal())
	}
	seen := map[int]bool{}
	for _, s := range rt80Secs {
		if seen[s[0]] || s[0] == 160 || s[0] == 0 {
			t.Errorf("sezione %d doppia o da non leggere", s[0])
		}
		seen[s[0]] = true
	}
}

func TestRT80Versione4104(t *testing.T) {
	mk := func(s string) []byte { return append(make([]byte, 12), s...) }
	for s, want := range map[string]string{
		"LD.V1.03.001":         "03",
		"A.B.03.C\x00.9.9":     "03",
		"V1.03.001":            "", // solo due punti: il programma del costruttore non lo accetta
		"LD.V1.02.001":         "02",
		"":                     "",
		"X.Y.ZZZZZZZZZZZZ.03.": "", // il terzo punto è oltre i 16 caratteri guardati
	} {
		if got := rt80Version(mk(s)); got != want {
			t.Errorf("%q: %q, atteso %q", s, got, want)
		}
	}
	if rt80Version(make([]byte, 5)) != "" {
		t.Error("risposta corta accettata")
	}
}

func TestRT80Canale4104(t *testing.T) {
	// parole dei toni calcolate a mano: 88,5 Hz = 885 = 375h con il tipo 1 → 1375h;
	// DCS 023 = 19 = 13h con il tipo 2 → 2013h; DCS 754 = 492 = 1ECh con il tipo 3 → 31ECh
	for w, want := range map[uint16]string{0x0000: "", 0x1375: "88.5", 0x2013: "D023N", 0x31EC: "D754I", 0x1000: "", 0x2000: "", 0x0375: ""} {
		if got := rt80Tone(w); got != want {
			t.Errorf("tono %04X: %q, atteso %q", w, got, want)
		}
	}
	m := genByID["rt-rt80"]
	e := newRT80Emu(rt80EmuFactory())
	img := e.image()
	if len(img) != 16+128+83860 || !m.Fam.Match(m, img) {
		t.Fatalf("immagine di %d byte non riconosciuta", len(img))
	}
	want := map[int]Chan{
		0:   {Name: "PONTE UNO", Rx: 430100000, Tx: 431700000, TxTone: "88.5"},
		1:   {Name: "DIRETTA", Rx: 433500000, Tx: 433500000, RxTone: "D023N", TxTone: "D754I"},
		2:   {Rx: 446006250, Tx: 446006250},
		5:   {Name: "SEDICI CARATTERI", Rx: 438000000, Tx: 430400000, RxTone: "125.5"},
		999: {Name: "ULTIMO", Rx: 479987500, Tx: 479987500},
	}
	n := 0
	for i := 0; i < m.Slots; i++ {
		c := m.Fam.Get(m, img, i)
		w, ok := want[i]
		if (c != nil) != ok {
			t.Fatalf("canale %d: presente %v, atteso %v", i+1, c != nil, ok)
		}
		if c == nil {
			continue
		}
		n++
		if *c != w {
			t.Errorf("canale %d: %+v\n  atteso %+v", i+1, *c, w)
		}
	}
	if n != 5 {
		t.Fatalf("canali %d", n)
	}
	// la scheda è in sola lettura: nessuna modifica, ma riscrivere un canale com'è non è un errore
	before := append([]byte{}, img...)
	c := m.Fam.Get(m, img, 1)
	if err := m.Fam.Set(m, img, 1, c); err != nil {
		t.Errorf("canale uguale rifiutato: %v", err)
	}
	c.Name = "ALTRO"
	for k, err := range []error{m.Fam.Set(m, img, 1, c), m.Fam.Set(m, img, 1, nil), m.Fam.Set(m, img, 3, c)} {
		if err == nil || !strings.Contains(err.Error(), "sola lettura") {
			t.Errorf("modifica %d: %v", k, err)
		}
	}
	if !bytes.Equal(img, before) {
		t.Fatal("immagine cambiata da una scheda in sola lettura")
	}
	// file di un'altra radio o tagliati
	if m.Fam.Match(m, img[:len(img)-1]) || m.Fam.Match(m, append([]byte("XX"), img[2:]...)) || m.Fam.Get(m, img[:100], 0) != nil {
		t.Error("file non nostro accettato")
	}
}

func TestRT80Dialogo4104(t *testing.T) {
	m := genByID["rt-rt80"]
	e := newRT80Emu(rt80EmuFactory())
	defer rt80WithEmu(t, e)()
	img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img, e.image()) {
		t.Fatal("lettura diversa dalla memoria della radio")
	}
	// ordine dei comandi, scritto a mano dalla scheda
	want := []string{"key 81", "read 08070010 128 modo 2", "key 81", "map r 10 16", "map s 0 0"}
	for _, s := range [][2]int{{12, 136}, {34, 4}, {1, 30129}, {35, 4}, {11, 292}, {37, 4}, {36, 4}, {38, 4}, {72, 24}, {39, 33},
		{48, 772}, {68, 652}, {73, 41}, {74, 68}, {144, 139}, {32, 4}, {33, 4}, {5, 2088}, {2, 64}, {4, 20}, {3, 16}, {6, 16},
		{9, 272}, {10, 16}, {76, 48}, {56, 32006}, {8, 17000}} {
		want = append(want, fmt.Sprintf("map r %d %d", s[0], s[1]))
	}
	want = append(want, "map e 0 0")
	if strings.Join(e.log, "|") != strings.Join(want, "|") {
		t.Errorf("comandi:\n  avuti  %v\n  attesi %v", e.log, want)
	}
	if len(e.vietati) != 0 {
		t.Fatalf("comandi vietati: %v", e.vietati)
	}
	// la scrittura si ferma senza aprire la porta
	n := len(e.log)
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err == nil || !strings.Contains(err.Error(), "sola lettura") {
		t.Errorf("scrittura: %v", err)
	}
	if len(e.log) != n || !bytes.Equal(img, e.image()) {
		t.Fatal("la scrittura ha parlato con la radio")
	}
}

func TestRT80Rifiuti4104(t *testing.T) {
	m := genByID["rt-rt80"]
	run := func(e *rt80Emu) error {
		defer rt80WithEmu(t, e)()
		img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
		if err == nil && img == nil {
			t.Fatal("nessun errore e nessuna immagine")
		}
		if len(e.vietati) != 0 {
			t.Fatalf("comandi vietati: %v", e.vietati)
		}
		return err
	}
	// versione dei dati diversa: niente lettura delle sezioni
	e := newRT80Emu(rt80EmuFactory())
	e.ver = "LD.V1.02.001"
	if err := run(e); err == nil || !strings.Contains(err.Error(), "«02» invece di «03»") {
		t.Errorf("versione 02: %v", err)
	}
	for _, c := range e.log {
		if strings.HasPrefix(c, "map") {
			t.Errorf("con la versione sbagliata è partito %q", c)
		}
	}
	// radio muta
	e = newRT80Emu(rt80EmuFactory())
	e.mute = true
	if testing.Short() {
		t.Skip("prove con le attese saltate")
	}
	if err := run(e); err == nil || !strings.Contains(err.Error(), "non risponde") {
		t.Errorf("radio muta: %v", err)
	}
	// tabella dei canali che non torna
	e = newRT80Emu(rt80EmuFactory())
	e.secs[1][0]++ // un canale dichiarato in più
	if err := run(e); err == nil || !strings.Contains(err.Error(), "struttura") {
		t.Errorf("canali dichiarati: %v", err)
	}
	e = newRT80Emu(rt80EmuFactory())
	copy(e.secs[1][129+30*5:], []byte{1, 0, 0, 0}) // canale 6 a 1 Hz
	if err := run(e); err == nil || !strings.Contains(err.Error(), "canale 6") {
		t.Errorf("frequenza impossibile: %v", err)
	}
	// memoria senza canali: va bene
	if err := run(newRT80Emu(nil)); err != nil {
		t.Errorf("radio senza canali: %v", err)
	}
}
