// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// btech.py (classi BTech, BTechColor, BTechGMRS, BTechColorWP e i loro modelli).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

import (
	"fmt"
	"strconv"
)

// 4.50: veicolari della famiglia di btech.py (punto 5 dell'ordine dei lavori):
// BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-50X1,
// GMRS-50V2, GMRS-20V2; QYT KT8900, KT8900R, KT-UV980, KT7900D, KT8900D, KT5800,
// KT980PLUS, KT-WP12, KT-5000; WACCOM MINI-8900; LUITON LT-588UV; Anysecu
// WP-9900; Radioddity DB25-G. Stesso dialogo e stessa memoria dei canali del
// portatile QYT KT-8R (drv_kt8r.go, dove sta il codice comune): cambiano la
// chiave, l'identificativo, i livelli di potenza, la lunghezza dei nomi e il
// posto delle gamme di frequenza.

// regole GMRS dei modelli di btech.py (il canale come lo mostra CHIRP)
const (
	btmGmrs50X1 = 1 + iota // canali 1-30 fissi, gli altri solo in ricezione
	btmGmrsV2              // GMRS-50V2 e GMRS-20V2: fuori dalle frequenze GMRS solo ricezione
	btmGmrsDB25            // DB25-G: regole solo sulle frequenze GMRS
)

// btmGmrsView: come get_memory di btech.py per i modelli GMRS
func btmGmrsView(m *genModel, i int, c *Chan) {
	simplex := func() { c.Tx, c.TxOff = c.Rx, false }
	off := func() { c.Tx, c.TxOff = c.Rx, true }
	plus5 := func() {
		// ponti GMRS: simplex oppure +5 MHz
		if !c.TxOff && c.Tx > c.Rx {
			c.Tx = c.Rx + 5000000
		} else {
			simplex()
		}
	}
	low := m.powerSem(2)
	switch btmo(m).gmrs {
	case btmGmrs50X1:
		if i < 1 || i > 30 {
			off()
			return
		}
		if inI64(btGmrs2017, c.Rx) {
			c.Rx = btGmrs2017[i-1]
		}
		switch {
		case i <= 7:
			simplex()
			c.Power = low
		case i <= 14:
			off()
		case i <= 22:
			simplex()
		default:
			c.Tx, c.TxOff = c.Rx+5000000, false
		}
	case btmGmrsV2, btmGmrsDB25:
		switch {
		case inI64(btGmrsF1, c.Rx):
			simplex()
			if btmo(m).gmrs == btmGmrsV2 {
				c.Power = low
			}
		case inI64(btGmrsF2, c.Rx):
			off()
		case inI64(btGmrsF3, c.Rx):
			plus5()
		default:
			if btmo(m).gmrs == btmGmrsV2 {
				off()
			}
		}
	}
}

func btmW(w float64) string { return strconv.FormatFloat(w, 'f', -1, 64) }

func init() {
	const how = "Veicolare: collega il cavo di programmazione alla presa del microfono o a quella sul retro (secondo il modello), " +
		"poi accendi la radio. "
	const tail = " Le gamme di frequenza sono quelle impostate nella radio. Scrambler, blocco del canale occupato, PTT ID, " +
		"segnalazione e silenziamento dell'altoparlante dei canali si conservano. Driver di CHIRP (sperimentale), provato " +
		"con una radio simulata: prima la sola lettura."
	const gmrsNote = "Radio GMRS per gli Stati Uniti: in Italia la banda GMRS non è ammessa. "
	var (
		mStd     = []byte{0x55, 0x20, 0x15, 0x09, 0x20, 0x45, 0x4D, 0x02}
		m220     = []byte{0x55, 0x20, 0x15, 0x12, 0x12, 0x01, 0x4D, 0x02}
		mMini    = []byte{0x55, 0xA5, 0xB5, 0x45, 0x55, 0x45, 0x4D, 0x02}
		mKT8900  = []byte{0x55, 0x20, 0x15, 0x09, 0x16, 0x45, 0x4D, 0x02}
		mKT8900R = []byte{0x55, 0x20, 0x15, 0x09, 0x25, 0x01, 0x4D, 0x02}
		mKT8900D = []byte{0x55, 0x20, 0x16, 0x08, 0x01, 0xFF, 0xDC, 0x02}
		m25X2    = []byte{0x55, 0x20, 0x16, 0x12, 0x28, 0xFF, 0xDC, 0x02}
		m25X4    = []byte{0x55, 0x20, 0x16, 0x11, 0x18, 0xFF, 0xDC, 0x02}
		m50X1    = []byte{0x55, 0x20, 0x18, 0x10, 0x18, 0xFF, 0xDC, 0x02}
		m20V2    = []byte{0x55, 0x20, 0x21, 0x03, 0x27, 0xFF, 0xDC, 0x02}
		mWP12    = []byte{0x55, 0x20, 0x18, 0x11, 0x02, 0xFF, 0xDC, 0x02}
		mKT5000  = []byte{0x55, 0x20, 0x21, 0x01, 0x23, 0xFF, 0xDC, 0x02}
	)
	bt := []band{{130000000, 180000000}, {400000000, 521050001}}
	qyt := []band{{136000000, 175000000}, {400000000, 481050001}}
	pw := func(hi, lo float64) []genPower {
		return []genPower{{fmt.Sprintf("Alta %s W", btmW(hi)), hi, 0}, {fmt.Sprintf("Bassa %s W", btmW(lo)), lo, 2}}
	}
	pw3 := func(hi, mid, lo float64) []genPower {
		return []genPower{{fmt.Sprintf("Alta %s W", btmW(hi)), hi, 0}, {fmt.Sprintf("Media %s W", btmW(mid)), mid, 1},
			{fmt.Sprintf("Bassa %s W", btmW(lo)), lo, 2}}
	}
	mk := func(id, vendor, model, rclass string, slots, nameMax int, powers []genPower, bands []band, o btmOpt, note string) *genModel {
		oo := o
		if oo.block == 0 {
			oo.block = 0x40
		}
		if oo.upSize == 0 {
			oo.upSize = 0x3100
		}
		if oo.bands == 0 {
			oo.bands = len(bands)
		}
		return &genModel{ID: id, Vendor: vendor, Model: model, RClass: rclass, Name: vendor + " " + model,
			Slots: slots, First: 0, NameMax: nameMax, Charset: btmCharset, Powers: powers, Bands: bands,
			Narrow: true, HasScan: true, DCS: uv5rDTCS, Baud: 9600, Fam: kt8rFam{}, Opt: &oo, Notes: how + note + tail}
	}
	// display a segmenti (classe BTech): potenza su un bit, nomi di 6 caratteri
	mono := func(id, vendor, model, rclass string, powers []genPower, bands []band, magic []byte, ids []string, rng int, note string) *genModel {
		return mk(id, vendor, model, rclass, 200, 6, powers, bands, btmOpt{fileids: ids, magic: magic, rng: rng}, note)
	}
	// display a colori (classe BTechColor): potenza su due bit, nomi di 8 caratteri
	color := func(id, vendor, model, rclass string, powers []genPower, bands []band, magic []byte, ids []string, o btmOpt, note string) *genModel {
		o.power2, o.color, o.fileids, o.magic, o.rng = true, true, ids, magic, btmRngColor
		return mk(id, vendor, model, rclass, 200, 8, powers, bands, o, note)
	}
	// impermeabili (classe BTechColorWP): come sopra con nomi di 7 caratteri
	wp := func(id, vendor, model, rclass string, powers []genPower, magic []byte, ids []string, o btmOpt, note string) *genModel {
		o.power2, o.color, o.fileids, o.magic, o.rng = true, true, ids, magic, btmRngColor
		return mk(id, vendor, model, rclass, 200, 7, powers, bt, o, note)
	}
	b220 := func(b []band, lo, hi int64) []band { return append(append([]band{}, b...), band{lo, hi}) }
	quad := func(b []band, hi350 int64) []band {
		return append(append([]band{}, b...), band{200000000, 271000000}, band{350000000, hi350})
	}
	const n200 = "200 canali con nomi di 6 caratteri."
	const n200c = "200 canali con nomi di 8 caratteri."
	const n200w = "200 canali con nomi di 7 caratteri."
	const n256 = "256 canali con nomi di 7 caratteri."
	const byHand = " La radio si presenta come un altro modello della famiglia: la scheda si sceglie a mano."
	const gmrsV2 = " Come in CHIRP: fuori dalle frequenze GMRS la trasmissione è spenta, sui canali dei ponti solo simplex o +5 MHz, " +
		"sui canali a 462 MHz tra i ponti bassa potenza."
	genRegister(
		mono("bt-uv2501", "BTECH", "UV-2501", "UV2501", pw(25, 10), bt, mStd, []string{"BTG324", "BTG214", "M29204", "M2C294"}, btmRngMono, n200),
		mono("bt-uv2501-220", "BTECH", "UV-2501+220", "UV2501_220", pw(25, 10), b220(bt, 200000000, 271000000), m220,
			[]string{"BTG311", "BTG211", "M3G201", "M3C281"}, btmRng220, n200),
		mono("bt-uv5001", "BTECH", "UV-5001", "UV5001", pw(50, 10), bt, mStd, []string{"BTG304", "V2G204", "BTG214", "V28204", "V19204"}, btmRngMono, n200),
		mono("waccom-mini8900", "WACCOM", "MINI-8900", "MINI8900", pw(25, 10), bt, mMini, []string{"M28854"}, btmRngMono, n200),
		mono("qyt-ktuv980", "QYT", "KT-UV980", "KTUV980", pw(25, 10), qyt, mMini, []string{"H28854"}, btmRngMono, n200),
		mono("qyt-kt8900", "QYT", "KT8900", "KT9800", pw(25, 10), qyt, mKT8900,
			[]string{"M29154", "M2C234", "M2G1F4", "M2G2F4", "M2G304", "M2G314", "M2G424", "M27184", "M2C194"}, btmRngMono, n200),
		mono("qyt-kt8900r", "QYT", "KT8900R", "KT9800R", pw(25, 10), b220(qyt, 240000000, 271000000), mKT8900R,
			[]string{"M3G1F4", "M3G214", "M3C234", "M39164", "M3G314", "M3B064"}, btmRng220, n200),
		mono("luiton-lt588uv", "LUITON", "LT-588UV", "LT588UV", pw(60, 10), qyt, mKT8900, []string{"V2G1F4", "V2G214"}, btmRngMono, n200),

		color("bt-uv25x2", "BTECH", "UV-25X2", "UV25X2", pw(25, 10), bt, m25X2, []string{"UC2012"}, btmOpt{}, n200c),
		color("bt-uv25x2-g2", "BTECH", "UV-25X2_G2", "UV25X2_G2", pw(25, 10), bt, m25X2, []string{"UCB282"}, btmOpt{}, n200c),
		color("bt-uv25x4", "BTECH", "UV-25X4", "UV25X4", pw(25, 10), quad(bt, 391000000), m25X4, []string{"UC4014"}, btmOpt{}, n200c),
		// come CHIRP: sulla seconda generazione le gamme dei 220 e dei 350 MHz non si leggono dalla memoria
		color("bt-uv25x4-g2", "BTECH", "UV-25X4_G2", "UV25X4_G2", pw(25, 10), quad(bt, 391000000), m25X4, []string{"UCB284"},
			btmOpt{fixedExtra: true}, n200c),
		color("bt-uv50x2", "BTECH", "UV-50X2", "UV50X2", pw(50, 10), bt, m25X2, []string{"UC2M12"}, btmOpt{}, n200c),
		color("bt-uv50x2-g2", "BTECH", "UV-50X2_G2", "UV50X2_G2", pw(50, 10), bt, m25X2, []string{"UC2M12"}, btmOpt{},
			n200c+byHand),
		color("qyt-kt7900d", "QYT", "KT7900D", "KT7900D", pw(25, 10), quad(qyt, 371000000), mKT8900D,
			[]string{"VC4004", "VC4284", "VC4264", "VC4114", "VC4104", "VC4254", "VC5264", "VC9204", "VC9214", "VC5302", "QB-25", "VC5254"},
			btmOpt{}, n200c),
		color("qyt-kt8900d", "QYT", "KT8900D", "KT8900D", pw(25, 10), qyt, mKT8900D,
			[]string{"VC8192", "VC3062", "VC7062", "VC3402", "VC8632", "VC2002"}, btmOpt{block: 0x10}, n200c),
		color("qyt-kt5800", "QYT", "KT5800", "KT5800", pw(25, 10), qyt, mKT8900D, []string{"VCB222"}, btmOpt{}, n200c),
		color("qyt-kt980plus", "QYT", "KT980PLUS", "KT980PLUS", pw(75, 55), qyt, mKT8900D, []string{"VC6042", "VC2002"}, btmOpt{},
			n200c+byHand),
		color("rdty-db25g", "Radioddity", "DB25-G", "DB25G", pw3(25, 15, 5), qyt, mKT8900D, []string{"VC7062", "VC6182"},
			btmOpt{gmrs: btmGmrsDB25}, gmrsNote+n200c+" Come in CHIRP: sulle frequenze GMRS a 467 MHz la trasmissione è spenta, sui canali dei ponti solo simplex o +5 MHz."),

		wp("qyt-ktwp12", "QYT", "KT-WP12", "KTWP12", pw(25, 5), mWP12, []string{"WP3094"}, btmOpt{}, n200w),
		wp("anysecu-wp9900", "Anysecu", "WP-9900", "WP9900", pw(25, 5), mWP12, []string{"WP3094"}, btmOpt{},
			n200w+byHand),
		wp("qyt-kt5000", "QYT", "KT-5000", "KT5000", pw(25, 5), mKT5000, []string{"WP9114"}, btmOpt{}, n200w),
		wp("bt-gmrs20v2", "BTECH", "GMRS-20V2", "GMRS20V2", pw3(20, 6, 5), m20V2, []string{"VWG728", "VW2112", "WP4204"},
			btmOpt{gmrs: btmGmrsV2}, gmrsNote+n200w+gmrsV2),
	)
	// BTECH GMRS-50X1 e GMRS-50V2 (classe BTechGMRS): 256 canali, nomi di 7
	// caratteri, zona scritta fino a 0x3400
	g50 := func(id, model, rclass string, kind int, note string) *genModel {
		return mk(id, "BTECH", model, rclass, 256, 7, pw3(50, 10, 5), []band{{136000000, 175000000}, {400000000, 521050001}},
			btmOpt{power2: true, color: true, fileids: []string{"NC1932", "NC1802"}, magic: m50X1, rng: btmRngColor, upSize: 0x3400, gmrs: kind},
			gmrsNote+n256+" "+note)
	}
	genRegister(
		g50("bt-gmrs50x1", "GMRS-50X1", "GMRS50X1", btmGmrs50X1, "Come in CHIRP: i canali 1-30 sono quelli GMRS con le loro regole "+
			"(1-7 bassa potenza, 8-14 solo ricezione, 23-30 ponti a +5 MHz); gli altri canali sono solo in ricezione."),
		g50("bt-gmrs50v2", "GMRS-50V2", "GMRS50V2", btmGmrsV2, gmrsV2[1:]+byHand),
	)
}

// LockedImg: sui modelli GMRS, i campi che CHIRP non lascia cambiare (canali 1-30
// della GMRS-50X1) e i canali che la radio (e CHIRP) mostrerebbe in un altro
// modo: trasmissione spenta fuori dalle frequenze ammesse, simplex o +5 MHz,
// bassa potenza
func (f kt8rFam) LockedImg(m *genModel, img []byte, i int, old, want *Chan) error {
	o := btmo(m)
	if o.gmrs == 0 {
		return nil
	}
	n := i + m.First
	if old != nil && o.gmrs == btmGmrs50X1 && i >= 1 && i <= 30 {
		fixed := inI64(btGmrs2017, old.Rx)
		switch {
		case fixed && want == nil:
			return fmt.Errorf("il canale %d è un canale fisso: non si può cancellare", n)
		case want == nil:
		case fixed && want.Rx != old.Rx:
			return fmt.Errorf("il canale %d è un canale fisso a %s MHz: frequenza non modificabile", n, fmtMHz(old.Rx))
		case want.TxOff != old.TxOff || !old.TxOff && want.Tx-want.Rx != old.Tx-old.Rx:
			if old.TxOff {
				return fmt.Errorf("sul canale %d la trasmissione è spenta (frequenza non ammessa)", n)
			}
			return fmt.Errorf("sul canale %d il passo è fisso (%s)", n, map[bool]string{true: "simplex", false: "+5 MHz"}[old.Tx == old.Rx])
		case i <= 7 && want.Power != old.Power:
			return fmt.Errorf("il canale %d è sempre a bassa potenza", n)
		}
	}
	if want == nil {
		return nil
	}
	v := *want
	btmGmrsView(m, i, &v)
	switch {
	case v.Rx != want.Rx:
		return fmt.Errorf("sul canale %d la radio usa la frequenza GMRS/MURS %s MHz", n, fmtMHz(v.Rx))
	case v.TxOff && !want.TxOff:
		return fmt.Errorf("canale %d: %s MHz non è una frequenza ammessa in trasmissione su questa posizione: imposta TX OFF", n, fmtMHz(want.Rx))
	case !v.TxOff && want.TxOff:
		return fmt.Errorf("canale %d: su questa frequenza solo simplex (TX = RX)", n)
	case !v.TxOff && v.Tx != want.Tx:
		if v.Tx == v.Rx {
			return fmt.Errorf("canale %d: su questa frequenza solo simplex (TX = RX)", n)
		}
		return fmt.Errorf("canale %d: su questa frequenza solo simplex o +5 MHz", n)
	case v.Power != want.Power:
		return fmt.Errorf("canale %d: su questa frequenza solo bassa potenza", n)
	}
	return nil
}
