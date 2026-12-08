// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// vgc.py (4.57).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.57 (punto 5): veicolare BTECH UV-50X3 (famiglia «VGC»), con il driver di
// CHIRP. Due lati (sinistro e destro) con 500 canali l'uno (0-499), qui in una
// lista sola: 0-499 il lato sinistro, 500-999 il destro. Memoria di 0x8000
// byte: canali da 16 byte a 0x0000 e 0x2000, nomi (6 caratteri + 2 byte) a
// 0x4000 e 0x5000, un bit per canale «in uso» a 0x6000 / 0x6080 e «in
// scansione» a 0x6040 / 0x60C0, sigla del modello a 0x6140.
// Collegamento a 115200 baud, senza eco: «V66LINK» → «VGC6600MD»; blocchi da
// 64 byte: 'R' indirizzo(2) 40 → 'W' indirizzo(2) 40 + dati; 'W' indirizzo(2)
// 40 + dati → 06; fine: 'E'. Si leggono 0x8000 byte, se ne scrivono 0x7000.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type vgcFam struct{}

const vgcFormat = `
struct mem {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  lbcd rxtone[2];
  lbcd txtone[2];
  u8 unknown0:2,
     txp:2,
     wn:2,
     unknown1:1,
     bcl:1;
  u8 unknown2:2,
     revert:1,
     dname:1,
     unknown3:4;
  u8 unknown4[2];
};

struct nam {
  char name[6];
  u8 unknown1[2];
};

#seekto 0x0000;
struct mem left_memory[500];

#seekto 0x2000;
struct mem right_memory[500];

#seekto 0x4000;
struct nam left_names[500];

#seekto 0x5000;
struct nam right_names[500];

#seekto 0x6000;
u8 left_usedflags[64];

#seekto 0x6040;
u8 left_scanflags[64];

#seekto 0x6080;
u8 right_usedflags[64];

#seekto 0x60C0;
u8 right_scanflags[64];

#seekto 0x6160;
struct {
  char line32[32];
} embedded_msg;

#seekto 0x6180;
struct {
  u8  sbmute:2,        // sub band mute
      unknown1:1,
      workmodb:1,      // work mode (right side)
      dw:1,            // dual watch
      audio:1,         // audio output mode (stereo/mono)
      unknown2:1,
      workmoda:1;      // work mode (left side)
  u8  scansb:1,        // scan stop beep
      aftone:3,        // af tone control
      scand:1,         // scan direction
      scanr:3;         // scan resume
  u8  rxexp:1,         // rx expansion
      ptt:1,           // ptt mode
      display:1,       // display select (frequency/clock)
      omode:1,         // operation mode
      beep:2,          // beep volume
      spkr:2;          // speaker
  u8  cpuclk:1,        // operating mode(cpu clock)
      fkey:3,          // fkey function
      mrscan:1,        // memory scan type
      color:3;         // lcd backlight color
  u8  vox:2,           // vox
      voxs:3,          // vox sensitivity
      mgain:3;         // mic gain
  u8  wbandb:4,        // work band (right side)
      wbanda:4;        // work band (left side)
  u8  sqlb:4,          // squelch level (right side)
      sqla:4;          // squelch level (left side)
  u8  apo:4,           // auto power off
      ars:1,           // automatic repeater shift
      tot:3;           // time out timer
  u8  stepb:4,         // auto step (right side)
      stepa:4;         // auto step (left side)
  u8  rxcoverm:1,      // rx coverage-memory
      lcdc:3,          // lcd contrast
      rxcoverv:1,      // rx coverage-vfo
      lcdb:3;          // lcd brightness
  u8  smode:1,         // smart function mode
      timefmt:1,       // time format
      datefmt:2,       // date format
      timesig:1,       // time signal
      keyb:3;          // key/led brightness
  u8  dwstop:1,        // dual watch stop
      unknown3:1,
      sqlexp:1,        // sql expansion
      decbandsel:1,    // decoding band select
      dtmfmodenc:1,    // dtmf mode encode
      bell:3;          // bell ringer
  u8  unknown4:2,
      btime:6;         // lcd backlight time
  u8  unknown5:2,
      tz:6;            // time zone
  u8  unknown618E;
  u8  unknown618F;
  ul16  offseta;       // work offset (left side)
  ul16  offsetb;       // work offset (right side)
  ul16  mrcha;         // selected memory channel (left)
  ul16  mrchb;         // selected memory channel (right)
  ul16  wpricha;       // work priority channel (left)
  ul16  wprichb;       // work priority channel (right)
  u8  unknown6:3,
      datasql:2,       // data squelch
      dataspd:1,       // data speed
      databnd:2;       // data band select
  u8  unknown7:1,
      pfkey2:3,        // mic p2 key
      unknown8:1,
      pfkey1:3;        // mic p1 key
  u8  unknown9:1,
      pfkey4:3,        // mic p4 key
      unknowna:1,
      pfkey3:3;        // mic p3 key
  u8  unknownb:7,
      dtmfmoddec:1;    // dtmf mode decode
} settings;

#seekto 0x61B0;
struct {
  char line16[16];
} poweron_msg;

#seekto 0x6300;
struct {
  u8  unknown1:3,
      ttdgt:5;         // dtmf digit time
  u8  unknown2:3,
      ttint:5;         // dtmf interval time
  u8  unknown3:3,
      tt1stdgt:5;      // dtmf 1st digit time
  u8  unknown4:3,
      tt1stdly:5;      // dtmf 1st digit delay
  u8  unknown5:3,
      ttdlyqt:5;       // dtmf delay when use qt
  u8  unknown6:3,
      ttdkey:5;        // dtmf d key function
  u8  unknown7;
  u8  unknown8:4,
      ttautod:4;       // dtmf auto dial group
} dtmf;

#seekto 0x6330;
struct {
  u8  unknown1:7,
      ttsig:1;         // dtmf signal
  u8  unknown2:4,
      ttintcode:4;     // dtmf interval code
  u8  unknown3:5,
      ttgrpcode:3;     // dtmf group code
  u8  unknown4:4,
      ttautorst:4;     // dtmf auto reset time
  u8  unknown5:5,
      ttalert:3;       // dtmf alert tone/transpond
} dtmf2;

#seekto 0x6360;
struct {
  u8 code1[8];         // dtmf code
  u8 code1_len;        // dtmf code length
  u8 unknown1[7];
  u8 code2[8];         // dtmf code
  u8 code2_len;        // dtmf code length
  u8 unknown2[7];
  u8 code3[8];         // dtmf code
  u8 code3_len;        // dtmf code length
  u8 unknown3[7];
  u8 code4[8];         // dtmf code
  u8 code4_len;        // dtmf code length
  u8 unknown4[7];
  u8 code5[8];         // dtmf code
  u8 code5_len;        // dtmf code length
  u8 unknown5[7];
  u8 code6[8];         // dtmf code
  u8 code6_len;        // dtmf code length
  u8 unknown6[7];
  u8 code7[8];         // dtmf code
  u8 code7_len;        // dtmf code length
  u8 unknown7[7];
  u8 code8[8];         // dtmf code
  u8 code8_len;        // dtmf code length
  u8 unknown8[7];
  u8 code9[8];         // dtmf code
  u8 code9_len;        // dtmf code length
  u8 unknown9[7];
} dtmfcode;

`

const (
	vgcSize   = 0x8000
	vgcWrSize = 0x7000
	vgcBlock  = 0x40
	vgcSide   = 500
	vgcIDPos  = 0x6140
	vgcIdent  = "VGC6600MD"
)

var (
	vgcMem  = bwMust(vgcFormat)
	vgcWait = time.Second
)

func init() {
	genRegister(&genModel{ID: "btech-uv50x3", Vendor: "BTECH", Model: "UV-50X3", RClass: "UV50X3", Name: "BTECH UV-50X3",
		Slots: 2 * vgcSide, First: 0, NameMax: 6,
		Charset: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890`{|}!\"#$%&'()*+,-./:;<=>?@[]^_",
		Powers:  []genPower{{"Bassa 5 W", 5, 0}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 2}},
		Bands:   []band{{108000000, 250000000}, {300000000, 520000000}},
		Narrow:  true, HasScan: true, DCS: dtcsCodes, Baud: 115200, Fam: vgcFam{},
		Notes: "Due lati con 500 canali l'uno, in una lista sola: 0-499 il lato sinistro, 500-999 il lato destro; nomi di 6 caratteri. " +
			"Veicolare: collega il cavo di programmazione, poi accendi la radio. " + chirpExpNote})
}

func (vgcFam) layout(m *genModel) *bwEl { return vgcMem }

// pos: record, nome, e posizione dei bit «in uso» e «in scansione» del canale i
func (vgcFam) pos(i int) (rec, name *bwEl, used, scan, k int) {
	if i < vgcSide {
		return vgcMem.F("left_memory").I(i), vgcMem.F("left_names").I(i), 0x6000, 0x6040, i
	}
	i -= vgcSide
	return vgcMem.F("right_memory").I(i), vgcMem.F("right_names").I(i), 0x6080, 0x60C0, i
}

func (f vgcFam) Rec(m *genModel, img []byte, i int) []byte {
	r, n, used, scan, k := f.pos(i)
	out := append(append([]byte{}, r.Raw(img)...), n.Raw(img)...)
	var fl byte
	if at778Bit(img, used, k) {
		fl |= 1
	}
	if at778Bit(img, scan, k) {
		fl |= 2
	}
	return append(out, fl)
}

func (f vgcFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 25 {
		return
	}
	r, n, used, scan, k := f.pos(i)
	r.SetRaw(img, raw[:16])
	n.SetRaw(img, raw[16:24])
	at778SetBit(img, used, k, raw[24]&1 != 0)
	at778SetBit(img, scan, k, raw[24]&2 != 0)
}

func (vgcFam) Match(m *genModel, img []byte) bool {
	return len(img) == vgcSize && string(img[vgcIDPos:vgcIDPos+8]) == vgcIdent[:8]
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (vgcFam) noIdent() {}

func (vgcFam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && icomIndex(chirpTones, g.Hz10) < 0 {
			return false
		}
		if g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (vgcFam) fitBySet() {}

// vgcTone: due byte in cifre decimali, il meno significativo per primo; FF FF =
// nessun tono; 8xxx = DCS normale, Cxxx = DCS invertito, altrimenti decimi di Hz
func vgcTone(b []byte) string {
	if b[0] == 0xFF && b[1] == 0xFF {
		return ""
	}
	v := int(b[1]&0x0F)*100 + int(b[0]>>4)*10 + int(b[0]&0x0F)
	switch b[1] >> 4 {
	case 0x8:
		return fmt.Sprintf("D%03dN", v)
	case 0xC:
		return fmt.Sprintf("D%03dI", v)
	}
	return fmtTone(int(b[1]>>4)*1000 + v)
}

func vgcPutTone(b []byte, t genTone) {
	switch t.Mode {
	case "Tone":
		b[0] = byte(t.Hz10/10%10<<4 | t.Hz10%10)
		b[1] = byte(t.Hz10/1000<<4 | t.Hz10/100%10)
	case "DTCS":
		b[0] = byte(t.Code/10%10<<4 | t.Code%10)
		b[1] = byte(t.Code/100) | 0x80
		if t.Inv {
			b[1] |= 0x40
		}
	default:
		b[0], b[1] = 0xFF, 0xFF
	}
}

func (f vgcFam) Get(m *genModel, img []byte, i int) *Chan {
	r, n, used, scan, k := f.pos(i)
	if !at778Bit(img, used, k) {
		return nil
	}
	raw := r.Raw(img)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Scan: at778Bit(img, scan, k)}
	if raw[4] == 0xFF {
		c.TxOff, c.Tx = true, c.Rx
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	c.Name = strings.TrimRight(pyName(bytes.Trim(n.F("name").Raw(img), "\xFF"), false), " ")
	if p := int(r.F("txp").Int(img)); p < len(m.Powers) {
		c.Power = m.Powers[p].Sem
	}
	c.Narrow = r.F("wn").Int(img) == 2
	c.RxTone = vgcTone(raw[8:10])
	c.TxTone = vgcTone(raw[10:12])
	return c
}

// Set scrive il canale come set_memory di CHIRP: blocco su canale occupato e
// «revert» del canale di prima restano. In più qui restano i modi «Auto» e AM
// di un canale che non viene messo in banda stretta (CHIRP li mostra, il
// programma no).
func (f vgcFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, n, used, scan, k := f.pos(i)
	if c == nil {
		at778SetBit(img, used, k, false)
		at778SetBit(img, scan, k, false)
		r.Fill(img, 0xFF)
		n.F("name").Fill(img, 0xFF)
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
	if c.Rx%10 != 0 || c.Rx <= 0 || c.Rx >= 1000000000 || c.Tx%10 != 0 || c.Tx <= 0 || c.Tx >= 1000000000 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	was := at778Bit(img, used, k)
	var bcl, revert bool
	wn := int64(0)
	if was {
		bcl, revert = r.F("bcl").Bool(img), r.F("revert").Bool(img)
		if w := r.F("wn").Int(img); w == 1 || w == 3 {
			wn = w
		}
	}
	at778SetBit(img, used, k, true)
	at778SetBit(img, scan, k, c.Scan)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").Fill(img, 0xFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	raw := r.Raw(img)
	vgcPutTone(raw[8:10], rt)
	vgcPutTone(raw[10:12], tt)
	raw[12], raw[13] = 0, 0
	r.SetRaw(img, raw)
	name := []byte(strings.TrimRight(m.cleanName(c.Name), " "))
	if len(name) > 6 {
		name = name[:6]
	}
	n.F("name").SetRaw(img, append(append([]byte{}, name...), bytes.Repeat([]byte{0xFF}, 6-len(name))...))
	r.F("txp").SetInt(img, int64(m.powerIndex(c.Power)))
	if c.Narrow {
		wn = 2
	}
	r.F("wn").SetInt(img, wn)
	r.F("bcl").SetBool(img, bcl)
	r.F("revert").SetBool(img, revert)
	// «mostra il nome»: su un canale nuovo sempre, altrimenti se il nome c'è
	r.F("dname").SetBool(img, !was || len(name) > 0)
	return nil
}

func (s *rawSess) vgcEnd() { _ = s.send([]byte{'E'}) }

func (s *rawSess) vgcEnter(m *genModel) error {
	_ = s.p.Purge()
	if err := s.send([]byte("V66LINK")); err != nil {
		return err
	}
	b := readUpTo(s.ctx, s.p, len(vgcIdent), vgcWait)
	switch {
	case s.ctx.Err() != nil:
		return errCancelled
	case len(b) == 0:
		return rErr("la radio non risponde")
	case string(b) != vgcIdent:
		s.vgcEnd()
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(b), m.Name)
	}
	return nil
}

func (f vgcFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, vgcSize, "Collegamento con la radio…")
	if err := s.vgcEnter(m); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.vgcEnd()
	data := make([]byte, 0, vgcSize)
	for a := 0; a < vgcSize; a += vgcBlock {
		prog(a, vgcSize, "Lettura…")
		cmd := []byte{'R', byte(a >> 8), byte(a), vgcBlock}
		if err := s.send(cmd); err != nil {
			return nil, "", err
		}
		b, err := s.read(4+vgcBlock, vgcWait)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		if b[0] != 'W' || !bytes.Equal(b[1:4], cmd[1:]) {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		data = append(data, b[4:]...)
	}
	prog(vgcSize, vgcSize, "Lettura completata")
	return data, "", nil
}

func (f vgcFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, vgcWrSize, "Collegamento con la radio…")
	if err := s.vgcEnter(m); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.vgcEnd()
	for a := 0; a < vgcWrSize; a += vgcBlock {
		prog(a, vgcWrSize, "Scrittura…")
		if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), vgcBlock}, img[a:a+vgcBlock]...)); err != nil {
			return "", err
		}
		b, err := s.read(1, vgcWait)
		if err != nil {
			return "", genFail("Scrittura", err)
		}
		if b[0] != 0x06 {
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
		// come CHIRP: una seconda conferma, se arriva subito, si scarta
		if x := readUpTo(s.ctx, s.p, 1, 5*time.Millisecond); len(x) == 1 && x[0] != 0x06 {
			return "", genFail("Scrittura", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%02X", x[0])))
		}
	}
	prog(vgcWrSize, vgcWrSize, "Scrittura completata")
	return "", nil
}
