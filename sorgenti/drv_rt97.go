// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.95: ripetitore Retevis RT97 nelle versioni a frequenze libere (VHF 136-174 MHz, UHF
// 400-520 e 450-520 MHz, 350-390 MHz), dal programma del costruttore «RT97» 1.5 (scheda dei
// fatti: ANALISI_Retevis_RT48_RT648_RT97_2026-12-28.md). La radio è la stessa della RT97S
// (drv_rt97s.go): stesso saluto, stesso identificativo «P3118», stessa memoria. Cambia ciò
// che la scheda RT97S, come CHIRP, non gestisce:
//   - il sesto byte della memoria (0x0005) dice la gamma della radio: 0x13 = 400-520 MHz,
//     0x33 = 136-174 MHz, 0x43 = 450-520 MHz, 0x53 = 350-390 MHz. Le frequenze di un canale
//     devono stare nella gamma della radio letta;
//   - byte 14 del canale, bit 0-1: verso dello scostamento (0 = trasmissione uguale alla
//     ricezione, 1 = trasmissione più in basso, 2 = più in alto); il programma lo calcola
//     dalle due frequenze a ogni scrittura, e qui si fa lo stesso;
//   - byte 14, bit 2: canale in scansione.
// Gli altri bit del canale (blocco del canale occupato, PTT ID, segnalazione, VOX,
// scrambler / compander) restano come sono; in un canale nuovo sono a zero.

import "fmt"

type rt97Fam struct{ rt97sFam }

// gamma della radio dal byte 0x0005 della memoria
var rt97Ranges = map[byte]band{
	0x13: {400000000, 520000000},
	0x33: {136000000, 174000000},
	0x43: {450000000, 520000000},
	0x53: {350000000, 390000000},
}

const rt97Note = "Ripetitore: 16 canali senza nome, con ricezione e trasmissione libere dentro la gamma della radio (VHF 136-174 MHz, UHF 400-520 o 450-520 MHz, oppure 350-390 MHz: " +
	"la gamma si legge dalla radio). Le frequenze sono quelle viste dal ripetitore; chi lo usa fa il contrario. " +
	"Protocollo e memoria ricavati dal programma del costruttore e dal driver di CHIRP della RT97S, che è la stessa radio. " +
	"«Identifica» non lo cerca, la scheda si sceglie a mano. Non provato su una radio vera: prima la sola lettura."

func init() {
	genRegister(&genModel{ID: "rt-rt97", Vendor: "Retevis", Model: "RT97", RClass: "IU0VYT_Retevis_RT97", NoChirp: true, Name: "Retevis RT97",
		Slots: 16, First: 1, NameMax: 0, Narrow: true, NoTxOff: true, HasScan: true, DCS: dtcsCodes,
		Powers: []genPower{{"Bassa", 0, 2}, {"Alta", 0, 0}},
		Bands:  []band{{136000000, 174000000}, {350000000, 390000000}, {400000000, 520000000}}, Baud: 9600, Fam: rt97Fam{},
		Notes: rt97Note})
}

// Locked: nessun canale fisso (i limiti di gamma li controlla Set, che vede la memoria)
func (rt97Fam) Locked(m *genModel, i int, old, want *Chan) error { return nil }

// rt97Range: la gamma della radio a cui appartiene la memoria; ok falso se il byte non è
// uno dei quattro conosciuti (memoria non letta da una radio): allora valgono le gamme
// della scheda. Come per le Baofeng BF-T9 (drv_bfd.go), il controllo è in Set perché
// dipende dalla memoria letta
func rt97Range(img []byte) (band, bool) {
	if len(img) > 5 {
		if b, ok := rt97Ranges[img[5]]; ok {
			return b, true
		}
	}
	return band{}, false
}

func (f rt97Fam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.rt97sFam.Get(m, img, i)
	if c != nil {
		c.Scan = f.rec(i).Raw(img)[14]&0x04 != 0
	}
	return c
}

func (f rt97Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
		return nil
	}
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if !f.toneOK(t, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	if rg, ok := rt97Range(img); ok {
		for _, fq := range []int64{c.Rx, c.Tx} {
			if fq < rg.Lo || fq > rg.Hi {
				return fmt.Errorf("%s MHz fuori dalla gamma di questa radio (%s-%s MHz)", fmtMHzShort(fq), fmtMHzShort(rg.Lo), fmtMHzShort(rg.Hi))
			}
		}
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !f.used(img, i) {
		r.Fill(img, 0x00)
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	r.F("txfreq").SetInt(img, c.Tx/10)
	r.F("txtone").SetInt(img, rt97sToneEnc(t))
	r.F("rxtone").SetInt(img, rt97sToneEnc(rt))
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("highpower").SetBool(img, m.powerIndex(c.Power) == 1)
	raw := r.Raw(img)
	b := raw[14] &^ 0x07
	switch {
	case c.Tx < c.Rx:
		b |= 1
	case c.Tx > c.Rx:
		b |= 2
	}
	if c.Scan {
		b |= 0x04
	}
	out := append([]byte{}, raw...)
	out[14] = b
	r.SetRaw(img, out)
	return nil
}
