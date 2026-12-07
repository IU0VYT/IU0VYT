// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ic2100.py, ic2200.py, ic208.py, ic2720.py, ic2300.py, ic2820.py, id800.py, id5100.py (4.53).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,

package main

// 4.53 (punto 5): veicolari Icom con i driver di CHIRP.
//
//   - IC-2100H: 144 MHz, 100 canali (1-100) con nomi di 6 caratteri; solo
//     subtoni. Frequenza in cifre decimali (centinaia di kHz, poi decine e
//     unità di kHz); un bit per i passi da 12,5 kHz. Un bit per canale «vuoto»
//     e uno «saltato». Lo scostamento è in kHz: la radio non può memorizzare
//     quelli che finiscono per 2, 3, 6, 7, 8 o 9 kHz.
//   - IC-2200H: 144 MHz, 200 canali (0-199) con nomi di 6 caratteri, DCS,
//     quattro potenze, anche D-STAR con il modulo UT-118.
//   - IC-208H: bibanda con ricevitore a larga banda, 500 canali (1-500), nomi
//     di 6 caratteri in un alfabeto proprio di 6 bit.
//   - IC-2720H: bibanda, 200 canali (0-199) senza nome.
//   - IC-2300H: 144 MHz, 200 canali (0-199) con nomi di 6 caratteri; la
//     frequenza è memorizzata in multipli del passo di sintonia del canale.
//   - IC-2820H: bibanda, 500 canali (0-499) con nomi di 8 caratteri, anche
//     D-STAR con il modulo UT-123.
//   - ID-800H: bibanda D-STAR, 499 canali (1-499) con nomi di 6 caratteri in
//     un alfabeto proprio di 6 bit.
//   - ID-4100 e ID-5100: bibanda D-STAR, 1000 canali (0-999) con nomi di 16
//     caratteri; subtoni e DCS anche diversi fra trasmissione e ricezione.
//     La ID-5100 ha tre dimensioni della memoria secondo il firmware (260928,
//     148160 e 172928 byte), ognuna con la sua firma di chiusura: la lettura
//     le accetta tutte e la scrittura usa la firma della memoria letta.
//
// I canali speciali (limiti di scansione, canale di chiamata), i banchi e i
// nominativi D-STAR non si toccano. Il modo che non è una colonna del
// programma (AM, DV) resta quello del canale se la frequenza non cambia;
// altrimenti AM in banda aerea (118-137 MHz) e FM altrove (il DV resta).

import (
	"context"
	"fmt"
	"strings"
)

// icmobBase: copia Icom con i parametri in m.Opt
type icmobBase struct{}

func (icmobBase) icom(m *genModel) *icomOpt          { return m.Opt.(*icomOpt) }
func (icmobBase) Match(m *genModel, img []byte) bool { return len(img) == m.Opt.(*icomOpt).size }
func (icmobBase) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	k := icomToneMode(t, r)
	d := c.Tx - c.Rx
	return k < 0 || (k == 3 && len(m.DCS) == 0) || d > 70000000 || d < -70000000
}
func (b icmobBase) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, err := icomDownload(ctx, port, m.Baud, b.icom(m), prog)
	return img, "", err
}
func (b icmobBase) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !b.Match(m, img) {
		return "", fmt.Errorf("l'immagine non è di una %s", m.Model)
	}
	return "", icomUpload(ctx, port, m.Baud, b.icom(m), img, prog)
}

// toneOK, fitBySet (vedi genAdapt): i toni che la radio non ha si tolgono e i
// canali che la radio non può memorizzare (fuori gamma, passo non adatto) si
// scartano prima di scrivere
func (icmobBase) toneOK(t, r genTone) bool { return icomToneMode(t, r) >= 0 }
func (icmobBase) fitBySet()                {}

// quick: controllo breve con la scheda aperta (la richiesta del modello, come
// per le altre Icom: la radio resta in funzionamento normale)
func (icmobBase) quick(ctx context.Context, m *genModel, port string) error {
	return icomQuickOf(ctx, m, port)
}

func icmobAir(hz int64) bool { return hz >= 118000000 && hz < 137000000 }

// icmobDup: verso e valore dello scostamento (plus, minus: valori della radio)
func icmobDup(c *Chan, kept, minus, plus int64) (dup, offs int64) {
	switch d := c.Tx - c.Rx; {
	case d > 0:
		return plus, d
	case d < 0:
		return minus, -d
	}
	return 0, kept
}

const icmobUpper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890"

var icmobPow4 = []genPower{{"Alta 65 W", 65, 0}, {"Bassa 5 W", 5, 3}, {"Media 10 W", 10, 2}, {"Media 25 W", 25, 1}}
var icmobPow3 = []genPower{{"Alta 50 W", 50, 0}, {"Bassa 5 W", 5, 2}, {"Media 15 W", 15, 1}}

const icmobNote = "Veicolare. " + icomCableNote + "Canali speciali, banchi e passo di sintonia si conservano. Driver di CHIRP, provato con una radio simulata: prima la sola lettura."
const icmobDV = "I canali in modo digitale DV e i nominativi D-STAR si conservano. "

// icmobSlots: prima frase della nota (canali e nomi)
func icmobSlots(n, lo, hi, name int) string {
	if name == 0 {
		return fmt.Sprintf("%d canali (%d-%d) senza nome. ", n, lo, hi)
	}
	return fmt.Sprintf("%d canali (%d-%d) con nomi di %d caratteri. ", n, lo, hi, name)
}

func init() {
	genRegister(
		&genModel{ID: "ic-2100h", Vendor: "Icom", Model: "IC-2100H", RClass: "IC2100Radio", Name: "Icom IC-2100H",
			Slots: 100, First: 1, NameMax: 6, Charset: icmobUpper + "-/", Powers: []genPower{{"Unica", 50, 0}},
			Bands: []band{{118000000, 174000000}}, HasScan: true, NoTxOff: true, Baud: 9600, Fam: ic2100Fam{},
			Opt:   &icomOpt{model: [4]byte{0x20, 0x88, 0x00, 0x01}, end: "Icom Inc.", size: 2016, ranges: [][3]int{{0x0000, 0x07E0, 32}}},
			Notes: icmobSlots(100, 1, 100, 6) + icomNoDCS + icomNoPower + icmobNote},
		&genModel{ID: "ic-2200h", Vendor: "Icom", Model: "IC-2200H", RClass: "IC2200Radio", Name: "Icom IC-2200H",
			Slots: 200, First: 0, NameMax: 6, Charset: icmobUpper, Powers: icmobPow4,
			Bands: []band{{118000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ic2200Fam{},
			Opt: &icomOpt{model: [4]byte{0x26, 0x98, 0x00, 0x01}, end: "Icom Inc.D8", size: 6848, fast: true,
				ranges: [][3]int{{0x0000, 0x1340, 32}, {0x1340, 0x1360, 16}, {0x1360, 0x136B, 8}, {0x1370, 0x1380, 16}, {0x1380, 0x15E0, 32}, {0x15E0, 0x1600, 16},
					{0x1600, 0x1640, 32}, {0x1640, 0x1660, 16}, {0x1660, 0x1680, 32}, {0x16E0, 0x1860, 32}, {0x1880, 0x1AB0, 32}, {0x1AB8, 0x1AC0, 8}}},
			Notes: icmobSlots(200, 0, 199, 6) + icmobDV + icmobNote},
		&genModel{ID: "ic-208h", Vendor: "Icom", Model: "IC-208H", RClass: "IC208Radio", Name: "Icom IC-208H",
			Slots: 500, First: 1, NameMax: 6, Charset: ic208Chars, Powers: icmobPow3,
			Bands: []band{{118000000, 174000000}, {230000000, 550000000}, {810000000, 999995000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ic208Fam{},
			Opt:   &icomOpt{model: [4]byte{0x26, 0x32, 0x00, 0x01}, end: "Icom Inc.30", size: 0x2600, fast: true, ranges: [][3]int{{0x0000, 0x2600, 32}}},
			Notes: icmobSlots(500, 1, 500, 6) + icmobNote},
		&genModel{ID: "ic-2720h", Vendor: "Icom", Model: "IC-2720H", RClass: "IC2720Radio", Name: "Icom IC-2720H",
			Slots: 200, First: 0, Powers: icmobPow3,
			Bands: []band{{118000000, 999990000}}, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ic2720Fam{},
			Opt:   &icomOpt{model: [4]byte{0x24, 0x92, 0x00, 0x01}, end: "Icom Inc.A0", size: 5152, ranges: [][3]int{{0x0000, 0x1400, 32}}},
			Notes: icmobSlots(200, 0, 199, 0) + icmobNote},
		&genModel{ID: "ic-2300h", Vendor: "Icom", Model: "IC-2300H", RClass: "IC2300Radio", Name: "Icom IC-2300H",
			Slots: 200, First: 0, NameMax: 6, Charset: icmobUpper, Powers: icmobPow4,
			Bands: []band{{136000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ic2300Fam{},
			Opt:   &icomOpt{model: [4]byte{0x32, 0x51, 0x00, 0x01}, end: "Icom Inc.C5\xfd", size: 6304, fast: true, ranges: [][3]int{{0x0000, 0x18A0, 32}}},
			Notes: icmobSlots(200, 0, 199, 6) + icmobNote},
		&genModel{ID: "ic-2820h", Vendor: "Icom", Model: "IC-2820H", RClass: "IC2820Radio", Name: "Icom IC-2820H",
			Slots: 500, First: 0, NameMax: 8, Charset: kwlCharsF6, Powers: []genPower{{"Unica", 50, 0}},
			Bands: []band{{118000000, 999990000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ic2820Fam{},
			Opt: &icomOpt{model: [4]byte{0x29, 0x70, 0x00, 0x01}, end: "Icom Inc.68", size: 44224, fast: true,
				ranges: [][3]int{{0x0000, 0x6960, 32}, {0x6960, 0x6980, 16}, {0x6980, 0x7160, 32}, {0x7160, 0x7180, 16}, {0x7180, 0xACC0, 32}}},
			Notes: icmobSlots(500, 0, 499, 8) + icmobDV + icomNoPower + icmobNote},
		&genModel{ID: "ic-id800h", Vendor: "Icom", Model: "ID-800H", Variant: "v2", RClass: "ID800v2Radio", Name: "Icom ID-800H",
			Slots: 499, First: 1, NameMax: 6, Charset: icmobUpper + "*", Powers: icmobPow3,
			Bands: []band{{118000000, 173995000}, {230000000, 549995000}, {810000000, 999990000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: id800Fam{},
			Opt: &icomOpt{model: [4]byte{0x27, 0x88, 0x02, 0x00}, end: "Icom Inc.CB", size: 14528, fast: true,
				ranges: [][3]int{{0x0020, 0x2B18, 32}, {0x2B18, 0x2B20, 8}, {0x2B20, 0x2BE0, 32}, {0x2BE0, 0x2BF4, 20}, {0x2BF4, 0x2C00, 12}, {0x2C00, 0x2DE0, 32},
					{0x2DE0, 0x2DF4, 20}, {0x2DF4, 0x2E00, 12}, {0x2E00, 0x2E20, 32}, {0x2F00, 0x3070, 32}, {0x30D0, 0x30E0, 16}, {0x30E0, 0x3160, 32},
					{0x3160, 0x3180, 16}, {0x3180, 0x31A0, 32}, {0x31A0, 0x31B0, 16}, {0x3220, 0x3240, 32}, {0x3240, 0x3260, 16}, {0x3260, 0x3560, 32},
					{0x3560, 0x3580, 16}, {0x3580, 0x3720, 32}, {0x3720, 0x3780, 8}, {0x3798, 0x37A0, 8}, {0x37A0, 0x37B0, 16}, {0x37B0, 0x37B1, 1},
					{0x37D8, 0x37E0, 8}, {0x37E0, 0x3898, 32}, {0x3898, 0x389A, 2}, {0x38A8, 0x38C0, 16}}},
			Notes: icmobSlots(499, 1, 499, 6) + icmobDV + icmobNote},
	)
	id51 := func(id, model, rclass string, o *icomOpt, more string) *genModel {
		return &genModel{ID: id, Vendor: "Icom", Model: model, RClass: rclass, Name: "Icom " + model,
			Slots: 1000, First: 0, NameMax: 16, Charset: kwlCharsF6, Powers: []genPower{{"Unica", 50, 0}},
			Bands: []band{{118000000, 174000000}, {375000000, 550000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600,
			Fam: id5100Fam{}, Opt: o, Digital: "D-STAR",
			Notes: "1000 canali (0-999) con nomi di 16 caratteri, analogici o digitali D-STAR; un canale D-STAR nuovo nasce con «CQCQCQ». " + more +
				"Veicolare: cavo dati Icom OPC-2350LU (o compatibile) nella presa [DATA], radio accesa normalmente. " + icomNoPower +
				"Canali speciali, banchi, passo di sintonia e nominativi D-STAR si conservano. Driver di CHIRP, provato con una radio simulata: prima la sola lettura."}
	}
	genRegister(
		id51("ic-id4100", "ID-4100", "ID4100Radio", &icomOpt{model: [4]byte{0x38, 0x66, 0x00, 0x01}, end: "Icom Inc.8F", size: 0x2A3C0,
			fast: true, raw: true, flip: true, ranges: [][3]int{{0, 0x2A3C0, 64}}}, ""),
		id51("ic-id5100", "ID-5100", "ID5100Radio", &icomOpt{model: [4]byte{0x34, 0x84, 0x00, 0x01}, end: "Icom Inc.EE", size: 0x3FB40,
			fast: true, raw: true, flip: true, ranges: [][3]int{{0, 0x3FB40, 64}}, sizes: []int{0x242C0, 0x2A380}},
			"La memoria ha tre dimensioni secondo la versione del firmware: si scrive solo in una radio con la stessa versione di quella letta. "),
	)
}

// ------------------------------------------------------------------ IC-2100H

type ic2100Fam struct{ icmobBase }

const ic2100Format = `
struct {
  bbcd  freq[2];
  u8    freq_10khz:4,
        freq_1khz:3,
        zero:1;
  u8    unknown1;
  bbcd  offset[2];
  u8    is_12_5:1,
        unknownbit1:1,
        anm:1,
        unknownbit2:1,
        duplex:2,
        tmode:2;
  u8    ctone;
  u8    rtone;
  char  name[6];
  u8    unknown3;
} memory[100];
#seekto 0x06F0;
struct {
  u8 flagbits;
} skipflags[14];
#seekto 0x0700;
struct {
  u8 flagbits;
} usedflags[14];
`

func (ic2100Fam) mem() *bwEl                 { return bwMust(ic2100Format) }
func (f ic2100Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2100Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (ic2100Fam) toneOK(t, r genTone) bool   { return ict7Fam{}.toneOK(t, r) }

// bit dei canali (vuoto, saltato): il canale 0 è il bit più basso del primo byte
func (f ic2100Fam) bit(name string, img []byte, i int) bool {
	return f.mem().F(name).I(i/8).F("flagbits").Int(img)&(1<<(uint(i)%8)) != 0
}
func (f ic2100Fam) setBit(name string, img []byte, i int, on bool) {
	x := f.mem().F(name).I(i / 8).F("flagbits")
	v := x.Int(img) &^ (1 << (uint(i) % 8))
	if on {
		v |= 1 << (uint(i) % 8)
	}
	x.SetInt(img, v)
}
func (ic2100Fam) fitBySet() {}

func (f ic2100Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(f.bit("skipflags", img, i)))
}

func (f ic2100Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.setBit("skipflags", img, i, raw[n] != 0)
		f.setBit("usedflags", img, i, false)
	}
}

func (f ic2100Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.bit("usedflags", img, i) {
		return nil
	}
	r := f.rec(i)
	k1 := r.F("freq_1khz").Int(img)
	c := &Chan{Rx: r.F("freq").Int(img)*100000 + r.F("freq_10khz").Int(img)*10000 + k1*1000}
	if r.F("is_12_5").Bool(img) && c.Rx%12500 != 0 {
		switch k1 {
		case 2, 7:
			c.Rx += 500
		case 5:
			c.Rx += 2500
		default:
			return nil // CHIRP: frequenza non interpretabile
		}
	}
	// scostamento in kHz; con i bit 2 o 8 dell'ultima cifra: decine di kHz più 5 kHz (come CHIRP)
	raw := r.Raw(img)
	offs := r.F("offset").Int(img) * 1000
	if raw[5]&0x0A != 0 {
		offs = (int64(raw[4]>>4)*1000+int64(raw[4]&15)*100+int64(raw[5]>>4)*10)*1000 + 5000
	}
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx + offs
	case 3:
		c.Tx = c.Rx - offs
	}
	mode := int64(0)
	switch r.F("tmode").Int(img) {
	case 1:
		mode = 1
	case 3:
		mode = 2
	}
	c.TxTone, c.RxTone = icomTones(mode, r.F("rtone").Int(img), r.F("ctone").Int(img), 0, 0)
	c.Scan = !f.bit("skipflags", img, i)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	return c
}

func (f ic2100Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		// come CHIRP: il canale cancellato resta azzerato (frequenza 0, nome vuoto,
		// toni a 88,5 Hz) e non è più saltato dalla scansione
		f.setBit("usedflags", img, i, true)
		f.setBit("skipflags", img, i, false)
		r.F("name").SetStr(img, "", ' ')
		for _, k := range []string{"anm", "freq", "freq_10khz", "freq_1khz", "tmode", "duplex"} {
			r.F(k).SetInt(img, 0)
		}
		r.F("offset").SetInt(img, 600)
		r.F("is_12_5").SetBool(img, true)
		r.F("rtone").SetInt(img, 8)
		r.F("ctone").SetInt(img, 8)
		return nil
	}
	kept, rtone, ctone := int64(600000), int64(8), int64(8)
	if old := f.Get(m, img, i); old != nil {
		raw := r.Raw(img)
		if raw[5]&0x0A == 0 {
			kept = r.F("offset").Int(img) * 1000
		}
		rtone, ctone = r.F("rtone").Int(img), r.F("ctone").Int(img)
		if rtone >= int64(len(chirpTones)) {
			rtone = 8
		}
		if ctone >= int64(len(chirpTones)) {
			ctone = 8
		}
	}
	tmode, rtone, ctone, _, _, err := icomTonesFor(c, rtone, ctone, 0)
	if err != nil {
		return err
	}
	if tmode == 3 {
		return fmt.Errorf("la radio non ha i codici DCS")
	}
	if c.Rx%5000 != 0 && c.Rx%12500 != 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if c.Rx/100000 > 9999 {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 3, 2)
	if offs%1000 != 0 || offs > 9999000 || 0x0A&byte(offs/1000%10) != 0 {
		if dup == 0 {
			offs = 600000
		} else {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz", offs)
		}
	}
	f.setBit("usedflags", img, i, false)
	f.setBit("skipflags", img, i, !c.Scan)
	name := m.cleanName(c.Name)
	r.F("name").SetStr(img, name, ' ')
	r.F("anm").SetBool(img, strings.TrimSpace(name) != "")
	r.F("freq").SetInt(img, c.Rx/100000)
	r.F("freq_10khz").SetInt(img, c.Rx/10000%10)
	r.F("freq_1khz").SetInt(img, c.Rx/1000%10)
	r.F("is_12_5").SetBool(img, c.Rx%12500 == 0)
	r.F("offset").SetInt(img, offs/1000)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("tmode").SetInt(img, []int64{0, 1, 3}[tmode])
	r.F("duplex").SetInt(img, dup)
	return nil
}

// ------------------------------------------------------------------ IC-2200H

type ic2200Fam struct{ icmobBase }

const ic2200Format = `
struct {
  ul16  freq;
  ul16  offset;
  char name[6];
  u8   unknown1:2,
       rtone:6;
  u8   unknown2:2,
       ctone:6;
  u8   unknown3:1,
       dtcs:7;
  u8   unknown4:4,
       tuning_step:4;
  u8   unknown5[3];
  u8   unknown6:4,
       urcall:4;
  u8   r1call:4,
       r2call:4;
  u8   unknown7:1,
       digital_code:7;
  u8   is_625:1,
       unknown8:1,
       mode_am:1,
       mode_narrow:1,
       power:2,
       tmode:2;
  u8   dtcs_polarity:2,
       duplex:2,
       unknown10:4;
  u8   unknown11;
  u8   mode_dv:1,
       unknown12:7;
} memory[207];
#seekto 0x1370;
struct {
  u8 unknown:2,
     empty:1,
     skip:1,
     bank:4;
} flags[207];
`

func (ic2200Fam) mem() *bwEl                 { return bwMust(ic2200Format) }
func (f ic2200Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2200Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f ic2200Fam) flg(i int) *bwEl          { return f.mem().F("flags").I(i) }

func (f ic2200Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(f.flg(i).F("skip").Bool(img)))
}

func (f ic2200Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.flg(i).F("skip").SetBool(img, raw[n] != 0)
		f.flg(i).F("empty").SetBool(img, false)
	}
}

func (f ic2200Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, fl := f.rec(i), f.flg(i)
	if fl.F("empty").Bool(img) {
		return nil
	}
	mult := int64(5000)
	if r.F("is_625").Bool(img) {
		mult = 6250
	}
	c := &Chan{Rx: r.F("freq").Int(img) * mult}
	offs := r.F("offset").Int(img) * mult
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - offs
	case 2:
		c.Tx = c.Rx + offs
	}
	c.TxTone, c.RxTone = icomTones(r.F("tmode").Int(img), r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img), r.F("dtcs_polarity").Int(img))
	c.Narrow = r.F("mode_narrow").Bool(img)
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Scan = !fl.F("skip").Bool(img)
	c.Name = strings.TrimRight(strings.ReplaceAll(r.F("name").Str(img), "\x0E", ""), " ")
	return c
}

func (f ic2200Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, fl := f.rec(i), f.flg(i)
	if c == nil {
		fl.F("empty").SetBool(img, true)
		r.Fill(img, 0xFF)
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs := int64(600000), int64(8), int64(8), int64(0)
	am, dv := icmobAir(c.Rx), false
	if old != nil {
		mult := int64(5000)
		if r.F("is_625").Bool(img) {
			mult = 6250
		}
		kept = r.F("offset").Int(img) * mult
		rtone, ctone, dtcs = r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img)
		dv = r.F("mode_dv").Bool(img)
		if old.Rx == c.Rx {
			am = r.F("mode_am").Bool(img)
		}
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	mult := int64(5000)
	switch {
	case c.Rx%5000 == 0:
	case c.Rx%6250 == 0:
		mult = 6250
	default:
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	if c.Rx/mult > 0xFFFF {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 1, 2)
	if offs%mult != 0 || offs/mult > 0xFFFF {
		if dup != 0 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", offs, mult)
		}
		offs = 600000
	}
	if old == nil {
		r.Fill(img, 0)
	}
	fl.F("empty").SetBool(img, false)
	fl.F("skip").SetBool(img, !c.Scan)
	r.F("unknown8").SetInt(img, 0)
	r.F("is_625").SetBool(img, mult == 6250)
	r.F("freq").SetInt(img, c.Rx/mult)
	r.F("offset").SetInt(img, offs/mult)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("tmode").SetInt(img, tmode)
	r.F("duplex").SetInt(img, dup)
	r.F("mode_dv").SetBool(img, dv)
	r.F("mode_am").SetBool(img, am)
	r.F("mode_narrow").SetBool(img, c.Narrow)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	return nil
}

// ------------------------------------------------------------------- IC-208H

type ic208Fam struct{ icmobBase }

const ic208Format = `
struct {
  u24 freq;
  u16 offset;
  u8  power:2,
      rtone:6;
  u8  duplex:2,
      ctone:6;
  u8  unknown1:1,
      dtcs:7;
  u8  tuning_step:4,
      unknown2:4;
  u8  unknown3;
  u8  alt_mult:1,
      unknown4:1,
      is_fm:1,
      is_wide:1,
      unknown5:2,
      tmode:2;
  u16 dtcs_polarity:2,
      usealpha:1,
      empty:1,
      name1:6,
      name2:6;
  u24 name3:6,
      name4:6,
      name5:6,
      name6:6;
} memory[510];
struct {
  u8 unknown1:1,
     empty:1,
     pskip:1,
     skip:1,
     bank:4;
} flags[512];
`

// alfabeto dei nomi (codici di 6 bit)
const ic208Chars = " ()*+-/0123456789|=ABCDEFGHIJKLMNOPQRSTUVWXYZ"

var ic208Codes = func() map[byte]int64 {
	m := map[byte]int64{' ': 0x00, '(': 0x08, ')': 0x09, '*': 0x0A, '+': 0x0B, '-': 0x0D, '/': 0x0F, '|': 0x1C, '=': 0x1D}
	for k := 0; k < 10; k++ {
		m['0'+byte(k)] = 0x10 + int64(k)
	}
	for k := 0; k < 26; k++ {
		m['A'+byte(k)] = 0x21 + int64(k)
	}
	return m
}()

var ic208Names = []string{"name1", "name2", "name3", "name4", "name5", "name6"}

func (ic208Fam) mem() *bwEl                 { return bwMust(ic208Format) }
func (f ic208Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic208Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f ic208Fam) flg(i int) *bwEl          { return f.mem().F("flags").I(i) }

func (f ic208Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.flg(i).Raw(img)[0]&0x30)
}

func (f ic208Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.flg(i).F("pskip").SetBool(img, raw[n]&0x20 != 0)
		f.flg(i).F("skip").SetBool(img, raw[n]&0x10 != 0)
		f.flg(i).F("empty").SetBool(img, false)
	}
}

func (f ic208Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, fl := f.rec(i), f.flg(i)
	if fl.F("empty").Bool(img) {
		return nil
	}
	mult := int64(5000)
	if r.F("alt_mult").Bool(img) {
		mult = 6250
	}
	c := &Chan{Rx: r.F("freq").Int(img) * mult}
	offs := r.F("offset").Int(img) * 5000
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - offs
	case 3:
		c.Tx = c.Rx + offs
	}
	c.TxTone, c.RxTone = icomTones(r.F("tmode").Int(img), r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img), r.F("dtcs_polarity").Int(img))
	c.Narrow = !r.F("is_wide").Bool(img)
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Scan = !fl.F("skip").Bool(img) && !fl.F("pskip").Bool(img)
	nb := make([]byte, 6)
	for k, n := range ic208Names {
		nb[k] = '*'
		v := r.F(n).Int(img)
		for ch, code := range ic208Codes {
			if code == v {
				nb[k] = ch
			}
		}
	}
	c.Name = strings.TrimRight(string(nb), " ")
	return c
}

func (f ic208Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, fl := f.rec(i), f.flg(i)
	if c == nil {
		fl.F("empty").SetBool(img, true)
		fl.F("bank").SetInt(img, 0x0A)
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs := int64(600000), int64(8), int64(8), int64(0)
	fm, pskip := !icmobAir(c.Rx), false
	if old != nil {
		kept = r.F("offset").Int(img) * 5000
		rtone, ctone, dtcs = r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img)
		if old.Rx == c.Rx {
			fm = r.F("is_fm").Bool(img)
		}
		pskip = fl.F("pskip").Bool(img) && !c.Scan
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	mult := int64(5000)
	switch {
	case c.Rx%5000 == 0:
	case c.Rx%6250 == 0:
		mult = 6250
	default:
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 2, 3)
	if offs%5000 != 0 || offs/5000 > 0xFFFF {
		if dup != 0 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di 5 kHz)", offs)
		}
		offs = 600000
	}
	if old == nil {
		r.Fill(img, 0)
	}
	fl.F("empty").SetBool(img, false)
	r.F("alt_mult").SetBool(img, mult == 6250)
	r.F("freq").SetInt(img, c.Rx/mult)
	r.F("offset").SetInt(img, offs/5000)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("duplex").SetInt(img, dup)
	r.F("tmode").SetInt(img, tmode)
	r.F("is_fm").SetBool(img, fm)
	r.F("is_wide").SetBool(img, !c.Narrow)
	name := []byte(m.cleanName(c.Name))
	for len(name) < 6 {
		name = append(name, ' ')
	}
	r.F("usealpha").SetBool(img, strings.TrimSpace(string(name)) != "")
	for k, n := range ic208Names {
		code, ok := ic208Codes[name[k]]
		if !ok {
			code = ic208Codes['*']
		}
		r.F(n).SetInt(img, code)
	}
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	fl.F("skip").SetBool(img, !c.Scan && !pskip)
	fl.F("pskip").SetBool(img, pskip)
	return nil
}

// ------------------------------------------------------------------ IC-2720H

type ic2720Fam struct{ icmobBase }

const ic2720Format = `
struct {
    u32 freq;
    u32 offset;
    u8 unknown1:2,
       rtone:6;
    u8 unknown2:2,
       ctone:6;
    u8 unknown3:1,
       dtcs:7;
    u8 unknown4:2,
       unknown5:2,
       tuning_step:4;
    u8 unknown6:2,
       tmode:2,
       duplex:2,
       unknown7:2;
    u8 power:2,
       is_fm:1,
       unknown8:1,
       dtcs_polarity:2,
       unknown9:2;
    u8 unknown[2];
} memory[200];
#seekto 0x0E20;
u8 skips[25];
#seekto 0x0EB0;
u8 used[25];
#seekto 0x0E40;
struct {
  u8 bank_even:4,
     bank_odd:4;
} banks[100];
`

func (ic2720Fam) mem() *bwEl                 { return bwMust(ic2720Format) }
func (f ic2720Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2720Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

func (f ic2720Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(icomBit(f.mem().F("skips"), img, i)))
}

func (f ic2720Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		icomSetBit(f.mem().F("skips"), img, i, raw[n] != 0)
		icomSetBit(f.mem().F("used"), img, i, false)
	}
}

func (f ic2720Fam) Get(m *genModel, img []byte, i int) *Chan {
	e := f.mem()
	if icomBit(e.F("used"), img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img)}
	offs := r.F("offset").Int(img)
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - offs
	case 3:
		c.Tx = c.Rx + offs
	}
	c.TxTone, c.RxTone = icomTones(r.F("tmode").Int(img), r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img), r.F("dtcs_polarity").Int(img))
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Scan = !icomBit(e.F("skips"), img, i)
	return c
}

func (f ic2720Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	e, r := f.mem(), f.rec(i)
	if c == nil {
		icomSetBit(e.F("used"), img, i, true)
		b := e.F("banks").I(i / 2)
		if i%2 == 1 {
			b.F("bank_odd").SetInt(img, 0x0A)
		} else {
			b.F("bank_even").SetInt(img, 0x0A)
		}
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs := int64(600000), int64(8), int64(8), int64(0)
	fm := !icmobAir(c.Rx)
	if old != nil {
		kept = r.F("offset").Int(img)
		rtone, ctone, dtcs = r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img)
		if old.Rx == c.Rx {
			fm = r.F("is_fm").Bool(img)
		}
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	if c.Rx%5000 != 0 && c.Rx%6250 != 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 2, 3)
	icomSetBit(e.F("used"), img, i, false)
	icomSetBit(e.F("skips"), img, i, !c.Scan)
	r.F("freq").SetInt(img, c.Rx)
	r.F("offset").SetInt(img, offs)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("tmode").SetInt(img, tmode)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("is_fm").SetBool(img, fm)
	r.F("duplex").SetInt(img, dup)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	return nil
}

// ------------------------------------------------------------------ IC-2300H

type ic2300Fam struct{ icmobBase }

const ic2300Format = `
struct {
  ul16 frequency;
  ul16 offset;
  char name[6];
  u8   repeater_tone;
  u8   ctcss_tone;
  u8   dtcs_code;
  u8   tuning_step:4,
       tone_mode:4;
  u8   unknown1:3,
       mode_narrow:1,
       power:2,
       unknown2:2;
  u8   dtcs_polarity:2,
       duplex:2,
       unknown3:1,
       reverse_duplex:1,
       tx_inhibit:1,
       display_style:1;
} memory[200];
#seekto 0x1340;
struct {
  u8   unknown5:2,
       empty:1,
       skip:1,
       bank:4;
} flags[200];
#seekto 0x1660;
struct {
  u8   key_beep;
  u8   tx_timeout;
  u8   auto_repeater;
  u8   auto_power_off;
  u8   repeater_lockout;
  u8   squelch_delay;
  u8   squelch_type;
  u8   dtmf_speed;
  u8   display_type;
  u8   unknown6;
  u8   tone_burst;
  u8   voltage_display;
  u8   unknown7;
  u8   display_brightness;
  u8   display_color;
  u8   auto_dimmer;
  u8   display_contrast;
  u8   scan_pause_timer;
  u8   mic_gain;
  u8   scan_resume_timer;
  u8   weather_alert;
  u8   bank_link_enable;
  u8   bank_link[10];
} settings;
`

// passi di sintonia in Hz (la frequenza è in multipli del passo del canale)
var ic2300Steps = []int64{5000, 6250, 10000, 12500, 15000, 20000, 25000, 30000, 50000}

func (ic2300Fam) mem() *bwEl                 { return bwMust(ic2300Format) }
func (f ic2300Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2300Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f ic2300Fam) flg(i int) *bwEl          { return f.mem().F("flags").I(i) }

func (f ic2300Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(f.flg(i).F("skip").Bool(img)))
}

func (f ic2300Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.flg(i).F("skip").SetBool(img, raw[n] != 0)
		f.flg(i).F("empty").SetBool(img, false)
	}
}

func (f ic2300Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, fl := f.rec(i), f.flg(i)
	if fl.F("empty").Bool(img) {
		return nil
	}
	st := r.F("tuning_step").Int(img)
	if st >= int64(len(ic2300Steps)) {
		return nil
	}
	mult := ic2300Steps[st]
	c := &Chan{Rx: r.F("frequency").Int(img) * mult}
	offs := r.F("offset").Int(img) * mult
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - offs
	case 2:
		c.Tx = c.Rx + offs
	}
	c.TxTone, c.RxTone = icomTones(r.F("tone_mode").Int(img), r.F("repeater_tone").Int(img), r.F("ctcss_tone").Int(img), r.F("dtcs_code").Int(img), r.F("dtcs_polarity").Int(img))
	c.Narrow = r.F("mode_narrow").Bool(img)
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Scan = !fl.F("skip").Bool(img)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	return c
}

func (f ic2300Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, fl := f.rec(i), f.flg(i)
	if c == nil {
		fl.F("empty").SetBool(img, true)
		r.Fill(img, 0xFF)
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs, step := int64(600000), int64(8), int64(8), int64(0), int64(-1)
	if old != nil {
		step = r.F("tuning_step").Int(img)
		kept = r.F("offset").Int(img) * ic2300Steps[step]
		rtone, ctone, dtcs = r.F("repeater_tone").Int(img), r.F("ctcss_tone").Int(img), r.F("dtcs_code").Int(img)
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	dup, offs := icmobDup(c, kept, 1, 2)
	// il passo: quello del canale se frequenza e scostamento ne sono multipli,
	// altrimenti il primo che va bene
	fits := func(k int64) bool {
		s := ic2300Steps[k]
		return c.Rx%s == 0 && c.Rx/s <= 0xFFFF && offs%s == 0 && offs/s <= 0xFFFF
	}
	if step < 0 || !fits(step) {
		step = -1
		for k := range ic2300Steps {
			if fits(int64(k)) {
				step = int64(k)
				break
			}
		}
		if step < 0 && dup == 0 {
			offs = 0
			for k := range ic2300Steps {
				if fits(int64(k)) {
					step = int64(k)
					break
				}
			}
		}
		if step < 0 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
		}
	}
	mult := ic2300Steps[step]
	if old == nil {
		r.Fill(img, 0)
	}
	fl.F("empty").SetBool(img, false)
	fl.F("skip").SetBool(img, !c.Scan)
	r.F("frequency").SetInt(img, c.Rx/mult)
	r.F("offset").SetInt(img, offs/mult)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	r.F("repeater_tone").SetInt(img, rtone)
	r.F("ctcss_tone").SetInt(img, ctone)
	r.F("dtcs_code").SetInt(img, dtcs)
	r.F("tuning_step").SetInt(img, step)
	r.F("tone_mode").SetInt(img, tmode)
	r.F("mode_narrow").SetBool(img, c.Narrow)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("duplex").SetInt(img, dup)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	return nil
}

// ------------------------------------------------------------------ IC-2820H

type ic2820Fam struct{ icmobBase }

const ic2820Format = `
struct {
  u32  freq;
  u32  offset;
  char urcall[8];
  char r1call[8];
  char r2call[8];
  u8   unknown1;
  u8   unknown2:1,
       duplex:2,
       tmode:3,
       unknown3:2;
  u16  ctone:6,
       rtone:6,
       tune_step:4;
  u16  dtcs:7,
       mode:3,
       unknown4:6;
  u8   unknown5:1,
       digital_code:7;
  u8   unknown6:2,
       dtcs_polarity:2,
       unknown7:4;
  char name[8];
} memory[522];
#seekto 0x61E0;
u8 used_flags[66];
#seekto 0x6222;
u8 skip_flags[65];
u8 pskip_flags[65];
#seekto 0x62A4;
struct {
  u8 bank;
  u8 index;
} bank_info[500];
`

func (ic2820Fam) mem() *bwEl                 { return bwMust(ic2820Format) }
func (f ic2820Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ic2820Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

func (f ic2820Fam) Rec(m *genModel, img []byte, i int) []byte {
	e := f.mem()
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(icomBit(e.F("skip_flags"), img, i))|icomB(icomBit(e.F("pskip_flags"), img, i))<<1)
}

func (f ic2820Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		e := f.mem()
		f.rec(i).SetRaw(img, raw[:n])
		icomSetBit(e.F("skip_flags"), img, i, raw[n]&1 != 0)
		icomSetBit(e.F("pskip_flags"), img, i, raw[n]&2 != 0)
		icomSetBit(e.F("used_flags"), img, i, false)
	}
}

// modo dei toni: valore nella radio per nessuno, subtono, subtono e squelch, DCS
var ic2820Tmode = []int64{0, 1, 3, 6}

func (f ic2820Fam) Get(m *genModel, img []byte, i int) *Chan {
	e := f.mem()
	if icomBit(e.F("used_flags"), img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img)}
	offs := r.F("offset").Int(img)
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - offs
	case 2, 3:
		c.Tx = c.Rx + offs
	}
	tmode := int64(0)
	for k, v := range ic2820Tmode {
		if v == r.F("tmode").Int(img) {
			tmode = int64(k)
		}
	}
	c.TxTone, c.RxTone = icomTones(tmode, r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img), r.F("dtcs_polarity").Int(img))
	c.Narrow = r.F("mode").Int(img) == 1
	c.Power = m.powerSem(0)
	c.Scan = !icomBit(e.F("skip_flags"), img, i) && !icomBit(e.F("pskip_flags"), img, i)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	return c
}

func (f ic2820Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	e, r := f.mem(), f.rec(i)
	if c == nil {
		icomSetBit(e.F("used_flags"), img, i, true)
		icomSetBit(e.F("skip_flags"), img, i, false)
		icomSetBit(e.F("pskip_flags"), img, i, false)
		r.Fill(img, 0xFF)
		e.F("bank_info").I(i).F("bank").SetInt(img, 0xFF)
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs := int64(600000), int64(8), int64(8), int64(0)
	mode, pskip := int64(0), false
	if icmobAir(c.Rx) {
		mode = 2
	}
	if old != nil {
		kept = r.F("offset").Int(img)
		rtone, ctone, dtcs = r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img)
		// il modo che non è una colonna del programma: DV sempre, AM se la frequenza non cambia
		if om := r.F("mode").Int(img); om == 4 || (om == 2 && old.Rx == c.Rx) {
			mode = om
		} else if om != 2 && old.Rx == c.Rx {
			mode = 0
		}
		pskip = icomBit(e.F("pskip_flags"), img, i) && !c.Scan
	}
	if c.Narrow && mode == 0 {
		mode = 1
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	if c.Rx%5000 != 0 && c.Rx%6250 != 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 1, 2)
	icomSetBit(e.F("used_flags"), img, i, false)
	icomSetBit(e.F("skip_flags"), img, i, !c.Scan && !pskip)
	icomSetBit(e.F("pskip_flags"), img, i, pskip)
	if old == nil {
		r.Fill(img, 0)
	}
	r.F("freq").SetInt(img, c.Rx)
	r.F("offset").SetInt(img, offs)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("tmode").SetInt(img, ic2820Tmode[tmode])
	r.F("duplex").SetInt(img, dup)
	r.F("mode").SetInt(img, mode)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	return nil
}

// ------------------------------------------------------------------- ID-800H

type id800Fam struct{ icmobBase }

const id800Format = `
#seekto 0x0020;
struct {
  u24 freq;
  u16 offset;
  u8  power:2,
      rtone:6;
  u8  duplex:2,
      ctone:6;
  u8  dtcs;
  u8  tuning_step:4,
      unknown1:4;
  u8  unknown2;
  u8  mult_flag:1,
      unknown3:5,
      tmode:2;
  u16 dtcs_polarity:2,
      usealpha:1,
      empty:1,
      name1:6,
      name2:6;
  u24 name3:6,
      name4:6,
      name5:6,
      name6:6;
  u8 unknown5;
  u8 unknown6:1,
     digital_code:7;
  u8 urcall;
  u8 rpt1call;
  u8 rpt2call;
  u8 unknown7:1,
     mode:3,
     unknown8:4;
} memory[512];
#seekto 0x2BF4;
struct {
  u8 unknown1:1,
     empty:1,
     pskip:1,
     skip:1,
     bank:4;
} flags[512];
`

func (id800Fam) mem() *bwEl                 { return bwMust(id800Format) }
func (f id800Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f id800Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f id800Fam) flg(i int) *bwEl          { return f.mem().F("flags").I(i) }

func (f id800Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.flg(i).Raw(img)[0]&0x30)
}

func (f id800Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.flg(i).F("pskip").SetBool(img, raw[n]&0x20 != 0)
		f.flg(i).F("skip").SetBool(img, raw[n]&0x10 != 0)
		f.flg(i).F("empty").SetBool(img, false)
	}
}

// nomi: 0 spazio; lettere con il bit 0x20 (A = 1); cifre e «*» con il bit 0x10
const id800Num = "0123456789+-=*/()|"

func id800Char(v int64) byte {
	switch {
	case v == 0:
		return ' '
	case v&0x20 != 0:
		if k := v & 0x1F; k >= 1 && k <= 26 {
			return 'A' + byte(k-1)
		}
		return ' '
	}
	return id800Num[v&0x0F]
}

func id800Code(ch byte) int64 {
	switch {
	case ch >= 'A' && ch <= 'Z':
		return int64(ch-'A'+1) | 0x20
	case ch >= '0' && ch <= '9':
		return int64(ch-'0') | 0x10
	case ch == '*':
		return 13 | 0x10
	}
	return 0
}

func (f id800Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, fl := f.rec(i), f.flg(i)
	if fl.F("empty").Bool(img) {
		return nil
	}
	mult := int64(5000)
	if r.F("mult_flag").Bool(img) {
		mult = 6250
	}
	c := &Chan{Rx: r.F("freq").Int(img) * mult}
	offs := r.F("offset").Int(img) * 5000
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - offs
	case 3:
		c.Tx = c.Rx + offs
	}
	c.TxTone, c.RxTone = icomTones(r.F("tmode").Int(img), r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img), r.F("dtcs_polarity").Int(img))
	md := r.F("mode").Int(img)
	c.Narrow = md == 1 || md == 3
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Scan = !fl.F("skip").Bool(img) && !fl.F("pskip").Bool(img)
	nb := make([]byte, 6)
	for k, n := range ic208Names {
		nb[k] = id800Char(r.F(n).Int(img))
	}
	c.Name = strings.TrimRight(string(nb), " ")
	return c
}

func (f id800Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, fl := f.rec(i), f.flg(i)
	if c == nil {
		fl.F("empty").SetBool(img, true)
		fl.F("bank").SetInt(img, 0x0A)
		return nil
	}
	old := f.Get(m, img, i)
	kept, rtone, ctone, dtcs := int64(600000), int64(8), int64(8), int64(0)
	mode, pskip := int64(0), false
	if icmobAir(c.Rx) {
		mode = 2
	}
	if old != nil {
		kept = r.F("offset").Int(img) * 5000
		rtone, ctone, dtcs = r.F("rtone").Int(img), r.F("ctone").Int(img), r.F("dtcs").Int(img)
		// il modo che non è una colonna del programma: DV sempre, AM / FM se la frequenza non cambia
		if om := r.F("mode").Int(img); om == 4 {
			mode = 4
		} else if om <= 3 && old.Rx == c.Rx {
			mode = om &^ 1
		}
		pskip = fl.F("pskip").Bool(img) && !c.Scan
	}
	if c.Narrow && mode != 4 {
		mode |= 1
	}
	tmode, rtone, ctone, dtcs, pol, err := icomTonesFor(c, rtone, ctone, dtcs)
	if err != nil {
		return err
	}
	mult := int64(5000)
	switch {
	case c.Rx%5000 == 0:
	case c.Rx%6250 == 0:
		mult = 6250
	default:
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 2, 3)
	if offs%5000 != 0 || offs/5000 > 0xFFFF {
		if dup != 0 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di 5 kHz)", offs)
		}
		offs = 600000
	}
	fl.F("empty").SetBool(img, false)
	if old == nil {
		r.F("tuning_step").SetInt(img, 0) // canale nuovo: passo di 5 kHz, come CHIRP
	}
	r.F("mult_flag").SetBool(img, mult == 6250)
	r.F("freq").SetInt(img, c.Rx/mult)
	r.F("offset").SetInt(img, offs/5000)
	r.F("duplex").SetInt(img, dup)
	r.F("mode").SetInt(img, mode)
	r.F("tmode").SetInt(img, tmode)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	name := []byte(m.cleanName(c.Name))
	for len(name) < 6 {
		name = append(name, ' ')
	}
	r.F("usealpha").SetBool(img, strings.TrimSpace(string(name)) != "")
	for k, n := range ic208Names {
		r.F(n).SetInt(img, id800Code(name[k]))
	}
	fl.F("skip").SetBool(img, !c.Scan && !pskip)
	fl.F("pskip").SetBool(img, pskip)
	if mode != 4 { // come CHIRP: senza il modo digitale i nominativi del canale si azzerano
		for _, k := range []string{"urcall", "rpt1call", "rpt2call"} {
			r.F(k).SetInt(img, 0)
		}
	}
	return nil
}

// ---------------------------------------------------------- ID-4100, ID-5100

type id5100Fam struct{ icmobBase }

const id5100Format = `
struct {
  u24  mult1:3,
       mult2:3,
       freq:18;
  u16  offset;
  u16  rtone:6,
       ctone:6,
       unknown1:1,
       mode:3;
  u8   dtcs;
  u8   tuning_step:4,
       unknown2:4;
  u8   unknown3;
  u8   tmode:4,
       duplex:2,
       dtcs_polarity:2;
  char name[16];
  u8   dv_code;
  u8   urcall[7];
  u8   rpt1call[7];
  u8   rpt2call[7];
} memory[1004];

#seekto 0xC040;
u8 usedflags[125];
#seekto 0xC0BE;
u8 skipflags[125];
#seekto 0xC13B;
u8 pskipflags[125];
`

// firme di chiusura della ID-5100 secondo la dimensione della memoria
var id5100Ends = map[int]string{0x3FB40: "Icom Inc.EE", 0x242C0: "Icom Inc.0C", 0x2A380: "Icom Inc.8E"}

func (id5100Fam) mem() *bwEl                 { return bwMust(id5100Format) }
func (f id5100Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f id5100Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }

// optFor: parametri della copia per una memoria di questa dimensione
func (f id5100Fam) optFor(m *genModel, size int) *icomOpt {
	o := f.icom(m)
	if size == o.size {
		return o
	}
	if end, ok := id5100Ends[size]; ok && len(o.sizes) > 0 {
		oo := *o
		oo.size, oo.end, oo.ranges, oo.sizes = size, end, [][3]int{{0, size, 64}}, nil
		return &oo
	}
	return nil
}

func (f id5100Fam) Match(m *genModel, img []byte) bool { return f.optFor(m, len(img)) != nil }

func (f id5100Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	o := f.optFor(m, len(img))
	if o == nil {
		return "", fmt.Errorf("l'immagine non è di una %s", m.Model)
	}
	return "", icomUpload(ctx, port, m.Baud, o, img, prog)
}

func (f id5100Fam) Rec(m *genModel, img []byte, i int) []byte {
	e := f.mem()
	return append(append([]byte{}, f.rec(i).Raw(img)...), icomB(icomBit(e.F("skipflags"), img, i))|icomB(icomBit(e.F("pskipflags"), img, i))<<1)
}

func (f id5100Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		e := f.mem()
		f.rec(i).SetRaw(img, raw[:n])
		icomSetBit(e.F("skipflags"), img, i, raw[n]&1 != 0)
		icomSetBit(e.F("pskipflags"), img, i, raw[n]&2 != 0)
		icomSetBit(e.F("usedflags"), img, i, false)
	}
}

// id5100Tmode: modo dei toni → valore nella radio (0 nessuno, 1 subtono,
// 3 subtono e squelch, 5 DCS, 9 subtono → DCS, 10 DCS → subtono, 11 due
// subtoni diversi); -1 se la radio non ha quella combinazione
func id5100Tmode(t, r genTone) int64 {
	switch k := icomToneMode(t, r); {
	case k >= 0:
		return []int64{0, 1, 3, 5}[k]
	case t.Mode == "Tone" && r.Mode == "DTCS":
		return 9
	case t.Mode == "DTCS" && r.Mode == "Tone":
		return 10
	case t.Mode == "Tone" && r.Mode == "Tone":
		return 11
	}
	return -1
}

func (id5100Fam) toneOK(t, r genTone) bool { return id5100Tmode(t, r) >= 0 }
func (id5100Fam) fitBySet()                {}

func (id5100Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	d := c.Tx - c.Rx
	return id5100Tmode(t, r) < 0 || d > 70000000 || d < -70000000
}

// id5100Mult: moltiplicatore della frequenza (0: 5 kHz, 1: 6,25 kHz, 2: 8,33 kHz)
func id5100Hz(v, mult int64) int64 {
	switch mult {
	case 1:
		return v * 6250
	case 2:
		return v * 25000 / 3
	}
	return v * 5000
}

func (f id5100Fam) Get(m *genModel, img []byte, i int) *Chan {
	e := f.mem()
	if icomBit(e.F("usedflags"), img, i) {
		return nil
	}
	r := f.rec(i)
	mult := r.F("mult1").Int(img)
	if mult > 2 {
		return nil
	}
	c := &Chan{Rx: id5100Hz(r.F("freq").Int(img), mult)}
	offs := id5100Hz(r.F("offset").Int(img), mult)
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - offs
	case 2:
		c.Tx = c.Rx + offs
	}
	mode := r.F("mode").Int(img)
	c.Dig = mode == 5
	c.Narrow = mode == 1 || mode == 4
	if !c.Dig {
		tone := func(k int64) string {
			if k >= 0 && int(k) < len(chirpTones) {
				return fmtTone(chirpTones[k])
			}
			return "88.5"
		}
		dcs := func(inv bool) string {
			code, p := 23, "N"
			if k := int(r.F("dtcs").Int(img)); k < len(dtcsCodes) {
				code = dtcsCodes[k]
			}
			if inv {
				p = "I"
			}
			return fmt.Sprintf("D%03d%s", code, p)
		}
		pol := r.F("dtcs_polarity").Int(img)
		rt, ct := tone(r.F("rtone").Int(img)), tone(r.F("ctone").Int(img))
		switch r.F("tmode").Int(img) {
		case 1:
			c.TxTone = rt
		case 3:
			c.TxTone, c.RxTone = ct, ct
		case 5:
			c.TxTone, c.RxTone = dcs(pol&2 != 0), dcs(pol&1 != 0)
		case 9:
			c.TxTone, c.RxTone = rt, dcs(pol&1 != 0)
		case 10:
			c.TxTone, c.RxTone = dcs(pol&2 != 0), ct
		case 11:
			c.TxTone, c.RxTone = rt, ct
		}
	}
	c.Power = m.powerSem(0)
	c.Scan = !icomBit(e.F("skipflags"), img, i) && !icomBit(e.F("pskipflags"), img, i)
	c.Name = strings.TrimRight(r.F("name").Str(img), " ")
	return c
}

func (f id5100Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	e, r := f.mem(), f.rec(i)
	if c == nil {
		icomSetBit(e.F("usedflags"), img, i, true)
		icomSetBit(e.F("skipflags"), img, i, false)
		icomSetBit(e.F("pskipflags"), img, i, false)
		return nil
	}
	old := f.Get(m, img, i)
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rx, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tmode := int64(0)
	if !c.Dig {
		if tmode = id5100Tmode(t, rx); tmode < 0 {
			return fmt.Errorf("la radio non ha questa combinazione di toni")
		}
	}
	rtone, ctone, dtcs, pol := int64(8), int64(8), int64(0), int64(0)
	kept, step, oldMode, pskip := int64(600000), int64(0), int64(0), false
	// come CHIRP, subtoni, DCS, scostamento e passo già scritti nella posizione
	// restano anche se il canale era vuoto (purché i dati siano leggibili)
	if r.F("mult1").Int(img) <= 2 {
		if k := r.F("rtone").Int(img); int(k) < len(chirpTones) {
			rtone = k
		}
		if k := r.F("ctone").Int(img); int(k) < len(chirpTones) {
			ctone = k
		}
		if k := r.F("dtcs").Int(img); int(k) < len(dtcsCodes) {
			dtcs = k
		}
		kept = id5100Hz(r.F("offset").Int(img), r.F("mult1").Int(img))
		// (i passi 3 e da 11 in su non esistono: CHIRP li riporta a 5 kHz)
		if step = r.F("tuning_step").Int(img); step == 3 || step > 10 {
			step = 0
		}
	}
	if old != nil {
		oldMode = r.F("mode").Int(img)
		pskip = icomBit(e.F("pskipflags"), img, i) && !c.Scan
		// i modi dei toni che il programma non mostra (squelch rovesciati, DCS solo in trasmissione) restano
		if om := r.F("tmode").Int(img); !c.Dig && tmode == 0 && (om == 6 || om == 7 || om == 8) {
			tmode = om
		}
	}
	idx := func(g genTone) (int64, error) {
		k := int64(-1)
		if g.Mode == "Tone" {
			k = icomIndex(chirpTones, g.Hz10)
		} else {
			k = icomIndex(dtcsCodes, g.Code)
		}
		if k < 0 {
			return 0, fmt.Errorf("tono non disponibile su questa radio")
		}
		return k, nil
	}
	if !c.Dig {
		if t.Mode == "Tone" {
			if rtone, err = idx(t); err != nil {
				return err
			}
			if tmode == 3 {
				ctone = rtone
			}
		}
		if rx.Mode == "Tone" {
			if ctone, err = idx(rx); err != nil {
				return err
			}
		}
		for _, g := range []genTone{rx, t} {
			if g.Mode == "DTCS" {
				if dtcs, err = idx(g); err != nil {
					return err
				}
			}
		}
		if t.Mode == "DTCS" && t.Inv {
			pol |= 2
		}
		if rx.Mode == "DTCS" && rx.Inv {
			pol |= 1
		}
	}
	// moltiplicatore: come CHIRP, prima 6,25 kHz, poi 8,33 kHz (banda aerea), poi 5 kHz
	mult, fv := int64(0), int64(0)
	k833 := (c.Rx*3 + 12500) / 25000
	switch {
	case c.Rx%6250 == 0:
		mult, fv = 1, c.Rx/6250
	case c.Rx%5000 == 0:
		mult, fv = 0, c.Rx/5000
	case icmobAir(c.Rx) && id5100Hz(k833, 2) == c.Rx:
		mult, fv = 2, k833
	default:
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz (multipli di 5 o di 6,25 kHz)", fmtMHz(c.Rx))
	}
	if fv > 0x3FFFF {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	dup, offs := icmobDup(c, kept, 1, 2)
	div := []int64{5000, 6250, 8333}[mult]
	ov := offs / div
	if mult == 2 {
		ov = (offs*3 + 12500) / 25000
	}
	if id5100Hz(ov, mult) != offs || ov > 0xFFFF {
		if dup != 0 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", offs, div)
		}
		ov = 0
	}
	mode := int64(0)
	switch {
	case c.Dig:
		mode = 5
	case icmobAir(c.Rx) || (old != nil && (oldMode == 3 || oldMode == 4) && old.Rx == c.Rx):
		mode = 3
	}
	if c.Narrow && mode != 5 {
		mode++
	}
	if c.Dig && (old == nil || oldMode != 5) {
		// canale D-STAR nuovo: chiamata generale, nessun ripetitore
		r.F("urcall").SetRaw(img, id31Call("CQCQCQ"))
		r.F("rpt1call").SetRaw(img, id31Call(""))
		r.F("rpt2call").SetRaw(img, id31Call(""))
		r.F("dv_code").SetInt(img, 0)
	}
	icomSetBit(e.F("usedflags"), img, i, false)
	icomSetBit(e.F("skipflags"), img, i, !c.Scan && !pskip)
	icomSetBit(e.F("pskipflags"), img, i, pskip)
	r.F("mult1").SetInt(img, mult)
	r.F("mult2").SetInt(img, mult)
	r.F("freq").SetInt(img, fv)
	r.F("offset").SetInt(img, ov)
	r.F("tuning_step").SetInt(img, step)
	r.F("name").SetStr(img, m.cleanName(c.Name), ' ')
	r.F("mode").SetInt(img, mode)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("dtcs_polarity").SetInt(img, pol)
	r.F("tmode").SetInt(img, tmode)
	r.F("duplex").SetInt(img, dup)
	for _, k := range []string{"unknown1", "unknown2", "unknown3"} {
		r.F(k).SetInt(img, 0)
	}
	return nil
}
