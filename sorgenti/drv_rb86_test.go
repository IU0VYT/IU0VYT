//go:build !windows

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

func TestRB86Cable452(t *testing.T) {
	old := rb86Wait
	rb86Wait = 300 * time.Millisecond
	defer func() { rb86Wait = old }()
	m := genByID["rt-rb86"]
	f := m.Fam.(rb86Fam)
	base := f.blankImg(m)
	chs := map[int]*Chan{
		0:   {Rx: 462562500, Tx: 462562500, TxTone: "67.0", RxTone: "67.0", Scan: true, Power: 0, Name: "GMRS 1"},
		3:   {Rx: 462725000, Tx: 467725000, TxTone: "D023N", RxTone: "D754I", Narrow: true, Power: 2, Name: "Sedici caratteri!"[:16]},
		4:   {Rx: 145212500, Tx: 145212500, TxTone: "254.1", Scan: true, Power: 1},
		198: {Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Power: 0, Name: "WX"},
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
	// byte del canale 4 (indice 3): toni e inversioni come li scrive il programma del costruttore
	// ricezione D754I: 0x1EC con il bit 6 dell'ultimo byte; trasmissione D023N: 0x013
	r3, _ := f.recs(3)
	if raw := r3.Raw(base); raw[8] != 0xEC || raw[9] != 0x01 || raw[10] != 0x13 || raw[11] != 0x40 || raw[12] != 0xA0 || raw[13]&0xE0 != 0x20 {
		t.Errorf("canale 4: % X", raw)
	}
	// squelch: con un tono in ricezione «a toni», senza «portante»; la segnalazione resta
	r4, _ := f.recs(4)
	if r4.F("unk4").Int(base) != 0 || r3.F("unk4").Int(base) != 1 {
		t.Error("tipo di squelch dei canali nuovi")
	}
	r4.F("unk4").SetInt(base, 2)
	c4 := *chs[4]
	c4.RxTone = "88.5"
	if err := f.Set(m, base, 4, &c4); err != nil || r4.F("unk4").Int(base) != 3 {
		t.Error("squelch con segnalazione non conservato")
	}
	// il canale spostato resta uguale
	out := append([]byte{}, base...)
	f.PutRec(m, out, 10, f.Rec(m, base, 3))
	if g := f.Get(m, out, 10); g == nil || *g != *chs[3] {
		t.Errorf("canale spostato: %+v", g)
	}
	e := f.emu(m, base).(*rb86Emu)
	emuRun(e, func() {
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("lettura: %v", err)
		}
		e.mu.Lock()
		rd := e.read
		e.mu.Unlock()
		if want := (thuv88MemSize - (0x1940 - 0x16C0)) / thuv88Block; rd != want {
			t.Errorf("blocchi letti %d, attesi %d", rd, want)
		}
		want := append([]byte{}, got...)
		f.Set(m, want, 0, nil)
		f.Set(m, want, 100, &Chan{Rx: 155500000, Tx: 155500000, Scan: true})
		copy(want[0x1680:], "NONSISCRIVE")
		if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
		copy(want[0x1680:], got[0x1680:0x1690])
		e.mu.Lock()
		wr, ended := e.wrote, e.ended
		e.mu.Unlock()
		if !bytes.Equal(e.image(), want) || wr != (thuv88MemSize-(0x1940-0x1680))/thuv88Block || !ended {
			t.Fatalf("memoria della radio diversa (%d blocchi scritti, chiusura %v): %s", wr, ended, diffRanges(want, e.image()))
		}
	})
	// password di programmazione: senza, il programma si ferma e lo dice; con
	// quella sbagliata pure; con quella giusta (anche in minuscolo e senza gli
	// zeri davanti) legge e scrive
	e2 := f.emu(m, base).(*rb86Emu)
	e2.pw = "0012AB#*"
	emuRun(e2, func() {
		bg := context.Background()
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "scrivila nella finestra") {
			t.Errorf("senza password: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "999"), m, "COM7", base, noProg); err == nil || !strings.Contains(err.Error(), "non è quella della radio") {
			t.Errorf("password sbagliata: %v", err)
		}
		if _, _, err := f.Download(withProgPw(bg, "12G4"), m, "COM7", noProg); err == nil {
			t.Error("password con caratteri non ammessi accettata")
		}
		got, _, err := f.Download(withProgPw(bg, "12ab#*"), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Errorf("lettura con la password: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "0012AB#*"), m, "COM7", base, noProg); err != nil {
			t.Errorf("scrittura con la password: %v", err)
		}
	})
	if d := m.def(); d.ProgPw != 8 || genByID["tyt-thuv88"].def().ProgPw != 0 {
		t.Error("casella della password nella finestra del cavo")
	}
}

// TestRB86Fabbrica452: il file di fabbrica del programma del costruttore
// (RB86_ICF=percorso di DefaulFile.icf; non è nel pacchetto) letto come memoria
// deve dare i 30 canali GMRS (il primo con 67,0 Hz) e riscriversi uguale.
func TestRB86Fabbrica452(t *testing.T) {
	p := os.Getenv("RB86_ICF")
	if p == "" {
		t.Skip("serve RB86_ICF")
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	m := genByID["rt-rb86"]
	f := m.Fam.(rb86Fam)
	img := f.blankImg(m)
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
	for i := 0; i < m.Slots; i++ {
		c := f.Get(m, img, i)
		if c == nil {
			continue
		}
		n++
		gmrs := c.Rx >= 462550000 && c.Rx <= 462725000 || c.Rx >= 467562500 && c.Rx <= 467712500
		if !gmrs || (c.Tx != c.Rx && c.Tx != c.Rx+5000000) || c.TxTone != c.RxTone || !m.inBands(c.Rx) || (i == 0 && c.TxTone != "67.0") {
			t.Errorf("canale %d: %+v", i+1, c)
		}
		out := append([]byte{}, img...)
		if err := f.Set(m, out, i, c); err != nil || !bytes.Equal(out, img) {
			t.Errorf("canale %d riscritto diverso: %v %s", i+1, err, diffRanges(img, out))
		}
	}
	if n != 30 {
		t.Errorf("canali letti %d, attesi 30", n)
	}
}
