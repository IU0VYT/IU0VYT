// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.71: posizione del ponte per ogni canale (colonna «Locatore»).
//
// Alcune radio tengono, accanto a ogni canale, la posizione del ponte: la usano
// per mostrare la distanza e per scegliere da sole i canali vicini (la «Local
// zone» dei firmware Ferrite e Hiram della Radtel RT-950 Pro, l'ordine per
// distanza di OpenGD77). Nel programma la posizione di un canale è un testo:
// il locatore (WW Locator, «QRA locator») oppure le coordinate in gradi decimali
// «latitudine, longitudine». Il locatore è quello delle liste dei ponti (colonna
// «QRA (L)oc» della lista di IK2ANE) e dell'Archivio Ponti.
//
// Il calcolo è quello pubblico del sistema dei locatori (campi di 20° × 10°,
// quadrati di 2° × 1°, quadratini di 5' × 2,5', poi 30" × 15"), scritto da zero.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// locGrid: locatore di 6 caratteri di una posizione in gradi (nord ed est positivi)
func locGrid(lat, lon float64) string {
	x, y := lon+180, lat+90
	// i bordi del mondo stanno nell'ultimo campo
	x = math.Min(math.Max(x, 0), 360-1e-9)
	y = math.Min(math.Max(y, 0), 180-1e-9)
	fx, fy := int(x/20), int(y/10)
	x, y = x-float64(fx)*20, y-float64(fy)*10
	sx, sy := int(x/2), int(y)
	x, y = x-float64(sx)*2, y-float64(sy)
	ux, uy := min(int(x*12), 23), min(int(y*24), 23)
	return string([]byte{byte('A' + fx), byte('A' + fy), byte('0' + sx), byte('0' + sy), byte('A' + ux), byte('A' + uy)})
}

// locGrid8: locatore esteso di 8 caratteri (celle di 30" × 15")
func locGrid8(lat, lon float64) string {
	g := locGrid(lat, lon)
	la, lo, _ := locCentre(g)
	// angolo in basso a sinistra del quadratino, poi decimi di quadratino
	x, y := (lon-(lo-1.0/24))*120, (lat-(la-1.0/48))*240
	ex, ey := min(max(int(x), 0), 9), min(max(int(y), 0), 9)
	return g + string([]byte{byte('0' + ex), byte('0' + ey)})
}

// locCentre: centro di un locatore di 4, 6 o 8 caratteri (maiuscole o minuscole)
func locCentre(s string) (lat, lon float64, ok bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 4 && len(s) != 6 && len(s) != 8 {
		return 0, 0, false
	}
	in := func(c, lo, hi byte) bool { return c >= lo && c <= hi }
	if !in(s[0], 'A', 'R') || !in(s[1], 'A', 'R') || !in(s[2], '0', '9') || !in(s[3], '0', '9') {
		return 0, 0, false
	}
	lon = float64(s[0]-'A')*20 + float64(s[2]-'0')*2
	lat = float64(s[1]-'A')*10 + float64(s[3]-'0')
	wx, wy := 2.0, 1.0 // larghezza e altezza della cella trovata fin qui
	if len(s) >= 6 {
		if !in(s[4], 'A', 'X') || !in(s[5], 'A', 'X') {
			return 0, 0, false
		}
		wx, wy = 2.0/24, 1.0/24
		lon += float64(s[4]-'A') * wx
		lat += float64(s[5]-'A') * wy
	}
	if len(s) == 8 {
		if !in(s[6], '0', '9') || !in(s[7], '0', '9') {
			return 0, 0, false
		}
		wx, wy = wx/10, wy/10
		lon += float64(s[6]-'0') * wx
		lat += float64(s[7]-'0') * wy
	}
	return lat + wy/2 - 90, lon + wx/2 - 180, true
}

// locValid: il testo è un locatore
func locValid(s string) bool {
	_, _, ok := locCentre(s)
	return ok
}

// posParse: posizione da un testo. Vale un locatore (il suo centro) oppure
// «latitudine, longitudine» in gradi decimali con il punto (anche separate da
// «;» o da uno spazio); isLoc dice quale dei due.
func posParse(text string) (lat, lon float64, isLoc, ok bool) {
	t := strings.TrimSpace(text)
	if la, lo, k := locCentre(t); k {
		return la, lo, true, true
	}
	f := strings.FieldsFunc(t, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' })
	if len(f) != 2 {
		return 0, 0, false, false
	}
	la, e1 := strconv.ParseFloat(f[0], 64)
	lo, e2 := strconv.ParseFloat(f[1], 64)
	if e1 != nil || e2 != nil || math.IsNaN(la) || math.IsNaN(lo) || la < -90 || la > 90 || lo < -180 || lo > 180 {
		return 0, 0, false, false
	}
	return la, lo, false, true
}

// posCoords: coordinate come testo, con dec decimali
func posCoords(lat, lon float64, dec int) string {
	return fmt.Sprintf("%.*f, %.*f", dec, lat, dec, lon)
}

// locShow: testo di una posizione letta da una radio. Se la posizione è il
// centro di un locatore, così come la radio lo può memorizzare (same confronta
// due posizioni alla risoluzione della radio), il testo è quel locatore (di 6
// caratteri, oppure di 4 o di 8 se è stato scritto così); altrimenti sono le
// coordinate con dec decimali, così una posizione precisa messa dalla radio o
// da un altro programma non si perde.
func locShow(lat, lon float64, dec int, same func(lat1, lon1, lat2, lon2 float64) bool) string {
	g := locGrid(lat, lon)
	for _, c := range []string{g, g[:4], locGrid8(lat, lon)} {
		if cla, clo, ok := locCentre(c); ok && same(lat, lon, cla, clo) {
			return c
		}
	}
	return posCoords(lat, lon, dec)
}

// locErr: messaggio per una posizione che non si capisce
func locErr(i int) error {
	return fmt.Errorf("canale %d: posizione non valida: scrivi un locatore (es. JN61FV) oppure latitudine e longitudine in gradi (es. 41.9028, 12.4964)", i)
}

// chanLocFam: la radio tiene la posizione del ponte per ogni canale
type chanLocFam interface{ chanLoc(m *genModel) bool }

func modelChanLoc(m *genModel) bool {
	cl, ok := m.Fam.(chanLocFam)
	return ok && cl.chanLoc(m)
}
