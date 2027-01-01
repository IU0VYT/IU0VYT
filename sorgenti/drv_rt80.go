// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: Retevis RT80 (DMR UHF), SOLA LETTURA.
//
// Scritto da zero dalle schede APPOGGIO\ANALISI_Retevis_RT80_parte1/2/3 (fatti
// ricavati per l'interoperabilità studiando da fermo il programma del
// costruttore; nessuna sua riga di codice è stata copiata). Nessun programma
// libero conosce questa radio.
//
// Collegamento: seriale 38400 8N1.
//   - prima di OGNI comando: byte AF, la radio risponde 05 entro 1 s (4 tentativi);
//   - comando: 18 byte più il loro XOR. Parola in lettere minuscole, poi i campi;
//     i byte non usati sono FF;
//   - risposta: 6 byte. Primo byte 00 = va bene; 06 = va bene e i byte 2-5 sono un
//     numero (byte basso per primo); altro = errore;
//   - dati in arrivo: si manda un byte qualsiasi, poi la radio manda tutti i byte.
// Comandi usati qui (tutti di sola lettura):
//   «key»  3: codice 81h → la radio manda tanti byte quanti dice la risposta; dalla
//          posizione 12 c'è un testo di versione con i campi separati da punti: il
//          terzo campo deve essere «03» (lo stesso controllo del programma del
//          costruttore, che altrimenti non legge);
//   «read» 4-5 indirizzo (16 bit bassi), 6-9 lunghezza, 10 modo, 11 e 12 terzo e
//          quarto byte dell'indirizzo: 128 byte da 0807 0010h in modo 2 (dati
//          dell'apparato: modello, gamma, data);
//   «map»  3-4 numero della sezione, 5 lettera (s = inizio, r = lettura,
//          e = fine), 6-9 lunghezza.
// Mai usati: «write», «map» con b / w, «adjust», «debug», «iap» (taratura,
// firmware e scrittura).
//
// Ordine della sessione, uguale a quello del programma del costruttore:
// «key» 81h, «read» dei dati dell'apparato, «key» 81h, «map» r della sezione 10
// (password, 16 byte), «map» s, le 27 sezioni con «map» r, «map» e.
//
// Memoria (27 sezioni, in tutto 83 860 byte):
//   sezione 1 (30129 byte): 2 byte = quanti canali ci sono; 125 byte = un bit per
//          canale (canale n al bit n mod 8 del byte n / 8, da 0); 2 byte non noti;
//          poi 1000 canali da 30 byte;
//   sezione 8 (17000 byte): 1000 nomi da 17 byte (16 caratteri e un byte in più);
//   sezione 10: password di lettura (8 cifre) e di scrittura (8 cifre), FF = nessuna.
// Canale (numeri con il byte basso per primo):
//   0-3 ricezione in Hz; 4-7 trasmissione in Hz;
//   8-9 tono in ricezione, 10-11 in trasmissione: bit 12-13 tipo (0 nessuno,
//       1 CTCSS, 2 DCS, 3 DCS invertito); bit 0-11 decimi di Hz, oppure il numero
//       del codice DCS (il codice «023» è 19: la sua lettura in base 8);
//   il resto (tipo del canale, potenza, larghezza di banda, slot, codice colore,
//   contatto) ha posizioni note ma valori dal significato non accertato: i testi
//   delle scelte stanno in un file di lingua che nel pacchetto del costruttore
//   non c'è. Per questo la scheda non li mostra.
//
// Scelte di prudenza (nessuna radio provata dal vero):
//   - la password della radio è un controllo fatto dal solo programma del
//     costruttore: qui la lettura va avanti lo stesso, come deciso per le altre
//     radio dello stesso tipo;
//   - la memoria letta si apre solo se la tabella dei canali torna (numero
//     dichiarato = bit accesi, frequenze sensate);
//   - niente scrittura: mancano il significato delle scelte e la certezza su due
//     sezioni che il programma del costruttore scrive senza leggerle (160 e 0),
//     e in scrittura quel programma tocca anche la memoria interna del processore.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

const (
	rt80Hdr     = 16
	rt80InfoLen = 128
	rt80Slots   = 1000
	rt80ChHdr   = 129
	rt80ChLen   = 30
	rt80NmLen   = 17
	rt80InfoAt  = 0x08070010
	rt80Tries   = 3
)

var rt80Magic = []byte("LD3800\x01")

// parole dei comandi, scritte come byte perché non sono testi da tradurre
var (
	rt80WKey  = []byte{0x6B, 0x65, 0x79}
	rt80WRead = []byte{0x72, 0x65, 0x61, 0x64}
	rt80WMap  = []byte{0x6D, 0x61, 0x70}
)

// rt80Secs: numero e lunghezza delle sezioni, nell'ordine in cui si leggono
var rt80Secs = [][2]int{{12, 136}, {34, 4}, {1, 30129}, {35, 4}, {11, 292}, {37, 4}, {36, 4}, {38, 4}, {72, 24}, {39, 33},
	{48, 772}, {68, 652}, {73, 41}, {74, 68}, {144, 139}, {32, 4}, {33, 4}, {5, 2088}, {2, 64}, {4, 20}, {3, 16}, {6, 16},
	{9, 272}, {10, 16}, {76, 48}, {56, 32006}, {8, 17000}}

func rt80SecTotal() int {
	n := 0
	for _, s := range rt80Secs {
		n += s[1]
	}
	return n
}

type rt80Fam struct{}

func init() {
	genRegister(&genModel{ID: "rt-rt80", Vendor: "Retevis", Model: "RT80", Name: "Retevis RT80", NoChirp: true,
		Slots: rt80Slots, First: 1, NameMax: 16, Powers: []genPower{{"Quella del canale", 0, 0}},
		Bands: []band{{400000000, 480000000}}, DCS: dtcsCodes, Baud: 38400, Fam: rt80Fam{},
		Notes: "Radio DMR UHF. Per ora SOLA LETTURA: si leggono frequenze, toni e nomi dei canali, che si possono salvare o copiare verso un'altra radio. " +
			"La scheda non distingue ancora i canali digitali da quelli analogici (compaiono tutti come analogici) e non mostra potenza, larghezza di banda, slot, codice colore e contatto: " +
			"il significato di quei valori non è accertato. La scrittura nella radio resta spenta. Non provata su una radio vera."})
}

func (rt80Fam) imgSize(m *genModel) int { return rt80Hdr + rt80InfoLen + rt80SecTotal() }

func (rt80Fam) Match(m *genModel, img []byte) bool { return rt80Mem(img) != nil }

// noIdent: la scheda non va usata per riconoscere la radio da «Identifica»
func (rt80Fam) noIdent() {}

// readOnly: scheda in sola lettura
func (rt80Fam) readOnly(m *genModel) bool { return true }

// rt80Mem: la parte dell'immagine con dati dell'apparato e sezioni (nil se il file non è nostro)
func rt80Mem(img []byte) []byte {
	n := rt80InfoLen + rt80SecTotal()
	if len(img) != rt80Hdr+n || !bytes.Equal(img[:len(rt80Magic)], rt80Magic) || int(binary.LittleEndian.Uint32(img[8:])) != n {
		return nil
	}
	return img[rt80Hdr:]
}

// rt80Sec: i byte di una sezione dentro la memoria (nil se la sezione non c'è)
func rt80Sec(mem []byte, id int) []byte {
	o := rt80InfoLen
	for _, s := range rt80Secs {
		if s[0] == id {
			if o+s[1] > len(mem) {
				return nil
			}
			return mem[o : o+s[1]]
		}
		o += s[1]
	}
	return nil
}

func rt80Has(sec1 []byte, i int) bool { return sec1[2+i/8]&(1<<(uint(i)%8)) != 0 }

func rt80Row(sec1 []byte, i int) []byte { return sec1[rt80ChHdr+rt80ChLen*i:][:rt80ChLen] }

func rt80FreqOK(hz uint32) bool { return hz >= 30000000 && hz <= 1000000000 }

// rt80Check: la tabella dei canali deve tornare, altrimenti la memoria non è
// quella che il programma conosce
func rt80Check(mem []byte) error {
	s1, s8 := rt80Sec(mem, 1), rt80Sec(mem, 8)
	if s1 == nil || s8 == nil {
		return fmt.Errorf("memoria incompleta (%d byte)", len(mem))
	}
	decl := int(binary.LittleEndian.Uint16(s1))
	on := 0
	for _, b := range s1[2 : 2+125] {
		on += bits.OnesCount8(b)
	}
	if decl != on || decl > rt80Slots {
		return fmt.Errorf("canali dichiarati %d, segnati come presenti %d", decl, on)
	}
	for i := 0; i < rt80Slots; i++ {
		if !rt80Has(s1, i) {
			continue
		}
		if hz := binary.LittleEndian.Uint32(rt80Row(s1, i)); !rt80FreqOK(hz) {
			return fmt.Errorf("il canale %d ha una frequenza impossibile (%d Hz)", i+1, hz)
		}
	}
	return nil
}

func (rt80Fam) Rec(m *genModel, img []byte, i int) []byte {
	mem := rt80Mem(img)
	if mem == nil || i < 0 || i >= rt80Slots {
		return nil
	}
	return append(append([]byte{}, rt80Row(rt80Sec(mem, 1), i)...), rt80Sec(mem, 8)[rt80NmLen*i:][:rt80NmLen]...)
}

// PutRec: scheda in sola lettura, i canali non si spostano
func (rt80Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {}

func rt80Name(b []byte) string {
	if k := bytes.IndexByte(b, 0); k >= 0 {
		b = b[:k]
	}
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c == 0xFF {
			break
		}
		if c < 0x20 || c > 0x7E {
			c = '?'
		}
		out = append(out, c)
	}
	return strings.TrimRight(string(out), " ")
}

// rt80Tone: la parola del tono (tipo nei bit 12-13, valore nei bit 0-11)
func rt80Tone(w uint16) string {
	v := int(w & 0x0FFF)
	switch w >> 12 & 3 {
	case 1:
		if v >= 600 && v <= 2600 {
			return genTone{Mode: "Tone", Hz10: v}.String()
		}
	case 2, 3:
		// il codice «023» è scritto come 19: le sue cifre lette in base 8
		if code, err := strconv.Atoi(strconv.FormatInt(int64(v), 8)); err == nil && v > 0 && v < 512 {
			return genTone{Mode: "DTCS", Code: code, Inv: w>>12&3 == 3}.String()
		}
	}
	return ""
}

func (rt80Fam) Get(m *genModel, img []byte, i int) *Chan {
	mem := rt80Mem(img)
	if mem == nil || i < 0 || i >= rt80Slots {
		return nil
	}
	s1 := rt80Sec(mem, 1)
	if !rt80Has(s1, i) {
		return nil
	}
	r := rt80Row(s1, i)
	rx, tx := binary.LittleEndian.Uint32(r), binary.LittleEndian.Uint32(r[4:])
	if !rt80FreqOK(rx) {
		return nil
	}
	c := &Chan{
		Name:   rt80Name(rt80Sec(mem, 8)[rt80NmLen*i:][:16]),
		Rx:     int64(rx),
		Tx:     int64(tx),
		RxTone: rt80Tone(binary.LittleEndian.Uint16(r[8:])),
		TxTone: rt80Tone(binary.LittleEndian.Uint16(r[10:])),
	}
	if !rt80FreqOK(tx) {
		c.Tx, c.TxOff = c.Rx, true
	}
	return c
}

func rt80RO(m *genModel) error {
	return fmt.Errorf("la %s per ora è in sola lettura: i suoi canali non si possono modificare", m.Name)
}

// Set: scheda in sola lettura. Riscrivere un canale com'è non è un errore
func (f rt80Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	old := f.Get(m, img, i)
	if c == nil && old == nil {
		return nil
	}
	if c != nil && old != nil && *c == *old {
		return nil
	}
	return rt80RO(m)
}

func (rt80Fam) LockedImg(m *genModel, img []byte, i int, old, want *Chan) error { return rt80RO(m) }

func (rt80Fam) lockedSlotImg(m *genModel, img []byte, i int) bool { return true }

// ---- collegamento

func rt80Frame(word []byte, fields map[int]byte) []byte {
	b := bytes.Repeat([]byte{0xFF}, 19)
	copy(b, word)
	for k, v := range fields {
		b[k] = v
	}
	b[18] = 0
	for _, c := range b[:18] {
		b[18] ^= c
	}
	return b
}

func rt80KeyCmd(code byte) []byte { return rt80Frame(rt80WKey, map[int]byte{3: code}) }

func rt80ReadCmd(addr uint32, n int, mode byte) []byte {
	return rt80Frame(rt80WRead, map[int]byte{4: byte(addr), 5: byte(addr >> 8), 6: byte(n), 7: byte(n >> 8), 8: byte(n >> 16), 9: byte(n >> 24),
		10: mode, 11: byte(addr >> 16), 12: byte(addr >> 24)})
}

func rt80MapCmd(sec int, op byte, n int) []byte {
	return rt80Frame(rt80WMap, map[int]byte{3: byte(sec), 4: byte(sec >> 8), 5: op, 6: byte(n), 7: byte(n >> 8), 8: byte(n >> 16), 9: byte(n >> 24)})
}

// rt80Wake: AF, la radio risponde 05
func (s *rawSess) rt80Wake() error {
	for k := 0; k < 4; k++ {
		if err := s.send([]byte{0xAF}); err != nil {
			return err
		}
		b := readUpTo(s.ctx, s.p, 1, time.Second)
		if s.ctx.Err() != nil {
			return errCancelled
		}
		if len(b) == 1 && b[0] == 0x05 {
			return nil
		}
	}
	return rErr("la radio non risponde")
}

// rt80Ask: richiamo, comando e risposta di 6 byte; restituisce il numero della
// risposta (0 se non c'è)
func (s *rawSess) rt80Ask(cmd []byte, wait time.Duration) (int, error) {
	if err := s.rt80Wake(); err != nil {
		return 0, err
	}
	if err := s.send(cmd); err != nil {
		return 0, err
	}
	r := readUpTo(s.ctx, s.p, 6, wait)
	if s.ctx.Err() != nil {
		return 0, errCancelled
	}
	switch {
	case len(r) != 6:
		return 0, rErr("la radio non ha risposto al comando")
	case r[0] == 0x00:
		return 0, nil
	case r[0] == 0x06:
		return int(binary.LittleEndian.Uint32(r[2:])), nil
	}
	return 0, rErr("la radio ha rifiutato il comando (risposta %02X)", r[0])
}

// rt80Data: i dati che seguono un comando di lettura
func (s *rawSess) rt80Data(n int) ([]byte, error) {
	if err := s.send([]byte{0x00}); err != nil {
		return nil, err
	}
	d := make([]byte, n)
	if err := s.p.ReadFull(s.ctx, d, time.Duration(n/256+1)*500*time.Millisecond); err != nil {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, rErr("dati incompleti (attesi %d byte)", n)
	}
	return d, nil
}

// rt80Get: un comando di lettura con i suoi dati, fino a tre tentativi. n < 0 = la
// lunghezza la dice la risposta
func (s *rawSess) rt80Get(cmd []byte, wait time.Duration, n int) ([]byte, error) {
	var last error
	for k := 0; k < rt80Tries; k++ {
		got, err := s.rt80Ask(cmd, wait)
		if err == nil {
			want := n
			if n < 0 {
				want = got
			}
			if want <= 0 || want > 0x10000 {
				err = rErr("la radio annuncia %d byte: valore non previsto", want)
			} else {
				var d []byte
				if d, err = s.rt80Data(want); err == nil {
					return d, nil
				}
			}
		}
		if err == errCancelled {
			return nil, err
		}
		last = err
	}
	return nil, last
}

// rt80Do: un comando senza dati (inizio e fine della lettura)
func (s *rawSess) rt80Do(cmd []byte, wait time.Duration) error {
	var last error
	for k := 0; k < rt80Tries; k++ {
		_, err := s.rt80Ask(cmd, wait)
		if err == nil || err == errCancelled {
			return err
		}
		last = err
	}
	return last
}

// rt80Version: il terzo campo del testo di versione (dopo il secondo punto e prima
// del terzo); "" se il testo non ha quella forma
func rt80Version(key []byte) string {
	if len(key) < 13 {
		return ""
	}
	t := key[12:]
	if len(t) > 16 {
		t = t[:16]
	}
	if k := bytes.IndexByte(t, 0); k >= 0 {
		t = t[:k]
	}
	f := strings.Split(string(t), ".")
	if len(f) < 4 {
		return ""
	}
	return f[2]
}

func (f rt80Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, 100, "Collegamento con la radio…")
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	fail := func(step string, err error) ([]byte, string, error) {
		if err == errCancelled {
			return nil, "", err
		}
		return nil, "", genFail(step, err)
	}
	if _, err := s.rt80Get(rt80KeyCmd(0x81), 4*time.Second, -1); err != nil {
		return fail("Identificazione", err)
	}
	info, err := s.rt80Get(rt80ReadCmd(rt80InfoAt, rt80InfoLen, 2), 1500*time.Millisecond, rt80InfoLen)
	if err != nil {
		return fail("Identificazione", err)
	}
	key, err := s.rt80Get(rt80KeyCmd(0x81), 4*time.Second, -1)
	if err != nil {
		return fail("Identificazione", err)
	}
	if v := rt80Version(key); v != "03" {
		return fail("Identificazione", rErr("la radio dichiara una versione dei dati che il programma non conosce («%s» invece di «03»): per prudenza la lettura non parte", v))
	}
	// la password si legge come fa il programma del costruttore, ma non ferma la lettura
	if _, err := s.rt80Get(rt80MapCmd(10, 'r', 16), 3*time.Second, 16); err != nil {
		return fail("Lettura", err)
	}
	if err := s.rt80Do(rt80MapCmd(0, 's', 0), 3*time.Second); err != nil {
		return fail("Lettura", err)
	}
	total, done := rt80SecTotal(), 0
	mem := append(make([]byte, 0, rt80InfoLen+total), info...)
	for _, sec := range rt80Secs {
		prog(done*100/total, 100, "Lettura…")
		d, err := s.rt80Get(rt80MapCmd(sec[0], 'r', sec[1]), 3*time.Second, sec[1])
		if err != nil {
			return fail("Lettura", rErr("sezione %d: %v", sec[0], err))
		}
		mem = append(mem, d...)
		done += sec[1]
	}
	if err := s.rt80Do(rt80MapCmd(0, 'e', 0), 3*time.Second); err != nil {
		return fail("Lettura", err)
	}
	if err := rt80Check(mem); err != nil {
		return fail("Lettura", rErr("la memoria letta non ha la struttura che il programma conosce (%v): per prudenza non viene usata", err))
	}
	img := make([]byte, rt80Hdr, rt80Hdr+len(mem))
	copy(img, rt80Magic)
	img[7] = 1
	binary.LittleEndian.PutUint32(img[8:], uint32(len(mem)))
	img = append(img, mem...)
	prog(100, 100, "Lettura completata")
	return img, "", nil
}

func (rt80Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	return "", rErr("la %s per ora è in sola lettura: niente è stato scritto nella radio", m.Name)
}
