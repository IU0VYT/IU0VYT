// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// tk8160.py (4.79).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.79 (punto 5): veicolari professionali Kenwood TK-7160, TK-8160 e TK-7162
// (tk8160.py di CHIRP).
//
// La memoria ha 128 posizioni fisiche da 32 byte. Quali sono in uso lo dice una
// tabella a parte (0x00E0, 128 voci da 4 byte: zona, numero del canale nella
// zona, zero, posizione fisica), riempita di seguito senza buchi e senza
// ordine; tre maschere di bit dicono quali zone e quali voci della tabella sono
// in uso, e ogni zona ha il conto dei suoi canali. Una zona esiste finché ha
// almeno un canale.
//
// TK-7160 / TK-8160: CHIRP mostra ogni zona come una radio a parte; qui la
// lista è quella delle 128 posizioni fisiche: un canale modificato resta nella
// sua zona con il suo numero, un canale nuovo entra nella zona del canale che
// lo precede nella lista (la prima zona della radio se non ce n'è; la zona 1
// se la radio è vuota) con il primo numero libero.
// TK-7162: 16 canali, senza zone: la posizione nella lista è il numero del
// canale, e la posizione fisica è la prima libera, come in CHIRP.
//
// Collegamento come le TK-x180: «PROGRAM» a 9600 baud 8N2 → 16, poi a 19200
// baud → 06; 02 → sigla di 8 byte; 06 → 06. Lettura: «hRDA» → 06, poi è la
// radio a mandare i blocchi, 'W' indirizzo(2) lunghezza dati oppure 'Z'
// indirizzo(2) lunghezza (blocco tutto a FF), ognuno confermato con 06, fino a
// 0x4000 byte. Scrittura: 'W' indirizzo(2) lunghezza dati → 06, a blocchi di
// 0x40 byte, solo da 0x0020 a 0x173F e da 0x17E0 a 0x311F. 'E' → 06 per uscire.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type kwx160Fam struct{}

// kwx160Opt: sigla con cui la radio si presenta (6 byte) e se ha le zone
type kwx160Opt struct {
	id    string
	zones bool
}

const kwx160Format = `
#seekto 0x0020;
u8 zoneflag[16];
#seekto 0x0030;
u8 flag1[16];
#seekto 0x0050;
u8 flag2[16];
#seekto 0x00E0;
struct {
    u8 zone;
    u8 memory;
    u8 zero;
    u8 slot;
} index[128];
#seekto 0x02E0;
struct {
    u8 used:1,
       unknown1:4,
       zoneaudiomode:2,
       optsigdecode:1;
    u8 count;
} zoneinfo[128];
#seekto 0x03E0;
struct {
    u8 number;
    u8 zone;
    lbcd rx_freq[4];
    lbcd tx_freq[4];
    u8 unknown1[2];
    ul16 rxtone;
    ul16 txtone;
    u8 unknown2_0:4,
       bcl:2,
       unknown2_01:1,
       wide:1;
    u8 beatshift:1,
       scrambler:1,
       highpower:1,
       scanadd:1,
       scramblercode:4;
    u8 unknown2_3:6,
       pttid:2;
    char name[8];
    u8 unknown3_0:7,
       compander:1;
    u8 unknown3_1:7,
       pttidmute:1;
    u8 optsig:3,
       unknown4:5;
    u8 unknown5[2];
} memories[128];
#seekto 0x14F0;
struct {
    char message1[32];
    char message2[32];
} messages;
#seekto 0x1730;
struct {
  char model[5];
  u8 variant;
} model;
#seekto 0x1820;
struct {
  u8 skey;
  u8 akey;
  u8 bkey;
  u8 ckey;
  u8 triangle;
  u8 rightup;
  u8 rightdn;
  u8 leftup;
  u8 leftdn;
} keys;
`

// TK-7162: in più il blocco delle impostazioni
const kwx162Format = kwx160Format + `
#seekto 0x17e5;
struct {
    u8 tot;
    u8 tot_pre;
    u8 tot_rekey;
    u8 tot_reset;
    u8 sql;
} settings;
`

const (
	kwx160Size    = 0x4000
	kwx160ID      = 0x1730
	kwx160N       = 128 // posizioni fisiche, voci della tabella, zone
	kwx160Blk     = 0x40
	kwx160Charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ 1234567890"
)

var (
	kwx160Mem = bwMust(kwx160Format)
	kwx162Mem = bwMust(kwx162Format)
	// parti della memoria che si scrivono nella radio (UPLOAD_RANGES di CHIRP)
	kwx160Ranges = [][2]int{{0x0020, 0x1740}, {0x17E0, 0x3120}}
)

func init() {
	// nell'ordine dell'elenco di CHIRP: prima la potenza alta
	pw := []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}}
	mk := func(id, model, class, ident string, lo, hi int64, slots int) *genModel {
		// due note intere (una per tipo di radio): ognuna è un testo solo da tradurre
		notes := "Radio professionale veicolare: si programma col cavo di programmazione Kenwood. 128 posizioni con nomi di 8 caratteri, " +
			"divise nelle zone della radio. La lista mostra le posizioni della memoria: un canale modificato resta nella sua zona con " +
			"il suo numero; un canale nuovo entra nella zona del canale che lo precede nella lista (la prima zona se non ce n'è) con " +
			"il primo numero libero. Segnalazione, compander, blocco del canale occupato e «beat shift» si conservano. Driver di CHIRP."
		if slots != kwx160N {
			notes = "Radio professionale veicolare: si programma col cavo di programmazione Kenwood. 16 canali con nomi di 8 caratteri. " +
				"Segnalazione, compander, blocco del canale occupato e «beat shift» si conservano. Driver di CHIRP."
		}
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: class, Name: "Kenwood " + model,
			Slots: slots, First: 1, NameMax: 8, Charset: kwx160Charset, Powers: pw,
			Bands: []band{{lo, hi}}, Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 9600,
			Fam: kwx160Fam{}, Opt: &kwx160Opt{id: ident, zones: slots == kwx160N},
			Notes: notes}
	}
	genRegister(
		mk("kw-tk7160k", "TK-7160K", "TK7160RadioK", "M66- \x02", 136000000, 174000000, kwx160N),
		mk("kw-tk7160m", "TK-7160M", "TK7160RadioM", "M66- \x04", 136000000, 174000000, kwx160N),
		mk("kw-tk8160k", "TK-8160K", "TK8160RadioK", "M67- \"", 400000000, 520000000, kwx160N),
		mk("kw-tk8160m", "TK-8160M", "TK8160RadioM", "M67- D", 400000000, 520000000, kwx160N),
		mk("kw-tk7162", "TK-7162", "TK7162Radio", "M7162\x00", 136000000, 174000000, 16),
	)
}

func kwx160o(m *genModel) *kwx160Opt { return m.Opt.(*kwx160Opt) }

// identGroup, identLast: l'ingresso in programmazione è quello delle TK-x180, ma
// in «Identifica» la famiglia ha un tentativo suo, in coda al giro: per le
// radio che c'erano già la ricerca resta quella di prima, con gli stessi tempi
func (kwx160Fam) identGroup() string { return "kwx160" }
func (kwx160Fam) identLast()         {}

func (kwx160Fam) layout(m *genModel) *bwEl {
	if !kwx160o(m).zones {
		return kwx162Mem
	}
	return kwx160Mem
}

func (kwx160Fam) Match(m *genModel, img []byte) bool {
	return len(img) == kwx160Size && string(img[kwx160ID:kwx160ID+6]) == kwx160o(m).id
}

// ent: voce numero k della tabella (zona, numero, posizione fisica); ok se è in uso
func (kwx160Fam) ent(img []byte, k int) (zone, num, slot int, ok bool) {
	e := kwx160Mem.F("index").I(k).Raw(img)
	zone, num, slot = int(e[0]), int(e[1]), int(e[3])
	return zone, num, slot, zone >= 1 && zone <= kwx160N
}

// find: voce della tabella e posizione fisica del canale della posizione i
// della lista (-1, -1 se non c'è)
func (f kwx160Fam) find(m *genModel, img []byte, i int) (entry, slot int) {
	zoned := kwx160o(m).zones
	for k := 0; k < kwx160N; k++ {
		z, n, s, ok := f.ent(img, k)
		if !ok || s >= kwx160N {
			continue
		}
		if (zoned && s == i) || (!zoned && z == 1 && n == i+1) {
			return k, s
		}
	}
	return -1, -1
}

func (kwx160Fam) rec(slot int) *bwEl { return kwx160Mem.F("memories").I(slot) }

// recount: maschere di bit e conti delle zone ricalcolati dalla tabella
// (recalculate_index_entry_bitmask di CHIRP)
func (f kwx160Fam) recount(img []byte) {
	var counts [kwx160N]int
	var flags, zflags [16]byte
	for k := 0; k < kwx160N; k++ {
		if z, _, _, ok := f.ent(img, k); ok {
			flags[k/8] |= 1 << (k % 8)
			counts[z-1]++
		}
	}
	zi := kwx160Mem.F("zoneinfo")
	for z, n := range counts {
		zi.I(z).F("used").SetBool(img, n > 0)
		zi.I(z).F("count").SetInt(img, int64(n))
		if n > 0 {
			zflags[z/8] |= 1 << (z % 8)
		}
	}
	copy(kwx160Mem.F("flag1").Raw(img), flags[:])
	copy(kwx160Mem.F("flag2").Raw(img), flags[:])
	copy(kwx160Mem.F("zoneflag").Raw(img), zflags[:])
}

// drop: toglie dalla tabella la voce k; al suo posto va l'ultima voce in uso
// secondo la maschera, così la tabella resta senza buchi (come CHIRP)
func (f kwx160Fam) drop(img []byte, k int) {
	last := k
	fl := kwx160Mem.F("flag1").Raw(img)
	for i := kwx160N - 1; i >= 0; i-- {
		if fl[i/8]>>(i%8)&1 == 1 {
			last = i
			break
		}
	}
	ix := kwx160Mem.F("index")
	if last != k {
		copy(ix.I(k).Raw(img), ix.I(last).Raw(img))
	}
	ix.I(last).Fill(img, 0xFF)
	f.recount(img)
}

func (f kwx160Fam) Get(m *genModel, img []byte, i int) *Chan {
	_, slot := f.find(m, img, i)
	if slot < 0 {
		return nil
	}
	r := f.rec(slot)
	c := &Chan{Rx: r.F("rx_freq").Int(img) * 10}
	c.Tx = c.Rx
	if bytes.Equal(r.F("tx_freq").Raw(img), []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		c.TxOff = true
	} else {
		c.Tx = r.F("tx_freq").Int(img) * 10
	}
	c.RxTone = kwx140ToneDec(r.F("rxtone").Int(img))
	c.TxTone = kwx140ToneDec(r.F("txtone").Int(img))
	c.Name = strings.TrimRight(r.F("name").Str(img), " \xff\x00")
	c.Power = m.powerSem(1 - int(r.F("highpower").Int(img)))
	c.Narrow = !r.F("wide").Bool(img)
	c.Scan = r.F("scanadd").Bool(img)
	return c
}

// Rec / PutRec: il record del canale di quella posizione (vuoto se non c'è).
// Un canale spostato prende zona e numero dalla nuova posizione (vedi Set)
func (f kwx160Fam) Rec(m *genModel, img []byte, i int) []byte {
	_, slot := f.find(m, img, i)
	if slot < 0 {
		return nil
	}
	return append([]byte{}, f.rec(slot).Raw(img)...)
}

func (f kwx160Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	_, slot := f.find(m, img, i)
	if slot < 0 || len(raw) != f.rec(slot).ByteLen() {
		return
	}
	r := f.rec(slot).Raw(img)
	num, zone := r[0], r[1]
	copy(r, raw)
	r[0], r[1] = num, zone
}

// place: zona, numero e posizione fisica di un canale nuovo nella posizione i
func (f kwx160Fam) place(m *genModel, img []byte, i int) (zone, num, slot int, err error) {
	bySlot := map[int]int{} // posizione fisica → zona
	usedNum := map[[2]int]bool{}
	first := 0
	for k := 0; k < kwx160N; k++ {
		if z, n, s, ok := f.ent(img, k); ok {
			bySlot[s] = z
			usedNum[[2]int{z, n}] = true
			if first == 0 || z < first {
				first = z
			}
		}
	}
	if !kwx160o(m).zones {
		// TK-7162: zona 1, il numero è la posizione, prima posizione fisica libera
		for s := 0; s < kwx160N; s++ {
			if _, used := bySlot[s]; !used {
				return 1, i + 1, s, nil
			}
		}
		return 0, 0, 0, fmt.Errorf("la memoria della radio è piena")
	}
	zone = first
	if zone == 0 {
		zone = 1
	}
	for s := i - 1; s >= 0; s-- {
		if z, used := bySlot[s]; used {
			zone = z
			break
		}
	}
	for num = 1; num <= kwx160N && usedNum[[2]int{zone, num}]; num++ {
	}
	if num > kwx160N {
		return 0, 0, 0, fmt.Errorf("il gruppo %d è pieno", zone)
	}
	return zone, num, i, nil
}

func (f kwx160Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	entry, slot := f.find(m, img, i)
	if c == nil {
		if slot >= 0 {
			f.rec(slot).Fill(img, 0xFF)
			f.drop(img, entry)
		}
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
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr%10 != 0 || fr/10 > 99999999 {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	isNew := slot < 0
	var zone, num int
	if isNew {
		if zone, num, slot, err = f.place(m, img, i); err != nil {
			return err
		}
		free := -1
		for k := 0; k < kwx160N; k++ {
			if _, _, _, ok := f.ent(img, k); !ok {
				free = k
				break
			}
		}
		if free < 0 {
			return fmt.Errorf("la memoria della radio è piena")
		}
		copy(kwx160Mem.F("index").I(free).Raw(img), []byte{byte(zone), byte(num), 0, byte(slot)})
		f.recount(img)
	} else {
		zone, num, _, _ = f.ent(img, entry)
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	r := f.rec(slot)
	r.F("number").SetInt(img, int64(num))
	r.F("zone").SetInt(img, int64(zone))
	r.F("rx_freq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("tx_freq").Fill(img, 0xFF)
	} else {
		r.F("tx_freq").SetInt(img, c.Tx/10)
	}
	r.F("rxtone").SetInt(img, int64(kwx180ToneEnc(rt)))
	r.F("txtone").SetInt(img, int64(kwx180ToneEnc(t)))
	r.F("wide").SetBool(img, !c.Narrow)
	r.F("highpower").SetInt(img, int64(1-m.powerIndex(c.Power)))
	r.F("scanadd").SetBool(img, c.Scan)
	r.F("name").SetStr(img, c.Name, ' ')
	if isNew {
		for _, k := range []string{"bcl", "beatshift", "pttid", "compander", "pttidmute", "optsig", "scrambler", "scramblercode"} {
			r.F(k).SetInt(img, 0)
		}
	} else if kwx160o(m).zones && r.F("optsig").Int(img) > 5 {
		// come CHIRP: una segnalazione che la radio non ha torna a «nessuna»
		r.F("optsig").SetInt(img, 0)
	}
	// byte fissi del canale, come li scrive CHIRP
	r.F("unknown1").SetRaw(img, []byte{0x02, 0x02})
	r.F("unknown2_0").SetInt(img, 0x0F)
	r.F("unknown2_01").SetInt(img, 0)
	r.F("unknown2_3").SetInt(img, 0)
	r.F("unknown3_0").SetInt(img, 0)
	r.F("unknown3_1").SetInt(img, 0)
	r.F("unknown4").SetInt(img, 0x1F)
	r.F("unknown5").Fill(img, 0xFF)
	return nil
}

// ---------------------------------------------------------------- collegamento

func (f kwx160Fam) open(ctx context.Context, m *genModel, port string) (*rawSess, error) {
	s, err := rawOpen(ctx, port, 9600)
	if err != nil {
		return nil, err
	}
	fail := func(e error) (*rawSess, error) {
		// 'E' alle due velocità: la radio esce dalla programmazione dovunque sia rimasta
		_ = s.p.SetBaud(9600)
		s.send([]byte{'E'})
		time.Sleep(50 * time.Millisecond)
		_ = s.p.SetBaud(19200)
		s.send([]byte{'E'})
		s.p.Close()
		if ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, genFail("Identificazione", e)
	}
	if err := setTwoStopBits(s.p); err != nil {
		s.p.Close()
		return nil, err
	}
	s.p.Purge()
	if err := s.send([]byte("PROGRAM")); err != nil {
		s.p.Close()
		return nil, err
	}
	b := readUpTo(ctx, s.p, 1, time.Second)
	if len(b) == 0 {
		return fail(errTimeout)
	}
	if b[0] != 0x16 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione veloce"))
	}
	if err := s.p.SetBaud(19200); err != nil {
		return fail(err)
	}
	if b = readUpTo(ctx, s.p, 1, time.Second); len(b) == 0 {
		return fail(errTimeout)
	}
	if b[0] != 0x06 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	s.send([]byte{0x02})
	id := readUpTo(ctx, s.p, 8, time.Second)
	if len(id) != 8 {
		return fail(errTimeout)
	}
	s.send([]byte{0x06})
	if b = readUpTo(ctx, s.p, 1, time.Second); len(b) == 0 {
		return fail(errTimeout)
	}
	if b[0] != 0x06 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	if string(id[:6]) != kwx160o(m).id {
		for _, x := range genModels {
			if xo, ok := x.Opt.(*kwx160Opt); ok && xo.id == string(id[:6]) {
				return fail(rErr("la radio è un altro modello: apri la scheda «%s»", x.Name))
			}
		}
		return fail(rErr("la radio è un altro modello (%s)", strings.TrimRight(string(id[:5]), "\xff\x00 ")))
	}
	return s, nil
}

// leave: 'E' e la sua conferma (la radio esce dalla programmazione)
func (kwx160Fam) leave(ctx context.Context, s *rawSess) {
	s.send([]byte{'E'})
	readUpTo(ctx, s.p, 1, time.Second)
}

func (f kwx160Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, kwx160Size, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	defer f.leave(ctx, s)
	fail := func(e error) ([]byte, string, error) {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		return nil, "", e
	}
	if err := s.send([]byte("hRDA")); err != nil {
		return nil, "", err
	}
	if b := readUpTo(ctx, s.p, 1, time.Second); len(b) != 1 || b[0] != 0x06 {
		return fail(genFail("Lettura", rErr("la radio ha rifiutato la lettura")))
	}
	data := make([]byte, 0, kwx160Size)
	for len(data) < kwx160Size {
		c := readUpTo(ctx, s.p, 1, time.Second)
		if len(c) != 1 {
			return fail(genFail("Lettura", errTimeout))
		}
		if c[0] == 'E' {
			break
		}
		if c[0] != 'Z' && c[0] != 'W' {
			return fail(rErr("risposta inattesa della radio"))
		}
		h := readUpTo(ctx, s.p, 3, time.Second)
		if len(h) != 3 {
			return fail(genFail("Lettura", errTimeout))
		}
		n := int(h[2])
		if c[0] == 'Z' {
			data = append(data, bytes.Repeat([]byte{0xFF}, n)...)
		} else {
			b := readUpTo(ctx, s.p, n, 2*time.Second)
			if len(b) != n {
				return fail(rErr("lettura del blocco 0x%04X non riuscita", int(h[0])<<8|int(h[1])))
			}
			data = append(data, b...)
		}
		if err := s.send([]byte{0x06}); err != nil {
			return nil, "", err
		}
		prog(min(len(data), kwx160Size), kwx160Size, "Lettura…")
	}
	if len(data) != kwx160Size {
		return fail(rErr("lettura incompleta: %d byte su %d", len(data), kwx160Size))
	}
	prog(kwx160Size, kwx160Size, "Lettura completata")
	return data, "", nil
}

func (f kwx160Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	prog(0, kwx160Size, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	defer f.leave(ctx, s)
	for _, rg := range kwx160Ranges {
		for a := rg[0]; a < rg[1]; a += kwx160Blk {
			n := min(kwx160Blk, rg[1]-a)
			prog(a, kwx160Size, "Scrittura…")
			if err := s.send(append([]byte{'W', byte(a >> 8), byte(a), byte(n)}, img[a:a+n]...)); err != nil {
				return "", err
			}
			b := readUpTo(ctx, s.p, 1, 2*time.Second)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			if len(b) != 1 || b[0] != 0x06 {
				return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
		}
	}
	prog(kwx160Size, kwx160Size, "Scrittura completata")
	return "", nil
}
