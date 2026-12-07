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
	chirpFamilyImage["main.th9000Fam"] = "TYT_TH9000_144.img"
	// immagine della TH9000_144 con i limiti di frequenza del modello
	for _, m := range genModels {
		if _, ok := m.Fam.(th9000Fam); ok && (m.ID == "tyt-th9000-220" || m.ID == "tyt-th9000-440") {
			lo, hi := m.Bands[0].Lo/1000000, m.Bands[0].Hi/1000000
			chirpImagePatch[m.ID] = func(b []byte) {
				for _, p := range []int{0, 8} {
					b[th9000Range+p], b[th9000Range+p+1] = byte(lo/100), byte(lo/10%10<<4|lo%10)
					b[th9000Range+p+4], b[th9000Range+p+5] = byte(hi/100), byte(hi/10%10<<4|hi%10)
				}
				for i := 0; i < 32; i++ { // i canali dei 2 metri non sono di questa radio
					b[th9000Empty+i], b[th9000SkipF+i] = 0xFF, 0xFF
				}
			}
		}
	}
}

// chirpEncodeFix (solo prove): le voci che qui restano e CHIRP azzera, e la
// banda larga a 25 kHz che CHIRP porta a 20 kHz
func (f th9000Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, base, i) == nil || f.Get(m, ref, i) == nil {
			continue
		}
		r := f.rec(i)
		// (un canale cancellato e riscritto è nuovo anche qui: allora niente resta)
		for _, k := range th9000Keep {
			if r.F(k).Int(out) == r.F(k).Int(base) {
				r.F(k).SetInt(ref, r.F(k).Int(base))
			}
		}
		if w := r.F("channel_width"); w.Int(base) == 0 && w.Int(ref) == 1 && w.Int(out) == 0 {
			w.SetInt(ref, 0)
		}
	}
}

func TestTH9000Cable452(t *testing.T) {
	old := at778Wait
	at778Wait = 150 * time.Millisecond
	defer func() { at778Wait = old }()
	m, other := genByID["tyt-th9000-144"], genByID["rt-rt9000d-400"]
	f := m.Fam.(th9000Fam)
	e := f.emu(m, nil).(*th9000Emu)
	base := e.image()
	if !f.Match(m, base) || f.Match(other, base) || !f.Match(genByID["lui-lt580-vhf"], base) {
		t.Fatal("riconoscimento dell'immagine")
	}
	chs := map[int]*Chan{
		0:   {Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Power: 0, Name: "R0"},
		3:   {Rx: 145506250, Tx: 145506250, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2, Name: "AB-12 Z"},
		8:   {Rx: 145212500, Tx: 145812500, RxTone: "62.5", TxTone: "254.1", Scan: true, Power: 1},
		199: {Rx: 136000000, Tx: 136000000, Scan: true, Power: 0, Name: "LAST"},
	}
	for i, c := range chs {
		if err := f.Set(m, base, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, base, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i, back, c)
		}
	}
	if f.Get(m, base, 1) != nil || f.Get(m, base, 9) != nil {
		t.Error("canale vuoto letto come occupato")
	}
	// canali 0 e 3 nel primo byte (bit 0 e 3), canale 8 nel secondo (bit 0); il 3 è saltato dalla scansione
	if base[th9000Empty] != 0xF6 || base[th9000Empty+1] != 0xFE || base[th9000SkipF] != 0xFE || base[th9000Empty+24] != 0x7F {
		t.Errorf("bit dei canali: % X / % X", base[th9000Empty:th9000Empty+2], base[th9000SkipF:th9000SkipF+2])
	}
	// le voci che CHIRP azzera restano, e anche la banda larga a 25 kHz
	r := f.rec(8)
	r.F("compander").SetBool(base, true)
	r.F("busychannellockout").SetInt(base, 2)
	r.F("tuning_step").SetInt(base, 5)
	r.F("channel_width").SetInt(base, 0)
	c8 := *chs[8]
	c8.Name = "NEW"
	if err := f.Set(m, base, 8, &c8); err != nil || !r.F("compander").Bool(base) || r.F("busychannellockout").Int(base) != 2 ||
		r.F("tuning_step").Int(base) != 5 || r.F("channel_width").Int(base) != 0 {
		t.Error("opzioni del canale perse")
	}
	for _, plus := range []bool{false, true} {
		e2 := f.emu(m, base).(*th9000Emu)
		e2.plus, e2.mute = plus, plus
		emuRun(e2, func() {
			got, _, err := f.Download(context.Background(), m, "COM7", noProg)
			if err != nil || !bytes.Equal(got, base) {
				t.Fatalf("lettura (plus %v): %v", plus, err)
			}
			e2.mu.Lock()
			tries := e2.tries
			e2.mu.Unlock()
			if want := map[bool]int{false: 6, true: 1}[plus]; tries != want {
				t.Errorf("saluti inviati %d, attesi %d", tries, want)
			}
			want := append([]byte{}, got...)
			f.Set(m, want, 0, nil)
			f.Set(m, want, 100, &Chan{Rx: 155500000, Tx: 155500000, Scan: true})
			copy(want[0x20:], "NONSISCRIVE")
			if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
				t.Fatalf("scrittura: %v", err)
			}
			copy(want[0x20:], got[0x20:0x30])
			e2.mu.Lock()
			wr := e2.wrote
			e2.mu.Unlock()
			if !bytes.Equal(e2.image(), want) || wr != (th9000Size-th9000FirstWr)/th9000Block {
				t.Fatalf("memoria della radio diversa (%d blocchi scritti): %s", wr, diffRanges(want, e2.image()))
			}
			// scheda di un'altra banda: la lettura finisce con il nome dei limiti della radio
			if _, _, err := other.Fam.Download(context.Background(), other, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "136-174") {
				t.Errorf("letta con la scheda sbagliata: %v", err)
			}
			if _, err := other.Fam.Upload(context.Background(), other, "COM7", want, noProg); err == nil {
				t.Error("immagine di un altro modello accettata")
			}
		})
	}
}
