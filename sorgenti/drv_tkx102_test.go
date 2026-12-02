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
	chirpFamilyImage["main.tkx102Fam"] = "Kenwood_TK-8102.img"
	for _, m := range genModels {
		if o, ok := m.Opt.(*tkx102Opt); ok && m.ID != "kw-tk8102" {
			code := o.code
			chirpImagePatch[m.ID] = func(b []byte) { copy(b[tkx102Model:], code) }
		}
	}
}

func TestTKx102Cable451(t *testing.T) {
	old := tkx102Wait
	tkx102Wait = 300 * time.Millisecond
	defer func() { tkx102Wait = old }()
	m, other := genByID["kw-tk7108"], genByID["kw-tk8108"]
	f := m.Fam.(tkx102Fam)
	e := f.emu(m, nil).(*tkx102Emu)
	base := e.image()
	if !f.Match(m, base) || f.Match(other, base) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0: {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 0},
		3: {Rx: 160000000, Tx: 160000000, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2},
		7: {Rx: 173987500, Tx: 169400000, RxTone: "67.0", TxTone: "254.1", Scan: true, Power: 0},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	// in un canale nuovo i bit che CHIRP non tocca restano a 1, e i due byte finali valgono 07 22
	if r := f.rec(3).Raw(base); r[14] != 0x07 || r[15] != 0x22 || r[12]&0x04 == 0 {
		t.Errorf("canale nuovo: % X", r)
	}
	if f.Get(m, base, 1) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	e2 := f.emu(m, base).(*tkx102Emu)
	emuRun(e2, func() {
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		want := append([]byte{}, got...)
		f.Set(m, want, 0, nil)
		f.Set(m, want, 5, &Chan{Rx: 155500000, Tx: 155500000, Scan: true})
		if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
		// la chiusura ('E') non ha conferma: la radio simulata la riceve dopo che la scrittura è già tornata
		wrote, ended := 0, false
		for k := 0; k < 200 && !ended; k++ {
			e2.mu.Lock()
			wrote, ended = e2.wrote, e2.ended
			e2.mu.Unlock()
			if !ended {
				time.Sleep(5 * time.Millisecond)
			}
		}
		if !bytes.Equal(e2.image(), want) || wrote != tkx102Mem/tkx102Block || !ended {
			t.Fatalf("memoria della radio diversa (%d blocchi scritti, chiusura %v)", wrote, ended)
		}
		// scheda sbagliata: la radio non viene letta e il messaggio dice chi è
		if _, _, err := other.Fam.Download(context.Background(), other, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "TK-7108") {
			t.Errorf("letta con la scheda sbagliata: %v", err)
		}
		if _, err := other.Fam.Upload(context.Background(), other, "COM7", want, noProg); err == nil {
			t.Error("immagine di un altro modello accettata")
		}
	})
}
