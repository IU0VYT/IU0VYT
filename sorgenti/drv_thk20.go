// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// thk20.py (4.58).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.58: palmare VHF Kenwood TH-K20 (TH-K20A / TH-K20E), con il driver di
// CHIRP. 200 canali (0-199) da 16 byte a 0x0180, nomi di 6 caratteri a
// 0x0F40, un byte di stato per canale a 0x1480 (0x80 = escluso dalla
// scansione, 0xFF = vuoto). Il canale «Call» (0x0F10) non si tocca.
// Collegamento: a 9600 baud «$AMAPRG» → '&'; poi a 19200 baud la radio manda
// 16, il programma 12 e la radio 44 byte di identificazione (con «TH-K20»);
// il programma risponde con un byte ricavato dall'identificazione e 16, la
// radio conferma con 16. Da lì in poi tutti i byte, nei due versi, sono in
// XOR con 0x41: lettura 'c' indirizzo(2) lunghezza → 'h' + dati, 16 → 16;
// scrittura 'h' indirizzo(2) lunghezza + dati → 16; fine 'U'.
// Si leggono 0x0000-0x15C0, 0x1DC0-0x1E10 e 0x1E50-0x1E60 (il resto
// dell'immagine resta a 0xFF) e si scrive solo 0x0000-0x15C0.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

const thk20Format = `
struct chan {
  ul32 freq;
  u8 rxstep;
  u8 unknown1:6,
     narrow:1,
     beatshift:1;
  u8 tmode:4,
     reverse:1,
     split:1,
     shift:2;
  u8 rtone;
  u8 ctone;
  u8 dtcs;
  u8 cross;
  ul32 offset;
  u8 txstep;
};
#seekto 0x0180;
struct chan memory[200];
#seekto 0x0F10;
struct chan call;
#seekto 0x0F40;
struct {
  char name[6];
} names[200];
#seekto 0x1480;
struct {
  u8 lockout:1,
     unknown2:7;
} flags[200];
#seekto 0x1E50;
char model[16];
`

const (
	thk20Size  = 0x1E60
	thk20Slots = 200
	thk20Key   = 0x41
	thk20Syn   = 0x16
	thk20Wait  = 3 * time.Second
)

var (
	thk20Mem = bwMust(thk20Format)
	// i 42 toni dei Kenwood, in ordine
	thk20Tones = []int{670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273, 1318,
		1365, 1413, 1462, 1514, 1567, 1622, 1679, 1738, 1799, 1862, 1928, 2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}
	thk20Read  = [][2]int{{0x0000, 0x15C0}, {0x1DC0, 0x1E10}, {0x1E50, 0x1E60}}
	thk20Empty = []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0xFC, 0x00, 0x08, 0x08, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
)

type thk20Fam struct{}

func init() {
	genRegister(&genModel{ID: "kw-thk20", Vendor: "Kenwood", Model: "TH-K20", RClass: "THK20Radio", Name: "Kenwood TH-K20",
		Slots: thk20Slots, First: 0, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-/",
		Powers: []genPower{{"Unica", 5.5, 0}}, Bands: []band{{136000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: thk20Fam{},
		Notes: "200 canali (0-199) con nomi di 6 caratteri. Il DCS non ha la polarità inversa. Durante la copia il display mostra «MCP». " + chirpExpNote})
}

func (thk20Fam) layout(m *genModel) *bwEl { return thk20Mem }
func (thk20Fam) recs(i int) (r, n, f *bwEl) {
	return thk20Mem.F("memory").I(i), thk20Mem.F("names").I(i).F("name"), thk20Mem.F("flags").I(i)
}

func (f thk20Fam) Rec(m *genModel, img []byte, i int) []byte {
	r, n, fl := f.recs(i)
	return append(append(append([]byte{}, r.Raw(img)...), n.Raw(img)...), fl.Raw(img)...)
}

func (f thk20Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 23 {
		return
	}
	r, n, fl := f.recs(i)
	r.SetRaw(img, raw[:16])
	n.SetRaw(img, raw[16:22])
	fl.SetRaw(img, raw[22:])
}

func (thk20Fam) Match(m *genModel, img []byte) bool {
	return len(img) == thk20Size && bytes.Contains(img[0x1E50:], []byte("TH-K20"))
}

// tmode: modo dei toni della radio e, per i modi incrociati, la voce
// dell'elenco di CHIRP; -1 se la combinazione non esiste (polarità inversa,
// DCS diversi fra trasmissione e ricezione, tono o DCS in sola ricezione)
func (thk20Fam) tmode(t, r genTone) (mode, cross int64) {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(thk20Tones, g.Hz10) < 0 || g.Mode == "DTCS" && (g.Inv || icomIndex(dtcsCodes, g.Code) < 0) {
			return -1, 0
		}
	}
	switch {
	case t.Mode == "" && r.Mode == "":
		return 0, 0
	case t.Mode == "Tone" && r.Mode == "":
		return 8, 0
	case t.Mode == "Tone" && r.Mode == "Tone" && t.Hz10 == r.Hz10:
		return 4, 0
	case t.Mode == "DTCS" && r.Mode == "DTCS" && t.Code == r.Code:
		return 2, 0
	case t.Mode == "DTCS" && r.Mode == "":
		return 1, 0
	case t.Mode == "Tone" && r.Mode == "DTCS":
		return 1, 1
	case t.Mode == "DTCS" && r.Mode == "Tone":
		return 1, 2
	case t.Mode == "Tone" && r.Mode == "Tone":
		return 1, 3
	}
	return -1, 0
}
func (f thk20Fam) toneOK(t, r genTone) bool { k, _ := f.tmode(t, r); return k >= 0 }
func (thk20Fam) fitBySet()                  {}

// identLast: saluto nuovo, in «Identifica» si prova dopo gli altri
func (thk20Fam) identLast() {}

func (f thk20Fam) empty(img []byte, i int) bool {
	r, _, fl := f.recs(i)
	return fl.Raw(img)[0] == 0xFF || bytes.Equal(r.Raw(img)[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF})
}

func (f thk20Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r, n, fl := f.recs(i)
	c := &Chan{Rx: r.F("freq").Int(img), Narrow: r.F("narrow").Bool(img), Scan: !fl.F("lockout").Bool(img)}
	off := r.F("offset").Int(img)
	switch sh := r.F("shift").Int(img); {
	case r.F("split").Bool(img):
		c.Tx = off
	case sh == 1:
		c.Tx = c.Rx + off
	case sh == 2:
		c.Tx = c.Rx - off
	default:
		c.Tx = c.Rx
	}
	c.Name = strings.TrimRight(strings.ReplaceAll(pyName(n.Raw(img), false), "\xFF", " "), " ")
	// come get_memory: una posizione fuori elenco vale il valore di partenza di CHIRP (88,5 Hz, DCS 023)
	tone := func(k string) string {
		if p := int(r.F(k).Int(img)); p < len(thk20Tones) {
			return fmtTone(thk20Tones[p])
		}
		return "88.5"
	}
	dcs := "D023N"
	if p := int(r.F("dtcs").Int(img)); p < len(dtcsCodes) {
		dcs = fmt.Sprintf("D%03dN", dtcsCodes[p])
	}
	switch r.F("tmode").Int(img) {
	case 8:
		c.TxTone = tone("rtone")
	case 4:
		c.TxTone, c.RxTone = tone("ctone"), tone("ctone")
	case 2:
		c.TxTone, c.RxTone = dcs, dcs
	case 1:
		switch r.F("cross").Int(img) {
		case 0:
			c.TxTone = dcs
		case 1:
			c.TxTone, c.RxTone = tone("rtone"), dcs
		case 2:
			c.TxTone, c.RxTone = dcs, tone("ctone")
		case 3:
			c.TxTone, c.RxTone = tone("rtone"), tone("ctone")
		}
	}
	return c
}

// Set come set_memory di CHIRP: il canale vuoto parte dal modello di CHIRP;
// di un canale già scritto restano il passo (anche in trasmissione),
// l'inversione, il «beat shift» e i toni che la modifica non tocca
func (f thk20Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n, fl := f.recs(i)
	if c == nil {
		r.Fill(img, 0xFF)
		n.Fill(img, 0xFF)
		fl.Fill(img, 0xFF)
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
	mode, cross := f.tmode(tt, rt)
	if mode < 0 {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	if c.Rx <= 0 || c.Rx > 0xFFFFFFFE || c.Tx <= 0 || c.Tx > 0xFFFFFFFE {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	if len(name) > 6 {
		name = name[:6]
	}
	if f.empty(img, i) {
		r.SetRaw(img, thk20Empty)
	}
	idx := func(k string, max int) int64 {
		if v := r.F(k).Int(img); int(v) < max {
			return v
		}
		return -1
	}
	rtone, ctone, dtcs, step := idx("rtone", len(thk20Tones)), idx("ctone", len(thk20Tones)), idx("dtcs", len(dtcsCodes)), idx("rxstep", 10)
	if rtone < 0 {
		rtone = 8
	}
	if ctone < 0 {
		ctone = 8
	}
	if dtcs < 0 {
		dtcs = 0
	}
	if step < 0 {
		step = 0
	}
	if tt.Mode == "Tone" {
		rtone = int64(icomIndex(thk20Tones, tt.Hz10))
	}
	if rt.Mode == "Tone" {
		ctone = int64(icomIndex(thk20Tones, rt.Hz10))
	}
	if tt.Mode == "DTCS" {
		dtcs = int64(icomIndex(dtcsCodes, tt.Code))
	}
	if rt.Mode == "DTCS" {
		dtcs = int64(icomIndex(dtcsCodes, rt.Code))
	}
	r.F("freq").SetInt(img, c.Rx)
	d := c.Tx - c.Rx
	switch {
	case d == 0:
		r.F("split").SetInt(img, 0)
		r.F("shift").SetInt(img, 0)
		r.F("offset").SetInt(img, 0)
	case d > 70000000 || d < -70000000:
		r.F("split").SetInt(img, 1)
		r.F("shift").SetInt(img, 0)
		r.F("offset").SetInt(img, c.Tx)
	case d > 0:
		r.F("split").SetInt(img, 0)
		r.F("shift").SetInt(img, 1)
		r.F("offset").SetInt(img, d)
	default:
		r.F("split").SetInt(img, 0)
		r.F("shift").SetInt(img, 2)
		r.F("offset").SetInt(img, -d)
	}
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("rxstep").SetInt(img, step)
	r.F("txstep").SetInt(img, step)
	r.F("rtone").SetInt(img, rtone)
	r.F("ctone").SetInt(img, ctone)
	r.F("dtcs").SetInt(img, dtcs)
	r.F("tmode").SetInt(img, mode)
	r.F("cross").SetInt(img, cross)
	n.SetRaw(img, append([]byte(name), bytes.Repeat([]byte{0xFF}, 6-len(name))...))
	fl.SetRaw(img, []byte{0})
	fl.F("lockout").SetBool(img, !c.Scan)
	return nil
}

// thk20Sess: dopo lo scambio iniziale tutti i byte sono in XOR con la chiave
type thk20Sess struct {
	*rawSess
	key byte
}

func (s *thk20Sess) xor(b []byte) []byte {
	out := make([]byte, len(b))
	for i, v := range b {
		out[i] = v ^ s.key
	}
	return out
}

func (s *thk20Sess) get(n int) ([]byte, error) {
	b := readUpTo(s.ctx, s.p, n, thk20Wait)
	switch {
	case s.ctx.Err() != nil:
		return nil, errCancelled
	case len(b) == 0:
		return nil, rErr("la radio non risponde")
	case len(b) != n:
		return nil, rErr("risposta inattesa della radio")
	}
	return s.xor(b), nil
}

func (s *thk20Sess) syn() error {
	b, err := s.get(1)
	if err != nil {
		return err
	}
	if b[0] != thk20Syn {
		return rErr("la radio non ha confermato")
	}
	return nil
}

func (s *thk20Sess) end() {
	if s.send(s.xor([]byte{'U'})) == nil {
		readUpTo(s.ctx, s.p, 1, thk20Wait/6)
	}
}

// thk20Open: ingresso in programmazione; restituisce l'identificazione
func thk20Open(ctx context.Context, m *genModel, port string) (*thk20Sess, []byte, error) {
	rs, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, nil, err
	}
	s := &thk20Sess{rawSess: rs}
	fail := func(err error) (*thk20Sess, []byte, error) {
		s.p.Close()
		if err == errCancelled {
			return nil, nil, err
		}
		return nil, nil, genFail("Identificazione", err)
	}
	_ = s.p.Purge()
	if err := s.send([]byte("$AMAPRG")); err != nil {
		return fail(err)
	}
	b, err := s.get(1)
	if err != nil {
		return fail(err)
	}
	if b[0] != '&' {
		return fail(rErr("ingresso in programmazione rifiutato (% X)", b))
	}
	if err := s.p.SetBaud(19200); err != nil {
		return fail(err)
	}
	if err := s.syn(); err != nil {
		return fail(err)
	}
	if err := s.send([]byte{0x12}); err != nil {
		return fail(err)
	}
	id, err := s.get(44)
	if err != nil {
		return fail(err)
	}
	if !bytes.Contains(id, []byte("TH-K20")) {
		s.end()
		return fail(rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(id), m.Name))
	}
	var sum byte
	for _, v := range id[28:40] {
		sum += v
	}
	if err := s.send([]byte{sum ^ byte(0x100-thk20Key), thk20Syn}); err != nil {
		return fail(err)
	}
	if err := s.syn(); err != nil {
		return fail(err)
	}
	s.key = thk20Key
	return s, id, nil
}

func (f thk20Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, thk20Size, "Collegamento con la radio…")
	s, _, err := thk20Open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	defer s.end()
	data := bytes.Repeat([]byte{0xFF}, thk20Size)
	for _, rg := range thk20Read {
		for a := rg[0]; a < rg[1]; a += 0x40 {
			n := min(0x40, rg[1]-a)
			prog(a, thk20Size, "Lettura…")
			if err := s.send(s.xor([]byte{'c', byte(a >> 8), byte(a), byte(n)})); err != nil {
				return nil, "", err
			}
			b, err := s.get(1 + n)
			if err != nil {
				return nil, "", genFail("Lettura", err)
			}
			if b[0] != 'h' {
				return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
			}
			if err := s.send(s.xor([]byte{thk20Syn})); err != nil {
				return nil, "", err
			}
			if err := s.syn(); err != nil {
				return nil, "", genFail("Lettura", err)
			}
			copy(data[a:], b[1:])
		}
	}
	prog(thk20Size, thk20Size, "Lettura completata")
	return data, "", nil
}

func (f thk20Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != thk20Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	const end = 0x15C0
	prog(0, end, "Collegamento con la radio…")
	s, id, err := thk20Open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	defer s.end()
	// il modello scritto nell'immagine deve essere quello della radio collegata
	if model := bytes.TrimRight(img[0x1E51:0x1E60], "\xFF"); len(model) > 0 && !bytes.Contains(id, model) {
		return "", genFail("Identificazione", rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(id), ferText(model)))
	}
	for a := 0; a < end; a += 0x10 {
		prog(a, end, "Scrittura…")
		if err := s.send(s.xor(append([]byte{'h', byte(a >> 8), byte(a), 0x10}, img[a:a+0x10]...))); err != nil {
			return "", err
		}
		if err := s.syn(); err != nil {
			if err == errCancelled {
				return "", err
			}
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	prog(end, end, "Scrittura completata")
	return "", nil
}
