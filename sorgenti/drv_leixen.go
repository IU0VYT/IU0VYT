// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: leixen.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// Veicolari Leixen VV-898, VV-898S, VV-898E e Jetstream JT270M, JT270MH (4.52,
// punto 5): protocollo e mappa del driver di CHIRP leixen.py.
//
// Collegamento a 9600 baud. Saluto: 02 06 «LEIXEN» 17 → 06 06 «leixen» 13;
// 06 00 06 → 06 00 06.
// Pacchetto: comando, lunghezza del resto (indirizzo compreso), indirizzo (2
// byte), dati, XOR di tutto quello che precede.
// Lettura: 'R' 03 indirizzo 10 XOR → comando, lunghezza, indirizzo, 16 byte, XOR.
// Scrittura: 'W' 12 indirizzo + 16 byte + XOR, poi 06 00 06 → 06 00 06.
// Fine: 64 01 6F 0A → 8 byte (non controllati).
// Memoria di 8192 byte; a 0x0168 la marca e a 0x0170 la sigla del modello (6
// byte). Si scrivono solo le aree elencate nel modello; se la marca e la sigla
// del file non sono quelle del modello, solo i canali e i nomi.
// Le radio «a due banchi» (JT270MH e VV-898S / VV-898E con firmware dalla 1.06)
// hanno 99 canali per banco, alternati nella memoria: prima quello del banco B,
// poi quello del banco A.

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

const leixenChanFormat = `
struct channel {
  bbcd rx_freq[4];
  bbcd tx_freq[4];
  u8 rx_tone;
  u8 rx_tmode_extra:6,
     rx_tmode:2;
  u8 tx_tone;
  u8 tx_tmode_extra:6,
     tx_tmode:2;
  u8 unknown5;
  u8 pttidoff:1,
     dtmfoff:1,
     %s,
     tailcut:1,
     aliasop:1,
     talkaroundoff:1,
     voxoff:1,
     skip:1;
  u8 %s,
     reverseoff:1,
     blckoff:1,
     unknown7:1,
     apro:3;
  u8 unknown8;
};

struct name {
    char name[7];
    u8 pad;
};

#seekto 0x%x;
struct channel default[%d];
struct channel memory[199];

#seekto 0x%x;
struct name defaultname[%d];
struct name name[199];
`

// le impostazioni (uguali per tutti i modelli): servono al confronto delle
// posizioni con CHIRP
const leixenSetFormat = `
#seekto 0x0184;
struct {
  u8 unknown1:4,
     sql:4;
  u8 unknown2;
  u8 obeep:1,
     dw_off:1,
     kbeep:1,
     rbeep:1,
     unknown3:2,
     ctdcsb:1,
     unknown4:1;
  u8 alarm:1,
     unknown5:1,
     aliasen_off:1,
     save:1,
     unknown6:2,
     mrcha:1,
     vfomr:1;
  u8 keylock_off:1,
     txstop_off:1,
     scanm:1,
     vir:1,
     keylockm:2,
     lamp:2;
  u8 opendis:2,
     fmen_off:1,
     unknown7:1,
     fmscan_off:1,
     fmdw:1,
     unknown8:2;
  u8 step:4,
     vol:4;
  u8 apo:4,
     tot:4;
  u8 unknown9;
  u8 voxdt:4,
     voxgain:4;
  u8 unknown10;
  u8 unknown11;
  u8 unknown12:3,
     lptime:5;
  u8 keyp2long:4,
     keyp2short:4;
  u8 keyp1long:4,
     keyp1short:4;
  u8 keyp3long:4,
     keyp3short:4;
  u8 unknown13;
  u8 menuen:1,
     absel:1,
     unknown14:2,
     keymshort:4;
  u8 unknown15:4,
     dtmfst:1,
     ackdecode:1,
     monitor:2;
  u8 unknown16:3,
     reset:1,
     unknown17:1,
     keypadmic_off:1,
     unknown18:2;
  u8 unknown19;
  u8 unknown20:3,
     dtmftime:5;
  u8 unknown21:3,
     dtmfspace:5;
  u8 unknown22:2,
     dtmfdelay:6;
  u8 unknown23:1,
     dtmfpretime:7;
  u8 unknown24:2,
     dtmfdelay2:6;
  u8 unknown25:3,
     smfont_off:1,
     unknown26:4;
} settings;

#seekto 0x01cd;
struct {
  u8 rssi136;
  u8 unknown0x01ce;
  u8 rssi400;
} service;

#seekto 0x0900;
struct {
  char user1[7];
  char unknown0x0907;
  char unknown0x0908[8];
  char unknown0x0910[8];
  char system[7];
  char unknown0x091F;
  char user2[7];
  char unknown0x0927;
} messages;
`

const (
	leixenSize  = 0x2000
	leixenBlock = 16
	leixenBrand = 0x0168
	leixenModel = 0x0170
)

var leixenWait = time.Second

var (
	leixenHello    = []byte("\x02\x06LEIXEN\x17")
	leixenHelloAck = []byte("\x06\x06leixen\x13")
	leixenAck      = []byte{0x06, 0x00, 0x06}
	leixenEnd      = []byte{0x64, 0x01, 0x6F, 0x0A}
)

type leixenOpt struct {
	brand  string // marca scritta a 0x0168
	model  byte   // ultimo byte della sigla «LX-» 89 85 xx
	modeHi bool   // banda larga / stretta nel byte delle opzioni (potenza a due bit)
	dual   bool   // due banchi da 99 canali
	ranges [][2]int
}

type leixenFam struct{}

func leixeno(m *genModel) *leixenOpt { return m.Opt.(*leixenOpt) }

func (o *leixenOpt) ident() []byte { return []byte{'L', 'X', '-', 0x89, 0x85, o.model} }

// leixenTones, leixenDCS: tabelle della radio (il valore scritto è la posizione più uno)
var leixenTones = func() []int {
	out := append([]int{560, 570, 580, 590, 600, 610, 620, 630}, chirpTones...)
	sort.Ints(out)
	return out
}()

var leixenDCS = func() []int {
	out := append([]int{17, 50, 645}, dtcsCodes...)
	sort.Ints(out)
	return out
}()

func init() {
	one := [][2]int{{0x0000, 0x013f}, {0x0148, 0x0167}, {0x0184, 0x018f}, {0x0190, 0x01cf}, {0x0900, 0x090f}, {0x0920, 0x0927}, {0x0d00, 0x2000}}
	two := [][2]int{{0x0C00, 0x2000}}
	low := []genPower{{"Bassa 4 W", 4, 2}, {"Alta 10 W", 10, 0}}
	p3 := []genPower{{"Bassa 5 W", 5, 2}, {"Media 10 W", 10, 1}, {"Alta 25 W", 25, 0}}
	how := "Veicolare: collega il cavo di programmazione alla presa del microfono e accendi la radio. "
	keep := "Le altre opzioni dei canali (VOX, PTT ID, DTMF, compander o scrambler, blocco su canale occupato) si conservano. " +
		"Driver di CHIRP (sperimentale), provato con una radio simulata: prima la sola lettura."
	mk := func(id, vendor, model, variant, rclass string, pw []genPower, o *leixenOpt) *genModel {
		m := &genModel{ID: id, Vendor: vendor, Model: model, Variant: variant, RClass: rclass, Name: vendor + " " + model,
			Slots: 199, First: 1, NameMax: 7, Powers: pw,
			Bands:  []band{{136000000, 174000000}, {400000000, 480000000}},
			Narrow: true, HasScan: true, DCS: leixenDCS, Baud: 9600, Fam: leixenFam{}, Opt: o,
			Notes: how + "199 canali. " + keep}
		if o.dual {
			m.Slots, m.Zones = 198, 2
			m.Notes = how + "Due banchi da 99 canali: nell'elenco prima il banco A (1-99), poi il banco B (100-198). " + keep
		}
		if variant != "" {
			m.Name += " (due banchi)"
		}
		return m
	}
	genRegister(
		mk("lx-vv898", "Leixen", "VV-898", "", "LeixenVV898Radio", low, &leixenOpt{brand: "Leixen", model: 0x63, ranges: one}),
		mk("jet-jt270m", "Jetstream", "JT270M", "", "JetstreamJT270MRadio", low, &leixenOpt{brand: "JET", model: 0x53, ranges: one}),
		mk("lx-vv898s", "Leixen", "VV-898S", "", "LeixenVV898SRadio", p3, &leixenOpt{brand: "Leixen", model: 0x75, modeHi: true, ranges: one}),
		mk("lx-vv898e", "Leixen", "VV-898E", "", "VV898E", p3, &leixenOpt{brand: "Leixen", model: 0x75, modeHi: true, ranges: one}),
		mk("jet-jt270mh", "Jetstream", "JT270MH", "", "JetstreamJT270MHRadio", p3, &leixenOpt{brand: "Leixen", model: 0x85, modeHi: true, dual: true, ranges: two}),
		mk("lx-vv898s-2b", "Leixen", "VV-898S", "Dual Bank", "VV898SDualBank", p3, &leixenOpt{brand: "Leixen", model: 0x85, modeHi: true, dual: true, ranges: two}),
		mk("lx-vv898e-2b", "Leixen", "VV-898E", "Dual Bank", "VV898EDualBank", p3, &leixenOpt{brand: "Leixen", model: 0x85, modeHi: true, dual: true, ranges: two}),
	)
}

func (leixenFam) mem(m *genModel) *bwEl {
	o := leixeno(m)
	a, b, start, names, def := "unknown6:1", "mode:1, power:1", 0x0D00, 0x19B0, 3
	if o.modeHi {
		a, b = "mode:1", "power:2"
	}
	if o.dual {
		start, names, def = 0x0C00, 0x1900, 6
	}
	return bwMust(leixenSetFormat + fmt.Sprintf(leixenChanFormat, a, b, start, def, names, def))
}

func (f leixenFam) layout(m *genModel) *bwEl { return f.mem(m) }

// slot: posizione nella memoria del canale i dell'elenco (nei modelli a due
// banchi i canali del banco A sono i dispari, quelli del banco B i pari)
func (f leixenFam) slot(m *genModel, i int) int {
	if !leixeno(m).dual {
		return i
	}
	if i < 99 {
		return 2*i + 1
	}
	return 2 * (i - 99)
}

func (f leixenFam) recs(m *genModel, i int) (*bwEl, *bwEl) {
	l, k := f.mem(m), f.slot(m, i)
	return l.F("memory").I(k), l.F("name").I(k).F("name")
}

func (f leixenFam) Rec(m *genModel, img []byte, i int) []byte {
	r, n := f.recs(m, i)
	return append(append([]byte{}, r.Raw(img)...), n.Raw(img)...)
}

func (f leixenFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 23 {
		return
	}
	r, n := f.recs(m, i)
	r.SetRaw(img, raw[:16])
	n.SetRaw(img, raw[16:])
}

func (f leixenFam) Match(m *genModel, img []byte) bool {
	return len(img) == leixenSize && bytes.Equal(img[leixenModel:leixenModel+6], leixeno(m).ident())
}

func (f leixenFam) Get(m *genModel, img []byte, i int) *Chan {
	r, n := f.recs(m, i)
	raw := r.Raw(img)
	if bytes.Equal(raw[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		return nil
	}
	c := &Chan{Rx: r.F("rx_freq").Int(img) * 10}
	if bytes.Equal(raw[4:8], []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		c.TxOff, c.Tx = true, c.Rx
	} else {
		c.Tx = r.F("tx_freq").Int(img) * 10
	}
	c.Name = pyName(n.Raw(img), false)
	tone := func(mode, val string) string {
		v := int(r.F(val).Int(img)) - 1
		switch md := r.F(mode).Int(img); md {
		case 1:
			if v >= 0 && v < len(leixenTones) {
				return fmtTone(leixenTones[v])
			}
		case 2, 3:
			if v >= 0 && v < len(leixenDCS) {
				p := "N"
				if md == 3 {
					p = "I"
				}
				return fmt.Sprintf("D%03d%s", leixenDCS[v], p)
			}
		}
		return ""
	}
	c.TxTone, c.RxTone = tone("tx_tmode", "tx_tone"), tone("rx_tmode", "rx_tone")
	c.Narrow = !r.F("mode").Bool(img)
	p := int(r.F("power").Int(img))
	if p >= len(m.Powers) {
		p = len(m.Powers) - 1
	}
	c.Power = m.Powers[p].Sem
	c.Scan = !r.F("skip").Bool(img)
	return c
}

func leixenTone(t genTone) (mode, val int64, err error) {
	switch t.Mode {
	case "Tone":
		for k, x := range leixenTones {
			if x == t.Hz10 {
				return 1, int64(k + 1), nil
			}
		}
		return 0, 0, fmt.Errorf("tono non disponibile su questa radio")
	case "DTCS":
		for k, x := range leixenDCS {
			if x == t.Code {
				if t.Inv {
					return 3, int64(k + 1), nil
				}
				return 2, int64(k + 1), nil
			}
		}
		return 0, 0, fmt.Errorf("tono non disponibile su questa radio")
	}
	return 0, 0, nil
}

// Set scrive il canale come set_memory di CHIRP: le opzioni di un canale già
// in uso restano; un canale nuovo parte dai valori che CHIRP mette nelle
// posizioni vuote. Senza tono il byte del tono resta com'era.
func (f leixenFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n := f.recs(m, i)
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
	tm, tv, err := leixenTone(tt)
	if err != nil {
		return err
	}
	rm, rv, err := leixenTone(rt)
	if err != nil {
		return err
	}
	fresh := bytes.Equal(r.Raw(img), bytes.Repeat([]byte{0xFF}, 16))
	if fresh {
		r.SetRaw(img, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0xFF, 0x00, 0xFF, 0xFE, 0xF0, 0xFC})
	}
	r.F("rx_freq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("tx_freq").Fill(img, 0xFF)
	} else {
		r.F("tx_freq").SetInt(img, c.Tx/10)
	}
	r.F("tx_tmode").SetInt(img, tm)
	r.F("rx_tmode").SetInt(img, rm)
	if tm != 0 {
		r.F("tx_tone").SetInt(img, tv)
	}
	if rm != 0 {
		r.F("rx_tone").SetInt(img, rv)
	}
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("mode").SetBool(img, !c.Narrow)
	r.F("skip").SetBool(img, !c.Scan)
	name := []byte(c.Name)
	if len(name) > 7 {
		name = name[:7]
	}
	n.SetRaw(img, append(name, bytes.Repeat([]byte{' '}, 7-len(name))...))
	if fresh {
		// canale nuovo: la radio mostra il nome se c'è, altrimenti la frequenza
		r.F("aliasop").SetBool(img, strings.TrimSpace(c.Name) == "")
	}
	return nil
}

// ---------------------------------------------------------------- via cavo

func leixenFrame(cmd byte, addr int, data []byte) []byte {
	f := append([]byte{cmd, byte(2 + len(data)), byte(addr >> 8), byte(addr)}, data...)
	var x byte
	for _, b := range f {
		x ^= b
	}
	return append(f, x)
}

func (s *rawSess) leixenGet(n int) ([]byte, error) {
	b := readUpTo(s.ctx, s.p, n, leixenWait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(b) == 0 {
		return nil, rErr("la radio non risponde")
	}
	if len(b) != n {
		return nil, rErr("risposta inattesa della radio")
	}
	return b, nil
}

func (s *rawSess) leixenAck() error {
	if err := s.send(leixenAck); err != nil {
		return err
	}
	b, err := s.leixenGet(3)
	if err != nil {
		return err
	}
	if !bytes.Equal(b, leixenAck) {
		return rErr("la radio non ha confermato")
	}
	return nil
}

func (s *rawSess) leixenEnter() error {
	_ = s.p.Purge()
	if err := s.send(leixenHello); err != nil {
		return err
	}
	b, err := s.leixenGet(len(leixenHelloAck))
	if err != nil {
		return err
	}
	if !bytes.Equal(b, leixenHelloAck) {
		return rErr("ingresso in programmazione rifiutato (% X)", b)
	}
	return s.leixenAck()
}

func (s *rawSess) leixenRead(a int) ([]byte, error) {
	if err := s.send(leixenFrame('R', a, []byte{leixenBlock})); err != nil {
		return nil, err
	}
	b, err := s.leixenGet(4 + leixenBlock + 1)
	if err != nil {
		return nil, err
	}
	if int(b[1]) != leixenBlock+2 || int(b[2])<<8|int(b[3]) != a {
		return nil, rErr("lettura del blocco 0x%04X incompleta", a)
	}
	var x byte
	for _, v := range b[:4+leixenBlock] {
		x ^= v
	}
	if x != b[4+leixenBlock] {
		return nil, rErr("somma di controllo errata nel blocco 0x%04X", a)
	}
	return b[4 : 4+leixenBlock], nil
}

// leixenFinish: chiusura; la risposta (8 byte) non si controlla, come in CHIRP
func (s *rawSess) leixenFinish() {
	if s.send(leixenEnd) == nil {
		_ = readUpTo(s.ctx, s.p, 8, leixenWait)
	}
}

func (f leixenFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, leixenSize, "Collegamento con la radio…")
	if err := s.leixenEnter(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.leixenFinish()
	// la sigla del modello, prima di leggere tutto
	id, err := s.leixenRead(leixenBrand)
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	if got := id[8:14]; !bytes.Equal(got, leixeno(m).ident()) {
		for _, x := range genModels {
			if _, same := x.Fam.(leixenFam); same && bytes.Equal(got, leixeno(x).ident()) {
				return nil, "", genFail("Identificazione", rErr("la radio è un altro modello: apri la scheda «%s»", x.Name))
			}
		}
		return nil, "", genFail("Identificazione", rErr("modello errato: la radio si identifica come %s (attesa %s)", fmt.Sprintf("% X", got), m.Name))
	}
	data := make([]byte, 0, leixenSize)
	for a := 0; a < leixenSize; a += leixenBlock {
		prog(a, leixenSize, "Lettura…")
		b, err := s.leixenRead(a)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(leixenSize, leixenSize, "Lettura completata")
	return data, "", nil
}

func (f leixenFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	o := leixeno(m)
	// un file con un'altra marca o un'altra sigla: solo i canali e i nomi
	ranges := [][2]int{{0x0d00, 0x2000}}
	if o.dual {
		ranges = o.ranges
	}
	if id := img[leixenBrand : leixenBrand+16]; bytes.HasPrefix(id, []byte(o.brand)) && bytes.Contains(id, o.ident()) {
		ranges = o.ranges
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, leixenSize, "Collegamento con la radio…")
	if err := s.leixenEnter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.leixenFinish()
	for _, r := range ranges {
		for a := r[0]; a < r[1]; a += leixenBlock {
			prog(a, leixenSize, "Scrittura…")
			if err := s.send(leixenFrame('W', a, img[a:a+leixenBlock])); err != nil {
				return "", err
			}
			if err := s.leixenAck(); err != nil {
				if err == errCancelled {
					return "", err
				}
				return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
			}
		}
	}
	prog(leixenSize, leixenSize, "Scrittura completata")
	return "", nil
}

// noIdent: veicolare, la scheda si sceglie a mano («Identifica» resta rapida)
func (leixenFam) noIdent() {}
