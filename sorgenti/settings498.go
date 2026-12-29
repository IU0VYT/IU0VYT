// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
package main

// 4.98: le ultime due password che CHIRP mostra fra le impostazioni e che mancavano
// (seguito di settings497.go). Posizioni lette dalle strutture dei driver di CHIRP
// 89f2e95d (kguv980p.py, anytone_iii.py).
//
//   Wouxun KG-1000G Plus   0x004C, 3 byte: sei cifre, una per mezzo byte, la prima
//                          nel mezzo byte alto del primo byte. CHIRP nella scrittura
//                          perde gli zeri iniziali (li sposta in coda): non si copia.
//   AnyTone AT-5888UV III  0x08A0, 7 byte: cifre ASCII con riempimento 00, da 0 a 7;
//                          0x0859 bit 0: chiedere la password all'accensione. CHIRP
//                          rifiuta la richiesta senza password; qui, dopo ogni
//                          modifica, la richiesta si spegne da sola se la password
//                          è vuota (at5888iiiFam.afterSettings).

const (
	at3PwOff     = 0x08A0
	at3PwLen     = 7
	at3PwOnOff   = 0x0859
	at3PwSize    = 0x8000
	pwSeven0Desc = "Fino a sette cifre. Vuota = nessuna password: in quel caso la richiesta all'accensione resta spenta."
)

var pw498 *pwAmong

// afterSettings: senza password la richiesta all'accensione non può restare accesa
// (la radio chiederebbe una password che non c'è)
func (at5888iiiFam) afterSettings(img []byte) {
	if len(img) < at3PwOff+at3PwLen {
		return
	}
	for _, b := range img[at3PwOff : at3PwOff+at3PwLen] {
		if b >= '0' && b <= '9' {
			return
		}
	}
	img[at3PwOnOff] &^= 1
}

func init() {
	const pwOn = "Password di accensione"
	at3 := digitsPwDef("boot_password", pwOn, pwSeven0Desc, at3PwOff, at3PwLen, '0')
	pad := 0
	at3.MinLen, at3.Enc.Pad = 0, &pad
	// sei cifre in tre byte: Offs ripete ogni byte, prima la metà alta
	kgp := digitsPwDef("oem.mode_psw", pwModeLabel, pwSixDesc, 0, 6, 0)
	kgp.Enc.Fmt, kgp.Enc.Offs = "nibble", []int{0x4C, 0x4C, 0x4D, 0x4D, 0x4E, 0x4E}
	p := &pwAmong{ids: map[string][]setDef{
		"wx-kg1000gplus": {kgp},
		"at-5888uviii": {
			rdtyBool("boot_pw_on", "Password", "Password all'accensione", "Chiede una password quando si accende la radio.", at3PwOnOff, 0, false),
			at3,
		},
	}}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := p.ids[kind]; return ok },
		get: p.table,
	})
	pw498 = p
}
