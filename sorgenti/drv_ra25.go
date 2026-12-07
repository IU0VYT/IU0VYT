// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver: retevis_ra25.py.
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.52 (punto 5): veicolari Retevis RA25, AnyTone AT-779UV e Radioddity DB20-G,
// dal driver di CHIRP retevis_ra25.py.
//
// Collegamento a 115200 baud. «PROGRAM» → 06; 02 → 16 byte (un byte, la sigla
// di 7 caratteri, la versione di banda in BCD, «V200», tre byte). Lettura:
// 'R' e l'indirizzo (4 byte) → 'W', l'indirizzo, i dati e la somma di tutti i
// byte. Scrittura: 'W', l'indirizzo, i dati, la somma → 06. «END» → 06.
// Gli indirizzi non sono posizioni: ogni zona della radio ha i suoi (tabelle
// ra25Read e ra25Write, quelle di CHIRP); la lunghezza del blocco è scritta
// nell'indirizzo (byte alti dei 16 bit bassi). La memoria salvata è la sigla
// seguita dalle zone lette, una dopo l'altra (0x4E13 byte).
// 500 canali da 32 byte a 0x00D0; canali presenti a 0x0050, canali in
// scansione a 0x0090 (un bit per canale, dal bit basso).

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type ra25Fam struct{}

const ra25Format = `
// #seekto 0x0000;
struct{
    char    model[8];
    lbcd      mode[1];
    char    ver[4];
    u8      ri_unk[2];
    u8      ack;
} radio_info;

struct{
    bbcd    freq[4];
    bbcd     tx_offset[4];
    u8      step;
    u8          unk_mem:1,
                nc:1,
                unk_mem2:2,
                compander:1,
                channel_width:1,
                reverse:1,
                tx_off:1;
    u8          unk_mem3:3,
                talkaround:1,
                txpower:2,
                duplex:2;
    u8      specdcs;
    u16     scramhz;
    u16     decode;
    u16     encode;
    u8      scrambler;
    char    name[8];
    u8      busychannellockout;
    u8      tone_id;
    u8      sql_mode;
    u8      unk_mem4[2];
} vfo[2];

struct{
    lbit      bitfield[256];
} chans_present[2];

struct{
    lbit      bitfield[256];
} chans_scanned[2];

struct {
    bbcd    freq[4];
    bbcd     tx_offset[4];
    u8      step;
    u8          unk_mem:1,
                nc:1,
                unk_mem2:2,
                compander:1,
                channel_width:1,
                reverse:1,
                tx_off:1;
    u8          unk_mem3:3,
                talkaround:1,
                txpower:2,
                duplex:2;
    u8      specdcs;
    u16     scramhz;
    u16     decode;
    u16     encode;
    u8      scrambler;
    char    name[8];
    u8      busychannellockout;
    u8      tone_id;
    u8      sql_mode;
    u8      unk_mem4[2];
} memory[504];

struct{
    u8      dispmode;
    u8      unk_fs[7];
    u8      squelch;
    u8      scan_pause;
    u8      unk_fs1;
    u8      backlight;
    u8      unk_fs2;
    u8      vicedisp;
    u8      unk_fs3[2];
    u8          beep:1,
                alarm_off:1,
                main:1,
                unkfs4:4,
                moni_key:1;
    u8      unk_fs5;
    u8      tot;
    u8      unk_fs6[3];
    u8      dtmf_trans;
    u8      language;
    u8      tbst_freq;
    u8      vox_level;
    u8      vox_delay;
    u8      tail_elim_type;
    u8          unk_fs7:4,
                setup_inhib:1,
                unk_fs8:2,
                init_inhib:1;
    u8      unk_fs9;
    u8      dcs_tail_elim;
    u8      sql_tail_elim;
} func_settings;

struct{
    u8      m[16];
}dtmf_list[16];

struct{
    u8      interval_char;
    u8      group_code;
    u8      decoding;
    u8      pretime;
    u8      first_dig_tm;
    u8      autoreset_tm;
    u8      unk_dtmf;
    u8      self_id[3];
    u8      unk_dtmf1[3];
    u8      side_tone;
    u8      timelapse_enc;
    u8      pttid_pause;
}dtmf_menu;

struct{
    u8      unk_menu1[16];
} unk_menu1;

struct{
    u8      id[16];
} dtmf_start;

struct{
    u8      id[16];
} dtmf_end;

struct{
    u8      unk_menu2[16];
    u8      unk_menu3[16];
} unk_menu23;

struct{
    u8      id[16];
} remote_stun;

struct{
    u8      id[16];
} remote_kill;

struct{
    u8      unk_menu4[16];
    u8      emerg_menu[16];
} unk_menu4;

struct{
    u8      scanmode;
    u8      prio_chan;
    u8      revert_chan;
    u8      lookback_a;
    u8      lookback_b;
    u8      dropout_delay;
    u8      dwell;
    u8      unk_sm;
    u8      unused[8];
} scan_menu;

struct{
    char    message[16];
}startup_display;

struct{
    u8     notimpl[3107];
} notimpl;

struct{
    u8      unk_imm[16];
    char    serial_number[16];
} immut_1;

struct{
    char    prod_date[10];
    u8      unk_imm2[22];
} immut_2;
`

const (
	ra25Size    = 0x4E13
	ra25Present = 0x0050
	ra25Scanned = 0x0090
	ra25Slots   = 500
)

// zone lette (primo indirizzo, ultimo, passo) e zone scritte (in più: posizione
// nella memoria salvata): le tabelle READ_MAP e WRITE_MAP di CHIRP
var ra25Read = [][3]int{
	{0x2000, 0x2000, 1}, {0x12000, 0x12000, 1}, {0x22000, 0x22001, 1}, {0x32000, 0x32001, 1},
	{0x42000, 0x420c7, 1}, {0x52000, 0x520c7, 1}, {0x62000, 0x62067, 1}, {0x1002000, 0x1002000, 1},
	{0x2001000, 0x200100f, 1}, {0x2011000, 0x2091000, 0x10000}, {0x3001000, 0x3091000, 0x10000},
	{0x4000500, 0x400057e, 1}, {0x4010800, 0x401087e, 1}, {0x5001000, 0x500101f, 1}, {0x5012000, 0x5012000, 1},
	{0x5021000, 0x5021000, 1}, {0x6002000, 0x600200f, 1}, {0x6012000, 0x6012000, 1}, {0x6021000, 0x6021000, 1},
	{0x6032000, 0x6032006, 1}, {0x8002000, 0x8002001, 1},
}

var ra25Write = [][4]int{
	{0x2000, 0x2000, 1, 0x0010}, {0x12000, 0x12000, 1, 0x30}, {0x22000, 0x22001, 1, 0x50}, {0x32000, 0x32001, 1, 0x90},
	{0x42000, 0x420c7, 1, 0xd0}, {0x52000, 0x520c7, 1, 0x19d0}, {0x62000, 0x62067, 1, 0x32d0}, {0x1002000, 0x1002000, 1, 0x3fd0},
	{0x2001000, 0x200100f, 1, 0x3ff0}, {0x2011000, 0x2021000, 0x10000, 0x40f0}, {0x2031000, 0x2041000, 0x10000, 0x4110},
	{0x2071000, 0x2081000, 0x10000, 0x4150}, {0x3011000, 0x3021000, 0x10000, 0x4190},
}

// ra25Len: byte del blocco, scritti nell'indirizzo
func ra25Len(addr int) int { return (addr&0xF000 + addr&0x0F00) >> 8 }

// gamme in cui la radio trasmette, secondo la versione di banda (BCD a 0x08)
var ra25TxBands = map[int][]band{
	0: {{136000000, 174000001}, {400000000, 490000001}}, 1: {{144000000, 146000001}, {400000000, 490000001}},
	2: {{136000000, 174000001}, {430000000, 440000001}}, 3: {{144000000, 146000001}, {430000000, 440000001}},
	4: {{144000000, 148000001}, {430000000, 440000001}}, 5: {{136000000, 174000001}, {400000000, 438000001}},
	6: {{144000000, 148000001}, {420000000, 450000001}}, 7: {{136000000, 174000001}, {400000000, 470000001}},
	15: {{446000000, 446200001}}, 10: {{462550000, 467725001}}, 11: {{476425000, 477412501}},
}

const ra25Charset = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_abcdefghijklmnopqrstuvwxyz{|}"

type ra25Opt struct {
	ident string // sigla di 7 caratteri nella risposta della radio
}

func init() {
	mk := func(id, vendor, model, class, ident string, pw []genPower, what string) *genModel {
		return &genModel{ID: id, Vendor: vendor, Model: model, RClass: class, Name: vendor + " " + model,
			Slots: ra25Slots, First: 1, NameMax: 8, Charset: ra25Charset, Powers: pw,
			Bands:  []band{{136000000, 174000000}, {400000000, 490000000}},
			Narrow: true, HasScan: true, DCS: ra25DCS, Baud: 115200, Fam: ra25Fam{}, Opt: &ra25Opt{ident: ident},
			Notes: "Radio veicolare. 500 canali con nomi di 8 caratteri. " + what + "La radio trasmette solo nelle gamme della sua versione " +
				"(scritta nella memoria): fuori da quelle il canale diventa di sola ricezione, come in CHIRP. Compander, riduzione del rumore, " +
				"scrambler e le altre opzioni del canale si conservano. Driver di CHIRP (sperimentale)."}
	}
	genRegister(
		mk("rt-ra25", "Retevis", "RA25", "RA25UVRadio", "RA_25UV", []genPower{{"Bassa 5 W", 5, 2}, {"Media 10 W", 10, 1}, {"Alta 25 W", 25, 0}}, ""),
		mk("at-779uv", "AnyTone", "779UV", "AnyTone779UV", "AT779UV", []genPower{{"Bassa", 0, 2}, {"Media", 0, 1}, {"Alta", 0, 0}}, ""),
		mk("rd-db20g", "Radioddity", "DB20-G", "RadioddityDB20G", "AT779UV", []genPower{{"Bassa", 0, 2}, {"Media", 0, 1}, {"Alta", 0, 0}},
			"La radio si presenta come una AnyTone AT-779UV. "),
	)
}

// ra25DCS: tutti i codici ottali da 000 a 777 (512), come CHIRP
var ra25DCS = func() []int {
	var out []int
	for a := 0; a < 8; a++ {
		for b := 0; b < 8; b++ {
			for c := 0; c < 8; c++ {
				out = append(out, a*100+b*10+c)
			}
		}
	}
	return out
}()

func ra25o(m *genModel) *ra25Opt { return m.Opt.(*ra25Opt) }

func (ra25Fam) mem() *bwEl                 { return bwMust(ra25Format) }
func (f ra25Fam) layout(m *genModel) *bwEl { return f.mem() }
func (f ra25Fam) rec(i int) *bwEl          { return f.mem().F("memory").I(i) }
func (f ra25Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}
func (f ra25Fam) PutRec(m *genModel, img []byte, i int, raw []byte) { f.rec(i).SetRaw(img, raw) }
func (f ra25Fam) Match(m *genModel, img []byte) bool {
	return len(img) == ra25Size && string(img[1:8]) == ra25o(m).ident
}

func ra25Bit(img []byte, at, i int) bool { return img[at+i/8]>>(i%8)&1 == 1 }
func ra25SetBit(img []byte, at, i int, v bool) {
	if v {
		img[at+i/8] |= 1 << (i % 8)
	} else {
		img[at+i/8] &^= 1 << (i % 8)
	}
}

// txOK: la radio trasmette su questa frequenza (versione di banda a 0x08, in BCD)
func (ra25Fam) txOK(img []byte, hz int64) bool {
	mode := int(img[8]>>4)*10 + int(img[8]&0x0F)
	for _, b := range ra25TxBands[mode] {
		if hz >= b.Lo && hz <= b.Hi {
			return true
		}
	}
	return false
}

func ra25ToneDec(v int64) string {
	switch {
	case v >= 0x1000 && v < 0x1000+int64(len(at778Tones)):
		return fmtTone(at778Tones[v-0x1000])
	case v >= 0x2000 && v < 0x2000+512:
		return fmt.Sprintf("D%03dN", ra25DCS[v-0x2000])
	case v >= 0x3000 && v < 0x3000+512:
		return fmt.Sprintf("D%03dI", ra25DCS[v-0x3000])
	}
	return ""
}

func ra25ToneEnc(s string) (int64, error) {
	t, err := genToneParse(s)
	if err != nil {
		return 0, err
	}
	switch t.Mode {
	case "Tone":
		if k := icomIndex(at778Tones, t.Hz10); k >= 0 {
			return 0x1000 + k, nil
		}
	case "DTCS":
		if k := icomIndex(ra25DCS, t.Code); k >= 0 {
			if t.Inv {
				return 0x3000 + k, nil
			}
			return 0x2000 + k, nil
		}
	default:
		return 0xFFFF, nil
	}
	return 0, fmt.Errorf("tono non disponibile su questa radio")
}

func (f ra25Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !ra25Bit(img, ra25Present, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img) * 10, Scan: ra25Bit(img, ra25Scanned, i)}
	off := r.F("tx_offset").Int(img) * 10
	c.Tx = c.Rx
	switch r.F("duplex").Int(img) {
	case 2:
		c.Tx = c.Rx - off
	case 3:
		c.Tx = c.Rx + off
	}
	// come CHIRP: fuori dalle gamme di trasmissione il canale è di sola ricezione
	if r.F("tx_off").Bool(img) || !f.txOK(img, c.Rx) {
		c.TxOff, c.Tx = true, c.Rx
	}
	var nb []byte
	for _, ch := range r.F("name").Raw(img) {
		if strings.IndexByte(ra25Charset, ch) >= 0 {
			nb = append(nb, ch)
		}
	}
	c.Name = strings.TrimRight(string(nb), " ")
	c.Narrow = r.F("channel_width").Int(img) != 0
	c.Power = m.powerSem(int(r.F("txpower").Int(img)))
	c.TxTone = ra25ToneDec(r.F("encode").Int(img))
	c.RxTone = ra25ToneDec(r.F("decode").Int(img))
	return c
}

// Set scrive il canale come set_memory di CHIRP: un canale nuovo parte da zero,
// uno che c'era conserva passo, opzioni e (in simplex) lo scostamento.
func (f ra25Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		ra25SetBit(img, ra25Present, i, false)
		ra25SetBit(img, ra25Scanned, i, false)
		r.Fill(img, 0)
		return nil
	}
	enc, err := ra25ToneEnc(c.TxTone)
	if err != nil {
		return err
	}
	dec, err := ra25ToneEnc(c.RxTone)
	if err != nil {
		return err
	}
	if c.Rx%10 != 0 || c.Tx%10 != 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	if d := c.Tx - c.Rx; !c.TxOff && (d > 70000000 || d < -70000000) {
		// come CHIRP: uno spostamento oltre 70 MHz sarebbe una frequenza di
		// trasmissione separata, che questa radio non ha
		return fmt.Errorf("scostamento fuori dai limiti della radio")
	}
	was := ra25Bit(img, ra25Present, i)
	if !was {
		r.Fill(img, 0)
		r.F("step").SetInt(img, 1) // 5 kHz, come un canale nuovo di CHIRP
	}
	name := m.cleanName(c.Name)
	if len(name) > 8 {
		name = name[:8]
	}
	r.F("name").SetRaw(img, []byte(name+strings.Repeat(" ", 8-len(name))))
	ra25SetBit(img, ra25Scanned, i, c.Scan)
	ra25SetBit(img, ra25Present, i, true)
	r.F("freq").SetInt(img, c.Rx/10)
	r.F("txpower").SetInt(img, int64(m.powerIndex(c.Power)))
	if c.Narrow {
		r.F("channel_width").SetInt(img, 1)
	} else {
		r.F("channel_width").SetInt(img, 0)
	}
	r.F("encode").SetInt(img, enc)
	r.F("decode").SetInt(img, dec)
	if dec != 0xFFFF {
		r.F("sql_mode").SetInt(img, 1)
	} else {
		r.F("sql_mode").SetInt(img, 0)
	}
	switch d := c.Tx - c.Rx; {
	case c.TxOff || d == 0:
		r.F("duplex").SetInt(img, 0)
		if !was {
			// come un canale nuovo di CHIRP: 600 kHz in simplex
			r.F("tx_offset").SetInt(img, 0)
			if !c.TxOff {
				r.F("tx_offset").SetInt(img, 60000)
			}
		}
	case d < 0:
		r.F("duplex").SetInt(img, 2)
		r.F("tx_offset").SetInt(img, -d/10)
	default:
		r.F("duplex").SetInt(img, 3)
		r.F("tx_offset").SetInt(img, d/10)
	}
	r.F("tx_off").SetBool(img, c.TxOff || !f.txOK(img, c.Rx))
	return nil
}

// ---------------------------------------------------------------- protocollo

func (s *rawSess) ra25Cmd(cmd []byte, n int) ([]byte, error) {
	if err := s.send(cmd); err != nil {
		return nil, err
	}
	b := readUpTo(s.ctx, s.p, n, time.Second)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	return b, nil
}

func (s *rawSess) ra25End() { s.ra25Cmd([]byte("END"), 1) }

// ra25Enter: ingresso in programmazione e sigla (16 byte)
func (s *rawSess) ra25Enter(m *genModel) ([]byte, error) {
	s.p.Purge()
	b, err := s.ra25Cmd([]byte("PROGRAM"), 1)
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return nil, errTimeout
	}
	if b[0] != 0x06 {
		return nil, rErr("ingresso in programmazione rifiutato (% X)", b)
	}
	id, err := s.ra25Cmd([]byte{0x02}, 16)
	if err != nil {
		return nil, err
	}
	if len(id) != 16 {
		s.ra25End()
		return nil, rErr("risposta inattesa della radio (%s)", fmt.Sprintf("% X", id))
	}
	if string(id[1:8]) != ra25o(m).ident || string(id[9:13]) != "V200" {
		s.ra25End()
		return nil, rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(id[1:13]), ra25o(m).ident+" V200")
	}
	return id, nil
}

func ra25Total(read bool) int {
	n := 0
	if read {
		for _, z := range ra25Read {
			n += ((z[1]-z[0])/z[2] + 1) * ra25Len(z[1])
		}
		return n
	}
	for _, z := range ra25Write {
		n += ((z[1]-z[0])/z[2] + 1) * ra25Len(z[1])
	}
	return n
}

func (f ra25Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	total := ra25Total(true)
	prog(0, total, "Collegamento con la radio…")
	id, err := s.ra25Enter(m)
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := append(make([]byte, 0, ra25Size), id...)
	for _, z := range ra25Read {
		n := ra25Len(z[1])
		for a := z[0]; a <= z[1]; a += z[2] {
			prog(len(data)-16, total, "Lettura…")
			b, err := s.ra25Cmd([]byte{'R', byte(a >> 24), byte(a >> 16), byte(a >> 8), byte(a)}, n+6)
			if err != nil {
				return nil, "", err
			}
			if len(b) != n+6 || b[0] != 'W' {
				s.ra25End()
				return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
			}
			if at778Sum(b[:n+5]) != b[n+5] {
				s.ra25End()
				return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", a))
			}
			data = append(data, b[5:n+5]...)
		}
	}
	s.ra25End()
	prog(total, total, "Lettura completata")
	if len(data) != ra25Size {
		return nil, "", genFail("Lettura", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%d byte", len(data))))
	}
	return data, "", nil
}

func (f ra25Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	total := ra25Total(false)
	prog(0, total, "Collegamento con la radio…")
	id, err := s.ra25Enter(m)
	if err != nil {
		return "", genFail("Identificazione", err)
	}
	// come CHIRP: la versione di banda della radio deve essere quella dell'immagine
	if id[8] != img[8] {
		s.ra25End()
		return "", genFail("Scrittura", rErr("modello errato: la radio si identifica come %s (attesa %s)",
			fmt.Sprintf("versione di banda %02X", id[8]), fmt.Sprintf("versione di banda %02X", img[8])))
	}
	done := 0
	for _, z := range ra25Write {
		n := ra25Len(z[1])
		for a, k := z[0], 0; a <= z[1]; a, k = a+z[2], k+1 {
			prog(done, total, "Scrittura…")
			cmd := append([]byte{'W', byte(a >> 24), byte(a >> 16), byte(a >> 8), byte(a)}, img[z[3]+n*k:z[3]+n*(k+1)]...)
			cmd = append(cmd, at778Sum(cmd))
			b, err := s.ra25Cmd(cmd, 1)
			if err != nil {
				return "", err
			}
			if len(b) != 1 || b[0] != 0x06 {
				s.ra25End()
				return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
			}
			done += n
		}
	}
	s.ra25End()
	prog(total, total, "Scrittura completata")
	return "", nil
}

// crossband, fitBySet: vedi genAdapt (uno spostamento oltre 70 MHz non si scrive)
func (ra25Fam) crossband() bool { return true }
func (ra25Fam) fitBySet()       {}

// chirpInvalid: un canale di sola ricezione (fuori dalle gamme di trasmissione
// della versione) in CHIRP resta trasmittente, con «TX Disable» solo fra le voci
// «extra»; qui diventa di sola ricezione. Questa differenza voluta si lascia
// fuori dai confronti byte per byte con CHIRP (come per la FT-60).
func (ra25Fam) chirpInvalid(m *genModel, c *Chan) bool { return c != nil && c.TxOff }

// noIdent: veicolare, la scheda si sceglie a mano («Identifica» resta rapida)
func (ra25Fam) noIdent() {}
