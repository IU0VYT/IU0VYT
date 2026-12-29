// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.97: Radtel RT-S10 e Radtel RT-790, dai programmi del costruttore «RT-S10» 1.0 e
// «HG-V10W BT» 1.0 (scheda dei fatti: ANALISI_Radtel_RT-S10_RT-790_2026-12-28.md).
// Collegamento a 115200 baud con due bit di stop, saluto «IiNHSG0N», lettura a blocchi
// da 64 byte con una conferma, scrittura a pezzi da 16 byte. Si leggono e si scrivono
// solo i canali e i loro nomi: VFO, impostazioni e gli altri blocchi non si toccano.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

const rts10Format = `
struct {
  lbcd rx[4];
  lbcd tx[4];
  ul16 rtone;
  ul16 ttone;
  ul16 flags;
  ul16 flags2;
} ch[256];

#seekto 0x1000;
struct {
  char name[16];
} nm[256];
`

const (
	rts10Size  = 0x2000
	rts10Names = 0x1000
	// 4.101: in coda alla memoria letta dalla radio stanno i blocchi delle impostazioni
	// (64 byte l'uno, nell'ordine di rts10Fam.set) e i due byte «S1». Un file senza la
	// coda (versioni fino alla 4.100, scheda nuova) si apre lo stesso: non mostra le
	// impostazioni e non tocca quelle della radio
	rts10Set     = rts10Size
	rts10SetMax  = 0x80
	rts10SetMark = rts10Set + rts10SetMax
	rts10Full    = rts10SetMark + 2
)

// rts10HasSet: la memoria porta in coda le impostazioni lette dalla radio
func rts10HasSet(img []byte) bool {
	return len(img) >= rts10Full && img[rts10SetMark] == 'S' && img[rts10SetMark+1] == '1'
}

// rts10Fam: scan e busy sono i bit «in scansione» e «blocco con canale occupato» della
// parola dei segni; fresh è la parola di un canale nuovo nel programma del costruttore
type rts10Fam struct {
	scan, busy uint
	fresh      int64
	set        string // indirizzi alti dei blocchi delle impostazioni (un byte per blocco)
}

// setAddrs: indirizzi nella radio dei blocchi delle impostazioni
func (f rts10Fam) setAddrs() []int {
	out := make([]int, len(f.set))
	for i := range out {
		out[i] = int(f.set[i]) << 6
	}
	return out
}

const rts10Note = "Accendi la radio con il cavo collegato (115200 baud). Si leggono e si scrivono i canali, i loro nomi e le impostazioni; " +
	"i VFO della radio non si toccano. Il blocco del canale occupato si conserva. " +
	"Non provata su una radio vera: prima la sola lettura."

func init() {
	pw := []genPower{{"Bassa", 1, 2}, {"Media", 5, 1}, {"Alta", 10, 0}}
	bands := []band{{136000000, 174000000}, {400000000, 520000000}}
	genRegister(&genModel{ID: "rtl-rts10", Vendor: "Radtel", Model: "RT-S10", Name: "Radtel RT-S10", NoChirp: true,
		Slots: 256, First: 1, NameMax: 16, Charset: charsetASCII, Powers: pw, Bands: bands, Narrow: true, HasScan: true, NoTxOff: true,
		DCS: dtcsCodes, Baud: 115200, Fam: rts10Fam{scan: 10, busy: 11, fresh: 0x2402, set: "\xa8\xa9"}, Notes: rts10Note})
	genRegister(&genModel{ID: "rtl-rt790", Vendor: "Radtel", Model: "RT-790", Name: "Radtel RT-790", NoChirp: true,
		Slots: 128, First: 1, NameMax: 16, Charset: charsetASCII, Powers: pw, Bands: bands, Narrow: true, HasScan: true, NoTxOff: true,
		DCS: dtcsCodes, Baud: 115200, Fam: rts10Fam{scan: 9, busy: 10, fresh: 0x1201, set: "\x28"}, Notes: rts10Note})
}

func (rts10Fam) mem() *bwEl                           { return bwMust(rts10Format) }
func (f rts10Fam) layout(m *genModel) *bwEl           { return f.mem() }
func (f rts10Fam) blankImg(m *genModel) []byte        { return bytes.Repeat([]byte{0xFF}, rts10Size) }
func (f rts10Fam) Match(m *genModel, img []byte) bool { return false }
func (rts10Fam) crossband() bool                      { return true }

// noIdent: nessuna delle due radio dice il modello nel collegamento (gli 8 byte della
// risposta non sono noti); la scheda si sceglie a mano
func (rts10Fam) noIdent() {}

func (rts10Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(ctcssList, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (rts10Fam) fitBySet() {}

func (f rts10Fam) recs(i int) (*bwEl, *bwEl) {
	return f.mem().F("ch").I(i), f.mem().F("nm").I(i).F("name")
}
func (f rts10Fam) Rec(m *genModel, img []byte, i int) []byte {
	r, n := f.recs(i)
	return append(append([]byte{}, r.Raw(img)...), n.Raw(img)...)
}
func (f rts10Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	r, n := f.recs(i)
	if len(raw) >= 32 {
		r.SetRaw(img, raw[:16])
		n.SetRaw(img, raw[16:32])
	}
}

func (f rts10Fam) Get(m *genModel, img []byte, i int) *Chan {
	r, n := f.recs(i)
	if bytes.HasPrefix(r.Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		return nil
	}
	fl := r.F("flags").Int(img)
	c := &Chan{Rx: r.F("rx").Int(img) * 10, Tx: r.F("tx").Int(img) * 10}
	c.TxTone = kenwoodToneDec(r.F("ttone").Int(img), 0x2800, 0x8000)
	c.RxTone = kenwoodToneDec(r.F("rtone").Int(img), 0x2800, 0x8000)
	p := int(fl & 3)
	if p > 2 {
		p = 2
	}
	c.Power = m.powerSem(p)
	c.Narrow = fl&4 != 0
	c.Scan = fl>>f.scan&1 != 0
	nm, _, _ := bytes.Cut(n.Raw(img), []byte{0xFF})
	nm, _, _ = bytes.Cut(nm, []byte{0})
	c.Name = strings.TrimRight(string(nm), " ")
	return c
}

func (f rts10Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n := f.recs(i)
	if c == nil {
		r.Fill(img, 0xFF)
		n.Fill(img, 0xFF)
		return nil
	}
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if !f.toneOK(tt, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	fl := r.F("flags").Int(img)
	if bytes.HasPrefix(r.Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF}) { // posizione vuota: segni di un canale nuovo
		fl = f.fresh
		r.F("flags2").SetInt(img, 0)
	}
	fl = fl&^3 | int64(m.powerIndex(c.Power))
	fl &^= 4 | 1<<f.scan
	if c.Narrow {
		fl |= 4
	}
	if c.Scan {
		fl |= 1 << f.scan
	}
	r.F("flags").SetInt(img, fl)
	r.F("rx").SetInt(img, c.Rx/10)
	r.F("tx").SetInt(img, c.Tx/10)
	r.F("rtone").SetInt(img, kenwoodToneEnc(rt, 0x2800, 0x8000, 0xFFFF))
	r.F("ttone").SetInt(img, kenwoodToneEnc(tt, 0x2800, 0x8000, 0xFFFF))
	nm := []byte(c.Name)
	for len(nm) < 16 {
		nm = append(nm, 0xFF)
	}
	n.SetRaw(img, nm[:16])
	return nil
}

// areas: le due zone lette e scritte (canali e nomi), secondo il numero dei canali
func (f rts10Fam) areas(m *genModel) [][2]int {
	n := m.Slots * 16
	return [][2]int{{0, n}, {rts10Names, rts10Names + n}}
}

func (f rts10Fam) open(ctx context.Context, m *genModel, port string) (*rawSess, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	if err := setTwoStopBits(s.p); err != nil {
		s.p.Close()
		return nil, err
	}
	time.Sleep(100 * time.Millisecond)
	if err := s.rts10Hello(); err != nil {
		_ = s.send([]byte{0x45})
		s.p.Close()
		return nil, genFail("Identificazione", err)
	}
	return s, nil
}

func (s *rawSess) rts10Hello() error {
	var b []byte
	for try := 0; try < 5 && len(b) == 0; try++ {
		if err := s.send([]byte("IiNHSG0N")); err != nil {
			return err
		}
		b = readUpTo(s.ctx, s.p, 1, time.Second)
		if s.ctx.Err() != nil {
			return errCancelled
		}
	}
	if len(b) == 0 {
		return rErr("la radio non risponde")
	}
	if b[0] != 0x06 {
		return rErr("la radio non è entrata in modalità di programmazione")
	}
	if err := s.send([]byte{0x02}); err != nil {
		return err
	}
	if id := readUpTo(s.ctx, s.p, 8, 2*time.Second); len(id) != 8 {
		if s.ctx.Err() != nil {
			return errCancelled
		}
		return rErr("la radio non risponde")
	}
	return s.ack2()
}

func (f rts10Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, 1, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	img := bytes.Repeat([]byte{0xFF}, rts10Full)
	tot, done := 2*m.Slots*16+64*len(f.set), 0
	for _, ar := range f.areas(m) {
		for a := ar[0]; a < ar[1]; a += 64 {
			prog(done, tot, "Lettura…")
			blk, err := f.readBlock(ctx, s, a)
			if err != nil {
				return nil, "", err
			}
			copy(img[a:], blk)
			done += 64
		}
	}
	for i, a := range f.setAddrs() {
		prog(done, tot, "Lettura…")
		blk, err := f.readBlock(ctx, s, a)
		if err != nil {
			return nil, "", err
		}
		copy(img[rts10Set+64*i:], blk)
		done += 64
	}
	img[rts10SetMark], img[rts10SetMark+1] = 'S', '1'
	_ = s.send([]byte{0x45})
	prog(tot, tot, "Lettura completata")
	return img, "", nil
}

// readBlock: un blocco da 64 byte all'indirizzo a (fino a tre tentativi, conferma compresa)
func (f rts10Fam) readBlock(ctx context.Context, s *rawSess, a int) ([]byte, error) {
	var resp []byte
	for try := 0; try < 3; try++ {
		if err := s.send([]byte{'R', byte(a >> 8), byte(a), 64}); err != nil {
			return nil, err
		}
		resp = readUpTo(ctx, s.p, 68, 2*time.Second)
		if ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(resp) == 68 {
			break
		}
	}
	if len(resp) != 68 || resp[0] != 'W' || int(resp[1])<<8|int(resp[2]) != a || resp[3] != 64 {
		_ = s.send([]byte{0x45})
		return nil, rErr("lettura del blocco 0x%04X non riuscita", a)
	}
	time.Sleep(10 * time.Millisecond)
	if err := s.ack2(); err != nil {
		return nil, err
	}
	return resp[4:], nil
}

// writePiece: 16 byte all'indirizzo a (fino a tre tentativi)
func (f rts10Fam) writePiece(ctx context.Context, s *rawSess, a int, d []byte) error {
	for try := 0; try < 3; try++ {
		if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), 16}, d...)); err != nil {
			return err
		}
		b := readUpTo(ctx, s.p, 1, 2*time.Second)
		if ctx.Err() != nil {
			return errCancelled
		}
		if len(b) == 1 && b[0] == 0x06 {
			return nil
		}
	}
	_ = s.send([]byte{0x45})
	return rErr("la radio non ha accettato il blocco 0x%04X", a)
}

func (f rts10Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < rts10Size {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(img), rts10Size)
	}
	prog(0, 1, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	tot, done := 2*m.Slots*16, 0
	for _, ar := range f.areas(m) {
		for a := ar[0]; a < ar[1]; a += 16 {
			prog(done, tot, "Scrittura…")
			if err := f.writePiece(ctx, s, a, img[a:a+16]); err != nil {
				return "", err
			}
			done += 16
		}
	}
	// impostazioni: solo se la memoria le porta, e solo i pezzi da 16 byte che sono
	// davvero diversi da quelli della radio (riletti adesso)
	if rts10HasSet(img) {
		for i, a := range f.setAddrs() {
			prog(done, tot, "Scrittura…")
			cur, err := f.readBlock(ctx, s, a)
			if err != nil {
				return "", err
			}
			want := img[rts10Set+64*i : rts10Set+64*i+64]
			for o := 0; o < 64; o += 16 {
				if bytes.Equal(cur[o:o+16], want[o:o+16]) {
					continue
				}
				if err := f.writePiece(ctx, s, a+o, want[o:o+16]); err != nil {
					return "", err
				}
			}
		}
	}
	_ = s.send([]byte{0x45})
	prog(tot, tot, "Scrittura completata")
	return "", nil
}
