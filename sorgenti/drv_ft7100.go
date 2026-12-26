// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// ft7100.py (4.81).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.81 (punto 5): veicolare bibanda Yaesu FT-7100M, con il driver di CHIRP e,
// come CHIRP, limitata ai canali che la radio ha già.
//
// La memoria è una fila sola di 260 canali da 26 byte: prima i canali VHF che la
// radio ha in uso, poi i 10 limiti di scansione VHF, poi i canali UHF in uso e i
// 10 limiti UHF. Quanti siano i canali di ogni banda lo dicono quattro contatori
// in testa alla memoria; aggiungere un canale vorrebbe dire spostare tutto
// quello che segue e aggiornare contatori di cui si conosce solo una parte.
// Per questo qui, come in CHIRP, si lavora sui canali esistenti: si modificano,
// si cancellano (resta il posto, vuoto) e si riscrivono; i canali nuovi si
// creano dalla radio. Nella lista le posizioni da 1 a 120 sono la banda VHF e
// quelle da 121 a 240 la banda UHF (120 + il numero che si vede sulla radio).
//
// Copia: 9600 baud, blocchi da 32 byte. La radio manda (o riceve) prima il
// blocco con il suo nome, poi un blocco di 16 byte, poi 248 blocchi; ogni blocco
// è confermato con 06. Il cavo rimanda indietro tutto quello che il PC scrive.

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"
)

type ft71Fam struct{}

const ft7100Format = `
#seekto 0x20;
u8 nb_mem_used_vhf;
#seekto 0x22;
u8 nb_mem_used_vhf_and_limits;
#seekto 0x24;
u8 nb_mem_used_uhf;
#seekto 0x26;
u8 nb_mem_used_uhf_and_limits;
#seekto 576;
struct {
  u8   is_used:1,
       is_masked:1,
       is_skip:1,
       unknown11:3,
       show_name:1,
       is_split:1;
  u8   unknown2;
  ul32 freq_rx_Hz;
  ul32 freq_tx_Hz;
  ul16 offset_10khz;
  u8   unknown_band:4,
       tuning_step_index_1_2:4;
  u8   unknown51:2,
       is_offset_minus:1,
       is_offset_plus:1,
       unknown52:1,
       tone_mode_index:3;
  u8   tone_index;
  u8   dtcs_index;
  u8   is_mode_am:1,
       unknown71:2,
       is_packet96:1,
       unknown72:2,
       power_index:2;
  u8   unknown81:2,
       tuning_step_index_2_2:4,
       unknown82:2;
  char name[6];
  u8   unknown9;
  u8   unknownA;
} memory[260];
`

const (
	ft71Size   = 248 * 32
	ft71Block  = 32
	ft71Half   = 120 // posizioni della lista per ogni banda
	ft71Limits = 10  // limiti di scansione dopo i canali di ogni banda
	ft71IDAt   = 0x1EC0
)

var (
	ft71Mem = bwMust(ft7100Format)
	// blocco con il nome della radio: apre la copia e sta anche nella memoria
	ft71ID = []byte{'V', 'a', 'r', 't', 'e', 'x', ' ', 'S', 't', 'a', 'n', 'd', 'a', 'r', 'd', ' ', 'A', 'H', '0', '0', '3', 'M', ' ', 'M', '-', 'M', 'a', 'p', ' ', 'V', '0', '4'}
	// blocco di 16 byte che segue il nome: in lettura lo manda la radio, in
	// scrittura è sempre questo (come CHIRP)
	ft71Magic = []byte{0xEE, 0x77, 0x01, 0x00, 0x0E, 0x07, 0x0E, 0x07, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00}
	ft71Bands = [2]band{{108000000, 180000000}, {320000000, 999990000}}
	// attese della scrittura (come CHIRP): prima di ogni blocco, fra un byte e
	// l'altro, prima di una conferma
	ft71Gap = [3]time.Duration{35 * time.Millisecond, 1200 * time.Microsecond, 10 * time.Millisecond}
)

const ft71Charset = "!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^ _"

func init() {
	genRegister(&genModel{ID: "ys-ft7100", Vendor: "Yaesu", Model: "FT-7100M", RClass: "FT7100Radio", Name: "Yaesu FT-7100M",
		Slots: 2 * ft71Half, First: 1, Zones: 2, NameMax: 6, Charset: ft71Charset, HasScan: true,
		Powers: []genPower{{"Minima 5 W", 5, 3}, {"Bassa 10 W", 10, 2}, {"Media 20 W", 20, 1}, {"Alta 35 W", 35, 0}},
		Bands:  ft71Bands[:], NoTxOff: true, DCS: dtcsCodes, OneDCS: true, Baud: 9600, Fam: ft71Fam{},
		Notes: yaesuMobHow("[TONE] e [REV]", "[TONE]", "[REV] («CLONE RX»)",
			"Bibanda: le posizioni da 1 a 120 sono la banda VHF e quelle da 121 a 240 la banda UHF (120 + il numero che si vede sulla radio). "+
				"Da qui si modificano, si cancellano e si riscrivono i canali che la radio ha già: i canali nuovi si creano prima dalla radio. "+
				"La potenza alta indicata è quella in UHF; in VHF è più alta. ")})
}

func (ft71Fam) layout(m *genModel) *bwEl { return ft71Mem }

func (ft71Fam) Match(m *genModel, img []byte) bool {
	return len(img) == ft71Size && bytes.Equal(img[ft71IDAt:ft71IDAt+len(ft71ID)], ft71ID)
}

// noIdent: la copia parte dalla radio, che non risponde a nessuna richiesta
func (ft71Fam) noIdent() {}

// counts: canali in uso nelle due bande (0 se i contatori non sono credibili)
func (ft71Fam) counts(img []byte) (vhf, uhf int) {
	if len(img) != ft71Size {
		return 0, 0
	}
	vhf, uhf = int(img[0x20]), int(img[0x24])
	if vhf > ft71Half || uhf > ft71Half || vhf+uhf+2*ft71Limits > 260 {
		return 0, 0
	}
	return vhf, uhf
}

// idx: canale della memoria per la posizione i della lista; -1 se la radio non
// ha quel canale
func (f ft71Fam) idx(img []byte, i int) int {
	v, u := f.counts(img)
	h, p := i/ft71Half, i%ft71Half
	switch {
	case h == 0 && p < v:
		return p
	case h == 1 && p < u:
		return v + ft71Limits + p
	}
	return -1
}

func (f ft71Fam) rec(img []byte, i int) *bwEl {
	k := f.idx(img, i)
	if k < 0 {
		return nil
	}
	return ft71Mem.F("memory").I(k)
}

// le posizioni oltre i canali che la radio ha in uso non esistono
func (f ft71Fam) lockedSlotImg(m *genModel, img []byte, i int) bool { return f.idx(img, i) < 0 }

func (f ft71Fam) LockedImg(m *genModel, img []byte, i int, old, want *Chan) error {
	if want == nil {
		return nil
	}
	h := i / ft71Half
	name, lo := [2]string{"VHF", "UHF"}, [2]int{1, ft71Half + 1}
	if f.idx(img, i) < 0 {
		v, u := f.counts(img)
		n := [2]int{v, u}[h]
		return fmt.Errorf("in banda %s questa radio ha %d canali: quelli nuovi si creano prima dalla radio", name[h], n)
	}
	if want.Rx < ft71Bands[h].Lo || want.Rx > ft71Bands[h].Hi {
		return fmt.Errorf("le posizioni da %d a %d sono la metà %s della radio: %s MHz va nelle posizioni da %d a %d",
			lo[h], lo[h]+ft71Half-1, name[h], fmtMHz(want.Rx), lo[1-h], lo[1-h]+ft71Half-1)
	}
	return nil
}

// trySlot: posizione su cui provare un canale (vedi genTrySet): una della banda giusta
func (ft71Fam) trySlot(m *genModel, c *Chan) int {
	if c.Rx >= ft71Bands[1].Lo {
		return ft71Half
	}
	return 0
}

func ft71Tone(hz10 int) int {
	for k, t := range chirpTones {
		if t == hz10 {
			return k
		}
	}
	return -1
}

func ft71DCS(code int) int {
	for k, c := range dtcsCodes {
		if c == code {
			return k
		}
	}
	return -1
}

// toneOK: senza toni, subtono in trasmissione, subtono nei due versi, DCS nei
// due versi (non invertito)
func (ft71Fam) toneOK(t, r genTone) bool {
	if t.Inv || r.Inv {
		return false
	}
	switch {
	case t.Mode == "" && r.Mode == "":
		return true
	case t.Mode == "Tone" && r.Mode == "":
		return ft71Tone(t.Hz10) >= 0
	case t.Mode == "Tone" && r.Mode == "Tone":
		return t.Hz10 == r.Hz10 && ft71Tone(t.Hz10) >= 0
	case t.Mode == "DTCS" && r.Mode == "DTCS":
		return t.Code == r.Code && ft71DCS(t.Code) >= 0
	}
	return false
}
func (ft71Fam) fitBySet() {}

func (f ft71Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	d := c.Tx - c.Rx
	// CHIRP scrive lo scostamento in decine di kHz: uno scostamento che non lo è
	// qui diventa una frequenza di trasmissione separata
	return !f.toneOK(t, r) || (d != 0 && d >= -70000000 && d <= 70000000 && d%10000 != 0)
}

func (f ft71Fam) Rec(m *genModel, img []byte, i int) []byte {
	r := f.rec(img, i)
	if r == nil {
		return nil
	}
	return append([]byte{}, r.Raw(img)...)
}

func (f ft71Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if r := f.rec(img, i); r != nil && len(raw) == r.ByteLen() {
		r.SetRaw(img, raw)
	}
}

func (f ft71Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(img, i)
	if r == nil || !r.F("is_used").Bool(img) {
		return nil
	}
	c := &Chan{Rx: r.F("freq_rx_Hz").Int(img), Scan: !r.F("is_skip").Bool(img),
		Name: strings.TrimRight(r.F("name").Str(img), " ")}
	c.Tx = c.Rx
	off := r.F("offset_10khz").Int(img) * 10000
	switch {
	case r.F("is_offset_plus").Bool(img):
		c.Tx = c.Rx + off
	case r.F("is_offset_minus").Bool(img):
		c.Tx = c.Rx - off
	case r.F("is_split").Bool(img):
		c.Tx = r.F("freq_tx_Hz").Int(img)
	}
	tone, dcs := int(r.F("tone_index").Int(img)), int(r.F("dtcs_index").Int(img))
	switch r.F("tone_mode_index").Int(img) {
	case 1:
		if tone < len(chirpTones) {
			c.TxTone = fmtTone(chirpTones[tone])
		}
	case 2, 3: // 3 = subtono con il campanello
		if tone < len(chirpTones) {
			c.TxTone = fmtTone(chirpTones[tone])
			c.RxTone = c.TxTone
		}
	case 4:
		if dcs < len(dtcsCodes) {
			c.TxTone = genTone{Mode: "DTCS", Code: dtcsCodes[dcs]}.String()
			c.RxTone = c.TxTone
		}
	}
	c.Power = m.powerSem(int(r.F("power_index").Int(img)))
	return c
}

func (f ft71Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(img, i)
	if r == nil {
		if c == nil {
			return nil
		}
		return f.LockedImg(m, img, i, nil, c)
	}
	if c == nil {
		// come CHIRP: il canale cancellato resta al suo posto, vuoto e azzerato
		// (subtono 88,5 Hz); potenza e scostamento memorizzato restano
		for _, n := range []string{"is_used", "is_skip", "show_name", "is_split", "freq_rx_Hz", "freq_tx_Hz", "tuning_step_index_1_2",
			"is_offset_minus", "is_offset_plus", "tone_mode_index", "dtcs_index", "is_mode_am"} {
			r.F(n).SetInt(img, 0)
		}
		r.F("tone_index").SetInt(img, int64(ft71Tone(885)))
		r.F("name").SetStr(img, "", ' ')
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
	if !f.toneOK(t, rt) {
		if (t.Mode == "Tone" && ft71Tone(t.Hz10) < 0) || (t.Mode == "DTCS" && ft71DCS(t.Code) < 0) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
		return fmt.Errorf("la radio non ha questa combinazione di toni")
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr > 0xFFFFFFFF {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	name := m.cleanName(c.Name)
	if len(name) > 6 {
		name = name[:6]
	}
	// come CHIRP: del canale restano il subtono e il codice DCS memorizzati
	// (quando non si usano), lo scostamento memorizzato, il passo e il resto
	var plus, minus, split int64
	tx := c.Tx
	off := r.F("offset_10khz").Int(img)
	switch d := c.Tx - c.Rx; {
	case d == 0:
	case d > 0 && d <= 70000000 && d%10000 == 0:
		plus, off = 1, d/10000
	case d < 0 && d >= -70000000 && d%10000 == 0:
		minus, off = 1, -d/10000
	default: // trasmissione su una frequenza separata
		split = 1
	}
	old := r.F("tone_mode_index").Int(img)
	var tm int64
	switch {
	case t.Mode == "Tone" && rt.Mode == "":
		tm = 1
		r.F("tone_index").SetInt(img, int64(ft71Tone(t.Hz10)))
	case t.Mode == "Tone":
		tm = 2
		if old == 3 { // il campanello resta
			tm = 3
		}
		r.F("tone_index").SetInt(img, int64(ft71Tone(t.Hz10)))
	case t.Mode == "DTCS":
		tm = 4
		r.F("dtcs_index").SetInt(img, int64(ft71DCS(t.Code)))
	}
	// l'AM resta solo se il canale resta nella banda aeronautica
	am := r.F("is_used").Bool(img) && r.F("is_mode_am").Bool(img) && c.Rx < 137000000
	r.F("name").SetStr(img, name, ' ')
	r.F("show_name").SetBool(img, strings.TrimSpace(name) != "")
	r.F("freq_rx_Hz").SetInt(img, c.Rx)
	r.F("freq_tx_Hz").SetInt(img, tx)
	r.F("offset_10khz").SetInt(img, off)
	r.F("is_offset_plus").SetInt(img, plus)
	r.F("is_offset_minus").SetInt(img, minus)
	r.F("is_split").SetInt(img, split)
	r.F("tone_mode_index").SetInt(img, tm)
	r.F("is_mode_am").SetBool(img, am)
	r.F("power_index").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("is_skip").SetBool(img, !c.Scan)
	r.F("is_used").SetInt(img, 1)
	return nil
}

// ---------------------------------------------------------------- collegamento

// ft71Send: byte mandati uno alla volta (la radio ne perde se arrivano di
// seguito), poi il loro ritorno lungo il cavo
func ft71Send(ctx context.Context, s *rawSess, data []byte, first bool) error {
	if err := s.sleep(ft71Gap[0]); err != nil {
		return err
	}
	for _, c := range data {
		if err := s.send([]byte{c}); err != nil {
			return err
		}
		if err := s.sleep(ft71Gap[1]); err != nil {
			return err
		}
	}
	echo := readUpTo(ctx, s.p, len(data), 3*time.Second)
	if ctx.Err() != nil {
		return errCancelled
	}
	if bytes.Equal(echo, data) {
		return nil
	}
	if first {
		// niente ritorno, oppure al suo posto è arrivata già la conferma della radio
		return genFail("Collegamento", rErr("il cavo non rimanda indietro i dati: controlla il cavo e che la radio sia accesa in modalità «CLONE»"))
	}
	return rErr("risposta inattesa della radio")
}

func ft71Ack(ctx context.Context, s *rawSess) error {
	if err := s.sleep(ft71Gap[2]); err != nil {
		return err
	}
	return ft71Send(ctx, s, []byte{0x06}, false)
}

func ft71WaitAck(ctx context.Context, s *rawSess, first bool) error {
	b := readUpTo(ctx, s.p, 1, 3*time.Second)
	if ctx.Err() != nil {
		return errCancelled
	}
	if len(b) == 0 {
		if first {
			return genFail("Collegamento", rErr("la radio non conferma i dati: mettila in modalità «CLONE» e premi %s prima di avviare la scrittura", "[REV]"))
		}
		return rErr("la radio non ha confermato")
	}
	if b[0] != 0x06 {
		return rErr("risposta inattesa della radio (%02X) durante la scrittura", b[0])
	}
	return nil
}

func (f ft71Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, ft71Size, "In attesa della radio: avvia l'invio sulla radio…")
	var head []byte
	for try := 0; try < 60 && len(head) < ft71Block; try++ {
		b := readUpTo(ctx, s.p, ft71Block-len(head), time.Second)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(b) == 0 && len(head) > 0 {
			break
		}
		head = append(head, b...)
	}
	if len(head) == 0 {
		return nil, "", genFail("Collegamento", rErr("la radio non ha inviato nulla: mettila in modalità «CLONE» e premi %s dopo aver avviato la lettura", "[TONE]"))
	}
	if !bytes.Equal(head, ft71ID) {
		if len(head) > 8 {
			head = head[:8]
		}
		return nil, "", rErr("la radio è un altro modello (identificativo % X)", head)
	}
	if err := ft71Ack(ctx, s); err != nil {
		return nil, "", err
	}
	// blocco di 16 byte: è sempre lo stesso e non fa parte della memoria
	if b := readUpTo(ctx, s.p, 16, 3*time.Second); len(b) != 16 {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		return nil, "", rErr("lettura incompleta: %d byte su %d", len(b), 16)
	}
	if err := ft71Ack(ctx, s); err != nil {
		return nil, "", err
	}
	data := make([]byte, 0, ft71Size)
	for len(data) < ft71Size {
		b := readUpTo(ctx, s.p, ft71Block, 3*time.Second)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		data = append(data, b...)
		if len(b) < ft71Block {
			return nil, "", rErr("lettura incompleta: %d byte su %d", len(data), ft71Size)
		}
		if err := ft71Ack(ctx, s); err != nil {
			return nil, "", err
		}
		prog(len(data), ft71Size, "Lettura…")
	}
	if err := ft71Ack(ctx, s); err != nil {
		return nil, "", err
	}
	if !f.Match(m, data) {
		return nil, "", rErr("la radio è un altro modello (identificativo % X)", data[ft71IDAt:ft71IDAt+8])
	}
	prog(ft71Size, ft71Size, "Lettura completata")
	return data, "", nil
}

func (f ft71Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, ft71Size, "Collegamento con la radio…")
	readUpTo(ctx, s.p, 256, 200*time.Millisecond) // quello che è rimasto sulla linea
	if ctx.Err() != nil {
		return "", errCancelled
	}
	if err := ft71Send(ctx, s, ft71ID, true); err != nil {
		return "", err
	}
	if err := ft71WaitAck(ctx, s, true); err != nil {
		return "", err
	}
	if err := ft71Send(ctx, s, ft71Magic, false); err != nil {
		return "", err
	}
	if err := ft71WaitAck(ctx, s, false); err != nil {
		return "", err
	}
	for a := 0; a < ft71Size; a += ft71Block {
		if err := ft71Send(ctx, s, img[a:a+ft71Block], false); err != nil {
			return "", err
		}
		if err := ft71WaitAck(ctx, s, false); err != nil {
			return "", err
		}
		prog(a+ft71Block, ft71Size, "Scrittura…")
	}
	prog(ft71Size, ft71Size, "Scrittura completata")
	return "", nil
}

// tryUndecided (4.88): i canali sono quelli che la radio ha già; la prova di scrittura su una memoria vuota
// non decide (genTrySet)
func (ft71Fam) tryUndecided() {}
