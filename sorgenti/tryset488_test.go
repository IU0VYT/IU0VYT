// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import "testing"

// 4.88: la prova di scrittura che decide se un canale si può copiare su una
// radio (genTrySet) deve riuscire, su ogni modello che la usa, con un canale
// qualunque dentro la prima banda. Nella 4.87 con RT68D, RT668D, P4 e P64
// falliva sempre («canale 1 fuori dalla memoria»): la memoria di lavoro era
// lunga zero byte e nessun ponte dell'Archivio si poteva copiare su quelle radio.
// Con Kenwood NX-700 / NX-800 e Yaesu FT-7100M la memoria vuota non ha né zone né
// canali: la prova non decide più (tryUndecided) invece di rifiutare tutto.
func TestGenTrySetTutti488(t *testing.T) {
	// radio con le sole frequenze di fabbrica: rifiutare un canale qualunque è giusto
	fixed := map[string]bool{"rt-rb48plus": true, "rt-rt97s": true}
	n := 0
	for _, m := range genModels {
		if _, ok := m.Fam.(interface{ fitBySet() }); !ok || len(m.Bands) == 0 {
			continue
		}
		if fixed[m.ID] {
			continue
		}
		n++
		ok := false
		var last error
		// qualche frequenza della prima banda: passi diversi secondo la radio
		for _, d := range []int64{500000, 1000000, 1025000, 12500, 100000, 0} {
			f := m.Bands[0].Lo + d
			if f >= m.Bands[0].Hi {
				continue
			}
			c := &Chan{Rx: f, Tx: f, Narrow: m.Narrow, Name: "A"}
			if m.NameMax == 0 {
				c.Name = ""
			}
			if last = genTrySet(m, c); last == nil {
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("%s: nessun canale accettato dalla prova di scrittura: %v", m.ID, last)
		}
	}
	if n == 0 {
		t.Fatal("nessun modello con la prova di scrittura")
	}
	t.Logf("%d modelli", n)
}

// un ponte dell'Archivio adattato a una RT68D, RT668D, P4 o P64 non viene più scartato
func TestPonteRT68D488(t *testing.T) {
	for _, id := range []string{"rt-rt68d", "rt-rt668d", "rt-p4", "rt-p64"} {
		m := genByID[id]
		f := m.Bands[0].Lo + 100000
		rep := &Report{}
		if c := genAdapt(&Chan{Rx: f, Tx: f, Name: "Ponte", Narrow: true}, m, "ponte", rep); c == nil {
			t.Errorf("%s: ponte scartato: %v", id, rep.Warnings)
		}
	}
}
