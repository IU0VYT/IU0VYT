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

// 4.79: Kenwood TK-690 / TK-790 / TK-890. CHIRP ha una sola immagine di prova
// (TK-890): per gli altri due modelli si usa la stessa memoria con la loro
// sigla (prima variante di ognuno).
func init() {
	chirpFamilyImage["main.kwx90Fam"] = "Kenwood_TK-890.img"
	chirpImagePatch["kw-tk690"] = func(b []byte) { copy(b[kwx90ID:], "M0690\x01") }
	chirpImagePatch["kw-tk790"] = func(b []byte) { copy(b[kwx90ID:], "M0790\x04") }
}

// chirpEncodeFix (solo prove): la differenza voluta da tk690.py (vedi in testa
// a drv_kwtk690.go): un canale con la frequenza di trasmissione non resta mai
// «solo ricezione».
func (f kwx90Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < kwx90N; i++ {
		a, b := f.rec(i).Raw(ref), f.rec(i).Raw(out)
		if b[0] != 0xFF && b[4] != 0xFF && a[0] != 0xFF && a[4] != 0xFF {
			a[13] &^= 0x20
		}
	}
}

// 4.79: i casi che i confronti con CHIRP non toccano
func TestKenwoodTKx90_479(t *testing.T) {
	m := kwlModel(t, "kw-tk890")
	f := m.Fam.(kwx90Fam)
	img := bytes.Repeat([]byte{0xFF}, kwx90Size)
	copy(img[kwx90ID:], "M0890\x06P\x00\xff\xf0")
	if !f.Match(m, img) || f.Match(kwlModel(t, "kw-tk790"), img) {
		t.Fatal("riconoscimento dell'immagine")
	}
	copy(img[kwx90ID:], "M0890\x05")
	if f.Match(m, img) {
		t.Error("accettata una variante che non esiste")
	}
	copy(img[kwx90ID:], "M0890\x06")
	ch := func(mhz int64, name string) *Chan {
		return &Chan{Rx: mhz, Tx: mhz, Name: name, Scan: true}
	}
	// canali nuovi: entrano nel primo gruppo, nell'ordine in cui si scrivono
	for _, i := range []int{4, 0, 9} {
		if err := f.Set(m, img, i, ch(451000000+int64(i)*12500, "CH")); err != nil {
			t.Fatal(err)
		}
	}
	if got := img[kwx90Limits : kwx90Limits+4]; !bytes.Equal(got, []byte{0, 3, 0xFF, 0xFF}) {
		t.Errorf("tabella dei gruppi: % X", got)
	}
	if got := img[kwx90Belong : kwx90Belong+8]; !bytes.Equal(got, []byte{1, 4, 2, 0, 3, 9, 0xFF, 0xFF}) {
		t.Errorf("tabella dei canali: % X", got)
	}
	// un secondo gruppo messo a mano (come farebbe il programma del costruttore)
	if err := f.Set(m, img, 20, ch(452000000, "G2")); err != nil {
		t.Fatal(err)
	}
	f.putGroups(img, [][]byte{{4, 0, 9}, {20}})
	if got := img[kwx90Limits : kwx90Limits+6]; !bytes.Equal(got, []byte{0, 3, 3, 1, 0xFF, 0xFF}) {
		t.Errorf("due gruppi: % X", got)
	}
	// un canale modificato resta nel suo gruppo e le tabelle non cambiano
	before := append([]byte{}, img[kwx90Limits:kwx90Belong+2*kwx90N]...)
	c := f.Get(m, img, 20)
	c.Name, c.TxTone, c.RxTone, c.Narrow, c.Power = "DUE", "D023I", "88.5", true, 2
	c.Tx = c.Rx + 5000000
	if err := f.Set(m, img, 20, c); err != nil {
		t.Fatal(err)
	}
	if back := f.Get(m, img, 20); back == nil || *back != *c {
		t.Errorf("riletto %+v, scritto %+v", back, c)
	}
	if !bytes.Equal(before, img[kwx90Limits:kwx90Belong+2*kwx90N]) {
		t.Error("tabelle cambiate modificando un canale")
	}
	// ponte scritto al posto di un canale di sola ricezione: torna a trasmettere
	rx := *c
	rx.TxOff = true
	if err := f.Set(m, img, 20, &rx); err != nil || f.rec(20).F("txdisable").Int(img) != 1 || !f.Get(m, img, 20).TxOff {
		t.Error("sola ricezione non scritta")
	}
	if err := f.Set(m, img, 20, c); err != nil || f.rec(20).F("txdisable").Int(img) != 0 {
		t.Error("il bit «solo ricezione» è rimasto su un canale con la trasmissione")
	}
	if err := f.Set(m, img, 30, c); err != nil || f.rec(30).F("txdisable").Int(img) != 0 {
		t.Error("ponte nuovo senza trasmissione")
	}
	// cancellazione: il canale esce dal gruppo, il gruppo rimasto vuoto sparisce
	if err := f.Set(m, img, 20, nil); err != nil || f.Get(m, img, 20) != nil {
		t.Fatal("canale non cancellato")
	}
	if got := img[kwx90Limits : kwx90Limits+4]; !bytes.Equal(got, []byte{0, 4, 0xFF, 0xFF}) {
		t.Errorf("gruppi dopo la cancellazione: % X", got)
	}
	if got := img[kwx90Belong : kwx90Belong+10]; !bytes.Equal(got, []byte{1, 4, 2, 0, 3, 9, 4, 30, 0xFF, 0xFF}) {
		t.Errorf("canali dopo la cancellazione: % X", got)
	}
	if !bytes.Equal(f.name(20).Raw(img), bytes.Repeat([]byte{0xFF}, 16)) {
		t.Error("nome non cancellato")
	}
	// fuori dalla gamma di questa variante (450-490 MHz), o con un passo che la radio non ha
	for _, bad := range []*Chan{ch(495000000, "ALTA"), ch(430000000, "BASSA"), ch(451000100, "PASSO")} {
		if f.Set(m, img, 40, bad) == nil || f.Get(m, img, 40) != nil {
			t.Errorf("accettato %+v", bad)
		}
	}
	// TK-690: solo FM stretta
	m6 := kwlModel(t, "kw-tk690")
	img6 := bytes.Repeat([]byte{0xFF}, kwx90Size)
	copy(img6[kwx90ID:], "M0690\x02")
	if err := f.Set(m6, img6, 0, &Chan{Rx: 39500000, Tx: 39500000, Scan: true}); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m6, img6, 0); g == nil || !g.Narrow || f.rec(0).F("wide").Int(img6) != 0 {
		t.Error("TK-690: il canale non è in FM stretta")
	}
	if f.Set(m6, img6, 1, &Chan{Rx: 50000000, Tx: 50000000}) == nil {
		t.Error("TK-690 K2 (35-43 MHz): accettati 50 MHz")
	}
	// via cavo, memoria senza blocchi vuoti nella prima parte (CHIRP in questo
	// caso manda un 06 in più nella seconda): scrittura e rilettura uguali
	ctx := context.Background()
	full := append([]byte{}, img...)
	for k := 0; k < kwx90LowN; k++ {
		if bytes.Equal(full[k*kwx90LowBlk:(k+1)*kwx90LowBlk], bytes.Repeat([]byte{0xFF}, kwx90LowBlk)) {
			full[k*kwx90LowBlk+kwx90LowBlk-1] = 0xFE
		}
	}
	for _, want := range [][]byte{img, full} {
		old := bytes.Repeat([]byte{0xFF}, kwx90Size)
		copy(old[kwx90ID:], "M0890\x06")
		e := f.emu(m, old).(*kwx90Emu)
		goSession(t, m, e, func() error {
			_, err := f.Upload(ctx, m, "EMU", want, func(int, int, string) {})
			return err
		})
		if !bytes.Equal(e.image(), want) || e.writes != kwx90LowN+kwx90MidN+kwx90HiN {
			t.Errorf("scrittura: memoria diversa (%d blocchi)", e.writes)
		}
		var got []byte
		goSession(t, m, f.emu(m, want), func() error {
			var err error
			got, _, err = f.Download(ctx, m, "EMU", func(int, int, string) {})
			return err
		})
		if !bytes.Equal(got, want) {
			t.Error("lettura diversa dalla memoria della radio")
		}
	}
	// un'altra radio della famiglia: ci si ferma all'identificazione
	a, b := newPipe()
	oldOpen := openPortFunc
	openPortFunc = func(string, int) (Port, error) { return a, nil }
	e := f.emu(m, img).(*kwx90Emu)
	go e.serve(b)
	_, err := f.Upload(ctx, kwlModel(t, "kw-tk790"), "EMU", func() []byte {
		x := append([]byte{}, img...)
		copy(x[kwx90ID:], "M0790\x04")
		return x
	}(), func(int, int, string) {})
	openPortFunc = oldOpen
	a.Close()
	if err == nil || e.writes != 0 {
		t.Errorf("scritta una TK-890 dalla scheda della TK-790: %v", err)
	}
}
