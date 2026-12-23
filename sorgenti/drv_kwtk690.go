// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// tk690.py (4.79).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.79 (punto 5): veicolari professionali Kenwood TK-690, TK-790 e TK-890
// (tk690.py di CHIRP, che lo segna come sperimentale).
//
// 160 canali da 16 byte (0x1800), con i nomi a parte (16 caratteri l'uno, in
// fondo alla memoria). Ogni canale appartiene a un gruppo: due tabelle dicono
// dove comincia ogni gruppo e quanti canali ha (0x1480) e, gruppo dopo gruppo,
// il numero del canale dentro il gruppo e la sua posizione (0x1600). Qui la
// lista è quella dei 160 canali: un canale modificato resta nel suo gruppo, un
// canale nuovo entra nel primo gruppo, come in CHIRP. Quando l'appartenenza
// cambia le due tabelle si riscrivono per intero, nell'ordine di CHIRP.
//
// La sigla della radio (0x3EE0, 6 byte) dice la variante, cioè la gamma.
//
// Differenza voluta da CHIRP: il bit «solo ricezione» si toglie ogni volta che
// il canale ha una frequenza di trasmissione. CHIRP lo toglie solo ai canali
// simplex: un ponte scritto in una posizione vuota (tutta a FF) o al posto di
// un canale di sola ricezione resterebbe senza trasmissione.
//
// Collegamento a 9600 baud: «PROGRAM» → 06; 02 0F → sigla di 10 byte; 06 → 06.
// La memoria si legge in tre parti: 128 blocchi da 128 byte ('R' 0F indirizzo
// → 'W' dati somma, oppure 5A FF per un blocco vuoto), 10 blocchi da 16 byte
// ('T' 0F numero → un byte e i dati), 256 blocchi da 32 byte ('S' 8F indirizzo
// 20 → 58 e l'indirizzo e i dati, oppure 5B indirizzo FF per un blocco vuoto);
// ogni blocco si conferma con 06 e la radio risponde 06. In scrittura: 'W' /
// 'Z', 'Y', 'X' / '[' con le stesse intestazioni, ognuno confermato dalla
// radio con 06. 'E' per uscire.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type kwx90Fam struct{}

// kwx90Opt: sigla della famiglia (5 caratteri), varianti (sesto byte della
// sigla → gamma in MHz), solo FM stretta (TK-690)
type kwx90Opt struct {
	typ      string
	variants map[byte][2]int64
	narrow   bool
}

const kwx90Format = `
struct {
    u8 unknown[16];
    u8 ch_name_length;
    u8 grp_name_length;
} settings;
#seekto 0x0300;
struct {
    u8 grp_up;
    u8 grp_down;
    u8 monitor;
    u8 scan;
    u8 PF1;
    u8 PF2;
    u8 PF3;
    u8 PF4;
    u8 PF5;
    u8 PF6;
    u8 PF7;
    u8 PF8;
    u8 PF9;
    u8 unknown1;
    u8 unknown2;
    u8 unknown3[12];
    u8 knob_control;
    u8 headUnitType;
} button_assignments;
#seekto 0x0400;
struct {
    u8 tot;
    u8 tot_pre_alert;
    u8 tot_rekey_time;
    u8 tot_reset_time;
    u8 unknown[4];
} group_settings[160];
#seekto 0x1480;
struct {
    u8 index;
    u8 length;
} group_limits[160];
#seekto 0x1600;
struct {
    u8 number;
    u8 index;
} group_belong[160];
#seekto 0x1800;
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
  ul16 rxtone;
  ul16 txtone;
  u8 unknown0:1,
     power:1,
     beatshift:1,
     bcl:1,
     pttid:1,
     signal:3;
  u8 unknown1:2,
     txdisable:1,
     unknown7:1,
     add:1,
     wide:1,
     unknown2:1,
     unknown4:1;
  u8 unknown5;
  u8 unknown6:6,
     compander:1,
     valid:1;
} memory[160];
#seekto 0x3DF0;
char poweron_msg[14];
#seekto 0x3E80;
struct {
  char line1[32];
  char line2[32];
} embeddedMessage;
#seekto 0x3ED0;
struct {
  u8 unknown10[10];
  char soft[6];
  struct {
    char variant[5];
    u8 unknown1;
    u8 memorysource;
    u8 unknown2:5,
       headtype:1,
       unknown3:2;
    u8 unknown4;
    u8 unknown5;
  } rid;
  u8 unknown11[6];
  u8 unknown12[11];
  char soft_ver[5];
} properties;
struct {
  lbcd rxfreq[4];
  lbcd txfreq[4];
} test_frequencies[16];
#seekto 0x40A0;
struct {
  char name[16];
} grp_names[160];
struct {
  char name[16];
} chs_names[160];
`

const (
	kwx90Size    = 0x60A0
	kwx90ID      = 0x3EE0
	kwx90N       = 160 // canali e gruppi
	kwx90Limits  = 0x1480
	kwx90Belong  = 0x1600
	kwx90Charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890()/\\*@-+,.#_"
	// le tre parti della memoria: blocchi da 128 byte (indirizzi 0x0380-0x03FF),
	// da 16 (numeri 1-10) e da 32 (indirizzi da 0 a 0x1FE0)
	kwx90LowBlk, kwx90LowN, kwx90LowAddr = 128, 128, 0x0380
	kwx90MidBlk, kwx90MidN               = 16, 10
	kwx90HiBlk, kwx90HiN                 = 32, 256
	kwx90MidAt                           = kwx90LowBlk * kwx90LowN
	kwx90HiAt                            = kwx90MidAt + kwx90MidBlk*kwx90MidN
)

var kwx90Mem = bwMust(kwx90Format)

func init() {
	// nell'ordine dell'elenco di CHIRP: prima la potenza alta
	pw := []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}}
	mk := func(id, model, class string, narrow bool, bands []band, vars map[byte][2]int64) *genModel {
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: class, Name: "Kenwood " + model,
			Slots: kwx90N, First: 1, NameMax: 8, Charset: kwx90Charset, Powers: pw,
			Bands: bands, Narrow: !narrow, HasScan: true, DCS: dtcsCodes, Baud: 9600,
			Fam: kwx90Fam{}, Opt: &kwx90Opt{typ: "M0" + model[3:], variants: vars, narrow: narrow},
			Notes: "Radio professionale veicolare: si programma col cavo di programmazione Kenwood, accendendo la radio dopo aver " +
				"collegato il cavo. 160 canali con nome, divisi nei gruppi della radio: un canale modificato resta nel suo gruppo, " +
				"un canale nuovo entra nel primo gruppo. La gamma dipende dalla versione della radio, che il programma legge dalla " +
				"memoria. Segnalazione, compander, blocco del canale occupato e «beat shift» si conservano. Driver di CHIRP."}
	}
	genRegister(
		mk("kw-tk690", "TK-690", "TK690Radio", true, []band{{28000000, 54000000}},
			map[byte][2]int64{1: {28, 37}, 2: {35, 43}, 3: {40, 54}}),
		mk("kw-tk790", "TK-790", "TK790Radio", false, []band{{136000000, 174000000}},
			map[byte][2]int64{4: {144, 174}, 5: {136, 156}}),
		mk("kw-tk890", "TK-890", "TK890Radio", false, []band{{450000000, 512000000}, {403000000, 430000000}},
			map[byte][2]int64{6: {450, 490}, 7: {480, 512}, 8: {403, 430}, 9: {450, 480}}),
	)
}

func kwx90o(m *genModel) *kwx90Opt { return m.Opt.(*kwx90Opt) }

// identGroup, identLast: «PROGRAM» a 9600 baud è il saluto di molte Kenwood, ma
// in «Identifica» la famiglia ha un tentativo suo, in coda al giro: per le
// radio che c'erano già la ricerca resta quella di prima, con gli stessi tempi
func (kwx90Fam) identGroup() string { return "kwx90" }
func (kwx90Fam) identLast()         {}

func (kwx90Fam) layout(m *genModel) *bwEl { return kwx90Mem }
func (kwx90Fam) rec(i int) *bwEl          { return kwx90Mem.F("memory").I(i) }
func (kwx90Fam) name(i int) *bwEl         { return kwx90Mem.F("chs_names").I(i).F("name") }

// variant: gamma (in Hz) della variante scritta nella memoria
func (kwx90Fam) variant(m *genModel, img []byte) (lo, hi int64, ok bool) {
	o := kwx90o(m)
	if len(img) != kwx90Size || string(img[kwx90ID:kwx90ID+5]) != o.typ {
		return 0, 0, false
	}
	v, ok := o.variants[img[kwx90ID+5]]
	return v[0] * 1000000, v[1] * 1000000, ok
}

func (f kwx90Fam) Match(m *genModel, img []byte) bool {
	_, _, ok := f.variant(m, img)
	return ok
}

// fit: nel convertitore e nell'inoltro dei ponti un canale fuori dalle gamme
// della famiglia non si copia (la gamma precisa, quella della variante, la
// controlla Set sulla memoria della radio)
func (kwx90Fam) fit(m *genModel, c *Chan) (keep bool, why string) {
	if !m.inBands(c.Rx) {
		return false, fmt.Sprintf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	return true, ""
}

func (f kwx90Fam) used(img []byte, i int) bool { return f.rec(i).Raw(img)[0] != 0xFF }

// groups: canali di ogni gruppo, nell'ordine delle due tabelle (_get_bank_struct di CHIRP)
func (kwx90Fam) groups(img []byte) [][]byte {
	out := make([][]byte, kwx90N)
	for g := 0; g < kwx90N; g++ {
		at, n := int(img[kwx90Limits+2*g]), int(img[kwx90Limits+2*g+1])
		if at == 0xFF && n == 0xFF {
			continue
		}
		for k := 0; k < n && at+k < kwx90N; k++ {
			out[g] = append(out[g], img[kwx90Belong+2*(at+k)+1])
		}
	}
	return out
}

// putGroups: le due tabelle riscritte per intero (_update_bank_memmap di CHIRP)
func (kwx90Fam) putGroups(img []byte, gs [][]byte) {
	lim := bytes.Repeat([]byte{0xFF}, 2*kwx90N)
	bel := bytes.Repeat([]byte{0xFF}, 2*kwx90N)
	at := 0
	for g, chans := range gs {
		if len(chans) == 0 {
			continue
		}
		lim[2*g], lim[2*g+1] = byte(at), byte(len(chans))
		for k, c := range chans {
			if at < kwx90N {
				bel[2*at], bel[2*at+1] = byte(k+1), c
			}
			at++
		}
	}
	copy(img[kwx90Limits:], lim)
	copy(img[kwx90Belong:], bel)
}

// ungroup: toglie il canale i dal suo gruppo (se ne ha uno) e riscrive le tabelle
func (f kwx90Fam) ungroup(img []byte, i int) {
	gs := f.groups(img)
	for g, chans := range gs {
		for k, c := range chans {
			if int(c) == i {
				gs[g] = append(append([]byte{}, chans[:k]...), chans[k+1:]...)
				f.putGroups(img, gs)
				return
			}
		}
	}
	f.putGroups(img, gs)
}

func kwx90ToneDec(v int64) string {
	switch {
	case v == 0xFFFF:
		return ""
	case v >= 0x2800:
		var code int
		fmt.Sscanf(fmt.Sprintf("%o", v&0x07FF), "%d", &code)
		return genTone{Mode: "DTCS", Code: code, Inv: v&0x8000 != 0}.String()
	}
	return fmtTone(int(v))
}

// kwx90ToneEnc: come CHIRP (codice DCS in ottale più 0x2800, più 0xA000 se invertito)
func kwx90ToneEnc(t genTone) int64 {
	switch t.Mode {
	case "Tone":
		return int64(t.Hz10)
	case "DTCS":
		var v int64
		fmt.Sscanf(fmt.Sprintf("%d", t.Code), "%o", &v)
		v += 0x2800
		if t.Inv {
			v += 0xA000
		}
		return v
	}
	return 0xFFFF
}

func (f kwx90Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10}
	c.Tx = c.Rx
	if r.Raw(img)[4] == 0xFF {
		c.TxOff = true
	} else {
		c.Tx = r.F("txfreq").Int(img) * 10
	}
	c.RxTone = kwx90ToneDec(r.F("rxtone").Int(img))
	c.TxTone = kwx90ToneDec(r.F("txtone").Int(img))
	c.Name = strings.TrimRight(f.name(i).Str(img), " \xff\x00")
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	// la TK-690 ha solo la FM stretta
	c.Narrow = kwx90o(m).narrow || !r.F("wide").Bool(img)
	c.Scan = r.F("add").Bool(img)
	return c
}

func (f kwx90Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f kwx90Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() && f.used(img, i) {
		f.rec(i).SetRaw(img, raw)
	}
}

func (f kwx90Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
		f.name(i).Fill(img, 0xFF)
		f.ungroup(img, i)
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
	if lo, hi, ok := f.variant(m, img); ok && (c.Rx < lo || c.Rx > hi) {
		// fuori dalla gamma della variante: si accetta solo una frequenza che la
		// radio ha già in un altro canale (un canale spostato o copiato)
		known := false
		for k := 0; k < kwx90N && !known; k++ {
			known = f.used(img, k) && f.rec(k).F("rxfreq").Int(img)*10 == c.Rx
		}
		if !known {
			return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
		}
	}
	frs := []int64{c.Rx}
	if !c.TxOff {
		frs = append(frs, c.Tx)
	}
	for _, fr := range frs {
		if fr <= 0 || fr%1250 != 0 || fr/10 > 99999999 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	o := kwx90o(m)
	isNew := !f.used(img, i)
	oldWide, oldComp := r.F("wide").Int(img), r.F("compander").Int(img)
	if isNew {
		r.Fill(img, 0xFF)
	}
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").Fill(img, 0xFF)
		r.F("txdisable").SetInt(img, 1)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
		r.F("txdisable").SetInt(img, 0)
	}
	r.F("txtone").SetInt(img, kwx90ToneEnc(t))
	r.F("rxtone").SetInt(img, kwx90ToneEnc(rt))
	f.name(i).SetStr(img, c.Name, ' ')
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	wide := int64(0)
	if !o.narrow && !c.Narrow {
		wide = 1
	}
	r.F("wide").SetInt(img, wide)
	r.F("add").SetBool(img, c.Scan)
	// come CHIRP: l'ultimo byte del canale riparte da zero (canale valido), poi
	// il bit del compander
	r.Raw(img)[15] = 0
	switch {
	case isNew:
		for _, k := range []string{"bcl", "pttid", "beatshift", "signal", "unknown1"} {
			r.F(k).SetInt(img, 0)
		}
		r.F("compander").SetInt(img, 1)
	case !o.narrow:
		// compander (bit a 0 = attivo, solo in FM stretta): resta com'era; un
		// canale che era in FM larga non lo aveva
		comp := int64(1)
		if wide == 0 {
			comp = oldWide | oldComp
		}
		r.F("compander").SetInt(img, comp)
	}
	gs := f.groups(img)
	for _, chans := range gs {
		if bytes.IndexByte(chans, byte(i)) >= 0 {
			return nil
		}
	}
	gs[0] = append(gs[0], byte(i))
	f.putGroups(img, gs)
	return nil
}

// ---------------------------------------------------------------- collegamento

func (f kwx90Fam) open(ctx context.Context, m *genModel, port string) (*rawSess, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	fail := func(e error) (*rawSess, error) {
		s.send([]byte{'E'})
		s.p.Close()
		if ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, genFail("Identificazione", e)
	}
	s.p.Purge()
	if err := s.send([]byte("PROGRAM")); err != nil {
		s.p.Close()
		return nil, err
	}
	// come CHIRP: si aspetta un secondo intero, e la risposta deve essere il solo 06
	b := readUpTo(ctx, s.p, 10, time.Second)
	switch {
	case len(b) == 0:
		return fail(errTimeout)
	case len(b) != 1 || b[0] != 0x06:
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	s.send([]byte{0x02, 0x0F})
	id := readUpTo(ctx, s.p, 10, time.Second)
	if len(id) < 6 {
		return fail(errTimeout)
	}
	if string(id[:5]) != kwx90o(m).typ {
		for _, x := range genModels {
			if xo, ok := x.Opt.(*kwx90Opt); ok && xo.typ == string(id[:5]) {
				return fail(rErr("la radio è un altro modello: apri la scheda «%s»", x.Name))
			}
		}
		return fail(rErr("la radio è un altro modello (%s)", strings.TrimRight(string(id[:5]), "\xff\x00 ")))
	}
	if err := f.shake(ctx, s, true); err != nil {
		return fail(err)
	}
	return s, nil
}

// shake: (06 →) 06
func (kwx90Fam) shake(ctx context.Context, s *rawSess, full bool) error {
	if full {
		if err := s.send([]byte{0x06}); err != nil {
			return err
		}
	}
	b := readUpTo(ctx, s.p, 1, time.Second)
	if ctx.Err() != nil {
		return errCancelled
	}
	if len(b) != 1 {
		return errTimeout
	}
	if b[0] != 0x06 {
		return rErr("risposta inattesa della radio (%02X)", b[0])
	}
	return nil
}

func (f kwx90Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, kwx90Size, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	defer s.send([]byte{'E'})
	fail := func(e error) ([]byte, string, error) {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		return nil, "", genFail("Lettura", e)
	}
	data := make([]byte, 0, kwx90Size)
	step := func() error {
		prog(len(data), kwx90Size, "Lettura…")
		return f.shake(ctx, s, true)
	}
	for k := 0; k < kwx90LowN; k++ {
		a := kwx90LowAddr + k
		if err := s.send([]byte{'R', 0x0F, byte(a >> 8), byte(a)}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 2, time.Second)
		if len(b) != 2 {
			return fail(errTimeout)
		}
		if b[0] == 0x5A && b[1] == 0xFF {
			data = append(data, bytes.Repeat([]byte{0xFF}, kwx90LowBlk)...)
		} else {
			b = append(b, readUpTo(ctx, s.p, kwx90LowBlk, 2*time.Second)...)
			if len(b) != kwx90LowBlk+2 || b[0] != 'W' {
				return fail(rErr("lettura del blocco 0x%04X non riuscita", a))
			}
			if kwtkSum(b[1:kwx90LowBlk+1]) != b[kwx90LowBlk+1] {
				s.send([]byte{0x06})
				return fail(rErr("somma di controllo errata: ripeti la lettura"))
			}
			data = append(data, b[1:kwx90LowBlk+1]...)
		}
		if err := step(); err != nil {
			return fail(err)
		}
	}
	for a := 1; a <= kwx90MidN; a++ {
		if err := s.send([]byte{'T', 0x0F, byte(a)}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, kwx90MidBlk+1, time.Second)
		if len(b) != kwx90MidBlk+1 {
			return fail(rErr("lettura del blocco 0x%04X non riuscita", a))
		}
		data = append(data, b[1:]...)
		if err := step(); err != nil {
			return fail(err)
		}
	}
	for k := 0; k < kwx90HiN; k++ {
		a := k * kwx90HiBlk
		if err := s.send([]byte{'S', 0x8F, byte(a >> 8), byte(a), kwx90HiBlk}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 4, time.Second)
		if len(b) != 4 {
			return fail(errTimeout)
		}
		if b[0] == 0x5B && b[3] == 0xFF {
			data = append(data, bytes.Repeat([]byte{0xFF}, kwx90HiBlk)...)
		} else {
			b = append(b, readUpTo(ctx, s.p, kwx90HiBlk-1, 2*time.Second)...)
			if len(b) != kwx90HiBlk+3 || b[0] != 0x58 {
				return fail(rErr("lettura del blocco 0x%04X non riuscita", a))
			}
			data = append(data, b[3:]...)
		}
		if err := step(); err != nil {
			return fail(err)
		}
	}
	if string(data[kwx90ID:kwx90ID+5]) != kwx90o(m).typ {
		return nil, "", rErr("la radio è un altro modello (%s)", strings.TrimRight(string(data[kwx90ID:kwx90ID+5]), "\xff\x00 "))
	}
	prog(kwx90Size, kwx90Size, "Lettura completata")
	return data, "", nil
}

func (f kwx90Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	prog(0, kwx90Size, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	defer s.send([]byte{'E'})
	put := func(at int, frame []byte, full bool) error {
		prog(at, kwx90Size, "Scrittura…")
		if err := s.send(frame); err != nil {
			return err
		}
		if err := f.shake(ctx, s, full); err != nil {
			if err == errCancelled {
				return err
			}
			return rErr("la radio non ha accettato il blocco 0x%04X", at)
		}
		return nil
	}
	short := false // come CHIRP: resta vero dal primo blocco vuoto della prima parte
	for k := 0; k < kwx90LowN; k++ {
		a, at := kwx90LowAddr+k, k*kwx90LowBlk
		d := img[at : at+kwx90LowBlk]
		frame := []byte{'Z', 0x0F, byte(a >> 8), byte(a), 0xFF}
		if bytes.Equal(d, bytes.Repeat([]byte{0xFF}, kwx90LowBlk)) {
			short = true
		} else {
			frame = append(append([]byte{'W', 0x0F, byte(a >> 8), byte(a)}, d...), kwtkSum(d))
		}
		if err := put(at, frame, false); err != nil {
			return "", err
		}
	}
	for a := 1; a <= kwx90MidN; a++ {
		at := kwx90MidAt + (a-1)*kwx90MidBlk
		frame := append([]byte{'Y', 0x0F, byte(a), 0x00}, img[at:at+kwx90MidBlk]...)
		// come CHIRP: se nella prima parte non c'era nessun blocco vuoto, prima
		// della conferma della radio si manda anche un 06
		if err := put(at, frame, !short); err != nil {
			return "", err
		}
	}
	for k := 0; k < kwx90HiN; k++ {
		a := k * kwx90HiBlk
		at := kwx90HiAt + a
		d := img[at : at+kwx90HiBlk]
		frame := []byte{'[', 0x8F, byte(a >> 8), byte(a), kwx90HiBlk, 0xFF}
		if !bytes.Equal(d, bytes.Repeat([]byte{0xFF}, kwx90HiBlk)) {
			frame = append([]byte{'X', 0x8F, byte(a >> 8), byte(a), kwx90HiBlk}, d...)
		}
		if err := put(at, frame, false); err != nil {
			return "", err
		}
	}
	prog(kwx90Size, kwx90Size, "Scrittura completata")
	return "", nil
}
