//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Differenze volute da retevis_rt21.py di CHIRP (4.90, solo prove)

// chirpRefFix: RT86A, scansione e potenza (CHIRP le cerca nel posto sbagliato, vedi
// drv_rt21.go): si confrontano gli altri campi; questi due li prova TestRT86A490
func (rt21Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) {
	if m.ID == "rt-rt86a" && g != nil {
		c.Power, c.Scan = -1, g.Scan
	}
}

// chirpEncodeFix: quando un canale si cancella, CHIRP scrive FF su tutti i 16 byte, anche
// sugli ultimi tre, che nelle radio «reserved» sono impostazioni generali (guida vocale,
// squelch, TOT…): qui restano com'erano. Per la RT86A anche scansione e potenza.
func (f rt21Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	o := rt21o(m)
	if !o.reserved {
		return
	}
	for i := 0; i < m.Slots; i++ {
		r := f.rec(m, i)
		at := r.Off
		for k := at + 13; k < at+16; k++ {
			if ref[k] == 0xFF && out[k] == base[k] { // canale cancellato (e magari poi riscritto)
				ref[k] = base[k]
			}
		}
		if m.ID == "rt-rt86a" {
			if out[at+12] == base[at+12] || (ref[at+12]^out[at+12])&^0x20 == 0 {
				ref[at+12] = out[at+12] // bit «alta»: nella RT86A non è la potenza
			}
			ref[0x290+i] = out[0x290+i]
			ref[0x330+i] = base[0x330+i]
		}
	}
	if m.ID == "rt-rt86a" {
		copy(ref[0x1F0:0x1F4], base[0x1F0:0x1F4])
		copy(ref[0x200:0x204], out[0x200:0x204])
	}
}
