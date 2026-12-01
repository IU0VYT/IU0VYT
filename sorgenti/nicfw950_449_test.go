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
	"sync"
	"testing"
	"time"
)

// 4.49: Radtel RT-950 Pro con nicFW950 (versioni 4, 5 e 6). La radio simulata di
// questa prova è scritta dalla scheda del protocollo, non dal driver:
//   - richiesta di lettura di 7 byte (AA 30, indirizzo, un byte in più);
//   - somma di controllo su indirizzo e dati, in lettura e in scrittura;
//   - canale 1 nel quinto record (dopo quattro record riservati);
//   - numero magico 0xC950; potenza da 0 a 6; larghezza 0, 1 o 2 (automatica).
type nic950Radio struct {
	mu       sync.Mutex
	img      []byte
	pending  map[int][]byte
	writes   int
	reboots  int
	dataOnly bool // somma dei soli dati (come dice la documentazione della RT-880)
	sixBytes bool // richiesta di lettura di 6 byte
	badSums  int
}

func (e *nic950Radio) image() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]byte{}, e.img...)
}

func (e *nic950Radio) sum(b []byte) byte {
	if e.dataOnly {
		return nicfwSum(b[4:])
	}
	return nicfwSum(b)
}

func (e *nic950Radio) serve(p Port) error {
	for {
		c, err := emuRead(p, 1)
		if err != nil {
			return nil
		}
		if c[0] != 0xAA {
			continue
		}
		if c, err = emuRead(p, 1); err != nil {
			return nil
		}
		switch c[0] {
		case 0x30:
			n := 5
			if e.sixBytes {
				n = 4
			}
			a, err := emuRead(p, n)
			if err != nil {
				return nil
			}
			a = a[:4]
			off := int(binary.LittleEndian.Uint32(a)) - 0x50200
			d := make([]byte, 128)
			e.mu.Lock()
			if off >= 0 && off+128 <= len(e.img) {
				copy(d, e.img[off:])
			}
			e.mu.Unlock()
			body := append(append([]byte{}, a...), d...)
			p.Write(append(append([]byte{0xAA, 0x30}, body...), e.sum(body)))
		case 0x40:
			b, err := emuRead(p, 4+128+1)
			if err != nil {
				return nil
			}
			off := int(binary.LittleEndian.Uint32(b)) - 0x50200
			if e.sum(b[:132]) != b[132] || off < 0 || off+128 > len(e.img) {
				e.mu.Lock()
				e.badSums++
				e.mu.Unlock()
				continue
			}
			e.mu.Lock()
			e.pending[off] = append([]byte{}, b[4:132]...)
			e.mu.Unlock()
			p.Write([]byte{0xAA, 0x40})
		case 0x48:
			e.mu.Lock()
			for off, d := range e.pending {
				copy(e.img[off:], d)
				e.writes++
			}
			e.pending = map[int][]byte{}
			e.mu.Unlock()
			p.Write([]byte{0xAA, 0x48})
		case 0x50:
			e.mu.Lock()
			e.reboots++
			e.mu.Unlock()
		}
	}
}

// nic950Rec: un canale scritto a mano come lo scrive il firmware
func nic950Rec(rx, tx uint32, rxTone, txTone uint16, mod, bw, power byte, magic uint16, name string) []byte {
	r := make([]byte, 62)
	le := binary.LittleEndian
	le.PutUint32(r[0:], rx)
	le.PutUint32(r[4:], tx)
	le.PutUint32(r[8:], 0x0201) // gruppi A e B
	le.PutUint16(r[12:], rxTone)
	le.PutUint16(r[14:], txTone)
	r[18], r[19], r[21] = mod, bw, power
	le.PutUint16(r[24:], magic)
	r[27], r[28], r[29] = 7, 9, 1 // scansione e «permanente»: mai toccati dal programma
	copy(r[32:], name)
	return r
}

func nic950Mem() []byte {
	img := bytes.Repeat([]byte{0xFF}, 0xFF00)
	// quattro record riservati (VFO), poi i canali
	for s := 0; s < 4; s++ {
		copy(img[s*62:], nic950Rec(14500000, 14500000, 0, 0, 3, 2, 4, 0xC950, ""))
	}
	copy(img[4*62:], nic950Rec(14560000, 14500000, 0, 885, 0, 0, 6, 0xC950, "R0 Monte"))    // canale 1: Very High
	copy(img[5*62:], nic950Rec(43350000, 43350000, 0, 0, 3, 2, 4, 0xC950, "Simplex"))       // canale 2: Medium, larghezza automatica
	copy(img[6*62:], nic950Rec(44600625, 44600625, 0x8000|0o23, 0, 0, 1, 2, 0xC950, "PMR")) // canale 3: Very Low, stretto
	copy(img[7*62:], nic950Rec(11810000, 11810000, 0, 0, 1, 1, 0, 0xC950, "TWR"))           // canale 4: trasmissione spenta
	copy(img[8*62:], nic950Rec(14550000, 14550000, 0, 0, 0, 0, 5, 0xABC6, "Vecchio"))       // canale 5: record di un'altra versione
	binary.LittleEndian.PutUint16(img[0x5F600-0x50200:], 0xC950)
	for i := 0x5FA00 - 0x50200; i < 0x5FB00-0x50200; i++ {
		img[i] = byte(i * 7)
	}
	return img
}

func TestNicfw950Layout449(t *testing.T) {
	m := genByID["rtl-rt950pro-nicfw"]
	radio := &nic950Radio{img: nic950Mem(), pending: map[int][]byte{}}
	var img []byte
	emuRun(radio, func() {
		var err error
		if img, _, err = m.Fam.Download(context.Background(), m, "EMU", func(int, int, string) {}); err != nil {
			t.Fatalf("lettura della radio con nicFW950: %v", err)
		}
	})
	if !bytes.Equal(img, radio.image()) {
		t.Fatal("lettura diversa dalla memoria della radio")
	}
	want := []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 Monte", Power: 0, Scan: true},
		{Rx: 433500000, Tx: 433500000, Name: "Simplex", Power: 1, Scan: true},
		{Rx: 446006250, Tx: 446006250, RxTone: "D023N", Name: "PMR", Power: 2, Narrow: true, Scan: true},
		{Rx: 118100000, Tx: 118100000, TxOff: true, Name: "TWR", Narrow: true, Scan: true},
		nil,
		nil,
	}
	for i, w := range want {
		g := m.Fam.Get(m, img, i)
		if (g == nil) != (w == nil) || (g != nil && *g != *w) {
			t.Fatalf("canale %d letto %+v, atteso %+v", i+1, g, w)
		}
	}

	// rinominare un canale non cambia potenza (Very High), larghezza automatica e campi sconosciuti
	for _, i := range []int{0, 1, 2} {
		c := *m.Fam.Get(m, img, i)
		c.Name += " bis"
		before := append([]byte{}, img[(4+i)*62:(5+i)*62]...)
		if err := m.Fam.Set(m, img, i, &c); err != nil {
			t.Fatal(err)
		}
		after := img[(4+i)*62 : (5+i)*62]
		if !bytes.Equal(before[:32], after[:32]) {
			t.Errorf("canale %d: byte cambiati senza motivo\n % X\n % X", i+1, before[:32], after[:32])
		}
	}
	// potenza cambiata: media = 4 (Medium), alta = 5 (High), bassa = 3 (Low)
	for sem, wantP := range []byte{5, 4, 3} {
		c := &Chan{Rx: 145500000, Tx: 145500000, Name: "Nuovo", Power: sem, Scan: true}
		if err := m.Fam.Set(m, img, 20+sem, c); err != nil {
			t.Fatal(err)
		}
		r := img[(24+sem)*62:]
		if r[21] != wantP || binary.LittleEndian.Uint16(r[24:]) != 0xC950 || r[18] != 3 || r[19] != 0 ||
			binary.LittleEndian.Uint32(r) != 14550000 || string(r[32:37]) != "Nuovo" || r[37] != 0 {
			t.Errorf("canale nuovo con potenza %d scritto % X", sem, r[:40])
		}
		if g := m.Fam.Get(m, img, 20+sem); g == nil || *g != *c {
			t.Errorf("canale nuovo riletto %+v", g)
		}
	}
	// da Very Low a media: 4
	c := *m.Fam.Get(m, img, 2)
	c.Power = 1
	if err := m.Fam.Set(m, img, 2, &c); err != nil || img[6*62+21] != 4 {
		t.Errorf("potenza da bassa a media: %d (%v)", img[6*62+21], err)
	}
	// il record di un'altra versione (canale 5) resta com'è
	if binary.LittleEndian.Uint16(img[8*62+24:]) != 0xABC6 {
		t.Error("record di un'altra versione toccato")
	}

	// scrittura: solo i blocchi cambiati, somma su indirizzo e dati, taratura mai
	for i := 0x5FA00 - 0x50200; i < 0x5FB00-0x50200; i++ {
		img[i] ^= 0x55
	}
	emuRun(radio, func() {
		if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, func(int, int, string) {}); err != nil {
			t.Fatalf("scrittura: %v", err)
		}
	})
	got, orig := radio.image(), nic950Mem()
	if !bytes.Equal(got[:0x5F600-0x50200], img[:0x5F600-0x50200]) {
		t.Error("canali non scritti")
	}
	if !bytes.Equal(got[0x5FA00-0x50200:], orig[0x5FA00-0x50200:]) {
		t.Error("taratura toccata")
	}
	if radio.writes == 0 || radio.writes > 12 || radio.reboots != 1 || radio.badSums != 0 {
		t.Errorf("blocchi scritti %d, riavvii %d, somme sbagliate %d", radio.writes, radio.reboots, radio.badSums)
	}
}

// una RT-950 Pro con i record della documentazione (numero magico 0xABC6, canale 1
// nel quarto record, potenza da 1 a 255) si legge come prima
func TestNicfw950OldLayout449(t *testing.T) {
	m := genByID["rtl-rt950pro-nicfw"]
	img := bytes.Repeat([]byte{0xFF}, nicfw880Size)
	copy(img[3*62:], nic950Rec(14560000, 14500000, 0, 885, 0, 0, 255, 0xABC6, "R0 Monte"))
	g := m.Fam.Get(m, img, 0)
	if g == nil || g.Rx != 145600000 || g.Power != 0 || g.Name != "R0 Monte" {
		t.Fatalf("canale della versione documentata letto %+v", g)
	}
	c := &Chan{Rx: 433500000, Tx: 433500000, Name: "Nuovo", Power: 1, Scan: true}
	if err := m.Fam.Set(m, img, 1, c); err != nil {
		t.Fatal(err)
	}
	if r := img[4*62:]; binary.LittleEndian.Uint16(r[24:]) != 0xABC6 || r[21] != 128 {
		t.Errorf("canale nuovo nella versione documentata: % X", r[:32])
	}
}

// la RT-880 non cambia: record 0xC950 non riconosciuti, canale 1 nel quarto record
func TestNicfw880Unchanged449(t *testing.T) {
	m := genByID["rtl-rt880-nicfw"]
	img := nic950Mem()
	for i := 0; i < 5; i++ {
		if g := m.Fam.Get(m, img, i); g != nil {
			t.Errorf("RT-880: canale %d letto da un record 0xC950: %+v", i+1, g)
		}
	}
	if g := m.Fam.Get(m, img, 5); g == nil || g.Name != "Vecchio" || g.Power != 2 {
		t.Errorf("RT-880: record 0xABC6 nel nono record letto %+v", g)
	}
}

// il collegamento segue la radio: somma dei soli dati o su indirizzo e dati, in
// lettura e poi in scrittura; richiesta di 6 o di 7 byte secondo il modello
func TestNicfwLinkSum449(t *testing.T) {
	for _, tc := range []struct {
		id                 string
		dataOnly, sixBytes bool
	}{
		{"rtl-rt880-nicfw", true, true},  // come dice la documentazione
		{"rtl-rt880-nicfw", false, true}, // somma su indirizzo e dati
		{"rtl-rt950pro-nicfw", false, false},
		{"rtl-rt950pro-nicfw", true, false},
	} {
		m := genByID[tc.id]
		mem := bytes.Repeat([]byte{0xFF}, nicfw880Size)
		binary.LittleEndian.PutUint16(mem[nicfw880SetAt:], 0xABC6)
		radio := &nic950Radio{img: mem, pending: map[int][]byte{}, dataOnly: tc.dataOnly, sixBytes: tc.sixBytes}
		var img []byte
		emuRun(radio, func() {
			var err error
			if img, _, err = m.Fam.Download(context.Background(), m, "EMU", func(int, int, string) {}); err != nil {
				t.Fatalf("%+v lettura: %v", tc, err)
			}
		})
		if err := m.Fam.Set(m, img, 0, &Chan{Rx: 145500000, Tx: 145500000, Name: "S20", Scan: true}); err != nil {
			t.Fatal(err)
		}
		emuRun(radio, func() {
			if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, func(int, int, string) {}); err != nil {
				t.Fatalf("%+v scrittura: %v", tc, err)
			}
		})
		if radio.writes == 0 || radio.badSums != 0 || !bytes.Equal(radio.image(), img) {
			t.Errorf("%+v: blocchi %d, somme sbagliate %d", tc, radio.writes, radio.badSums)
		}
	}
}

// impostazioni della RT-950 Pro con nicFW950: stesse posizioni della struttura
// pubblicata, limiti del firmware 950 (guadagno del microfono fino a 63)
func TestNicfw950Settings449(t *testing.T) {
	kind := "rtl-rt950pro-nicfw"
	radio := nic950Mem()
	tb := settingsFor(kind, radio)
	if tb == nil || tb.Class != "nicFW950" || len(tb.Settings) != 17 {
		t.Fatalf("tabella della RT-950 Pro con nicFW950: %+v", tb)
	}
	want := map[string]int{"squelch": 4, "noise_trigger": 6, "noise_ceiling": 8, "noise_hyst": 10, "sq_throttle": 12, "mic_gain": 18,
		"lcd_timeout": 26, "heartbeat": 28, "lcd_inverted": 30, "lcd_gamma": 32, "vox": 36, "ste": 40, "tone_time": 232,
		"lcd_day": 258, "lcd_night": 260, "lcd_mode": 262, "noise_gate": 270}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		offs, _, err := d.Enc.fields()
		if w, ok := want[d.Key]; err != nil || !ok || len(offs) != 1 || offs[0] != nicfw880SetAt+w {
			t.Fatalf("%s: posizione %v", d.Key, offs)
		}
	}
	img := append([]byte{}, radio...)
	for k, v := range map[string]string{"mic_gain": "48", "lcd_gamma": "3", "sq_throttle": "9", "lcd_timeout": "998"} {
		if err := writeSetting(set443(t, tb, k), img, v); err != nil {
			t.Errorf("%s=%s: %v", k, v, err)
		}
	}
	s := img[nicfw880SetAt:]
	if s[18] != 48 || s[32] != 3 || s[12] != 9 || s[26] != 0xE6 || s[27] != 3 {
		t.Errorf("byte scritti: microfono %d, gamma %d, rallentamento %d, display %d %d", s[18], s[32], s[12], s[26], s[27])
	}
	for k, v := range map[string]string{"mic_gain": "64", "lcd_gamma": "4", "sq_throttle": "10", "lcd_timeout": "999"} {
		if err := writeSetting(set443(t, tb, k), append([]byte{}, radio...), v); err == nil {
			t.Errorf("%s=%s accettato, fuori dai limiti del firmware", k, v)
		}
	}
	// la tabella della documentazione resta per la RT-880 e per una RT-950 Pro con quei record
	docs := bytes.Repeat([]byte{0}, nicfw880Size)
	binary.LittleEndian.PutUint16(docs[nicfw880SetAt:], 0xABC6)
	if tb := settingsFor("rtl-rt880-nicfw", docs); tb == nil || tb.Class != "nicFW880" {
		t.Error("RT-880: tabella cambiata")
	}
	if tb := settingsFor(kind, docs); tb == nil || tb.Class != "nicFW880" {
		t.Error("RT-950 Pro con i record della documentazione: tabella cambiata")
	}
	if settingsFor("rtl-rt880-nicfw", radio) != nil {
		t.Error("RT-880: tabella data a una memoria 0xC950")
	}
}

// un'immagine con i record di un'altra versione non si scrive sulla radio
func TestNicfw950WrongLayoutRefused449(t *testing.T) {
	m := genByID["rtl-rt950pro-nicfw"]
	radio := &nic950Radio{img: nic950Mem(), pending: map[int][]byte{}}
	img := bytes.Repeat([]byte{0xFF}, nicfw880Size)
	copy(img[nicfw880ChanHi:], radio.img[nicfw880ChanHi:]) // stesse impostazioni e stessa taratura
	for i := 0; i < 8; i++ {
		copy(img[(3+i)*62:], nic950Rec(14560000, 14500000, 0, 885, 0, 0, 255, 0xABC6, "Vecchio"))
	}
	emuRun(radio, func() {
		if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, func(int, int, string) {}); err == nil {
			t.Error("immagine con i record della documentazione scritta su una radio con nicFW950 versione 6")
		}
	})
	if radio.writes != 0 || len(radio.pending) != 0 || radio.reboots != 0 {
		t.Errorf("blocchi mandati alla radio: %d scritti, %d in attesa, %d riavvii", radio.writes, len(radio.pending), radio.reboots)
	}
}

// «Identifica»: le due radio stanno ognuna anche nel gruppo dell'altra, e una
// RT-950 Pro con nicFW950 si riconosce dalla memoria anche se ha risposto alla
// richiesta della RT-880
func TestNicfw950Ident449(t *testing.T) {
	identFast(t)
	a := newApp(mustStore(t))
	m880, m950 := genByID["rtl-rt880-nicfw"], genByID["rtl-rt950pro-nicfw"]
	identPortMu.Lock()
	plan := a.identPlan(&identReq{Port: "COM7"})
	identPortMu.Unlock()
	var g880, g950 []identProbe
	for _, p := range plan {
		if len(p.kinds) == 2 && p.kinds[0] == m880 && p.kinds[1] == m950 {
			g880 = append(g880, p)
		}
		if len(p.kinds) == 2 && p.kinds[0] == m950 && p.kinds[1] == m880 {
			g950 = append(g950, p)
		}
	}
	if len(g880) != 1 || len(g950) != 1 {
		t.Fatalf("gruppi di identificazione: %d con la RT-880 in testa, %d con la RT-950 Pro in testa", len(g880), len(g950))
	}
	if !m950.Fam.Match(m950, nic950Mem()) || m880.Fam.Match(m880, nic950Mem()) {
		t.Fatal("memoria con i record 0xC950: deve riconoscerla solo la RT-950 Pro")
	}
	docs := bytes.Repeat([]byte{0xFF}, nicfw880Size)
	copy(docs[3*62:], nic950Rec(14560000, 14500000, 0, 885, 0, 0, 255, 0xABC6, "R0"))
	if m950.Fam.Match(m950, docs) || m880.Fam.Match(m880, docs) || m950.Fam.Match(m950, bytes.Repeat([]byte{0xFF}, nicfw880Size)) {
		t.Fatal("memoria con i record della documentazione o vuota: non dice quale radio è")
	}
	// una radio con nicFW950 che risponde anche alla richiesta di 6 byte
	for name, grp := range map[string][]identProbe{"richiesta della RT-880": g880, "richiesta della RT-950 Pro": g950} {
		radio := &nic950Radio{img: nic950Mem(), pending: map[int][]byte{}, sixBytes: name == "richiesta della RT-880"}
		func() {
			old := openPortFunc
			defer func() { openPortFunc = old }()
			identAttachRaw(func(p Port) { radio.serve(p) }, "")
			j := &cableJob{Notes: []string{}, Log: []string{}}
			identPortMu.Lock()
			res, err := a.identRun(context.Background(), j, &identReq{Port: "COM7"}, grp, time.Now(),
				&identResult{Fields: []identField{}, Others: []identOther{}, Answers: []string{}})
			identPortMu.Unlock()
			if err != nil || res == nil || res.Kind != m950.ID || res.Ambiguous {
				t.Errorf("%s: riconosciuta %+v (%v)", name, res, err)
			}
		}()
	}
}
