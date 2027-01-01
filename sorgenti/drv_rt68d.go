// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RT68D, RT668D, P4 e P64 (4.87, punto 4): palmari DMR e analogici,
// 16 zone da 16 canali. Non sono in CHIRP né in altri programmi liberi:
// protocollo e memoria ricavati dai programmi del costruttore «RT68D T002»,
// «RT668D T002», «P4 V1.5» e «P64 V1.4», scheda ANALISI_Retevis_RT68D_RT668D.
// Scritto da zero. I quattro programmi parlano con la radio allo stesso modo
// e hanno la stessa memoria; cambiano le scelte di un canale nuovo (rt68dOpt).
//
// Collegamento a 115200 baud. Ogni pacchetto, del PC e della radio:
//   5F 5F, lunghezza (2 byte dal più basso: byte totali meno 6), mittente
//   (00 23 il PC, 00 26 la radio), destinatario, 02 00, comando (2 byte),
//   lunghezza del contenuto (2 byte), contenuto, 2 byte (il PC manda FF FF),
//   55 AA.
// La memoria è divisa in blocchi numerati, ognuno letto e scritto intero in un
// solo pacchetto:
//   1 identità (256 byte), 2 impostazioni, tasti e chiavi (2168), 3 rete (32),
//   4 contatti e liste di ricezione (10304), 5 emergenza (772), 6 liste di
//   scansione (2880), 7 zone (1088), 8 canali (18432), FFFF (600) e 0032 (32)
//   di sola lettura, 000A toni di avviso (34), 0100 (24) e 0101 (16512)
//   messaggi.
// Sessione, come il programma del costruttore: collegamento (40 11), richiesta
// del modello (00 07), lettura del blocco 2, poi i blocchi; chiusura (41 11).
// Lettura di un blocco: 4D 11 + numero → 55 11 + un byte di stato + dati.
// Scrittura: 44 11 + numero + dati → conferma fissa di 19 byte (54 11).
//
// L'immagine è la fila dei dati dei tredici blocchi, nell'ordine di lettura.
// Il programma modifica solo i canali (blocco 8), le zone (blocco 7) e, quando
// un canale viene cancellato, le liste di scansione (blocco 6); tutto il resto
// torna nella radio identico a come è stato letto.
//
// Canale (72 byte): nome UTF-16 di 16 caratteri a 0; tipo a 32 (0 digitale,
// 1 analogico); a 33 potenza (bit 0-1: 0 alta, 2 bassa), larghezza dei canali
// analogici (bit 3: 1 = 25 kHz) e sola ricezione (bit 6); frequenze in Hz a 36
// e a 40; toni dei canali analogici a 58 (ricezione) e a 60 (trasmissione);
// numero d'ordine fra i canali dello stesso tipo a 66; numero del canale a 70
// (0 o FFFF = vuoto). Un canale si sceglie sulla radio solo se sta in una zona.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

type rt68dBlock struct {
	id    uint16
	n     int
	write bool
}

// blocchi nell'ordine di lettura; quelli con write si scrivono, nello stesso ordine
var rt68dBlocks = []rt68dBlock{
	{1, 256, true}, {2, 2168, true}, {3, 32, true}, {4, 10304, true}, {5, 772, true},
	{6, 2880, true}, {7, 1088, true}, {8, 18432, true},
	{0xFFFF, 600, false}, {0x0032, 32, false}, {0x000A, 34, true}, {0x0100, 24, true}, {0x0101, 16512, true},
}

const (
	rt68dChans   = 256
	rt68dRec     = 72
	rt68dZones   = 16
	rt68dZoneRec = 68
	rt68dZoneCap = 16
	rt68dScans   = 32
	rt68dScanRec = 90
	rt68dName    = 16
	rt68dZoneNm  = 15 // il byte 30 del nome di una zona porta il suo numero
)

var (
	rt68dSize   int
	rt68dOff    = map[uint16]int{}
	rt68dChOff  int // inizio del blocco 8
	rt68dZnOff  int // inizio del blocco 7
	rt68dScOff  int // inizio del blocco 6
	rt68dWait   = 5 * time.Second
	rt68dAckMax = 6 * time.Second
	rt68dHello  = 600 * time.Millisecond
	rt68dTries  = 5
	// contenuto della richiesta del modello: costante del programma del costruttore
	rt68dModelAsk = []byte{0x00, 0x00, 0x89, 0x87, 0x52, 0x79, 0x00, 0x00, 0x00, 0x00, 0x68, 0x19, 0x05, 0x00, 0x88, 0xF6, 0x19,
		0x00, 0x90, 0x98, 0x43, 0x00, 0x30, 0xF7, 0x19, 0x00, 0xA0, 0x62, 0x88, 0x76, 0x62, 0x0F, 0x0A, 0x00}
)

// subtoni e codici DCS offerti dal programma del costruttore
var rt68dCtcss = []int{670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273,
	1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966, 1995, 2035,
	2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

var rt68dDcs = []int{23, 25, 26, 31, 32, 36, 43, 47, 51, 53, 54, 65, 71, 72, 73, 74, 114, 115, 116, 122, 125, 131, 132, 134, 143, 145,
	152, 155, 156, 162, 165, 172, 174, 205, 212, 223, 225, 226, 243, 244, 245, 246, 251, 252, 255, 261, 263, 265, 266, 271, 274, 306,
	311, 315, 325, 331, 332, 343, 346, 351, 356, 364, 365, 371, 411, 412, 413, 423, 431, 432, 445, 446, 452, 454, 455, 462, 464, 465,
	466, 503, 506, 516, 523, 526, 532, 546, 565, 606, 612, 624, 627, 631, 632, 645, 654, 662, 664, 703, 712, 723, 731, 732, 734, 743, 754}

type rt68dFam struct{}

// rt68dOpt: p4 = P4 e P64 (un canale nuovo nasce con altre scelte)
type rt68dOpt struct{ p4 bool }

const rt68dNote = "Palmare DMR e analogico, 16 zone da 16 canali. Collega il cavo di programmazione e accendi la radio. " +
	"Protocollo ricavato dal programma del costruttore. Un canale nuovo entra nella prima zona con un posto libero; un canale " +
	"cancellato esce da zone e liste di scansione. Per i canali DMR si cambiano anche codice colore, slot e contatto, nelle colonne della scheda " +
	"(il contatto che manca viene aggiunto all'elenco della radio, fino a 200); " +
	"gli altri contatti, gruppi, chiavi e il resto restano quelli della radio. " +
	"Non provata su una radio vera: prima la sola lettura."

func init() {
	for _, b := range rt68dBlocks {
		rt68dOff[b.id] = rt68dSize
		rt68dSize += b.n
	}
	rt68dChOff, rt68dZnOff, rt68dScOff = rt68dOff[8], rt68dOff[7], rt68dOff[6]
	for _, x := range []struct {
		id, model string
		bands     []band
		p4        bool
	}{
		{"rt-rt68d", "RT68D", []band{{400000000, 470000000}}, false},
		{"rt-rt668d", "RT668D", []band{{446000000, 446200000}}, false},
		{"rt-p4", "P4", []band{{400000000, 470000000}}, true},
		{"rt-p64", "P64", []band{{400000000, 470000000}}, true},
	} {
		genRegister(&genModel{ID: x.id, Vendor: "Retevis", Model: x.model, RClass: "IU0VYT_" + x.model, Name: "Retevis " + x.model,
			Slots: rt68dChans, First: 1, NameMax: rt68dName, Charset: charsetASCII,
			Powers: []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}},
			Bands:  x.bands, Narrow: true, NoChirp: true,
			DCS: rt68dDcs, Baud: 115200, Fam: rt68dFam{}, Opt: &rt68dOpt{p4: x.p4}, Digital: "DMR", Notes: rt68dNote})
	}
}

// blankImg: memoria senza canali e senza zone (scheda nuova, non letta da una radio)
func (rt68dFam) blankImg(m *genModel) []byte { return bytes.Repeat([]byte{0xFF}, rt68dSize) }

func (rt68dFam) Match(m *genModel, img []byte) bool { return len(img) == rt68dSize }

// rt68dFresh: scheda nuova, non letta da una radio (il blocco dell'identità di
// una radio comincia con il nome del modello)
func rt68dFresh(img []byte) bool {
	return len(img) == rt68dSize && img[rt68dOff[1]] == 0xFF && img[rt68dOff[1]+1] == 0xFF
}

func rt68dCh(img []byte, i int) []byte { return img[rt68dChOff+i*rt68dRec:][:rt68dRec] }

func rt68dNum(r []byte) int { return int(binary.LittleEndian.Uint16(r[70:])) }

// rt68dValid: record in uso nella posizione i (numero = posizione + 1)
func rt68dValid(img []byte, i int) bool {
	if len(img) != rt68dSize || i < 0 || i >= rt68dChans {
		return false
	}
	r := rt68dCh(img, i)
	return rt68dNum(r) == i+1 && r[32] <= 1
}

// rt68dStr: nome UTF-16 fino a 00 00 o FF FF
func rt68dStr(b []byte, n int) string {
	var u []uint16
	for k := 0; k < n; k++ {
		v := binary.LittleEndian.Uint16(b[2*k:])
		if v == 0 || v == 0xFFFF {
			break
		}
		u = append(u, v)
	}
	return strings.TrimRight(string(utf16.Decode(u)), " ")
}

// rt68dPutStr: caratteri, poi 00 00 se c'è posto, poi FF (come il programma del costruttore)
func rt68dPutStr(b []byte, n int, s string) {
	u := utf16.Encode([]rune(s))
	if len(u) > n {
		u = u[:n]
	}
	for k := 0; k < 2*n; k++ {
		b[k] = 0xFF
	}
	for k, v := range u {
		binary.LittleEndian.PutUint16(b[2*k:], v)
	}
	if len(u) < n {
		b[2*len(u)], b[2*len(u)+1] = 0, 0
	}
}

func rt68dIn(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// rt68dToneDec: tono di due byte; un valore fuori elenco si legge «nessuno»,
// come nel programma del costruttore
func rt68dToneDec(lo, hi byte) string {
	if lo == 0xFF && (hi == 0xFF || hi == 0x3F) {
		return ""
	}
	v := int(hi&0x0F)<<8 | int(lo)
	switch hi & 0xC0 {
	case 0x00:
		if rt68dIn(rt68dCtcss, v) {
			return fmtTone(v)
		}
	case 0x80, 0xC0:
		code, _ := strconv.Atoi(strconv.FormatInt(int64(v), 8))
		if rt68dIn(rt68dDcs, code) {
			return genTone{Mode: "DTCS", Code: code, Inv: hi&0xC0 == 0xC0}.String()
		}
	}
	return ""
}

func rt68dToneEnc(t genTone) (lo, hi byte) {
	switch t.Mode {
	case "Tone":
		return byte(t.Hz10), byte(t.Hz10 >> 8)
	case "DTCS":
		v, _ := strconv.ParseInt(strconv.Itoa(t.Code), 8, 32)
		hi = byte(v>>8) | 0x80
		if t.Inv {
			hi |= 0x40
		}
		return byte(v), hi
	}
	return 0xFF, 0xFF
}

func (rt68dFam) toneOK(t, r genTone) bool {
	for _, x := range []genTone{t, r} {
		switch x.Mode {
		case "Tone":
			if !rt68dIn(rt68dCtcss, x.Hz10) {
				return false
			}
		case "DTCS":
			if !rt68dIn(rt68dDcs, x.Code) {
				return false
			}
		}
	}
	return true
}
func (rt68dFam) fitBySet() {}

func (f rt68dFam) Get(m *genModel, img []byte, i int) *Chan {
	if !rt68dValid(img, i) {
		return nil
	}
	r := rt68dCh(img, i)
	rx := int64(binary.LittleEndian.Uint32(r[36:]))
	tx := int64(binary.LittleEndian.Uint32(r[40:]))
	if rx == 0 || rx == 0xFFFFFFFF {
		return nil
	}
	c := &Chan{Rx: rx, Tx: tx, Name: rt68dStr(r, rt68dName), Dig: r[32] == 0}
	if r[33]&3 != 0 {
		c.Power = m.powerSem(1)
	} else {
		c.Power = m.powerSem(0)
	}
	if r[33]&0x40 != 0 || tx == 0 || tx == 0xFFFFFFFF {
		c.TxOff, c.Tx = true, rx
	}
	if c.Dig {
		c.Narrow = true
		// 4.104: byte 52 del canale digitale: 4 bit bassi codice colore, bit 5 slot 2
		c.CC = fmt.Sprint(int(r[52] & 0x0F))
		c.Slot = 1 + int(r[52]>>5&1)
		c.Contact = rt68dBook(img).text(int(binary.LittleEndian.Uint16(r[48:])))
	} else {
		c.Narrow = r[33]&0x0C != 0x08 // 4 e 12 il programma del costruttore li legge 12,5 kHz
		c.RxTone = rt68dToneDec(r[58], r[59])
		c.TxTone = rt68dToneDec(r[60], r[61])
	}
	return c
}

// dmrFields (4.104): la scheda ha le colonne «Codice colore», «Slot» (nel
// programma del costruttore la casella dello slot ha le voci «1» e «2» e la
// seconda accende il bit 5 del byte 52) e «Contatto».
func (rt68dFam) dmrFields() {}

// 4.104: contatti (programma del costruttore «RT68D», modulo Adim: costanti
// E4max, E4n, E4J…; RW.DtoE4 in lettura, RWW0.回存WW04 e File_Save.E4IDtoWW04
// in scrittura, AF6_Setup.CB发射联系人SC per il canale; controprova sul file di
// fabbrica NewLoad.dat): in testa al blocco 4, 200 voci da 40 byte. 0-31 nome
// (UTF-16 come i canali); 32-35 numero DMR in BCD di otto cifre dal byte basso
// (chiamata a tutti: FF FF FF 00); 36 tipo (0 chiamata privata, 1 gruppo, 2 a
// tutti, una sola); 37 numero d'ordine e 38-39 numero di elenco, tutti e due
// = posizione + 1. Voce libera = 40 byte a FF (il programma salta le voci con
// il numero di elenco 0 o oltre 200). Il programma scrive le voci in fila
// dall'inizio. Il canale digitale porta a 48-49 il numero del contatto
// nell'ordine dell'elenco (da 1; 0 = nessuno).
// Il contatto che manca viene aggiunto in coda, ma solo se l'elenco è come lo
// scrive il programma (voci in fila, numero di elenco = posizione + 1).
const (
	rt68dContacts = 200
	// massimo del programma per gruppi e chiamate private (costante E4IDmax)
	rt68dMaxCall = 16776415
)

func rt68dBook(img []byte) *dmrBook {
	base := rt68dOff[4]
	rec := func(k int) []byte { return img[base+k*40:][:40] }
	listNo := func(k int) int { return int(binary.LittleEndian.Uint16(rec(k)[38:])) }
	var order []int // posizioni delle voci in uso, nell'ordine del file (è l'ordine mostrato dal programma)
	plain := true   // l'elenco è come lo scrive il programma
	for k := 0; k < rt68dContacts; k++ {
		if n := listNo(k); n >= 1 && n <= rt68dContacts {
			if k != len(order) || n != k+1 {
				plain = false
			}
			order = append(order, k)
		}
	}
	b := &dmrBook{n: rt68dContacts}
	b.entry = func(k int) (byte, uint32, bool) {
		if k >= len(order) {
			return 0, 0, false
		}
		r := rec(order[k])
		if r[36] == 2 {
			return dmrAll, dmrMaxID, true
		}
		num, ok := dmrBCD8([]byte{r[35], r[34], r[33], r[32]})
		if !ok || num == 0 || r[36] > 1 {
			return 0, 0, true
		}
		return [2]byte{dmrPrivate, dmrGroup}[r[36]], num, true
	}
	if !plain {
		return b
	}
	b.create = func(k int, kind byte, number uint32, name []byte) {
		r := rec(k)
		for j := range r {
			r[j] = 0xFF
		}
		rt68dPutStr(r, 16, string(name))
		if kind == dmrAll {
			r[32], r[33], r[34], r[35] = 0xFF, 0xFF, 0xFF, 0x00
		} else {
			var bcd [4]byte
			dmrPutBCD8(bcd[:], number)
			r[32], r[33], r[34], r[35] = bcd[3], bcd[2], bcd[1], bcd[0]
		}
		r[36] = map[byte]byte{dmrPrivate: 0, dmrGroup: 1, dmrAll: 2}[kind]
		r[37] = byte(k + 1)
		binary.LittleEndian.PutUint16(r[38:], uint16(k+1))
		order = append(order, k)
	}
	return b
}

// rt68dNewAnalog, rt68dNewDigital: byte 32-71 di un canale nuovo come lo crea
// il programma del costruttore del modello (frequenze e numeri a parte)
func rt68dNewAnalog(r []byte, p4 bool) {
	copy(r[32:], []byte{1, 0x88, 0xFF, 0, 0, 0, 0, 0, 0, 0, 0, 0, 36, 5, 0, 0, 0, 0, 0, 0, 0, 248, 0, 64, 224, 0,
		0xFF, 0x3F, 0xFF, 0x3F, 0, 0, 0, 0, 0xFF, 0xFF, 0, 0, 0, 0})
	if p4 {
		r[33], r[56] = 0x82, 240
	}
}

func rt68dNewDigital(r []byte, p4 bool) {
	copy(r[32:], []byte{0, 0x80, 0x7C, 0, 0, 0, 0, 0, 0, 0, 0, 0, 36, 0, 0, 0, 1, 0, 1, 0, 1, 1, 0, 253, 0, 0,
		0, 194, 128, 1, 240, 0, 0, 0, 0xFF, 0xFF, 0, 0, 0, 0})
	if p4 {
		r[33], r[34], r[44], r[56], r[57] = 0x82, 125, 12, 1, 7
	}
}

func rt68dP4(m *genModel) bool {
	o, _ := m.Opt.(*rt68dOpt)
	return o != nil && o.p4
}

func (f rt68dFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if len(img) != rt68dSize || i < 0 || i >= rt68dChans {
		return fmt.Errorf("canale %d fuori dalla memoria", i+1)
	}
	r := rt68dCh(img, i)
	if c == nil {
		if rt68dNum(r) != 0xFFFF || r[32] != 0xFF {
			was := rt68dValid(img, i)
			for k := range r {
				r[k] = 0xFF
			}
			if was {
				rt68dUnlink(img, i+1)
			}
			rt68dRenum(img)
		}
		return nil
	}
	var tt, rt genTone
	if !c.Dig {
		var err error
		if tt, err = genToneParse(c.TxTone); err != nil {
			return err
		}
		if rt, err = genToneParse(c.RxTone); err != nil {
			return err
		}
		if !f.toneOK(tt, rt) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr >= 0xFFFFFFFF {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	// 4.104: codice colore, slot e contatto si controllano prima di toccare la
	// memoria. In un canale DMR nuovo (o che era analogico) il contatto vuoto
	// lascia quello che mette il programma; in un canale DMR che c'è già lo toglie
	var dmr dmrPlan
	book := rt68dBook(img)
	wasDig := rt68dValid(img, i) && r[32] == 0
	if c.Dig {
		cur := 0
		if wasDig {
			cur = int(binary.LittleEndian.Uint16(r[48:]))
		}
		if kind, num, _, perr := dmrCallParse(c.Contact); perr == nil && (kind == dmrGroup || kind == dmrPrivate) && num > rt68dMaxCall {
			return fmt.Errorf("canale %d: la radio accetta numeri di gruppo e di chiamata privata fino a %d", i+1, rt68dMaxCall)
		}
		var err error
		if dmr, err = book.check(i, true, cur, c); err != nil {
			return err
		}
		if !wasDig && c.Contact == "" {
			dmr.call.keep = true
		}
	}
	isNew := !rt68dValid(img, i)
	if isNew && !rt68dZoneRoom(img, i+1) {
		return fmt.Errorf("non c'è posto in nessuna zona (la radio tiene %d zone da %d canali)", rt68dZones, rt68dZoneCap)
	}
	if isNew || (r[32] == 0) != c.Dig {
		name := append([]byte{}, r[:32]...)
		for k := range r {
			r[k] = 0xFF
		}
		if !isNew {
			copy(r, name)
		}
		if c.Dig {
			// contatto, lista di ricezione, codice colore e time slot come il primo
			// canale digitale che c'è già; senza, quelli di un canale nuovo
			rt68dNewDigital(r, rt68dP4(m))
			for k := 0; k < rt68dChans; k++ {
				if o := rt68dCh(img, k); k != i && rt68dValid(img, k) && o[32] == 0 {
					copy(r[32:66], o[32:66])
					break
				}
			}
		} else {
			rt68dNewAnalog(r, rt68dP4(m))
		}
		binary.LittleEndian.PutUint16(r[66:], 0xFFFF) // in coda ai canali del suo tipo (rt68dRenum)
	}
	if c.Dig {
		// senza dati restano quelli della riga (per un canale nuovo: quelli del primo
		// canale digitale della radio, altrimenti quelli del programma del costruttore)
		if dmr.cc >= 0 {
			r[52] = r[52]&0xF0 | byte(dmr.cc)
		}
		if dmr.slot != 0 {
			r[52] = r[52]&^0x20 | byte(dmr.slot-1)<<5
		}
		if !dmr.call.keep {
			binary.LittleEndian.PutUint16(r[48:], uint16(book.apply(dmr.call)))
		}
	}
	name := c.Name
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("CH %d", i+1)
	}
	rt68dPutStr(r, rt68dName, name)
	binary.LittleEndian.PutUint32(r[36:], uint32(c.Rx))
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	binary.LittleEndian.PutUint32(r[40:], uint32(tx))
	// potenza: si cambia solo se cambia il significato
	switch low := m.powerIndex(c.Power) != 0; {
	case !low:
		r[33] &^= 3
	case r[33]&3 == 0:
		r[33] = r[33]&^3 | 2
	}
	if c.TxOff {
		r[33] |= 0x40
	} else {
		r[33] &^= 0x40
	}
	if !c.Dig {
		// larghezza nei bit 2-3: 0 = 12,5 kHz, 8 = 25 kHz
		if c.Narrow {
			r[33] &^= 0x0C
		} else {
			r[33] = r[33]&^0x0C | 0x08
		}
		r[58], r[59] = rt68dToneEnc(rt)
		r[60], r[61] = rt68dToneEnc(tt)
	}
	binary.LittleEndian.PutUint16(r[70:], uint16(i+1))
	if isNew {
		rt68dZoneAdd(img, i+1)
	}
	rt68dRenum(img)
	return nil
}

// rt68dRenum: numero d'ordine dei canali di ogni tipo (byte 66), da 1 senza
// buchi, nell'ordine che avevano; i canali nuovi in coda
func rt68dRenum(img []byte) {
	for typ := byte(0); typ <= 1; typ++ {
		var pos []int
		for i := 0; i < rt68dChans; i++ {
			if rt68dValid(img, i) && rt68dCh(img, i)[32] == typ {
				pos = append(pos, i)
			}
		}
		ord := func(i int) int {
			v := int(binary.LittleEndian.Uint16(rt68dCh(img, i)[66:]))
			if v == 0 {
				v = 0xFFFF
			}
			return v
		}
		sort.SliceStable(pos, func(a, b int) bool { return ord(pos[a]) < ord(pos[b]) })
		for k, i := range pos {
			binary.LittleEndian.PutUint16(rt68dCh(img, i)[66:], uint16(k+1))
		}
	}
}

// rt68dNorm: record nella posizione del loro numero, come li dispone il
// programma del costruttore dopo la lettura. Errore se due record hanno lo
// stesso numero o il tipo non è valido.
func rt68dNorm(img []byte) error {
	old := append([]byte{}, img[rt68dChOff:rt68dChOff+rt68dChans*rt68dRec]...)
	blk := img[rt68dChOff : rt68dChOff+rt68dChans*rt68dRec]
	for k := range blk {
		blk[k] = 0xFF
	}
	seen := map[int]bool{}
	for p := 0; p < rt68dChans; p++ {
		r := old[p*rt68dRec:][:rt68dRec]
		n := rt68dNum(r)
		if n == 0 || n == 0xFFFF {
			continue
		}
		if n > rt68dChans || r[32] > 1 || seen[n] {
			return rErr("risposta inattesa della radio")
		}
		seen[n] = true
		copy(rt68dCh(img, n-1), r)
	}
	rt68dRenum(img)
	return nil
}

// ---------------------------------------------------------------- zone e liste di scansione

func rt68dZone(img []byte, z int) []byte { return img[rt68dZnOff+z*rt68dZoneRec:][:rt68dZoneRec] }

// rt68dZoneGet: canali della zona z; ok = false se il record non è una zona
// (l'elenco delle zone finisce lì)
func rt68dZoneGet(img []byte, z int) (list []int, ok bool) {
	r := rt68dZone(img, z)
	n := int(binary.LittleEndian.Uint16(r[34:]))
	if n == 0 || n > rt68dZoneCap {
		return nil, false
	}
	for k := 0; k < n; k++ {
		list = append(list, int(binary.LittleEndian.Uint16(r[36+2*k:])))
	}
	return list, true
}

func rt68dZoneCount(img []byte) int {
	for z := 0; z < rt68dZones; z++ {
		if _, ok := rt68dZoneGet(img, z); !ok {
			return z
		}
	}
	return rt68dZones
}

// rt68dZonePut: scrive numero e canali della zona z (il nome non cambia)
func rt68dZonePut(img []byte, z int, list []int) {
	r := rt68dZone(img, z)
	r[30], r[31] = byte(z+1), 0xFF
	binary.LittleEndian.PutUint16(r[32:], uint16(z+1))
	binary.LittleEndian.PutUint16(r[34:], uint16(len(list)))
	for k := 0; k < rt68dZoneCap; k++ {
		v := uint16(0xFFFF)
		if k < len(list) {
			v = uint16(list[k])
		}
		binary.LittleEndian.PutUint16(r[36+2*k:], v)
	}
}

// rt68dZoneRoom: il canale cnum sta già in una zona, o c'è posto per metterlo
func rt68dZoneRoom(img []byte, cnum int) bool {
	n := rt68dZoneCount(img)
	for z := 0; z < n; z++ {
		l, _ := rt68dZoneGet(img, z)
		if len(l) < rt68dZoneCap || rt68dIn(l, cnum) {
			return true
		}
	}
	return n < rt68dZones
}

// rt68dZoneAdd: canale nuovo in coda alla prima zona con un posto libero,
// altrimenti in una zona nuova («Zone n»)
func rt68dZoneAdd(img []byte, cnum int) {
	n := rt68dZoneCount(img)
	for z := 0; z < n; z++ {
		if l, _ := rt68dZoneGet(img, z); rt68dIn(l, cnum) {
			return
		}
	}
	for z := 0; z < n; z++ {
		if l, _ := rt68dZoneGet(img, z); len(l) < rt68dZoneCap {
			rt68dZonePut(img, z, append(l, cnum))
			return
		}
	}
	if n < rt68dZones {
		r := rt68dZone(img, n)
		for k := range r {
			r[k] = 0xFF
		}
		rt68dPutStr(r, rt68dZoneNm, fmt.Sprintf("Zone %d", n+1))
		rt68dZonePut(img, n, []int{cnum})
	}
}

func rt68dDrop(l []int, cnum int) []int {
	var out []int
	for _, v := range l {
		if v != cnum {
			out = append(out, v)
		}
	}
	return out
}

// rt68dUnlink: il canale cnum esce da zone e liste di scansione, come quando
// lo si cancella nel programma del costruttore: una zona rimasta vuota
// sparisce (le altre salgono), una lista di scansione rimasta vuota torna al
// solo «canale selezionato»
func rt68dUnlink(img []byte, cnum int) {
	type zone struct {
		name []byte
		list []int
	}
	var keep []zone
	changed := false
	n := rt68dZoneCount(img)
	for z := 0; z < n; z++ {
		l, _ := rt68dZoneGet(img, z)
		nl := rt68dDrop(l, cnum)
		if len(nl) != len(l) {
			changed = true
		}
		if len(nl) > 0 {
			keep = append(keep, zone{append([]byte{}, rt68dZone(img, z)[:30]...), nl})
		}
	}
	if changed {
		for z := 0; z < n; z++ {
			r := rt68dZone(img, z)
			for k := range r {
				r[k] = 0xFF
			}
			if z < len(keep) {
				copy(r, keep[z].name)
				rt68dZonePut(img, z, keep[z].list)
			}
		}
	}
	for s := 0; s < rt68dScans; s++ {
		r := img[rt68dScOff+s*rt68dScanRec:][:rt68dScanRec]
		cnt := int(binary.LittleEndian.Uint16(r[56:]))
		if cnt == 0 || cnt > 16 {
			continue
		}
		var l []int
		for k := 0; k < cnt; k++ {
			l = append(l, int(binary.LittleEndian.Uint16(r[58+2*k:])))
		}
		if nl := rt68dDrop(l, cnum); len(nl) != len(l) {
			if len(nl) == 0 {
				nl = []int{0}
			}
			binary.LittleEndian.PutUint16(r[56:], uint16(len(nl)))
			for k := 0; k < 16; k++ {
				v := uint16(0xFFFF)
				if k < len(nl) {
					v = uint16(nl[k])
				}
				binary.LittleEndian.PutUint16(r[58+2*k:], v)
			}
		}
		if r[33] == 1 && int(binary.LittleEndian.Uint16(r[34:])) == cnum {
			r[33], r[34], r[35] = 0, 0xFF, 0xFF
		}
	}
}

func (f rt68dFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, rt68dCh(img, i)...)
}

func (f rt68dFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != rt68dRec || len(img) != rt68dSize || i < 0 || i >= rt68dChans {
		return
	}
	was := rt68dValid(img, i)
	r := rt68dCh(img, i)
	n := rt68dNum(raw)
	if n == 0 || n == 0xFFFF || raw[32] > 1 {
		// record vuoto
		for k := range r {
			r[k] = 0xFF
		}
		if was {
			rt68dUnlink(img, i+1)
		}
		rt68dRenum(img)
		return
	}
	if !was && !rt68dZoneRoom(img, i+1) {
		return
	}
	copy(r, raw)
	binary.LittleEndian.PutUint16(r[70:], uint16(i+1))
	if !was {
		// arriva da un'altra posizione: in coda ai canali del suo tipo
		binary.LittleEndian.PutUint16(r[66:], 0xFFFF)
		rt68dZoneAdd(img, i+1)
	}
	rt68dRenum(img)
}

// ZoneNames, SetZoneNames (zoneNamer): le zone che ci sono si possono rinominare
func (rt68dFam) ZoneNames(m *genModel, img []byte) ([]string, int, bool) {
	if len(img) != rt68dSize {
		return nil, 0, false
	}
	n := rt68dZoneCount(img)
	if n == 0 {
		return nil, 0, false
	}
	names := make([]string, n)
	for z := range names {
		names[z] = rt68dStr(rt68dZone(img, z), rt68dZoneNm)
	}
	return names, rt68dZoneNm, true
}

func (f rt68dFam) SetZoneNames(m *genModel, img []byte, names []string) error {
	cur, _, ok := f.ZoneNames(m, img)
	if !ok {
		return fmt.Errorf("nella memoria non ci sono zone")
	}
	if len(names) != len(cur) {
		return fmt.Errorf("servono %d nomi, ricevuti %d", len(cur), len(names))
	}
	for z, n := range names {
		n = strings.TrimSpace(n)
		bad := n == "" || len([]rune(n)) > rt68dZoneNm
		for _, c := range n {
			if c < 0x20 || c > 0x7E {
				bad = true
			}
		}
		if bad {
			return fmt.Errorf("zona %d: il nome deve avere da 1 a %d caratteri (lettere senza accenti, cifre e simboli)", z+1, rt68dZoneNm)
		}
		names[z] = n
	}
	for z, n := range names {
		if n != cur[z] {
			rt68dPutStr(rt68dZone(img, z), rt68dZoneNm, n)
		}
	}
	return nil
}

// ---------------------------------------------------------------- via cavo

// rt68dPkt: pacchetto del PC (from = 0x23) o del programma verso il processore (0x32)
func rt68dPkt(from byte, cmd [2]byte, body []byte) []byte {
	total := 14 + len(body) + 4
	p := make([]byte, 0, total)
	p = append(p, 0x5F, 0x5F, byte(total-6), byte((total-6)>>8), 0x00, from, 0x00, 0x26, 0x02, 0x00, cmd[0], cmd[1],
		byte(len(body)), byte(len(body)>>8))
	p = append(p, body...)
	return append(p, 0xFF, 0xFF, 0x55, 0xAA)
}

// rt68dHead: intestazione di un pacchetto della radio (mittente 00 26). I byte
// che non lo sono si scartano uno alla volta: l'eco di un cavo che rimanda
// indietro i dati (i pacchetti del PC hanno un altro mittente) e i disturbi non
// sono una risposta, e senza una radio la lettura finisce per tempo scaduto.
func (s *rawSess) rt68dHead(wait time.Duration) ([]byte, error) {
	head := make([]byte, 14)
	end := time.Now().Add(wait)
	fail := func() ([]byte, error) {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, rErr("la radio non risponde")
	}
	if err := s.p.ReadFull(s.ctx, head, wait); err != nil {
		return fail()
	}
	for skipped := 0; ; skipped++ {
		if head[0] == 0x5F && head[1] == 0x5F && head[4] == 0x00 && head[5] == 0x26 && head[6] == 0x00 &&
			(head[7] == 0x23 || head[7] == 0x32) && head[8] == 0x02 && head[9] == 0x00 {
			return head, nil
		}
		left := time.Until(end)
		if left <= 0 || skipped > 40000 {
			return fail()
		}
		copy(head, head[1:])
		if err := s.p.ReadFull(s.ctx, head[13:], left); err != nil {
			return fail()
		}
	}
}

// rt68dReply: un pacchetto della radio (comando atteso want); restituisce il contenuto
func (s *rawSess) rt68dReply(want [2]byte, wait time.Duration) ([]byte, error) {
	head, err := s.rt68dHead(wait)
	if err != nil {
		return nil, err
	}
	total := int(binary.LittleEndian.Uint16(head[2:])) + 6
	n := int(binary.LittleEndian.Uint16(head[12:]))
	if total != 14+n+4 || total > 20000 {
		return nil, rErr("risposta inattesa della radio (% X)", head)
	}
	rest := make([]byte, n+4)
	if err := s.p.ReadFull(s.ctx, rest, wait); err != nil {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, rErr("risposta della radio incompleta")
	}
	if head[10] != want[0] || head[11] != want[1] || rest[n+2] != 0x55 || rest[n+3] != 0xAA {
		return nil, rErr("risposta inattesa della radio (% X)", head)
	}
	return rest[:n], nil
}

// rt68dStart: collegamento, richiesta del modello e lettura del blocco 2, come
// il programma del costruttore prima di leggere e prima di scrivere
func (s *rawSess) rt68dStart() ([]byte, error) {
	var err error
	tries := rt68dTries
	if inIdentify(s.ctx) {
		tries = 1 // «Identifica» prova un saluto alla volta
	}
	for try := 0; try < tries; try++ {
		_ = s.p.Purge()
		if err = s.send(rt68dPkt(0x23, [2]byte{0x40, 0x11}, make([]byte, 18))); err != nil {
			return nil, err
		}
		if _, err = s.rt68dReply([2]byte{0x50, 0x11}, rt68dHello); err == nil || err == errCancelled {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	// richiesta del modello: dopo il pacchetto il programma del costruttore manda 0D 0A
	if err := s.send(append(rt68dPkt(0x32, [2]byte{0x00, 0x07}, rt68dModelAsk), 0x0D, 0x0A)); err != nil {
		return nil, err
	}
	if _, err := s.rt68dReply([2]byte{0x07, 0x00}, rt68dWait); err != nil {
		return nil, err
	}
	return s.rt68dRead(rt68dBlocks[1])
}

func (s *rawSess) rt68dRead(b rt68dBlock) ([]byte, error) {
	if err := s.send(rt68dPkt(0x23, [2]byte{0x4D, 0x11}, []byte{byte(b.id), byte(b.id >> 8)})); err != nil {
		return nil, err
	}
	d, err := s.rt68dReply([2]byte{0x55, 0x11}, rt68dWait)
	if err != nil {
		return nil, err
	}
	if len(d) != b.n+1 || d[0] != 0 {
		return nil, rErr("lettura del blocco 0x%04X incompleta", b.id)
	}
	return d[1:], nil
}

// rt68dEnd: chiusura; msg = messaggio se la radio non la conferma
func (s *rawSess) rt68dEnd(msg string) error {
	if err := s.send(rt68dPkt(0x23, [2]byte{0x41, 0x11}, make([]byte, 4))); err != nil {
		return err
	}
	// conferma di 19 byte; il programma del costruttore ne controlla i primi 18
	head, err := s.rt68dHead(rt68dWait)
	if err == errCancelled {
		return err
	}
	if err == nil {
		tail := readUpTo(s.ctx, s.p, 4, rt68dWait)
		readUpTo(s.ctx, s.p, 1, 150*time.Millisecond) // l'ultimo byte (AA), se arriva
		if bytes.Equal(head[10:], []byte{0x51, 0x11, 0x01, 0x00}) && len(tail) == 4 && tail[0] == 0 && tail[3] == 0x55 {
			return nil
		}
	}
	if s.ctx.Err() != nil {
		return errCancelled
	}
	return rErr("%s", msg)
}

func (f rt68dFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt68dSize, "Collegamento con la radio…")
	b2, err := s.rt68dStart()
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	img := make([]byte, 0, rt68dSize)
	for _, b := range rt68dBlocks {
		prog(len(img), rt68dSize, "Lettura…")
		d := b2
		if b.id != 2 {
			if d, err = s.rt68dRead(b); err != nil {
				return nil, "", genFail("Lettura", err)
			}
		}
		img = append(img, d...)
	}
	if err := s.rt68dEnd("la radio non ha confermato la fine della lettura"); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	if err := rt68dNorm(img); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(rt68dSize, rt68dSize, "Lettura completata")
	return img, "", nil
}

// rt68dPause: attesa fra la lettura e la scrittura di una scheda nuova (nelle prove è zero)
var rt68dPause = 2 * time.Second

// rt68dMerge: canali e zone della scheda dentro la memoria letta dalla radio;
// le liste di scansione della radio tornano al solo «canale selezionato»
// (i canali di prima non ci sono più). Tutto il resto resta quello della radio.
func rt68dMerge(radio, card []byte) []byte {
	out := append([]byte{}, radio...)
	copy(out[rt68dChOff:rt68dChOff+rt68dChans*rt68dRec], card[rt68dChOff:])
	copy(out[rt68dZnOff:rt68dZnOff+rt68dZones*rt68dZoneRec], card[rt68dZnOff:])
	for c := 1; c <= rt68dChans; c++ {
		rt68dUnlinkScan(out, c)
	}
	return out
}

// rt68dUnlinkScan: solo le liste di scansione (rt68dUnlink senza le zone)
func rt68dUnlinkScan(img []byte, cnum int) {
	zn := append([]byte{}, img[rt68dZnOff:rt68dZnOff+rt68dZones*rt68dZoneRec]...)
	rt68dUnlink(img, cnum)
	copy(img[rt68dZnOff:], zn)
}

// rt68dCheck: prima di scrivere, almeno un canale e ogni zona fatta di canali che esistono
func rt68dCheck(img []byte) error {
	n := 0
	for i := 0; i < rt68dChans; i++ {
		if rt68dValid(img, i) {
			n++
		}
	}
	if n == 0 {
		return fmt.Errorf("la radio deve avere almeno un canale")
	}
	nz := rt68dZoneCount(img)
	if nz == 0 {
		return fmt.Errorf("nella memoria non ci sono zone")
	}
	for z := 0; z < nz; z++ {
		l, _ := rt68dZoneGet(img, z)
		for _, c := range l {
			if c < 1 || c > rt68dChans || !rt68dValid(img, c-1) {
				return fmt.Errorf("la zona %d contiene un canale che non esiste (%d)", z+1, c)
			}
		}
	}
	return nil
}

func (f rt68dFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != rt68dSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	if rt68dFresh(img) {
		// scheda nuova: identità, contatti, chiavi e impostazioni non ci sono.
		// Prima si legge la radio, poi si scrivono canali e zone della scheda
		if err := rt68dCheck(img); err != nil {
			return "", err
		}
		cur, _, err := f.Download(ctx, m, port, func(int, int, string) {})
		if err != nil {
			return "", err
		}
		if rt68dFresh(cur) {
			return "", rErr("risposta inattesa della radio")
		}
		img = rt68dMerge(cur, img)
		if err := sleepCtx(ctx, rt68dPause); err != nil {
			return "", errCancelled
		}
	}
	img = append([]byte{}, img...)
	rt68dRenum(img)
	if err := rt68dCheck(img); err != nil {
		return "", err
	}
	total := 0
	for _, b := range rt68dBlocks {
		if b.write {
			total += b.n
		}
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, total, "Collegamento con la radio…")
	if _, err := s.rt68dStart(); err != nil {
		return "", genFail("Identificazione", err)
	}
	done := 0
	for _, b := range rt68dBlocks {
		if !b.write {
			continue
		}
		prog(done, total, "Scrittura…")
		a := rt68dOff[b.id]
		body := append([]byte{byte(b.id), byte(b.id >> 8)}, img[a:a+b.n]...)
		if err := s.send(rt68dPkt(0x23, [2]byte{0x44, 0x11}, body)); err != nil {
			return "", err
		}
		ack, err := s.rt68dReply([2]byte{0x54, 0x11}, rt68dAckMax)
		if err == errCancelled {
			return "", err
		}
		if err != nil || len(ack) != 1 || ack[0] != 0 {
			_ = s.send(rt68dPkt(0x23, [2]byte{0x41, 0x11}, make([]byte, 4)))
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", b.id))
		}
		done += b.n
	}
	if err := s.rt68dEnd("la radio non ha confermato la fine della scrittura"); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}

// identLast: saluto proprio, in coda a «Identifica»
func (rt68dFam) identLast() {}
