// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft1802.py, ft1500m.py (4.53).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.53 (punto 5): veicolari Yaesu 144 MHz FT-1802M e FT-1500M, con i driver di
// CHIRP. La copia parte dalla radio (come per i palmari Yaesu).
//
//   - FT-1802M: 200 canali (0-199), nomi di 6 caratteri, subtoni e DCS, anche
//     diversi fra trasmissione e ricezione (DCS solo in trasmissione, subtono
//     in trasmissione e DCS in ricezione, DCS in trasmissione e subtono in
//     ricezione), trasmissione su una frequenza qualsiasi. 19200 baud.
//   - FT-1500M: 130 canali (0-129), nomi di 6 caratteri, solo subtoni,
//     scostamento in multipli di 100 kHz. 9600 baud.
//
// Frequenza in kHz (i 500 Hz dei passi da 12,5 kHz sono sottintesi). Ogni
// canale ha due bit: «valido» e «visibile»; cancellare un canale lo rende non
// visibile, come fa CHIRP.
//
// Differenze volute rispetto a CHIRP: il passo di sintonia e la scansione
// preferenziale di un canale modificato restano; lo squelch a subtono «rovesciato» (FT-1802M, che il
// programma non mostra) resta se il canale modificato resta senza toni; nel
// modo «DCS in trasmissione, subtono in ricezione» si scrive il subtono
// scelto (CHIRP scrive sempre 88,5 Hz).

import (
	"context"
	"fmt"
	"strings"
)

type ft18Fam struct{}

type ft18Opt struct {
	clone *yaesuOpt
	k15   bool // FT-1500M
}

const ft1802Format = `
#seekto 0x06ea;
struct {
  u8 odd_pskip:1,
     odd_skip:1,
     odd_visible:1,
     odd_valid:1,
     even_pskip:1,
     even_skip:1,
     even_visible:1,
     even_valid:1;
} flags[100];

#seekto 0x076a;
struct {
  u8 unknown1a:1,
     step_changed:1,
     narrow:1,
     clk_shift:1,
     unknown1b:4;
  u8 unknown2a:2,
     duplex:2,
     unknown2b:1,
     tune_step:3;
  bbcd freq[3];
  u8 power:2,
     unknown3:3,
     tmode:3;
  u8 name[6];
  bbcd offset[3];
  u8 tone;
  u8 dtcs;
  u8 unknown4;
} memory[200];
`

const ft1500Format = `
#seekto 0x002a;
struct {
  u8 unknown_f:4,
     pskip:1,
     skip:1,
     visible:1,
     valid:1;
} flags[130];

#seekto 0x00ca;
struct {
  u8 unknown1a:2,
     narrow:1,
     clk_shift:1,
     unknown1b:4;
  u8 unknown2a:3,
     unknown2b:2,
     tune_step:3;
  bbcd freq[3];
  u8 tone;
  u8 name[6];
  u8 unknown3;
  u8 offset;
  u8 unknown4a:1,
     unknown4b:1,
     unknown4c:2,
     unknown4d:4;
  u8 unknown5a:2,
     tmode:2,
     power:2,
     duplex:2;
} memory[130];
`

// alfabeto dei nomi (posizione = codice; il «?» c'è due volte, si scrive il primo)
const ft18Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ +-/?()?_"

var ft18Pow = []genPower{{"Minima 5 W", 5, 3}, {"Bassa 10 W", 10, 2}, {"Media 25 W", 25, 1}, {"Alta 50 W", 50, 0}}

// ft18How: come si avvia la copia (FT-1802M, FT-1500M e, dalla 4.54, FT-2900 / FT-1900)
func ft18How(keys, send string) string {
	return "Veicolare: la copia parte dalla radio. Spegnila, collega il cavo alla presa del microfono e accendila tenendo premuto " + keys +
		". Per leggere: avvia la lettura qui e poi premi [MHz(SET)] sulla radio. Per scrivere: premi [D/MR(MW)] sulla radio (compare «--WAIT--») e poi avvia la scrittura qui. " + send +
		"Il passo di sintonia dei canali si conserva. Driver di CHIRP, provato con una radio simulata: prima la sola lettura."
}

// yaesuMobHow (4.54): come si avvia la copia di una veicolare Yaesu, con i tasti
// di ogni modello (una sola frase da tradurre per tutti)
func yaesuMobHow(hold, send, recv, extra string) string {
	return "Veicolare: la copia parte dalla radio. Spegnila, collega il cavo e accendila tenendo premuto " + hold +
		". Per leggere: avvia la lettura qui e poi premi " + send + " sulla radio. Per scrivere: premi " + recv + " sulla radio e poi avvia la scrittura qui. " + extra +
		"Driver di CHIRP, provato con una radio simulata: prima la sola lettura."
}

func init() {
	genRegister(
		&genModel{ID: "ys-ft1802", Vendor: "Yaesu", Model: "FT-1802M", RClass: "FT1802Radio", Name: "Yaesu FT-1802M",
			Slots: 200, First: 0, NameMax: 6, Charset: "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ +-/?()_", Powers: ft18Pow,
			Bands: []band{{137000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 19200, Fam: ft18Fam{},
			Opt: &ft18Opt{clone: &yaesuOpt{model: "AH023", size: 8011, head: 10, chunk: 8, sums: [][3]int{{0, 8009, 8010}},
				send: "[MHz(SET)]", recv: "[D/MR(MW)] («--WAIT--»)"}},
			Notes: yaesuNote(200, 6, 19200) + ft18How("[LOW(A/N)]", "")},
		&genModel{ID: "ys-ft1500m", Vendor: "Yaesu", Model: "FT-1500M", RClass: "FT1500Radio", Name: "Yaesu FT-1500M",
			Slots: 130, First: 0, NameMax: 6, Charset: "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ +-/?()_", Powers: ft18Pow,
			Bands: []band{{137000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, Baud: 9600, Fam: ft18Fam{},
			Opt: &ft18Opt{k15: true, clone: &yaesuOpt{model: "AH4N0", size: 3979, head: 10, blocks: []int{10, 16, 3953}, chunk: 8, sums: [][3]int{{0, 3977, 3978}},
				send: "[MHz(SET)]", recv: "[D/MR(MW)] («--WAIT--»)"}},
			Notes: yaesuNote(130, 6, 9600) + ft18How("[MHz], [LOW] e [D/MR] insieme", icomNoDCS)},
	)
}

func ft18o(m *genModel) *ft18Opt               { return m.Opt.(*ft18Opt) }
func (ft18Fam) yaesu(m *genModel) *yaesuOpt    { return ft18o(m).clone }
func (ft18Fam) layout(m *genModel) *bwEl       { return ft18Fam{}.mem(m) }
func (f ft18Fam) rec(m *genModel, i int) *bwEl { return f.mem(m).F("memory").I(i) }
func (ft18Fam) mem(m *genModel) *bwEl {
	if ft18o(m).k15 {
		return bwMust(ft1500Format)
	}
	return bwMust(ft1802Format)
}

// flag: una delle voci del canale nella tabella dei bit (valid, visible, skip, pskip)
func (f ft18Fam) flag(m *genModel, i int, name string) *bwEl {
	if ft18o(m).k15 {
		return f.mem(m).F("flags").I(i).F(name)
	}
	half := "even_"
	if i%2 == 1 {
		half = "odd_"
	}
	return f.mem(m).F("flags").I(i / 2).F(half + name)
}

func (f ft18Fam) Rec(m *genModel, img []byte, i int) []byte {
	var fl byte
	for k, n := range []string{"skip", "pskip"} { // (pskip: scansione preferenziale)
		if f.flag(m, i, n).Bool(img) {
			fl |= 1 << k
		}
	}
	return append(append([]byte{}, f.rec(m, i).Raw(img)...), fl)
}

func (f ft18Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(m, i).ByteLen(); len(raw) == n+1 {
		f.rec(m, i).SetRaw(img, raw[:n])
		f.flag(m, i, "skip").SetBool(img, raw[n]&1 != 0)
		f.flag(m, i, "pskip").SetBool(img, raw[n]&2 != 0)
		f.flag(m, i, "valid").SetBool(img, true)
		f.flag(m, i, "visible").SetBool(img, true)
	}
}

func (f ft18Fam) Match(m *genModel, img []byte) bool { return yaesuMatch(f.yaesu(m), img) }

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft18Fam) noIdent() {}

// tmode: modo dei toni → valore nella radio; -1 se la radio non ha quella
// combinazione. FT-1802M: 0 nessuno, 1 subtono, 2 subtono e squelch, 3 DCS,
// (4 squelch rovesciato), 5 DCS solo in trasmissione, 6 subtono → DCS,
// 7 DCS → subtono. FT-1500M: 0, 1, 2.
func (ft18Fam) tmode(k15 bool, t, r genTone) int64 {
	k := ft60Tmode(t, r)
	switch {
	case k < 0, k15 && k > 2:
		return -1
	case k == 4:
		return 3
	}
	return k
}

func (f ft18Fam) toneOK(t, r genTone) bool { return f.tmode(false, t, r) >= 0 }
func (ft18Fam) fitBySet()                  {}

func (f ft18Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	k := f.tmode(ft18o(m).k15, t, r)
	d := c.Tx - c.Rx
	if d < 0 {
		d = -d
	}
	// (7: CHIRP scrive 88,5 Hz al posto del subtono di ricezione)
	return k < 0 || k == 7 || (ft18o(m).k15 && (d%100000 != 0 || d > 25500000))
}

func (f ft18Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.flag(m, i, "valid").Bool(img) || !f.flag(m, i, "visible").Bool(img) {
		return nil
	}
	o, r := ft18o(m), f.rec(m, i)
	c := &Chan{Rx: yaesuRound(r.F("freq").Int(img) * 1000)}
	c.Tx = c.Rx
	if o.k15 {
		off := r.F("offset").Int(img) * 100000
		switch r.F("duplex").Int(img) {
		case 1:
			c.Tx = c.Rx - off
		case 2:
			c.Tx = c.Rx + off
		}
	} else {
		off := yaesuRound(r.F("offset").Int(img) * 1000)
		switch r.F("duplex").Int(img) {
		case 1:
			c.Tx = c.Rx - off
		case 2:
			c.Tx = c.Rx + off
		case 3:
			c.Tx = off
		}
	}
	tone, dcs := "88.5", "D023N"
	if k := int(r.F("tone").Int(img)); k < len(chirpTones) {
		tone = fmtTone(chirpTones[k])
	}
	if !o.k15 {
		if k := int(r.F("dtcs").Int(img)); k < len(dtcsCodes) {
			dcs = fmt.Sprintf("D%03dN", dtcsCodes[k])
		}
	}
	switch r.F("tmode").Int(img) {
	case 1:
		c.TxTone = tone
	case 2:
		c.TxTone, c.RxTone = tone, tone
	case 3:
		if !o.k15 {
			c.TxTone, c.RxTone = dcs, dcs
		}
	case 5:
		c.TxTone = dcs
	case 6:
		c.TxTone, c.RxTone = tone, dcs
	case 7:
		c.TxTone, c.RxTone = dcs, tone
	}
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Narrow = r.F("narrow").Bool(img)
	// («pskip» è la scansione preferenziale: il canale viene esplorato)
	c.Scan = !f.flag(m, i, "skip").Bool(img)
	var sb strings.Builder
	for _, b := range r.F("name").Raw(img) {
		if b == 0xFF {
			break
		}
		if b &= 0x7F; int(b) < len(ft18Chars) {
			sb.WriteByte(ft18Chars[b])
		}
	}
	c.Name = strings.TrimRight(sb.String(), " ")
	return c
}

func (f ft18Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	o, r := ft18o(m), f.rec(m, i)
	valid, visible := f.flag(m, i, "valid"), f.flag(m, i, "visible")
	if c == nil {
		// come CHIRP: un canale già nascosto diventa «non valido», uno visibile si nasconde
		if valid.Bool(img) && !visible.Bool(img) {
			valid.SetBool(img, false)
		} else {
			visible.SetBool(img, false)
		}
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
	tmode := f.tmode(o.k15, t, rt)
	if tmode < 0 {
		if o.k15 {
			if t.Mode == "DTCS" || rt.Mode == "DTCS" {
				return fmt.Errorf("la radio non ha i codici DCS")
			}
			return fmt.Errorf("la radio non ha questa combinazione di toni")
		}
		return fmt.Errorf("la radio non ha questa combinazione di toni (un solo subtono e un solo codice DCS per canale, senza inversione)")
	}
	if yaesuRound(c.Rx/1000*1000) != c.Rx || c.Rx/1000 > 999999 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// un canale «valido» ma nascosto conserva i suoi dati: come CHIRP, subtono,
	// DCS, passo e scostamento memorizzati restano quelli
	was := valid.Bool(img)
	tone, dcs, step, changed := int64(8), int64(0), int64(0), false
	koff, kdup := int64(600), int64(0) // scostamento memorizzato (FT-1802M: kHz; FT-1500M: 100 kHz)
	if o.k15 {
		koff = 6
	}
	if was {
		if k := r.F("tone").Int(img); int(k) < len(chirpTones) {
			tone = k
		}
		step = r.F("tune_step").Int(img)
		if !o.k15 {
			if k := r.F("dtcs").Int(img); int(k) < len(dtcsCodes) {
				dcs = k
			}
			changed = r.F("step_changed").Bool(img)
			if r.F("duplex").Int(img) != 3 {
				koff = r.F("offset").Int(img)
			}
			if visible.Bool(img) && r.F("tmode").Int(img) == 4 && tmode == 0 {
				tmode = 4 // squelch a subtono rovesciato: resta
			}
		} else {
			koff = r.F("offset").Int(img)
		}
	}
	for _, g := range []genTone{t, rt} {
		switch g.Mode {
		case "Tone":
			if tone = icomIndex(chirpTones, g.Hz10); tone < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		case "DTCS":
			if dcs = icomIndex(dtcsCodes, g.Code); dcs < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		}
	}
	d := c.Tx - c.Rx
	ad := d
	if ad < 0 {
		ad = -ad
	}
	switch {
	case d == 0:
	case o.k15:
		if ad%100000 != 0 || ad > 25500000 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", ad, 100000)
		}
		koff, kdup = ad/100000, 1
		if d > 0 {
			kdup = 2
		}
	case ad <= 70000000 && yaesuRound(ad/1000*1000) == ad:
		koff, kdup = ad/1000, 1
		if d > 0 {
			kdup = 2
		}
	default: // trasmissione su una frequenza separata
		if yaesuRound(c.Tx/1000*1000) != c.Tx || c.Tx/1000 > 999999 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Tx))
		}
		koff, kdup = c.Tx/1000, 3
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !valid.Bool(img) {
		for _, k := range []string{"unknown1a", "clk_shift", "unknown1b", "unknown2a", "unknown2b", "unknown3"} {
			r.F(k).SetInt(img, 0)
		}
		if o.k15 {
			for _, k := range []string{"unknown4a", "unknown4b", "unknown4c", "unknown4d", "unknown5a"} {
				r.F(k).SetInt(img, 0)
			}
		} else {
			r.F("unknown4").SetInt(img, 0)
		}
	}
	valid.SetBool(img, true)
	visible.SetBool(img, true)
	r.F("freq").SetInt(img, c.Rx/1000)
	r.F("offset").SetInt(img, koff)
	r.F("duplex").SetInt(img, kdup)
	r.F("tune_step").SetInt(img, step)
	r.F("tmode").SetInt(img, tmode)
	r.F("tone").SetInt(img, tone)
	if !o.k15 {
		r.F("step_changed").SetBool(img, changed)
		r.F("dtcs").SetInt(img, dcs)
	}
	enc := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
	for k, ch := range []byte(strings.TrimRight(m.cleanName(c.Name), " ")) {
		if p := strings.IndexByte(ft18Chars, ch); k < 6 && p >= 0 {
			enc[k] = byte(p)
		}
	}
	if !o.k15 && enc[0] != 0xFF {
		enc[0] |= 0x80 // sul display il nome al posto della frequenza
	}
	r.F("name").SetRaw(img, enc)
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	// la scansione preferenziale di un canale che resta nella scansione si conserva
	if !c.Scan || !was {
		f.flag(m, i, "pskip").SetBool(img, false)
	}
	f.flag(m, i, "skip").SetBool(img, !c.Scan)
	return nil // la somma di controllo si aggiorna quando si scrive nella radio (come CHIRP)
}

func (f ft18Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, err := yaesuDownload(ctx, m, port, f.yaesu(m), prog)
	return img, "", err
}

func (f ft18Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	return "", yaesuUpload(ctx, m, port, f.yaesu(m), img, prog)
}
