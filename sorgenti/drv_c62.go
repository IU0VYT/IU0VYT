// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.98: Retevis C62, Retevis C22 e Retevis MateTalk B64, dai file di fabbrica dei
// programmi del costruttore «C62» 1.0.2, «C22» 1.0.2 e «Mate Talk B64» 1.0.2
// (scheda dei fatti: ANALISI_Retevis_C62_C22_B64_2026-12-29.md).
//
// Sono della stessa serie della Retevis C2 (drv_retevisc2.go): stesso collegamento
// a 115200 baud con trame STX … ETX, stessa memoria a tabelle. La prima risposta
// della radio è fatta di sette numeri da 4 byte: la sigla del modello e quanti
// blocchi ha ogni tabella (sistema, taratura, impostazioni, canali, extra, …).
// Nei file di fabbrica dei tre programmi gli stessi numeri sono:
//
//	C2   sigla 3, 10 blocchi di taratura, 256 canali
//	C62  sigla 2, 10 blocchi di taratura, 256 canali
//	C22  sigla 4, 10 blocchi di taratura, 256 canali (la C62 per la Russia)
//	B64  sigla 1, 20 blocchi di taratura,  16 canali
//
// Qui il numero dei canali e quello dei blocchi di taratura devono essere quelli
// della scheda scelta, e ogni tabella deve avere la lunghezza attesa: altrimenti la
// lettura si ferma e dice che cosa ha trovato. La sigla non si pretende (non è
// mai stata vista su una radio vera), ma la sigla 3 è la C2 e si rifiuta.
//
// Scrittura: stessa sequenza della C2 (impostazioni, canali, blocchi extra,
// tabella finale; mai sistema e taratura). Si scrive solo una memoria letta da
// una radio con la stessa prima risposta: una scheda nuova, che non ha le
// impostazioni della radio, non si può scrivere.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strings"
)

// c62Fam: n canali, cal blocchi di taratura, code = sigla nei file di fabbrica
type c62Fam struct {
	n, cal int
	code   uint32
}

const c62Note = "Copia a 115200 baud con il cavo USB della radio. Si leggono e si scrivono i canali; le impostazioni " +
	"restano quelle della radio. Un file si può scrivere solo dopo aver letto la radio: una scheda nuova non si scrive. " +
	"Non provata su una radio vera: prima la sola lettura."

func init() {
	pw := []genPower{{"Alta 5 W", 5, 0}, {"Bassa", 1, 2}}
	uv := []band{{136000000, 174000000}, {400000000, 480000000}}
	chars := charsetAlnum + " !@#$%&*()-+="
	genRegister(&genModel{ID: "rt-c62", Vendor: "Retevis", Model: "C62", Name: "Retevis C62", NoChirp: true,
		Slots: 256, First: 1, NameMax: 12, Charset: chars, Powers: pw, Bands: uv,
		Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 115200, Fam: c62Fam{256, 10, 2}, Notes: c62Note})
	genRegister(&genModel{ID: "rt-c22", Vendor: "Retevis", Model: "C22", Name: "Retevis C22", NoChirp: true,
		Slots: 256, First: 1, NameMax: 12, Charset: chars, Powers: pw, Bands: uv,
		Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 115200, Fam: c62Fam{256, 10, 4}, Notes: c62Note})
	genRegister(&genModel{ID: "rt-b64", Vendor: "Retevis", Model: "B64", Name: "Retevis MateTalk B64 (PMR446)", NoChirp: true,
		Slots: 16, First: 1, NameMax: 12, Charset: chars, Powers: []genPower{{"Alta 0,5 W", 0.5, 0}, {"Bassa", 0.2, 2}},
		Bands:  []band{{446000000, 446200000}},
		Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 115200, Fam: c62Fam{16, 20, 1}, Notes: c62Note})
}

// posizioni delle tabelle nella memoria (stesso ordine della C2)
func (f c62Fam) extraOff() int { return c2ChanOff + f.n*c2ChanSize }
func (f c62Fam) finalOff() int { return f.extraOff() + c2ExtraCount*c2ExtraSize }
func (f c62Fam) sysOff() int   { return f.finalOff() + c2FinalSize }
func (f c62Fam) calOff() int   { return f.sysOff() + c2SysSize }
func (f c62Fam) size() int     { return f.calOff() + f.cal*c2RfcalSize }

func (f c62Fam) mem() *bwEl {
	return bwMust(strings.Replace(c2Format, "memory[256]", fmt.Sprintf("memory[%d]", f.n), 1))
}
func (f c62Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f c62Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f c62Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}
func (f c62Fam) PutRec(m *genModel, img []byte, i int, raw []byte) { f.rec(i).SetRaw(img, raw) }
func (f c62Fam) Match(m *genModel, img []byte) bool                { return false }
func (c62Fam) crossband() bool                                     { return true }

// noIdent: il collegamento è quello della C2, e la sigla del modello non è mai stata
// vista su una radio vera; la scheda si sceglie a mano
func (c62Fam) noIdent() {}

func (c62Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(ctcssList, g.Hz10) < 0 || g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (c62Fam) fitBySet() {}

// c62Ident: i sette numeri della prima risposta
func c62Ident(d []byte) (w [7]uint32) {
	for i := range w {
		w[i] = binary.LittleEndian.Uint32(d[i*4:])
	}
	return
}

// blankImg: scheda nuova. Tutti i canali sono vuoti come li lascia la C2 e la
// prima risposta è a zero: per questo non si può scrivere in una radio.
func (f c62Fam) blankImg(m *genModel) []byte {
	img := make([]byte, f.size())
	for i := 0; i < f.n; i++ {
		_ = c2Set(m, img, f.rec(i), nil, false)
	}
	return img
}

func (f c62Fam) Get(m *genModel, img []byte, i int) *Chan {
	if i < 0 || i >= f.n {
		return nil
	}
	return c2Get(m, img, f.rec(i), false)
}

func (f c62Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if i < 0 || i >= f.n {
		return fmt.Errorf("posizione %d fuori dalla memoria", i+1)
	}
	return c2Set(m, img, f.rec(i), c, false)
}

// ---------------------------------------------------------------- cavo

// hello: prima risposta della radio, controllata con la scheda scelta
func (f c62Fam) hello(s *c2Sess, m *genModel) ([]byte, error) {
	d, err := s.xfer(c2CmdIdent, 0, 0, nil, true)
	if err != nil {
		return nil, genFail("Identificazione", err)
	}
	if len(d) != c2IdentSize {
		return nil, rErr("memoria letta di %d byte invece di %d", len(d), c2IdentSize)
	}
	w := c62Ident(d)
	if w[0] == 3 {
		return nil, rErr("la radio collegata risponde come una Retevis C2: usa la scheda della C2")
	}
	if int(w[4]) != f.n || int(w[2]) != f.cal {
		return nil, rErr("la radio collegata dichiara %d canali e %d blocchi di taratura: non è una %s %s", w[4], w[2], m.Vendor, m.Model)
	}
	return d, nil
}

// tables: le tabelle nell'ordine della memoria: tabella, blocchi, lunghezza
func (f c62Fam) tables() [][3]int {
	return [][3]int{{c2TblSet, 1, c2SetSize}, {c2TblChan, f.n, c2ChanSize}, {c2TblExtra, c2ExtraCount, c2ExtraSize},
		{c2TblFinal, 1, c2FinalSize}, {c2TblSys, 1, c2SysSize}, {c2TblRfcal, f.cal, c2RfcalSize}}
}

func (f c62Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := c2Open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	total := f.size()
	prog(0, total, "Collegamento con la radio…")
	img, err := f.hello(s, m)
	if err != nil {
		return nil, "", err
	}
	img = append(make([]byte, 0, total), img...)
	for _, t := range f.tables() {
		for i := 0; i < t[1]; i++ {
			d, err := s.xfer(c2CmdRead, byte(t[0]), byte(i), nil, true)
			if err != nil {
				return nil, "", err
			}
			if len(d) != t[2] {
				return nil, "", rErr("tabella %02X, blocco %d: %d byte invece di %d (radio diversa da quella della scheda)", t[0], i, len(d), t[2])
			}
			img = append(img, d...)
			prog(len(img), total, "Lettura…")
		}
	}
	prog(total, total, "Lettura completata")
	return img, "", nil
}

func (f c62Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	total := f.size()
	if len(img) < total {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(img), total)
	}
	if bytes.Equal(img[:c2IdentSize], make([]byte, c2IdentSize)) {
		return "", fmt.Errorf("questa memoria non viene da una lettura della radio: leggi prima la radio, poi copia i canali nella memoria letta")
	}
	s, err := c2Open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, total, "Collegamento con la radio…")
	id, err := f.hello(s, m)
	if err != nil {
		return "", err
	}
	if !bytes.Equal(id, img[:c2IdentSize]) {
		return "", rErr("la radio collegata non è dello stesso tipo di quella da cui viene questa memoria: niente è stato scritto")
	}
	if _, err := s.xfer(c2CmdRead, c2TblSet, 0, nil, true); err != nil {
		return "", err
	}
	wr := func(tbl, idx byte, off, n int) error {
		if _, err := s.xfer(c2CmdWrite, tbl, idx, img[off:off+n], false); err != nil {
			return err
		}
		if _, err := s.xfer(c2CmdVerify, tbl, idx, nil, true); err != nil {
			return err
		}
		prog(off+n, total, "Scrittura…")
		return nil
	}
	if err := wr(c2TblSet, 0, c2SetOff, c2SetSize); err != nil {
		return "", err
	}
	for i := 0; i < f.n; i++ {
		if err := wr(c2TblChan, byte(i), c2ChanOff+i*c2ChanSize, c2ChanSize); err != nil {
			return "", err
		}
	}
	for i := 0; i < c2ExtraCount; i++ {
		if err := wr(c2TblExtra, byte(i), f.extraOff()+i*c2ExtraSize, c2ExtraSize); err != nil {
			return "", err
		}
	}
	if err := wr(c2TblFinal, 0, f.finalOff(), c2FinalWrite); err != nil {
		return "", err
	}
	if _, err := s.xfer(c2CmdFinalize, 0, 0, nil, true); err != nil {
		return "", err
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
