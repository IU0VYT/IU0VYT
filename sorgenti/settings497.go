// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.97: altre password che CHIRP mostra fra le impostazioni e che mancavano
// nelle nostre tabelle (seguito di settings496.go). Posizioni e codifica lette
// dalle strutture dei driver di CHIRP 89f2e95d e controllate sulle sue
// immagini di prova; il confronto delle scritture con CHIRP è in pw497_test.go.
//
//   Yaesu VX-6         0x014E, 4 byte: indice del carattere in «0123456789ABCDEF»,
//                      FF = posizione vuota; quattro caratteri oppure niente
//   Yaesu FT-2900R     0x00D0, 4 byte, stessa forma; da 0 a 4 caratteri
//   Yaesu FT-70D       0x0496, 4 byte, stessa forma, ma quattro cifre oppure
//                      niente (la radio la chiede solo se ha 4 cifre);
//                      0x04EC bit 0: chiedere la password all'accensione
//   BridgeCom BCM-220  0x0002, 10 byte ASCII (lettere e cifre), riempimento 00:
//                      è la password che il programma del costruttore chiede
//                      prima di leggere la radio
//   AnyTone AT-778UV, Retevis RT95, CRT Micron UV, Midland DBR2500, Yedro
//   YC-M04VUS (versioni senza VOX): 0x3240, 6 byte, cifre ASCII con riempimento
//                      00, da 0 a 6 cifre; l'interruttore «password
//                      all'accensione» era già nella tabella di CHIRP

const (
	pwHexDesc   = "Fino a quattro caratteri (cifre e lettere da A a F). Vuota = nessuna password."
	pwHex4Desc  = "Quattro caratteri (cifre e lettere da A a F), oppure vuota (nessuna password)."
	pwFour0Desc = "Quattro cifre, oppure vuota (nessuna password)."
	pwSix0Desc  = "Fino a sei cifre. Vuota = nessuna password."
)

// idxPwDef: password di al massimo n caratteri a partire da off; ogni byte è
// l'indice del carattere in «0123456789ABCDEF» e le posizioni vuote valgono FF.
// write è l'insieme dei caratteri che si possono scrivere.
func idxPwDef(key, label, desc string, off, n int, write string) setDef {
	pad := 0xFF
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}, Pad: &pad}
	for i, c := range "0123456789ABCDEF" {
		enc.Map[string(c)] = i
	}
	for k := 0; k < n; k++ {
		enc.Offs = append(enc.Offs, off+k)
	}
	return setDef{Key: key, Group: "Password", Label: label, ItLabel: label, ItDesc: desc,
		Type: "str", MaxLen: n, Charset: write, Enc: enc}
}

// asciiPw0Def: password di programmazione di n byte ASCII con riempimento 00
func asciiPw0Def(off, n int) setDef {
	d := asciiPwDef(off, n)
	pad := 0
	d.Enc.Pad = &pad
	return d
}

var pw497 *pwAmong

func init() {
	const pwOn = "Password di accensione"
	ft70 := idxPwDef("password_digits", pwOn, pwFour0Desc, 0x0496, 4, "0123456789")
	ft70.MinLen, ft70.EmptyOK = 4, true
	// VX-6: sempre quattro caratteri o niente. CHIRP accetta anche password più corte, ma
	// riempie i posti vuoti con l'indice dello spazio (24h) invece di FF: non si copia.
	vx6 := idxPwDef("password", pwOn, pwHex4Desc, 0x014E, 4, "0123456789ABCDEF")
	vx6.MinLen, vx6.EmptyOK = 4, true
	p := &pwAmong{ids: map[string][]setDef{
		"ys-vx6":    {vx6},
		"ys-ft2900": {idxPwDef("passwd", pwOn, pwHexDesc, 0x00D0, 4, "0123456789ABCDEF")},
		"ys-ft70d": {
			rdtyBool("use_passwd", "Password", "Password all'accensione", "Chiede una password quando si accende la radio.", 0x04EC, 0, false),
			ft70,
		},
		"bc-bcm220": {asciiPw0Def(0x0002, 10)},
	}}
	for _, id := range []string{"at-778uv", "rt-rt95", "crt-micronuv", "mid-dbr2500", "yed-ycm04vus"} {
		d := digitsPwDef("password.digits", pwOn, pwSix0Desc, 0x3240, 6, '0')
		pad := 0
		d.MinLen, d.Enc.Pad = 0, &pad
		p.ids[id] = []setDef{d}
	}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := p.ids[kind]; return ok },
		get: p.table,
	})
	pw497 = p
}
