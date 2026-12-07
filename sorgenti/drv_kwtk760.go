// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: tk760.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.52 (punto 5): veicolari professionali Kenwood della serie 60 senza la «G»:
// TK-760, TK-762, TK-768 (VHF), TK-860, TK-862, TK-868 (UHF), dal driver di
// CHIRP tk760.py.
//
// Dialogo via cavo uguale a quello dei palmari TK-270 (drv_kwtk60.go): 9600
// baud 8N1, «PROGRAM» → 06, 02 → sigla di 8 byte, 06 → 06, blocchi di 8 byte.
// Cambia la memoria (0x400 byte): frequenze a 0x000, toni a 0x100, opzioni del
// canale a 0x180, canali attivi e scansione a 0x2D0 / 0x2D4, sigla della radio
// (a rovescio) a 0x378; oltre 0x378 non si scrive.

import (
	"context"
	"fmt"
	"time"
)

type kwm60Fam struct{}

const kwm60Format = `
#seekto 0x0000;
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
} memory[32];
#seekto 0x0100;
struct {
  lbcd rx_tone[2];
  lbcd tx_tone[2];
} tone[32];
#seekto 0x0180;
struct {
  u8 unknown0:1,
     unknown1:1,
     wide:1,
     power:1,
     busy_lock:1,
     pttid:1,
     dtmf:1,
     twotone:1;
} ch_settings[32];
#seekto 0x02B0;
struct {
    u8 unknown10[16];
    u8 unknown11[16];
    u8 active[4];
    u8 scan[4];
    u8 unknown12[8];
    u8 unknown13;
    u8 kMON;
    u8 kA;
    u8 kSCN;
    u8 kDA;
    u8 unknown14;
    u8 min_vol;
    u8 poweron_tone;
    u8 tot;
    u8 unknown15[3];
    u8 dealer_tuning;
    u8 clone;
    u8 unknown16[2];
    u8 unknown17[16];
    u8 unknown18[5];
    u8 clear2transpond;
    u8 off_hook_decode;
    u8 off_hook_hornalert;
    u8 unknown19[8];
    u8 unknown20[16];
} settings;
`

const (
	kwm60ID     = 0x378 // sigla della radio, a rovescio; ultimo blocco che si scrive
	kwm60Flags  = 0x200 // 5 byte per canale attivo, ricostruiti a ogni scrittura
	kwm60Active = 0x2D0
	kwm60Scan   = 0x2D4
)

func init() {
	kwTkVariants["TK760_Radio"] = []kwVar{{"M0760\x01\x00\x00", 32, 136, 156, "K2"}, {"M0760\x00\x00\x00", 32, 148, 174, "K"}}
	kwTkVariants["TK762_Radio"] = []kwVar{{"M0762\x01\x00\x00", 2, 136, 156, "K2"}, {"M0762\x00\x00\x00", 2, 148, 174, "K"}}
	kwTkVariants["TK768_Radio"] = []kwVar{{"M0768\x21\x00\x00", 32, 136, 156, "K2"}, {"M0768\x20\x00\x00", 32, 148, 174, "K"}}
	kwTkVariants["TK860_Radio"] = []kwVar{{"M0860\x05\x00\x00", 32, 406, 430, "F4"}, {"M0860\x04\x00\x00", 32, 488, 512, "F3"},
		{"M0860\x03\x00\x00", 32, 470, 496, "F2"}, {"M0860\x02\x00\x00", 32, 450, 476, "F1"}}
	kwTkVariants["TK862_Radio"] = []kwVar{{"M0862\x05\x00\x00", 2, 406, 430, "F4"}, {"M0862\x04\x00\x00", 2, 488, 512, "F3"},
		{"M0862\x03\x00\x00", 2, 470, 496, "F2"}, {"M0862\x02\x00\x00", 2, 450, 476, "F1"}}
	kwTkVariants["TK868_Radio"] = []kwVar{{"M0868\x25\x00\x00", 32, 406, 430, "F4"}, {"M0868\x24\x00\x00", 32, 488, 512, "F3"},
		{"M0868\x23\x00\x00", 32, 470, 496, "F2"}, {"M0868\x22\x00\x00", 32, 450, 476, "F1"}}
	mk := func(id, model, class, typ string) *genModel {
		vars := kwTkVariants[class]
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: class, Name: "Kenwood " + model,
			Slots: kwtkSlots(vars), First: 1, Powers: []genPower{{"Bassa", 0, 2}, {"Alta", 0, 0}}, Bands: kwtkBands(vars),
			Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 9600,
			Fam: kwm60Fam{}, Opt: &kwtkOpt{typ: typ, vars: vars},
			Notes: "Canali senza nome. " + kwtkHow + "Blocco del canale occupato e segnalazioni del canale si conservano; " +
				"a ogni scrittura la tabella dei canali attivi viene ricostruita, come fa CHIRP. Driver di CHIRP (sperimentale)."}
	}
	genRegister(
		mk("kw-tk760", "TK-760", "TK760_Radio", "M0760"),
		mk("kw-tk762", "TK-762", "TK762_Radio", "M0762"),
		mk("kw-tk768", "TK-768", "TK768_Radio", "M0768"),
		mk("kw-tk860", "TK-860", "TK860_Radio", "M0860"),
		mk("kw-tk862", "TK-862", "TK862_Radio", "M0862"),
		mk("kw-tk868", "TK-868", "TK868_Radio", "M0868"),
	)
}

func kwm60Ident(img []byte) []byte {
	id := make([]byte, 8)
	for k := range id {
		id[k] = img[kwm60ID+7-k]
	}
	return id
}

// kwm60Blank: memoria vuota della prima versione del modello con tutti i canali
// (radio simulata e prove: CHIRP non ha un'immagine di questa serie)
func kwm60Blank(m *genModel) []byte {
	img := make([]byte, kwp60Size)
	for k := range img {
		img[k] = 0xFF
	}
	for k := kwm60Active; k < kwm60Active+4; k++ {
		img[k] = 0 // nessun canale attivo
	}
	id := kwtko(m).vars[0].id
	for k := 0; k < 8; k++ {
		img[kwm60ID+7-k] = id[k]
	}
	return img
}

func (kwm60Fam) variant(m *genModel, img []byte) *kwVar {
	if len(img) < kwp60Size {
		return nil
	}
	return kwtkFind(m, kwm60Ident(img))
}

func (kwm60Fam) mem() *bwEl                 { return bwMust(kwm60Format) }
func (f kwm60Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f kwm60Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f kwm60Fam) Rec(m *genModel, img []byte, i int) []byte {
	// canale intero: frequenze (8), toni (4), opzioni (1)
	out := append([]byte{}, f.rec(i).Raw(img)...)
	out = append(out, f.mem().F("tone").I(i).Raw(img)...)
	return append(out, f.mem().F("ch_settings").I(i).Raw(img)...)
}
func (f kwm60Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 13 {
		return
	}
	f.rec(i).SetRaw(img, raw[:8])
	f.mem().F("tone").I(i).SetRaw(img, raw[8:12])
	f.mem().F("ch_settings").I(i).SetRaw(img, raw[12:])
}
func (f kwm60Fam) Match(m *genModel, img []byte) bool {
	return len(img) == kwp60Size && f.variant(m, img) != nil
}
func (f kwm60Fam) blankImg(m *genModel) []byte { return kwm60Blank(m) }

func (f kwm60Fam) Bands(m *genModel, img []byte) []band {
	if v := f.variant(m, img); v != nil {
		return []band{kwtkBand(*v)}
	}
	return m.Bands
}

func (f kwm60Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	raw := r.Raw(img)
	if raw[0] == 0xFF || !kwtkBit(img, kwm60Active, i) {
		return nil
	}
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10}
	c.Tx = c.Rx
	if raw[4] == 0xFF {
		c.TxOff = true
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	t, s := f.mem().F("tone").I(i), f.mem().F("ch_settings").I(i)
	c.TxTone = x3ToneDec(t.F("tx_tone").Int(img))
	c.RxTone = x3ToneDec(t.F("rx_tone").Int(img))
	c.Power = m.powerSem(int(s.F("power").Int(img)))
	c.Narrow = s.F("wide").Int(img) == 0
	c.Scan = kwtkBit(img, kwm60Scan, i)
	return c
}

func (f kwm60Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
		kwtkSetBit(img, kwm60Active, i, false)
		return nil
	}
	if _, err := genToneParse(c.TxTone); err != nil {
		return err
	}
	if _, err := genToneParse(c.RxTone); err != nil {
		return err
	}
	t, s := f.mem().F("tone").I(i), f.mem().F("ch_settings").I(i)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").Fill(img, 0xFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	if err := x3ToneEnc(t.F("tx_tone"), img, c.TxTone); err != nil {
		return err
	}
	if err := x3ToneEnc(t.F("rx_tone"), img, c.RxTone); err != nil {
		return err
	}
	s.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	if c.Narrow {
		s.F("wide").SetInt(img, 0)
	} else {
		s.F("wide").SetInt(img, 1)
	}
	kwtkSetBit(img, kwm60Scan, i, c.Scan)
	kwtkSetBit(img, kwm60Active, i, true)
	return nil
}

// prep: come _prep_data di CHIRP prima della scrittura: 5 byte (00 F0 FF FF FF)
// per ogni canale attivo, FF per gli altri
func (f kwm60Fam) prep(m *genModel, img []byte) {
	v := f.variant(m, img)
	if v == nil {
		return
	}
	n := 0
	for i := 0; i < v.n; i++ {
		if kwtkBit(img, kwm60Active, i) {
			n++
		}
	}
	for i := 0; i < v.n; i++ {
		rec := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		if i < n {
			rec = []byte{0x00, 0xF0, 0xFF, 0xFF, 0xFF}
		}
		copy(img[kwm60Flags+5*i:], rec)
	}
}

func (f kwm60Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, kwp60Size, "Collegamento con la radio…")
	if _, err := kwtkEnter(s, m, false); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	var data []byte
	for a := 0; a < kwp60Size; a += 8 {
		prog(a, kwp60Size, "Lettura…")
		if err := s.send([]byte{'R', byte(a >> 8), byte(a), 8}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 12, time.Second)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != 12 || b[3] != 8 {
			return nil, "", rErr("lettura del blocco 0x%04X non riuscita", a)
		}
		if err := s.ack2(); err != nil {
			return nil, "", err
		}
		data = append(data, b[4:]...)
	}
	if f.variant(m, data) == nil {
		return nil, "", rErr("versione della radio sconosciuta (% X)", kwm60Ident(data))
	}
	prog(kwp60Size, kwp60Size, "Lettura completata")
	return data, "", nil
}

func (f kwm60Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if f.variant(m, img) == nil {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	out := append([]byte{}, img...)
	f.prep(m, out)
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, kwm60ID+8, "Collegamento con la radio…")
	if _, err := kwtkEnter(s, m, false); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a <= kwm60ID; a += 8 {
		prog(a, kwm60ID+8, "Scrittura…")
		if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), 8}, out[a:a+8]...)); err != nil {
			return "", err
		}
		if err := s.sleep(100 * time.Millisecond); err != nil {
			return "", err
		}
		b := readUpTo(ctx, s.p, 1, time.Second)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		if len(b) != 1 || b[0] != 0x06 {
			return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
	}
	prog(kwm60ID+8, kwm60ID+8, "Scrittura completata")
	return "", nil
}

// noIdent: veicolare, la scheda si sceglie a mano («Identifica» resta rapida)
func (kwm60Fam) noIdent() {}
