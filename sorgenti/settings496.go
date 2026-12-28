// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.96: password che CHIRP mostra fra le impostazioni e che mancavano nelle
// nostre tabelle (l'estrazione automatica non ne riconosce la codifica: sono
// testi di sole cifre). Le voci si aggiungono in coda alla tabella di CHIRP
// della scheda (pwAmong, come per la TD-M11). Posizioni e codifica lette
// dalle strutture dei driver di CHIRP e controllate sulle sue immagini di
// prova; il confronto delle scritture con CHIRP è in pw496_test.go.
//
// Wouxun (password dei menu della radio, non della programmazione):
//   KG-UVD1P e gemelle   cambio di modo 0x0E4A, ripristino 0x0E50; sei byte,
//                        una cifra per byte (0-9)
//   KG-UV6D / KG-UV6X    0x0F4A e 0x0F50, stessa forma
//   KG-UV8D              0x0822 e 0x0828, sei cifre ASCII; sola lettura: il
//                        driver di CHIRP mostra le impostazioni di questa
//                        radio ma non le scrive
//   KG-UV9D Plus, KG-UV9PX, KG-UV9GX, KG-UV9K, KG-UV9G Pro
//                        ripristino 0x0040, cambio di modo 0x0048, sei cifre
//                        ASCII
//   Sempre sei cifre: «000000» vuol dire nessuna password.
// Yaesu FT-4XR / FT-4XE / FT-4VR / FT-65R / FT-65E / FT-25R:
//   0x2030  password all'accensione: 0 no, 1 sì
//   0x2031  quattro cifre ASCII («----» finché non è mai stata scritta)

const (
	pwModeLabel  = "Password del cambio di modo"
	pwResetLabel = "Password del ripristino"
	pwSixDesc    = "Sei cifre. 000000 = nessuna password."
	pwFourDesc   = "Quattro cifre."
)

// digitsPwDef: password di n cifre esatte a partire da off; ogni cifra vale
// base + cifra (base 0 = valore della cifra, base '0' = ASCII). I byte che non
// sono cifre non si mostrano (password mai scritta).
func digitsPwDef(key, label, desc string, off, n int, base byte) setDef {
	const digits = "0123456789"
	enc := &setEnc{Kind: "str", Fmt: "skip", Map: map[string]int{}}
	for i, c := range digits {
		enc.Map[string(c)] = int(base) + i
	}
	for k := 0; k < n; k++ {
		enc.Offs = append(enc.Offs, off+k)
	}
	return setDef{Key: key, Group: "Password", Label: label, ItLabel: label, ItDesc: desc,
		Type: "str", MaxLen: n, MinLen: n, Charset: digits, Enc: enc}
}

func wxPwDefs(mode, reset int, base byte, ro bool) []setDef {
	d := []setDef{
		digitsPwDef("pw_mode", pwModeLabel, pwSixDesc, mode, 6, base),
		digitsPwDef("pw_reset", pwResetLabel, pwSixDesc, reset, 6, base),
	}
	d[0].RO, d[1].RO = ro, ro
	return d
}

func init() {
	ft4 := []setDef{
		rdtyBool("use_passwd", "Password", "Password all'accensione", "Chiede una password quando si accende la radio.", 0x2030, 0, false),
		digitsPwDef("passwd", "Password di accensione", pwFourDesc, 0x2031, 4, '0'),
	}
	p := &pwAmong{ids: map[string][]setDef{
		"wx-kguvd1p":    wxPwDefs(0x0E4A, 0x0E50, 0, false),
		"wx-kguv6":      wxPwDefs(0x0F4A, 0x0F50, 0, false),
		"wx-kguv8d":     wxPwDefs(0x0822, 0x0828, '0', true),
		"wx-kguv9dplus": wxPwDefs(0x0048, 0x0040, '0', false),
		"wx-kguv9px":    wxPwDefs(0x0048, 0x0040, '0', false),
		"wx-kguv9gx":    wxPwDefs(0x0048, 0x0040, '0', false),
		"wx-kguv9k":     wxPwDefs(0x0048, 0x0040, '0', false),
		"wx-kguv9gpro":  wxPwDefs(0x0048, 0x0040, '0', false),
	}}
	for _, id := range []string{"ys-ft4xr", "ys-ft4xe", "ys-ft4vr", "ys-ft65r", "ys-ft65e", "ys-ft25r", "ys-ft65r-s3", "ys-ft65e-s3", "ys-ft25r-s3"} {
		p.ids[id] = ft4
	}
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { _, ok := p.ids[kind]; return ok },
		get: p.table,
	})
	pw496 = p
}

var pw496 *pwAmong
