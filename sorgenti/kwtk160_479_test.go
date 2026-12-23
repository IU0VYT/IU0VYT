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

// 4.79: Kenwood TK-7160 / TK-8160 / TK-7162. CHIRP ha una sola immagine di
// prova (TK-7160K): per gli altri modelli si usa la stessa memoria con la loro
// sigla.
func init() {
	chirpFamilyImage["main.kwx160Fam"] = "Kenwood_TK-7160K.img"
	for _, m := range genModels {
		o, ok := m.Opt.(*kwx160Opt)
		if !ok || m.ID == "kw-tk7160k" {
			continue
		}
		id := o.id
		chirpImagePatch[m.ID] = func(b []byte) { copy(b[kwx160ID:], id) }
	}
}

// chirpEncodeFix (solo prove): sulla TK-7162 CHIRP non scrive mai la potenza
// alta (tk8160.py confronta la potenza con l'elenco delle TK-7160 / TK-8160, 25
// e 50 W, e quella della TK-7162, 25 W, non è mai «alta»): qui il bit si
// scrive, come sulle altre.
func (f kwx160Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	if kwx160o(m).zones {
		return
	}
	for s := 0; s < kwx160N; s++ {
		a, b := f.rec(s).Raw(ref), f.rec(s).Raw(out)
		a[17] = a[17]&^0x20 | b[17]&0x20
	}
}

// 4.79: i casi che i confronti con CHIRP non toccano
func TestKenwoodTKx160_479(t *testing.T) {
	ch := func(mhz int64, name string) *Chan {
		return &Chan{Rx: mhz, Tx: mhz, Name: name, Scan: true}
	}
	// TK-8160K, memoria vuota: il primo canale apre la zona 1
	m := kwlModel(t, "kw-tk8160k")
	f := m.Fam.(kwx160Fam)
	img := bytes.Repeat([]byte{0xFF}, kwx160Size)
	copy(img[kwx160ID:], kwx160o(m).id)
	if !f.Match(m, img) {
		t.Fatal("immagine non riconosciuta")
	}
	for _, i := range []int{5, 9, 2} {
		if err := f.Set(m, img, i, ch(446006250+int64(i)*12500, "CH")); err != nil {
			t.Fatal(err)
		}
	}
	// tabella riempita di seguito: (zona, numero, 0, posizione)
	if got := kwx160Mem.F("index").Raw(img)[:16]; !bytes.Equal(got, []byte{1, 1, 0, 5, 1, 2, 0, 9, 1, 3, 0, 2, 0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Errorf("tabella: % X", got)
	}
	if img[0x20] != 0x01 || img[0x30] != 0x07 || img[0x50] != 0x07 || img[0x2E0]&0x80 == 0 || img[0x2E1] != 3 {
		t.Errorf("maschere e conti: %02X %02X %02X %02X %02X", img[0x20], img[0x30], img[0x50], img[0x2E0], img[0x2E1])
	}
	// seconda zona messa a mano (come farebbe il programma del costruttore): un
	// canale nuovo dopo di lei entra nella zona 4, uno prima nella zona 1
	r := f.rec(20).Raw(img)
	copy(r, f.rec(5).Raw(img))
	r[0], r[1] = 1, 4
	copy(kwx160Mem.F("index").I(3).Raw(img), []byte{4, 1, 0, 20})
	f.recount(img)
	if err := f.Set(m, img, 30, ch(446100000, "DOPO")); err != nil {
		t.Fatal(err)
	}
	if err := f.Set(m, img, 7, ch(446200000, "PRIMA")); err != nil {
		t.Fatal(err)
	}
	if a, b := f.rec(30).Raw(img), f.rec(7).Raw(img); a[0] != 2 || a[1] != 4 || b[0] != 4 || b[1] != 1 {
		t.Errorf("zona e numero dei canali nuovi: %d/%d e %d/%d", a[1], a[0], b[1], b[0])
	}
	if img[0x20] != 0x09 || img[0x2E1] != 4 || img[0x2E0+3*2+1] != 2 {
		t.Errorf("zone dopo le aggiunte: %02X, %d e %d canali", img[0x20], img[0x2E1], img[0x2E0+3*2+1])
	}
	// cancellazione: l'ultima voce della tabella prende il posto di quella tolta
	if err := f.Set(m, img, 5, nil); err != nil || f.Get(m, img, 5) != nil {
		t.Fatal("canale non cancellato")
	}
	if got := kwx160Mem.F("index").Raw(img)[:4]; !bytes.Equal(got, []byte{1, 4, 0, 7}) {
		t.Errorf("prima voce dopo la cancellazione: % X", got)
	}
	if _, _, _, ok := f.ent(img, 5); ok || img[0x30] != 0x1F || img[0x2E1] != 3 {
		t.Errorf("tabella non compattata: %02X, %d canali nella zona 1", img[0x30], img[0x2E1])
	}
	for _, i := range []int{9, 2, 20, 30, 7} {
		if f.Get(m, img, i) == nil {
			t.Errorf("posizione %d sparita", i+1)
		}
	}
	// un canale modificato resta nella sua zona con il suo numero e conserva la segnalazione
	f.rec(30).F("pttid").SetInt(img, 3)
	c := f.Get(m, img, 30)
	c.Name, c.TxTone, c.RxTone, c.Power, c.Narrow = "NUOVO", "D023N", "88.5", 2, true
	if err := f.Set(m, img, 30, c); err != nil {
		t.Fatal(err)
	}
	if back := f.Get(m, img, 30); back == nil || *back != *c {
		t.Errorf("riletto %+v, scritto %+v", back, c)
	}
	if a := f.rec(30).Raw(img); a[0] != 2 || a[1] != 4 || f.rec(30).F("pttid").Int(img) != 3 {
		t.Errorf("zona, numero o PTT ID cambiati: % X", a)
	}
	// solo ricezione
	c.TxOff = true
	if err := f.Set(m, img, 30, c); err != nil || !f.Get(m, img, 30).TxOff {
		t.Error("sola ricezione non conservata")
	}
	// frequenza che la radio non può memorizzare
	if f.Set(m, img, 40, &Chan{Rx: 446006255, Tx: 446006255}) == nil || f.Get(m, img, 40) != nil {
		t.Error("accettata una frequenza con gli Hz")
	}
	// via cavo: la scrittura tocca solo le due parti ammesse, la rilettura è uguale
	ctx := context.Background()
	old := bytes.Repeat([]byte{0xFF}, kwx160Size)
	copy(old[kwx160ID:], kwx160o(m).id)
	old[0x1750], old[0x3200] = 0x5A, 0xA5 // fuori dalle parti che si scrivono
	e := f.emu(m, old).(*kwx160Emu)
	goSession(t, m, e, func() error {
		_, err := f.Upload(ctx, m, "EMU", img, func(int, int, string) {})
		return err
	})
	mem := e.image()
	if mem[0x1750] != 0x5A || mem[0x3200] != 0xA5 || !bytes.Equal(mem[0x20:0x1740], img[0x20:0x1740]) || e.writes == 0 {
		t.Error("scrittura: parti della memoria sbagliate")
	}
	var got []byte
	goSession(t, m, f.emu(m, mem), func() error {
		var err error
		got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
		return err
	})
	if !bytes.Equal(got, mem) {
		t.Error("lettura diversa dalla memoria della radio")
	}
	// un'altra radio della famiglia: ci si ferma prima di leggere
	other := kwlModel(t, "kw-tk7160k")
	a, b := newPipe()
	oldOpen := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	go f.emu(m, mem).serve(b)
	_, _, err := f.Download(ctx, other, "EMU", func(int, int, string) {})
	openPortFunc = oldOpen
	a.Close()
	if err == nil {
		t.Error("letta una TK-8160K dalla scheda della TK-7160K")
	}

	// TK-7162: 16 canali senza zone, la posizione è il numero del canale
	m2 := kwlModel(t, "kw-tk7162")
	img2 := bytes.Repeat([]byte{0xFF}, kwx160Size)
	copy(img2[kwx160ID:], kwx160o(m2).id)
	hi := &Chan{Rx: 145500000, Tx: 145500000, Name: "ALTA", Scan: true, Power: m2.powerSem(0)}
	lo := &Chan{Rx: 145600000, Tx: 145000000, Name: "BASSA", TxTone: "88.5", Scan: false, Power: m2.powerSem(1)}
	if err := f.Set(m2, img2, 11, hi); err != nil {
		t.Fatal(err)
	}
	if err := f.Set(m2, img2, 3, lo); err != nil {
		t.Fatal(err)
	}
	if got := kwx160Mem.F("index").Raw(img2)[:8]; !bytes.Equal(got, []byte{1, 12, 0, 0, 1, 4, 0, 1}) {
		t.Errorf("TK-7162, tabella: % X", got)
	}
	for i, want := range map[int]*Chan{11: hi, 3: lo} {
		if back := f.Get(m2, img2, i); back == nil || *back != *want {
			t.Errorf("TK-7162, canale %d: riletto %+v, scritto %+v", i+1, back, want)
		}
	}
	if f.rec(0).F("highpower").Int(img2) != 1 || f.rec(1).F("highpower").Int(img2) != 0 {
		t.Error("TK-7162: bit della potenza")
	}
	if f.Get(m2, img2, 0) != nil || m2.Slots != 16 {
		t.Error("TK-7162: posizioni")
	}
}
