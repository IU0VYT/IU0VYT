// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: h777.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// ottobre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Famiglia Baofeng BF-888S (driver h777.py di CHIRP): BF-888S, BF-M4, MP31,
// BF-1901, BF-1904, BF-1909. 16 canali (38 sulla MP31), senza nomi, 9600 baud.
//
// Protocollo: 0x02, pausa 100 ms, "PROGRAM" (o "PWPG970" sulle BF-19xx) →
// 0x06; 0x02 → identificativo (8 byte, es. "P3107…"); 0x06 → 0x06.
// lettura: 'R' indirizzo(2) 0x08 → 'W' indirizzo 0x08 + 8 byte; 0x06 → 0x06.
// scrittura: 'W' indirizzo 0x08 + 8 byte → 0x06. Fine: 'E'.

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

const h777Format = `
#seekto 0x%04X;
struct {
    lbcd rxfreq[4];
    lbcd txfreq[4];
    lbcd rxtone[2];
    lbcd txtone[2];
    u8 unknown3:1,
       unknown2:1,
       unknown1:1,
       skip:1,
       highpower:1,
       narrow:1,
       beatshift:1,
       bcl:1;
    u8 unknown4[3];
} memory[%d];
`

// subtoni CTCSS di CHIRP (chirp_common.TONES)
var chirpTones = []int{670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148,
	1188, 1230, 1273, 1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835,
	1862, 1899, 1928, 1966, 1995, 2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

// subtono più vicino tra quelli di CHIRP (a parità, il primo)
func chirpClosestTone(t10 float64) int {
	best, bd := chirpTones[0], math.Inf(1)
	for _, v := range chirpTones {
		if d := math.Abs(float64(v) - t10); d < bd {
			best, bd = v, d
		}
	}
	return best
}

type h777Opt struct {
	cmd []byte
	// detect: come RetevisH777.detect_from_serial di CHIRP, prima si prova il
	// comando della H777 V4 («C777HAM»); l'identificativo dice quale radio è
	// collegata. Se la radio non risponde si riprova con cmd (più robusto di CHIRP).
	detect   []byte
	idents   [][]byte
	ranges   [][2]int
	memsize  int
	scramble bool // impostazione "beatshift" conservata come quella del canale
	match    bool
	base     int // indirizzo del primo canale
	// gt22: come il programma del costruttore della GT-22 (canali sempre a
	// banda stretta, bit «ScanAdd» sempre a 1: la radio non ha la scansione)
	gt22 bool
	// endF: la radio risponde 'F' a 'E' (radio simulata, sequenza di scrittura
	// del programma della GT-22)
	endF bool
	// noBeat: come i programmi «BF_V1_FH» e «GT-22», che nei canali scritti
	// azzerano il bit 1 (beatshift: queste radio non hanno lo scrambler)
	noBeat bool
	// 4.9 za758 (Zartek ZA-758, ZartekZA758Radio di h777.py): i bit del canale
	// sono PTT ID, compander e scrambler (si conservano), il canale nuovo parte
	// dai bit 0xF7 e prima della lettura la radio invia la sua password (6 byte)
	za758 bool
	// 4.49 (Retevis RT7, dal programma del costruttore): readRanges, se c'è, sono le
	// sole zone che si leggono (il resto dell'immagine resta a FF); skipBlank non
	// scrive le zone dopo i canali che nell'immagine sono tutte a FF (scheda nuova:
	// la radio tiene le sue impostazioni)
	readRanges [][2]int
	skipBlank  bool
}

func (o *h777Opt) reads(a int) bool {
	if o.readRanges == nil {
		return true
	}
	for _, r := range o.readRanges {
		if a >= r[0] && a < r[1] {
			return true
		}
	}
	return false
}

// 4.9: canale della Zartek ZA-758 (ZA758_MEM_FORMAT di h777.py)
const za758Format = `
#seekto 0x0010;
struct {
    lbcd rxfreq[4];
    lbcd txfreq[4];
    lbcd rxtone[2];
    lbcd txtone[2];
    u8 pttid:1,
       compander:1,
       scramble:1,
       skip:1,
       highpower:1,
       narrow:1,
       unknown1:1,
       bcl:1;
    u8 unknown2[3];
} memory[16];
`

type h777Fam struct{}

func init() {
	pw := func(h float64) []genPower {
		return []genPower{{"Bassa 1 W", 1, 2}, {fmt.Sprintf("Alta %g W", h), h, 0}}
	}
	mk := func(id, model, rclass, name string, slots int, o h777Opt, p []genPower, bands []band) *genModel {
		oo := o
		return &genModel{ID: id, Vendor: "Baofeng", Model: model, RClass: rclass, Name: name, Slots: slots, First: 1,
			NameMax: 0, Powers: p, Bands: bands, Narrow: true, HasScan: true, DCS: dtcsAll(), Baud: 9600,
			Fam: h777Fam{}, Opt: &oo, Notes: "Radio senza display: i canali non hanno nome."}
	}
	std := h777Opt{cmd: []byte("PROGRAM"), idents: [][]byte{[]byte("P3107")}, ranges: [][2]int{{0x0000, 0x0110}, {0x0380, 0x03E0}, {0x02B0, 0x02C0}},
		memsize: 0x03E0, scramble: true, base: 0x0010}
	o888 := std
	o888.match = true
	b19 := std
	b19.cmd, b19.scramble = []byte("PWPG970"), false
	b1909 := b19
	b1909.idents = [][]byte{[]byte("P320h"), []byte("P3107\xF4AM")}
	b1909.ranges = [][2]int{{0x0000, 0x0110}, {0x0250, 0x0260}, {0x02B0, 0x02C0}, {0x03C0, 0x03E0}}
	b1909.memsize = 0x03F0
	mp := std
	mp.idents, mp.ranges, mp.memsize, mp.base = [][]byte{[]byte("P3107\xf7\x00\x00")}, [][2]int{{0x0000, 0x0400}}, 0x0400, 0
	genRegister(
		mk("bf-888s", "BF-888", "H777Radio", "Baofeng BF-888S", 16, o888, pw(5), []band{{400000000, 490000000}}),
		mk("bf-m4", "BF-M4", "BFM4Radio", "Baofeng BF-M4", 16, std, pw(5), []band{{400000000, 490000000}}),
		mk("bf-mp31", "MP31", "MP31Radio", "Baofeng MP31", 38, mp, pw(5), []band{{400000000, 490000000}}),
		mk("bf-1901", "BF-1901", "BF1901Radio", "Baofeng BF-1901", 16, b19, pw(5), []band{{400000000, 520000000}}),
		mk("bf-1904", "BF-1904", "BF1904Radio", "Baofeng BF-1904", 16, b19, pw(10), []band{{400000000, 520000000}}),
		mk("bf-1909", "BF-1909", "BF1909Radio", "Baofeng BF-1909", 16, b1909, pw(5), []band{{400000000, 520000000}}),
	)
	// Baofeng BF-9700 (e BF-S56 Max): come la BF-1909 (stessi identificativi
	// «P3107»/«P320h», stesso comando «PWPG970» del programma WP970), ma con la
	// EEPROM letta fino a 0x0400. Driver proposto per CHIRP da chi lo usa sulle
	// proprie BF-9700 (segnalazione #11696 di CHIRP): lettura e scrittura provate
	// sulle radio vere; si scrivono le stesse aree della BF-1909.
	b9700 := b1909
	b9700.memsize = 0x0400
	x9700 := mk("bf-9700", "BF-1909", "BF1909Radio", "Baofeng BF-9700 / BF-S56 Max", 16, b9700, pw(5), []band{{400000000, 520000000}})
	x9700.NoChirp = true
	x9700.Notes = "Radio senza display: i canali non hanno nome. Stessa memoria della BF-1909 di CHIRP (nei file .img " +
		"compare come BF-1909); driver segnalato a CHIRP da un utente che lo usa in lettura e scrittura sulle sue BF-9700."
	genRegister(x9700)
	// Baofeng BF-C2 / BF-V2 e BF-88ST: i programmi del costruttore (BF_V1_FH,
	// «RT69») usano lo stesso protocollo, la stessa memoria e lo stesso
	// identificativo («P3107», riscritto al contrario in 0x3D0) della BF-888S.
	pmr := []genPower{{"Bassa", 0.5, 2}, {"Alta", 0.5, 0}}
	for _, v := range []struct{ id, model, name string }{
		{"bf-c2", "BF-C2", "Baofeng BF-C2 / BF-V2"},
		{"bf-88st", "BF-88ST", "Baofeng BF-88ST"},
		// 4.90: il programma «BF_V1_FH» è quello che Radtel pubblica per la RT88 (cartella «V1»)
		{"bf-v1", "BF-V1", "Baofeng BF-V1"},
		{"rtl-rt88", "RT88", "Radtel RT88"},
	} {
		x := mk(v.id, v.model, "H777Radio", v.name, 16, std, pmr, []band{{400000000, 490000000}})
		x.NoChirp = true
		if strings.HasPrefix(v.id, "rtl-") {
			x.Vendor = "Radtel"
			x.Powers = []genPower{{"Bassa", 0, 2}, {"Alta", 0, 0}}
		}
		x.Notes = "Radio senza display: i canali non hanno nome. Ricavato dal programma del costruttore: " +
			"stessa memoria della BF-888S di CHIRP (nei file .img compare come BF-888)."
		genRegister(x)
	}
	// Baofeng GT-68 (FRS) e GT-22 (PMR446): programmi del costruttore «BF_V1_FH»
	// (pacchetto Baofeng_GT-68_CPS) e «GT-22» (GT-22 Programming Software
	// 20200318), stessa classe del protocollo (AnaCps.Data.DataProtocol) e stessa
	// memoria della BF-888S: 16 canali da 0x0010, impostazioni in 0x02B0 e 0x03C0.
	// Il programma della GT-22 scrive sempre i canali a banda stretta e con il bit
	// «ScanAdd» a 1 (la GT-22 non ha la scansione) e prima di scrivere legge la
	// password in 0x0130; CHIRP (segnalazione #9633) legge la GT-22 come Retevis
	// H777 e un utente la scrive con il programma della BF-88E, cioè con il
	// protocollo della BF-888S: lo stesso usato qui.
	o68 := std
	o68.noBeat = true
	g68 := mk("bf-gt68", "BF-888", "H777Radio", "Baofeng GT-68 (FRS)", 16, o68, []genPower{{"Bassa", 0.5, 2}, {"Alta", 2, 0}}, []band{{400000000, 490000000}})
	g68.NoChirp = true
	g68.Notes = "Radio senza display: i canali non hanno nome. Ricavata dal programma del costruttore «BF_V1_FH» (pacchetto GT-68): " +
		"stessa memoria e stesso protocollo della BF-888S di CHIRP (nei file .img compare come BF-888)."
	o22 := std
	o22.gt22, o22.endF, o22.noBeat = true, true, true
	g22 := mk("bf-gt22", "BF-888", "H777Radio", "Baofeng GT-22 (PMR446)", 16, o22, pmr, []band{{400000000, 490000000}})
	g22.NoChirp, g22.HasScan = true, false
	g22.Notes = "Radio senza display: i canali non hanno nome. Ricavata dal programma del costruttore «GT-22»: stessa memoria della BF-888S, " +
		"canali sempre a banda stretta (come scrive il programma); la radio non ha la scansione. Se sulla radio è impostata una password, " +
		"il programma del costruttore la chiede: questo programma, come CHIRP, non la controlla."
	genRegister(g68, g22)

	// 4.49: Retevis RT7, dal programma del costruttore «RT7 Programming Software»
	// (scheda APPOGGIO\ANALISI_Retevis_RT7.md). È una radio della famiglia della
	// BF-888S: stesso saluto («PROGRAM»), stessi canali di 16 byte da 0x0010 e
	// stesse impostazioni a 0x02B0 e 0x03C0; si identifica come la BF-1909 di CHIRP
	// («P3107» F4 «AM»: il programma ne guarda i primi quattro byte). Il programma
	// legge e scrive solo 0x0010-0x010F, 0x02B0-0x02BF, 0x03C0-0x03C7 e 0x03D0-0x03D7;
	// quest'ultima riga è il tipo di modello (la banda della radio) e qui non si
	// scrive mai. Limiti di frequenza della finestra del programma: 400-470 MHz.
	o7 := std
	o7.idents = [][]byte{[]byte("P3107\xF4")}
	o7.readRanges = [][2]int{{0x0010, 0x0110}, {0x02B0, 0x02C0}, {0x03C0, 0x03C8}, {0x03D0, 0x03D8}}
	o7.ranges = [][2]int{{0x0010, 0x0110}, {0x02B0, 0x02C0}, {0x03C0, 0x03C8}}
	o7.skipBlank = true
	rt7 := mk("rt-rt7", "RT7", "BF1909Radio", "Retevis RT7", 16, o7, []genPower{{"Bassa", 1, 2}, {"Alta", 5, 0}}, []band{{400000000, 470000000}})
	rt7.Vendor, rt7.NoChirp = "Retevis", true
	rt7.Notes = "Radio senza display: i canali non hanno nome. Ricavata dal programma del costruttore: stessa famiglia della Baofeng BF-888S " +
		"(nei file .img compare come BF-1909). Si leggono e si scrivono solo le zone che usa il programma del costruttore; il tipo di modello (la banda della radio) non si scrive mai. " +
		"Non provata su una radio vera: prima la sola lettura."
	genRegister(rt7)

	// 4.9: Zartek ZA-758 (ZartekZA758Radio di h777.py)
	za := h777Opt{cmd: []byte("LROGRAM"), idents: [][]byte{[]byte("SMP558\x00\x00")},
		ranges: [][2]int{{0x0000, 0x0110}, {0x03A0, 0x03D0}, {0x03E0, 0x03F0}}, memsize: 0x0400, base: 0x0010, za758: true}
	zx := mk("zt-za758", "ZA-758", "ZartekZA758Radio", "Zartek ZA-758", 16, za,
		[]genPower{{"Bassa 0,5 W", 0.5, 2}, {"Alta 2 W", 2, 0}}, []band{{400000000, 470000000}})
	zx.Vendor = "Zartek"
	zx.Notes = "Radio senza display: i canali non hanno nome. Scrambler, compander e PTT ID di ogni canale si conservano. Driver di CHIRP."
	genRegister(zx)

	h777Detect := std
	h777Detect.detect = []byte("C777HAM")
	// 4.0: altri modelli della stessa famiglia in CHIRP (h777.py), con lo stesso
	// protocollo e la stessa memoria della BF-888S / BF-M4 / BF-1904
	other := func(id, vendor, model, rclass, name string, o h777Opt, p []genPower, bands []band) *genModel {
		x := mk(id, model, rclass, name, 16, o, p, bands)
		x.Vendor = vendor
		return x
	}
	genRegister(
		other("rt-h777", "Retevis", "H777", "RetevisH777", "Retevis H777", h777Detect, pw(5), []band{{400000000, 490000000}}),
		other("rt-h777plus", "Retevis", "H777 Plus", "H777PlusRadio", "Retevis H777 Plus", std, pw(5), []band{{400000000, 490000000}}),
		other("rd-ga2s", "Radioddity", "GA-2S", "ROGA2SRadio", "Radioddity GA-2S", std, pw(5), []band{{400000000, 490000000}}),
		other("mt-mt8s", "MaxTalker", "MT-8S", "MT8SRadio", "MaxTalker MT-8S", std, pw(5), []band{{400000000, 490000000}}),
		other("mv-ra100", "Maverick", "RA-100", "MAVERICKRA100Radio", "Maverick RA-100", std, pw(5), []band{{400000000, 490000000}}),
		other("mv-ra425", "Maverick", "RA-425", "MAVERICKRA425Radio", "Maverick RA-425", b19, pw(10), []band{{400000000, 520000000}}),
	)
}

// tutti i codici DCS ottali a tre cifre (radio che accettano qualsiasi codice)
func dtcsAll() []int { return dtcsCodes }

func h777o(m *genModel) *h777Opt { return m.Opt.(*h777Opt) }

func (h777Fam) mem(m *genModel) *bwEl {
	if h777o(m).za758 {
		return bwMust(za758Format)
	}
	return bwMust(fmt.Sprintf(h777Format, h777o(m).base, m.Slots))
}

func (f h777Fam) layout(m *genModel) *bwEl { return f.mem(m) }

func (f h777Fam) rec(m *genModel, i int) *bwEl { return f.mem(m).F("memory").I(i) }

func (f h777Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(m, i).Raw(img)...)
}

func (f h777Fam) PutRec(m *genModel, img []byte, i int, raw []byte) { f.rec(m, i).SetRaw(img, raw) }

func (f h777Fam) Match(m *genModel, img []byte) bool {
	return h777o(m).match && len(img) == h777o(m).memsize
}

func bcdByte(b byte) int64 { return int64(b>>4)*10 + int64(b&0x0F) }

// tono (lbcd[2], bit 0x80 = DCS, 0x40 = invertito)
func h777ToneDec(raw []byte) string {
	if raw[0] == 0xFF && raw[1] == 0xFF {
		return ""
	}
	v := bcdByte(raw[0]) + 100*bcdByte(raw[1]&0x3F)
	if raw[1]&0x80 != 0 {
		return genTone{Mode: "DTCS", Code: int(v), Inv: raw[1]&0x40 != 0}.String()
	}
	t := float64(v)
	tone := int(v)
	if idxInt(chirpTones, tone) < 0 {
		tone = chirpClosestTone(t)
	}
	return fmtTone(tone)
}

func decToBCD(v int64) byte { return byte(v/10%10)<<4 | byte(v%10) }

func h777ToneEnc(dst []byte, t genTone) {
	switch t.Mode {
	case "":
		dst[0], dst[1] = 0xFF, 0xFF
	case "Tone":
		v := int64(t.Hz10)
		dst[1] &^= 0xC0
		dst[0] = decToBCD(v % 100)
		dst[1] = dst[1]&0xC0 | decToBCD(v/100%100)&^0xC0
	case "DTCS":
		dst[1] |= 0x80
		if t.Inv {
			dst[1] |= 0x40
		} else {
			dst[1] &^= 0x40
		}
		v := int64(t.Code)
		dst[0] = decToBCD(v % 100)
		dst[1] = dst[1]&0xC0 | decToBCD(v/100%100)&^0xC0
	}
}

func (f h777Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(m, i)
	rx := r.F("rxfreq").Int(img) * 10
	if rx == 0 || bytes.Equal(r.F("rxfreq").Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		return nil
	}
	c := &Chan{Rx: rx}
	if bytes.Equal(r.F("txfreq").Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		c.TxOff, c.Tx = true, rx
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	c.Narrow = r.F("narrow").Bool(img)
	c.Power = m.powerSem(int(r.F("highpower").Int(img)))
	c.Scan = !r.F("skip").Bool(img)
	c.TxTone = h777ToneDec(r.F("txtone").Raw(img))
	c.RxTone = h777ToneDec(r.F("rxtone").Raw(img))
	return c
}

func (f h777Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(m, i)
	if c == nil {
		r.Fill(img, 0xFF)
		return nil
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if raw := r.F("rxfreq").Raw(img); h777o(m).za758 && (bytes.Equal(raw, []byte{0xFF, 0xFF, 0xFF, 0xFF}) || bytes.Equal(raw, make([]byte, 4))) {
		// ZA-758: canale nuovo con i bit della radio (scrambler, compander e PTT ID spenti)
		r.SetRaw(img, append(append(bytes.Repeat([]byte{0xFF}, 12), 0xF7), 0xFF, 0xFF, 0xFF))
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").Fill(img, 0xFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	h777ToneEnc(r.F("txtone").Raw(img), tt)
	h777ToneEnc(r.F("rxtone").Raw(img), rt)
	r.F("narrow").SetBool(img, c.Narrow || h777o(m).gt22)
	r.F("highpower").SetBool(img, m.powerIndex(c.Power) == 1)
	r.F("skip").SetBool(img, !c.Scan || h777o(m).gt22)
	if h777o(m).za758 {
		return nil // PTT ID, compander, scrambler e bcl restano come sono
	}
	if h777o(m).noBeat {
		r.F("beatshift").SetInt(img, 0)
	}
	// bcl e beatshift (impostazioni del canale) restano come sono
	r.F("unknown1").SetInt(img, 0)
	r.F("unknown2").SetInt(img, 0)
	r.F("unknown3").SetInt(img, 0)
	return nil
}

// ---------------------------------------------------------------- protocollo

type h777Sess struct {
	ctx context.Context
	p   Port
}

func (s *h777Sess) sleep(d time.Duration) error {
	return drvSleep(s.ctx, s.p, d)
}

func (s *h777Sess) read(n int, to time.Duration) ([]byte, error) {
	b := make([]byte, n)
	if err := s.p.ReadFull(s.ctx, b, to); err != nil {
		return nil, err
	}
	return b, nil
}

// h777V4Idents: identificativi della Retevis H777 V4 (retevis_h777v4.py), che ha
// un'altra memoria (4.8: scheda propria, drv_h777v4.go)
var h777V4Idents = [][]byte{bytes.Repeat([]byte{0}, 6), bytes.Repeat([]byte{0xFF}, 6)}

func (s *h777Sess) enter(m *genModel) ([]byte, error) {
	o := h777o(m)
	if o.detect == nil {
		return s.enterWith(m, o.cmd)
	}
	ident, err := s.enterWith(m, o.detect)
	if err == nil || err == errCancelled {
		return ident, err
	}
	for _, id := range h777V4Idents {
		if bytes.HasPrefix(ident, id) {
			return ident, rErr("la radio è una %s V4 (nuova versione, memoria diversa): usa la scheda «Retevis H777 V4 (nuova versione)»", m.Name)
		}
	}
	if ident != nil {
		return ident, err
	}
	// nessuna risposta al comando della V4: uscita e comando classico
	_ = s.p.Write([]byte("E"))
	if err := s.sleep(1500 * time.Millisecond); err != nil {
		return nil, err
	}
	return s.enterWith(m, o.cmd)
}

func (s *h777Sess) enterWith(m *genModel, cmd []byte) ([]byte, error) {
	o := h777o(m)
	if err := s.p.Write([]byte{0x02}); err != nil {
		return nil, err
	}
	if err := s.sleep(100 * time.Millisecond); err != nil {
		return nil, err
	}
	if err := s.p.Write(cmd); err != nil {
		return nil, err
	}
	ack, err := s.read(1, 500*time.Millisecond)
	if err == errTimeout {
		return nil, rErr("la radio non risponde")
	}
	if err != nil {
		return nil, err
	}
	if ack[0] != 0x06 {
		return nil, rErr("la radio ha rifiutato la modalità di programmazione")
	}
	if err := s.p.Write([]byte{0x02}); err != nil {
		return nil, err
	}
	ident := readUpTo(s.ctx, s.p, 8, 500*time.Millisecond)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(ident) == 0 {
		return nil, rErr("la radio non risponde")
	}
	if err := s.p.Write([]byte{0x06}); err != nil {
		return nil, err
	}
	ack, err = s.read(1, 500*time.Millisecond)
	if err != nil || ack[0] != 0x06 {
		if err == errCancelled {
			return nil, err
		}
		return nil, rErr("nessuna conferma dopo l'identificazione")
	}
	ok := false
	for _, id := range o.idents {
		if bytes.Contains(ident, id) {
			ok = true
		}
	}
	if !ok {
		return ident, rErr("modello errato: la radio si identifica come %q", ident)
	}
	return ident, nil
}

func h777Open(ctx context.Context, port string) (*h777Sess, error) {
	p, err := openPort(port, 9600)
	if err != nil {
		return nil, err
	}
	return &h777Sess{ctx: ctx, p: p}, nil
}

func (f h777Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	o := h777o(m)
	s, err := h777Open(ctx, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, o.memsize, "Collegamento con la radio…")
	ident, err := s.enter(m)
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	info := fmt.Sprintf("identificativo %q", ident)
	if o.za758 {
		// ZA-758 (_pre_download): la radio invia la password di lettura, che
		// come CHIRP non si controlla
		if err := s.p.Write([]byte{0x05}); err != nil {
			return nil, info, err
		}
		if pw := readUpTo(ctx, s.p, 6, 500*time.Millisecond); len(pw) != 6 {
			return nil, info, rErr("la radio non ha inviato la password di lettura")
		}
		if err := s.p.Write([]byte{0x06}); err != nil {
			return nil, info, err
		}
		if ack, err := s.read(1, 500*time.Millisecond); err != nil || ack[0] != 0x06 {
			return nil, info, rErr("nessuna conferma dopo la password di lettura")
		}
	}
	var data []byte
	for a := 0; a < o.memsize; a += 8 {
		if ctx.Err() != nil {
			return nil, info, errCancelled
		}
		if !o.reads(a) {
			data = append(data, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF)
			continue
		}
		prog(a, o.memsize, "Lettura…")
		if err := s.p.Write([]byte{'R', byte(a >> 8), byte(a), 8}); err != nil {
			return nil, info, err
		}
		resp, err := s.read(12, 500*time.Millisecond)
		if err != nil || !bytes.Equal(resp[:4], []byte{'W', byte(a >> 8), byte(a), 8}) {
			if err == errCancelled {
				return nil, info, err
			}
			return nil, info, rErr("lettura del blocco 0x%04X non riuscita", a)
		}
		if err := s.p.Write([]byte{0x06}); err != nil {
			return nil, info, err
		}
		ack, err := s.read(1, 500*time.Millisecond)
		if err != nil || ack[0] != 0x06 {
			if err == errCancelled {
				return nil, info, err
			}
			return nil, info, rErr("nessuna conferma leggendo il blocco 0x%04X", a)
		}
		data = append(data, resp[4:]...)
	}
	if err := s.p.Write([]byte{'E'}); err != nil {
		return nil, info, err
	}
	prog(o.memsize, o.memsize, "Lettura completata")
	return data, info, nil
}

func (f h777Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	o := h777o(m)
	need := 0
	for _, r := range o.ranges {
		need = max(need, r[1])
	}
	if len(img) < need {
		return "", fmt.Errorf("immagine della memoria incompleta")
	}
	s, err := h777Open(ctx, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, o.memsize, "Collegamento con la radio…")
	ident, err := s.enterWith(m, h777o(m).cmd) // scrittura: come do_upload di CHIRP, solo il comando classico
	if err != nil {
		return "", genFail("Identificazione", err)
	}
	info := fmt.Sprintf("identificativo %q", ident)
	for k, r := range o.ranges {
		if o.skipBlank && k > 0 && bytes.Equal(img[r[0]:r[1]], bytes.Repeat([]byte{0xFF}, r[1]-r[0])) {
			continue
		}
		for a := r[0]; a < r[1]; a += 8 {
			prog(a, o.memsize, "Scrittura…")
			if err := s.p.Write(append([]byte{'W', byte(a >> 8), byte(a), 8}, img[a:a+8]...)); err != nil {
				return info, err
			}
			ack, err := s.read(1, 500*time.Millisecond)
			if err != nil || ack[0] != 0x06 {
				if err == errCancelled {
					return info, err
				}
				return info, rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
		}
	}
	if err := s.p.Write([]byte{'E'}); err != nil {
		return info, err
	}
	prog(o.memsize, o.memsize, "Scrittura completata")
	return info, nil
}
