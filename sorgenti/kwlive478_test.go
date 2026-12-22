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
	"fmt"
	"strings"
	"testing"
)

// 4.78: Kenwood TM-G707 e TM-V7 (comandi e campi della TH-G71, dal driver
// kenwood_live.py di CHIRP). Canali numerati da 1; TM-V7: due banchi, primo
// numero dei comandi 0 = VHF, 1 = UHF; campi 9 e 11 «0» e «000» come CHIRP;
// lo scostamento del ponte si scrive (CHIRP lo lascia vuoto)
func TestKwliveV7G707_478(t *testing.T) {
	for id, x := range map[string]struct {
		spec, get, name string
		rx              int64
	}{
		"kw-tmg707":   {"0,0,005,00145600000,0,2,0,1,0,0,09,000,09,000600000,0", "MR 0,0,005", "MNA 0,005", 145600000},
		"kw-tmv7-vhf": {"0,0,005,00145600000,0,2,0,1,0,0,09,000,09,000600000,0", "MR 0,0,005", "MNA 0,005", 145600000},
		"kw-tmv7-uhf": {"1,0,005,00431600000,0,2,0,1,0,0,09,000,09,000600000,0", "MR 1,0,005", "MNA 1,005", 431600000},
	} {
		m := kwlModel(t, id)
		f := m.Fam.(kwlFam)
		if m.First != 1 || m.NameMax != 7 {
			t.Fatalf("%s: prima posizione %d, nome di %d caratteri", id, m.First, m.NameMax)
		}
		img := kwlBlank(m)
		c := &Chan{Rx: x.rx, Tx: x.rx - 600000, TxTone: "88.5", Scan: true, Name: "R0ALFA7"}
		if err := f.Set(m, img, 4, c); err != nil { // quinta posizione = canale 5 della radio
			t.Fatal(id, err)
		}
		if got := kwlText(f.rec(img, 4)[kwlSpecAt:]); got != x.spec {
			t.Errorf("%s: testo del canale\n  %s\nvoluto\n  %s", id, got, x.spec)
		}
		if back := f.Get(m, img, 4); back == nil || *back != *c {
			t.Errorf("%s: riletto %+v, scritto %+v", id, back, c)
		}
		if get, name, _ := kwlCmds(kwlo(m), 4); get != x.get || name != x.name {
			t.Errorf("%s: comandi %q, %q", id, get, name)
		}
		// niente frequenza di trasmissione separata, niente DCS, niente 69,3 Hz
		for _, bad := range []*Chan{
			{Rx: x.rx, Tx: x.rx + 40000000, Scan: true},
			{Rx: x.rx, Tx: x.rx, TxTone: "D023N", RxTone: "D023N", Scan: true},
			{Rx: x.rx, Tx: x.rx, TxTone: "69.3", Scan: true},
		} {
			if f.Set(m, kwlBlank(m), 0, bad) == nil {
				t.Errorf("%s: accettato %+v", id, bad)
			}
		}
		// giro via cavo: lettura, scrittura dei soli canali cambiati, rilettura
		base := kwlBlank(m)
		for i := 0; i < 6; i++ {
			if err := f.Set(m, base, i, &Chan{Rx: x.rx + int64(i)*12500, Tx: x.rx + int64(i)*12500, Scan: true, Name: "CH" + string(rune('A'+i))}); err != nil {
				t.Fatal(err)
			}
		}
		emu := f.emu(m, base).(*kwlEmu)
		old := openPortFunc
		openPortFunc = func(name string, baud int) (Port, error) {
			a, b := newPipe()
			a.baud = baud
			go emu.serve(b)
			return a, nil
		}
		got, _, err := f.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("%s: lettura: %v", id, err)
		}
		want := append([]byte{}, got...)
		f.Set(m, want, 1, nil)
		f.Set(m, want, 2, &Chan{Rx: x.rx, Tx: x.rx - 600000, TxTone: "88.5", Scan: true, Name: "R0"})
		f.Set(m, want, m.Slots-1, &Chan{Rx: x.rx, Tx: x.rx, Scan: true, Name: "ULTIMO"})
		if _, err := f.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
			t.Fatal(id, err)
		}
		if !bytes.Equal(emu.image(), want) {
			t.Fatalf("%s: memoria della radio diversa da quella scritta", id)
		}
		bank := x.get[3:4]
		for _, l := range emu.log {
			if !strings.HasPrefix(l, "MW "+bank+",") && !strings.HasPrefix(l, "MNA "+bank+",") {
				t.Errorf("%s: comando per un altro banco: %s", id, l)
			}
			for _, n := range []string{",001", ",004", ",005", ",006"} {
				if strings.Contains(l, n+",") || strings.HasSuffix(l, n) {
					t.Errorf("%s: scritto un canale non cambiato: %s", id, l)
				}
			}
		}
		if last := emu.log[len(emu.log)-1]; !strings.Contains(last, fmt.Sprintf(",%03d", m.Slots)) {
			t.Errorf("%s: ultimo canale scritto con %q", id, last)
		}
		openPortFunc = old
	}
	// le due schede della TM-V7 non si scambiano i file; la radio simulata di un banco rifiuta l'altro
	v, u := kwlModel(t, "kw-tmv7-vhf"), kwlModel(t, "kw-tmv7-uhf")
	if v.Fam.Match(u, kwlBlank(v)) || u.Fam.Match(v, kwlBlank(u)) || !v.Fam.Match(v, kwlBlank(v)) {
		t.Error("i file delle due schede della TM-V7 devono essere distinti")
	}
	if r := (&kwlEmu{m: v, img: kwlBlank(v)}).answer("MR 1,0,005"); r != "N" {
		t.Errorf("banco sbagliato: %q", r)
	}
}
