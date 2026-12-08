// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft90.py (4.54).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.54 (punto 5): veicolare bibanda Yaesu FT-90R, con il driver di CHIRP.
// 180 canali (1-180) con nomi di 7 caratteri, subtono in trasmissione, subtono
// e squelch, DCS (senza inversione); frequenza e scostamento in passi da 10 Hz;
// trasmissione su una frequenza qualsiasi; quattro potenze. Un bit per canale
// dice se il canale c'è. I canali speciali (VFO, «home», limiti di scansione)
// non si toccano.
//
// Copia: 9600 baud, parte dalla radio. 21 blocchi (2, 232, 24, diciotto da 200
// e uno da 205 byte), ognuno preceduto dal suo numero e seguito dalla somma dei
// dati, ognuno confermato. In scrittura CHIRP aspetta 0,4 s prima di ogni
// blocco e 1,9 s prima di leggere la conferma: qui lo stesso (circa 50 s).
//
// Differenze volute rispetto a CHIRP: il passo di sintonia di un canale
// modificato resta quello che aveva, e un canale nuovo prende 10 o 12,5 kHz
// (CHIRP, senza la scelta del passo, scrive il valore 0, che la radio non ha); il modo automatico (AM o FM secondo la
// banda) resta, l'AM resta finché il canale è nella banda aeronautica, e un
// canale nuovo nella banda aeronautica prende il modo automatico (il programma
// non ha la scelta del modo: CHIRP, senza, scrive sempre FM).

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ft90Fam struct{}

const ft90Format = `
u16 id;
#seekto 0x22;
struct {
    u8 dtmf_active;
    u8 dtmf1_len;
    u8 dtmf2_len;
    u8 dtmf3_len;
    u8 dtmf4_len;
    u8 dtmf5_len;
    u8 dtmf6_len;
    u8 dtmf7_len;
    u8 dtmf8_len;
    u8 dtmf1[8];
    u8 dtmf2[8];
    u8 dtmf3[8];
    u8 dtmf4[8];
    u8 dtmf5[8];
    u8 dtmf6[8];
    u8 dtmf7[8];
    u8 dtmf8[8];
    char cwid[7];
    u8 unk1;
    u8 scan1:2,
       beep:1,
       unk3:3,
       rfsqlvl:2;
    u8 unk4:2,
       scan2:1,
       cwid_en:1,
       txnarrow:1,
       dtmfspeed:1,
       pttlock:2;
    u8 dtmftxdelay:3,
       fancontrol:2,
       unk5:3;
    u8 dimmer:3,
       unk6:1,
       lcdcontrast:4;
    u8 dcsmode:2,
       unk16:2,
       tot:4;
    u8 unk14;
    u8 unk8:1,
       ars:1,
       lock:1,
       txpwrsave:1,
       apo:4;
    u8 unk15;
    u8 unk9:4,
       key_lt:4;
    u8 unk10:4,
       key_rt:4;
    u8 unk11:4,
       key_p1:4;
    u8 unk12:4,
       key_p2:4;
    u8 unk13:4,
       key_acc:4;
} settings;

struct mem_struct {
    u8 mode:2,
       isUhf1:1,
       unknown1:2,
       step:3;
    u8 artsmode:2,
       unknown2:1,
       isUhf2:1,
       power:2,
       shift:2;
    u8 skip:1,
       showname:1,
       unknown3:1,
       isUhfHi:1,
       unknown4:1,
       tmode:3;
    u32 rxfreq;
    u32 txfreqoffset;
    u8 UseDefaultName:1,
       ars:1,
       tone:6;
    u8 packetmode:1,
       dcstone:7;
    char name[7];
};

#seekto 0x86;
struct mem_struct vfo_vhf;
struct mem_struct home_vhf;
struct mem_struct vfo_uhf;
struct mem_struct home_uhf;

#seekto 0xEB;
u8 chan_enable[23];

#seekto 0x101;
struct {
    u8 pms_2U_enable:1,
       pms_2L_enable:1,
       pms_1U_enable:1,
       pms_1L_enable:1,
       unknown6:4;
} special_enables;

#seekto 0x102;
struct mem_struct memory[180];

#seekto 0xf12;
struct mem_struct pms_1L;
struct mem_struct pms_1U;
struct mem_struct pms_2L;
struct mem_struct pms_2U;

#seekto 0x0F7B;
struct  {
    char demomsg1[50];
    char demomsg2[50];
} demomsg;
`

const ft90Size = 4063

var (
	ft90Mem = bwMust(ft90Format)
	// blocchi della copia
	ft90Blocks = func() []int {
		bl := []int{2, 232, 24}
		for k := 0; k < 18; k++ {
			bl = append(bl, 200)
		}
		return append(bl, 205)
	}()
	// subtoni: quelli soliti meno 165,5, 171,3 e 177,3 Hz
	ft90Tones = func() []int {
		var out []int
		for _, t := range chirpTones {
			if t != 1655 && t != 1713 && t != 1773 {
				out = append(out, t)
			}
		}
		return out
	}()
	// attese di CHIRP in scrittura (non si accorciano senza una misura su una radio vera)
	ft90PreWait  = 400 * time.Millisecond
	ft90PostWait = 1900 * time.Millisecond
	ft90AckWait  = 20 * time.Millisecond
	ft90Timeout  = 4 * time.Second
)

func init() {
	genRegister(&genModel{ID: "ys-ft90", Vendor: "Yaesu", Model: "FT-90", RClass: "FT90Radio", Name: "Yaesu FT-90R",
		Slots: 180, First: 1, NameMax: 7, Charset: yaesuASCII,
		Powers:  []genPower{{"Alta 50 W", 50, 0}, {"Media 20 W", 20, 1}, {"Media 10 W", 10, 2}, {"Bassa 5 W", 5, 3}},
		Bands:   []band{{100000000, 230000000}, {300000000, 530000000}, {810000000, 999975000}},
		HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ft90Fam{},
		Notes: yaesuNote(180, 7, 9600) +
			"Veicolare: la copia parte dalla radio. Spegnila, collega il microfono e accendila tenendo premuto [ACC] sul microfono (compare «CLONE»); poi al posto del microfono collega il cavo. " +
			"Per leggere: avvia la lettura qui e poi premi [SET] sulla radio. Per scrivere: premi [DISP/SS] sulla radio (compare «R») e poi avvia la scrittura qui: dura circa un minuto. " +
			"La potenza alta indicata è quella in VHF; in UHF è più bassa. " +
			"Driver di CHIRP, provato con una radio simulata: prima la sola lettura."})
}

func (ft90Fam) layout(m *genModel) *bwEl { return ft90Mem }
func (ft90Fam) rec(i int) *bwEl          { return ft90Mem.F("memory").I(i) }

func (ft90Fam) on(img []byte, i int) bool {
	return byte(ft90Mem.F("chan_enable").I(i/8).Int(img))&(1<<(i%8)) != 0
}

func (ft90Fam) setOn(img []byte, i int, on bool) {
	e := ft90Mem.F("chan_enable").I(i / 8)
	v := byte(e.Int(img))
	if on {
		v |= 1 << (i % 8)
	} else {
		v &^= 1 << (i % 8)
	}
	e.SetInt(img, int64(v))
}

func (f ft90Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f ft90Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
		f.setOn(img, i, true)
	}
}

func (ft90Fam) Match(m *genModel, img []byte) bool { return len(img) == ft90Size }

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft90Fam) noIdent() {}

// tmode: 0 nessuno, 1 subtono, 2 subtono e squelch, 4 DCS; -1 se la radio non
// ha quella combinazione o quel subtono
func (ft90Fam) tmode(t, r genTone) int64 {
	k := ft60Tmode(t, r)
	switch {
	case k == 1 || k == 2:
		if icomIndex(ft90Tones, t.Hz10) < 0 {
			return -1
		}
		return k
	case k == 0 || k == 4:
		return k
	}
	return -1
}

func (f ft90Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (ft90Fam) fitBySet()                  {}

func (f ft90Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return f.tmode(t, r) < 0
}

func (f ft90Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.on(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10}
	c.Tx = c.Rx
	off := r.F("txfreqoffset").Int(img) * 10
	switch r.F("shift").Int(img) {
	case 1:
		c.Tx = c.Rx - off
	case 2:
		c.Tx = c.Rx + off
	case 3:
		c.Tx = off
	}
	tone, dcs := "88.5", "D023N"
	if k := int(r.F("tone").Int(img)); k < len(ft90Tones) {
		tone = fmtTone(ft90Tones[k])
	}
	if k := int(r.F("dcstone").Int(img)); k < len(dtcsCodes) {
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
	c.Scan = !r.F("skip").Bool(img)
	name := r.F("name").Raw(img)
	ascii := true
	for _, b := range name {
		ascii = ascii && b >= ' ' && b <= '~'
	}
	if ascii {
		c.Name = strings.TrimRight(string(name), " ")
	}
	return c
}

// ft90Air: frequenza della banda aeronautica (AM)
func ft90Air(hz int64) bool { return hz >= 108000000 && hz < 137000000 }

func (f ft90Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		// come CHIRP: una posizione cancellata torna ai valori di un canale nuovo
		for k, v := range map[string]int64{"skip": 0, "step": 0, "rxfreq": 0, "isUhf1": 0, "isUhf2": 0, "isUhfHi": 0, "txfreqoffset": 60000,
			"tone": 8, "tmode": 0, "mode": 1, "shift": 0, "dcstone": 0, "power": 3, "showname": 0} {
			r.F(k).SetInt(img, v)
		}
		r.F("name").SetRaw(img, []byte{0x80, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
		f.setOn(img, i, false)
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
		if icomIndex(chirpTones, t.Hz10) >= 0 && icomIndex(ft90Tones, t.Hz10) < 0 && !t.Inv && rt.Mode != "DTCS" && (rt.Mode == "" || rt.Hz10 == t.Hz10) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	if c.Rx%10 != 0 || c.Rx <= 0 || c.Tx%10 != 0 || c.Tx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// come CHIRP: subtono, DCS e scostamento memorizzati di un canale che c'è già
	// restano; qui restano anche il modo (FM, AM, automatico) e il passo
	was := f.on(img, i)
	tone, dcs, koff, kdup, mode, step := int64(8), int64(0), int64(60000), int64(0), int64(1), int64(0)
	if was {
		if k := r.F("tone").Int(img); int(k) < len(ft90Tones) {
			tone = k
		}
		if k := r.F("dcstone").Int(img); int(k) < len(dtcsCodes) {
			dcs = k
		}
		koff = r.F("txfreqoffset").Int(img)
		// il modo automatico resta; l'AM resta solo se il canale resta nella banda aeronautica
		if k := r.F("mode").Int(img); k == 2 || (k == 0 && ft90Air(c.Rx)) {
			mode = k
		}
		if step = r.F("step").Int(img); step == 0 || step > 6 {
			step = 2 // come CHIRP: un passo non valido diventa 12,5 kHz
		}
	}
	if !was {
		if ft90Air(c.Rx) {
			mode = 2 // canale nuovo nella banda aeronautica: modo automatico (AM)
		}
		// passo di un canale nuovo: 10 kHz se la frequenza ci sta, altrimenti
		// 12,5 kHz (il passo 0 che scriverebbe CHIRP la radio non lo ha)
		if step = 2; c.Rx%10000 == 0 {
			step = 1
		}
	}
	for _, g := range []genTone{t, rt} {
		switch g.Mode {
		case "Tone":
			tone = icomIndex(ft90Tones, g.Hz10)
		case "DTCS":
			if dcs = icomIndex(dtcsCodes, g.Code); dcs < 0 {
				return fmt.Errorf("tono non disponibile su questa radio")
			}
		}
	}
	switch d := c.Tx - c.Rx; {
	case d == 0:
	case d >= -70000000 && d <= 70000000:
		koff, kdup = d/10, 2
		if d < 0 {
			koff, kdup = -d/10, 1
		}
	default: // trasmissione su una frequenza separata
		koff, kdup = c.Tx/10, 3
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	f.setOn(img, i, true)
	r.F("skip").SetBool(img, !c.Scan)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	uhf := c.Rx > 300000000
	r.F("isUhf1").SetBool(img, uhf)
	r.F("isUhf2").SetBool(img, uhf)
	r.F("isUhfHi").SetBool(img, c.Rx > 810000000)
	r.F("txfreqoffset").SetInt(img, koff)
	r.F("tone").SetInt(img, tone)
	r.F("tmode").SetInt(img, tmode)
	r.F("mode").SetInt(img, mode)
	r.F("shift").SetInt(img, kdup)
	r.F("dcstone").SetInt(img, dcs)
	r.F("step").SetInt(img, step)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	if name := m.cleanName(c.Name); name == "" {
		r.F("name").SetRaw(img, []byte{0x80, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
		r.F("showname").SetBool(img, false)
	} else {
		if len(name) > 7 {
			name = name[:7]
		}
		r.F("name").SetRaw(img, []byte(name+strings.Repeat(" ", 7-len(name))))
		r.F("showname").SetBool(img, true)
		r.F("UseDefaultName").SetBool(img, false)
	}
	return nil
}

func (f ft90Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ft90Size, "In attesa della radio: avvia l'invio sulla radio…")
	img := make([]byte, 0, ft90Size)
	for k, n := range ft90Blocks {
		var b []byte
		if k == 0 {
			// il primo blocco arriva quando si preme il tasto sulla radio
			for try := 0; try < 30 && len(b) < n+2; try++ {
				x := readUpTo(ctx, s.p, n+2-len(b), time.Second)
				if ctx.Err() != nil {
					return nil, "", errCancelled
				}
				if len(x) == 0 && len(b) > 0 {
					break
				}
				b = append(b, x...)
			}
			if len(b) == 0 {
				return nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "[SET]"))
			}
		} else {
			b = readUpTo(ctx, s.p, n+2, ft90Timeout)
			if ctx.Err() != nil {
				return nil, "", errCancelled
			}
		}
		if len(b) != n+2 || int(b[0]) != k {
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(img), ft90Size)
		}
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		if err := s.sleep(ft90AckWait); err != nil {
			return nil, "", err
		}
		readUpTo(ctx, s.p, 1, 300*time.Millisecond) // eco del cavo a un filo
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if ft28Sum(b[1:n+1]) != b[n+1] {
			return nil, "", rErr("somma di controllo errata: ripeti la lettura")
		}
		img = append(img, b[1:n+1]...)
		prog(len(img), ft90Size, "Lettura…")
	}
	prog(ft90Size, ft90Size, "Lettura completata")
	return img, "", nil
}

func (f ft90Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != ft90Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ft90Size, "Collegamento con la radio…")
	pos := 0
	for k, n := range ft90Blocks {
		if err := s.sleep(ft90PreWait); err != nil {
			return "", err
		}
		d := append([]byte{byte(k)}, img[pos:pos+n]...)
		d = append(d, ft28Sum(img[pos:pos+n]))
		if err := s.send(d[:1]); err != nil {
			return "", err
		}
		if err := s.send(d[1 : n+1]); err != nil {
			return "", err
		}
		if err := s.send(d[n+1:]); err != nil {
			return "", err
		}
		echo := readUpTo(ctx, s.p, n+2, ft90Timeout)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		if !bytes.Equal(echo, d) && k > 0 {
			return "", rErr("la radio non rimanda indietro i dati: la scrittura si è fermata")
		}
		if err := s.sleep(ft90PostWait); err != nil {
			return "", err
		}
		ack := readUpTo(ctx, s.p, 1, ft90Timeout)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		switch {
		case len(ack) == 0 && k == 0, !bytes.Equal(echo, d):
			return "", genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "[DISP/SS]"))
		case len(ack) == 0:
			return "", rErr("la radio non ha accettato il blocco 0x%04X", pos)
		case ack[0] != 0x06:
			return "", rErr("risposta inattesa della radio (%02X) durante la scrittura", ack[0])
		}
		pos += n
		prog(pos, ft90Size, "Scrittura…")
	}
	prog(ft90Size, ft90Size, "Scrittura completata")
	return "", nil
}
