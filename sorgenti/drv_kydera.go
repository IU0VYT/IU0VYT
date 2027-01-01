// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Famiglia «Kydera» (4.103): Retevis RT73 (= Kydera CDR-300UV, Radioddity DB25-D)
// e Retevis RB22.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Kydera_RT73_RB22_2026-12-30.md.
// Fonti dei fatti: la descrizione del protocollo nel ramo «rt73» di qdmr e lo
// strumento libero «cperadiotools» di David Pye, M0DMP (tutti e due GPL-3); il
// programma del costruttore è servito solo a riconoscere che la RB22 usa lo stesso
// programma della RT73. Qui non c'è codice loro.
//
// Collegamento: porta seriale del cavo USB, 115200 baud, 8N1.
//   Lettura
//   - si mandano 31 byte: «Flash Read » (con lo spazio), poi zeri, con 3C alla
//     posizione 12 e 37 alla posizione 18;
//   - la radio risponde con due spazi, «Read_2M_», due zeri, cinque numeri di 16 bit
//     (il quarto e il quinto, sommati, sono i blocchi da leggere), poi versione e
//     data del firmware, ora, e la sigla fra «+» («+DRS-300UV+136-480MHZ+»),
//     riempita con FF;
//   - per ogni blocco si manda «Read» e la radio manda 2048 byte;
//   - alla fine la radio manda «ChecksumR» e quattro byte: la somma di tutti i
//     byte della memoria, su 32 bit, dal byte alto (4.104: letta su due catture
//     di radio vere allegate alla segnalazione 165 di qdmr; ora si controlla).
//   Scrittura
//   - 31 byte: «Flash Write», zeri, 3C alla posizione 12, il numero dei blocchi alle
//     posizioni 17-18 (prima il byte alto);
//   - la radio risponde con due spazi, «Write_2M_» e gli stessi dati del firmware;
//   - si mandano i blocchi da 2048 byte; a ognuno la radio risponde «Write»; dopo
//     l'ultimo manda «ChecksumW» e quattro byte: la stessa somma, calcolata dalla
//     radio su ciò che ha ricevuto (4.104: si confronta con quella dei dati mandati).
//
// Memoria (posizioni dentro l'immagine letta):
//   0      128 byte con i dati dell'apparato (numero di fabbrica, numero di serie,
//          modello, firmware, gamma, data, sigla del firmware)
//   5007   numero delle zone (16 bit)
//   5009   numero dei canali (16 bit)
//   5011   numero dei contatti (16 bit)
//   111616 contatti, 16 byte l'uno. Lo spazio dei contatti è arrotondato a 1024 byte
//          e, se i 1024 sono in numero pari, allungato di altri 1024: le zone
//          cominciano quindi sempre all'inizio di un blocco da 2048
//   poi    le zone, 32 byte l'una: numero (0-1), nome (3-12), primo canale (13-14,
//          contato dall'inizio delle zone, in righe da 32 byte, più uno) e numero
//          dei canali (15-16)
//   poi    i canali, 32 byte l'uno, zona dopo zona:
//          0-1   numero
//          2-11  nome (10 caratteri, finito con zero)
//          12-15 frequenza di ricezione in Hz; 16-19 di trasmissione
//          20    C0 tipo (0 analogico, 1 DMR, 2 e 3 misti), 20 potenza alta,
//                10 banda larga (25 kHz), 08 allarme, 04 avviso, 02, 01 slot in ricezione
//          21    C0 regola di trasmissione, 10 tipo di messaggio, 0F codice colore
//          23    lista di ricezione; 24 lista di scansione
//          25    C0 ripetitore, 10 sola ricezione, 0F
//          26    0C tipo del tono in trasmissione, 03 in ricezione
//                (0 nessuno, 1 CTCSS, 2 DCS, 3 DCS invertito)
//          27    tono in ricezione, 28 in trasmissione: posizione nell'elenco
//          29    F0 codice colore in trasmissione e bit degli slot
//          30    contatto: il NUMERO del contatto, da 1 (4.104, da una memoria
//                vera: i canali «PRVT» portano 15 e il contatto numero 15 è la
//                chiamata privata, quelli «DISC» 16 = il gruppo 4000); 31 canale APRS
//   Contatto (16 byte): numero da 1 (0-1), tipo (2: 4 gruppo, 5 chiamata privata,
//   6 a tutti), nome di 10 caratteri (3-12), numero DMR dal byte basso (13-15).
//
// Scelte di prudenza (nessuna radio provata dal vero):
//   - la memoria letta si apre solo se la sua struttura torna in ogni punto
//     (zone in fila, somma dei canali, frequenze sensate);
//   - di un canale esistente si cambiano nome, frequenze, potenza, larghezza di
//     banda, sola ricezione e, nei canali analogici, i toni. Tutto il resto del
//     canale e della memoria (zone, contatti, liste, impostazioni, dati
//     dell'apparato) torna nella radio com'era;
//   - un canale non si crea, non si cancella e non cambia tipo: vorrebbe dire
//     rifare zone e posizioni di tutta la memoria;
//   - si scrive solo un file letto dalla stessa radio; prima di scrivere la radio
//     viene riletta e, se nel frattempo è cambiata, niente viene scritto;
//   - RB22: per ora sola lettura.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

const (
	kdrHdr     = 16 // intestazione nostra: sigla, «letta da una radio», lunghezza
	kdrBlock   = 2048
	kdrMinMem  = 0x1C000
	kdrMaxBlk  = 2048
	kdrInfoLen = 128
	kdrZoneCnt = 5007
	kdrChanCnt = 5009
	kdrContCnt = 5011
	kdrContAt  = 111616
	kdrRec     = 32
	kdrSlots   = 4000
	kdrWait    = 3 * time.Second
	kdrGap     = 250 * time.Millisecond
	kdrWrWait  = 8 * time.Second
)

var kdrMagic = []byte("KYDERA\x01")

// parole del dialogo, scritte come byte perché non sono testi da tradurre:
// «Flash Read », «Flash Write», «Read», «Read_2M_», «Write_2M_», «Write», «Check»
var (
	kdrWRead   = []byte{0x46, 0x6C, 0x61, 0x73, 0x68, 0x20, 0x52, 0x65, 0x61, 0x64, 0x20}
	kdrWWrite  = []byte{0x46, 0x6C, 0x61, 0x73, 0x68, 0x20, 0x57, 0x72, 0x69, 0x74, 0x65}
	kdrWPage   = []byte{0x52, 0x65, 0x61, 0x64}
	kdrWReadOK = []byte{0x52, 0x65, 0x61, 0x64, 0x5F, 0x32, 0x4D, 0x5F}
	kdrWWrOK   = []byte{0x57, 0x72, 0x69, 0x74, 0x65, 0x5F, 0x32, 0x4D, 0x5F}
	kdrWAck    = []byte{0x57, 0x72, 0x69, 0x74, 0x65}
	kdrWCheck  = []byte{0x43, 0x68, 0x65, 0x63, 0x6B}
)

const kdrNote = "Radio DMR della famiglia Kydera; protocollo e mappa della memoria da fonti libere. Si leggono tutti i canali, nell'ordine delle zone della radio. " +
	"Di un canale che la radio ha già si cambiano nome, frequenze, potenza, larghezza di banda, sola ricezione, nei canali analogici i toni e, " +
	"nei canali DMR, codice colore, slot e contatto (colonne della scheda; il contatto che manca viene aggiunto in coda all'elenco della radio, finché c'è posto); zone, liste e impostazioni restano quelle della radio. Un canale non si crea, non si cancella e non cambia tipo. "

type kdrOpt struct {
	tag string // sigla che la radio deve dichiarare ("" = qualsiasi altra)
	ro  bool   // sola lettura
}

type kdrFam struct{}

func init() {
	pw := func(hi, lo float64) []genPower {
		return []genPower{{fmt.Sprintf("Alta %g W", hi), hi, 0}, {fmt.Sprintf("Bassa %g W", lo), lo, 2}}
	}
	genRegister(
		&genModel{ID: "kyd-rt73", Vendor: "Retevis", Model: "RT73", Name: "Retevis RT73", NoChirp: true,
			Slots: kdrSlots, First: 1, NameMax: 10, Powers: pw(20, 5),
			Bands:  []band{{136000000, 174000000}, {400000000, 480000000}},
			Narrow: true, DCS: kdrDCS, Baud: 115200, Fam: kdrFam{}, Opt: &kdrOpt{tag: "300UV"}, Digital: "DMR",
			Notes: kdrNote + "Si scrive solo un file letto dalla stessa radio. Non provata su una radio vera: prima la sola lettura."},
		&genModel{ID: "kyd-rb22", Vendor: "Retevis", Model: "RB22", Name: "Retevis RB22", NoChirp: true,
			Slots: kdrSlots, First: 1, NameMax: 10, Powers: pw(5, 1),
			Bands:  []band{{400000000, 480000000}},
			Narrow: true, DCS: kdrDCS, Baud: 115200, Fam: kdrFam{}, Opt: &kdrOpt{ro: true}, Digital: "DMR",
			Notes: "Radio DMR della famiglia Kydera (stesso programma della RT73). Per ora SOLA LETTURA: i canali si leggono e si possono salvare o convertire, " +
				"ma la scrittura nella radio resta spenta finché una lettura dal vero non conferma che la memoria è quella della RT73."},
	)
}

// kdrCTCSS: toni nell'ordine della radio (decimi di Hz)
var kdrCTCSS = []int{625, 670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230,
	1273, 1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966,
	1995, 2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

// kdrDCS: codici nell'ordine della radio
var kdrDCS = []int{17, 23, 25, 26, 31, 32, 36, 43, 47, 50, 51, 53, 54, 65, 71, 72, 73, 74, 114, 115, 116, 122, 125, 131, 132, 134,
	143, 145, 152, 155, 156, 162, 165, 172, 174, 205, 212, 223, 225, 226, 243, 244, 245, 246, 251, 252, 255, 261, 263, 265, 266,
	271, 274, 306, 311, 315, 325, 331, 332, 343, 346, 351, 356, 364, 365, 371, 411, 412, 413, 423, 431, 432, 445, 446, 452, 454,
	455, 462, 464, 465, 466, 503, 506, 516, 523, 526, 532, 546, 565, 606, 612, 624, 627, 631, 632, 645, 646, 654, 662, 664, 703,
	712, 723, 731, 732, 734, 743, 754}

func (kdrFam) imgSize(m *genModel) int { return kdrHdr + kdrMinMem }

// blankImg: memoria senza zone né canali, non letta da una radio
func (kdrFam) blankImg(m *genModel) []byte {
	img := make([]byte, kdrHdr, kdrHdr+kdrMinMem)
	copy(img, kdrMagic)
	binary.LittleEndian.PutUint32(img[8:], kdrMinMem)
	img = append(img, bytes.Repeat([]byte{0xFF}, kdrMinMem)...)
	copy(img[kdrHdr+kdrZoneCnt:], make([]byte, 6))
	return img
}

func (kdrFam) Match(m *genModel, img []byte) bool { return kdrMem(img) != nil }

// noIdent: il saluto avvia subito la lettura dell'intera memoria: non va usato per
// riconoscere la radio da «Identifica»
func (kdrFam) noIdent() {}

// kdrMem: la parte dell'immagine che è la memoria della radio (nil se il file non è nostro)
func kdrMem(img []byte) []byte {
	if len(img) < kdrHdr+kdrMinMem || !bytes.Equal(img[:len(kdrMagic)], kdrMagic) {
		return nil
	}
	n := int(binary.LittleEndian.Uint32(img[8:]))
	if n < kdrMinMem || n%kdrBlock != 0 || kdrHdr+n > len(img) {
		return nil
	}
	return img[kdrHdr : kdrHdr+n]
}

type kdrLay struct {
	zones, chans, contacts int
	zoneAt, chanAt         int
}

// kdrLayout: dove stanno zone e canali, dai tre contatori. Controlla solo che
// tutto stia dentro la memoria
func kdrLayout(mem []byte) (*kdrLay, error) {
	if len(mem) < kdrMinMem {
		return nil, fmt.Errorf("memoria incompleta (%d byte)", len(mem))
	}
	l := &kdrLay{
		zones:    int(binary.LittleEndian.Uint16(mem[kdrZoneCnt:])),
		chans:    int(binary.LittleEndian.Uint16(mem[kdrChanCnt:])),
		contacts: int(binary.LittleEndian.Uint16(mem[kdrContCnt:])),
	}
	l.zoneAt = kdrContAt + kdrContSpace(l.contacts)
	l.chanAt = l.zoneAt + kdrRec*l.zones
	if l.chans > kdrSlots || l.chanAt+kdrRec*l.chans > len(mem) {
		return nil, fmt.Errorf("zone e canali dichiarati (%d e %d, con %d contatti) non stanno nella memoria letta", l.zones, l.chans, l.contacts)
	}
	return l, nil
}

// kdrContSpace: spazio occupato da n contatti (arrotondato a 1024 byte; se i
// 1024 sono in numero pari, altri 1024)
func kdrContSpace(n int) int {
	cb := (n*16 + 1023) / 1024 * 1024
	if cb/1024%2 == 0 {
		cb += 1024
	}
	return cb
}

// kdrSum: somma di controllo della memoria (tutti i byte, 32 bit)
func kdrSum(mem []byte) uint32 {
	var s uint32
	for _, c := range mem {
		s += uint32(c)
	}
	return s
}

// kdrBook (4.104): l'elenco dei contatti. Le «voci» sono i numeri di contatto da
// 1 a 255 (il canale porta il numero in un byte). Un contatto nuovo nasce in coda
// all'elenco, con il numero successivo, solo se: i contatti presenti sono
// numerati in fila da 1; lo spazio dei contatti non cresce (altrimenti zone e
// canali andrebbero spostati); i 16 byte della voce nuova sono vuoti.
func kdrBook(mem []byte, l *kdrLay) *dmrBook {
	rec := func(k int) []byte { return mem[kdrContAt+16*k:][:16] }
	b := &dmrBook{n: 255}
	b.entry = func(k int) (byte, uint32, bool) {
		if k >= l.contacts {
			return 0, 0, false
		}
		r := rec(k)
		if int(binary.LittleEndian.Uint16(r)) != k+1 {
			return 0, 0, true
		}
		id := uint32(r[13]) | uint32(r[14])<<8 | uint32(r[15])<<16
		switch r[2] {
		case 4:
			return dmrGroup, id, true
		case 5:
			return dmrPrivate, id, true
		case 6:
			return dmrAll, id, true
		}
		return 0, 0, true
	}
	n := l.contacts
	if n >= 255 || kdrContSpace(n+1) != kdrContSpace(n) {
		// nessun posto: l'elenco finisce con i contatti che ci sono
		b.n = n
		if b.n > 255 {
			b.n = 255
		}
		b.create = func(int, byte, uint32, []byte) {}
		return b
	}
	for k := 0; k < n; k++ {
		if int(binary.LittleEndian.Uint16(rec(k))) != k+1 {
			return b // elenco in una forma non prevista: non si aggiunge
		}
	}
	for _, c := range rec(n) {
		if c != 0 && c != 0xFF {
			return b
		}
	}
	b.create = func(k int, kind byte, number uint32, name []byte) {
		r := rec(k)
		copy(r, make([]byte, 16))
		binary.LittleEndian.PutUint16(r, uint16(k+1))
		r[2] = map[byte]byte{dmrGroup: 4, dmrPrivate: 5, dmrAll: 6}[kind]
		if len(name) > 10 { // «TG 16777215» non ci sta: resta il numero
			name = []byte(fmt.Sprint(number))
		}
		copy(r[3:13], name)
		r[13], r[14], r[15] = byte(number), byte(number>>8), byte(number>>16)
		l.contacts = k + 1
		binary.LittleEndian.PutUint16(mem[kdrContCnt:], uint16(l.contacts))
	}
	return b
}

// kdrCheck: la struttura deve tornare in ogni punto, altrimenti la memoria non è
// quella che il programma conosce
func kdrCheck(mem []byte) (*kdrLay, error) {
	l, err := kdrLayout(mem)
	if err != nil {
		return nil, err
	}
	next := l.zones + 1
	for z := 0; z < l.zones; z++ {
		r := mem[l.zoneAt+kdrRec*z:][:kdrRec]
		off, cnt := int(binary.LittleEndian.Uint16(r[13:])), int(binary.LittleEndian.Uint16(r[15:]))
		if off != next {
			return nil, fmt.Errorf("la zona %d comincia alla riga %d invece che alla %d", z+1, off, next)
		}
		next += cnt
	}
	if next != l.zones+1+l.chans {
		return nil, fmt.Errorf("i canali delle zone sono %d, quelli dichiarati %d", next-l.zones-1, l.chans)
	}
	for g := 0; g < l.chans; g++ {
		r := mem[l.chanAt+kdrRec*g:][:kdrRec]
		for _, o := range []int{12, 16} {
			if hz := int64(binary.LittleEndian.Uint32(r[o:])); hz < 30000000 || hz > 1000000000 {
				return nil, fmt.Errorf("il canale %d ha una frequenza impossibile (%d Hz)", g+1, hz)
			}
		}
	}
	return l, nil
}

func kdrRow(mem []byte, l *kdrLay, g int) []byte { return mem[l.chanAt+kdrRec*g:][:kdrRec] }

func (kdrFam) Rec(m *genModel, img []byte, i int) []byte {
	mem := kdrMem(img)
	if l, err := kdrLayout(mem); err == nil && i >= 0 && i < l.chans {
		return append([]byte{}, kdrRow(mem, l, i)...)
	}
	return nil
}

// PutRec: i canali di questa radio non si spostano (stanno nelle zone, in fila)
func (kdrFam) PutRec(m *genModel, img []byte, i int, raw []byte) {}

func kdrName(b []byte) string {
	if k := bytes.IndexByte(b, 0); k >= 0 {
		b = b[:k]
	}
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c < 0x20 || c > 0x7E {
			c = '?'
		}
		out = append(out, c)
	}
	return strings.TrimRight(string(out), " ")
}

// kdrToneDec: tipo (0-3) e posizione nell'elenco; ok = false se la posizione è fuori elenco
func kdrToneDec(kind, idx byte) (genTone, bool) {
	switch kind {
	case 0:
		return genTone{}, true
	case 1:
		if int(idx) < len(kdrCTCSS) {
			return genTone{Mode: "Tone", Hz10: kdrCTCSS[idx]}, true
		}
	default:
		if int(idx) < len(kdrDCS) {
			return genTone{Mode: "DTCS", Code: kdrDCS[idx], Inv: kind == 3}, true
		}
	}
	return genTone{}, false
}

func kdrToneEnc(t genTone) (kind, idx byte, err error) {
	switch t.Mode {
	case "":
		return 0, 0, nil
	case "Tone":
		for k, v := range kdrCTCSS {
			if v == t.Hz10 {
				return 1, byte(k), nil
			}
		}
		return 0, 0, fmt.Errorf("il tono %s non è fra quelli di questa radio", t.String())
	case "DTCS":
		for k, v := range kdrDCS {
			if v == t.Code {
				if t.Inv {
					return 3, byte(k), nil
				}
				return 2, byte(k), nil
			}
		}
		return 0, 0, fmt.Errorf("il codice %s non è fra quelli di questa radio", t.String())
	}
	return 0, 0, fmt.Errorf("tono non valido")
}

func (f kdrFam) Get(m *genModel, img []byte, i int) *Chan {
	mem := kdrMem(img)
	l, err := kdrLayout(mem)
	if err != nil || i < 0 || i >= l.chans {
		return nil
	}
	r := kdrRow(mem, l, i)
	c := &Chan{
		Name:   kdrName(r[2:12]),
		Rx:     int64(binary.LittleEndian.Uint32(r[12:])),
		Tx:     int64(binary.LittleEndian.Uint32(r[16:])),
		Narrow: r[20]&0x10 == 0,
		Dig:    r[20]>>6 != 0,
		TxOff:  r[25]&0x10 != 0,
		Power:  2,
	}
	if r[20]&0x20 != 0 {
		c.Power = 0
	}
	if c.TxOff {
		c.Tx = c.Rx
	}
	if !c.Dig {
		if t, ok := kdrToneDec(r[26]&3, r[27]); ok {
			c.RxTone = t.String()
		}
		if t, ok := kdrToneDec(r[26]>>2&3, r[28]); ok {
			c.TxTone = t.String()
		}
	} else {
		// 4.104: si mostrano il codice colore e lo slot di trasmissione
		c.CC = fmt.Sprint(int(r[29] >> 4))
		c.Slot = 1 + int(r[29]>>1&1)
		c.Contact = kdrBook(mem, l).text(int(r[30]))
	}
	return c
}

// dmrFields (4.104): la scheda ha le colonne «Codice colore» e «Slot». Fatti
// della descrizione del canale di qdmr (ramo «rt73», doc/code/kydera_channel.txt):
// byte 29, bit 4-7 codice colore in trasmissione, bit 1 slot in trasmissione
// (0 = slot 1); byte 21, bit 0-3 codice colore in ricezione; byte 20, bit 0 slot
// in ricezione. Un dato che cambia si scrive in trasmissione e in ricezione; uno
// che non cambia lascia stare tutti e due. Il contatto (byte 30) è il numero del
// contatto (kdrBook); la casella vuota lascia quello che c'è, perché non è
// accertato che lo zero valga «nessuno».
func (kdrFam) dmrFields() {}

func kdrNoNew(m *genModel, i int) error {
	return fmt.Errorf("il canale %d della %s non c'è nella radio: per ora si modificano solo i canali che la radio ha già", i+1, m.Name)
}
func kdrNoDel(m *genModel, i int) error {
	return fmt.Errorf("il canale %d della %s non si può cancellare: su questa radio il programma non rifà ancora le zone", i+1, m.Name)
}
func kdrNoTone(m *genModel, i int) error {
	return fmt.Errorf("il canale %d della %s è digitale: i toni valgono solo per i canali analogici", i+1, m.Name)
}
func kdrNoKind(m *genModel, i int) error {
	return fmt.Errorf("il canale %d della %s non può passare da analogico a digitale o viceversa: il tipo resta quello della radio", i+1, m.Name)
}

// Set cambia solo ciò che è diverso dal canale che c'è già. La riga si prepara a
// parte e si copia nella memoria solo se tutto è valido
func (f kdrFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	mem := kdrMem(img)
	l, err := kdrLayout(mem)
	if err != nil {
		return fmt.Errorf("immagine della memoria non valida: %v", err)
	}
	if i < 0 || i >= m.Slots {
		return fmt.Errorf("posizione %d fuori dalla memoria", i+1)
	}
	old := f.Get(m, img, i)
	if c == nil && old == nil {
		return nil
	}
	if c == nil || old == nil {
		return kdrApply(m, nil, nil, nil, i, old, c, false)
	}
	row := append([]byte{}, kdrRow(mem, l, i)...)
	if err := kdrApply(m, mem, l, row, i, old, c, true); err != nil {
		return err
	}
	copy(kdrRow(mem, l, i), row)
	return nil
}

// kdrApply porta nel canale (32 byte) le differenze fra old e c; con un errore la
// riga può essere cambiata in parte: chi chiama lavora su una copia. Il contatto
// nuovo si crea nella memoria solo con commit, e solo alla fine, quando non ci
// sono più errori possibili
func kdrApply(m *genModel, mem []byte, l *kdrLay, r []byte, i int, old, c *Chan, commit bool) error {
	switch {
	case c == nil && old == nil:
		return nil
	case c == nil:
		return kdrNoDel(m, i)
	case old == nil:
		return kdrNoNew(m, i)
	case c.Dig != old.Dig:
		return kdrNoKind(m, i)
	case old.Dig && (strings.TrimSpace(c.RxTone) != "" || strings.TrimSpace(c.TxTone) != ""):
		return kdrNoTone(m, i)
	}
	// 4.104: codice colore e slot (vuoti, o uguali a quelli mostrati = restano com'erano)
	var dmr dmrPlan
	var book *dmrBook
	if c.Dig {
		want := &Chan{Dig: true, CC: c.CC, Slot: c.Slot, Contact: c.Contact}
		if want.CC == old.CC {
			want.CC = ""
		}
		if want.Slot == old.Slot {
			want.Slot = 0
		}
		book = kdrBook(mem, l)
		var err error
		if dmr, err = book.check(i, true, int(r[30]), want); err != nil {
			return err
		}
		if strings.TrimSpace(c.Contact) == "" {
			dmr.call.keep = true
		}
	}
	// le gamme si controllano solo sulle frequenze che cambiano: un canale che la
	// radio ha già fuori gamma si può sempre rinominare o riscrivere com'è
	if (c.Rx != old.Rx && !m.inBands(c.Rx)) || (!c.TxOff && c.Tx != int64(binary.LittleEndian.Uint32(r[16:])) && !m.inBands(c.Tx)) {
		return fmt.Errorf("canale %d: frequenza fuori dalle gamme della %s", i+1, m.Name)
	}
	name := strings.TrimRight(c.Name, " ")
	if name != old.Name {
		if len(name) > m.NameMax {
			return fmt.Errorf("canale %d: nome più lungo di %d caratteri", i+1, m.NameMax)
		}
		for _, ch := range []byte(name) {
			if ch < 0x20 || ch > 0x7E {
				return fmt.Errorf("canale %d: il nome ammette solo lettere non accentate, cifre e segni comuni", i+1)
			}
		}
		copy(r[2:12], make([]byte, 10))
		copy(r[2:12], name)
	}
	if !old.Dig {
		for k, s := range []string{c.RxTone, c.TxTone} {
			t, err := genToneParse(s)
			if err != nil {
				return err
			}
			if t.String() == []string{old.RxTone, old.TxTone}[k] {
				continue
			}
			kind, idx, err := kdrToneEnc(t)
			if err != nil {
				return fmt.Errorf("canale %d: %v", i+1, err)
			}
			if k == 0 {
				r[26] = r[26]&^0x03 | kind
				r[27] = idx
			} else {
				r[26] = r[26]&^0x0C | kind<<2
				r[28] = idx
			}
		}
	}
	if c.Rx != old.Rx {
		binary.LittleEndian.PutUint32(r[12:], uint32(c.Rx))
	}
	if c.TxOff != old.TxOff {
		r[25] &^= 0x10
		if c.TxOff {
			r[25] |= 0x10
		}
	}
	if !c.TxOff && c.Tx != int64(binary.LittleEndian.Uint32(r[16:])) {
		binary.LittleEndian.PutUint32(r[16:], uint32(c.Tx))
	}
	if (c.Power == 0) != (old.Power == 0) {
		r[20] &^= 0x20
		if c.Power == 0 {
			r[20] |= 0x20
		}
	}
	if c.Narrow != old.Narrow {
		r[20] &^= 0x10
		if !c.Narrow {
			r[20] |= 0x10
		}
	}
	if c.Dig {
		if dmr.cc >= 0 {
			r[29] = r[29]&0x0F | byte(dmr.cc)<<4
			r[21] = r[21]&0xF0 | byte(dmr.cc)
		}
		if dmr.slot != 0 {
			r[29] = r[29]&^0x02 | byte(dmr.slot-1)<<1
			r[20] = r[20]&^0x01 | byte(dmr.slot-1)
		}
		if !dmr.call.keep {
			if commit {
				r[30] = byte(book.apply(dmr.call))
			} else {
				r[30] = byte(dmr.call.ref)
			}
		}
	}
	return nil
}

// LockedImg: dice prima della scrittura se il canale può andare in quella
// posizione (stesse regole di Set, provate su una copia della riga): così
// conversioni e ponti mettono da parte ciò che la radio non può tenere, con un
// avviso, invece di fermarsi
func (f kdrFam) LockedImg(m *genModel, img []byte, i int, old, want *Chan) error {
	if want == nil || old == nil {
		return kdrApply(m, nil, nil, nil, i, old, want, false)
	}
	mem := kdrMem(img)
	l, err := kdrLayout(mem)
	if err != nil || i < 0 || i >= l.chans {
		return kdrNoNew(m, i)
	}
	return kdrApply(m, mem, l, append([]byte{}, kdrRow(mem, l, i)...), i, old, want, false)
}

// lockedSlotImg: le prove comuni di scrittura (che creano e cancellano canali) qui
// non valgono; quelle di questa famiglia sono in kydera_4103_test.go
func (kdrFam) lockedSlotImg(m *genModel, img []byte, i int) bool { return true }

// readOnly: scheda per ora in sola lettura (RB22)
func (kdrFam) readOnly(m *genModel) bool { return m.Opt.(*kdrOpt).ro }

// ---- collegamento

func kdrCmd(verb []byte, b17, b18 byte) []byte {
	b := make([]byte, 31)
	copy(b, verb)
	b[12], b[17], b[18] = 0x3C, b17, b18
	return b
}

// kdrIdle: ciò che la radio manda finché non tace per kdrGap (al massimo max byte)
func kdrIdle(s *rawSess, first time.Duration, max int) ([]byte, error) {
	var out []byte
	wait := first
	for len(out) < max {
		b := readUpTo(s.ctx, s.p, 1, wait)
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(b) == 0 {
			break
		}
		out = append(out, b[0])
		wait = kdrGap
	}
	return out, nil
}

// kdrTag: la sigla che la radio dichiara fra i «+» («DRS-300UV 136-480MHZ»)
func kdrTag(head []byte) string {
	// i primi 20 byte dopo «Read_2M_» sono numeri: lì un 2B non è un «+»
	skip := 20
	if len(head) < skip {
		return ""
	}
	a := bytes.IndexByte(head[skip:], '+')
	if a < 0 {
		return ""
	}
	t := head[skip+a+1:]
	if k := bytes.IndexByte(t, 0xFF); k >= 0 {
		t = t[:k]
	}
	return strings.TrimSpace(strings.ReplaceAll(strings.Trim(kdrName(t), "+"), "+", " "))
}

func kdrModelOK(m *genModel, head []byte) error {
	o := m.Opt.(*kdrOpt)
	tag := kdrTag(head)
	is73 := strings.Contains(tag, "300UV")
	if (o.tag != "" && !strings.Contains(tag, o.tag)) || (o.tag == "" && is73) {
		if tag == "" {
			tag = "senza sigla"
		}
		return rErr("la radio collegata si presenta come «%s»: non è una %s %s. Niente è stato letto né scritto", tag, m.Vendor, m.Model)
	}
	return nil
}

// kdrReadAll: una sessione di lettura completa; restituisce la memoria della radio
func (f kdrFam) kdrReadAll(ctx context.Context, m *genModel, port string, prog Progress, from, span int) ([]byte, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	defer s.p.Close()
	fail := func(step string, err error) ([]byte, error) {
		if err == errCancelled {
			return nil, err
		}
		return nil, genFail(step, err)
	}
	if err := s.sleep(100 * time.Millisecond); err != nil {
		return nil, err
	}
	if err := s.send(kdrCmd(kdrWRead, 0, 0x37)); err != nil {
		return nil, err
	}
	head, err := kdrIdle(s, kdrWait, 512)
	if err != nil {
		return nil, err
	}
	p := bytes.Index(head, kdrWReadOK)
	switch {
	case len(head) == 0:
		return fail("Identificazione", rErr("la radio non risponde"))
	case p < 0 || len(head) < p+20:
		return fail("Identificazione", rErr("risposta della radio non riconosciuta: non è una %s %s", m.Vendor, m.Model))
	}
	if err := kdrModelOK(m, head[p:]); err != nil {
		return fail("Identificazione", err)
	}
	nb := int(binary.LittleEndian.Uint16(head[p+16:])) + int(binary.LittleEndian.Uint16(head[p+18:]))
	if nb*kdrBlock < kdrMinMem || nb > kdrMaxBlk {
		return fail("Identificazione", rErr("la radio dichiara %d blocchi di memoria: valore non previsto, lettura non avviata", nb))
	}
	mem := make([]byte, 0, nb*kdrBlock)
	for b := 0; b < nb; b++ {
		prog(from+b*span/nb, from+span, "Lettura…")
		if err := s.send(kdrWPage); err != nil {
			return nil, err
		}
		d := readUpTo(ctx, s.p, kdrBlock, kdrWait)
		if ctx.Err() != nil {
			return nil, errCancelled
		}
		if len(d) != kdrBlock {
			return fail("Lettura", rErr("lettura del blocco %d di %d non riuscita (%d byte su %d)", b+1, nb, len(d), kdrBlock))
		}
		mem = append(mem, d...)
	}
	// «ChecksumR» e quattro byte: la somma di tutti i byte letti
	tail := readUpTo(ctx, s.p, 13, kdrWait)
	if ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(tail) > 0 && !bytes.HasPrefix(tail, kdrWCheck) {
		return fail("Lettura", rErr("la radio ha chiuso la lettura in modo non previsto"))
	}
	if len(tail) == 13 && binary.BigEndian.Uint32(tail[9:]) != kdrSum(mem) {
		return fail("Lettura", rErr("la somma di controllo mandata dalla radio non torna con i dati letti: la lettura non è valida. Controlla il cavo e riprova"))
	}
	return mem, nil
}

func kdrStructErr(err error) error {
	return rErr("la memoria letta non ha la struttura che il programma conosce (%v): per prudenza non viene usata", err)
}

func (f kdrFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, 100, "Collegamento con la radio…")
	mem, err := f.kdrReadAll(ctx, m, port, prog, 0, 100)
	if err != nil {
		return nil, "", err
	}
	if _, err := kdrCheck(mem); err != nil {
		return nil, "", genFail("Lettura", kdrStructErr(err))
	}
	img := make([]byte, kdrHdr, kdrHdr+len(mem))
	copy(img, kdrMagic)
	img[7] = 1
	binary.LittleEndian.PutUint32(img[8:], uint32(len(mem)))
	img = append(img, mem...)
	prog(100, 100, "Lettura completata")
	return img, "", nil
}

func (f kdrFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if m.Opt.(*kdrOpt).ro {
		return "", rErr("la %s per ora è in sola lettura: niente è stato scritto nella radio", m.Name)
	}
	want := kdrMem(img)
	if want == nil {
		return "", fmt.Errorf("immagine della memoria non valida")
	}
	if img[7] != 1 {
		return "", rErr("questa scheda non è stata letta da una radio: niente è stato scritto. Leggi prima la radio e modifica i suoi canali")
	}
	wl, err := kdrCheck(want)
	if err != nil {
		return "", rErr("il file non ha una struttura valida (%v): niente è stato scritto", err)
	}
	prog(0, 200, "Collegamento con la radio…")
	cur, err := f.kdrReadAll(ctx, m, port, prog, 0, 100)
	if err != nil {
		return "", err
	}
	stop := func(f string, a ...interface{}) (string, error) { return "", genFail("Scrittura", rErr(f, a...)) }
	cl, err := kdrCheck(cur)
	if err != nil {
		return "", genFail("Scrittura", kdrStructErr(err))
	}
	if !bytes.Equal(cur[:kdrInfoLen], want[:kdrInfoLen]) {
		return stop("la radio collegata non è quella da cui è stato letto questo file (dati dell'apparato diversi): niente è stato scritto. Leggi prima la radio")
	}
	// 4.104: il file può avere contatti in più, aggiunti in coda dal programma;
	// quelli che la radio ha devono essere gli stessi e lo spazio non deve crescere
	if len(cur) != len(want) || cl.zones != wl.zones || cl.chans != wl.chans || cl.zoneAt != wl.zoneAt ||
		!bytes.Equal(cur[cl.zoneAt:cl.chanAt], want[wl.zoneAt:wl.chanAt]) {
		return stop("zone o canali della radio sono cambiati dopo la lettura di questo file: niente è stato scritto. Leggi di nuovo la radio")
	}
	if wl.contacts < cl.contacts || !bytes.Equal(cur[kdrContAt:kdrContAt+16*cl.contacts], want[kdrContAt:kdrContAt+16*cl.contacts]) {
		return stop("i contatti della radio sono cambiati dopo la lettura di questo file: niente è stato scritto. Leggi di nuovo la radio")
	}
	out := append([]byte{}, cur...)
	changed := 0
	if wl.contacts > cl.contacts {
		copy(out[kdrContAt+16*cl.contacts:kdrContAt+16*wl.contacts], want[kdrContAt+16*cl.contacts:])
		binary.LittleEndian.PutUint16(out[kdrContCnt:], uint16(wl.contacts))
		changed++
	}
	for g := 0; g < cl.chans; g++ {
		a, b := kdrRow(out, cl, g), kdrRow(want, wl, g)
		if bytes.Equal(a, b) {
			continue
		}
		if !bytes.Equal(a[:2], b[:2]) || a[20]>>6 != b[20]>>6 {
			return stop("il canale %d della radio non è più quello del file: niente è stato scritto. Leggi di nuovo la radio", g+1)
		}
		copy(a, b)
		changed++
	}
	if changed == 0 {
		prog(200, 200, "Nessuna differenza: la radio ha già questi canali")
		return "", nil
	}
	if _, err := kdrCheck(out); err != nil {
		return "", genFail("Scrittura", kdrStructErr(err))
	}
	// un canale DMR non può rimandare a un contatto che non c'è
	for g := 0; g < wl.chans; g++ {
		if r := kdrRow(out, wl, g); r[20]>>6 != 0 && int(r[30]) > wl.contacts && r[30] != kdrRow(cur, cl, g)[30] {
			return stop("il canale %d rimanda a un contatto che non è nell'elenco: niente è stato scritto", g+1)
		}
	}
	// seconda sessione: la scrittura dell'intera memoria
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	if err := s.sleep(500 * time.Millisecond); err != nil {
		return "", err
	}
	nb := len(out) / kdrBlock
	if err := s.send(kdrCmd(kdrWWrite, byte(nb>>8), byte(nb))); err != nil {
		return "", err
	}
	head, err := kdrIdle(s, kdrWait, 512)
	if err != nil {
		return "", err
	}
	p := bytes.Index(head, kdrWWrOK)
	if p < 0 {
		if len(head) == 0 {
			return stop("la radio non risponde alla richiesta di scrittura: niente è stato scritto")
		}
		return stop("risposta della radio non riconosciuta: niente è stato scritto")
	}
	if err := kdrModelOK(m, head[p:]); err != nil {
		return "", genFail("Scrittura", err)
	}
	sumBad := false
	for b := 0; b < nb; b++ {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(100+b*100/nb, 200, "Scrittura…")
		blk := out[b*kdrBlock:][:kdrBlock]
		for o := 0; o < kdrBlock; o += 256 {
			if err := s.send(blk[o : o+256]); err != nil {
				return "", err
			}
		}
		ack := readUpTo(ctx, s.p, 5, kdrWrWait)
		if ctx.Err() != nil {
			return "", errCancelled
		}
		last := b == nb-1
		var tail []byte
		switch {
		case bytes.Equal(ack, kdrWAck):
			if last { // «ChecksumW» e quattro byte, se arrivano
				tail = readUpTo(ctx, s.p, 13, kdrWait)
			}
		case last && bytes.Equal(ack, kdrWCheck):
			tail = append(ack, readUpTo(ctx, s.p, 8, kdrWait)...)
		default:
			return stop("la radio non ha confermato il blocco %d di %d: la scrittura è incompleta. Rileggi la radio e controlla i canali; se serve, riscrivi", b+1, nb)
		}
		if k := bytes.Index(tail, kdrWCheck); k >= 0 && len(tail) >= k+13 {
			sumBad = binary.BigEndian.Uint32(tail[k+9:]) != kdrSum(out)
		}
	}
	if sumBad {
		return stop("la radio ha confermato una somma di controllo diversa da quella dei dati mandati: la scrittura non è sicura. Rileggi la radio e controlla i canali; se serve, riscrivi")
	}
	prog(200, 200, "Scrittura completata")
	return "", nil
}
