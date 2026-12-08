// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// alinco_dr735t.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare bibanda Alinco DR-735T / DR-735E, con il driver di
// CHIRP. 1000 canali (0-999) da 64 byte: un byte 55 se il canale c'è, salto
// della scansione, frequenza e scostamento in Hz, verso dello scostamento
// (0 nessuno, 1 meno, 2 più), tipo di tono (0 nessuno, 1 subtono in
// trasmissione, 3 subtono e squelch, 0x0C DCS), due posizioni nell'elenco dei
// subtoni Alinco e una in quello dei codici DCS, potenza, modo (0 FM, 1 FM
// stretta, 2 AM, 3 AM stretta, 0x80 automatico), nome di 6 caratteri (cifre
// da 0x30, lettere da 0x3A, spazio 0x54). Il resto del canale (preferito,
// campanello, blocco su canale occupato, colori dello schermo) si conserva.
//
// Collegamento a 38400 baud, righe di testo che la radio rimanda indietro:
// «AL~WHO» → «DR735TN» o «DR735TE»; «AL~EEPEL» + indirizzo (numero del
// canale per 64, quattro cifre esadecimali) + «R» → 128 cifre esadecimali;
// in scrittura prima «AL~DR735J» → «OK», poi «AL~EEPEL» + indirizzo + «W» +
// 128 cifre → «OK» per ogni canale, alla fine «AL~RESET».
//
// Differenze volute rispetto a CHIRP: un canale in AM o in modo automatico
// che resta nella banda aeronautica conserva il modo (CHIRP, dove il modo non
// si sceglie, scriverebbe FM); se la radio non risponde «OK» alla richiesta
// di scrittura ci si ferma (CHIRP prosegue).

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type dr735Fam struct{}

const dr735Format = `
struct {
  u8 used;
  u8 skip;
  u8 favorite;
  u8 unknown3;
  ul32 frequency;
  ul32 shift;
  u8 shift_direction;
  u8 subtone_selection;
  u8 rx_tone_index;
  u8 tx_tone_index;
  u8 dcs_index;
  u8 unknown17;
  u8 power_index;
  u8 busy_channel_lockout;
  u8 mode;
  u8 heterodyne_mode;
  u8 unknown22;
  u8 bell;
  u8 name[6];
  u8 dcs_off;
  u8 unknown31;
  u8 standby_screen_color;
  u8 rx_screen_color;
  u8 tx_screen_color;
  u8 unknown35_to_63[29];
} memory[1000];
`

const dr735Size = 64000

var (
	dr735Mem  = bwMust(dr735Format)
	dr735Wait = time.Second
)

func init() {
	genRegister(&genModel{ID: "al-dr735t", Vendor: "Alinco", Model: "DR735T", RClass: "AlincoDR735T", Name: "Alinco DR-735T / DR-735E",
		Slots: 1000, First: 0, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 0123456789",
		Powers: []genPower{{"Alta 50 W", 50, 0}, {"Media 25 W", 25, 1}, {"Bassa 5 W", 5, 2}},
		Bands:  []band{{108000000, 174000000}, {400000000, 480000000}},
		Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, OneDCS: true, Baud: 38400, Fam: dr735Fam{},
		Notes: icmobSlots(1000, 0, 999, 6) + "Veicolare: collega il cavo di programmazione e accendi la radio. " +
			"Subtono in trasmissione, subtono e squelch oppure DCS (senza inversione). Le altre opzioni dei canali si conservano. " + chirpSimNote})
}

func (dr735Fam) layout(m *genModel) *bwEl { return dr735Mem }
func (dr735Fam) rec(i int) *bwEl          { return dr735Mem.F("memory").I(i) }

func (f dr735Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f dr735Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
	}
}

func (dr735Fam) Match(m *genModel, img []byte) bool { return len(img) == dr735Size }

// noIdent: veicolare; il saluto è diverso da quello delle altre Alinco
func (dr735Fam) noIdent() {}

// tmode: 0 nessun tono, 1 subtono in trasmissione, 3 subtono e squelch,
// 0x0C DCS; -1 se la radio non ha quella combinazione
func (dr735Fam) tmode(t, r genTone) int64 {
	switch {
	case t.Mode == "" && r.Mode == "":
		return 0
	case t.Mode == "Tone" && r.Mode == "" && icomIndex(alincoTones, t.Hz10) >= 0:
		return 1
	case t.Mode == "Tone" && r.Mode == "Tone" && t.Hz10 == r.Hz10 && icomIndex(alincoTones, t.Hz10) >= 0:
		return 3
	case t.Mode == "DTCS" && r.Mode == "DTCS" && t.Code == r.Code && !t.Inv && !r.Inv && icomIndex(dtcsCodes, t.Code) >= 0:
		return 0x0C
	}
	return -1
}

func (f dr735Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (dr735Fam) fitBySet()                  {}

func (f dr735Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return f.tmode(t, r) < 0
}

// crossband: la radio non ha la trasmissione su una frequenza separata
func (dr735Fam) crossband() bool { return true }

// dr735Air: banda aeronautica (AM)
func dr735Air(hz int64) bool { return hz >= 108000000 && hz < 136000000 }

func (f dr735Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if r.F("used").Int(img) != 0x55 {
		return nil
	}
	c := &Chan{Rx: r.F("frequency").Int(img), Scan: r.F("skip").Int(img) == 0}
	c.Tx = c.Rx
	switch r.F("shift_direction").Int(img) {
	case 1:
		c.Tx = c.Rx - r.F("shift").Int(img)
	case 2:
		c.Tx = c.Rx + r.F("shift").Int(img)
	}
	tone := func(name string) string {
		if k := int(r.F(name).Int(img)); k < len(alincoTones) {
			return fmtTone(alincoTones[k])
		}
		return ""
	}
	switch r.F("subtone_selection").Int(img) {
	case 1:
		c.TxTone = tone("rx_tone_index")
	case 3:
		c.TxTone = tone("tx_tone_index")
		c.RxTone = c.TxTone
	case 0x0C:
		if k := int(r.F("dcs_index").Int(img)); k < len(dtcsCodes) {
			c.TxTone = fmt.Sprintf("D%03dN", dtcsCodes[k])
			c.RxTone = c.TxTone
		}
	}
	c.Power = m.powerSem(int(r.F("power_index").Int(img)))
	md := r.F("mode").Int(img)
	c.Narrow = md == 1 || md == 3
	var name []byte
	for _, b := range r.F("name").Raw(img) {
		switch {
		case b >= 0x30 && b <= 0x39:
			name = append(name, b)
		case b >= 0x3A && b <= 0x53:
			name = append(name, 'A'+b-0x3A)
		case b == 0x54:
			name = append(name, ' ')
		}
	}
	c.Name = strings.TrimSpace(string(name))
	return c
}

func (f dr735Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	set := func(k string, v int64) { r.F(k).SetInt(img, v) }
	if c == nil {
		// come CHIRP: il canale si azzera; le opzioni restano dove sono
		for _, k := range []string{"frequency", "subtone_selection", "shift", "used", "power_index", "skip", "rx_tone_index", "tx_tone_index", "dcs_index", "shift_direction"} {
			set(k, 0)
		}
		set("mode", 0x80)
		r.F("name").Fill(img, 0)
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
		if t.Mode == "Tone" && icomIndex(alincoTones, t.Hz10) < 0 || rt.Mode == "Tone" && icomIndex(alincoTones, rt.Hz10) < 0 {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	d := c.Tx - c.Rx
	if c.Rx <= 0 || c.Tx <= 0 || c.Rx > 0xFFFFFFFF {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	was := r.F("used").Int(img) == 0x55
	// come CHIRP: subtoni, DCS e scostamento memorizzati di un canale che c'è già restano
	rtone, ctone, dcs, shift, mode := int64(0), int64(0), int64(0), int64(0), int64(0)
	if was {
		rtone, ctone, dcs, shift = r.F("rx_tone_index").Int(img), r.F("tx_tone_index").Int(img), r.F("dcs_index").Int(img), r.F("shift").Int(img)
		if int(rtone) >= len(alincoTones) {
			rtone = 0
		}
		if int(ctone) >= len(alincoTones) {
			ctone = 0
		}
		if int(dcs) >= len(dtcsCodes) {
			dcs = 0
		}
		// AM e modo automatico restano finché il canale è nella banda aeronautica
		if old := r.F("mode").Int(img); dr735Air(c.Rx) && (old == 2 || old == 3 || old == 0x80) {
			mode = old &^ 1
		}
	}
	if c.Narrow && mode != 0x80 {
		mode |= 1
	} else if c.Narrow {
		mode = 1
	}
	switch tmode {
	case 1:
		rtone = icomIndex(alincoTones, t.Hz10)
	case 3: // il subtono vale anche per la sola trasmissione, se poi si toglie lo squelch
		ctone = icomIndex(alincoTones, t.Hz10)
		rtone = ctone
	case 0x0C:
		dcs = icomIndex(dtcsCodes, t.Code)
	}
	dir := int64(0)
	switch {
	case d < 0:
		dir, shift = 1, -d
	case d > 0:
		dir, shift = 2, d
	}
	// da qui in poi nessun errore
	if !was {
		for _, k := range []string{"heterodyne_mode", "busy_channel_lockout", "favorite", "bell", "standby_screen_color", "rx_screen_color", "tx_screen_color"} {
			set(k, 0) // come CHIRP: opzioni di un canale nuovo
		}
	}
	set("used", 0x55)
	set("frequency", c.Rx)
	set("shift", shift)
	set("shift_direction", dir)
	set("subtone_selection", tmode)
	set("rx_tone_index", rtone)
	set("tx_tone_index", ctone)
	set("dcs_index", dcs)
	set("power_index", int64(m.powerIndex(c.Power)))
	set("mode", mode)
	skip := int64(1)
	if c.Scan {
		skip = 0
	}
	set("skip", skip)
	// come CHIRP: maiuscole, senza spazi in testa e in coda, sei caratteri
	name := []byte{0x54, 0x54, 0x54, 0x54, 0x54, 0x54}
	src := strings.ToUpper(c.Name)
	if len(src) > 6 {
		src = src[:6]
	}
	for k, ch := range []byte(strings.TrimSpace(src)) {
		switch {
		case ch >= '0' && ch <= '9':
			name[k] = ch
		case ch >= 'A' && ch <= 'Z':
			name[k] = 0x3A + ch - 'A'
		}
	}
	r.F("name").SetRaw(img, name)
	return nil
}

// dr735Cmd: invia una riga, toglie l'eco e legge n byte di risposta
func (s *rawSess) dr735Cmd(cmd string, n int) ([]byte, error) {
	if err := s.send([]byte(cmd)); err != nil {
		return nil, err
	}
	readUpTo(s.ctx, s.p, len(cmd), dr735Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	b := readUpTo(s.ctx, s.p, n, dr735Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	return b, nil
}

func (s *rawSess) dr735Who() error {
	_ = s.p.Purge()
	b, err := s.dr735Cmd("AL~WHO\r\n", 9)
	if err != nil {
		return err
	}
	switch id := strings.TrimSpace(string(b)); {
	case id == "":
		return genFail("Collegamento", rErr("la radio non risponde"))
	case id != "DR735TN" && id != "DR735TE":
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", cleanText(b), "DR735T")
	}
	return nil
}

func (f dr735Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, dr735Size, "Collegamento con la radio…")
	if err := s.dr735Who(); err != nil {
		return nil, "", err
	}
	img := make([]byte, 0, dr735Size)
	for n := 0; n < m.Slots; n++ {
		b, err := s.dr735Cmd(fmt.Sprintf("AL~EEPEL%04XR\r\n", n<<6), 130)
		if err != nil {
			return nil, "", err
		}
		var d []byte
		if len(b) == 130 {
			d, _ = hex.DecodeString(string(b[:128]))
		}
		if len(d) != 64 {
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(img), dr735Size)
		}
		img = append(img, d...)
		prog(len(img), dr735Size, "Lettura…")
	}
	prog(dr735Size, dr735Size, "Lettura completata")
	return img, "", nil
}

func (f dr735Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, dr735Size, "Collegamento con la radio…")
	if err := s.dr735Who(); err != nil {
		return "", err
	}
	if b, err := s.dr735Cmd("AL~DR735J\r\n", 4); err != nil {
		return "", err
	} else if string(b) != "OK\r\n" {
		return "", rErr("risposta inattesa della radio (%s)", cleanText(b))
	}
	for n := 0; n < m.Slots; n++ {
		b, err := s.dr735Cmd(fmt.Sprintf("AL~EEPEL%04XW%s\r\n", n<<6, strings.ToUpper(hex.EncodeToString(img[n*64:n*64+64]))), 4)
		if err != nil {
			return "", err
		}
		if string(b) != "OK\r\n" {
			return "", rErr("la radio non ha accettato il blocco 0x%04X", n<<6)
		}
		prog((n+1)*64, dr735Size, "Scrittura…")
	}
	if _, err := s.dr735Cmd("AL~RESET\r\n", 4); err != nil {
		return "", err
	}
	prog(dr735Size, dr735Size, "Scrittura completata")
	return "", nil
}
