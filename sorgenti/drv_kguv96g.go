// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// kguv96g.py e kg935g.py (4.58).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.58: palmare GMRS Wouxun KG-UV96G, con il driver di CHIRP. Memoria di
// 0x3800 byte: 400 canali (1-400) da 16 byte a 0x05E0, nomi di 12 caratteri
// a 0x1F00, un byte «in uso» per canale a 0x3200 (0x9E; 0 = vuoto).
// Pacchetti della famiglia KG-935G (primo byte 7C, dati cifrati): la radio
// si riconosce leggendo il blocco di fabbrica a 0x0340 (modello «T3»); si
// legge tutta la memoria a blocchi di 64 byte e si scrivono solo le otto
// zone del driver di CHIRP (impostazioni, VFO, canali, nomi, byte «in uso»,
// radio FM, codici e nomi di chiamata). Ogni pacchetto si ripete fino a otto
// volte se la risposta manca o non è quella attesa.
// In più di CHIRP: un canale AM resta AM finché la sua frequenza resta nella
// banda aerea (CHIRP ha il modo «AM» fra i modi del canale).

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

const kg96Format = `
#seekto 0x0340;
struct {
  char brand[12];
  char area[12];
  char city[12];
  char factory_no[8];
  char date[10];
  char model[16];
  char firmware[16];
  u8 voice_lang[3];
  u8 step_2k5;
  u8 band_set[2];
  ul32 rx_limits[4];
} factory;

#seekto 0x0420;
struct {
  u8 menu_avail;
  u8 battery_save;
  u8 roger;
  u8 tot;
  u8 toa;
  u8 vox;
  u8 vox_delay;
  u8 language;
  u8 voice;
  u8 beep;
  u8 scan_mode;
  u8 backlight;
  u8 brightness;
  u8 brightness_stby;
  u8 led_stby;
  u8 ponmsg;
  u8 ptt_id;
  u8 ptt_id_delay;
  u8 sidetone;
  u8 dtmf_tx_time;
  u8 dtmf_interval;
  u8 ring_time;
  u8 alert;
  u8 auto_lock;
  u8 lock_mode;
  ul16 pri_ch;
  u8 pri_scan;
  u8 scan_det;
  u8 sc_qt;
  u8 rpt_tone;
  u8 theme;
  u8 second;
  u8 wx_mode;
  u8 wx_alert;
  u8 wx_alert_type;
  ul16 theme_colors[16];
  u8 mode_switch_code[6];
  u8 init_code[6];
  u8 work_mode[2];
  ul16 work_ch[2];
  ul16 wx_ch;
  u8 work_mode_a_temp;
  u8 step[2];
  u8 squelch[2];
  u8 ptt2;
  u8 pf1_short;
  u8 pf1_long;
  u8 pf2_short;
  u8 pf2_long;
  u8 pf3_short;
  u8 pf3_long;
  u8 ani[6];
  u8 scc[6];
  u8 call_code[6];
  ul16 fm_freq;
  u8 tdr;
  u8 band_local;
  u8 kbd_lock;
  char startup_msg[20];
  char area_msg[20];
  u8 bluetooth;
} settings;

#seekto 0x0540;
struct {
  ul32 freq;
  ul32 offset;
  ul16 rxtone;
  ul16 txtone;
  u8 scramble:4,
     am:2,
     power:2;
  u8 unknown7:1,
     shift:2,
     bcl:1,
     compander:1,
     mute_mode:2,
     wide:1;
  u8 call_group;
  u8 unknown15;
} vfo[2];

#seekto 0x05E0;
struct {
  ul32 rxfreq;
  ul32 txfreq;
  ul16 rxtone;
  ul16 txtone;
  u8 scramble:4,
     am:2,
     power:2;
  u8 unknown7:1,
     unknown6:1,
     scan_add:1,
     bcl:1,
     compander:1,
     mute_mode:2,
     wide:1;
  u8 call_group;
  u8 unknown15;
} memory[401];

#seekto 0x1F00;
struct {
  char name[12];
} names[401];

#seekto 0x3200;
u8 valid[401];

#seekto 0x3400;
struct {
  u8 digits[6];
} call_codes[21];

#seekto 0x3500;
struct {
  char name[8];
} call_names[21];

#seekto 0x3700;
ul16 fm_presets[20];
`

const (
	kg96Size  = 0x3800
	kg96Slots = 400
	kg96Valid = 0x9E
	kg96Fact  = 0x0340 // blocco di fabbrica, 224 byte; il modello è a +54
)

var (
	kg96Mem = bwMust(kg96Format)
	kg96Opt = &wx8Opt{start: 0x7C, enc: true, model: "T3", tBase: 0x4000, tPol: 0x2000}
	// zone scritte: indirizzo e lunghezza
	kg96Write = [][2]int{{0x0420, 192}, {0x0540, 32}, {0x05E0, 6416}, {0x1F00, 4812}, {0x3200, 401}, {0x3700, 40}, {0x3400, 126}, {0x3500, 252}}
	kg96DCS   = kg96Codes()
)

// kg96Codes: i codici DCS di CHIRP più il 645, in ordine
func kg96Codes() []int {
	var out []int
	for _, c := range dtcsCodes {
		if len(out) > 0 && out[len(out)-1] < 645 && c > 645 {
			out = append(out, 645)
		}
		out = append(out, c)
	}
	return out
}

type kg96Fam struct{}

func init() {
	genRegister(&genModel{ID: "wx-kguv96g", Vendor: "Wouxun", Model: "KG-UV96G", RClass: "KGUV96GRadio", Name: "Wouxun KG-UV96G",
		Slots: kg96Slots, First: 1, NameMax: 12, Powers: []genPower{{"Bassa 1 W", 1, 2}, {"Alta 5 W", 5, 0}},
		Bands: []band{{108000000, 175000000}, {400000000, 480000000}}, Narrow: true, HasScan: true, DCS: kg96DCS, Baud: 9600, Fam: kg96Fam{},
		Notes: "400 canali con nomi di 12 caratteri. Trasmette solo sulle frequenze GMRS; un canale AM della banda aerea resta AM. " +
			"Collega il cavo alla radio spenta, poi accendila. " + chirpExpNote})
}

func (kg96Fam) layout(m *genModel) *bwEl { return kg96Mem }
func (kg96Fam) recs(i int) (r, n *bwEl) {
	return kg96Mem.F("memory").I(i + 1), kg96Mem.F("names").I(i + 1).F("name")
}

func (f kg96Fam) Rec(m *genModel, img []byte, i int) []byte {
	r, n := f.recs(i)
	return append(append(append([]byte{}, r.Raw(img)...), n.Raw(img)...), img[0x3200+i+1])
}

func (f kg96Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 29 {
		return
	}
	r, n := f.recs(i)
	r.SetRaw(img, raw[:16])
	n.SetRaw(img, raw[16:28])
	img[0x3200+i+1] = raw[28]
}

func (kg96Fam) Match(m *genModel, img []byte) bool {
	return len(img) == kg96Size && bytes.Equal(img[kg96Fact+54:kg96Fact+57], []byte("T3\x00"))
}

func (kg96Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "DTCS" && icomIndex(kg96DCS, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (kg96Fam) fitBySet() {}

// identLast: in «Identifica» si prova dopo gli altri (la radio si riconosce leggendo il blocco di fabbrica)
func (kg96Fam) identLast() {}

// kg96Name: fino al primo zero, senza 0xFF e spazi in coda
func kg96Name(raw []byte) string {
	if k := bytes.IndexByte(raw, 0); k >= 0 {
		raw = raw[:k]
	}
	return strings.TrimRight(strings.TrimRight(pyName(raw, false), "\xFF"), " ")
}

func kg96Air(hz int64) bool { return hz >= 108000000 && hz < 137000000 }

func (f kg96Fam) Get(m *genModel, img []byte, i int) *Chan {
	if img[0x3200+i+1] == 0 {
		return nil
	}
	r, n := f.recs(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Scan: r.F("scan_add").Bool(img), Narrow: !r.F("wide").Bool(img), Name: kg96Name(n.Raw(img))}
	c.Tx = c.Rx
	if tx := r.F("txfreq").Int(img); tx == 0 || tx == 0xFFFFFFFF {
		c.TxOff = true
	} else {
		c.Tx = tx * 10
	}
	c.TxTone = wx8ToneDec(r.F("txtone").Int(img), kg96Opt.tBase, kg96Opt.tPol)
	c.RxTone = wx8ToneDec(r.F("rxtone").Int(img), kg96Opt.tBase, kg96Opt.tPol)
	if r.F("power").Int(img) == 0 {
		c.Power = 2
	}
	if r.F("am").Int(img) != 0 {
		c.Narrow = false
	}
	return c
}

// Set come set_memory di CHIRP: un canale nuovo parte da zero con il gruppo
// di chiamata 1; di un canale già scritto restano le voci «extra» (blocco del
// canale occupato, compander, scrambler, modo di silenziamento, gruppo di
// chiamata), ricondotte ai valori ammessi come fa CHIRP
func (f kg96Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n := f.recs(i)
	valid := &img[0x3200+i+1]
	if c == nil {
		r.Fill(img, 0)
		n.Fill(img, 0)
		*valid = 0
		return nil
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
	if c.Rx <= 0 || c.Rx/10 >= 0xFFFFFFFF || !c.TxOff && (c.Tx <= 0 || c.Tx/10 >= 0xFFFFFFFF) {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	name := strings.TrimRight(m.cleanName(c.Name), " ")
	if len(name) > 12 {
		name = name[:12]
	}
	if *valid == 0 {
		r.Fill(img, 0)
		n.Fill(img, 0)
		r.F("call_group").SetInt(img, 1)
	}
	*valid = kg96Valid
	wasAM := r.F("am").Int(img)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	if kg96Name(n.Raw(img)) != name {
		n.SetRaw(img, append([]byte(name), make([]byte, 12-len(name))...))
	}
	r.F("txtone").SetInt(img, wx8ToneEnc(tt, kg96Opt.tBase, kg96Opt.tPol, 0))
	r.F("rxtone").SetInt(img, wx8ToneEnc(rt, kg96Opt.tBase, kg96Opt.tPol, 0))
	r.F("scan_add").SetBool(img, c.Scan)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	if v := r.F("scramble"); v.Int(img) > 8 {
		v.SetInt(img, 0)
	}
	if v := r.F("mute_mode"); v.Int(img) > 2 {
		v.SetInt(img, 0)
	}
	if v := r.F("call_group"); v.Int(img) > 20 {
		v.SetInt(img, 1)
	}
	if wasAM != 0 && kg96Air(c.Rx) {
		// canale AM della banda aerea: resta AM (1 = solo in ricezione, 2 = anche in trasmissione)
		if wasAM > 2 {
			r.F("am").SetInt(img, 2)
		}
		return nil
	}
	r.F("am").SetInt(img, 0)
	r.F("wide").SetBool(img, !c.Narrow)
	return nil
}

// kg96Do: un pacchetto e la sua risposta (che comincia con l'indirizzo), fino
// a otto volte; want = lunghezza dei dati attesi (-1 = qualsiasi)
func (s *rawSess) kg96Do(cmd byte, payload []byte, addr, want int) ([]byte, error) {
	var last error
	for k := 0; k < 8; k++ {
		if err := s.wx8Write(kg96Opt, cmd, payload); err != nil {
			return nil, err
		}
		b, ok, err := s.wx8Read(kg96Opt)
		switch {
		case err == errCancelled:
			return nil, err
		case err != nil:
			last = err
			_ = s.p.Purge()
			continue
		case !ok || len(b) < 2 || int(b[0])<<8|int(b[1]) != addr:
			last = rErr("risposta inattesa della radio")
			_ = s.p.Purge()
			continue
		case want >= 0 && len(b)-2 != want:
			last = rErr("lettura del blocco 0x%04X incompleta", addr)
			continue
		}
		return b[2:], nil
	}
	return nil, last
}

func (s *rawSess) kg96Read(a, n int) ([]byte, error) {
	return s.kg96Do(wx8CmdRd, []byte{byte(a >> 8), byte(a), byte(n)}, a, n)
}

// kg96Ident: il blocco di fabbrica deve dire «T3»
func (s *rawSess) kg96Ident(m *genModel) error {
	_ = s.p.Purge()
	var blk []byte
	for off := 0; off < 224; off += 64 {
		b, err := s.kg96Read(kg96Fact+off, min(64, 224-off))
		if err != nil {
			return err
		}
		blk = append(blk, b...)
	}
	id := blk[54:70]
	if k := bytes.IndexByte(id, 0); k >= 0 {
		id = id[:k]
	}
	if string(id) != kg96Opt.model {
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(id), m.Name)
	}
	return nil
}

func (s *rawSess) kg96End() { _ = s.wx8Write(kg96Opt, wx8CmdEnd, nil) }

func (f kg96Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, kg96Size, "Collegamento con la radio…")
	defer s.kg96End()
	if err := s.kg96Ident(m); err != nil {
		if err == errCancelled {
			return nil, "", err
		}
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, kg96Size)
	for a := 0; a < kg96Size; a += 64 {
		prog(a, kg96Size, "Lettura…")
		b, err := s.kg96Read(a, 64)
		if err != nil {
			if err == errCancelled {
				return nil, "", err
			}
			return nil, "", genFail("Lettura", err)
		}
		data = append(data, b...)
	}
	prog(kg96Size, kg96Size, "Lettura completata")
	return data, "", nil
}

func (f kg96Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != kg96Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	total := 0
	for _, z := range kg96Write {
		total += z[1]
	}
	prog(0, total, "Collegamento con la radio…")
	defer s.kg96End()
	if err := s.kg96Ident(m); err != nil {
		if err == errCancelled {
			return "", err
		}
		return "", genFail("Identificazione", err)
	}
	done := 0
	for _, z := range kg96Write {
		for off := 0; off < z[1]; off += 64 {
			a, n := z[0]+off, min(64, z[1]-off)
			prog(done, total, "Scrittura…")
			if _, err := s.kg96Do(wx8CmdWr, append([]byte{byte(a >> 8), byte(a)}, img[a:a+n]...), a, -1); err != nil {
				if err == errCancelled {
					return "", err
				}
				return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
			}
			done += n
		}
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
