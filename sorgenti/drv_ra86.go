// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// retevis_ra86.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare GMRS Retevis RA86, con il driver di CHIRP.
// 99 canali senza nome da 16 byte: frequenze di ricezione e di trasmissione
// in Hz (FF FF FF FF in trasmissione = solo ricezione), toni come numero
// d'ordine (1-50 subtoni, da 51 i 105 codici DCS, da 156 gli stessi codici
// invertiti), potenza alta o bassa, banda larga o stretta, scansione.
// Dopo ognuno dei canali 15-22 la memoria ha il canale «ripetitore» con lo
// stesso numero (RPTR15…RPTR22): quelli non si mostrano e non si toccano.
//
// Collegamento a 115200 baud; il cavo rimanda l'eco. Saluto 02 «PROGRAM» → 06;
// 02 → 8 byte che cominciano con «SMP558»; 06 → 06. Lettura «R» + indirizzo +
// 16 → «R» + indirizzo + 16 + dati (tutta la memoria, 0x0E10 byte). Scrittura
// «W» + indirizzo + 16 + dati → un byte e poi 06 (zone 0x0000-0x06AF e
// 0x0E00-0x0E0F). Alla fine «b».

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type ra86Fam struct{}

const ra86Format = `
struct memory {
    u32 rxfreq;
    ul16 rxtone;
    u32 txfreq;
    ul16 txtone;
    u8 unknown0:3,
       scan:1,
       is_wide:1,
       unknown1:1,
       highpower:1,
       unknown2:1;
    u8 unknown3[3];
} ;
struct memory lochannels[14];
struct memory chnl15;
struct memory rptr15;
struct memory chnl16;
struct memory rptr16;
struct memory chnl17;
struct memory rptr17;
struct memory chnl18;
struct memory rptr18;
struct memory chnl19;
struct memory rptr19;
struct memory chnl20;
struct memory rptr20;
struct memory chnl21;
struct memory rptr21;
struct memory chnl22;
struct memory rptr22;
struct memory hichannels[77];
#seekto 0x0E00;
struct {
    u8 unknown00:4,   vox:4;
    u8 unknown01:7,   keytone:1;
    u8 unknown02:7,   roger:1;
    u8 unknown03:5,   calltone:3;
    u8 unknown04:6,   brightness:2;
    u8 unknown05:5,   backlight:3;
    u8 unknown06:4,   squelch:4;
    u8 unknown07;
    u8 unknown08:7,   repeat:1;
    u8 unknown09:5,   sleeptime:3;
    u8 unknown10:6,   speakersw:2;
    u8 unknown11:6,   micgain:2;
    u8 unknown12:4,   tot:4;
    u8 unknown13;
    u8 unknown14;
    u8 unknown15;
} settings;
`

const (
	ra86Size  = 0x0E10
	ra86Block = 16
)

var (
	ra86Mem    = bwMust(ra86Format)
	ra86Ranges = [][2]int{{0x0000, 0x06B0}, {0x0E00, 0x0E10}}
	ra86Wait   = time.Second
)

func init() {
	genRegister(&genModel{ID: "rt-ra86", Vendor: "Retevis", Model: "RA86", RClass: "RA86Radio", Name: "Retevis RA86",
		Slots: 99, First: 1, Powers: []genPower{{"Alta 20 W", 20, 0}, {"Bassa 0,5 W", 0.5, 2}},
		Bands:  []band{{400000000, 470000000}},
		Narrow: true, HasScan: true, DCS: iradioDCS, Baud: 115200, Fam: ra86Fam{},
		Notes: icmobSlots(99, 1, 99, 0) + "Veicolare GMRS: collega il cavo di programmazione e accendi la radio. " +
			"I canali «ripetitore» 15-22 della radio (RPTR15…RPTR22) non si mostrano e non si toccano. " + chirpSimNote})
}

// chirpSimNote: chiusura comune delle note dei driver di CHIRP
const chirpSimNote = "Driver di CHIRP, provato con una radio simulata: prima la sola lettura."

func (ra86Fam) layout(m *genModel) *bwEl { return ra86Mem }

// rec: canale i (da 0); i canali 15-22 sono alternati con i canali «ripetitore»
func (ra86Fam) rec(i int) *bwEl {
	switch {
	case i < 14:
		return ra86Mem.F("lochannels").I(i)
	case i < 22:
		return ra86Mem.F(fmt.Sprintf("chnl%d", i+1))
	}
	return ra86Mem.F("hichannels").I(i - 22)
}

func (f ra86Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f ra86Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
	}
}

func (ra86Fam) Match(m *genModel, img []byte) bool { return len(img) == ra86Size }

// noIdent: veicolare (stesso saluto di altre famiglie: la scheda si sceglie a mano)
func (ra86Fam) noIdent() {}

// tone: numero d'ordine del tono (0 nessuno; -1 se la radio non lo ha)
func (ra86Fam) tone(g genTone) int64 {
	switch g.Mode {
	case "Tone":
		if k := icomIndex(chirpTones, g.Hz10); k >= 0 {
			return k + 1
		}
		return -1
	case "DTCS":
		k := icomIndex(iradioDCS, g.Code)
		if k < 0 {
			return -1
		}
		if g.Inv {
			k += 0x69
		}
		return k + 0x33
	}
	return 0
}

func (f ra86Fam) toneOK(t, r genTone) bool { return f.tone(t) >= 0 && f.tone(r) >= 0 }
func (ra86Fam) fitBySet()                  {}

func ra86ToneDec(v int64) string {
	switch {
	case v == 0 || v == 0xFFFF:
		return ""
	case v <= 0x32:
		return fmtTone(chirpTones[v-1])
	case v <= 0x32+0x69:
		return fmt.Sprintf("D%03dN", iradioDCS[v-0x33])
	case v <= 0x32+2*0x69:
		return fmt.Sprintf("D%03dI", iradioDCS[v-0x33-0x69])
	}
	return ""
}

func (f ra86Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	rx := r.F("rxfreq")
	if rx.Int(img) == 0 || rx.Int(img) == 0xFFFFFFFF {
		return nil
	}
	c := &Chan{Rx: rx.Int(img), Scan: r.F("scan").Bool(img), Narrow: !r.F("is_wide").Bool(img)}
	c.Tx = c.Rx
	if tx := r.F("txfreq").Int(img); tx == 0xFFFFFFFF {
		c.TxOff = true
	} else {
		c.Tx = tx
	}
	c.TxTone = ra86ToneDec(r.F("txtone").Int(img))
	c.RxTone = ra86ToneDec(r.F("rxtone").Int(img))
	c.Power = m.powerSem(1 - int(r.F("highpower").Int(img)))
	return c
}

func (f ra86Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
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
	tt, rr := f.tone(t), f.tone(rt)
	if tt < 0 || rr < 0 {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.Rx <= 0 || c.Rx >= 0xFFFFFFFF || c.Tx <= 0 || c.Tx >= 0xFFFFFFFF {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// come CHIRP: il record riparte da zero
	r.Fill(img, 0)
	r.F("rxfreq").SetInt(img, c.Rx)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx)
	}
	r.F("txtone").SetInt(img, tt)
	r.F("rxtone").SetInt(img, rr)
	r.F("highpower").SetInt(img, int64(1-m.powerIndex(c.Power)))
	r.F("is_wide").SetBool(img, !c.Narrow)
	r.F("scan").SetBool(img, c.Scan)
	r.F("unknown3").SetRaw(img, []byte{0x92, 0x1B, 0xC4})
	return nil
}

// ra86Send: invia e toglie l'eco del cavo
func (s *rawSess) ra86Send(b []byte) error {
	if err := s.send(b); err != nil {
		return err
	}
	readUpTo(s.ctx, s.p, len(b), ra86Wait)
	if s.ctx.Err() != nil {
		return errCancelled
	}
	return nil
}

func (s *rawSess) ra86Enter() error {
	step := func(cmd []byte, n int) ([]byte, error) {
		if err := s.ra86Send(cmd); err != nil {
			return nil, err
		}
		b := readUpTo(s.ctx, s.p, n, ra86Wait)
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return b, nil
	}
	ack, err := step([]byte("\x02PROGRAM"), 1)
	switch {
	case err != nil:
		return err
	case len(ack) == 0:
		return genFail("Collegamento", rErr("la radio non risponde"))
	case ack[0] != 0x06:
		return genFail("Collegamento", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%02X", ack[0])))
	}
	id, err := step([]byte{0x02}, 8)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(id, []byte("SMP558")) {
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", pyName(id, false), "SMP558")
	}
	if ack, err = step([]byte{0x06}, 1); err != nil {
		return err
	}
	if len(ack) != 1 || ack[0] != 0x06 {
		return rErr("risposta inattesa della radio (%s)", fmt.Sprintf("% X", ack))
	}
	return nil
}

func (f ra86Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ra86Size, "Collegamento con la radio…")
	if err := s.ra86Enter(); err != nil {
		return nil, "", err
	}
	img := make([]byte, 0, ra86Size)
	for a := 0; a < ra86Size; a += ra86Block {
		cmd := []byte{'R', byte(a >> 8), byte(a), ra86Block}
		if err := s.ra86Send(cmd); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 4+ra86Block, ra86Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != 4+ra86Block || !bytes.Equal(b[:4], cmd) {
			return nil, "", rErr("lettura incompleta: %d byte su %d", a, ra86Size)
		}
		img = append(img, b[4:]...)
		prog(len(img), ra86Size, "Lettura…")
	}
	if err := s.ra86Send([]byte("b")); err != nil {
		return nil, "", err
	}
	prog(ra86Size, ra86Size, "Lettura completata")
	return img, "", nil
}

func (f ra86Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ra86Size, "Collegamento con la radio…")
	if err := s.ra86Enter(); err != nil {
		return "", err
	}
	for _, z := range ra86Ranges {
		for a := z[0]; a < z[1]; a += ra86Block {
			if err := s.ra86Send(append([]byte{'W', byte(a >> 8), byte(a), ra86Block}, img[a:a+ra86Block]...)); err != nil {
				return "", err
			}
			// come CHIRP: un byte da scartare, poi la conferma
			b := readUpTo(ctx, s.p, 2, ra86Wait)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			if len(b) != 2 || b[1] != 0x06 {
				return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
			prog(a+ra86Block, ra86Size, "Scrittura…")
		}
	}
	if err := s.ra86Send([]byte("b")); err != nil {
		return "", err
	}
	prog(ra86Size, ra86Size, "Scrittura completata")
	return "", nil
}
