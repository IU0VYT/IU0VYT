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
	"strings"
	"testing"
)

// 4.65: Hiram (firmware derivato da Ferrite) ha la sua scheda. Radio e scheda
// devono corrispondere: dalla scheda sbagliata non si legge e non si scrive;
// «Identifica» legge con la capofila del gruppo e sceglie la scheda dal segno
// lasciato nell'immagine.
func TestHiramScheda465(t *testing.T) {
	fe, hi := genByID[ferriteID], genByID[hiramID]
	if fe == nil || hi == nil {
		t.Fatal("schede Ferrite / Hiram non registrate")
	}
	f := ferFam{}
	ctx := context.Background()
	rec := ferSetTestRec(424)
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...), build: 0x41}
	undo := ferSetOpen(e)
	// scheda Ferrite, radio con Hiram: rifiuto, niente letto
	if _, _, err := f.Download(ctx, fe, "EMU", noProg); err == nil || !strings.Contains(err.Error(), "modello errato") {
		t.Fatalf("lettura di Hiram dalla scheda Ferrite: %v", err)
	}
	// durante «Identifica» la capofila legge comunque e il segno sceglie la scheda
	img, _, err := f.Download(context.WithValue(ctx, identRunKey{}, true), fe, "EMU", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if !ferDerived(img) || f.Match(fe, img) || !f.Match(hi, img) {
		t.Fatalf("immagine di Hiram: derivata %v, Ferrite %v, Hiram %v", ferDerived(img), f.Match(fe, img), f.Match(hi, img))
	}
	if !identCanMatch(fe) || !identCanMatch(hi) || identShape(fe) != identShape(hi) {
		t.Fatal("Ferrite e Hiram devono stare nello stesso gruppo di «Identifica» e riconoscersi dalla memoria")
	}
	// scheda Hiram: lettura, tabella delle impostazioni, scrittura
	img, note, err := f.Download(ctx, hi, "EMU", noProg)
	if err != nil || note != "" {
		t.Fatalf("lettura dalla scheda Hiram: %v %q", err, note)
	}
	tab := settingsFor(hi.ID, img)
	if tab == nil || !strings.HasSuffix(tab.Class, "-424-d") {
		t.Fatalf("impostazioni di Hiram non offerte (%v)", tab)
	}
	if settingsFor(fe.ID, img) == nil {
		// la tabella si sceglie dall'immagine: la scheda Ferrite non apre mai
		// un'immagine derivata (Match), qui serve solo che non vada in errore
		t.Log("scheda Ferrite senza tabella per un'immagine derivata")
	}
	keys := map[string]*setDef{}
	for i := range tab.Settings {
		keys[tab.Settings[i].Key] = &tab.Settings[i]
	}
	for _, k := range []string{"callsign", "theme", "hfmode", "hfagc", "hflna", "scanresume", "backlight", "pocsagfast"} {
		if keys[k] == nil {
			t.Fatalf("voce %q mancante nella tabella di Hiram", k)
		}
	}
	if n := len(keys["theme"].Options); n != 4 {
		t.Fatalf("temi di Hiram: %d invece di 4", n)
	}
	if v, err := readSetting(keys["callsign"], img); err != nil || v != "IU0VYT" {
		t.Fatalf("nominativo letto: %q %v", v, err)
	}
	if err := writeSetting(keys["callsign"], img, "IU0VYT/P"); err != nil {
		t.Fatal(err)
	}
	if err := writeSetting(keys["hfmode"], img, "1"); err != nil { // USB
		t.Fatal(err)
	}
	want := append([]byte(nil), ferGetSettings(img)...)
	if string(want[:10]) != "IU0VYT/P\x00\x00" || want[109] != 3 {
		t.Fatalf("record dopo le modifiche: % X / %d", want[:10], want[109])
	}
	if _, err := f.Upload(ctx, hi, "EMU", img, noProg); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(e.set, want) {
		t.Fatal("le impostazioni non sono arrivate alla radio con Hiram")
	}
	// file di Hiram scritto dalla scheda Ferrite: immagine non di quella scheda
	if _, err := f.Upload(ctx, fe, "EMU", img, noProg); err == nil {
		t.Fatal("un file di Hiram è stato scritto dalla scheda Ferrite")
	}
	if err := f.quick(ctx, hi, "EMU"); err != nil {
		t.Fatalf("controllo breve, scheda Hiram con Hiram: %v", err)
	}
	if err := f.quick(ctx, fe, "EMU"); err == nil {
		t.Fatal("controllo breve: la scheda Ferrite ha accettato una radio con Hiram")
	}
	undo()

	// radio con Ferrite ufficiale
	e2 := &ferEmu{chans: map[int][]byte{}, proto: 1, set: append([]byte(nil), rec...)}
	defer ferSetOpen(e2)()
	if _, _, err := f.Download(ctx, hi, "EMU", noProg); err == nil || !strings.Contains(err.Error(), "modello errato") {
		t.Fatalf("lettura di Ferrite dalla scheda Hiram: %v", err)
	}
	off, _, err := f.Download(ctx, fe, "EMU", noProg)
	if err != nil || ferDerived(off) || !f.Match(fe, off) || f.Match(hi, off) {
		t.Fatalf("Ferrite ufficiale: %v, derivata %v", err, ferDerived(off))
	}
	if t2 := settingsFor(fe.ID, off); t2 == nil || strings.HasSuffix(t2.Class, "-d") {
		t.Fatal("un Ferrite ufficiale preso per derivato")
	}
	// un'immagine di Hiram forzata sulla scheda Hiram ma con la radio ufficiale: niente scritto
	before := append([]byte(nil), e2.set...)
	if _, err := f.Upload(ctx, hi, "EMU", img, noProg); err == nil || !bytes.Equal(e2.set, before) {
		t.Fatalf("file di Hiram su Ferrite ufficiale: %v", err)
	}
	if err := f.quick(ctx, hi, "EMU"); err == nil {
		t.Fatal("controllo breve: la scheda Hiram ha accettato una radio con Ferrite")
	}
	// la radio simulata della scheda Hiram risponde come un firmware derivato
	if em := f.emu(hi, ferBlankFor(hi)).(*ferEmu); em.build&ferUnofficial == 0 || !ferDerived(em.image()) {
		t.Fatal("radio simulata di Hiram non segnata come derivata")
	}
	// i file «derivati» salvati dalla scheda Ferrite con 4.63 e 4.64 sono della scheda Hiram
	old := ferBlank()
	old[ferDerivedAt] = 1
	if f.Match(fe, old) || !f.Match(hi, old) {
		t.Fatal("un file derivato salvato con la 4.64 deve aprirsi nella scheda Hiram")
	}
}

// TestFerSetTabella465: la tabella ampliata è coerente. Ogni voce sta dentro il
// record, due voci non usano gli stessi bit, e ogni scelta scritta si rilegge
// uguale senza toccare gli altri byte del record.
func TestFerSetTabella465(t *testing.T) {
	type bit struct{ off, b int }
	used := map[bit]string{}
	for _, d := range ferSetDefs {
		if d.off < 0 || d.off >= 424 {
			t.Errorf("%s: posizione %d fuori dal record di 424 byte", d.key, d.off)
		}
		if d.opts != nil && len(d.opts) != len(d.vals) {
			t.Errorf("%s: %d scelte e %d valori", d.key, len(d.opts), len(d.vals))
		}
		for b := 0; b < 8; b++ {
			if d.mask>>b&1 == 0 {
				continue
			}
			k := bit{d.off, b}
			if o := used[k]; o != "" {
				t.Errorf("%s e %s usano lo stesso bit (%d.%d)", o, d.key, d.off, b)
			}
			used[k] = d.key
		}
	}
	for _, d := range ferStrDefs {
		for i := 0; i < d.n; i++ {
			k := bit{d.off + i, 0}
			if o := used[k]; o != "" {
				t.Errorf("%s e %s usano lo stesso byte (%d)", o, d.key, d.off+i)
			}
			used[k] = d.key
		}
	}
	// voci protette dalla radio o non dell'utente: mai nella tabella
	for _, off := range []int{71, 72, 73, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 96, 251, 375, 397, 402, 410, 420, 423} {
		for b := 0; b < 8; b++ {
			if o := used[bit{off, b}]; o != "" {
				t.Errorf("%s tocca il byte %d, che la radio tiene per sé", o, off)
			}
		}
	}
	for _, derived := range []bool{false, true} {
		tab := ferSetTable(424, derived)
		seen := map[string]bool{}
		for i := range tab.Settings {
			d := &tab.Settings[i]
			if seen[d.Key] || d.Group == "" {
				t.Fatalf("voce %q doppia o senza gruppo", d.Key)
			}
			seen[d.Key] = true
			vals := d.Options
			switch d.Type {
			case "bool":
				vals = []string{"true", "false"}
			case "str":
				vals = []string{"", "A1", strings.Repeat("9", d.MaxLen)}
				if d.Enc.Kind == "pos" { // 4.71: posizione fissa
					vals = []string{"JN61FV", "JN61", "41.90280, 12.49640", "-33.86880, 151.20930"}
				}
			}
			for _, v := range vals {
				img := ferBlank()
				for k := ferSetBase; k < ferSetBase+424; k++ {
					img[k] = 0xA5
				}
				ref := append([]byte(nil), img...)
				if err := writeSetting(d, img, v); err != nil {
					t.Fatalf("%s = %q: %v", d.Key, v, err)
				}
				got, err := readSetting(d, img)
				if err != nil || got != v {
					t.Fatalf("%s: scritto %q, riletto %q (%v)", d.Key, v, got, err)
				}
				// fuori dai byte della voce niente cambia
				lo, hi := setDefEnd(d), 0
				_ = lo
				for k := range img {
					if img[k] != ref[k] {
						if hi == 0 {
							hi = k
						}
						if k < ferSetBase || k >= ferSetBase+424 {
							t.Fatalf("%s: scritto fuori dal record (%d)", d.Key, k)
						}
					}
				}
				if d.Type != "str" && hi != 0 {
					diff := 0
					for k := range img {
						if img[k] != ref[k] {
							diff++
						}
					}
					if diff > 1 {
						t.Fatalf("%s: %d byte cambiati", d.Key, diff)
					}
				}
			}
		}
		if !seen["callsign"] || !seen["hfmode"] || !seen["fixedpos"] || !seen["local"] || len(tab.Settings) != len(ferSetDefs)+len(ferStrDefs)+1 {
			t.Fatalf("tabella (derivata %v): %d voci invece di %d", derived, len(tab.Settings), len(ferSetDefs)+len(ferStrDefs)+1)
		}
	}
	// un record più corto (versioni vecchie) non riceve le voci oltre la sua fine
	for _, d := range ferSetTable(345, false).Settings {
		if e := setDefEnd(&d); e > ferSetBase+345 {
			t.Fatalf("%s oltre la fine di un record di 345 byte", d.Key)
		}
	}
}

// TestHiramPassaggi465: Hiram nelle regole dei passaggi di firmware come Ferrite.
func TestHiramPassaggi465(t *testing.T) {
	ok := &rt950CopyInfo{OK: true}
	rest := &rt950CopyInfo{OK: true, Restored: true}
	pend := &rt950CopyInfo{OK: true, Pending: true}
	cases := []struct {
		card, file string
		cp         *rt950CopyInfo
		pass       bool
	}{
		{"hiram", "hiram", nil, true},    // aggiornamento
		{"orig", "hiram", nil, false},    // senza copia intera
		{"orig", "hiram", ok, true},      //
		{"nicfw", "hiram", ok, true},     //
		{"orig", "hiram", pend, false},   // aggiornamento dell'originale in sospeso
		{"hiram", "orig", ok, false},     // manca il ripristino
		{"hiram", "orig", rest, true},    //
		{"hiram", "nicfw", rest, true},   //
		{"hiram", "ferrite", ok, false},  // anche fra Hiram e Ferrite si passa dal ripristino
		{"hiram", "ferrite", rest, true}, //
		{"ferrite", "hiram", ok, false},  //
		{"ferrite", "hiram", rest, true}, //
		{"hiram", "service", nil, true},  // il firmware di servizio si carica sempre
		{"orig", "nicfw", nil, true},     // invariato
		{"ferrite", "orig", rest, true},  // invariato
		{"ferrite", "orig", ok, false},   // invariato
	}
	for _, c := range cases {
		if err := rt950SwapCheck(c.card, c.file, true, c.cp); (err == nil) != c.pass {
			t.Errorf("%s -> %s: %v", c.card, c.file, err)
		}
	}
	for _, c := range [][2]string{{"hiram", "orig"}, {"orig", "hiram"}, {"hiram", "ferrite"}} {
		if err := rt950SwapCheck(c[0], c[1], false, rest); err == nil {
			t.Errorf("%s -> %s ammesso senza le funzioni di scrittura diretta", c[0], c[1])
		}
	}
	if rt950Flavor("", "hiram-tx.btf") != "hiram" || rt950Flavor("", "ferrite-0.9.14.btf") != "ferrite" {
		t.Error("tipo del firmware dal nome del file")
	}
}

// TestHiramPadStock465: tornando da Hiram il firmware originale viene allungato
// fino alla fine della zona che Hiram può occupare; il contenuto di prima resta
// identico e l'aggiunta, una volta decifrata come fa il caricatore, è tutta FF.
func TestHiramPadStock465(t *testing.T) {
	raw := make([]byte, 0x400+0xC0000)
	for i := range raw {
		raw[i] = byte(i*7 + i>>9)
	}
	copy(raw[0x3E0:], "RT-950      ")
	key := raw[rt950BtfKeyAt : rt950BtfKeyAt+16]
	end := ffwBTFMax - rt950BtfBlock
	out, err := rt950PadStockTo(raw, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != ffwBTFMax || len(out)%rt950BtfBlock != 0 {
		t.Fatalf("lunghezza %#x invece di %#x", len(out), ffwBTFMax)
	}
	if !bytes.Equal(out[:len(raw)-rt950BtfBlock], raw[:len(raw)-rt950BtfBlock]) {
		t.Fatal("la parte già cifrata è cambiata")
	}
	// decifrato come il caricatore (tutto cifrato tranne l'ultimo blocco): il vecchio
	// ultimo blocco torna com'era in chiaro, il resto è FF
	dec := append([]byte(nil), out...)
	rt950BtfXor(dec, rt950KeyExpand(key), len(raw)-rt950BtfBlock, len(raw))
	if !bytes.Equal(dec[len(raw)-rt950BtfBlock:len(raw)], raw[len(raw)-rt950BtfBlock:]) {
		t.Fatal("il vecchio ultimo blocco non torna uguale")
	}
	for i := len(raw); i < len(out); i++ {
		if out[i] != 0xFF {
			t.Fatalf("byte %#x dell'aggiunta = %02X", i, out[i])
		}
	}
	// la forma di prima (ritorno da Ferrite) non cambia
	a, _ := rt950PadStock(raw)
	b, _ := rt950PadStockTo(raw, rt950MarkerEnd)
	if !bytes.Equal(a, b) || len(a) != rt950MarkerEnd+rt950BtfBlock {
		t.Fatal("rt950PadStock è cambiata")
	}
	for _, bad := range []int{rt950MarkerEnd - rt950BtfBlock, ffwBTFMax, rt950MarkerEnd + 1} {
		if _, err := rt950PadStockTo(raw, bad); err == nil {
			t.Errorf("fine %#x accettata", bad)
		}
	}
}
