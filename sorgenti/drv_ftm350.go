// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ftm350.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare bibanda Yaesu FTM-350, con il driver di CHIRP.
// Due liste di 501 canali (0-500), lato sinistro e lato destro: qui una lista
// sola (0-500 sinistro, 501-1001 destro; il canale 0 di ogni lato sta in un
// punto della memoria tutto suo). Canale di 16 byte più un nome di 8 caratteri
// (tabella della radio; CA = fine del nome): frequenza in BCD a passi di
// 10 kHz con tre bit per 5, 2,5 e 1,25 kHz in più; scostamento in passi da
// 50 kHz (FF = solo ricezione) oppure frequenza di trasmissione separata;
// un solo subtono (trasmissione, o trasmissione e squelch) o un codice DCS
// senza inversione; modo FM, AM, FM stretta o FM larga; salto o canale
// preferito nella scansione; tre potenze.
//
// Copia a 48000 baud, parte dalla radio: 512 pacchetti di 131 byte (indirizzo,
// 128 byte, somma), ognuno confermato con 06 e seguito da una pausa di 50 ms.
// La radio (e CHIRP in scrittura) manda prima 0x0000, poi 0x0100-0x0380,
// 0x0480-0xFF80, 0x0080 e per ultimo 0xFFFE: per questo l'immagine è lunga
// 65664 byte e la zona 0x0400-0x047F resta a zero.
//
// Differenze volute rispetto a CHIRP: una frequenza che non è multipla di
// 1,25 kHz è rifiutata (CHIRP la tronca); uno scostamento che non è multiplo
// di 50 kHz, o oltre 12,7 MHz, diventa una frequenza di trasmissione separata;
// un canale nella banda aeronautica è in AM; la FM larga e il canale preferito
// restano finché la frequenza del canale non cambia (CHIRP, dove modo e salto
// non si scelgono, scriverebbe FM e «nessun salto»).

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ftm350Fam struct{}

const ftm350Format = `
struct mem {
  u8 used:1,
     skip:2,
     unknown1:4,
     visible:1;
  u8 unknown2:1,
     mode:3,
     unknown8:1,
     oddsplit:1,
     duplex:2;
  bbcd freq[3];
  u8 unknownA:1,
     tmode:3,
     unknownB:4;
  bbcd split[3];
  u8 power:2,
     tone:6;
  u8 unknownC:1,
     dtcs:7;
  u8 showalpha:1,
     unknown5:7;
  u8 unknown6;
  u8 offset;
  u8 unknown7[2];
};

struct lab {
  u8 string[8];
};

#seekto 0x0508;
struct {
  char call[6];
  u8 ssid;
} aprs_my_callsign;

#seekto 0x0480;
struct mem left_memory_zero;
#seekto 0x04A0;
struct lab left_label_zero;
#seekto 0x04C0;
struct mem right_memory_zero;
#seekto 0x04E0;
struct lab right_label_zero;

#seekto 0x0800;
struct mem left_memory[500];

#seekto 0x2860;
struct mem right_memory[500];

#seekto 0x48C0;
struct lab left_label[518];
struct lab right_label[518];
`

const (
	ftm350Size  = 65536 + 128
	ftm350Side  = 501
	ftm350Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz!\"" + "#$%&`()*+,-./:;<=>?@[\\]^_`{|}~?????? "
	ftm350Model = "AH033$"
)

var (
	ftm350Mem = bwMust(ftm350Format)
	// zone della copia, nell'ordine in cui passano sul cavo (primo e ultimo indirizzo)
	ftm350Ranges = [][2]int{{0x0000, 0x0000}, {0x0100, 0x0380}, {0x0480, 0xFF80}, {0x0080, 0x0080}, {0xFFFE, 0xFFFE}}
	ftm350Pause  = 50 * time.Millisecond
	ftm350Wait   = time.Second
)

func init() {
	genRegister(&genModel{ID: "ys-ftm350", Vendor: "Yaesu", Model: "FTM-350", RClass: "FTM350Radio", Name: "Yaesu FTM-350",
		Slots: 2 * ftm350Side, First: 0, NameMax: 8, Charset: ftm350Chars[:94] + " ",
		Powers: []genPower{{"Alta 50 W", 50, 0}, {"Media 20 W", 20, 1}, {"Bassa 5 W", 5, 2}},
		Bands:  []band{{500000, 1800000}, {30000000, 1000000000}},
		Narrow: true, HasScan: true, DCS: dtcsCodes, OneDCS: true, Baud: 48000, Fam: ftm350Fam{},
		Notes: icmobSlots(1002, 0, 1001, 8) + "Veicolare a due lati: i canali 0-500 sono quelli del lato sinistro, 501-1001 quelli del lato destro. " +
			"La copia parte dalla radio (48000 baud): mettila in modalità «CLONE» come dice il manuale; per leggere avvia la lettura qui e poi l'invio sulla radio, per scrivere metti la radio in ricezione e poi avvia la scrittura qui. " +
			chirpSimNote})
}

func (ftm350Fam) layout(m *genModel) *bwEl { return ftm350Mem }

// rec, lab: canale e nome della posizione i (0-500 lato sinistro, 501-1001 lato destro)
func (ftm350Fam) rec(i int) *bwEl {
	side := []string{"left", "right"}[i/ftm350Side]
	if n := i % ftm350Side; n > 0 {
		return ftm350Mem.F(side + "_memory").I(n - 1)
	}
	return ftm350Mem.F(side + "_memory_zero")
}

func (ftm350Fam) lab(i int) *bwEl {
	side := []string{"left", "right"}[i/ftm350Side]
	if n := i % ftm350Side; n > 0 {
		return ftm350Mem.F(side + "_label").I(n - 1).F("string")
	}
	return ftm350Mem.F(side + "_label_zero").F("string")
}

func (f ftm350Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append(append([]byte{}, f.rec(i).Raw(img)...), f.lab(i).Raw(img)...)
}

func (f ftm350Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+8 {
		f.rec(i).SetRaw(img, raw[:n])
		f.lab(i).SetRaw(img, raw[n:])
	}
}

func (ftm350Fam) Match(m *genModel, img []byte) bool {
	return len(img) == ftm350Size && bytes.HasPrefix(img, []byte(ftm350Model))
}

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ftm350Fam) noIdent() {}

// tmode: 0 nessun tono, 1 subtono, 2 subtono e squelch, 4 DCS; -1 se la radio
// non ha quella combinazione
func (ftm350Fam) tmode(t, r genTone) int64 {
	k := ft60Tmode(t, r)
	if k == 0 || k == 1 || k == 2 || k == 4 {
		return k
	}
	return -1
}

func (f ftm350Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (ftm350Fam) fitBySet()                  {}

func (f ftm350Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return f.tmode(t, r) < 0
}

// ftm350Hz: frequenza di tre byte BCD (passi da 10 kHz; i tre bit alti del
// primo byte aggiungono 5, 2,5 e 1,25 kHz)
func ftm350Hz(b []byte) int64 {
	hz := (int64(b[0]>>4&1)*100000 + int64(b[0]&15)*10000 + int64(b[1]>>4)*1000 + int64(b[1]&15)*100 + int64(b[2]>>4)*10 + int64(b[2]&15)) * 10000
	if b[0]&0x80 != 0 {
		hz += 5000
	}
	if b[0]&0x40 != 0 {
		hz += 2500
	}
	if b[0]&0x20 != 0 {
		hz += 1250
	}
	return hz
}

// ftm350Put: il contrario; ok se la frequenza si può memorizzare esattamente
func ftm350Put(hz int64) ([]byte, bool) {
	v, frac := hz/10000, hz%10000
	if hz <= 0 || v > 199999 || frac%1250 != 0 {
		return nil, false
	}
	b := []byte{byte(v/100000<<4 | v/10000%10), byte(v/1000%10<<4 | v/100%10), byte(v/10%10<<4 | v%10)}
	b[0] |= byte(frac / 1250 << 5)
	return b, true
}

func ftm350Air(hz int64) bool { return hz >= 108000000 && hz < 137000000 }

func (f ftm350Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if !r.F("used").Bool(img) {
		return nil
	}
	c := &Chan{Rx: ftm350Hz(r.F("freq").Raw(img))}
	c.Tx = c.Rx
	switch {
	case r.F("offset").Int(img) == 0xFF:
		c.TxOff = true
	case r.F("oddsplit").Bool(img):
		c.Tx = ftm350Hz(r.F("split").Raw(img))
	case r.F("duplex").Int(img) == 2:
		c.Tx = c.Rx - r.F("offset").Int(img)*50000
	case r.F("duplex").Int(img) == 3:
		c.Tx = c.Rx + r.F("offset").Int(img)*50000
	}
	if !c.TxOff {
		tone, dcs := "", ""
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
		case 4:
			c.TxTone, c.RxTone = dcs, dcs
		}
		c.Power = m.powerSem(int(r.F("power").Int(img)))
	}
	c.Narrow = r.F("mode").Int(img) == 2
	c.Scan = r.F("skip").Int(img) != 1
	var name []byte
	for _, b := range f.lab(i).Raw(img) {
		if b == 0xCA {
			break
		}
		if int(b) < len(ftm350Chars) {
			name = append(name, ftm350Chars[b])
		} else {
			name = append(name, '?')
		}
	}
	c.Name = strings.TrimRight(string(name), " ")
	return c
}

func (f ftm350Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		// come CHIRP: il canale si spegne, i suoi dati restano
		r.F("used").SetInt(img, 0)
		r.F("visible").SetInt(img, 0)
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
	tone, dcs := int64(8), int64(0)
	was := r.F("used").Bool(img)
	oldRx := ftm350Hz(r.F("freq").Raw(img))
	if was {
		// come CHIRP: subtono e DCS memorizzati di un canale che c'è già restano
		if k := r.F("tone").Int(img); int(k) < len(chirpTones) {
			tone = k
		}
		if k := r.F("dtcs").Int(img); int(k) < len(dtcsCodes) {
			dcs = k
		}
	}
	switch tmode {
	case 1, 2:
		if tone = icomIndex(chirpTones, t.Hz10); tone < 0 {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	case 4:
		if dcs = icomIndex(dtcsCodes, t.Code); dcs < 0 {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	}
	rx, ok := ftm350Put(c.Rx)
	if !ok {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	d := c.Tx - c.Rx
	var split []byte
	if ad := max(d, -d); !c.TxOff && (ad%50000 != 0 || ad > 254*50000) {
		if split, ok = ftm350Put(c.Tx); !ok {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Tx))
		}
	}
	var lab [8]byte
	name := c.Name
	for k := range lab {
		lab[k] = 0xCA
		if k < len(name) {
			p := strings.IndexByte(ftm350Chars, name[k])
			if p < 0 {
				p = len(ftm350Chars) - 1 // un carattere che la radio non ha diventa uno spazio
			}
			lab[k] = byte(p)
		}
	}
	// modo: FM stretta, AM nella banda aeronautica, altrimenti FM; la FM larga
	// resta finché la frequenza non cambia
	mode := int64(0)
	switch old := r.F("mode").Int(img); {
	case c.Narrow:
		mode = 2
	case ftm350Air(c.Rx):
		mode = 1
	case was && old == 4 && oldRx == c.Rx:
		mode = 4
	}
	skip := int64(1)
	if c.Scan {
		// il canale preferito resta tale finché la frequenza non cambia
		if skip = 0; was && r.F("skip").Int(img) == 2 && oldRx == c.Rx {
			skip = 2
		}
	}
	// da qui in poi nessun errore
	set := func(k string, v int64) { r.F(k).SetInt(img, v) }
	set("used", 1)
	set("visible", 1)
	r.F("freq").SetRaw(img, rx)
	set("oddsplit", 0)
	set("tone", tone)
	set("dtcs", dcs)
	set("tmode", tmode)
	set("duplex", 0)
	switch {
	case c.TxOff:
		set("tone", 0x3F)
		set("dtcs", 0x7F)
		set("offset", 0xFF)
		set("tmode", 0)
	case split != nil:
		r.F("split").SetRaw(img, split)
		set("oddsplit", 1)
	default:
		if d < 0 {
			set("duplex", 2)
		} else if d > 0 {
			set("duplex", 3)
		}
		switch {
		case d != 0:
			set("offset", max(d, -d)/50000)
		case !was || r.F("offset").Int(img) == 0xFF:
			set("offset", 12) // come CHIRP: simplex con lo scostamento di 600 kHz pronto
		} // simplex su un canale che c'è già: lo scostamento memorizzato resta
	}
	set("mode", mode)
	set("skip", skip)
	set("power", int64(m.powerIndex(c.Power)))
	f.lab(i).SetRaw(img, lab[:])
	r.F("showalpha").SetBool(img, strings.TrimSpace(name) != "")
	return nil
}

func ftm350Sum(b []byte) byte {
	var s byte
	for _, x := range b {
		s += x
	}
	return s
}

func (f ftm350Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, 65536, "In attesa della radio: avvia l'invio sulla radio…")
	img := make([]byte, ftm350Size)
	for got, idle := 0, 0; got < 65536; {
		fr := readUpTo(ctx, s.p, 131, ftm350Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(fr) == 0 {
			// come CHIRP: trenta secondi per avviare l'invio sulla radio
			if idle++; got > 0 || idle >= 30 {
				if got > 0 {
					return nil, "", rErr("lettura incompleta: %d byte su %d", got, 65536)
				}
				return nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "«SEND»"))
			}
			continue
		}
		if len(fr) != 131 {
			return nil, "", rErr("lettura incompleta: %d byte su %d", got, 65536)
		}
		if ftm350Sum(fr[:130]) != fr[130] {
			return nil, "", rErr("somma di controllo errata: ripeti la lettura")
		}
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		if err := s.sleep(ftm350Pause); err != nil {
			return nil, "", err
		}
		copy(img[int(fr[0])<<8|int(fr[1]):], fr[2:130])
		got += 128
		prog(got, 65536, "Lettura…")
	}
	if !f.Match(m, img) {
		return nil, "", rErr("modello errato: la radio si identifica come %s (attesa %s)", pyName(img[:6], false), ftm350Model)
	}
	prog(65536, 65536, "Lettura completata")
	return img, "", nil
}

func (f ftm350Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, 65536, "Collegamento con la radio…")
	done := 0
	for _, z := range ftm350Ranges {
		for a := z[0]; a <= z[1]; a += 128 {
			fr := append([]byte{byte(a >> 8), byte(a)}, img[a:a+128]...)
			if err := s.send(append(fr, ftm350Sum(fr))); err != nil {
				return "", err
			}
			ack := readUpTo(ctx, s.p, 1, ftm350Wait)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			switch {
			case len(ack) == 0 && done == 0:
				return "", genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "«RECEIVE»"))
			case len(ack) == 0 || ack[0] != 0x06:
				return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
			if err := s.sleep(ftm350Pause); err != nil {
				return "", err
			}
			done += 128
			prog(done, 65536, "Scrittura…")
		}
	}
	prog(65536, 65536, "Scrittura completata")
	return "", nil
}
