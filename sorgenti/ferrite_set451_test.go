//go:build !windows

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func ferSetTestRec(n int) []byte {
	rec := make([]byte, n)
	copy(rec, "IU0VYT")
	rec[71] = 2  // regione (protetta)
	rec[74] = 15 // UTC+1
	rec[75] = 0
	rec[77] = 0
	rec[79] = 0
	rec[306], rec[307] = 2, 20
	rec[372] = 2 // GPS automatico
	rec[386] = 1
	rec[393], rec[394] = 7, 3
	rec[398], rec[399] = 6, 4
	return rec
}

func ferSetOpen(e *ferEmu) func() {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	return func() { openPortFunc = old }
}

func TestFerriteSettings451(t *testing.T) {
	m := genByID["rtl-rt950pro-ferrite"]
	f := m.Fam.(ferFam)
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, set: ferSetTestRec(414)}
	defer ferSetOpen(e)()
	img, _, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if len(img) != ferImgP || !bytes.Equal(ferGetSettings(img), e.set) {
		t.Fatal("record delle impostazioni non letto")
	}
	tb := settingsFor(m.ID, img)
	if tb == nil {
		t.Fatal("nessuna tabella delle impostazioni")
	}
	// il record di 414 byte finisce prima delle voci aggiunte dopo: tutte le voci offerte stanno dentro
	for _, d := range tb.Settings {
		// 4.65: le voci di testo non hanno Fields: vale la fine della voce
		if at := setDefEnd(&d); at <= ferSetBase || at > ferSetBase+414 {
			t.Errorf("%s fuori dal record (%d)", d.Key, at-ferSetBase)
		}
	}
	get := func(key string) *setDef {
		for i := range tb.Settings {
			if tb.Settings[i].Key == key {
				return &tb.Settings[i]
			}
		}
		t.Fatalf("voce %s assente", key)
		return nil
	}
	want := map[string]string{"tz": "15", "clock": "0", "gps": "1", "lpmbelow": "1", "brightness": "6", "micgain": "5", "tot": "3"}
	for k, w := range want {
		if v, err := readSetting(get(k), img); err != nil || v != w {
			t.Errorf("%s: letto %q (%v), atteso %q", k, v, err, w)
		}
	}
	if d := get("tz"); d.ItOpts[15] != "UTC+1:00" || d.ItOpts[0] != "UTC−12:00" || d.ItOpts[23] != "UTC+5:45" {
		t.Errorf("fusi orari: %v", d.ItOpts)
	}
	if d := get("tot"); d.ItOpts[0] != "30 s" || d.ItOpts[19] != "600 s" {
		t.Errorf("TOT: %v", d.ItOpts)
	}
	// cambia tre voci e scrive: alla radio arriva un solo record, con quelle tre voci cambiate
	for k, v := range map[string]string{"clock": "1", "tot": "9", "gps": "0"} {
		if err := writeSetting(get(k), img, v); err != nil {
			t.Fatal(k, err)
		}
	}
	exp := append([]byte{}, e.set...)
	exp[75], exp[399], exp[372] = 1, 10, 0
	note, err := f.Upload(context.Background(), m, "EMU", img, noProg)
	if err != nil || note != "" {
		t.Fatal(err, note)
	}
	if e.setWrite != 1 || !bytes.Equal(e.set, exp) {
		t.Fatalf("record scritti %d; differenze attese solo in 75, 399, 372", e.setWrite)
	}
	// senza modifiche non si riscrive niente
	if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil || e.setWrite != 1 {
		t.Fatalf("seconda scrittura senza modifiche: %v, record scritti %d", err, e.setWrite)
	}
	// le voci protette restano quelle della radio anche se il file ne porta altre
	img[ferSetBase+71] = 5
	if _, err := f.Upload(context.Background(), m, "EMU", img, noProg); err != nil || e.set[71] != 2 {
		t.Fatalf("regione cambiata dal file: %v, %d", err, e.set[71])
	}
}

func TestFerriteSettingsVersions451(t *testing.T) {
	m := genByID["rtl-rt950pro-ferrite"]
	f := m.Fam.(ferFam)
	// record più lungo (versione più nuova del firmware): compaiono anche le voci in coda... ma solo quelle note
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, set: ferSetTestRec(425)}
	restore := ferSetOpen(e)
	defer restore()
	img, _, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if tb := settingsFor(m.ID, img); tb == nil || len(tb.Settings) != len(ferSetDefs)+len(ferStrDefs)+1 { // 4.71: + la posizione fissa
		t.Fatalf("record di 425 byte: tabella %v", tb)
	}
	// il file viene da un'altra versione (lunghezza diversa): i canali si scrivono, le impostazioni no, e lo si dice
	e.set = ferSetTestRec(414)
	if err := f.Set(m, img, 0, &Chan{Rx: 145500000, Tx: 145500000, Name: "PROVA"}); err != nil {
		t.Fatal(err)
	}
	note, err := f.Upload(context.Background(), m, "EMU", img, noProg)
	if err != nil || !strings.Contains(note, "versione diversa") || e.setWrite != 0 || len(e.chans) != 1 {
		t.Fatalf("versione diversa: %v, nota %q, record scritti %d, canali %d", err, note, e.setWrite, len(e.chans))
	}
	// radio che non dà il record: l'immagine resta senza impostazioni e la tabella non compare
	e2 := &ferEmu{chans: map[int][]byte{}, proto: 1}
	restore()
	defer ferSetOpen(e2)()
	img2, _, err := f.Download(context.Background(), m, "EMU", noProg)
	if err != nil || ferGetSettings(img2) != nil || settingsFor(m.ID, img2) != nil {
		t.Fatalf("radio senza record: %v", err)
	}
	// le copie della 4.49 / 4.50 (senza la coda) si aprono e si scrivono ancora
	old := img2[:ferImgSize]
	if !f.Match(m, old) || settingsFor(m.ID, old) != nil {
		t.Fatal("immagine della 4.49 non riconosciuta")
	}
	if c := f.Get(m, old, 0); c != nil {
		t.Fatal("canale inatteso")
	}
	if _, err := f.Upload(context.Background(), m, "EMU", old, noProg); err != nil {
		t.Fatalf("scrittura di una copia della 4.49: %v", err)
	}
}
