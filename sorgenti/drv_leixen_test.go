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
	chirpTestImage["lx-vv898e"] = "Leixen_VV-898S.img"
	chirpTestImage["lx-vv898s-2b"] = "Jetstream_JT270MH.img"
	chirpTestImage["lx-vv898e-2b"] = "Jetstream_JT270MH.img"
}

func TestLeixenCable452(t *testing.T) {
	old := leixenWait
	leixenWait = 300 * time.Millisecond
	defer func() { leixenWait = old }()
	for _, id := range []string{"lx-vv898", "lx-vv898s", "jet-jt270mh"} {
		m := genByID[id]
		other := genByID["jet-jt270m"]
		f := m.Fam.(leixenFam)
		o := leixeno(m)
		e := f.emu(m, nil).(*leixenEmu)
		base := e.image()
		if !f.Match(m, base) || f.Match(other, base) {
			t.Fatal(id, "riconoscimento dell'immagine")
		}
		last := m.Slots - 1
		chs := map[int]*Chan{
			0:    {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 0, Name: "R0"},
			3:    {Rx: 433506250, Tx: 433506250, TxTone: "D017N", RxTone: "D645I", Narrow: true, Power: 2, Name: "abc d~7"},
			4:    {Rx: 145212500, Tx: 435212500, RxTone: "56.0", TxTone: "254.1", Scan: true, Power: 2},
			last: {Rx: 136000000, Tx: 136000000, TxOff: true, Scan: true, Power: 0, Name: "LAST"},
		}
		for i, c := range chs {
			if err := f.Set(m, base, i, c); err != nil {
				t.Fatal(id, i, err)
			}
			if back := f.Get(m, base, i); back == nil || *back != *c {
				t.Fatalf("%s canale %d: riletto %+v, scritto %+v", id, i, back, c)
			}
		}
		if f.Get(m, base, 1) != nil || f.Get(m, base, 5) != nil {
			t.Error(id, "canale vuoto letto come occupato")
		}
		// posizione nella memoria del primo canale e del suo nome
		at, nm := 0x0D30, 0x19C8
		if o.dual {
			at, nm = 0x0C60+16, 0x1930+8 // banco A: seconda posizione
		}
		if base[at] != 0x14 || base[at+1] != 0x56 || string(base[nm:nm+7]) != "R0     " {
			t.Errorf("%s: primo canale fuori posto: % X / %q", id, base[at:at+16], base[nm:nm+8])
		}
		if o.dual { // il canale 100 dell'elenco è il primo del banco B: prima posizione
			if err := f.Set(m, base, 99, &Chan{Rx: 440000000, Tx: 440000000, Scan: true, Name: "B1"}); err != nil || base[0x0C60] != 0x44 {
				t.Errorf("banco B fuori posto: %v", err)
			}
		}
		// un canale nuovo senza nome mostra la frequenza; con il nome, il nome
		r4, _ := f.recs(m, 4)
		r0, _ := f.recs(m, 0)
		if !r4.F("aliasop").Bool(base) || r0.F("aliasop").Bool(base) {
			t.Error(id, "nome o frequenza sul visore")
		}
		// le opzioni di un canale in uso restano
		r0.F("voxoff").SetBool(base, false)
		r0.F("apro").SetInt(base, 2)
		c0 := *chs[0]
		c0.TxTone, c0.Name = "", ""
		if err := f.Set(m, base, 0, &c0); err != nil || r0.F("voxoff").Bool(base) || r0.F("apro").Int(base) != 2 || r0.F("aliasop").Bool(base) {
			t.Error(id, "opzioni del canale perse")
		}
		if err := f.Set(m, base, 6, &Chan{Rx: 145000000, Tx: 145000000, TxTone: "D777N"}); err == nil {
			t.Error("DCS fuori tabella accettato")
		}
		e2 := f.emu(m, base).(*leixenEmu)
		emuRun(e2, func() {
			got, _, err := f.Download(context.Background(), m, "COM7", noProg)
			if err != nil || !bytes.Equal(got, base) {
				t.Fatalf("%s lettura: %v", id, err)
			}
			want := append([]byte{}, got...)
			f.Set(m, want, 0, nil)
			f.Set(m, want, 100, &Chan{Rx: 155500000, Tx: 155500000, Scan: true})
			copy(want[0x0140:], "NO") // fuori dalle aree che si scrivono
			copy(want[0x0A00:], "NO")
			if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
				t.Fatalf("%s scrittura: %v", id, err)
			}
			copy(want[0x0140:], got[0x0140:0x0142])
			copy(want[0x0A00:], got[0x0A00:0x0A02])
			for k := 0; k < 200; k++ {
				e2.mu.Lock()
				ended := e2.ended
				e2.mu.Unlock()
				if ended {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			e2.mu.Lock()
			wr := len(e2.wrote)
			e2.mu.Unlock()
			n := 0
			for _, r := range o.ranges {
				n += (r[1] - r[0] + leixenBlock - 1) / leixenBlock
			}
			if !bytes.Equal(e2.image(), want) || wr != n {
				t.Fatalf("%s: memoria della radio diversa (%d blocchi scritti, attesi %d): %s", id, wr, n, diffRanges(want, e2.image()))
			}
			if _, _, err := other.Fam.Download(context.Background(), other, "COM7", noProg); err == nil || !strings.Contains(err.Error(), m.Name) {
				t.Errorf("%s letta con la scheda sbagliata: %v", id, err)
			}
			if _, err := other.Fam.Upload(context.Background(), other, "COM7", want, noProg); err == nil {
				t.Error("immagine di un altro modello accettata")
			}
		})
	}
}
