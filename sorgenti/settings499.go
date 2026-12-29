// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.99: password di accensione dei Kenwood TM-D710 e TM-D710G in modo clone, le ultime
// che CHIRP mostra fra le impostazioni e che mancavano (seguito di settings498.go).
// Posizioni lette dalla struttura «block1» del driver tmd710.py di CHIRP 89f2e95d e
// ricontrollate sulle sue due immagini di prova:
//
//   0x0023         chiedere la password all'accensione (0 no, 1 sì)
//   0x002A-0x002F  password: da 0 a 6 cifre fra 1 e 5 (i tasti che la radio usa per
//                  scriverla), riempimento FF
//
// CHIRP accetta la richiesta accesa senza password; qui, dopo ogni modifica, la
// richiesta si spegne da sola se la password è vuota (tmd710Fam.afterSettings).
//
// E il valore delle due password di accensione di cui c'era solo l'interruttore
// (baofeng_uv17Pro.py e radtel_rt880g.py di CHIRP 89f2e95d, posizioni ricontrollate
// sulle immagini di prova):
//
//   Baofeng K6 / K63   0x807D, 3 byte: fino a sei cifre, una per mezzo byte, la prima
//                      nel mezzo byte alto; i posti liberi valgono F
//   Radtel RT-880G     0x001C, 16 byte: fino a sedici cifre ASCII, riempimento FF.
//                      CHIRP accetta ogni carattere stampabile; qui solo le cifre, che
//                      si possono battere sulla tastiera della radio

const (
	d710PwOnOff = 0x0023
	d710PwOff   = 0x002A
	d710PwLen   = 6
	d710PwDesc  = "Fino a sei cifre fra 1 e 5. Vuota = nessuna password: in quel caso la richiesta all'accensione resta spenta."
	k6PwOff     = 0x807D
	rt880PwOff  = 0x001C
	k6PwDesc    = "Fino a sei cifre. Vuota = nessuna password. Accendi la richiesta all'accensione solo dopo aver scritto qui una password."
	rt880PwDesc = "Fino a sedici cifre. Vuota = nessuna password. Accendi la richiesta all'accensione solo dopo aver scritto qui una password."
)

var pw499 *pwAmong

// afterSettings: senza password la richiesta all'accensione non può restare accesa
func (tmd710Fam) afterSettings(img []byte) {
	if len(img) < d710PwOff+d710PwLen {
		return
	}
	for _, b := range img[d710PwOff : d710PwOff+d710PwLen] {
		if b >= '1' && b <= '5' {
			return
		}
	}
	img[d710PwOnOff] = 0
}

func init() {
	pw := digitsPwDef("block1_pswd", "Password di accensione", d710PwDesc, d710PwOff, d710PwLen, '0')
	pad := 0xFF
	pw.MinLen, pw.Enc.Pad, pw.Charset = 0, &pad, "12345"
	for _, c := range "06789" {
		delete(pw.Enc.Map, string(c))
	}
	defs := []setDef{
		rdtyBool("block1_pwdon", "Password", "Password all'accensione", "Chiede una password quando si accende la radio.", d710PwOnOff, 0, false),
		pw,
	}
	// K6: sei mezzi byte, il resto a F
	k6 := digitsPwDef("settings.pwronpwd", "Password di accensione", k6PwDesc, 0, 6, 0)
	padF := 0x0F
	k6.MinLen, k6.Enc.Fmt, k6.Enc.Pad = 0, "nibble", &padF
	k6.Enc.Offs = []int{k6PwOff, k6PwOff, k6PwOff + 1, k6PwOff + 1, k6PwOff + 2, k6PwOff + 2}
	r880 := digitsPwDef("startup_password", "Password di accensione", rt880PwDesc, rt880PwOff, 16, '0')
	r880.MinLen, r880.Enc.Pad = 0, &pad
	p := &pwAmong{ids: map[string][]setDef{"kw-tmd710-clone": defs, "kw-tmd710g-clone": defs,
		"bf-k6": {k6}, "rtl-rt880g": {r880}}}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := p.ids[kind]; return ok },
		get: p.table,
	})
	pw499 = p
}
