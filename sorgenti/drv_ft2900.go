// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft2900.py (4.54).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.54 (punto 5): veicolari Yaesu 144 MHz FT-2900 e FT-1900 (R, E e con la
// trasmissione estesa), con il driver di CHIRP. La copia parte dalla radio.
// 19200 baud; la radio manda per prima cosa un blocco di 10 byte che dice la
// versione, poi 250 blocchi da 32 byte senza conferme e in coda un byte con la
// somma. Tutto quello che si manda torna indietro come eco.
//
// La memoria (8000 byte) non contiene il blocco della versione. CHIRP ha una
// scheda per versione e in ognuna accetta solo il suo blocco (quella della
// versione europea è spenta). Qui la scheda è una sola: il blocco che la radio
// dichiara in lettura va nei metadati del file («iu0vyt_ft2900_id») e in
// scrittura si rimanda quello; senza metadati vale quello della versione R,
// come nella scheda di CHIRP (o quello della versione modificata, se il file
// viene dalla scheda di CHIRP per quella versione).
//
// 200 canali (0-199), nomi di 6 caratteri, subtoni e DCS anche diversi fra
// trasmissione e ricezione, trasmissione su una frequenza qualsiasi, quattro
// potenze. Frequenza in kHz: i 500 Hz dei canali a 12,5 kHz si ricavano dal
// passo di sintonia del canale (12,5 kHz) e dall'ultima cifra (2 o 7).
//
// Differenze volute rispetto a CHIRP: un canale nuovo a 12,5 kHz prende il
// passo di 12,5 kHz (in CHIRP il passo va scelto a mano, altrimenti il canale
// si rilegge 500 Hz più in basso); la scansione preferenziale di un canale
// modificato che resta nella scansione si conserva.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ft29Fam struct{}

const ft2900Format = `
#seekto 0x06e4;
struct {
  u8 even_pskip:1,
     even_skip:1,
     even_valid:1,
     even_masked:1,
     odd_pskip:1,
     odd_skip:1,
     odd_valid:1,
     odd_masked:1;
} flags[128];

struct {
  u8 unknown0:2,
     isnarrow:1,
     unknown1:5;
  u8 unknown2:2,
     duplex:2,
     unknown3:1,
     step:3;
  bbcd freq[3];
  u8 power:2,
     unknown4:3,
     tmode:3;
  u8 name[6];
  bbcd offset[3];
  u8 ctonesplitflag:1,
     ctone:7;
  u8 rx_dtcssplitflag:1,
     rx_dtcs:7;
  u8 unknown5;
  u8 rtonesplitflag:1,
     rtone:7;
  u8 dtcssplitflag:1,
     dtcs:7;
} memory[200];
`

const (
	ft29Size   = 8000
	ft29MetaID = "iu0vyt_ft2900_id" // blocco della versione dichiarato dalla radio (10 numeri)
	// alfabeto dei nomi (posizione = codice; lo spazio c'è due volte, si scrive il primo)
	ft29Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ +-/?C[] _"
)

var (
	ft29Mem = bwMust(ft2900Format)
	// blocchi della versione: R, E, R con la trasmissione estesa
	ft29IDs = [][]byte{
		{0x56, 0x43, 0x32, 0x33, 0x00, 0x02, 0x46, 0x01, 0x01, 0x01},
		{0x56, 0x43, 0x32, 0x33, 0x00, 0x02, 0x41, 0x02, 0x01, 0x01},
		{0x56, 0x43, 0x32, 0x33, 0x00, 0x02, 0xC7, 0x01, 0x01, 0x01},
	}
	// attese di CHIRP (non si accorciano senza una misura su una radio vera)
	ft29BlockWait = 30 * time.Millisecond
	ft29IDWait    = 200 * time.Millisecond
)

func init() {
	genRegister(&genModel{ID: "ys-ft2900", Vendor: "Yaesu", Model: "FT-2900R/1900R", RClass: "FT2900Radio", Name: "Yaesu FT-2900 / FT-1900",
		Slots: 200, First: 0, NameMax: 6, Charset: "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ +-/?[]_",
		Powers: []genPower{{"Alta 75 W", 75, 0}, {"Media 30 W", 30, 1}, {"Bassa 10 W", 10, 2}, {"Minima 5 W", 5, 3}},
		Bands:  []band{{136000000, 174000000}}, Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 19200, Fam: ft29Fam{},
		Notes: yaesuNote(200, 6, 19200) + ft18How("[LOW(A/N)]",
			"Se «--WAIT--» non compare, la radio è bloccata: tieni premuto il tasto rosso del blocco e ricomincia. "+
				"Una sola scheda per FT-2900R, FT-2900E, FT-1900R, FT-1900E e per le radio con la trasmissione estesa: il programma ricorda la versione dichiarata dalla radio in lettura e la usa in scrittura; "+
				"scrivi in una radio solo la memoria letta da una radio della stessa versione. La potenza alta della FT-1900 è 55 W. ")})
}

func (ft29Fam) layout(m *genModel) *bwEl { return ft29Mem }
func (ft29Fam) rec(i int) *bwEl          { return ft29Mem.F("memory").I(i) }

// flag: una delle voci del canale nella tabella dei bit (valid, masked, skip,
// pskip). I nomi sono quelli di CHIRP: i canali dispari usano i campi «even»
func (ft29Fam) flag(i int, name string) *bwEl {
	half := "odd_"
	if i%2 == 1 {
		half = "even_"
	}
	return ft29Mem.F("flags").I(i / 2).F(half + name)
}

func (f ft29Fam) Rec(m *genModel, img []byte, i int) []byte {
	var fl byte
	for k, n := range []string{"skip", "pskip"} {
		if f.flag(i, n).Bool(img) {
			fl |= 1 << k
		}
	}
	return append(append([]byte{}, f.rec(i).Raw(img)...), fl)
}

func (f ft29Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if n := f.rec(i).ByteLen(); len(raw) == n+1 {
		f.rec(i).SetRaw(img, raw[:n])
		f.flag(i, "skip").SetBool(img, raw[n]&1 != 0)
		f.flag(i, "pskip").SetBool(img, raw[n]&2 != 0)
		f.flag(i, "valid").SetBool(img, true)
		f.flag(i, "masked").SetBool(img, true)
	}
}

func (ft29Fam) Match(m *genModel, img []byte) bool { return len(img) == ft29Size }

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft29Fam) noIdent() {}

// tmode: modo dei toni → valore nella radio e bit «toni diversi» (1 subtoni,
// 2 DCS); -1 se la radio non ha quella combinazione. 0 nessuno, 1 subtono,
// 2 subtono e squelch, 3 DCS, (4 squelch rovesciato), 5 DCS solo in
// trasmissione, 6 subtono → DCS, 7 DCS → subtono
func (ft29Fam) tmode(t, r genTone) (int64, int) {
	switch {
	case t.Inv || r.Inv:
		return -1, 0
	case t.Mode == "Tone" && r.Mode == "Tone" && t.Hz10 != r.Hz10:
		return 2, 1
	case t.Mode == "DTCS" && r.Mode == "DTCS" && t.Code != r.Code:
		return 3, 2
	}
	switch k := ft60Tmode(t, r); k {
	case 4:
		return 3, 0
	case 0, 1, 2, 5, 6, 7:
		return k, 0
	}
	return -1, 0
}

func (f ft29Fam) toneOK(t, r genTone) bool { k, _ := f.tmode(t, r); return k >= 0 }
func (ft29Fam) fitBySet()                  {}

// khz: frequenza → kHz memorizzati e «a 12,5 kHz» (i 500 Hz sottintesi)
func (ft29Fam) khz(hz int64) (k int64, half, ok bool) {
	k = hz / 1000
	switch d := k % 10; {
	case hz <= 0 || k > 999999:
	case hz%1000 == 0:
		return k, false, true
	case hz%1000 == 500 && (d == 2 || d == 7):
		return k, true, true
	}
	return 0, false, false
}

// chirpInvalid: combinazioni che la radio non ha e canali a 12,5 kHz (in CHIRP
// vanno scritti scegliendo a mano il passo di sintonia)
func (f ft29Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	k, _ := f.tmode(t, r)
	return k < 0 || c.Rx%1000 != 0
}

func (f ft29Fam) used(img []byte, i int) bool {
	return f.rec(i).Raw(img)[0] != 0xFF && f.flag(i, "valid").Bool(img) && f.flag(i, "masked").Bool(img)
}

// tones: indici di subtoni e DCS memorizzati nel canale (rtone, ctone, dtcs,
// rx_dtcs); un valore fuori elenco vale 100,0 Hz e 023, come in CHIRP
func (f ft29Fam) tones(img []byte, i int) (rt, ct, d, rd int64) {
	r := f.rec(i)
	tn := func(k string) int64 {
		if v := r.F(k).Int(img); int(v) < len(chirpTones) {
			return v
		}
		return icomIndex(chirpTones, 1000)
	}
	dc := func(k string) int64 {
		if v := r.F(k).Int(img); int(v) < len(dtcsCodes) {
			return v
		}
		return 0
	}
	return tn("rtone"), tn("ctone"), dc("dtcs"), dc("rx_dtcs")
}

func (f ft29Fam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	c := &Chan{Rx: r.F("freq").Int(img) * 1000}
	if d := r.F("freq").Int(img) % 10; r.F("step").Int(img) == 2 && (d == 2 || d == 7) {
		c.Rx += 500
	}
	c.Tx = c.Rx
	off := yaesuRound(r.F("offset").Int(img) * 1000)
	switch r.F("duplex").Int(img) {
	case 1:
		c.Tx = c.Rx - off
	case 2:
		c.Tx = c.Rx + off
	case 3:
		c.Tx = off
	}
	rt, ct, d, rd := f.tones(img, i)
	rtone, ctone := fmtTone(chirpTones[rt]), fmtTone(chirpTones[ct])
	dcs, rdcs := fmt.Sprintf("D%03dN", dtcsCodes[d]), fmt.Sprintf("D%03dN", dtcsCodes[rd])
	switch r.F("tmode").Int(img) {
	case 1:
		c.TxTone = rtone
		if rt != ct {
			c.RxTone = ctone
		}
	case 2:
		c.TxTone, c.RxTone = ctone, ctone
		if rt != ct {
			c.TxTone = rtone
		}
	case 3:
		c.TxTone, c.RxTone = dcs, rdcs
	case 5:
		c.TxTone = dcs
	case 6:
		c.TxTone, c.RxTone = rtone, rdcs
	case 7:
		c.TxTone, c.RxTone = dcs, ctone
	}
	c.Power = m.powerSem(3 - int(r.F("power").Int(img)))
	c.Narrow = r.F("isnarrow").Bool(img)
	// («pskip» è la scansione preferenziale: il canale viene esplorato)
	c.Scan = f.flag(i, "pskip").Bool(img) || !f.flag(i, "skip").Bool(img)
	if name := r.F("name").Raw(img); name[0]&0x80 != 0 {
		var sb strings.Builder
		for _, b := range name {
			if b &= 0x7F; b == 0x7F {
				break
			} else if int(b) < len(ft29Chars) {
				sb.WriteByte(ft29Chars[b])
			}
		}
		c.Name = strings.TrimSpace(sb.String())
	}
	return c
}

func (f ft29Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	valid, masked := f.flag(i, "valid"), f.flag(i, "masked")
	if c == nil {
		// come CHIRP: un canale già nascosto diventa «non valido», uno visibile si nasconde
		switch {
		case !valid.Bool(img):
			r.SetRaw(img, bytes.Repeat([]byte{0xFF}, r.ByteLen()))
			masked.SetBool(img, false)
		case !masked.Bool(img):
			valid.SetBool(img, false)
		default:
			masked.SetBool(img, false)
		}
		return nil
	}
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rxt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tmode, split := f.tmode(t, rxt)
	if tmode < 0 {
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	khz, half, ok := f.khz(c.Rx)
	if !ok {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// come CHIRP: subtoni, DCS, passo e scostamento memorizzati di un canale che
	// c'è già restano; una posizione vuota riparte da 88,5 Hz, 023 e 600 kHz
	was := f.used(img, i)
	rt, ct, d, rd := int64(8), int64(8), int64(0), int64(0)
	step, koff, kdup, pskip := int64(0), int64(600), int64(0), false
	if was {
		rt, ct, d, rd = f.tones(img, i)
		step, pskip = r.F("step").Int(img), f.flag(i, "pskip").Bool(img)
		if o := r.F("offset").Int(img); o <= 999999 {
			koff = o
		}
		if r.F("tmode").Int(img) == 4 && tmode == 0 {
			tmode = 4 // squelch a subtono rovesciato: resta
		}
	}
	tn := func(g genTone) (int64, error) {
		if k := icomIndex(chirpTones, g.Hz10); k >= 0 {
			return k, nil
		}
		return 0, fmt.Errorf("tono non disponibile su questa radio")
	}
	dc := func(g genTone) (int64, error) {
		if k := icomIndex(dtcsCodes, g.Code); k >= 0 {
			return k, nil
		}
		return 0, fmt.Errorf("tono non disponibile su questa radio")
	}
	switch {
	case split == 1: // subtoni diversi
		if rt, err = tn(t); err == nil {
			ct, err = tn(rxt)
		}
	case split == 2: // DCS diversi
		if d, err = dc(t); err == nil {
			rd, err = dc(rxt)
		}
	case tmode == 1 || tmode == 2: // un solo subtono
		rt, err = tn(t)
		ct = rt
		rd = d
	case tmode == 3: // un solo DCS
		d, err = dc(t)
		rd, ct = d, rt
	case tmode == 5:
		d, err = dc(t)
	case tmode == 6:
		if rt, err = tn(t); err == nil {
			rd, err = dc(rxt)
		}
	case tmode == 7:
		if d, err = dc(t); err == nil {
			ct, err = tn(rxt)
		}
	default: // nessun tono: CHIRP riallinea i due subtoni e i due DCS
		ct, rd = rt, d
	}
	if err != nil {
		return err
	}
	switch dlt := c.Tx - c.Rx; {
	case dlt == 0:
	case dlt >= -70000000 && dlt <= 70000000 && yaesuRound(dlt/1000*1000) == dlt:
		koff, kdup = dlt/1000, 2
		if dlt < 0 {
			koff, kdup = -dlt/1000, 1
		}
	default: // trasmissione su una frequenza separata
		if c.Tx <= 0 || c.Tx/1000 > 999999 || yaesuRound(c.Tx/1000*1000) != c.Tx {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Tx))
		}
		koff, kdup = c.Tx/1000, 3
	}
	// passo di sintonia: 12,5 kHz per un canale a 12,5 kHz; un canale che non lo
	// è più non può tenere quel passo se i kHz finiscono per 2 o 7
	switch k10 := khz % 10; {
	case half:
		step = 2
	case step == 2 && (k10 == 2 || k10 == 7):
		step = 0
	}
	// da qui in poi nessun errore: il canale si scrive tutto o per niente
	for _, k := range []string{"unknown0", "unknown1", "unknown2", "unknown3", "unknown4", "unknown5",
		"ctonesplitflag", "rx_dtcssplitflag", "rtonesplitflag", "dtcssplitflag"} {
		r.F(k).SetInt(img, 0)
	}
	valid.SetBool(img, true)
	masked.SetBool(img, true)
	r.F("freq").SetInt(img, khz)
	r.F("offset").SetInt(img, koff)
	r.F("duplex").SetInt(img, kdup)
	r.F("tmode").SetInt(img, tmode)
	r.F("rtone").SetInt(img, rt)
	r.F("ctone").SetInt(img, ct)
	r.F("dtcs").SetInt(img, d)
	r.F("rx_dtcs").SetInt(img, rd)
	r.F("rtonesplitflag").SetBool(img, split == 1)
	r.F("dtcssplitflag").SetBool(img, split == 2)
	r.F("isnarrow").SetBool(img, c.Narrow)
	r.F("step").SetInt(img, step)
	r.F("power").SetInt(img, int64(3-m.powerIndex(c.Power)))
	enc := bytes.Repeat([]byte{0xFF}, 6)
	if name := m.cleanName(c.Name); strings.TrimSpace(name) != "" {
		for k := range enc {
			enc[k] = byte(strings.IndexByte(ft29Chars, ' '))
			if k < len(name) {
				if p := strings.IndexByte(ft29Chars, name[k]); p >= 0 {
					enc[k] = byte(p)
				}
			}
		}
		enc[0] |= 0x80 // sul display il nome al posto della frequenza
	}
	r.F("name").SetRaw(img, enc)
	// la scansione preferenziale di un canale che resta nella scansione si conserva
	f.flag(i, "pskip").SetBool(img, c.Scan && pskip)
	f.flag(i, "skip").SetBool(img, !c.Scan)
	return nil
}

// ft29Send: invio; quello che si manda deve tornare indietro uguale
func ft29Send(s *rawSess, data []byte) error {
	if err := s.send(data); err != nil {
		return err
	}
	echo := readUpTo(s.ctx, s.p, len(data), time.Second)
	if s.ctx.Err() != nil {
		return errCancelled
	}
	if !bytes.Equal(echo, data) {
		return rErr("la radio non rimanda indietro i dati: la scrittura si è fermata")
	}
	return nil
}

// ft29IDOf: il blocco della versione uguale a b fra quelli conosciuti (nil se non c'è)
func ft29IDOf(b []byte) []byte {
	for _, id := range ft29IDs {
		if bytes.Equal(b, id) {
			return id
		}
	}
	return nil
}

// ft29MetaBlock: il blocco della versione per la scrittura: quello dichiarato
// dalla radio nell'ultima lettura (metadati del file); senza, quello della
// scheda di CHIRP da cui viene il file (R, oppure R con la trasmissione estesa)
func ft29MetaBlock(meta map[string]interface{}) []byte {
	var b []byte
	switch v := meta[ft29MetaID].(type) {
	case []interface{}:
		for _, x := range v {
			if n, ok := x.(float64); ok && n >= 0 && n <= 255 {
				b = append(b, byte(n))
			}
		}
	case []int:
		for _, n := range v {
			if n >= 0 && n <= 255 {
				b = append(b, byte(n))
			}
		}
	}
	if id := ft29IDOf(b); id != nil {
		return id
	}
	if rc, _ := meta["rclass"].(string); rc == "FT2900ModRadio" {
		return ft29IDs[2]
	}
	return ft29IDs[0]
}

func (f ft29Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	img, _, note, err := f.DownloadMeta(ctx, m, port, prog)
	return img, note, err
}

// DownloadMeta: come Download, con il blocco della versione nei metadati del file
func (f ft29Fam) DownloadMeta(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, map[string]interface{}, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, nil, "", err
	}
	defer s.p.Close()
	prog(0, ft29Size, "In attesa della radio: avvia l'invio sulla radio…")
	var head []byte
	for try := 0; try < 30 && len(head) < 10; try++ {
		b := readUpTo(ctx, s.p, 10-len(head), time.Second)
		if ctx.Err() != nil {
			return nil, nil, "", errCancelled
		}
		if len(b) == 0 && len(head) > 0 {
			break
		}
		head = append(head, b...)
	}
	if len(head) == 0 {
		return nil, nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "[MHz(SET)]"))
	}
	id := ft29IDOf(head)
	if id == nil {
		if len(head) < 5 {
			return nil, nil, "", rErr("risposta della radio non valida (% X)", head)
		}
		return nil, nil, "", rErr("la radio è un altro modello (identificativo % X)", head[:5])
	}
	if err := ft29Send(s, []byte{0x06}); err != nil {
		return nil, nil, "", err
	}
	img := make([]byte, 0, ft29Size)
	for len(img) < ft29Size {
		prog(len(img), ft29Size, "Lettura…")
		if err := s.sleep(ft29BlockWait); err != nil {
			return nil, nil, "", err
		}
		b := readUpTo(ctx, s.p, 32, time.Second)
		if ctx.Err() != nil {
			return nil, nil, "", errCancelled
		}
		if len(b) != 32 {
			return nil, nil, "", rErr("lettura incompleta: %d byte su %d", len(img)+len(b), ft29Size)
		}
		img = append(img, b...)
	}
	sum := readUpTo(ctx, s.p, 1, time.Second)
	if ctx.Err() != nil {
		return nil, nil, "", errCancelled
	}
	if len(sum) != 1 || sum[0] != ft28Sum(id)+ft28Sum(img) {
		return nil, nil, "", rErr("somma di controllo errata: ripeti la lettura")
	}
	prog(ft29Size, ft29Size, "Lettura completata")
	blk := make([]int, len(id))
	for k, x := range id {
		blk[k] = int(x)
	}
	return img, map[string]interface{}{ft29MetaID: blk}, "", nil
}

func (f ft29Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != ft29Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ft29Size, "Collegamento con la radio…")
	// come CHIRP: se la radio sta già mandando qualcosa non è in ricezione
	if b := readUpTo(ctx, s.p, 256, time.Second); len(b) > 0 {
		return "", rErr("risposta inattesa della radio (%02X) durante la scrittura", b[0])
	}
	if ctx.Err() != nil {
		return "", errCancelled
	}
	noAck := genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "[D/MR(MW)] («--WAIT--»)"))
	id := ft29MetaBlock(imgMeta(ctx))
	if err := ft29Send(s, id); err != nil {
		if err != errCancelled {
			return "", noAck
		}
		return "", err
	}
	if err := s.sleep(ft29IDWait); err != nil {
		return "", err
	}
	if ack := readUpTo(ctx, s.p, 300, time.Second); !bytes.Equal(ack, []byte{0x06}) {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		return "", noAck
	}
	sum := ft28Sum(id)
	for a := 0; a < ft29Size; a += 32 {
		prog(a, ft29Size, "Scrittura…")
		if err := ft29Send(s, img[a:a+32]); err != nil {
			return "", err
		}
		if err := s.sleep(ft29BlockWait); err != nil {
			return "", err
		}
		sum += ft28Sum(img[a : a+32])
	}
	if err := ft29Send(s, []byte{sum}); err != nil {
		return "", err
	}
	prog(ft29Size, ft29Size, "Scrittura completata")
	return "", nil
}
