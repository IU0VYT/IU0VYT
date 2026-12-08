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
	"testing"
)

// come per la ID-5100: il salto «P» vale «escluso dalla scansione»
func (ic2730Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) {
	if c.Skip == "P" {
		c.Scan = false
	}
}

// 4.54: Icom IC-2730A e IC-2730E (il confronto byte per byte con CHIRP è nelle
// prove TestChirp*; qui i casi che quelle non toccano, il cavo e «Identifica»)
func TestIcom2730x454(t *testing.T) {
	ctx := context.Background()
	nop := func(int, int, string) {}
	f := ic2730Fam{}
	a, e := genByID["ic-2730a"], genByID["ic-2730e"]
	if a == nil || e == nil || a.Baud != 9600 || e.Baud != 19200 || f.icom(a).qmodel || !f.icom(e).qmodel {
		t.Fatal("dati dei due modelli")
	}
	// un file senza indicazione del modello si apre come IC-2730A
	if !f.Match(a, make([]byte, 21312)) || f.Match(e, make([]byte, 21312)) || f.Match(a, make([]byte, 21311)) {
		t.Error("riconoscimento dell'immagine")
	}
	for _, m := range []*genModel{a, e} {
		img := loadImg(t, chirpImageFor(t, m))
		for i := 0; i < m.Slots; i++ {
			_ = f.Set(m, img, i, nil)
			if f.Get(m, img, i) != nil || f.mem().F("bank_info").I(i).F("bank").Int(img) != 0x1F {
				t.Fatalf("%s: canale %d non cancellato o rimasto in un banco", m.ID, i)
			}
		}
		chs := []*Chan{
			{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20"},
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0 a/b"},
			{Rx: 430012500, Tx: 431612500, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Narrow: true},
			{Rx: 433500000, Tx: 433500000, TxTone: "D754I", RxTone: "D754N", Scan: true, Name: "DCS"},
			{Rx: 433512500, Tx: 433512500, TxTone: "D023N", Scan: true, Name: "DCS-"},
			{Rx: 433525000, Tx: 433525000, TxTone: "100.0", RxTone: "D114I", Scan: true},
			{Rx: 433537500, Tx: 433537500, TxTone: "D114N", RxTone: "100.0", Scan: true},
			{Rx: 433550000, Tx: 433550000, TxTone: "67.0", RxTone: "254.1", Scan: true},
			{Rx: 118008333, Tx: 118008333, Scan: true, Name: "AIR833"},
			{Rx: 121500000, Tx: 121500000, Scan: true, Name: "AIR", Narrow: true},
			{Rx: 145612500, Tx: 145000000, Scan: true, Name: "6K25"},
		}
		for k, c := range chs {
			n := k * 90
			if err := f.Set(m, img, n, c); err != nil {
				t.Fatalf("%s canale %d: %v", m.ID, n, err)
			}
			if g := f.Get(m, img, n); g == nil || *g != *c {
				t.Fatalf("%s canale %d riletto diverso: %+v / %+v", m.ID, n, g, c)
			}
		}
		// banda aerea in AM (2 larga, 3 stretta), indicatori dei moltiplicatori
		if f.rec(720).F("mode").Int(img) != 2 || f.rec(810).F("mode").Int(img) != 3 || f.rec(0).F("mode").Int(img) != 0 {
			t.Errorf("%s: modo AM / FM", m.ID)
		}
		if fl := f.rec(720).F("freq_flags").Int(img); fl&0x10 == 0 {
			t.Errorf("%s: 8,33 kHz senza indicatore (%#x)", m.ID, fl)
		}
		if fl := f.rec(900).F("freq_flags").Int(img); fl != 0x09 || f.rec(900).F("offset").Int(img) != 98 {
			t.Errorf("%s: 6,25 kHz: indicatori %#x, scostamento %d", m.ID, fl, f.rec(900).F("offset").Int(img))
		}
		bad := []*Chan{
			{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
			{Rx: 145500100, Tx: 145500100},
			{Rx: 145500000, Tx: 145501000},
			{Rx: 145500000, Tx: 445500000},
		}
		before := append([]byte{}, img...)
		for _, c := range bad[:3] {
			if err := f.Set(m, img, 500, c); err == nil {
				t.Errorf("%s: canale non valido accettato: %+v", m.ID, c)
			}
		}
		if !bytes.Equal(before, img) {
			t.Errorf("%s: un canale rifiutato ha lasciato tracce", m.ID)
		}
		if !f.chirpInvalid(m, bad[3]) {
			t.Errorf("%s: scostamento oltre 70 MHz", m.ID)
		}
		// i modi dei toni che il programma non mostra restano; il salto «P» resta
		f.rec(90).F("tmode").SetInt(img, 6)
		icomSetBit(f.mem().F("pskip_flags"), img, 90, true)
		c := *chs[0]
		c.Scan, c.Name = false, "ALTRO"
		if err := f.Set(m, img, 90, &c); err != nil || f.rec(90).F("tmode").Int(img) != 6 || !icomBit(f.mem().F("pskip_flags"), img, 90) || icomBit(f.mem().F("skip_flags"), img, 90) {
			t.Errorf("%s: squelch rovesciato o salto «P» persi (%v)", m.ID, err)
		}
		// spostamento
		f.PutRec(m, img, 333, f.Rec(m, img, 180))
		if x, y := f.Get(m, img, 180), f.Get(m, img, 333); x == nil || y == nil || *x != *y {
			t.Errorf("%s: canale spostato diverso: %+v / %+v", m.ID, x, y)
		}
		// cavo
		emu := newIcomEmu(f.icom(m), img)
		icomRun(emu, func() {
			got, _, err := f.Download(ctx, m, "COM9", nop)
			if err != nil || !bytes.Equal(got, img) {
				t.Fatalf("%s: lettura: %v", m.ID, err)
			}
			mod := append([]byte{}, got...)
			if err := f.Set(m, mod, 1, chs[1]); err != nil {
				t.Fatal(err)
			}
			if _, err := f.Upload(ctx, m, "COM9", mod, nop); err != nil || !bytes.Equal(emu.image(), mod) {
				t.Fatalf("%s: scrittura: %v", m.ID, err)
			}
			if err := f.quick(ctx, m, "COM9"); err != nil {
				t.Errorf("%s: controllo breve: %v", m.ID, err)
			}
		})
	}
	// la IC-2730E non risponde alla richiesta comune (soli zeri)
	icomRun(newIcomEmu(f.icom(e), nil), func() {
		if _, _, err := f.Download(ctx, a, "COM9", nop); err == nil {
			t.Error("la IC-2730E simulata ha risposto alla richiesta della IC-2730A")
		}
	})
	// «Identifica»: la IC-2730E e la KG-WV50 dopo tutte le altre radio
	st := mustStore(t)
	app := newApp(st)
	identPortMu.Lock()
	plan := app.identPlan(&identReq{Port: "COM7"})
	identPortMu.Unlock()
	pos := map[string]int{}
	lastOther := -1
	for i, p := range plan {
		tail := false
		for _, m := range p.kinds {
			pos[m.ID] = i
			if _, ok := m.Fam.(interface{ identLast() }); ok && len(p.kinds) == 1 {
				tail = true
			}
			if m.Vendor == "Alinco" {
				tail = true
			}
		}
		if !tail && !p.k67 && !p.bt {
			for _, m := range p.kinds {
				if _, ok := m.Fam.(interface{ identLast() }); !ok {
					lastOther = i
				}
			}
		}
	}
	for _, id := range []string{"ic-2730e", "wx-kgwv50"} {
		if p, ok := pos[id]; !ok || p < lastOther {
			t.Errorf("%s: posto %d nel giro di «Identifica», l'ultima delle altre radio è al posto %d", id, p, lastOther)
		}
	}
	if pos["ic-2730a"] != pos["ic-2100h"] {
		t.Error("la IC-2730A non è nel gruppo delle Icom")
	}
}
