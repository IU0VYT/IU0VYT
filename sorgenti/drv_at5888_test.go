//go:build !windows

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func init() {
	chirpFamilyImage["main.at5888Fam"] = "AnyTone_5888UV.img"
	for _, id := range []string{"intek-hr2040", "pwx-db750x"} {
		name := at5888o(genByID[id]).ident
		chirpImagePatch[id] = func(b []byte) { copy(b[0x26:0x2D], name) }
	}
}

func TestAT5888Cable452(t *testing.T) {
	old := at5888Wait
	at5888Wait = 300 * time.Millisecond
	defer func() { at5888Wait = old }()
	m, other := genByID["polmar-db50m"], genByID["intek-hr2040"]
	f := m.Fam.(at5888Fam)
	e := f.emu(m, nil).(*at5888Emu)
	base := e.image()
	if !f.Match(m, base) || f.Match(other, base) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0:   {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 0, Name: "R0"},
		3:   {Rx: 433506250, Tx: 433506250, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2, Name: "abc-*#7"},
		4:   {Rx: 145212500, Tx: 435212500, RxTone: "62.5", TxTone: "254.1", Scan: true, Power: 1, Name: "X"},
		757: {Rx: 118000000, Tx: 118000000, TxOff: true, Scan: true, Power: 0, Name: "LAST"},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	if f.Get(m, base, 1) != nil || f.Get(m, base, 2) != nil || f.Get(m, base, 5) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	// canale 4 (indice 3) e 5 (indice 4) stanno in due byte diversi; 3 negli alti, 4 nei bassi
	if base[at5888Flags+1] != 0x1F || base[at5888Flags+2] != 0xF0 {
		t.Errorf("bit dei canali: % X", base[at5888Flags:at5888Flags+3])
	}
	// AM, salto prioritario e voci «extra» restano dopo una modifica
	r := f.rec(4)
	r.F("is_am").SetBool(base, true)
	r.F("compander").SetBool(base, true)
	r.F("tune_step").SetInt(base, 7)
	at5888SetFlag(base, 4, 2)
	c4 := *chs[4]
	c4.Name = "Y"
	if err := f.Set(m, base, 4, &c4); err != nil {
		t.Fatal(err)
	}
	if !r.F("is_am").Bool(base) || !r.F("compander").Bool(base) || r.F("tune_step").Int(base) != 7 || at5888Flag(base, 4) != 2 {
		t.Error("AM, compander, passo o salto prioritario persi")
	}
	if err := f.Set(m, base, 6, &Chan{Rx: 145000000, Tx: 145000000, TxTone: "D078N"}); err == nil {
		t.Error("DCS con una cifra 8 accettato")
	}
	e2 := f.emu(m, base).(*at5888Emu)
	emuRun(e2, func() {
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		// coppie in uso: 0-1, 2-3, 4-5, 756-757 → 4 coppie × 4 blocchi; il resto dei canali non si legge
		e2.mu.Lock()
		rd, ended := e2.read, e2.ended
		e2.mu.Unlock()
		if want := at5888Mem/at5888Block + (at5888Size-at5888MemEnd)/at5888Block + 16; rd != want || !ended {
			t.Fatalf("blocchi letti %d (attesi %d), chiusura %v", rd, want, ended)
		}
		want := append([]byte{}, got...)
		f.Set(m, want, 0, nil)
		f.Set(m, want, 100, &Chan{Rx: 155500000, Tx: 155500000, Scan: true})
		copy(want[0x00:], "NONSISCRIVE") // i primi 256 byte non vanno alla radio
		if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
		copy(want[0x00:], got[:0x100])
		// la coppia 0-1 resta in uso solo se uno dei due lo è: qui è vuota, i suoi blocchi non si scrivono
		copy(want[at5888Mem:at5888Mem+64], got[at5888Mem:at5888Mem+64])
		e2.mu.Lock()
		wr := e2.wrote
		e2.mu.Unlock()
		if !bytes.Equal(e2.image(), want) {
			t.Fatalf("memoria della radio diversa (%d blocchi scritti): %s", wr, diffRanges(want, e2.image()))
		}
		if _, _, err := other.Fam.Download(context.Background(), other, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "Polmar DB-50M") {
			t.Errorf("letta con la scheda sbagliata: %v", err)
		}
		if _, err := other.Fam.Upload(context.Background(), other, "COM7", want, noProg); err == nil {
			t.Error("immagine di un altro modello accettata")
		}
	})
}
