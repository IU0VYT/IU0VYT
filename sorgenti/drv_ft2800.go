// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft2800.py (4.54).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.54 (punto 5): veicolare Yaesu 144 MHz FT-2800M, con il driver di CHIRP.
// La copia parte dalla radio, come per le altre veicolari Yaesu, ma il
// collegamento è suo: 9600 baud con parità pari; la radio manda per prima cosa
// un blocco di 8 byte che dice il sottotipo (versione di fabbrica o con la
// trasmissione estesa), poi 240 blocchi da 38 byte (5 di testa, 32 di dati, la
// somma); ogni blocco aspetta la conferma. Tutto quello che si manda torna
// indietro come eco (pezzi da 16 byte). In scrittura si rimanda alla radio lo
// STESSO blocco del sottotipo: il programma lo tiene nei metadati del file
// («subtype_idblock», come CHIRP) e lo porta alla scrittura nel contesto.
//
// 200 canali (0-199), nomi di 6 caratteri (a 0x0E00), frequenza in passi da
// 10 Hz, scostamento in multipli di 100 kHz, subtoni e DCS (senza inversione,
// senza combinazioni fra trasmissione e ricezione), quattro potenze.
//
// Differenze volute rispetto a CHIRP: la scansione preferenziale («P») di un
// canale modificato che resta nella scansione si conserva; un sottotipo che
// CHIRP non conosce ma ben formato (stessa sigla, somma giusta) viene letto
// lo stesso, e in scrittura si rimanda quello che la radio ha dichiarato.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ft28Fam struct{}

const ft2800Format = `
struct {
  bbcd freq[4];
  u8 unknown1[4];
  bbcd offset[2];
  u8 unknown2[2];
  u8 pskip:1,
     skip:1,
     unknown3:1,
     isnarrow:1,
     power:2,
     duplex:2;
  u8 unknown4:6,
     tmode:2;
  u8 tone;
  u8 dtcs;
} memory[200];

#seekto 0x0E00;
struct {
  char name[6];
} names[200];
`

const (
	ft28Size   = 7680
	ft28MetaID = "subtype_idblock" // chiave dei metadati, la stessa di CHIRP
)

var (
	// sottotipi che CHIRP conosce: versione di fabbrica e con la trasmissione estesa
	ft28Known   = [][]byte{{0x0C, 0x01, 0x41, 0x33, 0x35, 0x02, 0x00, 0xB8}, {0x0C, 0x01, 0x41, 0x33, 0x35, 0x03, 0x00, 0xB9}}
	ft28Trailer = []byte{0x0C, 0x02, 0x41, 0x33, 0x35, 0x00, 0x00, 0xB7}
	ft28Ack     = []byte{0x0C, 0x06, 0x00}
	// attese di CHIRP (non si accorciano senza una misura su una radio vera)
	ft28BlockWait = 100 * time.Millisecond
	ft28IDWait    = time.Second
)

var ft28Mem = bwMust(ft2800Format)

func init() {
	genRegister(&genModel{ID: "ys-ft2800", Vendor: "Yaesu", Model: "FT-2800M", RClass: "FT2800Radio", Name: "Yaesu FT-2800M",
		Slots: 200, First: 0, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890()+-=*/|_",
		Powers: []genPower{{"Alta 65 W", 65, 0}, {"Media 25 W", 25, 1}, {"Bassa 10 W", 10, 2}, {"Minima 5 W", 5, 3}},
		Bands:  []band{{137000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ft28Fam{},
		Notes: yaesuNote(200, 6, 9600) + yaesuMobHow("[MHz], [LOW] e [D/MR] insieme", "[MHz]", "[LOW]", "")})
}

func (ft28Fam) layout(m *genModel) *bwEl { return ft28Mem }
func (ft28Fam) rec(i int) *bwEl          { return ft28Mem.F("memory").I(i) }
func (ft28Fam) nam(i int) *bwEl          { return ft28Mem.F("names").I(i).F("name") }

func (ft28Fam) Match(m *genModel, img []byte) bool { return len(img) == ft28Size }

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft28Fam) noIdent() {}

func (f ft28Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.nam(i).Raw(img)...)
}

func (f ft28Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+f.nam(i).ByteLen() {
		f.rec(i).SetRaw(img, raw[:n])
		f.nam(i).SetRaw(img, raw[n:])
	}
}

// tmode: 0 nessuno, 1 subtono, 2 subtono e squelch, 3 DCS; -1 se la radio non
// ha quella combinazione
func (ft28Fam) tmode(t, r genTone) int64 {
	switch k := ft60Tmode(t, r); k {
	case 0, 1, 2:
		return k
	case 4:
		return 3
	}
	return -1
}

func (f ft28Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (ft28Fam) fitBySet()                  {}

func (f ft28Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	d := c.Tx - c.Rx
	if d < 0 {
		d = -d
	}
	return f.tmode(t, r) < 0 || d%100000 != 0 || d > 999900000
}

func (f ft28Fam) empty(img []byte, i int) bool { return f.rec(i).Raw(img)[0] == 0xFF }

func (f ft28Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img) * 10}
	c.Tx = c.Rx
	off := r.F("offset").Int(img) * 100000
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - off
	case 2:
		c.Tx = c.Rx + off
	}
	tone, dcs := "88.5", "D023N"
	if k := int(r.F("tone").Int(img)); k < len(chirpTones) {
		tone = fmtTone(chirpTones[k])
	}
	if k := int(r.F("dtcs").Int(img)); k < len(dtcsCodes) {
		dcs = fmt.Sprintf("D%03dN", dtcsCodes[k])
	}
	switch r.F("tmode").Int(img) {
	case 1:
		c.TxTone = tone
	case 2:
		c.TxTone, c.RxTone = tone, tone
	case 3:
		c.TxTone, c.RxTone = dcs, dcs
	}
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Narrow = r.F("isnarrow").Bool(img)
	// («pskip» è la scansione preferenziale: il canale viene esplorato)
	c.Scan = r.F("pskip").Bool(img) || !r.F("skip").Bool(img)
	c.Name = strings.TrimRight(yaesuCleanASCII(f.nam(i).Raw(img)), " ")
	return c
}

func (f ft28Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.SetRaw(img, bytes.Repeat([]byte{0xFF}, r.ByteLen())) // il nome resta, come in CHIRP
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
	tmode := f.tmode(t, rt)
	if tmode < 0 {
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	if c.Rx%10 != 0 || c.Rx/10 > 99999999 || c.Rx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	was := !f.empty(img, i)
	// come CHIRP: subtono, DCS e scostamento memorizzati di un canale che c'è già restano
	tone, dcs, koff, kdup, pskip := int64(8), int64(0), int64(6), int64(0), false
	if was {
		if k := r.F("tone").Int(img); int(k) < len(chirpTones) {
			tone = k
		}
		if k := r.F("dtcs").Int(img); int(k) < len(dtcsCodes) {
			dcs = k
		}
		if k := r.F("offset").Int(img); k <= 9999 { // (un campo BCD non valido dà un numero più grande)
			koff = k
		}
		pskip = r.F("pskip").Bool(img)
	}
	for _, g := range []genTone{t, rt} {
		switch g.Mode {
		case "Tone":
			if tone = icomIndex(chirpTones, g.Hz10); tone < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		case "DTCS":
			if dcs = icomIndex(dtcsCodes, g.Code); dcs < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		}
	}
	if d := c.Tx - c.Rx; d != 0 {
		ad := d
		if ad < 0 {
			ad = -ad
		}
		if ad%100000 != 0 || ad > 999900000 {
			return fmt.Errorf("la radio non può memorizzare uno scostamento di %d Hz (multipli di %d Hz)", ad, 100000)
		}
		koff, kdup = ad/100000, 1
		if d > 0 {
			kdup = 2
		}
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	if !was {
		r.SetRaw(img, make([]byte, r.ByteLen()))
	}
	// valori fissi che CHIRP rimette a ogni scrittura del canale
	r.F("unknown1").SetRaw(img, []byte{0xFF, 0xFF, 0xFF, 0xFF})
	r.F("unknown2").SetRaw(img, []byte{0, 0})
	r.F("unknown3").SetInt(img, 1)
	r.F("unknown4").SetInt(img, 0x3C)
	r.F("freq").SetInt(img, c.Rx/10)
	r.F("offset").SetInt(img, koff)
	r.F("duplex").SetInt(img, kdup)
	r.F("tmode").SetInt(img, tmode)
	r.F("tone").SetInt(img, tone)
	r.F("dtcs").SetInt(img, dcs)
	r.F("isnarrow").SetBool(img, c.Narrow)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	// la scansione preferenziale di un canale che resta nella scansione si conserva
	r.F("pskip").SetBool(img, c.Scan && pskip)
	r.F("skip").SetBool(img, !c.Scan)
	name := []byte(m.cleanName(c.Name))
	if len(name) > 6 {
		name = name[:6]
	}
	f.nam(i).SetRaw(img, append(name, bytes.Repeat([]byte{' '}, 6-len(name))...))
	return nil
}

// ft28Sum: somma di controllo (un byte) di un blocco
func ft28Sum(b []byte) byte {
	var s byte
	for _, x := range b {
		s += x
	}
	return s
}

// ft28IDOK: blocco del sottotipo ben formato (0C 01 «A35», sottotipo, 00, somma)
func ft28IDOK(b []byte) bool {
	return len(b) == 8 && bytes.Equal(b[:5], ft28Known[0][:5]) && b[6] == 0 && ft28Sum(b[:7]) == b[7]
}

// ft28MetaBlock: il blocco del sottotipo scritto nei metadati del file (un
// elenco di 8 numeri); senza, o se non è ben formato, quello di fabbrica
// (come CHIRP)
func ft28MetaBlock(meta map[string]interface{}) []byte {
	var b []byte
	switch v := meta[ft28MetaID].(type) {
	case []interface{}:
		for _, x := range v {
			n, ok := x.(float64)
			if !ok || n < 0 || n > 255 || n != float64(int(n)) {
				return ft28Known[0]
			}
			b = append(b, byte(n))
		}
	case []int:
		for _, n := range v {
			if n < 0 || n > 255 {
				return ft28Known[0]
			}
			b = append(b, byte(n))
		}
	}
	if !ft28IDOK(b) {
		return ft28Known[0]
	}
	return b
}

// ft28Send: invio a pezzi da 16 byte; ogni pezzo deve tornare indietro uguale
func ft28Send(s *rawSess, data []byte) error {
	for a := 0; a < len(data); a += 16 {
		e := a + 16
		if e > len(data) {
			e = len(data)
		}
		if err := s.send(data[a:e]); err != nil {
			return err
		}
		echo := readUpTo(s.ctx, s.p, e-a, time.Second)
		if s.ctx.Err() != nil {
			return errCancelled
		}
		if !bytes.Equal(echo, data[a:e]) {
			return rErr("la radio non rimanda indietro i dati: la scrittura si è fermata")
		}
	}
	return nil
}

func (f ft28Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, _, note, err := f.DownloadMeta(ctx, m, port, prog)
	return img, note, err
}

// DownloadMeta: come Download, con il blocco del sottotipo nei metadati del file
func (f ft28Fam) DownloadMeta(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, map[string]interface{}, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, nil, "", err
	}
	defer s.p.Close()
	if err := setEvenParity(s.p); err != nil {
		return nil, nil, "", err
	}
	prog(0, ft28Size, "In attesa della radio: avvia l'invio sulla radio…")
	var id []byte
	for try := 0; try < 30 && id == nil; try++ {
		b := readUpTo(ctx, s.p, 8, ft28IDWait)
		if ctx.Err() != nil {
			return nil, nil, "", errCancelled
		}
		switch {
		case ft28IDOK(b):
			id = b
		case len(b) == 8:
			return nil, nil, "", rErr("la radio è un altro modello (identificativo % X)", b[:5])
		}
	}
	if id == nil {
		return nil, nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "[MHz]"))
	}
	if err := ft28Send(s, ft28Ack); err != nil {
		return nil, nil, "", err
	}
	img := make([]byte, 0, ft28Size)
	for len(img) < ft28Size {
		prog(len(img), ft28Size, "Lettura…")
		if err := s.sleep(ft28BlockWait); err != nil {
			return nil, nil, "", err
		}
		b := readUpTo(ctx, s.p, 38, time.Second)
		if ctx.Err() != nil {
			return nil, nil, "", errCancelled
		}
		if len(b) != 38 {
			return nil, nil, "", rErr("lettura del blocco 0x%04X non riuscita", len(img))
		}
		if ft28Sum(b[:37]) != b[37] {
			return nil, nil, "", rErr("somma di controllo errata: ripeti la lettura")
		}
		img = append(img, b[5:37]...)
		if err := ft28Send(s, ft28Ack); err != nil {
			return nil, nil, "", err
		}
	}
	prog(ft28Size, ft28Size, "Lettura completata")
	blk := make([]int, 8)
	for k, x := range id {
		blk[k] = int(x)
	}
	return img, map[string]interface{}{ft28MetaID: blk}, "", nil
}

func (f ft28Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != ft28Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	if err := setEvenParity(s.p); err != nil {
		return "", err
	}
	prog(0, ft28Size, "Collegamento con la radio…")
	// come CHIRP: si butta quello che la radio ha eventualmente già mandato
	for k := 0; k < 10; k++ {
		if b := readUpTo(ctx, s.p, 256, time.Second); len(b) == 0 {
			break
		}
	}
	if ctx.Err() != nil {
		return "", errCancelled
	}
	if err := ft28Send(s, ft28MetaBlock(imgMeta(ctx))); err != nil {
		return "", err
	}
	if err := s.sleep(time.Second); err != nil {
		return "", err
	}
	if ack := readUpTo(ctx, s.p, 300, time.Second); !bytes.Equal(ack, ft28Ack) {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		return "", genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "[LOW]"))
	}
	for blk := 0; blk < ft28Size/32; blk++ {
		prog(blk*32, ft28Size, "Scrittura…")
		d := append([]byte{0x0C, 0x03, 0x00, 0x00, byte(blk)}, img[blk*32:blk*32+32]...)
		d = append(d, ft28Sum(d))
		if err := ft28Send(s, d); err != nil {
			return "", err
		}
		if err := s.sleep(ft28BlockWait); err != nil {
			return "", err
		}
		if ack := readUpTo(ctx, s.p, 3, time.Second); !bytes.Equal(ack, ft28Ack) {
			if ctx.Err() != nil {
				return "", errCancelled
			}
			return "", rErr("la radio non ha accettato il blocco 0x%04X", blk*32)
		}
	}
	if err := ft28Send(s, ft28Trailer); err != nil {
		return "", err
	}
	prog(ft28Size, ft28Size, "Scrittura completata")
	return "", nil
}
