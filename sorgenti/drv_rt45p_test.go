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
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 4.82: Retevis RT45P, canali
func TestRT45P482(t *testing.T) {
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	base := f.blankImg(m)
	if !f.Match(m, base) || f.Match(m, base[:100]) || m.Slots != 31 {
		t.Error("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0:  {Rx: 446006250, Tx: 446006250, TxTone: "114.8", RxTone: "114.8", Narrow: true, Power: 2},
		8:  {Rx: 446106250, Tx: 446106250, TxTone: "D026N", RxTone: "D754I", Narrow: true, Power: 2},
		9:  {Rx: 462562500, Tx: 462562500, Power: 0},
		30: {Rx: 467712500, Tx: 467712500, TxOff: true, TxTone: "254.1", Power: 0},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	if f.Get(m, base, 1) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	// canale 1 come nel file di fabbrica europeo: 446,00625 MHz, 114,8 Hz,
	// potenza bassa e banda stretta (0x50); gli altri due byte delle opzioni
	// sono quelli di un canale nuovo
	want := append([]byte{0x31, 0x8D, 0xA8, 0x02, 0x31, 0x8D, 0xA8, 0x02, 0x7C, 0x04, 0x7C, 0x04, 0x50, 0x04, 0x06}, "      "...)
	if raw := f.rec(0).Raw(base); !bytes.Equal(raw, want) {
		t.Errorf("canale 1: % X", raw)
	}
	// canale 9: ricezione D754I = 0x1EC con il bit 14 della parola di trasmissione; trasmissione D026N = 0x016
	if raw := f.rec(8).Raw(base); raw[8] != 0xEC || raw[9] != 0x01 || raw[10] != 0x16 || raw[11] != 0x40 {
		t.Errorf("canale 9: % X", raw)
	}
	// canale 31 senza trasmissione
	if raw := f.rec(30).Raw(base); !bytes.Equal(raw[4:8], []byte{0xFF, 0xFF, 0xFF, 0xFF}) || raw[12] != 0x00 {
		t.Errorf("canale 31: % X", raw)
	}
	// mappa dei canali in uso: 1, 9, 10, 31
	if !bytes.Equal(base[0x2A0:0x2A4], []byte{0x01, 0x03, 0x00, 0x40}) {
		t.Errorf("mappa % X", base[0x2A0:0x2A4])
	}
	// una potenza «bassa» con un valore fuori elenco resta com'è; il resto
	// delle opzioni di un canale esistente non cambia
	out := append([]byte{}, base...)
	r := f.rec(0)
	raw := r.Raw(out)
	raw[12], raw[13], raw[14] = 0x9B, 0xE3, 0x53
	r.SetRaw(out, raw)
	c := f.Get(m, out, 0)
	if c == nil || c.Power != 2 || !c.Narrow {
		t.Fatalf("canale con opzioni particolari: %+v", c)
	}
	if err := f.Set(m, out, 0, c); err != nil {
		t.Fatal(err)
	}
	if got := r.Raw(out); got[12] != 0x9B || got[13] != 0xE3 || got[14] != 0x53 {
		t.Errorf("opzioni cambiate: % X", got[12:15])
	}
	c.Power, c.Narrow = 0, false
	if err := f.Set(m, out, 0, c); err != nil {
		t.Fatal(err)
	}
	if got := r.Raw(out); got[12] != 0x0B {
		t.Errorf("potenza alta e banda larga: %02X", got[12])
	}
	// cancellazione: solo il bit
	if err := f.Set(m, out, 8, nil); err != nil || f.Get(m, out, 8) != nil || !bytes.Equal(f.rec(8).Raw(out), f.rec(8).Raw(base)) {
		t.Error("cancellazione")
	}
	// spostamento con Rec / PutRec
	f.PutRec(m, out, 20, f.Rec(m, base, 8))
	if a, b := f.Get(m, out, 20), f.Get(m, base, 8); a == nil || *a != *b {
		t.Errorf("spostamento: %+v", a)
	}
	for _, bad := range []*Chan{{Rx: 446006255, Tx: 446006255}, {Rx: 446006250, Tx: 446006250, TxTone: "30.0"}} {
		if err := f.Set(m, out, 21, bad); err == nil {
			t.Errorf("accettato %+v", bad)
		}
	}
	// fuori dai 31 canali e dalla mappa non cambia niente (anche il posto del
	// trentaduesimo record resta com'è)
	ref := f.blankImg(m) // 4.83: la memoria vuota ha i limiti di frequenza a 0x2F0
	for a := range base {
		if in := a < 31*21 || (a >= 0x2A0 && a < 0x2A4); !in && (base[a] != ref[a] || out[a] != ref[a]) {
			t.Fatalf("byte 0x%04X cambiato", a)
		}
	}
}

// via cavo con la radio simulata: lettura, scrittura (solo fino a 0x2FF),
// password, somma sbagliata, blocco non confermato, modello sbagliato
func TestRT45PCable482(t *testing.T) {
	old := rt45pWait
	rt45pWait = 300 * time.Millisecond
	defer func() { rt45pWait = old }()
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	base := f.blankImg(m)
	for a := 0x2C0; a < rt45pSize; a++ { // impostazioni, limiti e dati di fabbrica riconoscibili
		base[a] = byte(a*7 + 3)
	}
	if err := f.Set(m, base, 0, &Chan{Rx: 446006250, Tx: 446006250, TxTone: "114.8", RxTone: "114.8", Narrow: true, Power: 2}); err != nil {
		t.Fatal(err)
	}
	// un canale con byte FD, FE e FF nei dati: i pacchetti sono a lunghezza fissa
	copy(base[21*5:], []byte{0xFD, 0xFE, 0xFD, 0x02, 0xFE, 0xFD, 0xFF, 0x02})
	bg := context.Background()
	e := f.emu(m, base).(*rt45pEmu)
	emuRun(e, func() {
		got, note, err := f.Download(bg, m, "COM7", noProg)
		if err != nil || note != "" || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		if e.read != 32 || !e.ended {
			t.Errorf("blocchi letti %d, fine %v", e.read, e.ended)
		}
		// scrittura: i canali cambiano, da 0x300 in su la radio non riceve niente
		mod := append([]byte{}, got...)
		if err := f.Set(m, mod, 3, &Chan{Rx: 446043750, Tx: 446043750, Narrow: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
		for a := 0x300; a < rt45pSize; a++ {
			mod[a] ^= 0x55
		}
		if _, err := f.Upload(bg, m, "COM7", mod, noProg); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
		now := e.image()
		if e.wrote != 24 || !bytes.Equal(now[:0x300], mod[:0x300]) || !bytes.Equal(now[0x300:], base[0x300:]) {
			t.Errorf("blocchi scritti %d; parte bassa uguale %v, dati di fabbrica intatti %v", e.wrote, bytes.Equal(now[:0x300], mod[:0x300]), bytes.Equal(now[0x300:], base[0x300:]))
		}
		if _, err := f.Upload(bg, m, "COM7", got[:100], noProg); err == nil {
			t.Error("scritta un'immagine corta")
		}
	})
	e = f.emu(m, base).(*rt45pEmu)
	e.badSum = 5
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "somma di controllo errata nel blocco 0x0080") {
			t.Errorf("somma sbagliata: %v", err)
		}
	})
	e = f.emu(m, base).(*rt45pEmu)
	e.mute = 3
	emuRun(e, func() {
		if _, err := f.Upload(bg, m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non ha confermato il blocco 0x0040") {
			t.Errorf("blocco non confermato: %v", err)
		}
	})
	e = f.emu(m, base).(*rt45pEmu)
	e.pw = []byte{0x00, 0x12, 0xAB, 0xCD}
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "scrivila nella finestra") {
			t.Errorf("password mancante: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "999"), m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non è quella della radio") {
			t.Errorf("password sbagliata: %v", err)
		}
		if e.wrote != 0 {
			t.Error("scritto con la password sbagliata")
		}
		if _, _, err := f.Download(withProgPw(bg, "12G4"), m, "COM7", noProg); err == nil {
			t.Error("accettata una password non esadecimale")
		}
		got, _, err := f.Download(withProgPw(bg, "12abcd"), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Errorf("lettura con la password: %v", err)
		}
	})
	if d := m.def(); d.ProgPw != 8 {
		t.Error("casella della password nella finestra del cavo")
	}
	// una RA89G (sigla «RA89», pacchetti in codice) e una RB86 non rispondono a questo saluto
	for _, id := range []string{"rt-ra89g", "rt-rb86"} {
		o := genByID[id]
		var oe genEmu
		switch of := o.Fam.(type) {
		case ra89gFam:
			oe = of.emu(o, nil)
		case rb86Fam:
			oe = of.emu(o, nil)
		}
		emuRun(oe, func() {
			if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil {
				t.Errorf("letta una %s con la scheda RT45P", o.Model)
			}
		})
	}
}

// TestRT45PFabbrica482: i file di fabbrica del programma del costruttore
// (RT45P_ICF_EU e RT45P_ICF_US = percorsi dei DefaulFile.icf; non sono nel
// pacchetto) letti come memoria devono dare i canali giusti e riscriversi uguali.
func TestRT45PFabbrica482(t *testing.T) {
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	for env, want := range map[string]struct {
		n           int
		first, last int64
		tone        string
	}{"RT45P_ICF_EU": {16, 446006250, 446193750, "114.8"}, "RT45P_ICF_US": {22, 462562500, 462725000, "67.0"}} {
		p := os.Getenv(env)
		if p == "" {
			t.Skip("servono RT45P_ICF_EU e RT45P_ICF_US")
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		img := bytes.Repeat([]byte{0xFF}, rt45pSize)
		lines := strings.FieldsFunc(string(raw), func(r rune) bool { return r == '\r' || r == '\n' })
		for _, l := range lines[3:] {
			if len(l) < 6 {
				continue
			}
			a, e1 := strconv.ParseUint(l[:4], 16, 32)
			n, e2 := strconv.ParseUint(l[4:6], 16, 32)
			if e1 != nil || e2 != nil || len(l) < 6+2*int(n) || int(a)+int(n) > len(img) {
				continue
			}
			for k := 0; k < int(n); k++ {
				v, _ := strconv.ParseUint(l[6+2*k:8+2*k], 16, 8)
				img[int(a)+k] = byte(v)
			}
		}
		n := 0
		var first, last *Chan
		for i := 0; i < m.Slots; i++ {
			c := f.Get(m, img, i)
			if c == nil {
				continue
			}
			n++
			if first == nil {
				first = c
			}
			last = c
			if !m.inBands(c.Rx) || c.Rx != c.Tx || !c.Narrow || c.TxTone == "" || c.TxTone != c.RxTone {
				t.Errorf("%s canale %d: %+v", env, i+1, c)
			}
			out := append([]byte{}, img...)
			if err := f.Set(m, out, i, c); err != nil || !bytes.Equal(out, img) {
				t.Errorf("%s canale %d: riscritto diverso (%v)", env, i+1, err)
			}
		}
		if n != want.n || first == nil || first.Rx != want.first || last.Rx != want.last || first.TxTone != want.tone {
			t.Errorf("%s: %d canali, primo %+v, ultimo %+v", env, n, first, last)
		}
	}
}
