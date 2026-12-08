// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// retevis_ra87.py (4.57).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.57 (punto 5): veicolare GMRS Retevis RA87 (40 W), con il driver di CHIRP.
// Due lati (sinistro e destro) con 100 canali l'uno (0-99), qui in una lista
// sola: 0-99 il lato sinistro, 100-199 il destro. Memoria di 0x2000 byte,
// canali da 32 byte a 0x0000 e a 0x0D40.
// Collegamento a 9600 baud, il cavo rimanda l'eco: «PROGRAM» → 06; in lettura
// 02 → 8 byte di identificazione, poi due volte 06 → 06; in scrittura
// 'R' 1F 05 01 → 'W' 1F 05 01 A5, poi 06 → 06. Blocchi da 64 byte:
// 'R' indirizzo(2) 40 → 'W' indirizzo(2) 40 + dati; 'W' indirizzo(2) 40 + dati
// → 06. Fine: «EZ» A5 «2#E» F2.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

type ra87Fam struct{}

const ra87Format = `
struct mem {
    bbcd rxfreq[5];       // RX Frequency                            // 0-4
    u8   step:4,          // STEP                                    // 5
         unk1:2,
         duplex:2;        // Duplex 0: Simplex, 1: Plus, 2: Minus
    u8   unk2:3,                                                     // 6
         reverse:1,       // Reverse
         unk3:4;

    ul16 rxdtcs_pol:1,                                               // 7-8
         unk4:1,
         is_rxdigtone:1,
         unk5:1,
         rxtone:12;
    ul16 txdtcs_pol:1,                                               // 9-A
         unk6:1,
         is_txdigtone:1,
         unk7:1,
         txtone:12;

    u8   unknown1;                                                   // B
    bbcd offset[2];       // Offset 00.05 - 69.95 MHz                // C-D
    u8   unknown2;                                                   // E
    u8   unk8:7,                                                     // F
         narrow:1;        // FM Narrow

    u8   unk9:3,          //                                         // 0
         beatshift:1,     // Beat Shift
         unk10:4;
    bbcd txfreq[4];                                                  // 1-4
    u8   unk11:4,                                                    // 5
         txstep:4;        // TX STEP
    u8   unk12:1,                                                    // 6
         txpower:3,       // Power
         unk13:4;
    u8   unknown3;                                                   // 7
    u8   compand:1,       // Compand                                 // 8
         scramble:3,      // Scramble
         unk14:4;
    char name[6];         // Name                                    // 9-E
    u8   hide:1,          // Channel Hide 0: Show, 1: Hide           // F
         unk15:6,
         skip:1;          // Lock Out (skip when scanning)
};

// #seekto 0x0000;
struct mem left_memory[100];

#seekto 0x0D40;
struct mem right_memory[100];

#seekto 0x1C10;
struct {
    char lower[4];        // 0x1C10 Lower Band Limit
    char upper[4];        // 0x1C14 Upper Band Limit
    char ponmsg[6];       // 0x1C18 Power-On Message
    u8   unknown_1c1e[2]; // 0x1C1E
    u8   keyl;            // 0x1C20 Radio Key Lock
} settings2;

#seekto 0x1C42;
struct {
    u16 freq1;            // Scramble Freq 1
    u16 freq2;            // Scramble Freq 2
    u16 freq3;            // Scramble Freq 3
    u16 freq4;            // Scramble Freq 4
    u16 freq5;            // Scramble Freq 5
    u16 freq6;            // Scramble Freq 6
    u16 ufreq;            // Scramble User Freq
} scramble;

#seekto 0x1CC0;
struct {
    u8 unk1:7,            // 0x1CC0
       ani:1;             //        ANI
    u8 unk2:7,            // 0x1CC1
       tend:1;            //        Roger Beep
    u8 unknown_1cc2[5];   // 0x1CC2-0x1CC6
    u8 unk3:4,            // 0x1CC7
       sql:4;             //        Squelch
    u8 unk4:4,            // 0x1CC8
       sqh:4;             //        Squelch Hang Time
    u8 unknown_1cc9;      // 0x1CC9
    u8 unk5:7,            // 0x1CCA
       relay:1;           //        Relay
    u8 unk6:6,            // 0x1CCB
       scan:2;            //        Scan Resume Method
    u8 unknown_1ccc;      // 0x1CCC
    u8 unk7:7,           // 0x1CCD
       echo:1;            //        Echo
    u8 unknown_1cce;      // 0x1CCE
    u8 unk8:7,            // 0x1CCF
       mdf:1;             //        Memory Display Format
    u8 unk9:5,            // 0x1CD0
       apo:3;             //        Automatic Power Off
    u8 unk10:7,            // 0x1CD1
       ck:1;              //        Call Key
    u8 unk11:7,            // 0x1CD2
       hdl:1;             //        HDL
    u8 unk12:6,           // 0x1CC3
       tot:2;             //        Time-Out Timer
    u8 unk13:7,           // 0x1CD4
       bcl:1;             //        Busy Channel Lockout (global)
    u8 unknown_1cd5;      // 0x1CD5
    u8 unk14:7,           // 0x1CD6
       bp:1;              //        Key Beeps
    u8 unk15:7,           // 0x1CD7
       bs:1;              //        Beat Frequency Offset
    u8 unknown_1cd8;      // 0x1CD8
    u8 unk16:7,           // 0x1CD9
       enc:1;             //        Tuning Control Knob Enable
    u8 unknown_1cda;      // 0x1CDA
    u8 unk17:7,           // 0x1CDB
       spd:1;             //        DTMF Speed
    u8 unk18:7,           // 0x1CDC
       dth:1;             //        DTMF Hold
    u8 unk19:5,           // 0x1CDD
       pa:3;              //        DTMF Pause
    u8 unk20:7,           // 0x1CDE
       dtl:1;             //        DTMF Lock
    u8 unk21:7,           // 0x1CDF
       dtm:1;             //        DTMF Sidetone
    u8 unknown_1ce0[5];   // 0x1CE0-0x1CE4
    u8 unk22:7,           // 0x1CE5
       mcl:1;             //        Mic Key Lock
    u8 unk23:3,           // 0x1CE6
       pf1:5;             //        PF Key 1
    u8 unk24:3,           // 0x1CE7
       pf2:5;             //        PF Key 2
    u8 unk25:3,           // 0x1CE8
       pf3:5;             //        PF Key 3
    u8 unk26:3,           // 0x1CE9
       pf4:5;             //        PF Key 4
    u8 unk27:6,           // 0x1CEA
       llig:2;            //        LCD Light
    u8 unk28:4,           // 0x1CEB
       wfclr:4;           //        Background Color - Wait
    u8 unk29:4,           // 0x1CEC
       rxclr:4;           //        Background Color - RX
    u8 unk30:4,           // 0x1CED
       txclr:4;           //        Background Color - TX
    u8 unk31:4,           // 0x1CEE
       contr:4;           //        Contrast
    u8 unk32:6,           // 0x1CEF
       klig:2;            //        Keypad Light
    u8 unknown_1cf0[2];   // 0x1CF0-0x1CF1
    u8 unk33:7,           // 0x1CF2
       dani:1;            //        DTMF Decode ANI
    u8 unk34:4,           // 0x1CF3
       pttid:4;           //        PTT ID
    u8 unknown_1cf4[8];   // 0x1CF4-0x1CFB
    u8 unk35:3,           // 0x1CFC
       tvol:5;            //        Roger Beep Volume
    u8 unk36:7,           // 0x1CFD
       tail:1;            //        Squelch Tail Eliminate
} settings;

#seekto 0x1D00;
struct {
    u8 unknown_1d00[6];   // 0x1D00
    char idcode[10];      // 0x1D06 ID Code
    u8 unk37:4,           // 0x1D10
       grpcode:4;         //        Group Code
    u8 art;               // 0x1D11 Auto Reset Time
    u8 unknown_1d12[3];   // 0x1D12-0x1D14
    char stuncode[10];    // 0x1D15 ID Code
    u8 unk38:7,           // 0x1D1F
       stuntype:1;        //        Stun Type
} dtmfd;

#seekto 0x1D30;
struct {
  char code[16];          // Autodial Memories
} dtmf_codes[10];

//#seekto 0x1DD0;
struct {
    char bot[16];         // 0x1DD0 Beginning of Transmission
    char eot[16];         // 0x1DE0 End of Transmission
} dtmfe;
`

const (
	ra87Size  = 0x2000
	ra87Block = 0x40
	ra87Side  = 100
	ra87Lim   = 0x1C10 // limiti di banda, 4 + 4 cifre
)

var (
	ra87Mem  = bwMust(ra87Format)
	ra87Exit = []byte{'E', 'Z', 0xA5, '2', '#', 'E', 0xF2}
	ra87IDs  = [][]byte{{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xA5, 0x2C, 0xFF}, {0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xA5, 0x26, 0xFF}}
)

func init() {
	genRegister(&genModel{ID: "rt-ra87", Vendor: "Retevis", Model: "RA87", RClass: "RA87Radio", Name: "Retevis RA87",
		Slots: 2 * ra87Side, First: 0, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890-/",
		Powers: []genPower{{"Bassa 5 W", 5, 0}, {"Bassa 10 W", 10, 1}, {"Bassa 15 W", 15, 2}, {"Media 20 W", 20, 3}, {"Alta 40 W", 40, 4}},
		Bands:  []band{{400000000, 480000000}},
		Narrow: true, HasScan: true, NoTxOff: true, Baud: 9600, Fam: ra87Fam{},
		Notes: "Due lati con 100 canali l'uno, in una lista sola: 0-99 il lato sinistro, 100-199 il lato destro; nomi di 6 caratteri. " +
			"Veicolare: collega il cavo di programmazione, poi accendi la radio. " + chirpExpNote})
}

func (ra87Fam) layout(m *genModel) *bwEl { return ra87Mem }
func (ra87Fam) rec(i int) *bwEl {
	if i < ra87Side {
		return ra87Mem.F("left_memory").I(i)
	}
	return ra87Mem.F("right_memory").I(i - ra87Side)
}

func (f ra87Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f ra87Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == 32 {
		f.rec(i).SetRaw(img, raw)
	}
}

// Match: CHIRP riconosce i suoi file solo dai dati aggiuntivi; qui la
// lunghezza e i due limiti di banda scritti in cifre a 0x1C10
func (ra87Fam) Match(m *genModel, img []byte) bool {
	if len(img) != ra87Size {
		return false
	}
	for _, c := range img[ra87Lim : ra87Lim+8] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// noIdent: veicolare (la scheda si sceglie a mano)
func (ra87Fam) noIdent() {}

func (ra87Fam) toneOK(t, r genTone) bool {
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
func (ra87Fam) fitBySet() {}

func (f ra87Fam) empty(img []byte, i int) bool {
	r := f.rec(i).F("rxfreq")
	return bytes.Equal(r.Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF}) || r.Int(img) == 0
}

func (f ra87Fam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img), Scan: !r.F("skip").Bool(img), Narrow: r.F("narrow").Bool(img)}
	c.Tx = c.Rx
	switch tx := r.F("txfreq").Int(img); {
	case tx != 0:
		c.Tx = tx * 10
	case r.F("duplex").Int(img) == 1:
		c.Tx = c.Rx + r.F("offset").Int(img)*1000
	case r.F("duplex").Int(img) == 2:
		c.Tx = c.Rx - r.F("offset").Int(img)*1000
	}
	c.Name = strings.TrimRight(pyName(bytes.Trim(r.F("name").Raw(img), "\xFF"), false), " ")
	if p := int(r.F("txpower").Int(img)); p < len(m.Powers) {
		c.Power = m.Powers[p].Sem
	}
	tone := func(side string, none int64) string {
		v := r.F(side + "tone").Int(img)
		dig := r.F("is_" + side + "digtone").Bool(img)
		switch {
		case v == 0xFFF, v == none && !dig:
			return ""
		case !dig:
			return fmtTone(int(v))
		}
		p := "N"
		if r.F(side + "dtcs_pol").Bool(img) {
			p = "I"
		}
		return fmt.Sprintf("D%03X%s", v, p)
	}
	c.TxTone = tone("tx", 0x08)
	c.RxTone = tone("rx", 0x800)
	return c
}

// Set scrive il canale come set_memory di CHIRP: il record riparte da capo e
// del canale di prima restano il passo e le voci «extra» (beat shift,
// compander, scrambler, canale nascosto, inversione).
func (f ra87Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.SetRaw(img, append(bytes.Repeat([]byte{0xFF}, 31), 0x80))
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
	if c.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	if c.Rx <= 0 || c.Rx >= 10000000000 || c.Tx <= 0 || c.Tx%10 != 0 || c.Tx >= 1000000000 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	keep := map[string]int64{}
	if !f.empty(img, i) {
		for _, k := range []string{"step", "beatshift", "compand", "scramble", "hide", "reverse"} {
			keep[k] = r.F(k).Int(img)
		}
		if keep["step"] > 9 {
			keep["step"] = 0
		}
	}
	r.SetRaw(img, append(append(make([]byte, 25), bytes.Repeat([]byte{0xFF}, 6)...), 0))
	r.F("rxfreq").SetInt(img, c.Rx)
	// scostamento in kHz interi fino a 9,999 MHz; altrimenti la frequenza di trasmissione per esteso
	switch d := c.Tx - c.Rx; {
	case d == 0:
	case d%1000 != 0 || d > 9999000 || d < -9999000:
		r.F("txfreq").SetInt(img, c.Tx/10)
	case d > 0:
		r.F("duplex").SetInt(img, 1)
		r.F("offset").SetInt(img, d/1000)
	default:
		r.F("duplex").SetInt(img, 2)
		r.F("offset").SetInt(img, -d/1000)
	}
	side := func(t genTone, s string, none int64) {
		switch t.Mode {
		case "Tone":
			r.F(s+"tone").SetInt(img, int64(t.Hz10))
		case "DTCS":
			r.F(s+"tone").SetInt(img, int64(t.Code/100<<8|t.Code/10%10<<4|t.Code%10))
			r.F("is_"+s+"digtone").SetBool(img, true)
			r.F(s+"dtcs_pol").SetBool(img, t.Inv)
		default:
			r.F(s+"tone").SetInt(img, none)
		}
	}
	side(tt, "tx", 0x08)
	side(rt, "rx", 0x800)
	name := []byte(strings.TrimRight(m.cleanName(c.Name), " "))
	if len(name) > 6 {
		name = name[:6]
	}
	r.F("name").SetRaw(img, append(name, bytes.Repeat([]byte{0xFF}, 6-len(name))...))
	r.F("txpower").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("narrow").SetBool(img, c.Narrow)
	r.F("skip").SetBool(img, !c.Scan)
	for k, v := range keep {
		r.F(k).SetInt(img, v)
	}
	return nil
}

// ra87Cmd: invia e legge n byte di risposta (dopo l'eco del cavo, se c'è)
func (s *rawSess) ra87Cmd(cmd []byte, n int) ([]byte, error) { return s.at778Cmd(cmd, n) }

func (s *rawSess) ra87End() {
	_ = s.send(ra87Exit)
	readUpTo(s.ctx, s.p, len(ra87Exit), at778Wait/4)
}

// ra87Enter: ingresso in programmazione; in lettura la radio si identifica
// con 8 byte, in scrittura con la risposta alla lettura di 0x1F05
func (s *rawSess) ra87Enter(m *genModel, write bool) error {
	_ = s.p.Purge()
	b, err := s.ra87Cmd([]byte("PROGRAM"), 1)
	switch {
	case err != nil:
		return err
	case len(b) == 0:
		return rErr("la radio non risponde")
	case b[0] != 0x06:
		return rErr("risposta inattesa della radio")
	}
	acks := 2
	if write {
		acks = 1
		v, err := s.ra87Cmd([]byte{'R', 0x1F, 0x05, 0x01}, 5)
		if err != nil {
			return err
		}
		if !bytes.Equal(v, []byte{'W', 0x1F, 0x05, 0x01, 0xA5}) {
			s.ra87End()
			return rErr("modello errato: la radio si identifica come %s (attesa %s)", ferText(v), m.Name)
		}
	} else {
		v, err := s.ra87Cmd([]byte{0x02}, 8)
		if err != nil {
			return err
		}
		ok := false
		for _, id := range ra87IDs {
			ok = ok || bytes.Equal(v, id)
		}
		if !ok {
			s.ra87End()
			return rErr("modello errato: la radio si identifica come %s (attesa %s)", fmt.Sprintf("% X", v), m.Name)
		}
	}
	for k := 0; k < acks; k++ {
		a, err := s.ra87Cmd([]byte{0x06}, 1)
		if err != nil {
			return err
		}
		if k == acks-1 && (len(a) != 1 || a[0] != 0x06) {
			s.ra87End()
			return rErr("risposta inattesa della radio")
		}
	}
	return nil
}

func (f ra87Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ra87Size, "Collegamento con la radio…")
	if err := s.ra87Enter(m, false); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	defer s.ra87End()
	data := make([]byte, 0, ra87Size)
	for a := 0; a < ra87Size; a += ra87Block {
		prog(a, ra87Size, "Lettura…")
		cmd := []byte{'R', byte(a >> 8), byte(a), ra87Block}
		b, err := s.ra87Cmd(cmd, 4+ra87Block)
		if err != nil {
			return nil, "", err
		}
		if len(b) != 4+ra87Block || b[0] != 'W' || !bytes.Equal(b[1:4], cmd[1:]) {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		data = append(data, b[4:]...)
	}
	prog(ra87Size, ra87Size, "Lettura completata")
	return data, "", nil
}

func (f ra87Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ra87Size, "Collegamento con la radio…")
	if err := s.ra87Enter(m, true); err != nil {
		return "", genFail("Identificazione", err)
	}
	defer s.ra87End()
	for a := 0; a < ra87Size; a += ra87Block {
		prog(a, ra87Size, "Scrittura…")
		b, err := s.ra87Cmd(append([]byte{'W', byte(a >> 8), byte(a), ra87Block}, img[a:a+ra87Block]...), 1)
		if err != nil {
			return "", err
		}
		if len(b) != 1 || b[0] != 0x06 {
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	prog(ra87Size, ra87Size, "Scrittura completata")
	return "", nil
}
