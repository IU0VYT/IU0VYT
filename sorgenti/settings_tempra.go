// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.72: impostazioni della BJ-8300 con il firmware TEMPRA.
//
// La tabella di base (classe «BJ8300» di settings_chirp.json) viene dal modulo
// dell'autore per CHIRP, passato da chirpsettings.py: da lì sono state tolte le
// voci di taratura (correzione del quarzo, frequenza PWM della luce, guadagno
// del modem), il guadagno del microfono (l'ordine delle scelte dipende dalla
// taratura della singola radio) e i byte delle somme di controllo, che si
// rifanno qui (tempraFam.afterSettings).
//
// A quella tabella si aggiungono, per ogni banco, il nome e i tre interruttori
// «attivo sull'ascolto A / B / C» (testata e record dei banchi, drv_tempra.go).
// Le voci che vivono nei record di TEMPRA esistono solo nei file letti con
// questa scheda; un record che la radio non ha mai scritto viene prima reso
// valido con i valori predefiniti (tpMaterialize).

import (
	"fmt"
	"strings"
	"sync"
)

var (
	tpSetOnce sync.Once
	tpSetTab  *setTable
)

func tpSettings() *setTable {
	tpSetOnce.Do(func() {
		base := chirpSettings()["BJ8300"]
		if base == nil {
			return
		}
		t := &setTable{Class: base.Class, Size: base.Size, Source: "modulo dell'autore di TEMPRA per CHIRP (solo i fatti)"}
		t.Settings = append(t.Settings, base.Settings...)
		cm := map[string]int{}
		charset := ""
		for c := 32; c < 127; c++ {
			cm[string(rune(c))] = c
			charset += string(rune(c))
		}
		pad := 0
		for n := 0; n < tpBanks; n++ {
			group := fmt.Sprintf("Banchi/Banco %d", n+1)
			offs := make([]int, tpNameLen)
			for i := range offs {
				offs[i] = tpBankOff(n) + 4 + i
			}
			t.Settings = append(t.Settings, setDef{Key: fmt.Sprintf("bank_%d_name", n+1), Group: group, Label: "Nome", ItLabel: "Nome",
				Type: "str", MaxLen: tpNameLen, Charset: charset, Enc: &setEnc{Kind: "str", Offs: offs, Map: cm, Pad: &pad}})
			for w, lbl := range []string{"Attivo sull'ascolto A", "Attivo sull'ascolto B", "Attivo sull'ascolto C"} {
				off, bit := tpBlobBase+tpWatchMaskAt[w]+n/8, byte(1)<<uint(n%8)
				zero, one := "00", fmt.Sprintf("%02x", bit)
				t.Settings = append(t.Settings, setDef{Key: fmt.Sprintf("bank_%d_enabled%s", n+1, []string{"", "_b", "_c"}[w]), Group: group, Label: lbl, ItLabel: lbl,
					Type: "bool", Enc: &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(off), one}}, Table: []*string{&zero, &one}}})
			}
		}
		tpSetExtra(t, base, cm)
		tpSetTab = t
		// senza le voci che, con C sul lato B, appartengono alla radio
		nb := &setTable{Class: t.Class, Size: t.Size, Source: t.Source}
		for _, d := range t.Settings {
			if !tpOnBKeys(d.Key) {
				nb.Settings = append(nb.Settings, d)
			}
		}
		tpSetTabOnB = nb
	})
	return tpSetTab
}

// ---------------------------------------------------------------- 4.73
//
// Voci aggiunte nella 4.73, dai fatti del modulo dell'autore:
//   - testi di APRS (nominativo, destinatario, messaggio) e di Morse (messaggio):
//     nel record stanno il testo e, in un altro byte, la sua lunghezza. Qui il
//     testo è una voce normale chiusa da uno zero; la lunghezza si rifà dopo ogni
//     modifica (tpTextSeal) e prima di mostrare le voci il resto del campo viene
//     azzerato (tpTextCanon). Nominativo e destinatario in maiuscolo, con le sole
//     lettere e cifre (e il «-» del destinatario), come li tiene la radio.
//     Il numero progressivo dei messaggi (byte 9 di APR1) resta della radio.
//   - canale di C (WTC1, byte 6-7, da zero);
//   - VFO di C: le stesse voci del VFO B, nel primo dei due VFO del record VFC1
//     (stessa struttura di 32 byte). Se la radio non ha ancora il record, nasce
//     come copia del VFO B, come fa la radio la prima volta (tpVfcMaterialize).
//     Con C sul lato B (WTC1, byte 8) modo, canale e VFO di C sono della radio:
//     quelle voci non si mostrano (in scrittura quei dati restano comunque quelli
//     della radio: tpUploadVfc, tpUploadWatch).

var tpSetTabOnB *setTable

const (
	tpCallChars  = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	tpMorseChars = tpCallChars + " !\"$&'()+,-./:;=?@"
	tpMsgMax     = 37
)

type tpText struct {
	key, group, label string
	base, n           int // record nel file e sua lunghezza
	magic             string
	lenAt, at, size   int
	chars             string
	call              bool // maiuscolo, solo i caratteri ammessi
}

var tpTexts = func() []tpText {
	aprs := ""
	for c := 32; c < 127; c++ {
		if !strings.ContainsRune("{|~", rune(c)) {
			aprs += string(rune(c))
		}
	}
	return []tpText{
		{"aprs_callsign", "APRS (SMS)", "Nominativo", tpAprsBase, tpAprsLen, "APR1", 4, 10, 6, tpCallChars, true},
		{"aprs_to", "APRS (SMS)", "Destinatario dei messaggi", tpAprsBase, tpAprsLen, "APR1", 5, 16, 9, tpCallChars + "-", true},
		{"aprs_message", "APRS (SMS)", "Ultimo messaggio", tpAprsBase, tpAprsLen, "APR1", 6, 25, tpMsgMax, aprs, false},
		{"morse_message", "Morse", "Ultimo messaggio", tpMorseBase, tpMorseLen, "MRS1", 4, 8, tpMsgMax, tpMorseChars, false},
	}
}()

// tpOnBKeys: voci che non si mostrano mentre C è sul lato B
func tpOnBKeys(key string) bool {
	return key == "watch_c_mode" || key == "watch_channel_c" || strings.HasPrefix(key, "vfo_c_") || strings.HasPrefix(key, "vfo.c.")
}

// tpCOnB: nella radio C è sul lato B (record WTC1 valido con il byte 8 diverso da zero)
func tpCOnB(img []byte) bool {
	if !tpFull(img) {
		return false
	}
	w := img[tpWatchBase : tpWatchBase+tpBlock]
	return tpRecOK(w, "WTC1", tpWatchLen) && w[8] != 0
}

func tpSetExtra(t *setTable, base *setTable, cm map[string]int) {
	zero := 0
	for _, x := range tpTexts {
		offs := make([]int, x.size)
		for i := range offs {
			offs[i] = x.base + x.at + i
		}
		t.Settings = append(t.Settings, setDef{Key: x.key, Group: x.group, Label: x.label, ItLabel: x.label,
			Type: "str", MaxLen: x.size, Charset: x.chars, Enc: &setEnc{Kind: "str", Fmt: "skip", Offs: offs, Map: cm, Pad: &zero}})
	}
	const cGroup = "VFO A/B/C Channel/VFO C Channel"
	t.Settings = append(t.Settings, setDef{Key: "watch_channel_c", Group: cGroup, Label: "Canale di C (CH-C)", ItLabel: "Canale di C (CH-C)",
		Type: "int", Min: 1, Max: 960, Enc: &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(tpWatchBase + 6), "ffff"}}, Num: 1, Den: 1, Add: -1}})
	// VFO di C: le voci del VFO B (0x8020) spostate sul primo VFO di VFC1
	const vfoB = 0x8020
	for _, d := range base.Settings {
		if d.Group != "VFO A/B/C Channel/VFO B Channel" || d.Enc == nil || !(strings.HasPrefix(d.Key, "vfo_b_") || strings.HasPrefix(d.Key, "vfo.b.")) {
			continue
		}
		e := *d.Enc
		e.Fields = nil
		ok := true
		for _, f := range d.Enc.Fields {
			off, _ := f[0].(float64)
			if int(off) < vfoB || int(off) >= vfoB+32 {
				ok = false
			}
			e.Fields = append(e.Fields, [2]interface{}{off - vfoB + float64(tpVfcBase+4), f[1]})
		}
		if !ok {
			continue
		}
		c := d
		c.Enc = &e
		c.Group = cGroup
		c.Key = strings.Replace(strings.Replace(d.Key, "vfo_b_", "vfo_c_", 1), "vfo.b.", "vfo.c.", 1)
		t.Settings = append(t.Settings, c)
	}
}

// tpVfcMaterialize: il record del VFO di C, se manca, nasce con C e il VFO B
// messo da parte uguali al VFO B (come la radio la prima volta)
func tpVfcMaterialize(img []byte) {
	if !tpFull(img) || tpRecOK(img[tpVfcBase:tpVfcBase+2*tpBlock], "VFC1", tpVfcLen) {
		return
	}
	blk := img[tpVfcBase : tpVfcBase+2*tpBlock]
	for i := range blk {
		blk[i] = 0xFF
	}
	copy(blk, "VFC1")
	copy(blk[4:], img[0x8020:0x8040])
	copy(blk[36:], img[0x8020:0x8040])
	tpSeal(blk, tpVfcLen)
}

// tpTextCanon: i byte oltre la lunghezza dichiarata azzerati, così il testo si
// legge fino al primo zero. Il significato per la radio non cambia
func tpTextCanon(img []byte) {
	if !tpFull(img) {
		return
	}
	for _, x := range tpTexts {
		rec := img[x.base : x.base+x.n]
		if !tpRecOK(rec, x.magic, x.n) {
			continue
		}
		n := min(int(rec[x.lenAt]), x.size)
		rec[x.lenAt] = byte(n)
		for i := n; i < x.size; i++ {
			rec[x.at+i] = 0
		}
		tpSeal(rec, x.n)
	}
}

// tpTextSeal: dopo una modifica, testo ripulito e lunghezza rifatta
func tpTextSeal(img []byte) {
	for _, x := range tpTexts {
		rec := img[x.base : x.base+x.n]
		if string(rec[:4]) != x.magic {
			continue
		}
		f := rec[x.at : x.at+x.size]
		var out []byte
		for _, c := range f {
			if c == 0 {
				break
			}
			if x.call {
				if c >= 'a' && c <= 'z' {
					c -= 32
				}
				if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c == '-' && strings.ContainsRune(x.chars, '-')) {
					continue
				}
			}
			out = append(out, c)
		}
		for i := range f {
			f[i] = 0
		}
		copy(f, out)
		rec[x.lenAt] = byte(len(out))
	}
}

// tpCanon: i byte delle impostazioni proprie di TEMPRA portati nella forma che
// TEMPRA stesso scrive. Molte voci sono tenute come «segno + valore» in byte che
// il firmware di serie non usa: senza il segno (radio dove la voce non è mai
// stata cambiata, o dopo un ripristino di fabbrica) la radio usa il valore
// predefinito, e qui il byte diventa segno + valore predefinito. Il significato
// per la radio non cambia; così ogni voce si legge e si scrive per intero.
//
//	0x9022 soglia della scansione: 0xD0 + 0-8 (predefinito S1)
//	0x9031 «noise gate»: 0xE8 + 0-4 (predefinito 1)
//	0x9032 riduzione del rumore: 0-4 (predefinito 1)
//	0x9034 espansore e de-enfasi: 0xC0 + de-enfasi spenta (bit 2) + livello (bit 0-1)
//	0x9035 compressore: 0-3 (predefinito 0); 0x9036 AGC del microfono: 0-1 (0)
//	0x9039 luminosità: 0-4 (0)
//	0x903A, 0x903C equalizzatori: 10 nei bit 7-6, acuti nei bit 5-3, bassi nei bit 2-0
//	0x903F decodifica APRS: 0xB1 spenta, 0xB0 accesa (predefinita)
func tpCanon(img []byte) {
	if len(img) < 0x9040 {
		return
	}
	if b := img[0x9022]; b < 0xD0 || b > 0xD8 {
		img[0x9022] = 0xD0
	}
	if b := img[0x9031]; b&0xF8 != 0xE8 || b&7 > 4 {
		img[0x9031] = 0xE9
	}
	if img[0x9032] > 4 {
		img[0x9032] = 1
	}
	if img[0x9034]&0xF0 != 0xC0 {
		img[0x9034] = 0xC0
	}
	if img[0x9035] > 3 {
		img[0x9035] = 0
	}
	if img[0x9036] > 1 {
		img[0x9036] = 0
	}
	if img[0x9039] > 4 {
		img[0x9039] = 0
	}
	for a, trebles := range map[int]byte{0x903A: 6, 0x903C: 7} {
		if b := img[a]; b&0xC0 != 0x80 || b>>3&7 >= trebles {
			img[a] = 0x80
		}
	}
	if img[0x903F] != 0xB1 {
		img[0x903F] = 0xB0
	}
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == tempraID && tpSettings() != nil },
		get: func(kind string, img []byte) *setTable {
			// i record mai scritti dalla radio diventano record validi con i
			// valori predefiniti: le voci che ci vivono si leggono e si cambiano
			// come le altre
			tpMaterialize(img)
			tpCanon(img)
			tpTextCanon(img)
			t := tpSettings()
			if t == nil {
				return nil
			}
			if tpCOnB(img) {
				t = tpSetTabOnB
			} else {
				tpVfcMaterialize(img)
			}
			return fitSetTable(genByID[tempraID], t, img)
		},
	})
}
