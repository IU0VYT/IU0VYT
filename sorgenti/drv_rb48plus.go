// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:

package main

// 4.68: Retevis RB48 Plus, dal driver di CHIRP retevis_rb48plus.py (12/2026).
// Radio GMRS con 30 canali a frequenza fissa (i 22 canali GMRS e gli otto
// canali dei ripetitori, con la trasmissione 5 MHz più in alto): del canale si
// cambiano toni, banda, potenza e presenza nella scansione; i canali 8-14 sono
// sempre a banda stretta e bassa potenza. Una posizione non si può né cancellare
// né riempire.
//
// Cavo: quello della famiglia RB28 con il saluto «PHOGRQX»; la radio si
// identifica con «P32073» 00 FF. La memoria è di 0x360 byte, letta a blocchi di
// 32 byte (il primo senza conferma). Quando comincia una scrittura la radio
// cancella la sua configurazione: si scrive sempre tutta la memoria, a blocchi
// di 16 byte, dopo aver letto il primo blocco come fa il programma del costruttore.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type rb48pFam struct{ rb28Fam }

const rb48pFormat = `
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  ul16 rxtone;
  ul16 txtone;
  u8 audio:2,
     highpower:1,
     wide:1,
     bcl:1,
     unknown_c:3;
  u8 unknown_d[3];
} memory[30];
#seekto 0x002D;
struct {
  u8 unknown_2d:2,
     micgain:1,
     batmode:1,
     save:1,
     beep:1,
     voice:2;
  u8 squelch;
  u8 tot;
} basic;
#seekto 0x003E;
u8 voxl;
u8 voxd;
#seekto 0x005D;
u8 keylock;
#seekto 0x006D;
u8 warnmode;
u8 chnumber;
#seekto 0x007E;
u8 novibrate;
#seekto 0x009D;
u8 wxalert;
#seekto 0x00AD;
u8 unknown_ad:2,
   ste:1,
   txpermit:1,
   chcopy:1,
   chhide:1,
   tailswitch:1,
   talkaround:1;
u8 priority;
u8 groupch;
#seekto 0x00BD;
u8 scan;
u8 roger;
u8 autokeylock;
#seekto 0x00CD;
u8 pfkey_up;
u8 pfkey_down;
#seekto 0x00DD;
u8 wxchnumber;
u8 calltone;
#seekto 0x01F0;
lbit scanlist[32];
#seekto 0x0320;
u8 pttid[30];
`

const rb48pSize = 0x0360

var (
	rb48pMem = bwMust(rb48pFormat)
	// i 38 subtoni della radio (decimi di Hz)
	rb48pTones = []int{670, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273,
		1318, 1365, 1413, 1462, 1514, 1567, 1622, 1679, 1738, 1799, 1862, 1928, 2035, 2107, 2181, 2257, 2336, 2418, 2503}
)

func init() {
	genRegister(&genModel{ID: "rt-rb48plus", Vendor: "Retevis", Model: "RB48 Plus", RClass: "RB48PlusRadio", Name: "Retevis RB48 Plus",
		Slots: 30, First: 1, NameMax: 0, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes,
		Powers: []genPower{{"Alta 5 W", 5, 0}, {"Bassa 0,5 W", 0.5, 2}},
		Bands:  []band{{462000000, 468000000}}, Baud: 9600, Fam: rb48pFam{},
		Opt:   &rb28Opt{magic: "PHOGRQX", size: rb48pSize, fp: "P32073\x00\xFF"},
		Notes: "Radio GMRS: 30 canali senza nome a frequenza fissa. " + chirpExpNote})
}

func (rb48pFam) mem(m *genModel) *bwEl              { return rb48pMem }
func (rb48pFam) layout(m *genModel) *bwEl           { return rb48pMem }
func (rb48pFam) rec(m *genModel, i int) *bwEl       { return rb48pMem.F("memory").I(i) }
func (rb48pFam) scan(i int) *bwEl                   { return rb48pMem.F("scanlist").I(i) }
func (rb48pFam) Match(m *genModel, img []byte) bool { return false }
func (rb48pFam) noIdent()                           {}
func (rb48pFam) fitBySet()                          {}

func (f rb48pFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(m, i).Raw(img)...)
}

// PutRec: le posizioni sono fisse, un canale non si sposta
func (f rb48pFam) PutRec(m *genModel, img []byte, i int, raw []byte) {}

func (rb48pFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(rb48pTones, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}

func (f rb48pFam) chirpInvalid(m *genModel, c *Chan) bool {
	t, e1 := genToneParse(c.TxTone)
	r, e2 := genToneParse(c.RxTone)
	return e1 != nil || e2 != nil || !f.toneOK(t, r)
}

func (f rb48pFam) used(m *genModel, img []byte, i int) bool {
	b := f.rec(m, i).F("rxfreq").Raw(img)
	return !bytes.Equal(b, []byte{0xFF, 0xFF, 0xFF, 0xFF}) && !bytes.Equal(b, []byte{0, 0, 0, 0})
}

func (f rb48pFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(m, img, i) {
		return nil
	}
	r := f.rec(m, i)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Tx: r.F("txfreq").Int(img) * 10,
		Narrow: !r.F("wide").Bool(img), Scan: f.scan(i).Bool(img), Power: m.Powers[1].Sem}
	if r.F("highpower").Bool(img) {
		c.Power = m.Powers[0].Sem
	}
	c.TxTone = kenwoodToneDec(r.F("txtone").Int(img), 0x2800, 0x8000)
	c.RxTone = kenwoodToneDec(r.F("rxtone").Int(img), 0x2800, 0x8000)
	return c
}

// lockedSlotImg / Locked: tutte le posizioni sono fisse
func (f rb48pFam) lockedSlotImg(m *genModel, img []byte, i int) bool { return true }

func (f rb48pFam) Locked(m *genModel, i int, old, want *Chan) error {
	n := i + 1
	if want != nil {
		t, e1 := genToneParse(want.TxTone)
		r, e2 := genToneParse(want.RxTone)
		if e1 != nil || e2 != nil || !f.toneOK(t, r) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	}
	switch {
	case want == nil && old == nil:
		return nil
	case want == nil:
		return fmt.Errorf("il canale %d è un canale GMRS fisso: non si può cancellare", n)
	case old == nil:
		return fmt.Errorf("il canale %d è una posizione GMRS fissa: non si può riempire", n)
	case want.Rx != old.Rx:
		return fmt.Errorf("il canale %d è il canale GMRS %s MHz: frequenza non modificabile", n, fmtMHz(old.Rx))
	case want.TxOff || want.Tx != old.Tx:
		return fmt.Errorf("il canale %d della %s è un canale %s fisso: frequenza di trasmissione non modificabile", n, m.Model, "GMRS")
	case n >= 8 && n <= 14 && (want.Narrow != old.Narrow || want.Power != old.Power):
		return fmt.Errorf("il canale GMRS %d ha banda e potenza fisse", n)
	}
	return nil
}

func (f rb48pFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	old := f.Get(m, img, i)
	if err := f.Locked(m, i, old, c); err != nil {
		return err
	}
	if c == nil {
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
	r := f.rec(m, i)
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("highpower").SetBool(img, m.powerIndex(c.Power) == 0)
	r.F("txtone").SetInt(img, kenwoodToneEnc(t, 0x2800, 0x8000, 0xFFFF))
	r.F("rxtone").SetInt(img, kenwoodToneEnc(rt, 0x2800, 0x8000, 0xFFFF))
	f.scan(i).SetBool(img, c.Scan)
	return nil
}

func (f rb48pFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	o := rb28o(m)
	if len(img) < rb48pSize {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, rb48pSize, "Collegamento con la radio…")
	if err := s.rb28Enter(o); err != nil {
		return "", genFail("Identificazione", err)
	}
	// come il programma del costruttore: prima il primo blocco, letto senza conferma
	if err := s.send([]byte{'R', 0, 0, 0x20}); err != nil {
		return "", err
	}
	if b := readUpTo(ctx, s.p, 4+0x20, time.Second); len(b) != 4+0x20 || !bytes.Equal(b[:4], []byte{'W', 0, 0, 0x20}) {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		s.send([]byte{'E'})
		return "", rErr("lettura del blocco 0x%04X non riuscita", 0)
	}
	for a := 0; a < rb48pSize; a += 0x10 {
		prog(a, rb48pSize, "Scrittura…")
		if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), 0x10}, img[a:a+0x10]...)); err != nil {
			return "", err
		}
		if b := readUpTo(ctx, s.p, 1, time.Second); len(b) != 1 || b[0] != 0x06 {
			if ctx.Err() != nil {
				return "", errCancelled
			}
			s.send([]byte{'E'})
			return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
	}
	s.send([]byte{'E'})
	prog(rb48pSize, rb48pSize, "Scrittura completata")
	return "", nil
}
