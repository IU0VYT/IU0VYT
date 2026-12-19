// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
//
// Questo programma è software libero: puoi ridistribuirlo e/o modificarlo secondo
// i termini della GNU General Public License pubblicata dalla Free Software
// Foundation, versione 3 della licenza o (a tua scelta) qualsiasi versione
// successiva. È distribuito SENZA ALCUNA GARANZIA: vedi il file LICENSE.

// 4.70: Kenwood TM-D710 e TM-D710G in «modo clone» (copia intera della memoria,
// come il programma MCP del costruttore), accanto alle schede «dal vivo» della
// 4.50 (drv_kwlive.go), che leggono un canale alla volta. Mappa della memoria,
// regole dei canali e dialogo sono i fatti descritti dal driver di CHIRP
// tmd710.py (GPL-3.0-or-later, autori di CHIRP); il codice è scritto da zero.
//
// Memoria nell'immagine (uguale a quella di CHIRP, i file .img si scambiano):
//   - mappa dei canali (banda, salto) da 0x0E00, 2 byte per canale;
//   - 1030 canali da 16 byte da 0x1700 (0-999 normali, poi limiti di scansione e meteo);
//   - nomi da 8 byte da 0x5800 (TM-D710) o 0x5900 (TM-D710G).
// TM-D710: 0x9BA0 byte (blocchi 0x00-0x9B senza il 0x7F, più 0xFEF0-0xFF8F della
// radio). TM-D710G: 0x17D00 byte (0x7F blocchi da 0x000000, 0xFE da 0x010000).
//
// Differenza voluta dal driver di CHIRP: AM resta se la frequenza non cambia e
// un canale nuovo nella banda aerea nasce in AM (CHIRP scrive il modo scelto
// nella sua tabella).

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

type tmd710Opt struct {
	g    bool
	id   string // risposta al comando ID
	size int    // byte dell'immagine
}

// g: TM-D710G (serve a toneOK, che non riceve il modello)
type tmd710Fam struct{ g bool }

const (
	tmd710MapAt   = 0x0E00
	tmd710ChanAt  = 0x1700
	tmd710Size    = 0x9BA0
	tmd710GSize   = 0x17D00
	tmd710Wait    = 2 * time.Second
	tmd710NameLen = 8
)

// parti comuni della mappa (tmd710.py: MEM_DEFS)
const tmd710Defs = `
struct block1_fields {
u8   unk000[21];
u8   ansbck;
u8   pmrecall;
u8   pnlklk;
u8   dspmemch;
u8   m10mz;
u8   micsens;
u8   opband;
u8   unk01c;
u8   rptrmode;
u8   rptrhold;
u8   rptridx;
u8   unk020;
u8   pcbaud;
u8   unk022;
u8   pwdon;
u8   unk024[6];
char pswd[6];
};
struct dtmf_code {
char code[16];
};
struct dtmf_id {
char id[8];
};
struct block1a_fields {
u8   unk0120[80];
char rptrid[12];
u8   unk017c[132];
};
struct pm_grp {
u8   unk0200;
u8   a_mr;
u8   unk0202[5];
u8   a_pwr;
u8   wxalerta;
u8   asmsql;
u8   a_chn;
u8   unk020b;
u8   unk020c;
u8   b_mr;
u8   unk020e[5];
u8   b_pwr;
u8   wxalertb;
u8   bsmsql;
u8   b_chn;
u8   unk0217[27];
u8   sqclogic;
u8   txband;
u8   single;
u8   unk0235;
u8   mute;
u8   unk0237[9];
struct chns vfo[10];
char pwron[8];
u8   unk02e8[8];
char memgrplk[10];
u8   unk02fa[6];
struct {
    ul32 blow;
    ul32 bhigh;
} progvfo[10];
u8   beepon;
u8   beepvol;
u8   extspkr;
u8   ance;
u8   lang;
u8   vcvol;
u8   vcspd;
u8   pbkrpt;
u8   pbkint;
u8   cntrec;
u8   vhfaip;
u8   uhfaip;
u8   ssqlhu;
u8   mutehu;
u8   beatshft;
u8   tot;
u8   recall;
u8   eclnkspd;
u8   dtmfhld;
u8   dtmfspd;
u8   dtmfpau;
u8   dtmflck;
u8   rptrofst;
u8   rptr1750;
u8   bright;
u8   autobri;
u8   bkltclr;
u8   pf1key;
u8   pf2key;
u8   micpf1;
u8   micpf2;
u8   micpf3;
u8   micpf4;
u8   miclck;
u8   unk0372;
u8   scnrsm;
u8   apo;
u8   extband;
u8   extbaud;
u8   sqcsrc;
u8   autopm;
u8   dispbar;
u8   unk037a;
u8   bkltcont;
u8   dsprev;
u8   vsmode;
u8   intband;
u8   wxscntm;
u8   scntot;
u8   scncot;
u8   unk0382[14];
u8   abnd118;
u8   abnd144;
u8   abnd220;
u8   abnd300;
u8   abnd430;
u8   bbnd144;
u8   bbnd220;
u8   bbnd300;
u8   bbnd430;
u8   bbnd800;
u8   unk039a[102];
};
struct chmap_entry {
u8   band;
u8   skip;
};
struct name8 {
char name[8];
};
struct pm_name_entry {
char pmname[16];
};
struct mcp_com {
char comnt[32];
};
struct sky_cmd {
char cmdr[10];
char tptr[10];
u8  skytone;
};
`

const tmd710Format = `
struct chns {
ul32  rxfreq;
u8   tstep;
u8   mode;
u8   tmode:4,
    duplex:4;
u8   rtone;
u8   ctone;
u8   dtcs;
ul32 offset;
u8   splitstep;
u8   cross;
};
` + tmd710Defs + `
#seekto 0x0000;
struct block1_fields block1;
#seekto 0x0030;
struct dtmf_code dtmc[10];
struct dtmf_id dtmn[10];
struct block1a_fields block1a;
struct pm_grp pmg[6];
#seekto 0x0e00;
struct chmap_entry chmap[1030];
#seekto 0x01700;
struct chns ch_mem[1030];
#seekto 0x05760;
struct chns call[2];
#seekto 0x05800;
struct name8 ch_nam[1020];
#seekto 0x077e0;
struct name8 wxnam[10];
#seekto 0x07da0;
struct pm_name_entry pm_name[5];
#seekto 0x07df0;
struct mcp_com mcpcom;
#seekto 0x08460;
struct sky_cmd skycmd;
`

const tmd710GFormat = `
struct chns {
ul32  rxfreq;
u8   tstep;
u8   mode;
u8   tmode:4,
    duplex:4;
u8   rtone;
u8   ctone;
u8   dtcs;
u8   cross;
ul32 offset;
u8   splitstep;
};
` + tmd710Defs + `
#seekto 0x0000;
struct block1_fields block1;
#seekto 0x0030;
struct dtmf_code dtmc[10];
struct dtmf_id dtmn[10];
struct block1a_fields block1a;
struct pm_grp pmg[6];
#seekto 0x0e00;
struct chmap_entry chmap[1030];
#seekto 0x01700;
struct chns ch_mem[1030];
#seekto 0x058a0;
struct chns call[2];
#seekto 0x05900;
struct name8 ch_nam[1020];
#seekto 0x078e0;
struct name8 wxnam[10];
#seekto 0x07da0;
struct pm_name_entry pm_name[5];
#seekto 0x07df0;
struct mcp_com mcpcom;
#seekto 0x08660;
struct sky_cmd skycmd;
#seekto 0x10ef0;
struct {
u8   bmp[1896];
u8   unk11658[8];
char bmpfyl[64];
u8   unk116a0[95];
u8   bmpon;
} bitmap;
`

// subtoni della radio nell'ordine dei codici: i 50 soliti senza gli otto da
// 159,8 a 199,5 Hz aggiunti dopo
var tmd710Tones = func() []int {
	var out []int
	for _, t := range chirpTones {
		switch t {
		case 1598, 1655, 1713, 1773, 1835, 1899, 1966, 1995:
			continue
		}
		out = append(out, t)
	}
	return out
}()

// passi in Hz nell'ordine dei codici (8333 = 8,33 kHz)
var tmd710Steps = []int64{5000, 6250, 8333, 10000, 12500, 15000, 20000, 25000, 30000, 50000, 100000}

var tmd710Bands = []band{{118000000, 523995000}, {800000000, 1299995000}}

const tmd710Note = "Copia intera della memoria («modo clone»), più rapida della scheda che legge un canale alla volta. Collega il cavo alla porta PC " +
	"sul corpo della radio (non a quella del frontalino), con la radio accesa. 1000 canali (0-999) con nomi di 8 caratteri. Si scrivono solo " +
	"i canali: le impostazioni lette dalla radio si riscrivono come sono. Driver di CHIRP."

func init() {
	mk := func(id, model, rclass, name string, o tmd710Opt) *genModel {
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: rclass, Name: name,
			Slots: 1000, First: 0, NameMax: tmd710NameLen, Charset: charsetASCII,
			Powers: []genPower{{"Unica", 50, 0}}, Bands: tmd710Bands, Narrow: true, HasScan: true, NoTxOff: true,
			DCS: dtcsCodes, Baud: 9600, Fam: tmd710Fam{o.g}, Opt: &o, Notes: tmd710Note}
	}
	genRegister(
		mk("kw-tmd710-clone", "TM-D710_CloneMode", "KenwoodTMD710Radio", "Kenwood TM-D710A / TM-D710E (copia intera)",
			tmd710Opt{id: "TM-D710", size: tmd710Size}),
		mk("kw-tmd710g-clone", "TM-D710G_CloneMode", "KenwoodTMD710GRadio", "Kenwood TM-D710GA / TM-D710GE (copia intera)",
			tmd710Opt{g: true, id: "TM-D710G", size: tmd710GSize}),
	)
}

func tmd710o(m *genModel) *tmd710Opt { return m.Opt.(*tmd710Opt) }

func (tmd710Fam) noIdent() {}

func (tmd710Fam) layout(m *genModel) *bwEl {
	if tmd710o(m).g {
		return bwMust(tmd710GFormat)
	}
	return bwMust(tmd710Format)
}

func (tmd710Fam) Match(m *genModel, img []byte) bool { return len(img) == tmd710o(m).size }

func (tmd710Fam) rec(img []byte, i int) []byte { return img[tmd710ChanAt+i*16 : tmd710ChanAt+i*16+16] }
func (tmd710Fam) cmap(img []byte, i int) []byte {
	return img[tmd710MapAt+i*2 : tmd710MapAt+i*2+2]
}
func (tmd710Fam) name(m *genModel, img []byte, i int) []byte {
	at := 0x5800
	if tmd710o(m).g {
		at = 0x5900
	}
	return img[at+i*8 : at+i*8+8]
}

// posizione dei campi che cambiano fra i due modelli: «cross», scostamento, passo dello split
func (tmd710Fam) pos(m *genModel) (cross, offs, sstep int) {
	if tmd710o(m).g {
		return 10, 11, 15
	}
	return 15, 10, 14
}

func (f tmd710Fam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, f.rec(img, i)...)
	out = append(out, f.name(m, img, i)...)
	return append(out, f.cmap(img, i)...)
}

func (f tmd710Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < 26 {
		return
	}
	copy(f.rec(img, i), raw[:16])
	copy(f.name(m, img, i), raw[16:24])
	copy(f.cmap(img, i), raw[24:26])
}

func (f tmd710Fam) empty(img []byte, i int) bool {
	fr := binary.LittleEndian.Uint32(f.rec(img, i))
	return fr == 0 || fr == 0xFFFFFFFF
}

func tmd710Tone(k byte) string {
	if int(k) < len(tmd710Tones) {
		return fmtTone(tmd710Tones[k])
	}
	return ""
}

func tmd710Dcs(k byte) string {
	if int(k) < len(dtcsCodes) {
		return genTone{Mode: "DTCS", Code: dtcsCodes[k]}.String()
	}
	return ""
}

func (f tmd710Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(img, i)
	le := binary.LittleEndian
	cross, offs, _ := f.pos(m)
	c := &Chan{Rx: int64(le.Uint32(r)), Scan: f.cmap(img, i)[1] != 1, Narrow: r[5] == 1}
	c.Tx = c.Rx
	off := int64(le.Uint32(r[offs:]))
	switch r[6] & 0x0F {
	case 1:
		c.Tx = c.Rx + off
	case 2:
		c.Tx = c.Rx - off
	case 4:
		c.Tx = off
	}
	// modo dei toni: un bit per modo, vale l'ultimo della serie (come nel driver)
	tm := r[6] >> 4
	mode := 0 // 1 subtono in trasmissione, 2 nei due versi, 3 DCS, 4 incrociato
	if tmd710o(m).g {
		for k, bit := range []byte{8, 4, 2, 1} {
			if tm&bit != 0 {
				mode = k + 1
			}
		}
	} else {
		for k, bit := range []byte{4, 2, 1} {
			if tm&bit != 0 {
				mode = k + 1
			}
		}
	}
	switch mode {
	case 1:
		c.TxTone = tmd710Tone(r[7])
	case 2:
		c.TxTone, c.RxTone = tmd710Tone(r[8]), tmd710Tone(r[8])
	case 3:
		c.TxTone, c.RxTone = tmd710Dcs(r[9]), tmd710Dcs(r[9])
	case 4:
		switch r[cross] {
		case 1:
			c.TxTone, c.RxTone = tmd710Tone(r[7]), tmd710Dcs(r[9])
		case 2:
			c.TxTone, c.RxTone = tmd710Dcs(r[9]), tmd710Tone(r[8])
		default:
			c.TxTone, c.RxTone = tmd710Tone(r[7]), tmd710Tone(r[8])
		}
	}
	var nm []byte
	for _, b := range f.name(m, img, i) {
		if b < 127 {
			nm = append(nm, b)
		}
	}
	c.Name = strings.TrimRight(string(nm), " \t\r\n\v\f")
	return c
}

// tmd710ToneMode: 0 nessuno, 1 subtono in trasmissione, 2 lo stesso nei due
// versi, 3 lo stesso DCS nei due versi; solo TM-D710G: 4 subtoni diversi,
// 5 subtono → DCS, 6 DCS → subtono; -1 combinazione che la radio non ha
func tmd710ToneMode(g bool, t, r genTone) int {
	okT := func(x genTone) bool { return idxInt(tmd710Tones, x.Hz10) >= 0 }
	okD := func(x genTone) bool { return !x.Inv && idxInt(dtcsCodes, x.Code) >= 0 }
	switch {
	case t.Mode == "" && r.Mode == "":
		return 0
	case t.Mode == "Tone" && r.Mode == "" && okT(t):
		return 1
	case t.Mode == "Tone" && r.Mode == "Tone" && okT(t) && okT(r):
		if t.Hz10 == r.Hz10 {
			return 2
		}
		if g {
			return 4
		}
	case t.Mode == "DTCS" && r.Mode == "DTCS" && okD(t) && okD(r) && t.Code == r.Code:
		return 3
	case g && t.Mode == "Tone" && r.Mode == "DTCS" && okT(t) && okD(r):
		return 5
	case g && t.Mode == "DTCS" && r.Mode == "Tone" && okD(t) && okT(r):
		return 6
	}
	return -1
}

func (tmd710Fam) fitBySet() {}

func (f tmd710Fam) toneOK(t, r genTone) bool { return tmd710ToneMode(f.g, t, r) >= 0 }

func (tmd710Fam) fit(m *genModel, c *Chan) (bool, string) {
	return genRangeFit(c, tmd710Bands[0].Lo, tmd710Bands[1].Hi)
}

func tmd710InBand(hz int64) bool {
	for _, b := range tmd710Bands {
		if hz >= b.Lo && hz <= b.Hi {
			return true
		}
	}
	return false
}

// tmd710SplitStep: codice del primo passo con cui la radio raggiunge la frequenza
// (ordine di ricerca di CHIRP: 5, 10, 12,5, 6,25, 8,33 kHz…); 0 se nessuno
func tmd710SplitStep(hz int64) byte {
	for _, st := range []int64{5000, 10000, 12500, 6250} {
		if hz%st == 0 {
			return byte(idxInt64(tmd710Steps, st))
		}
	}
	if k := hz % 25000; k == 8330 || k == 16660 { // canali da 8,33 kHz della banda aerea
		return 2
	}
	return 0
}

func idxInt64(l []int64, v int64) int {
	for k, x := range l {
		if x == v {
			return k
		}
	}
	return -1
}

func (f tmd710Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, nm, mp := f.rec(img, i), f.name(m, img, i), f.cmap(img, i)
	le := binary.LittleEndian
	cross, offs, sstep := f.pos(m)
	g := tmd710o(m).g
	if c == nil {
		for k := range nm {
			nm[k] = 0xFF
		}
		le.PutUint32(r, 0xFFFFFFFF)
		le.PutUint32(r[offs:], 0x00FFFFFF)
		r[4], r[5], r[6], r[7], r[8], r[9] = 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF
		mp[0], mp[1] = 0xFF, 0xFF
		return nil
	}
	if c.TxOff {
		return fmt.Errorf("Questa radio non permette canali di sola ricezione")
	}
	if !tmd710InBand(c.Rx) {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	if c.Tx != c.Rx && !tmd710InBand(c.Tx) {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tmode := tmd710ToneMode(g, tt, rt)
	if tmode < 0 {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	name := strings.TrimRight(c.Name, " ")
	for _, ch := range name {
		if ch < 0x20 || ch > 0x7E {
			return fmt.Errorf("carattere non ammesso nel nome")
		}
	}
	if len(name) > tmd710NameLen {
		name = name[:tmd710NameLen]
	}
	oldRx := int64(le.Uint32(r))
	wasEmpty := f.empty(img, i)
	mode := byte(0)
	if wasEmpty {
		// posizione vuota: i valori di partenza del driver
		if le.Uint32(r) == 0xFFFFFFFF {
			r[sstep] = 0
		}
		r[4], r[7], r[8], r[9] = 0, 8, 8, 0
		le.PutUint32(r[offs:], 600000)
		if c.Rx >= 118000000 && c.Rx < 136000000 {
			mode = 2
		}
	} else if oldRx == c.Rx && r[5] == 2 {
		mode = 2
	} else if oldRx != c.Rx && c.Rx >= 118000000 && c.Rx < 136000000 {
		mode = 2
	}
	if mode != 2 && c.Narrow {
		mode = 1
	}
	for k := range nm {
		nm[k] = 0xFF
	}
	copy(nm, name)
	le.PutUint32(r, uint32(c.Rx))
	r[5] = mode
	ti := func(x genTone) byte { return byte(idxInt(tmd710Tones, x.Hz10)) }
	di := func(x genTone) byte { return byte(idxInt(dtcsCodes, x.Code)) }
	var tm, cr byte
	switch tmode {
	case 1:
		tm, r[7] = 8, ti(tt)
	case 2:
		tm, r[7], r[8] = 4, ti(tt), ti(tt)
	case 3:
		tm, r[9] = 2, di(tt)
	case 4:
		tm, cr, r[7], r[8] = 1, 3, ti(tt), ti(rt)
	case 5:
		tm, cr, r[7], r[9] = 1, 1, ti(tt), di(rt)
	case 6:
		tm, cr, r[9], r[8] = 1, 2, di(tt), ti(rt)
	}
	if !g {
		// TM-D710: nessuno 0, subtono 0xC, nei due versi 0xA, DCS 0x9
		tm = []byte{0, 0x0C, 0x0A, 0x09}[tmode]
	}
	r[cross] = cr
	dup := byte(0)
	switch d := c.Tx - c.Rx; {
	case d == 0:
		// simplex: lo scostamento memorizzato resta (come CHIRP)
	case d > 70000000 || d < -70000000:
		dup = 4
		le.PutUint32(r[offs:], uint32(c.Tx))
		r[sstep] = tmd710SplitStep(c.Tx)
	case d > 0:
		dup = 1
		le.PutUint32(r[offs:], uint32(d))
	default:
		dup = 2
		le.PutUint32(r[offs:], uint32(-d))
	}
	r[6] = tm<<4 | dup
	band := byte(5)
	switch {
	case c.Rx <= 135995000:
		band = 0
	case c.Rx >= 200000000 && c.Rx <= 299995000:
		band = 6
	case c.Rx >= 300000000 && c.Rx <= 399995000:
		band = 7
	case c.Rx >= 400000000 && c.Rx <= 523995000:
		band = 8
	case c.Rx >= 800000000:
		band = 9
	}
	mp[0], mp[1] = band, 0
	if !c.Scan {
		mp[1] = 1
	}
	return nil
}

// ---------------------------------------------------------------- collegamento

type tmd710Sess struct {
	*rawSess
	g bool
}

func (s *tmd710Sess) get(n int) ([]byte, error) {
	b, err := s.read(n, tmd710Wait)
	if err != nil {
		return nil, genFail("Collegamento", err)
	}
	return b, nil
}

// ident: «ID» alle velocità possibili, nell'ordine del driver
func (s *tmd710Sess) ident() (string, error) {
	for _, baud := range []int{9600, 57600, 19200, 38400} {
		if err := s.p.SetBaud(baud); err != nil {
			return "", err
		}
		s.p.Purge()
		if err := s.send([]byte("\rID\r")); err != nil {
			return "", err
		}
		var buf []byte
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) && len(buf) < 256 {
			b := readUpTo(s.ctx, s.p, 1, time.Until(deadline))
			if s.ctx.Err() != nil {
				return "", errCancelled
			}
			if len(b) == 0 {
				break
			}
			buf = append(buf, b...)
			if !bytes.HasSuffix(buf, []byte("\r")) {
				continue
			}
			line := strings.TrimSpace(string(buf))
			if strings.HasPrefix(line, "ID ") {
				return strings.TrimSpace(line[3:]), nil
			}
			buf = nil // «?» alla riga vuota di pulizia, o altro: si aspetta la riga dopo
		}
	}
	return "", genFail("Collegamento", errTimeout)
}

// tmd710Open: modello controllato, poi programmazione («0M PROGRAM»)
func tmd710Open(ctx context.Context, m *genModel, port string) (*tmd710Sess, error) {
	rs, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	o := tmd710o(m)
	s := &tmd710Sess{rs, o.g}
	fail := func(e error) (*tmd710Sess, error) {
		rs.p.Close()
		return nil, e
	}
	id, err := s.ident()
	if err != nil {
		return fail(err)
	}
	if id != o.id {
		for _, x := range genModels {
			if xo, ok := x.Opt.(*tmd710Opt); ok && xo.id == id {
				return fail(rErr("la radio è un altro modello: apri la scheda «%s»", x.Name))
			}
		}
		return fail(rErr("la radio è un altro modello (%s)", id))
	}
	if err := s.send([]byte("0M PROGRAM\r")); err != nil {
		return fail(err)
	}
	if r, err := s.get(3); err != nil || string(r) != "0M\r" {
		return fail(rErr("la radio non ha risposto come atteso al comando %s (%s)", "0M PROGRAM", fmt.Sprintf("% X", r)))
	}
	if o.g {
		// la TM-D710G in programmazione parla sempre a 57600 baud
		if err := s.p.SetBaud(57600); err != nil {
			return fail(err)
		}
		readUpTo(ctx, s.p, 1, time.Second)
		time.Sleep(250 * time.Millisecond)
	}
	return s, nil
}

func (s *tmd710Sess) close() {
	_ = s.send([]byte("E"))
	time.Sleep(50 * time.Millisecond)
	s.p.Close()
}

// cmd: intestazione di un comando (indirizzo di 2 byte, 3 sulla TM-D710G)
func (s *tmd710Sess) cmd(op byte, addr, n int) []byte {
	if s.g {
		return []byte{op, byte(addr >> 16), byte(addr >> 8), byte(addr), byte(n)}
	}
	return []byte{op, byte(addr >> 8), byte(addr), byte(n)}
}

// readAt: n byte (1-256) dall'indirizzo; la radio ripete l'intestazione con «W»
func (s *tmd710Sess) readAt(addr, n int) ([]byte, error) {
	h := s.cmd('R', addr, n)
	if err := s.send(h); err != nil {
		return nil, err
	}
	rep, err := s.get(len(h) + n)
	if err != nil {
		return nil, err
	}
	if rep[0] != 'W' || !bytes.Equal(rep[1:len(h)], h[1:]) {
		return nil, rErr("risposta inattesa della radio (%s)", fmt.Sprintf("% X", rep[:len(h)]))
	}
	if !s.g {
		// TM-D710: ogni lettura si conferma, e la radio risponde con un byte
		if err := s.send([]byte{0x06}); err != nil {
			return nil, err
		}
		if _, err := s.get(1); err != nil {
			return nil, err
		}
	}
	return rep[len(h):], nil
}

// writeAt: scrive i dati (1-256 byte); need: la conferma è obbligatoria
func (s *tmd710Sess) writeAt(addr int, data []byte, need bool) error {
	if err := s.send(append(s.cmd('W', addr, len(data)), data...)); err != nil {
		return err
	}
	b := readUpTo(s.ctx, s.p, 1, tmd710Wait)
	if s.ctx.Err() != nil {
		return errCancelled
	}
	if need && (len(b) != 1 || b[0] != 0x06) {
		return rErr("la radio non ha confermato la scrittura a 0x%04X", addr)
	}
	return nil
}

// blocchi da 256 byte letti e scritti: indirizzo nella radio → posizione nell'immagine
func tmd710Blocks(g bool) (addr []int) {
	if g {
		for k := 0; k < 0x7F; k++ {
			addr = append(addr, k<<8)
		}
		for k := 0; k < 0xFE; k++ {
			addr = append(addr, 0x10000|k<<8)
		}
		return addr
	}
	for k := 0; k < 0x9C; k++ {
		if k != 0x7F { // il blocco 0x7F non si legge e non si scrive
			addr = append(addr, k<<8)
		}
	}
	return addr
}

func (f tmd710Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	o := tmd710o(m)
	prog(0, o.size, "Collegamento con la radio…")
	s, err := tmd710Open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.close()
	var img []byte
	for _, a := range tmd710Blocks(o.g) {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		prog(len(img), o.size, "Lettura…")
		b, err := s.readAt(a, 256)
		if err != nil {
			return nil, "", err
		}
		img = append(img, b...)
	}
	if o.g {
		// i byte 1-3 della radio (parte della sigla iniziale) non entrano nell'immagine
		img[1], img[2], img[3] = 0xFF, 0xFF, 0xFF
	} else {
		img[0] = img[1] // come il driver: il primo byte della radio non entra nell'immagine
		for _, t := range [][2]int{{0xFEF0, 0x10}, {0xFF00, 0x90}} {
			b, err := s.readAt(t[0], t[1])
			if err != nil {
				return nil, "", err
			}
			img = append(img, b...)
		}
	}
	prog(o.size, o.size, "Lettura completata")
	return img, "", nil
}

func (f tmd710Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	o := tmd710o(m)
	if len(img) != o.size {
		return "", fmt.Errorf("immagine della memoria incompleta")
	}
	prog(0, o.size, "Collegamento con la radio…")
	s, err := tmd710Open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.close()
	// la sigla in testa ai blocchi si legge, e alla fine si rimette quella della radio
	var mht0, mht1 []byte
	if o.g {
		if mht0, err = s.readAt(0, 4); err != nil {
			return "", err
		}
		if mht1, err = s.readAt(0x10000, 5); err != nil {
			return "", err
		}
	} else {
		if mht0, err = s.readAt(0, 4); err != nil {
			return "", err
		}
		if err = s.writeAt(0, []byte{0xFF}, false); err != nil {
			return "", err
		}
		if mht1, err = s.readAt(0x8000, 3); err != nil {
			return "", err
		}
		if err = s.writeAt(0x8000, []byte{0xFF}, false); err != nil {
			return "", err
		}
	}
	for k, a := range tmd710Blocks(o.g) {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(k*256, o.size, "Scrittura…")
		data := img[k*256 : k*256+256]
		need := true
		switch {
		case o.g && a == 0:
			data = append([]byte{0xFF, 0x4B, 0x01, 0x32}, data[4:]...)
			need = false
		case o.g && a == 0x10000:
			data = append(append([]byte{}, mht1...), data[5:]...)
			need = false
		case !o.g && a == 0:
			a, data = 4, data[4:]
		}
		if err := s.writeAt(a, data, need); err != nil {
			return "", err
		}
	}
	if o.g {
		if err := s.writeAt(1, []byte{mht0[1], mht0[2], 0x32}, false); err != nil {
			return "", err
		}
		if err := s.writeAt(0x10000, mht1, false); err != nil {
			return "", err
		}
		// chiusura: «Z» con il primo byte della sigla
		if err := s.send([]byte{'Z', 0, 0, 0, 1, mht0[0]}); err != nil {
			return "", err
		}
		readUpTo(ctx, s.p, 16, time.Second)
	} else {
		for _, t := range []struct {
			addr int
			data []byte
		}{{0xFEF0, img[0x9B00:0x9B10]}, {0xFF00, img[0x9B10:0x9BA0]}, {0x8000, mht1}, {0, mht0}} {
			if err := s.writeAt(t.addr, t.data, true); err != nil {
				return "", err
			}
		}
	}
	prog(o.size, o.size, "Scrittura completata")
	return "", nil
}
