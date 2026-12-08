// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft8100.py (4.54).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.54 (punto 5): veicolare bibanda Yaesu FT-8100, con il driver di CHIRP.
// 99 canali per la banda VHF e 99 per la banda UHF, qui in una lista sola: da 1
// a 99 la VHF, da 100 a 198 la UHF (99 + il numero che si vede sulla radio).
// Senza nomi; frequenza in kHz interi (i canali a 12,5 kHz non si possono
// memorizzare con questo driver, come in CHIRP); solo il subtono in
// trasmissione (39 subtoni); trasmissione su una frequenza qualsiasi.
//
// Un bit per canale dice se il canale c'è. Il canale 1 di ogni banda non si può
// cancellare. La tabella dei bit della UHF comincia dal canale 2; scrivendo il
// canale 1 UHF CHIRP accende il bit 7 dell'ultimo byte della tabella: qui si fa
// lo stesso, per scrivere nella radio gli stessi byte di CHIRP.
//
// Copia: come le altre Yaesu, ma con 255 blocchi (10, 32, 114, 101, 101, 97,
// cinque da 128, 208 da 9 e l'ultimo da 1), tutti confermati; in scrittura un
// byte alla volta, ognuno dopo l'eco del precedente.

import (
	"bytes"
	"context"
	"fmt"
)

type ft81Fam struct{}

const ft8100Format = `
#seekto 0x002D;
u8 vskips[13];
#seekto 0x003A;
u8 uskips[13];
#seekto 0x004D;
u8 venables[13];
#seekto 0x005A;
u8 uenables[13];

struct mem_struct {
    u8 unknown4:2,
       baud9600:1,
       am:1,
       unknown4b:4;
    u8 power:2,
       duplex:2,
       unknown1b:4;
    u8 unknown2:1,
       tone_enable:1,
       tone:6;
    bbcd freq[3];
    bbcd offset[3];
};

#seekto 0x0447;
struct mem_struct vhf[99];
#seekto 0x07E6;
struct mem_struct uhf[99];
`

const ft81Size = 2968

var (
	ft81Mem = bwMust(ft8100Format)
	// identificativo: i byte da 1 a 9 della memoria (il primo cambia)
	ft81ID    = []byte{0x01, 0x01, 0x07, 0x08, 0x02, 0x01, 0x01, 0x00, 0x01}
	ft81Clone = func() *yaesuOpt {
		bl := []int{10, 32, 114, 101, 101, 97, 128, 128, 128, 128, 128}
		for k := 0; k < 208; k++ {
			bl = append(bl, 9)
		}
		return &yaesuOpt{size: ft81Size, head: 10, chunk: 1, blocks: append(bl, 1), sums: [][3]int{{0, 0x0B96, 0x0B97}},
			send: "[RPT]", recv: "[REV]", ackLast: true}
	}()
	// bande delle due metà (quelle di CHIRP: sopra i 999 MHz il driver non arriva)
	ft81Bands = [2][]band{{{110000000, 280000000}}, {{280000000, 550000000}, {750000000, 999000000}}}
)

func init() {
	genRegister(&genModel{ID: "ys-ft8100", Vendor: "Yaesu", Model: "FT-8100", RClass: "FT8100Radio", Name: "Yaesu FT-8100",
		Slots: 198, First: 1, Zones: 2, NameMax: 0,
		Powers: []genPower{{"Bassa 5 W", 5, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
		Bands:  []band{{110000000, 550000000}, {750000000, 999000000}}, NoTxOff: true, Baud: 9600, Fam: ft81Fam{},
		Notes: yaesuMobHow("[F/W]", "[RPT]", "[REV]",
			"Bibanda: 99 canali per la banda VHF (da 1 a 99) e 99 per la banda UHF (da 100 a 198: 99 + il numero che si vede sulla radio), senza nomi. "+
				"Solo il subtono in trasmissione; le frequenze si memorizzano in kHz interi (i canali a 12,5 kHz non si possono scrivere); il canale 1 di ogni banda non si può cancellare. "+
				"La potenza alta indicata è quella in VHF; in UHF è più bassa. ")})
}

func (ft81Fam) yaesu(m *genModel) *yaesuOpt { return ft81Clone }
func (ft81Fam) layout(m *genModel) *bwEl    { return ft81Mem }

// rec: canale della posizione i (da 0 a 98 VHF, da 99 a 197 UHF)
func (ft81Fam) rec(i int) *bwEl {
	if i >= 99 {
		return ft81Mem.F("uhf").I(i - 99)
	}
	return ft81Mem.F("vhf").I(i)
}

// bit: byte e maschera del bit «il canale c'è». VHF: il bit del canale n è il
// (n−1)-esimo; UHF: il (n−2)-esimo, e per il canale 1 (che non ha un bit suo)
// CHIRP finisce sul bit 7 dell'ultimo byte
func (ft81Fam) bit(i int) (*bwEl, byte) {
	if i >= 99 {
		k := i - 99 - 1
		if k < 0 {
			return ft81Mem.F("uenables").I(12), 0x80
		}
		return ft81Mem.F("uenables").I(k / 8), 1 << (k % 8)
	}
	return ft81Mem.F("venables").I(i / 8), 1 << (i % 8)
}

func (f ft81Fam) on(img []byte, i int) bool {
	e, b := f.bit(i)
	return i%99 == 0 || byte(e.Int(img))&b != 0 // il canale 1 c'è sempre
}

func (f ft81Fam) setOn(img []byte, i int, on bool) {
	e, b := f.bit(i)
	v := byte(e.Int(img))
	if on {
		v |= b
	} else {
		v &^= b
	}
	e.SetInt(img, int64(v))
}

func (f ft81Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f ft81Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
		f.setOn(img, i, true)
	}
}

func (ft81Fam) Match(m *genModel, img []byte) bool {
	return len(img) == ft81Size && bytes.Equal(img[1:10], ft81ID)
}

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft81Fam) noIdent() {}

func (ft81Fam) toneOK(t, r genTone) bool {
	return !t.Inv && r.Mode == "" && (t.Mode == "" || (t.Mode == "Tone" && yaesuOldTone(t.Hz10) >= 0))
}
func (ft81Fam) fitBySet() {}

// trySlot: posizione su cui provare un canale (vedi genTrySet): una della metà giusta
func (ft81Fam) trySlot(m *genModel, c *Chan) int {
	if c.Rx >= ft81Bands[1][0].Lo {
		return 99
	}
	return 0
}

// Locked: ogni metà della radio accetta solo le frequenze della sua banda
func (f ft81Fam) Locked(m *genModel, i int, old, want *Chan) error {
	if want == nil {
		return nil
	}
	for _, b := range ft81Bands[i/99] {
		if want.Rx >= b.Lo && want.Rx <= b.Hi {
			return nil
		}
	}
	name, lo := [2]string{"VHF", "UHF"}, [2]int{1, 100}
	h := i / 99
	return fmt.Errorf("le posizioni da %d a %d sono la metà %s della radio: %s MHz va nelle posizioni da %d a %d",
		lo[h], lo[h]+98, name[h], fmtMHz(want.Rx), lo[1-h], lo[1-h]+98)
}

func (f ft81Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return !f.toneOK(t, r) || c.Rx%1000 != 0 || c.Tx%1000 != 0
}

func (f ft81Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	tone := int(r.F("tone").Int(img))
	if tone >= len(chirpOldTones) || !f.on(img, i) {
		return nil
	}
	c := &Chan{Rx: r.F("freq").Int(img) * 1000, Scan: true}
	c.Tx = c.Rx
	off := r.F("offset").Int(img) * 1000
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - off
	case 2:
		c.Tx = c.Rx + off
	case 3:
		c.Tx = off
	}
	if r.F("tone_enable").Bool(img) {
		c.TxTone = fmtTone(chirpOldTones[tone])
	}
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	return c
}

func (f ft81Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	// come CHIRP: i dati di una posizione restano anche quando il canale è spento
	// (subtono, scostamento memorizzato, AM); se il subtono memorizzato non è
	// valido la posizione non ha dati, e valgono quelli di un canale nuovo
	freq, tone, ten, am, dup, off, pow := r.F("freq").Int(img), int64(8), int64(0), int64(0), int64(0), int64(600), int64(0)
	if k := r.F("tone").Int(img); int(k) < len(chirpOldTones) {
		tone, ten, am, dup = k, r.F("tone_enable").Int(img), r.F("am").Int(img), r.F("duplex").Int(img)
		off, pow = r.F("offset").Int(img), r.F("power").Int(img)
		if pow > 2 {
			pow = 0
		}
	}
	if c == nil {
		if i%99 == 0 {
			return fmt.Errorf("il canale %d è un canale fisso: non si può cancellare", i+m.First)
		}
		// come CHIRP: una posizione cancellata torna ai valori di un canale nuovo
		freq, tone, ten, am, dup, off, pow = 0, 8, 0, 0, 0, 600, 0
	} else {
		t, err := genToneParse(c.TxTone)
		if err != nil {
			return err
		}
		rt, err := genToneParse(c.RxTone)
		if err != nil {
			return err
		}
		switch {
		case t.Mode == "DTCS" || rt.Mode == "DTCS":
			return fmt.Errorf("la radio non ha i codici DCS")
		case rt.Mode != "":
			return fmt.Errorf("la radio non ha questa combinazione di toni")
		}
		if c.Rx%1000 != 0 || c.Rx <= 0 || c.Rx/1000 > 999999 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
		}
		freq, ten, dup = c.Rx/1000, 0, 0
		if t.Mode == "Tone" {
			if tone = yaesuOldTone(t.Hz10); tone < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
			ten = 1
		}
		switch d := c.Tx - c.Rx; {
		case d == 0:
		case d%1000 == 0 && d >= -70000000 && d <= 70000000:
			dup, off = 1, -d/1000
			if d > 0 {
				dup, off = 2, d/1000
			}
		default: // trasmissione su una frequenza separata
			if c.Tx%1000 != 0 || c.Tx <= 0 || c.Tx/1000 > 999999 {
				return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Tx))
			}
			dup, off = 3, c.Tx/1000
		}
		pow = int64(m.powerIndex(c.Power))
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	for _, k := range []string{"unknown4", "baud9600", "unknown4b", "unknown1b", "unknown2"} {
		r.F(k).SetInt(img, 0)
	}
	r.F("freq").SetInt(img, freq)
	r.F("tone").SetInt(img, tone)
	r.F("tone_enable").SetInt(img, ten)
	r.F("am").SetInt(img, am)
	r.F("duplex").SetInt(img, dup)
	r.F("offset").SetInt(img, off)
	r.F("power").SetInt(img, pow)
	f.setOn(img, i, c != nil)
	return nil // la somma di controllo si aggiorna quando si scrive nella radio (come CHIRP)
}

func (f ft81Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, err := yaesuDownload(ctx, m, port, ft81Clone, prog)
	if err == nil && !f.Match(m, img) {
		return nil, "", rErr("la radio è un altro modello (identificativo % X)", img[:5])
	}
	return img, "", err
}

func (f ft81Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	return "", yaesuUpload(ctx, m, port, ft81Clone, img, prog)
}
