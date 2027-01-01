// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Ailunce HD1 e HD2 (Retevis), DMR bibanda (4.103).
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ailunce_HD1_2026-12-30.md. Fonte
// dei fatti: la descrizione del protocollo e della memoria nella proposta
// «Added support for Ailunce HD1» di qdmr (Thomas Schlieter; GPL-3), che l'autore
// dichiara confrontata con una radio vera e con il programma del costruttore. Qui
// non c'è codice loro.
//
// Collegamento: cavo USB-seriale, 8N1. Il programma del costruttore chiede 115200
// baud, ma la radio va circa il 6 % più veloce: si usano 120000 baud.
//
// Trame (richieste e risposte):
//   68 <comando> <verso> 01 <b4> <b5> <lunghezza> <indirizzo> [dati] 10
//   (lunghezza e indirizzo di 16 bit, prima il byte basso)
//   comando 0D: 16 byte con i dati dell'apparato
//   comando 0F: spazio «piccolo», indirizzato a byte
//   comando 31: spazio «grande», indirizzato a pagine da 1024 byte
//   verso 00 lettura, 01 scrittura; nelle risposte del comando 31 il verso è 02.
//   Una scrittura è confermata dalla sua intestazione, senza dati, e dal 10.
// Una sessione di scrittura comincia con la trama dell'ora (68 0F 05, sei numeri
// di 16 bit, 10), che la radio ripete, e con tre letture. Ogni sessione finisce
// con «END»: la radio si riavvia.
//
// Memoria usata dal programma:
//   spazio piccolo 2000  bit «canale libero» (a 0 se il canale esiste)
//   spazio piccolo 2177  bit della scansione (a 0 se il canale esiste ed è in scansione)
//   pagina 1BCC          3000 canali da 176 byte
//   pagina 2200          250 zone da 145 byte (numero dei canali, 64 posizioni
//                        di 16 bit, nome di 16 caratteri a 81h): colonna «Zone»
//   spazio piccolo 2950  impostazioni generali (settings_hd1.go)
//   spazio piccolo 4000  32 ID DMR da 20 byte (numero di 32 bit, nome di 16)
// Canale: nome a 84h (14), frequenze in BCD a 94h e 98h (decine di Hz), A1h
// (40 digitale, 20 e 10 verso dello scostamento, 0C potenza, 01 scansione), toni
// a A4h e A6h, A9h (80 digitale, 40 banda larga).
//
// HD2 (stessa fonte, proposta «Added support for Ailunce HD2»): stesso dialogo, con
// queste differenze:
//   - la sessione comincia con «END» (riavvio), tre secondi di attesa e il comando
//     «SLC7000», a cui la radio risponde «BJDR380»; deve essere il primo messaggio
//     dopo il riavvio. Prima di una lettura si chiede anche il firmware («GetVer»,
//     35 byte);
//   - nelle richieste di lettura b5 dipende dall'indirizzo (hd2Tag);
//   - lo spazio piccolo va da 2900 a 5B7F in un'area sola; lo spazio grande ha in
//     più le pagine 1E03, 4000 e 4280-4282;
//   - la scrittura ha 283 trame e finisce con i 16 byte dei dati dell'apparato
//     (comando 0E, b4 64, b5 60);
//   - nome del canale di 12 caratteri (i due byte dopo sono campi della HD2, che
//     restano com'erano) e 256 zone.
//
// Scelte di prudenza (nessuna radio provata dal vero):
//   - si leggono e si scrivono solo le aree che legge e scrive il programma del
//     costruttore, nello stesso ordine e con le stesse trame;
//   - si scrive solo una memoria letta da una radio: impostazioni, contatti, liste,
//     zone e tutto ciò che il programma non gestisce tornano nella radio com'erano;
//   - prima di scrivere si controlla la sigla della radio;
//   - una scrittura non confermata non si ripete: ci si ferma e lo si dice.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	hd1Hdr     = 16
	hd1Page    = 1024
	hd1NCh     = 3000
	hd1Rec     = 0xB0
	hd1NameLen = 14
	hd1NZones  = 250
	hd1ZoneRec = 0x91
	hd1ZoneCh  = 64

	hd1ChPage   = 0x1BCC // pagina dei canali
	hd1ZonePage = 0x2200 // pagina delle zone
	hd1FreeBits = 0x2000 // spazio piccolo
	hd1ScanBits = 0x2177
	hd1ModelAt  = 0xE800

	hd1CmdInfo  = 0x0D
	hd1CmdSmall = 0x0F
	hd1CmdBulk  = 0x31
	hd2CmdBands = 0x0E

	hd1ToSmall = 1500 * time.Millisecond
	hd1ToBulk  = 3 * time.Second
	hd1ToWrite = 5 * time.Second
	hd1Tries   = 30
)

var hd1Magic = []byte("AILHD1\x01")

// hd1ToWriteV: attesa della conferma di una scrittura (variabile solo per le prove)
var hd1ToWriteV = hd1ToWrite

// 4.104: dopo «END» la radio si riavvia. La fonte (qdmr, provato su una HD1 con il
// firmware 2.3.4-GPS) dice che, con gli annunci vocali accesi, una scrittura
// cominciata troppo presto dopo il riavvio fa ripartire la radio a metà
// scrittura, anche se la radio risponde già: una scrittura della HD1 comincia
// quindi almeno 10 secondi dopo l'ultimo «END» mandato dal programma (succede
// quando la scrittura segue subito una lettura, per esempio la copia di
// sicurezza). hd1SettleV è variabile solo per le prove.
const hd1Settle = 10 * time.Second

var (
	hd1SettleV  = hd1Settle
	hd1EndMu    sync.Mutex
	hd1LastEnd  time.Time
	hd1SleepCtx = func(ctx context.Context, d time.Duration) bool {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
			return true
		}
	}
)

// hd1SettleLeft: quanto manca perché sia passato il tempo dopo l'ultimo riavvio
func hd1SettleLeft() time.Duration {
	hd1EndMu.Lock()
	defer hd1EndMu.Unlock()
	if hd1LastEnd.IsZero() {
		return 0
	}
	return hd1SettleV - time.Since(hd1LastEnd)
}

// sigla che la radio dichiara a E800 («IHD8580») e parola di chiusura («END»),
// scritte come byte perché non sono testi da tradurre
var (
	hd1Model = []byte{0x49, 0x48, 0x44, 0x38, 0x35, 0x38, 0x30}
	hd1End   = []byte{0x45, 0x4E, 0x44}
)

type hd1Area struct{ at, n int }

// hd1Opt: ciò che cambia fra HD1 e HD2
type hd1Opt struct {
	magic   []byte
	small   []hd1Area // aree dello spazio piccolo, nell'ordine dell'immagine (l'ultima è la sigla)
	bulk    []hd1Area // aree dello spazio grande (pagine), nell'ordine dell'immagine
	rdSmall []int     // ordine di lettura: aree dello spazio piccolo prima dello spazio grande
	rdBulk  []int     // ordine di lettura delle aree dello spazio grande
	wrSmall []hd1Area // scrittura, spazio piccolo (trame da 128 byte)
	wrBulk  []hd1Area // scrittura, spazio grande (trame da 4 pagine)
	steps   string    // quante trame di scrittura per ogni valore di b4, da 00 in su
	lastB4  byte      // b4 dell'ultima trama, se diverso (0 = no)
	overB4  byte      // b4 oltre l'ultima trama prevista
	nameLen int
	zones   int
	hd2     bool
}

// hd1Steps, hd2Steps: valori della sequenza del programma del costruttore riportati dalla fonte
const hd1Steps = "1122122122122121221221221221221221221221221212215334334333433433433433433343343343343334334334334333"
const hd2Steps = "1322322322232232232232232232223223223223223223254554554554545545545545455455454554552"

var hd1O = &hd1Opt{magic: []byte("AILHD1\x01"),
	small:   []hd1Area{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x1980}, {0x5000, 0xA00}, {0xE000, 0x40}, {hd1ModelAt, 8}},
	bulk:    []hd1Area{{0x1B84, 0x24C}, {0x1DF8, 0x0B}, {0x21D8, 0x50}},
	rdSmall: []int{0, 1, 2, 3}, rdBulk: []int{0, 2, 1},
	wrSmall: []hd1Area{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x1980}, {0x5000, 0xA00}, {0x59C0, 0x80}},
	wrBulk:  []hd1Area{{0x1B84, 0x24C}, {0x21D8, 0x50}, {0x1DF8, 0x0C}},
	steps:   hd1Steps, overB4: 0x63, nameLen: hd1NameLen, zones: hd1NZones}

var hd2O = &hd1Opt{magic: []byte("AILHD2\x01"),
	small:   []hd1Area{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x3280}, {0xE000, 0x40}, {hd1ModelAt, 8}},
	bulk:    []hd1Area{{0x1B84, 0x24C}, {0x1DF8, 0x0C}, {0x21D8, 0x50}, {0x4000, 1}, {0x4280, 3}},
	rdSmall: []int{0, 1, 2}, rdBulk: []int{0, 2, 1, 3, 4},
	wrSmall: []hd1Area{{0x0000, 0x180}, {0x2000, 0x300}, {0x2900, 0x3280}, {0x5B40, 0x80}},
	wrBulk:  []hd1Area{{0x1B84, 0x24C}, {0x21D8, 0x50}, {0x1DF8, 0x0C}, {0x4000, 4}, {0x4280, 4}},
	steps:   hd2Steps, lastB4: 0x5F, overB4: 0x54, nameLen: 12, zones: 256, hd2: true}

// frames: trame di una scrittura completa (senza quella finale dei dati dell'apparato della HD2)
func (o *hd1Opt) frames() int {
	n := 0
	for _, a := range o.wrSmall {
		n += a.n / 128
	}
	for _, a := range o.wrBulk {
		n += a.n / 4
	}
	return n
}

func (o *hd1Opt) progress(frame int) byte {
	if o.lastB4 != 0 && frame == o.frames()-1 {
		return o.lastB4
	}
	for v := 0; v < len(o.steps); v++ {
		if frame -= int(o.steps[v] - '0'); frame < 0 {
			return byte(v)
		}
	}
	return o.overB4
}

func (o *hd1Opt) size() int {
	n := hd1Hdr + 16
	for _, a := range o.small {
		n += a.n
	}
	for _, a := range o.bulk {
		n += a.n * hd1Page
	}
	return n
}

// smallAt: posizione nell'immagine del byte addr dello spazio piccolo (-1 = fuori dalle aree lette)
func (o *hd1Opt) smallAt(addr int) int {
	p := hd1Hdr + 16
	for _, a := range o.small {
		if addr >= a.at && addr < a.at+a.n {
			return p + addr - a.at
		}
		p += a.n
	}
	return -1
}

// bulkAt: posizione nell'immagine della pagina page dello spazio grande (-1 = fuori)
func (o *hd1Opt) bulkAt(page int) int {
	p := o.smallAt(hd1ModelAt) + 8
	for _, a := range o.bulk {
		if page >= a.at && page < a.at+a.n {
			return p + (page-a.at)*hd1Page
		}
		p += a.n * hd1Page
	}
	return -1
}

func (o *hd1Opt) ok(img []byte) bool {
	return len(img) == o.size() && bytes.Equal(img[:len(o.magic)], o.magic)
}

func (o *hd1Opt) row(img []byte, i int) []byte {
	return img[o.bulkAt(hd1ChPage)+i*hd1Rec:][:hd1Rec]
}

func (o *hd1Opt) zone(img []byte, z int) []byte {
	return img[o.bulkAt(hd1ZonePage)+z*hd1ZoneRec:][:hd1ZoneRec]
}

// le stesse cose per la HD1, con i nomi usati dalle prove
func hd1Progress(frame int) byte       { return hd1O.progress(frame) }
func hd1ImgSize() int                  { return hd1O.size() }
func hd1Small(addr int) int            { return hd1O.smallAt(addr) }
func hd1Bulk(page int) int             { return hd1O.bulkAt(page) }
func hd1OK(img []byte) bool            { return hd1O.ok(img) }
func hd1Row(img []byte, i int) []byte  { return hd1O.row(img, i) }
func hd1Zone(img []byte, z int) []byte { return hd1O.zone(img, z) }

// hd2Tag: b5 di una richiesta di lettura della HD2
func hd2Tag(cmd byte, addr, n int) byte {
	if cmd == hd1CmdBulk {
		return byte(0xFF - (0x15 + (addr-0x88)>>8))
	}
	return byte(0xFF - (0x10 + addr>>8 + (addr&0xFF+n-1)>>7))
}

const hd1Note = "Radio DMR bibanda; protocollo e mappa della memoria da una fonte libera (qdmr). Canali analogici e DMR: nome, frequenze, potenza, larghezza di banda, toni, scansione e zone. " +
	"Dei canali DMR si regolano anche codice colore, slot e contatto: nella colonna «Contatto» si scrive il numero del gruppo (es. 222), «P» e il numero per una chiamata privata oppure «*» per la chiamata a tutti; un contatto che manca nell'elenco della radio viene aggiunto. Un canale DMR nuovo senza questi dati nasce con codice colore 1, slot 1 e senza contatto. Nella colonna «Gruppi RX» si scrivono i numeri dei gruppi che il canale ascolta, separati da virgole (al massimo 32): la radio li tiene dentro il canale, e un gruppo che manca fra i contatti viene aggiunto. Gli altri dati DMR restano com'erano. " +
	"Nella colonna «Zone» si scrivono i numeri delle zone di cui fa parte il canale (fino a 64 canali per zona): un canale nuovo senza zone non entra in nessuna zona, e una zona che non c'era viene creata con il nome «Zone» e il suo numero. Un canale cancellato viene tolto dalle zone. " +
	"Fra le impostazioni: ID DMR e nome della radio, squelch, annunci vocali e nomi delle zone. Si scrive solo una memoria letta da una radio. " +
	"Dopo ogni lettura e ogni scrittura la radio si riavvia. Non provata su una radio vera: prima la sola lettura."

type hd1Fam struct{}

func init() {
	genRegister(&genModel{ID: "rt-hd1", Vendor: "Retevis", Model: "HD1", Name: "Retevis (Ailunce) HD1", NoChirp: true,
		Slots: hd1NCh, First: 1, NameMax: hd1NameLen,
		Powers: []genPower{{"Alta", 10, 0}, {"Media", 4, 1}, {"Bassa", 1, 2}},
		Bands:  []band{{136000000, 174000000}, {400000000, 480000000}},
		Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsAll(), Baud: 120000, Fam: hd1Fam{}, Opt: hd1O, Digital: "DMR",
		Notes: hd1Note},
		&genModel{ID: "rt-hd2", Vendor: "Retevis", Model: "HD2", Name: "Retevis (Ailunce) HD2", NoChirp: true,
			Slots: hd1NCh, First: 1, NameMax: 12,
			Powers: []genPower{{"Alta", 10, 0}, {"Media", 4, 1}, {"Bassa", 1, 2}},
			Bands:  []band{{136000000, 174000000}, {400000000, 480000000}},
			Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsAll(), Baud: 120000, Fam: hd1Fam{}, Opt: hd2O, Digital: "DMR",
			Notes: hd1Note})
}

func hd1o(m *genModel) *hd1Opt { return m.Opt.(*hd1Opt) }

func (hd1Fam) imgSize(m *genModel) int { return hd1o(m).size() }

// blankImg: memoria vuota, non letta da una radio (serve a preparare i canali; non si può scrivere)
func (hd1Fam) blankImg(m *genModel) []byte {
	o := hd1o(m)
	img := bytes.Repeat([]byte{0xFF}, o.size())
	copy(img, make([]byte, hd1Hdr))
	copy(img, o.magic)
	copy(img[o.smallAt(hd1ModelAt):], append(append([]byte{}, hd1Model...), 0))
	return img
}

func (hd1Fam) Match(m *genModel, img []byte) bool { return hd1o(m).ok(img) }

// noIdent: la velocità è fuori dal comune e ogni sessione finisce con il riavvio
// della radio: la scheda si sceglie a mano
func (hd1Fam) noIdent() {}

func hd1Used(r []byte) bool {
	for _, b := range r {
		if b != 0xFF {
			return true
		}
	}
	return false
}

// hd1BCD: numero BCD di n byte, byte basso per primo; ok = false se una cifra non è decimale
func hd1BCD(b []byte) (int64, bool) {
	var v int64
	for k := len(b) - 1; k >= 0; k-- {
		hi, lo := int64(b[k]>>4), int64(b[k]&15)
		if hi > 9 || lo > 9 {
			return 0, false
		}
		v = v*100 + hi*10 + lo
	}
	return v, true
}

func hd1PutBCD(b []byte, v int64) {
	for k := range b {
		b[k] = byte(v%10) | byte(v/10%10)<<4
		v /= 100
	}
}

func hd1ToneDec(v uint16) string {
	if v == 0xFFFF {
		return ""
	}
	if v&0x8000 != 0 {
		d0, d1, d2 := int(v>>8&15), int(v>>4&15), int(v&15)
		if v&0x3000 != 0 || d0 > 7 || d1 > 7 || d2 > 7 {
			return ""
		}
		return genTone{Mode: "DTCS", Code: d0*100 + d1*10 + d2, Inv: v&0x4000 != 0}.String()
	}
	hz10, ok := hd1BCD([]byte{byte(v), byte(v >> 8)})
	if !ok || hz10 <= 0 {
		return ""
	}
	return genTone{Mode: "Tone", Hz10: int(hz10)}.String()
}

func hd1ToneEnc(t genTone) (uint16, error) {
	switch t.Mode {
	case "":
		return 0xFFFF, nil
	case "Tone":
		if t.Hz10 <= 0 || t.Hz10 > 9999 {
			return 0, fmt.Errorf("tono non valido")
		}
		v := t.Hz10
		return uint16(v/1000%10<<12 | v/100%10<<8 | v/10%10<<4 | v%10), nil
	case "DTCS":
		c := t.Code
		if c < 0 || c > 777 || c%10 > 7 || c/10%10 > 7 {
			return 0, fmt.Errorf("codice DCS non valido")
		}
		v := uint16(0x8000 | c/100<<8 | c/10%10<<4 | c%10)
		if t.Inv {
			v |= 0x4000
		}
		return v, nil
	}
	return 0, fmt.Errorf("tono non valido")
}

func hd1Name(b []byte) string {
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

func (hd1Fam) Get(m *genModel, img []byte, i int) *Chan {
	o := hd1o(m)
	if !o.ok(img) || i < 0 || i >= hd1NCh {
		return nil
	}
	r := o.row(img, i)
	if !hd1Used(r) {
		return nil
	}
	rx, ok1 := hd1BCD(r[0x94:0x98])
	tx, ok2 := hd1BCD(r[0x98:0x9C])
	if !ok1 || !ok2 || rx == 0 {
		return nil
	}
	c := &Chan{Name: hd1Name(r[0x84 : 0x84+o.nameLen]), Rx: rx * 10, Tx: tx * 10,
		Dig: r[0xA1]&0x40 != 0, Scan: r[0xA1]&0x01 != 0, Narrow: r[0xA9]&0x40 == 0}
	switch r[0xA1] >> 2 & 3 {
	case 0:
		c.Power = 2
	case 1:
		c.Power = 1
	}
	if !c.Dig {
		c.RxTone = hd1ToneDec(binary.LittleEndian.Uint16(r[0xA4:]))
		c.TxTone = hd1ToneDec(binary.LittleEndian.Uint16(r[0xA6:]))
	}
	if c.Dig {
		c.CC = strconv.Itoa(int(r[0xAA] >> 4))
		c.Slot = 1 + int(r[0xAA]&1)
		c.Contact = o.contactText(img, binary.LittleEndian.Uint32(r[0x9C:]))
		c.RxGroups = dmrRxJoin(o.rxGroups(img, r)) // 4.104
	}
	c.Banks = hd1ZoneText(o.zonesOf(img, i))
	return c
}

// hd1Fresh: canale nuovo come lo crea il programma del costruttore
func hd1Fresh(r []byte) {
	for k := range r {
		r[k] = 0
	}
	for k := 0; k < 0x84; k++ { // lista dei membri vuota e i quattro FF che la seguono
		r[k] = 0xFF
	}
	r[0xA1] = 2<<2 | 0x01 // potenza alta, nella scansione
	r[0xA3] = 5           // tempo massimo 75 s
	r[0xA4], r[0xA5], r[0xA6], r[0xA7] = 0xFF, 0xFF, 0xFF, 0xFF
	r[0xAA] = 1 << 4      // codice colore 1, slot 1
	r[0xAB] = 1<<6 | 0x20 // trasmissione sempre permessa, ricezione GPS
}

// bits aggiorna i due bit del canale i nelle tabelle dello spazio piccolo
func (o *hd1Opt) bits(img []byte, i int) {
	r := o.row(img, i)
	used := hd1Used(r)
	for _, t := range []struct {
		at  int
		off bool // bit a 0
	}{{hd1FreeBits, used}, {hd1ScanBits, used && r[0xA1]&1 != 0}} {
		p := o.smallAt(t.at) + i/8
		if t.off {
			img[p] &^= 1 << (i % 8)
		} else {
			img[p] |= 1 << (i % 8)
		}
	}
}

// ---- dati dei canali DMR (4.103): codice colore (AAh, bit 4-7), slot (AAh, bit 0
// = slot 2) e contatto chiamato (9Ch: 100001 + posizione nell'elenco dei contatti,
// 0 = nessuno). Contatti: pagina 1B84, 1000 voci da 72 byte (numero di 32 bit,
// tipo al byte 4: 4 gruppo, 5 privata, 6 a tutti; nome di 16 caratteri dal byte
// 5); tabella di bit dei contatti presenti a pagina 1BCA + 140h (a 0 se c'è).

const (
	hd1NCont    = 1000
	hd1ContRec  = 0x48
	hd1ContPage = 0x1B84
	hd1ContBits = 0x1BCA*hd1Page + 0x140
	hd1ContRef  = 100001
	hd1AllID    = 16777215
)

func (hd1Fam) dmrFields() {}

func (o *hd1Opt) contact(img []byte, k int) []byte {
	return img[o.bulkAt(hd1ContPage)+k*hd1ContRec:][:hd1ContRec]
}

// hd1ContText: testo della colonna per una voce dei contatti («» se la voce è
// libera o di un tipo non previsto)
func hd1ContText(r []byte) string {
	if !hd1Used(r) {
		return ""
	}
	n := binary.LittleEndian.Uint32(r)
	switch r[4] {
	case 4:
		return strconv.FormatUint(uint64(n), 10)
	case 5:
		return "P" + strconv.FormatUint(uint64(n), 10)
	case 6:
		return "*"
	}
	return ""
}

// contactText: testo della colonna «Contatto» per il riferimento di un canale
func (o *hd1Opt) contactText(img []byte, ref uint32) string {
	if ref < hd1ContRef || ref >= hd1ContRef+hd1NCont {
		return ""
	}
	return hd1ContText(o.contact(img, int(ref-hd1ContRef)))
}

// hd1Call: che cosa fare del contatto di un canale
type hd1Call struct {
	keep   bool   // resta com'è
	ref    uint32 // riferimento da scrivere (0 = nessun contatto)
	create int    // voce libera in cui creare il contatto (-1 = no)
	kind   byte
	number uint32
}

// contactPlan: testo della colonna → contatto. Si usa la voce che c'è già; se
// manca, il contatto si crea nella prima voce libera. Niente viene cambiato qui
func (o *hd1Opt) contactPlan(img []byte, text string) (hd1Call, error) {
	text = strings.ToUpper(strings.TrimSpace(text))
	if text == "" {
		return hd1Call{create: -1}, nil
	}
	bad := fmt.Errorf("contatto non valido: scrivi il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234) oppure «*» per la chiamata a tutti")
	call := hd1Call{create: -1, kind: 4}
	digits := text
	switch {
	case text == "*":
		call.kind, call.number, digits = 6, hd1AllID, ""
	case text[0] == 'P':
		call.kind, digits = 5, text[1:]
	}
	if call.kind != 6 {
		n, err := strconv.ParseUint(digits, 10, 32)
		if err != nil || n < 1 || n > hd1AllID || digits[0] == '+' {
			return hd1Call{}, bad
		}
		call.number = uint32(n)
	}
	want := hd1ContText([]byte{byte(call.number), byte(call.number >> 8), byte(call.number >> 16), 0, call.kind})
	free := -1
	for k := 0; k < hd1NCont; k++ {
		r := o.contact(img, k)
		if !hd1Used(r) {
			if free < 0 {
				free = k
			}
			continue
		}
		if hd1ContText(r) == want {
			call.ref = hd1ContRef + uint32(k)
			return call, nil
		}
	}
	if free < 0 {
		return hd1Call{}, fmt.Errorf("il contatto %s non è nell'elenco della radio e non c'è posto per aggiungerlo (%d contatti)", want, hd1NCont)
	}
	call.create, call.ref = free, hd1ContRef+uint32(free)
	return call, nil
}

// contactApply crea il contatto se serve (nome: «TG», «ID» o «All Call» e il
// numero) e restituisce il riferimento da scrivere nel canale
func (o *hd1Opt) contactApply(img []byte, call hd1Call) uint32 {
	if call.create < 0 {
		return call.ref
	}
	r := o.contact(img, call.create)
	for k := 0; k < 0x45; k++ {
		r[k] = 0
	}
	binary.LittleEndian.PutUint32(r, call.number)
	r[4] = call.kind
	name := []byte{0x41, 0x6C, 0x6C, 0x20, 0x43, 0x61, 0x6C, 0x6C} // «All Call»
	switch call.kind {
	case 4:
		name = append([]byte{0x54, 0x47, 0x20}, strconv.FormatUint(uint64(call.number), 10)...) // «TG n»
	case 5:
		name = append([]byte{0x49, 0x44, 0x20}, strconv.FormatUint(uint64(call.number), 10)...) // «ID n»
	}
	copy(r[5:], name)
	p := o.bulkAt(hd1ContBits/hd1Page) + hd1ContBits%hd1Page
	img[p+call.create/8] &^= 1 << (call.create % 8)
	return call.ref
}

// ---- 4.104: gruppi di ricezione (colonna «Gruppi RX»). Il canale non rimanda a
// una lista: tiene nei suoi primi 128 byte l'elenco dei contatti che ascolta, 32
// riferimenti di 32 bit (100000 + posizione del contatto: uno in meno del
// riferimento del contatto di trasmissione; FFFFFFFF = vuoto). Come il programma
// del costruttore, nell'elenco vanno solo i gruppi. Le liste di ricezione che la
// radio ha in memoria (pagina 21D8) sono solo modelli da cui il programma del
// costruttore copia: qui non si toccano.

const (
	hd1RxMembers = 32
	hd1RxRef     = 100000
)

// dmrRxGroups: quanti gruppi di ricezione tiene un canale
func (hd1Fam) dmrRxGroups() int { return hd1RxMembers }

// rxGroups: numeri dei gruppi nell'elenco del canale r
func (o *hd1Opt) rxGroups(img, r []byte) []uint32 {
	var nums []uint32
	for k := 0; k < hd1RxMembers; k++ {
		ref := binary.LittleEndian.Uint32(r[4*k:])
		if ref < hd1RxRef || ref >= hd1RxRef+hd1NCont {
			continue
		}
		c := o.contact(img, int(ref-hd1RxRef))
		if hd1Used(c) && c[4] == 4 {
			nums = append(nums, binary.LittleEndian.Uint32(c))
		}
	}
	return nums
}

// rxPlan: testo della colonna → riferimenti da scrivere nel canale e contatti da
// creare prima. Qui non si cambia niente. pend: il contatto di trasmissione che
// lo stesso canale sta per creare (la sua voce non è più libera, e se è proprio
// uno dei gruppi chiesti si usa quella)
func (o *hd1Opt) rxPlan(img []byte, text string, pend hd1Call) ([]uint32, []hd1Call, error) {
	nums, _, err := dmrRxParse(text, hd1RxMembers)
	if err != nil || len(nums) == 0 {
		return nil, nil, err
	}
	have := map[uint32]int{}
	var spare []int
	for k := 0; k < hd1NCont; k++ {
		c := o.contact(img, k)
		if !hd1Used(c) {
			if !(pend.create == k && !pend.keep) && len(spare) < len(nums) {
				spare = append(spare, k)
			}
			continue
		}
		if c[4] == 4 {
			n := binary.LittleEndian.Uint32(c)
			if _, ok := have[n]; !ok {
				have[n] = k
			}
		}
	}
	if !pend.keep && pend.create >= 0 && pend.kind == 4 {
		have[pend.number] = pend.create
	}
	var refs []uint32
	var mk []hd1Call
	for _, n := range nums {
		k, ok := have[n]
		if !ok {
			if len(spare) == 0 {
				return nil, nil, fmt.Errorf("il gruppo %d non è fra i contatti della radio e non c'è posto per aggiungerlo (%d contatti)", n, hd1NCont)
			}
			k = spare[0]
			spare = spare[1:]
			mk = append(mk, hd1Call{create: k, ref: hd1ContRef + uint32(k), kind: 4, number: n})
		}
		refs = append(refs, hd1RxRef+uint32(k))
	}
	return refs, mk, nil
}

// ---- zone (4.103): una zona è un elenco di al massimo 64 canali, e un canale può
// stare in più zone. Nella scheda è la colonna «Zone» (il campo Banks del canale):
// i numeri delle zone, da 1, separati da una virgola.

// chanBanks: quante zone ha la radio
func (hd1Fam) chanBanks(m *genModel) int { return hd1o(m).zones }

// banksAreZones: nella scheda la colonna si chiama «Zone»
func (hd1Fam) banksAreZones() {}

// hd1ZoneChans: i canali della zona, nell'ordine in cui ci sono
func hd1ZoneChans(zr []byte) []uint16 {
	var l []uint16
	for k := 0; k < hd1ZoneCh; k++ {
		if v := binary.LittleEndian.Uint16(zr[1+2*k:]); v != 0xFFFF {
			l = append(l, v)
		}
	}
	return l
}

// hd1ZonePut riscrive l'elenco della zona: canali in fila, posizioni libere a FFFF
func hd1ZonePut(zr []byte, l []uint16) {
	for k := 0; k < hd1ZoneCh; k++ {
		v := uint16(0xFFFF)
		if k < len(l) {
			v = l[k]
		}
		binary.LittleEndian.PutUint16(zr[1+2*k:], v)
	}
	zr[0] = byte(len(l))
}

// hd1ZoneHas: il canale i è nella zona. Una zona che non c'è ha il numero dei
// canali a FF (si guarda solo quel byte: la funzione gira per ogni canale e per
// ogni zona a ogni lettura dell'elenco)
func hd1ZoneHas(zr []byte, i int) bool {
	if zr[0] == 0xFF {
		return false
	}
	for k := 0; k < hd1ZoneCh; k++ {
		if int(binary.LittleEndian.Uint16(zr[1+2*k:])) == i {
			return true
		}
	}
	return false
}

// zonesOf: numeri (da 1) delle zone che contengono il canale i
func (o *hd1Opt) zonesOf(img []byte, i int) []int {
	var l []int
	for z := 0; z < o.zones; z++ {
		if hd1ZoneHas(o.zone(img, z), i) {
			l = append(l, z+1)
		}
	}
	return l
}

func hd1ZoneText(l []int) string {
	t := make([]string, len(l))
	for k, z := range l {
		t[k] = strconv.Itoa(z)
	}
	return strings.Join(t, ",")
}

// zoneDrop toglie il canale i dalla zona z (da 0), se c'è
func (o *hd1Opt) zoneDrop(img []byte, z, i int) {
	zr := o.zone(img, z)
	if !hd1ZoneHas(zr, i) {
		return
	}
	var keep []uint16
	for _, v := range hd1ZoneChans(zr) {
		if int(v) != i {
			keep = append(keep, v)
		}
	}
	hd1ZonePut(zr, keep)
}

// zoneAdd mette il canale i in coda alla zona z (da 0); una zona che non c'era
// nasce con il nome «Zone» e il suo numero. Chi chiama ha già controllato il posto
func (o *hd1Opt) zoneAdd(img []byte, z, i int) {
	zr := o.zone(img, z)
	if !hd1Used(zr) {
		hd1ZonePut(zr, nil)
		name := zr[0x81:hd1ZoneRec]
		for k := range name {
			name[k] = 0
		}
		copy(name, append([]byte{0x5A, 0x6F, 0x6E, 0x65, 0x20}, strconv.Itoa(z+1)...))
	}
	if hd1ZoneHas(zr, i) {
		return
	}
	hd1ZonePut(zr, append(hd1ZoneChans(zr), uint16(i)))
}

// unlink toglie il canale i da tutte le zone
func (o *hd1Opt) unlink(img []byte, i int) {
	for z := 0; z < o.zones; z++ {
		o.zoneDrop(img, z, i)
	}
}

// zonePlan: zone chieste per il canale i (testo della colonna) → zone da cui
// toglierlo e zone in cui metterlo. Errore se il testo non è valido o se una zona
// è piena: niente viene cambiato
func (o *hd1Opt) zonePlan(img []byte, i int, text string) (drop, add []int, err error) {
	want, ok := banksList(text, o.zones)
	if !ok {
		return nil, nil, fmt.Errorf("canale %d: zone non valide: scrivi i numeri delle zone da 1 a %d separati da una virgola (es. 1,3)", i+1, o.zones)
	}
	in := map[int]bool{}
	for _, z := range want {
		in[z-1] = true
	}
	for z := 0; z < o.zones; z++ {
		zr := o.zone(img, z)
		has := hd1ZoneHas(zr, i)
		switch {
		case has && !in[z]:
			drop = append(drop, z)
		case !has && in[z]:
			if hd1Used(zr) && len(hd1ZoneChans(zr)) >= hd1ZoneCh {
				return nil, nil, fmt.Errorf("canale %d: la zona %d è piena (%d canali)", i+1, z+1, hd1ZoneCh)
			}
			add = append(add, z)
		}
	}
	return drop, add, nil
}

func (f hd1Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	o := hd1o(m)
	if !o.ok(img) {
		return fmt.Errorf("immagine della memoria non valida")
	}
	if i < 0 || i >= hd1NCh {
		return fmt.Errorf("canale %d fuori dalla memoria", i+1)
	}
	r := o.row(img, i)
	if c == nil {
		if hd1Used(r) {
			for k := range r {
				r[k] = 0xFF
			}
			o.unlink(img, i)
			o.bits(img, i)
		}
		return nil
	}
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	for _, hz := range []int64{c.Rx, tx} {
		if hz <= 0 || hz >= 1000000000 || hz%10 != 0 {
			return fmt.Errorf("canale %d: la frequenza %s MHz non si può memorizzare in questa radio (passo minimo 10 Hz)", i+1, fmtMHz6(hz))
		}
	}
	name := strings.TrimRight(c.Name, " ")
	if len(name) > o.nameLen {
		return fmt.Errorf("canale %d: nome più lungo di %d caratteri", i+1, o.nameLen)
	}
	for _, ch := range []byte(name) {
		if ch < 0x20 || ch > 0x7E {
			return fmt.Errorf("canale %d: il nome ammette solo lettere non accentate, cifre e segni comuni", i+1)
		}
	}
	rt, tt := uint16(0xFFFF), uint16(0xFFFF)
	if !c.Dig {
		for k, s := range []string{c.RxTone, c.TxTone} {
			t, err := genToneParse(s)
			if err != nil {
				return err
			}
			v, err := hd1ToneEnc(t)
			if err != nil {
				return fmt.Errorf("canale %d: %v", i+1, err)
			}
			if k == 0 {
				rt = v
			} else {
				tt = v
			}
		}
	}
	zdrop, zadd, err := o.zonePlan(img, i, c.Banks)
	if err != nil {
		return err
	}
	cc, callTo := -1, hd1Call{keep: true}
	var rxSet bool // 4.104: i gruppi di ricezione cambiano
	var rxRefs []uint32
	var rxMake []hd1Call
	if c.Dig {
		if c.CC != "" {
			if cc, err = strconv.Atoi(c.CC); err != nil || cc < 0 || cc > 15 {
				return fmt.Errorf("canale %d: codice colore non valido: scrivi un numero da 0 a 15", i+1)
			}
		}
		if c.Slot < 0 || c.Slot > 2 {
			return fmt.Errorf("canale %d: slot non valido: 1 oppure 2", i+1)
		}
		cur := uint32(0)
		if hd1Used(r) {
			cur = binary.LittleEndian.Uint32(r[0x9C:])
		}
		if c.Contact != o.contactText(img, cur) {
			if callTo, err = o.contactPlan(img, c.Contact); err != nil {
				return fmt.Errorf("canale %d: %v", i+1, err)
			}
		}
		curRx := ""
		if hd1Used(r) && r[0xA1]&0x40 != 0 {
			curRx = dmrRxJoin(o.rxGroups(img, r))
		}
		if c.RxGroups != curRx {
			if rxRefs, rxMake, err = o.rxPlan(img, c.RxGroups, callTo); err != nil {
				return fmt.Errorf("canale %d: %v", i+1, err)
			}
			rxSet = true
		}
	}
	// da qui in poi niente può più fallire: la riga si cambia
	old := f.Get(m, img, i)
	if old == nil {
		hd1Fresh(r)
	}
	copy(r[0x84:0x84+o.nameLen], make([]byte, o.nameLen))
	copy(r[0x84:], name)
	hd1PutBCD(r[0x94:0x98], c.Rx/10)
	hd1PutBCD(r[0x98:0x9C], tx/10)
	r[0xA1] &^= 0x30
	switch {
	case tx < c.Rx:
		r[0xA1] |= 0x20
	case tx > c.Rx:
		r[0xA1] |= 0x10
	}
	if old == nil || old.Dig != c.Dig {
		r[0xA1] &^= 0x40
		r[0xA9] &^= 0x80
		if c.Dig {
			r[0xA1] |= 0x40
			r[0xA9] |= 0x80
		}
	}
	binary.LittleEndian.PutUint16(r[0xA4:], rt)
	binary.LittleEndian.PutUint16(r[0xA6:], tt)
	r[0xA9] &^= 0x40
	if !c.Dig && !c.Narrow {
		r[0xA9] |= 0x40
	}
	var pw byte
	switch m.Powers[m.powerIndex(c.Power)].Sem {
	case 0:
		pw = 2
	case 1:
		pw = 1
	}
	r[0xA1] = r[0xA1]&^0x0C | pw<<2
	r[0xA1] &^= 0x01
	if c.Scan {
		r[0xA1] |= 0x01
	}
	if c.Dig {
		if cc >= 0 {
			r[0xAA] = r[0xAA]&0x0F | byte(cc)<<4
		}
		if c.Slot != 0 {
			r[0xAA] = r[0xAA]&^1 | byte(c.Slot-1)
		}
		if !callTo.keep {
			binary.LittleEndian.PutUint32(r[0x9C:], o.contactApply(img, callTo))
		}
		if rxSet {
			for _, mk := range rxMake {
				o.contactApply(img, mk)
			}
			for k := 0; k < hd1RxMembers; k++ {
				ref := uint32(0xFFFFFFFF)
				if k < len(rxRefs) {
					ref = rxRefs[k]
				}
				binary.LittleEndian.PutUint32(r[4*k:], ref)
			}
		}
	}
	o.bits(img, i)
	for _, z := range zdrop {
		o.zoneDrop(img, z, i)
	}
	for _, z := range zadd {
		o.zoneAdd(img, z, i)
	}
	return nil
}

// fit: ciò che la memoria non può tenere (frequenze in decine di Hz su 8 cifre) si
// scarta quando si adatta un ponte o un canale di un'altra radio, con il motivo,
// invece di fermare tutta la scrittura (lo stesso controllo di Set)
func (hd1Fam) fit(m *genModel, c *Chan) (bool, string) {
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	for _, hz := range []int64{c.Rx, tx} {
		if hz <= 0 || hz >= 1000000000 || hz%10 != 0 {
			return false, "la frequenza " + fmtMHz6(hz) + " MHz non si può memorizzare in questa radio (passo minimo 10 Hz)"
		}
	}
	return true, ""
}

func (hd1Fam) Rec(m *genModel, img []byte, i int) []byte {
	o := hd1o(m)
	if !o.ok(img) || i < 0 || i >= hd1NCh {
		return nil
	}
	return append([]byte{}, o.row(img, i)...)
}

func (hd1Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	o := hd1o(m)
	if !o.ok(img) || i < 0 || i >= hd1NCh || len(raw) != hd1Rec {
		return
	}
	copy(o.row(img, i), raw)
	o.bits(img, i)
}

// ---- collegamento

// parole della HD2, scritte come byte perché non sono testi da tradurre:
// «SLC7000», «BJDR380», «GetVer», «HD2»
var (
	hd2Start = []byte{0x53, 0x4C, 0x43, 0x37, 0x30, 0x30, 0x30}
	hd2Reply = []byte{0x42, 0x4A, 0x44, 0x52, 0x33, 0x38, 0x30}
	hd2Ver   = []byte{0x47, 0x65, 0x74, 0x56, 0x65, 0x72}
	hd2Name  = []byte{0x48, 0x44, 0x32}
)

// hd2BootWait: attesa dopo il riavvio della HD2 (variabile solo per le prove)
var hd2BootWait = 3 * time.Second

type hd1Link struct {
	s      *rawSess
	o      *hd1Opt
	frames int  // trame di scrittura già mandate
	clean  bool // niente di vecchio in arrivo dalla radio
}

func hd1Head(cmd, dir, b4, b5 byte, n, addr int) []byte {
	return []byte{0x68, cmd, dir, 0x01, b4, b5, byte(n), byte(n >> 8), byte(addr), byte(addr >> 8)}
}

// flush scarta ciò che la radio ha già mandato
func (l *hd1Link) flush() {
	for len(readUpTo(l.s.ctx, l.s.p, 4096, 20*time.Millisecond)) > 0 && l.s.ctx.Err() == nil {
	}
}

// ask: una lettura (n byte all'indirizzo addr del comando cmd), con tre tentativi
func (l *hd1Link) ask(cmd byte, addr, n int) ([]byte, error) {
	b5 := byte(0)
	if l.o.hd2 {
		b5 = hd2Tag(cmd, addr, n)
	}
	req := append(hd1Head(cmd, 0, 0, b5, n, addr), 0x10)
	to := hd1ToSmall
	if cmd == hd1CmdBulk {
		to = hd1ToBulk
	}
	var last error
	for try := 0; try < 3; try++ {
		if try > 0 || !l.clean {
			l.flush() // solo dopo un tentativo andato male (o all'inizio): costa tempo
			l.clean = true
		}
		if l.s.ctx.Err() != nil {
			return nil, errCancelled
		}
		if err := l.s.send(req); err != nil {
			return nil, err
		}
		rep := readUpTo(l.s.ctx, l.s.p, 10+n+1, to)
		if l.s.ctx.Err() != nil {
			return nil, errCancelled
		}
		switch {
		case len(rep) == 0:
			last = rErr("la radio non risponde")
		case len(rep) != 10+n+1:
			last = rErr("risposta incompleta (%d byte su %d)", len(rep), 10+n+1)
		case rep[0] != 0x68 || rep[1] != cmd || rep[10+n] != 0x10 || !bytes.Equal(rep[6:10], req[6:10]):
			last = rErr("risposta non prevista dalla radio")
		default:
			return rep[10 : 10+n], nil
		}
	}
	return nil, last
}

// ready apre la sessione e restituisce i 16 byte dei dati dell'apparato.
// HD1: la radio è sorda per qualche secondo dopo l'accensione o un riavvio, quindi
// la richiesta si ripete. HD2: riavvio, attesa e comando di avvio, che deve essere
// il primo messaggio dopo il riavvio
func (l *hd1Link) ready() ([]byte, error) {
	if l.o.hd2 {
		l.end()
		if err := l.s.sleep(hd2BootWait); err != nil {
			return nil, err
		}
		ok := false
		for try := 0; try < 5 && !ok; try++ {
			l.flush()
			if l.s.ctx.Err() != nil {
				return nil, errCancelled
			}
			if err := l.s.send(hd2Start); err != nil {
				return nil, err
			}
			ok = bytes.Equal(readUpTo(l.s.ctx, l.s.p, len(hd2Reply), 2*time.Second), hd2Reply)
			if l.s.ctx.Err() != nil {
				return nil, errCancelled
			}
		}
		if !ok {
			return nil, rErr("la radio non risponde all'avvio della programmazione: è spenta, è sulla porta sbagliata o non è una HD2")
		}
		l.clean = true
		return nil, nil
	}
	var last error
	for try := 0; try < hd1Tries/3; try++ {
		info, err := l.ask(hd1CmdInfo, 0, 16)
		if err == nil {
			return info, nil
		}
		if err == errCancelled {
			return nil, err
		}
		last = err
	}
	return nil, last
}

// firmware (solo HD2, subito dopo l'avvio): il nome del firmware deve dire «HD2»
func (l *hd1Link) firmware(m *genModel) error {
	if err := l.s.send(hd2Ver); err != nil {
		return err
	}
	fw := readUpTo(l.s.ctx, l.s.p, 35, 2*time.Second)
	if l.s.ctx.Err() != nil {
		return errCancelled
	}
	if len(fw) != 35 {
		return rErr("la radio non ha detto quale firmware ha (%d byte su 35)", len(fw))
	}
	if !bytes.Contains(fw, hd2Name) {
		return rErr("la radio collegata si presenta come «%s»: non è una %s. Niente è stato letto né scritto", hd1Name(fw), m.Name)
	}
	return nil
}

func (l *hd1Link) model(m *genModel) error {
	b, err := l.ask(hd1CmdSmall, hd1ModelAt, len(hd1Model))
	if err != nil {
		return err
	}
	if !bytes.Equal(b, hd1Model) {
		return rErr("la radio collegata si presenta come «%s»: non è una %s. Niente è stato letto né scritto", hd1Name(b), m.Name)
	}
	return nil
}

// put: una trama di scrittura; nessun secondo tentativo
func (l *hd1Link) put(cmd, b4, b5 byte, addr int, data []byte) error {
	head := hd1Head(cmd, 1, b4, b5, len(data), addr)
	want := append([]byte{}, head...)
	if cmd == hd1CmdBulk {
		want[2] = 2
	}
	want = append(want, 0x10)
	if l.s.ctx.Err() != nil {
		return errCancelled
	}
	if err := l.s.send(append(append(head, data...), 0x10)); err != nil {
		return err
	}
	l.frames++
	ack := readUpTo(l.s.ctx, l.s.p, len(want), hd1ToWriteV)
	if l.s.ctx.Err() != nil {
		return errCancelled
	}
	if !bytes.Equal(ack, want) {
		return rErr("la radio non ha confermato la trama %d", l.frames)
	}
	return nil
}

// end chiude la sessione: la radio si riavvia e manda un testo, che si scarta
func (l *hd1Link) end() {
	if l.s.ctx.Err() != nil {
		return
	}
	l.s.send(hd1End)
	defer func() { // 4.104: il tempo si conta da quando la radio ha finito di parlare
		hd1EndMu.Lock()
		hd1LastEnd = time.Now()
		hd1EndMu.Unlock()
	}()
	for k := 0; k < 10 && len(readUpTo(l.s.ctx, l.s.p, 4096, time.Second)) > 0 && l.s.ctx.Err() == nil; k++ {
	}
}

func hd1Open(ctx context.Context, m *genModel, port string) (*hd1Link, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	return &hd1Link{s: s, o: hd1o(m)}, nil
}

func (f hd1Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	o := hd1o(m)
	prog(0, 100, "Collegamento con la radio…")
	l, err := hd1Open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer l.s.p.Close()
	fail := func(step string, err error) ([]byte, string, error) {
		if err == errCancelled {
			return nil, "", err
		}
		return nil, "", genFail(step, err)
	}
	info, err := l.ready()
	if err != nil {
		return fail("Identificazione", err)
	}
	if o.hd2 {
		if err = l.firmware(m); err == nil {
			info, err = l.ask(hd1CmdInfo, 0, 16)
		}
		if err != nil {
			l.end()
			return fail("Identificazione", err)
		}
	}
	if err := l.model(m); err != nil {
		l.end()
		return fail("Identificazione", err)
	}
	img := f.blankImg(m)
	img[7] = 1
	copy(img[hd1Hdr:], info)
	total := 0
	for _, a := range o.small {
		total += a.n
	}
	for _, a := range o.bulk {
		total += a.n * hd1Page
	}
	done := 0
	step := func(n int) {
		done += n
		prog(done*100/total, 100, "Lettura…")
	}
	small := func(a hd1Area) error {
		for at := 0; at < a.n; at += 128 {
			k := a.n - at
			if k > 128 {
				k = 128
			}
			d, err := l.ask(hd1CmdSmall, a.at+at, k)
			if err != nil {
				return err
			}
			copy(img[o.smallAt(a.at+at):], d)
			step(k)
		}
		return nil
	}
	bulk := func(a hd1Area) error {
		for p := 0; p < a.n; p++ {
			d, err := l.ask(hd1CmdBulk, a.at+p, hd1Page)
			if err != nil {
				return err
			}
			copy(img[o.bulkAt(a.at+p):], d)
			step(hd1Page)
		}
		return nil
	}
	// ordine del programma del costruttore: impostazioni (lette e scartate), spazio
	// piccolo, spazio grande, e per ultima l'area E000 (la penultima dell'immagine)
	if _, err = l.ask(hd1CmdSmall, 0x2950, 0x40); err == nil {
		for _, k := range o.rdSmall {
			if err = small(o.small[k]); err != nil {
				break
			}
		}
	}
	if err == nil {
		for _, k := range o.rdBulk {
			if err = bulk(o.bulk[k]); err != nil {
				break
			}
		}
	}
	if err == nil {
		err = small(o.small[len(o.small)-2])
	}
	if err != nil {
		l.end()
		return fail("Lettura", err)
	}
	l.end()
	prog(100, 100, "Lettura completata")
	return img, "", nil
}

// plan: le trame di una scrittura completa, nell'ordine del programma del costruttore
func (o *hd1Opt) plan(img []byte) (cmds []byte, addrs []int, data [][]byte) {
	add := func(cmd byte, addr int, d []byte) {
		cmds, addrs, data = append(cmds, cmd), append(addrs, addr), append(data, d)
	}
	for _, a := range o.wrSmall {
		for at := 0; at < a.n; at += 128 {
			d := bytes.Repeat([]byte{0xFF}, 128) // ciò che sta fuori dalle aree lette va a FF
			for k := range d {
				if p := o.smallAt(a.at + at + k); p >= 0 {
					d[k] = img[p]
				}
			}
			add(hd1CmdSmall, a.at+at, d)
		}
	}
	for _, a := range o.wrBulk {
		for at := 0; at < a.n; at += 4 {
			d := bytes.Repeat([]byte{0xFF}, 4*hd1Page)
			for k := 0; k < 4; k++ {
				if p := o.bulkAt(a.at + at + k); p >= 0 {
					copy(d[k*hd1Page:], img[p:p+hd1Page])
				}
			}
			add(hd1CmdBulk, a.at+at, d)
		}
	}
	return
}

func (f hd1Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	o := hd1o(m)
	if !o.ok(img) {
		return "", fmt.Errorf("immagine della memoria non valida")
	}
	if img[7] != 1 {
		return "", rErr("questa scheda non è stata letta da una radio: niente è stato scritto. Leggi prima la radio, poi modifica o incolla i canali")
	}
	if !bytes.Equal(img[o.smallAt(hd1ModelAt):][:len(hd1Model)], hd1Model) {
		return "", rErr("il file non viene da una %s: niente è stato scritto", m.Name)
	}
	// le due tabelle di bit devono dire ciò che dicono i canali
	out := append([]byte{}, img...)
	for i := 0; i < hd1NCh; i++ {
		o.bits(out, i)
	}
	cmds, addrs, data := o.plan(out)

	prog(0, 100, "Collegamento con la radio…")
	l, err := hd1Open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer l.s.p.Close()
	fail := func(step string, err error) (string, error) {
		if err == errCancelled {
			return "", err
		}
		return "", genFail(step, err)
	}
	// 4.104: la HD1 appena riavviata va lasciata stare (vedi hd1Settle)
	if left := hd1SettleLeft(); !o.hd2 && left > 0 {
		prog(0, 100, "Attesa del riavvio della radio…")
		if !hd1SleepCtx(ctx, left) {
			return "", errCancelled
		}
	}
	if _, err := l.ready(); err != nil {
		return fail("Identificazione", err)
	}
	// trama dell'ora, che la radio ripete (la sigla si controlla subito dopo, prima
	// di qualsiasi scrittura, come fa il programma del costruttore)
	now := time.Now()
	stamp := []byte{0x68, hd1CmdSmall, 0x05}
	for _, v := range []int{now.Year(), int(now.Month()), now.Day(), now.Hour(), now.Minute(), now.Second()} {
		stamp = append(stamp, byte(v), byte(v>>8))
	}
	stamp = append(stamp, 0x10)
	if err := l.s.send(stamp); err != nil {
		return "", err
	}
	if echo := readUpTo(ctx, l.s.p, len(stamp), hd1ToSmall); ctx.Err() != nil {
		return "", errCancelled
	} else if !bytes.Equal(echo, stamp) {
		l.end()
		return fail("Scrittura", rErr("la radio non ha accettato l'avvio della scrittura: niente è stato scritto"))
	}
	// le tre letture che il programma del costruttore fa prima di scrivere
	_, err = l.ask(hd1CmdInfo, 0, 16)
	if err == nil {
		if err = l.model(m); err == nil {
			_, err = l.ask(hd1CmdSmall, 0x2950, 0x40)
		}
	}
	if err != nil {
		l.end()
		return fail("Scrittura", err)
	}
	total := len(cmds)
	if o.hd2 {
		total++
	}
	broken := func(err error) (string, error) {
		if err == errCancelled {
			return "", err
		}
		l.end()
		return fail("Scrittura", rErr("%v su %d: la scrittura è incompleta. Rileggi la radio e controlla i canali; se serve, riscrivi", err, total))
	}
	for k := range cmds {
		prog(k*100/total, 100, "Scrittura…")
		b5 := byte(0)
		if cmds[k] == hd1CmdBulk {
			b5 = 0x31
		}
		if err := l.put(cmds[k], o.progress(k), b5, addrs[k], data[k]); err != nil {
			return broken(err)
		}
	}
	if o.hd2 { // per ultimi i 16 byte dei dati dell'apparato, com'erano
		if err := l.put(hd2CmdBands, 0x64, 0x60, 0, out[hd1Hdr:hd1Hdr+16]); err != nil {
			return broken(err)
		}
	}
	l.end()
	prog(100, 100, "Scrittura completata")
	return "", nil
}
