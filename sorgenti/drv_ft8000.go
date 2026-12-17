// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft8000r.py (4.64).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.64 (punto 5): veicolare bibanda Yaesu FT-8000R, con il driver di CHIRP.
// 50 canali per il lato sinistro (VHF) e 50 per il lato destro (UHF), qui in una
// lista sola: da 1 a 50 il sinistro, da 51 a 100 il destro (50 + il numero che
// si vede sulla radio). Senza nomi, senza codici DCS, 39 subtoni; il subtono in
// ricezione vuole la scheda opzionale FTS-22.
//
// La frequenza è in centinaia di Hz. Un canale cancellato è «nascosto» (bit
// masked) e porta la frequenza di riposo del suo lato (145 e 433 MHz). Lo
// schermo della radio usa una copia a parte del canale selezionato («working»):
// quando si scrive proprio quel canale si aggiorna anche la copia, come CHIRP.
//
// Copia: 1860 byte a 9600 baud con due bit di stop, senza conferme. In lettura
// la radio manda tutto di seguito (a volte dopo i due byte 00 FC); in scrittura
// un byte alla volta, ognuno dopo che è tornato indietro lungo il cavo, e alla
// fine un 06. L'ultimo byte è la somma di controllo.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type ft8kFam struct{}

const ft8000Format = `
struct channel {
  u8 masked:1,
     skip:1,
     duplex:2,
     tx_step:2,
     rx_step:2;
  u8 tone_mode:2,
     tone:6;
  u24 freq;
  u24 offset;
  u8 power:2,
     unknown1:3,
     bell:1,
     am:1,
     unknown2:1;
};
struct controls {
  u8 unknown1:3,
     scan:1,
     unknown2:2,
     ars:1,
     search:1;
};
struct autodial {
  u8 count;
  u8 digits[16];
};
struct band_state {
  u8 memory_mode:1,
     memory_tune:1,
     home_mode:1,
     unknown2:5;
  u8 unknown3;
  struct controls control;
  u8 unknown4[3];
  struct channel working;
  struct channel vfo;
  struct channel home;
  u8 current_memory;
  u8 unknown5[6];
  struct autodial dtmf;
  u8 unknown6[33];
  u8 rf_sql;
  u8 unknown7[4];
};
u8 header[5];
#seekto 0x000B;
struct {
  u8 panel_lock:1,
     key_beep:1,
     unknown1:1,
     same_band:1,
     unknown2:1,
     vhf_pair:1,
     sub_off:1,
     unknown3:1;
  u8 unknown4:4,
     dtmf_beep:1,
     unknown5:1,
     sub_voltmeter:1,
     dtmf_speed:1;
  u16 tot;
  u8 dimmer;
  u8 unknown6:4,
     ibd:1,
     ptt_lock:1,
     unknown7:1,
     sub_mute:1;
  u8 mute_timeout;
  u8 apo;
  u8 volts_offset;
} settings;
#seekto 0x001B;
struct band_state right;
struct band_state right_saved;
#seekto 0x011B;
struct band_state left;
struct band_state left_saved;
#seekto 0x021F;
struct channel right_memory[50];
struct channel right_pms[4];
#seekto 0x0409;
struct channel left_memory[50];
struct channel left_pms[4];
#seekto 0x0743;
u8 checksum;
`

const ft8kSize = 1860

var (
	ft8kMem  = bwMust(ft8000Format)
	ft8kHead = []byte{0x00, 0x01, 0x26, 0x21, 0x00}
	// lato 0 = sinistro (VHF), lato 1 = destro (UHF)
	ft8kSide  = [2]string{"left", "right"}
	ft8kRest  = [2]int64{145000000, 433000000} // frequenza di riposo di un canale cancellato
	ft8kBands = [2][]band{{{110000000, 280000000}}, {{280000000, 550000000}, {750000000, 1000000000}}}
	// attese della scrittura (come CHIRP): prima del primo byte e del 06 finale, e fra un byte e l'altro
	ft8kGap = [2]time.Duration{150 * time.Millisecond, 10 * time.Millisecond}
)

func init() {
	genRegister(&genModel{ID: "ys-ft8000", Vendor: "Yaesu", Model: "FT-8000R", RClass: "FT8000RRadio", Name: "Yaesu FT-8000R",
		Slots: 100, First: 1, Zones: 2, NameMax: 0, HasScan: true,
		Powers: []genPower{{"Alta 50 W", 50, 0}, {"Media 10 W", 10, 1}, {"Bassa 5 W", 5, 2}},
		Bands:  []band{{110000000, 550000000}, {750000000, 1000000000}}, NoTxOff: true, Baud: 9600, Fam: ft8kFam{},
		Notes: yaesuMobHow("[F/W]", "[RPT]", "[REV]",
			"Bibanda: 50 canali per il lato sinistro (VHF, da 1 a 50) e 50 per il lato destro (UHF, da 51 a 100: 50 + il numero che si vede sulla radio), senza nomi. "+
				"Il subtono in ricezione vuole la scheda opzionale FTS-22. "+
				"La potenza alta indicata è quella in VHF; in UHF è più bassa. ")})
}

func (ft8kFam) layout(m *genModel) *bwEl { return ft8kMem }

// rec: canale della posizione i (da 0 a 49 lato sinistro, da 50 a 99 lato destro)
func (ft8kFam) rec(i int) *bwEl { return ft8kMem.F(ft8kSide[i/50] + "_memory").I(i % 50) }

// ft8kStep: codice del passo di una frequenza (frequency_code di CHIRP)
func ft8kStep(f int64) int64 {
	switch {
	case f < 280000000 && f%5000 == 0:
		return 0
	case f%6250 == 0:
		return 1
	case f >= 280000000 && f%10000 == 0:
		return 0
	}
	return 1
}

// ft8kFreq: frequenza in Hz di un valore memorizzato; la radio tronca i canali
// a 12,5 kHz (…2,0 e …7,0 kHz valgono …2,5 e …7,5)
func ft8kFreq(raw int64) int64 {
	f := raw * 100
	if r := f % 10000; r == 2000 || r == 7000 {
		f += 500
	}
	return f
}

func (f ft8kFam) used(img []byte, i int) bool {
	r := f.rec(i)
	rx := r.F("freq").Int(img) * 100
	return rx != 0 && (!r.F("masked").Bool(img) || rx != ft8kRest[i/50])
}

func ft8kSum(img []byte) byte {
	var s byte
	for _, c := range img[5 : ft8kSize-1] {
		s += c
	}
	return s ^ 0xA5
}

// afterSettings: dopo una modifica alle impostazioni si aggiorna la somma di
// controllo (come CHIRP), così il file salvato si apre anche con CHIRP
func (ft8kFam) afterSettings(img []byte) {
	if len(img) == ft8kSize {
		img[ft8kSize-1] = ft8kSum(img)
	}
}

func (ft8kFam) Match(m *genModel, img []byte) bool {
	return len(img) == ft8kSize && bytes.Equal(img[:5], ft8kHead)
}

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft8kFam) noIdent() {}

func ft8kTone(hz10 int) int64 { return int64(yaesuOldTone(hz10)) }

func (ft8kFam) toneOK(t, r genTone) bool {
	if t.Inv || t.Mode == "DTCS" || r.Mode == "DTCS" {
		return false
	}
	switch {
	case t.Mode == "" && r.Mode == "":
		return true
	case t.Mode == "Tone" && (r.Mode == "" || (r.Mode == "Tone" && r.Hz10 == t.Hz10)):
		return ft8kTone(t.Hz10) >= 0
	}
	return false
}
func (ft8kFam) fitBySet() {}

// trySlot: posizione su cui provare un canale (vedi genTrySet): una del lato giusto
func (ft8kFam) trySlot(m *genModel, c *Chan) int {
	if c.Rx >= ft8kBands[1][0].Lo {
		return 50
	}
	return 0
}

// Locked: ogni lato della radio accetta solo le frequenze della sua banda
func (f ft8kFam) Locked(m *genModel, i int, old, want *Chan) error {
	if want == nil {
		return nil
	}
	for _, b := range ft8kBands[i/50] {
		if want.Rx >= b.Lo && want.Rx <= b.Hi {
			return nil
		}
	}
	name, lo := [2]string{"VHF", "UHF"}, [2]int{1, 51}
	h := i / 50
	return fmt.Errorf("le posizioni da %d a %d sono la metà %s della radio: %s MHz va nelle posizioni da %d a %d",
		lo[h], lo[h]+49, name[h], fmtMHz(want.Rx), lo[1-h], lo[1-h]+49)
}

func (f ft8kFam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return !f.toneOK(t, r) || c.Rx%2500 != 0 || c.Tx%2500 != 0
}

func (f ft8kFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f ft8kFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
		img[ft8kSize-1] = ft8kSum(img)
	}
}

func (f ft8kFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: ft8kFreq(r.F("freq").Int(img)), Scan: !r.F("skip").Bool(img)}
	c.Tx = c.Rx
	off := r.F("offset").Int(img)
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx + off*100
	case 2:
		c.Tx = c.Rx - off*100
	case 3:
		c.Tx = ft8kFreq(off)
	}
	if k := int(r.F("tone").Int(img)); k < len(chirpOldTones) {
		switch r.F("tone_mode").Int(img) {
		case 1:
			c.TxTone = fmtTone(chirpOldTones[k])
		case 3:
			c.TxTone = fmtTone(chirpOldTones[k])
			c.RxTone = c.TxTone
		}
	}
	p := int(r.F("power").Int(img))
	if p > 2 {
		p = 0
	}
	c.Power = m.powerSem(p)
	return c
}

// working: copie «working» da aggiornare quando si scrive il canale numero n (da
// 1 a 50) del lato h: quelle dei ricevitori che in questo momento mostrano
// proprio quel canale (_working_records di CHIRP)
func (f ft8kFam) working(img []byte, h, n int) []*bwEl {
	set := ft8kMem.F("settings")
	inactive := -1 // lato messo da parte quando i due ricevitori sono sulla stessa banda
	if set.F("same_band").Bool(img) {
		inactive = 0
		if set.F("vhf_pair").Bool(img) {
			inactive = 1
		}
	}
	var states []*bwEl
	switch {
	case h == inactive:
		states = []*bwEl{ft8kMem.F(ft8kSide[h] + "_saved"), ft8kMem.F(ft8kSide[1-h] + "_saved")}
	case inactive >= 0:
		states = []*bwEl{ft8kMem.F("left"), ft8kMem.F("right")}
	default:
		states = []*bwEl{ft8kMem.F(ft8kSide[h])}
	}
	var out []*bwEl
	for _, s := range states {
		if s.F("memory_tune").Bool(img) || s.F("home_mode").Bool(img) || !s.F("memory_mode").Bool(img) {
			continue
		}
		if int(s.F("current_memory").Int(img))+1 == n {
			out = append(out, s.F("working"))
		}
	}
	return out
}

func (f ft8kFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	h := i / 50
	if c == nil {
		r.F("masked").SetInt(img, 1)
		r.F("freq").SetInt(img, ft8kRest[h]/100)
		img[ft8kSize-1] = ft8kSum(img)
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
	if t.Mode == "DTCS" || rt.Mode == "DTCS" {
		return fmt.Errorf("la radio non ha i codici DCS")
	}
	if !f.toneOK(t, rt) {
		if t.Mode == "Tone" && (rt.Mode == "" || rt.Hz10 == t.Hz10) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr%2500 != 0 || fr/100 > 0xFFFFFF {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	// come CHIRP: di una posizione in uso restano il subtono memorizzato, lo
	// scostamento memorizzato, «nascosto» e il campanello; una posizione vuota
	// parte dai valori di un canale nuovo (88,5 Hz, 600 kHz)
	used := f.used(img, i)
	tone, off, masked, bell, am := int64(8), int64(6000), int64(0), int64(0), int64(0)
	if used {
		if k := r.F("tone").Int(img); int(k) < len(chirpOldTones) {
			tone = k
		}
		off = r.F("offset").Int(img)
		if r.F("duplex").Int(img) == 3 {
			off = ft8kFreq(off) / 100
		}
		masked, bell = r.F("masked").Int(img), r.F("bell").Int(img)
		// l'AM resta solo se il canale resta nella banda aeronautica
		if c.Rx < 137000000 {
			am = r.F("am").Int(img)
		}
	}
	var dup, tm int64
	switch d := c.Tx - c.Rx; {
	case d == 0:
	case d >= -70000000 && d <= 70000000:
		dup, off = 1, d/100
		if d < 0 {
			dup, off = 2, -d/100
		}
	default: // trasmissione su una frequenza separata
		dup, off = 3, c.Tx/100
	}
	if t.Mode == "Tone" {
		tone, tm = ft8kTone(t.Hz10), 1
		if rt.Mode == "Tone" {
			tm = 3
		}
	}
	if tm != 3 {
		bell = 0
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	r.F("freq").SetInt(img, c.Rx/100)
	r.F("offset").SetInt(img, off)
	r.F("duplex").SetInt(img, dup)
	r.F("rx_step").SetInt(img, ft8kStep(c.Rx))
	r.F("tx_step").SetInt(img, ft8kStep(c.Tx))
	r.F("am").SetInt(img, am)
	r.F("tone_mode").SetInt(img, tm)
	r.F("tone").SetInt(img, tone)
	r.F("skip").SetBool(img, !c.Scan)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("masked").SetInt(img, masked)
	r.F("bell").SetInt(img, bell)
	for _, w := range f.working(img, h, i%50+1) {
		w.SetRaw(img, r.Raw(img))
	}
	img[ft8kSize-1] = ft8kSum(img)
	return nil
}

func ft8kOpen(ctx context.Context, m *genModel, port string) (*rawSess, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	if err := setTwoStopBits(s.p); err != nil {
		s.p.Close()
		return nil, err
	}
	return s, nil
}

func (f ft8kFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := ft8kOpen(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ft8kSize, "In attesa della radio: avvia l'invio sulla radio…")
	var data []byte
	for try := 0; try < 60 && len(data) < 5; try++ {
		b := readUpTo(ctx, s.p, 5-len(data), time.Second)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) == 0 && len(data) > 0 {
			break
		}
		data = append(data, b...)
	}
	if len(data) == 0 {
		return nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "[RPT]"))
	}
	// alcune radio mandano prima i due byte 00 FC
	if len(data) == 5 && data[0] == 0x00 && data[1] == 0xFC {
		data = append(data[2:], readUpTo(ctx, s.p, 2, 3*time.Second)...)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
	}
	if len(data) < 5 {
		return nil, "", rErr("risposta della radio non valida (% X)", data)
	}
	if !bytes.Equal(data, ft8kHead) {
		return nil, "", rErr("la radio è un altro modello (identificativo % X)", data[:5])
	}
	for len(data) < ft8kSize {
		n := ft8kSize - len(data)
		if n > 64 {
			n = 64
		}
		b := readUpTo(ctx, s.p, n, 3*time.Second)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		data = append(data, b...)
		if len(b) < n {
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(data), ft8kSize)
		}
		prog(len(data), ft8kSize, "Lettura…")
	}
	if data[ft8kSize-1] != ft8kSum(data) {
		return nil, "", rErr("somma di controllo errata: ripeti la lettura")
	}
	prog(ft8kSize, ft8kSize, "Lettura completata")
	return data, "", nil
}

// ft8kPut: un byte, poi il suo ritorno lungo il cavo; se non torna uguale ci si ferma
func ft8kPut(ctx context.Context, s *rawSess, c byte, first bool) error {
	if err := s.send([]byte{c}); err != nil {
		return err
	}
	b := readUpTo(ctx, s.p, 1, 3*time.Second)
	if ctx.Err() != nil {
		return errCancelled
	}
	if len(b) == 0 {
		if first {
			return genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "[REV]"))
		}
		return rErr("la radio non rimanda indietro i dati: la scrittura si è fermata")
	}
	if b[0] != c {
		return rErr("risposta inattesa della radio (%02X) durante la scrittura", b[0])
	}
	return nil
}

func (f ft8kFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	img = append([]byte{}, img...)
	img[ft8kSize-1] = ft8kSum(img)
	s, err := ft8kOpen(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ft8kSize, "Collegamento con la radio…")
	for k, c := range img {
		gap := ft8kGap[1]
		if k == 0 {
			gap = ft8kGap[0]
		}
		if err := s.sleep(gap); err != nil {
			return "", err
		}
		if err := ft8kPut(ctx, s, c, k == 0); err != nil {
			return "", err
		}
		if k%16 == 0 {
			prog(k+1, ft8kSize, "Scrittura…")
		}
	}
	if err := s.sleep(ft8kGap[0]); err != nil {
		return "", err
	}
	if err := ft8kPut(ctx, s, 0x06, false); err != nil {
		return "", err
	}
	prog(ft8kSize, ft8kSize, "Scrittura completata")
	return "", nil
}
