// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// th7800.py, th9800.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolari TYT TH-7800 (bibanda) e TH-9800 (quattro bande),
// con i driver di CHIRP th7800.py e th9800.py: stessa memoria dei canali e
// stesso collegamento, con un saluto diverso.
// 800 canali (1-800) da 32 byte con nomi di 6 caratteri: frequenze di
// ricezione e di trasmissione in BCD (passi da 10 Hz; trasmissione a zero =
// solo ricezione), un subtono e un codice DCS con le due inversioni, tipo di
// tono (nessuno, subtono in trasmissione, subtono e squelch, DCS), quattro
// potenze, larghezza (larga, media, stretta) e AM, passo di sintonia.
// Tre tabelle di un bit per canale: «il canale c'è», «nella scansione»,
// «prioritario».
//
// Collegamento a 38400 baud: 02 «SPECPR» → «A»; «G» 02 → 16 byte (sigla e
// versione della radio); «A» → «A». La TH-9800: 02 «PROGRA» e «M» 02; una
// radio che manda solo 15 byte di sigla è accettata (il sedicesimo vale 00). Lettura «R» + indirizzo + 0x80 → 4 byte di
// intestazione e 128 di dati, confermati con «A» → «A», da 0x0100 a 0xFFFF;
// alla fine «ENDR». Scrittura «W» + indirizzo + 0x80 + dati → «A», da 0x0100
// a 0xF3FF; alla fine «ENDW». L'immagine è la sigla (16 byte) seguita dalla
// memoria da 0x0100 in poi. In scrittura la sigla della radio deve essere
// quella dell'immagine.
//
// La TH-7800 si presenta con la stessa sigla della TH-9800 («TH9800»): come
// CHIRP la si riconosce dalla tabella dei limiti di banda, che nella TH-7800
// comincia con sedici zeri. Qui il controllo si fa anche dopo la lettura.
// TH-9800: lo scostamento del canale si scrive insieme alla frequenza di
// trasmissione (la TH-7800, come in CHIRP, lo lascia com'è); nei nomi letti
// restano solo i caratteri della radio.
//
// Differenze volute rispetto a CHIRP: un canale nella banda aeronautica è in
// AM; la larghezza «larga» e il canale prioritario restano finché la frequenza
// del canale non cambia (CHIRP, dove non si scelgono, scriverebbe «media» e
// «non prioritario»); quando a un canale si dà o si toglie il nome, la scelta
// «mostra il nome» lo segue (CHIRP lascia quella che c'era). La data di programmazione che CHIRP mette nell'immagine
// prima di scrivere non si mette: sta in una zona che non viene scritta.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type th78Fam struct{}

// th78Opt: differenze fra i modelli
type th78Opt struct {
	th98  bool   // TH-9800: scostamento scritto, nomi filtrati, limiti di banda presenti
	ma1   bool   // 4.64, Retevis MA1: si presenta come «TM-D60W» e non ha la tabella dei limiti
	hello string // saluto (dopo 02)
	ask   string // richiesta della sigla (prima di 02)
	mem   *bwEl
}

func th78o(m *genModel) *th78Opt { return m.Opt.(*th78Opt) }

const (
	th78Size   = 65296
	th78Head   = 16
	th78Block  = 0x80
	th78Active = 0xCB90 // tre tabelle di 128 byte: canale presente, scansione, priorità
	th78Scan   = th78Active + 128
	th78Prio   = th78Active + 256
)

var (
	// canale nuovo o cancellato: subtono 100,0 Hz, DCS 023, potenza alta, passo 12,5 kHz, scostamento 7,6 MHz
	th78Blank = append(append(bytes.Repeat([]byte{0xFF}, 8), 0x00, 0x10, 0x23, 0x00, 0xC0, 0x08, 0x06, 0x00, 0x00, 0x00, 0x76, 0x00, 0x00, 0x00), bytes.Repeat([]byte{0xFF}, 10)...)
	th78Wait  = time.Second
	// come la porta di CHIRP: un quarto di secondo per la conferma dopo la sigla
	th78AckWait = 250 * time.Millisecond
)

func init() {
	genRegister(&genModel{ID: "tyt-th7800", Vendor: "TYT", Model: "TH-7800", RClass: "TYTTH7800Radio", Name: "TYT TH-7800",
		Slots: 800, First: 1, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 0123456789#*-+",
		Powers: []genPower{{"Bassa 5 W", 5, 3}, {"Media 10 W", 10, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
		Bands:  []band{{108000000, 180000000}, {350000000, 512000000}},
		Narrow: true, HasScan: true, DCS: dtcsCodes, OneDCS: true, Baud: 38400, Fam: th78Fam{},
		Opt:   &th78Opt{hello: "SPECPR", ask: "G", mem: bwMust(th78Format)},
		Notes: th78Note},
		&genModel{ID: "tyt-th9800", Vendor: "TYT", Model: "TH-9800", RClass: "TYTTH9800Radio", Name: "TYT TH-9800",
			Slots: 800, First: 1, NameMax: 6, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ 0123456789#*-+",
			Powers: []genPower{{"Bassa 5 W", 5, 3}, {"Media 10 W", 10, 2}, {"Media 20 W", 20, 1}, {"Alta 50 W", 50, 0}},
			Bands:  []band{{26000000, 33000000}, {47000000, 54000000}, {108000000, 180000000}, {220000000, 260000000}, {350000000, 512000000}, {750000000, 950000000}},
			Narrow: true, HasScan: true, DCS: dtcsCodes, OneDCS: true, Baud: 38400, Fam: th78Fam{},
			Opt:   &th78Opt{th98: true, hello: "PROGRA", ask: "M", mem: bwMust(th98Format)},
			Notes: th78Note})
}

const th78Note = "800 canali (1-800) con nomi di 6 caratteri. Veicolare: collega il cavo di programmazione e accendi la radio. " +
	"Un solo subtono o un solo codice DCS per canale. Passo, compander, scrambler, «talk around» e le altre opzioni dei canali si conservano. " + chirpExpNote

func (th78Fam) layout(m *genModel) *bwEl { return th78o(m).mem }

// rec: il canale ha la stessa forma nei due modelli (cambiano due nomi di opzioni)
func (th78Fam) rec(i int) *bwEl { return th78Rec.F("memory").I(i) }

var th78Rec = bwMust(th78Format)

func th78Bit(img []byte, base, i int) bool { return img[base+i/8]&(1<<(i%8)) != 0 }
func th78SetBit(img []byte, base, i int, v bool) {
	if v {
		img[base+i/8] |= 1 << (i % 8)
	} else {
		img[base+i/8] &^= 1 << (i % 8)
	}
}

// Rec: il canale e i suoi tre bit
func (f th78Fam) Rec(m *genModel, img []byte, i int) []byte {
	var fl byte
	for k, base := range []int{th78Active, th78Scan, th78Prio} {
		if th78Bit(img, base, i) {
			fl |= 1 << k
		}
	}
	return append(append([]byte{}, f.rec(i).Raw(img)...), fl)
}

func (f th78Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 33 {
		return
	}
	f.rec(i).SetRaw(img, raw[:32])
	for k, base := range []int{th78Active, th78Scan, th78Prio} {
		th78SetBit(img, base, i, raw[32]&(1<<k) != 0)
	}
}

// Match: come CHIRP, la dimensione, la sigla nella zona delle informazioni e
// la tabella dei limiti di banda che comincia con sedici zeri
func (th78Fam) Match(m *genModel, img []byte) bool {
	if len(img) != th78Size {
		return false
	}
	if th78o(m).ma1 {
		return string(img[0xFE18:0xFE1F]) == "TM-D60W"
	}
	if id := string(img[0xFE18:0xFE1E]); id != "TH9800" && id != "TH7800" {
		return false
	}
	zero := bytes.Equal(img[0xFE40:0xFE50], make([]byte, 16))
	if th78o(m).th98 {
		return !zero && string(img[0xFE18:0xFE1E]) == "TH9800"
	}
	return zero
}

// noIdent: veicolare; la scheda si sceglie a mano (la sigla è quella della TH-9800)
func (th78Fam) noIdent() {}

// tmode: 0 nessun tono, 1 subtono in trasmissione, 2 subtono e squelch, 3 DCS
// (stesso codice, con le sue inversioni); -1 se la radio non ha quella combinazione
func (th78Fam) tmode(t, r genTone) int64 {
	switch {
	case t.Mode == "" && r.Mode == "":
		return 0
	case t.Mode == "Tone" && r.Mode == "":
		return 1
	case t.Mode == "Tone" && r.Mode == "Tone" && t.Hz10 == r.Hz10:
		return 2
	case t.Mode == "DTCS" && r.Mode == "DTCS" && t.Code == r.Code:
		return 3
	}
	return -1
}

func (f th78Fam) toneOK(t, r genTone) bool { return f.tmode(t, r) >= 0 }
func (th78Fam) fitBySet()                  {}

func (f th78Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return f.tmode(t, r) < 0
}

func th78Air(hz int64) bool { return hz >= 108000000 && hz < 137000000 }

func (f th78Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !th78Bit(img, th78Active, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rx_freq").Int(img) * 10, Scan: th78Bit(img, th78Scan, i)}
	c.Tx = c.Rx
	if tx := r.F("tx_freq").Int(img) * 10; tx == 0 {
		c.TxOff = true
	} else {
		c.Tx = tx
	}
	pol := r.F("dtcs_pol").Int(img)
	inv := func(bit int64) string {
		if pol&bit != 0 {
			return "I"
		}
		return "N"
	}
	switch tone := fmtTone(int(r.F("ctcss").Int(img))); r.F("tmode").Int(img) {
	case 1:
		c.TxTone = tone
	case 2:
		c.TxTone, c.RxTone = tone, tone
	case 3:
		code := r.F("dtcs").Int(img)
		c.TxTone = fmt.Sprintf("D%03d%s", code, inv(1))
		c.RxTone = fmt.Sprintf("D%03d%s", code, inv(2))
	}
	c.Name = strings.TrimRight(strings.ReplaceAll(pyName(r.F("name").Raw(img), false), "\xFF", " "), " ")
	if th78o(m).th98 {
		// come CHIRP: senza zeri, spazi e FF in coda, solo i caratteri della radio
		var nb []byte
		for _, ch := range []byte(strings.ToUpper(strings.TrimRight(pyName(r.F("name").Raw(img), false), "\x00 \xFF"))) {
			if strings.IndexByte(m.Charset, ch) >= 0 {
				nb = append(nb, ch)
			}
		}
		c.Name = string(nb)
	}
	c.Narrow = !r.F("am").Bool(img) && r.F("fmdev").Int(img) == 2
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	return c
}

func (f th78Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	was := th78Bit(img, th78Active, i)
	if c == nil {
		th78SetBit(img, th78Active, i, false)
		r.SetRaw(img, th78Blank)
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
	if tmode == 3 && icomIndex(dtcsCodes, t.Code) < 0 || (tmode == 1 || tmode == 2) && (t.Hz10 <= 0 || t.Hz10 > 9999) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.Rx <= 0 || c.Rx%10 != 0 || c.Tx <= 0 || c.Tx%10 != 0 || c.Rx > 999999990 || c.Tx > 999999990 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// da qui in poi nessun errore
	oldRx, oldWide, oldPrio, hadName := int64(0), false, false, false
	if was {
		hadName = !bytes.Equal(r.F("name").Raw(img), bytes.Repeat([]byte{0xFF}, 6))
		oldRx = r.F("rx_freq").Int(img) * 10
		oldWide = !r.F("am").Bool(img) && r.F("fmdev").Int(img) == 0
		oldPrio = th78Bit(img, th78Prio, i) && th78Bit(img, th78Scan, i)
	} else {
		r.SetRaw(img, th78Blank)
	}
	set := func(k string, v int64) { r.F(k).SetInt(img, v) }
	th78SetBit(img, th78Active, i, true)
	set("rx_freq", c.Rx/10)
	if c.TxOff {
		set("tx_freq", 0)
		set("offset", 0)
	} else {
		set("tx_freq", c.Tx/10)
		if d := c.Tx - c.Rx; d != 0 && th78o(m).th98 {
			set("offset", max(d, -d)/10)
		}
	}
	set("tmode", tmode)
	sql := int64(0)
	if tmode >= 2 {
		sql = 1
	}
	set("sqlmode", sql)
	// come CHIRP: subtono e DCS memorizzati restano; un canale nuovo ha 88,5 Hz e 023
	if !was {
		set("ctcss", 885)
		set("dtcs", 23)
		set("step", 1)
	}
	pol := int64(0)
	switch tmode {
	case 1, 2:
		set("ctcss", int64(t.Hz10))
	case 3:
		set("dtcs", int64(t.Code))
		if t.Inv {
			pol |= 1
		}
		if rt.Inv {
			pol |= 2
		}
	}
	set("dtcs_pol", pol)
	name := m.cleanName(c.Name)
	if len(name) > 6 {
		name = name[:6]
	}
	r.F("name").SetRaw(img, append([]byte(name), bytes.Repeat([]byte{0xFF}, 6-len(name))...))
	// come CHIRP un canale che c'è già conserva la scelta «mostra il nome»; qui
	// in più la scelta segue il nome quando il nome compare o sparisce
	if !was || hadName != (name != "") {
		r.F("display").SetBool(img, name != "")
	}
	// scansione: fuori, dentro o prioritario (resta tale finché la frequenza non cambia)
	prio := c.Scan && oldPrio && oldRx == c.Rx
	scan := int64(1)
	switch {
	case prio:
		scan = 2
	case c.Scan:
		scan = 0
	}
	set("scan", scan)
	th78SetBit(img, th78Prio, i, prio)
	th78SetBit(img, th78Scan, i, c.Scan)
	// modo: stretta; AM nella banda aeronautica; altrimenti «media», o «larga»
	// se il canale lo era e la frequenza non cambia
	am, dev := int64(0), int64(1)
	switch {
	case c.Narrow:
		dev = 2
	case th78Air(c.Rx):
		am, dev = 1, 0
	case oldWide && oldRx == c.Rx:
		dev = 0
	}
	set("am", am)
	set("fmdev", dev)
	set("power", int64(m.powerIndex(c.Power)))
	return nil
}

// th78Enter: saluto; restituisce i 16 byte della sigla
func (s *rawSess) th78Enter(o *th78Opt) ([]byte, error) {
	_ = s.p.Purge()
	if err := s.send([]byte("\x02" + o.hello)); err != nil {
		return nil, err
	}
	ack := readUpTo(s.ctx, s.p, 1, th78Wait)
	switch {
	case s.ctx.Err() != nil:
		return nil, errCancelled
	case len(ack) == 0:
		return nil, genFail("Collegamento", rErr("la radio non risponde"))
	case ack[0] != 'A':
		return nil, genFail("Collegamento", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%02X", ack[0])))
	}
	if err := s.send([]byte(o.ask + "\x02")); err != nil {
		return nil, err
	}
	id := readUpTo(s.ctx, s.p, th78Head, th78Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(id) == th78Head-1 && o.th98 {
		id = append(id, 0) // alcune TH-9800 non mandano l'ultimo byte, che vale sempre 00
	}
	if len(id) != th78Head {
		return nil, rErr("risposta inattesa della radio (%s)", cleanText(id))
	}
	if err := s.send([]byte("A")); err != nil {
		return nil, err
	}
	// come CHIRP: la TH-7800 aspetta due byte e ne deve arrivare uno solo, «A»
	n := 2
	if o.th98 {
		n = 1
	}
	if ack = readUpTo(s.ctx, s.p, n, th78AckWait); s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if !bytes.Equal(ack, []byte("A")) {
		return nil, rErr("risposta inattesa della radio (%s)", fmt.Sprintf("% X", ack))
	}
	return id, nil
}

func (f th78Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, th78Size, "Collegamento con la radio…")
	img, err := s.th78Enter(th78o(m))
	if err != nil {
		return nil, "", err
	}
	for a := 0x0100; a < 0x10000; a += th78Block {
		if err := s.send([]byte{'R', byte(a >> 8), byte(a), th78Block}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, th78Block+4, th78Wait)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) != th78Block+4 {
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(img), th78Size)
		}
		if err := s.send([]byte("A")); err != nil {
			return nil, "", err
		}
		if k := readUpTo(ctx, s.p, 1, th78Wait); len(k) != 1 || k[0] != 'A' {
			if ctx.Err() != nil {
				return nil, "", errCancelled
			}
			return nil, "", rErr("la radio non ha confermato il blocco 0x%04X", a)
		}
		img = append(img, b[4:]...)
		prog(len(img), th78Size, "Lettura…")
	}
	if err := s.send([]byte("ENDR")); err != nil {
		return nil, "", err
	}
	if !f.Match(m, img) {
		return nil, "", rErr("la radio è un altro modello (%s)", cleanText(img[0xFE18:0xFE1E]))
	}
	prog(th78Size, th78Size, "Lettura completata")
	return img, "", nil
}

func (f th78Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	const end = 0xF400
	prog(0, end, "Collegamento con la radio…")
	id, err := s.th78Enter(th78o(m))
	if err != nil {
		return "", err
	}
	if !bytes.Equal(id, img[:th78Head]) {
		return "", rErr("modello errato: la radio si identifica come %s (attesa %s)", cleanText(id), cleanText(img[:th78Head]))
	}
	for a := 0x0100; a < end; a += th78Block {
		p := a + th78Head - 0x0100
		if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), th78Block}, img[p:p+th78Block]...)); err != nil {
			return "", err
		}
		if k := readUpTo(ctx, s.p, 1, th78Wait); len(k) != 1 || k[0] != 'A' {
			if ctx.Err() != nil {
				return "", errCancelled
			}
			return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
		prog(a, end, "Scrittura…")
	}
	if err := s.send([]byte("ENDW")); err != nil {
		return "", err
	}
	readUpTo(ctx, s.p, 3, th78Wait) // la risposta non serve (come CHIRP)
	prog(end, end, "Scrittura completata")
	return "", nil
}

const th78Format = `

struct mem {
  lbcd rx_freq[4];
  lbcd tx_freq[4];
  lbcd ctcss[2];
  lbcd dtcs[2];
  u8 power:2,
     clk_sft:1,
     unknown0a:2,
     display:1,
     scan:2;
  u8 fmdev:2,
     scramb:1,
     compand:1,
     emphasis:1,
     unknown1a:2,
     sqlmode:1;
  u8 rptmod:2,
     reverse:1,
     talkaround:1,
     step:4;
  u8 dtcs_pol:2,
     unknown3:4,
     tmode:2;
  lbcd offset[4];
  u8 hsdtype:2,
     unknown5a:1,
     am:1,
     unknown5b:4;
  u8 unknown6[3];
  char name[6];
  u8 empty[2];
};

#seekto 0x0010;
struct mem memory[800];

#seekto 0xC810;
struct {
  struct mem lower;
  struct mem upper;
} scanlimits[5];

#seekto 0xCB30;
struct {
    u8  unk0xdc20:5,
        left_sql:3;
    u8  apo;
    u8  unk0xdc22:5,
        backlight:3;
    u8  unk0xdc23;
    u8  beep:1,
        keylock:1,
        pttlock:2,
        unk0xdc24_32:2,
        hyper_chan:1,
        right_func_key:1;
    u8  tbst_freq:2,
        unk0xdc25_4:2,
        mute_mode:2,
        unk0xdc25_10:2;
    u8  ars:1,
        unk0xdc26_54:3,
        auto_am:1,
        unk0xdc26_210:3;
    u8  unk0xdc27_76543:5,
        scan_mode:1,
        unk0xdc27_1:1,
        scan_resume:1;
    u16 scramb_freq;
    u16 scramb_freq1;
    u8  unk0xdc2c;
    u8  unk0xdc2d;
    u8  unk0xdc2e:5,
        right_sql:3;
    u8  unk0xdc2f:8;
    u8  tot;
    u8  unk0xdc30;
    u8  unk0xdc31;
    u8  unk0xdc32;
    u8  unk0xdc34;
    u8  unk0xdc35;
    u8  unk0xdc36;
    u8  unk0xdc37;
    u8  p1;
    u8  p2;
    u8  p3;
    u8  p4;
} settings;

#seekto 0xCB90;
u8  chan_active[128];
u8  scan_enable[128];
u8  priority[128];

#seekto 0xFE10;
struct {
    char sn[8];
    char model[8];
    char code[16];
    u8 empty[8];
    lbcd prog_yr[2];
    lbcd prog_mon;
    lbcd prog_day;
    u8 empty_10f2c[4];
} info;

struct {
  lbcd lorx[4];
  lbcd hirx[4];
  lbcd lotx[4];
  lbcd hitx[4];
} bandlimits[9];

`

const th98Format = `
struct mem {
  lbcd rx_freq[4];
  lbcd tx_freq[4];
  lbcd ctcss[2];
  lbcd dtcs[2];
  u8 power:2,
     BeatShift:1,
     unknown0a:2,
     display:1,
     scan:2;
  u8 fmdev:2,
     scramb:1,
     compand:1,
     emphasis:1,
     unknown1a:2,
     sqlmode:1;
  u8 rptmod:2,
     reverse:1,
     talkaround:1,
     step:4;
  u8 dtcs_pol:2,
     bclo:2,
     unknown3:2,
     tmode:2;
  lbcd offset[4];
  u8 hsdtype:2,
     unknown5a:1,
     am:1,
     unknown5b:4;
  u8 unknown6[3];
  char name[6];
  u8 empty[2];
};

#seekto 0x0010;
struct mem memory[800];

#seekto 0xC810;
struct {
  struct mem lower;
  struct mem upper;
} scanlimits[5];

#seekto 0xCB17;
struct {
    u8  unk0xdb07_7:1,
        vox:3,
        unk0xdb07_1:3,
        txanc:1;
    u8  unk0xdb08[8];
    u8  unk0xdb10[16];
    u8  unk0xdc20:5,
        left_sql:3;
    u8  apo;
    u8  unk0xdc22:4,
        backlight:4;
    u8  mdf:1,
        unk0xdc23_5:2,
        dtmf_keylock:1,
        auto_brightness:1,
        repeater_mode:2,
        unk0xdc23_0:1;
    u8  beep:1,
        keylock:1,
        pttlock:2,
        unk0xdc24_32:2,
        hyper_chan:1,
        right_func_key:1;
    u8  tbst_freq:2,
        ani_display:1,
        non_subvoice_tail:1,
        mute_mode:2,
        unk0xdc25_10:2;
    u8  auto_xfer:1,
        auto_contact:1,
        unk0xdc26_54:2,
        auto_am:1,
        unk0xdc26_210:3;
    u8  unk0xdc27_76543:5,
        scan_mode:1,
        scan_resume:2;
    u16 scramb_freq;
    u16 scramb_freq1;
    u8  exit_delay;
    u8  mic_gain;
    u8  unk0xdc2e:5,
        right_sql:3;
    u8  unk0xdc2f:4,
        beep_vol:4;
    u8  tot;
    u8  tot_alert;
    u8  tot_rekey;
    u8  tot_reset;
    u8  unk0xdc34;
    u8  unk0xdc35;
    u8  unk0xdc36;
    u8  unk0xdc37;
    u8  p1;
    u8  p2;
    u8  p3;
    u8  p4;
    u8  pnl_band;
    u8  pnl_ctrl;
    u8  pnl_m;
    u8  unk0xdcef;
    char  screen_text[6];
} settings;

#seekto 0xCB90;
u8  chan_active[128];
u8  scan_enable[128];
u8  priority[128];

#seekto 0xFE10;
struct {
    char sn[8];
    char model[8];
    char code[16];
    u8 empty[8];
    lbcd prog_yr[2];
    lbcd prog_mon;
    lbcd prog_day;
    u8 empty_10f2c[4];
} info;

struct {
  lbcd lorx[4];
  lbcd hirx[4];
  lbcd lotx[4];
  lbcd hitx[4];
} bandlimits[9];

`
