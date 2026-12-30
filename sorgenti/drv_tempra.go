// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.72: Bajeton BJ-8300 con il firmware non originale TEMPRA (tempraturbo,
// github.com/tempraturbo/BajetonBJ8300). Codice scritto da zero: dell'autore si
// usano solo i fatti pubblicati (documentazione del deposito e descrizione del
// suo modulo per CHIRP), nessuna riga del suo codice.
//
// Canali e impostazioni di base sono quelli della famiglia BJ-7800 / RT-920
// (drv_rt900.go: 960 canali da 32 byte, stesso collegamento «PROGRAMBT11U»).
// TEMPRA aggiunge, nella memoria dati fuori dai 64 KB del collegamento di serie:
//
//	0x0C1000            testata dei banchi: «BNK3», banchi attivi sull'ascolto A
//	                    (2 byte), banco scelto, somma dei primi 8 byte, banchi
//	                    attivi su B e su C, somma dei primi 14
//	0x0C2000 + n×0x1000 banco n (0-15): «BCO1», nome di 12 caratteri, mappa di
//	                    120 byte (un bit per canale), somma dei primi 136
//	0x0D2000            «WTC1»: ascolto singolo / doppio / triplo e canale C
//	0x0D3000            «VFC1»: VFO C (due blocchi; qui si legge e non si cambia)
//	0x0D4000            «MRS1»: Morse
//	0x0D5000            «APR1»: APRS
//	0x0DC000            «XTR1»: squelch e tempi della scansione (dalla V4.6T)
//	0x3F0000            «TEMPRA » e la versione del firmware
//
// Comando esteso, negli stessi 4 byte di quello di serie: lettera, indirizzo
// basso (2 byte, il più alto per primo), 0x80 | terzo byte dell'indirizzo; il
// blocco è sempre di 64 byte e non è cifrato. La radio con TEMPRA risponde alla
// lettura con il quarto byte a 0x40; quella con il firmware di serie ripete il
// byte ricevuto e manda più dati: così si riconosce e non si scrive nulla.
//
// Somma dei record: parte da 0x1234; per ogni byte somma = (somma << 1) + byte,
// su 16 bit; scritta con il byte basso per primo.
//
// Velocità del cavo: 460800, 115200 o 57600 baud secondo la versione e la voce
// SYSTEM > CABLE SPEED della radio: si provano in quest'ordine.
//
// File .img: la parte di serie (0xF250 byte) seguita dai 17 settori dei banchi
// (192 byte l'uno: i tre blocchi che passano sul cavo) e dai blocchi WTC1, VFC1
// (due), MRS1, APR1 e XTR1: la stessa disposizione del modulo dell'autore per
// CHIRP, così i file si scambiano.

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	tempraID = "bj-8300-tempra"

	tpStock    = 0xF250
	tpBanks    = 16
	tpBlock    = 0x40
	tpSector   = 3 * tpBlock
	tpBlobBase = tpStock
	tpBlobSize = (tpBanks + 1) * tpSector
	tpNameLen  = 12
	tpMapLen   = 120
	tpRecLen   = 4 + tpNameLen + tpMapLen + 2
	tpHdrLen   = 16

	tpWatchBase = tpBlobBase + tpBlobSize
	tpWatchLen  = 14
	tpVfcBase   = tpWatchBase + tpBlock
	tpVfcLen    = 4 + 2*32 + 2
	tpMorseBase = tpVfcBase + 2*tpBlock
	tpMorseLen  = 48
	tpAprsBase  = tpMorseBase + tpBlock
	tpAprsLen   = 64
	tpExtraBase = tpAprsBase + tpBlock
	tpExtraLen  = 32
	tpImgSize   = tpExtraBase + tpBlock

	tpHdrAddr   = 0x0C1000
	tpBankAddr  = 0x0C2000
	tpWatchAddr = 0x0D2000
	tpVfcAddr   = 0x0D3000
	tpMorseAddr = 0x0D4000
	tpAprsAddr  = 0x0D5000
	tpExtraAddr = 0x0DC000
	tpVerAddr   = 0x3F0000

	tpVerMin = "V3.8T"
	tpVerMax = "V4.6T"
)

// posizione nella testata dei banchi attivi sui tre ascolti (A, B, C)
var tpWatchMaskAt = [3]int{4, 10, 12}

// tempraFam usa la famiglia della BJ-7800 per i canali, senza incorporarla: così
// non ne eredita il controllo breve di «Identifica» (questa scheda non passa da lì)
type tempraFam struct{ b rt900Fam }

func (f tempraFam) layout(m *genModel) *bwEl                        { return f.b.layout(m) }
func (f tempraFam) Rec(m *genModel, img []byte, i int) []byte       { return f.b.Rec(m, img, i) }
func (f tempraFam) PutRec(m *genModel, img []byte, i int, r []byte) { f.b.PutRec(m, img, i, r) }
func (f tempraFam) Match(m *genModel, img []byte) bool              { return false }

func init() {
	base := genByID["bj-7800"]
	o := *rt900o(base)
	genRegister(&genModel{ID: tempraID, Vendor: "Bajeton", Model: "BJ8300_v4.6TEMPRA", RClass: "BJ8300",
		Name: "Bajeton BJ-8300 (firmware TEMPRA)", Slots: 960, First: 1, NameMax: 12,
		Charset: base.Charset, Powers: base.Powers, Bands: base.Bands, Narrow: true, HasScan: true,
		DCS: base.DCS, Baud: 460800, Fam: tempraFam{}, Opt: &o,
		Notes: "Accendi la radio con il cavo collegato, su un canale libero. " +
			"Questa scheda vale solo per la BJ-8300 con il firmware non originale TEMPRA, dalla V3.8T alla V4.6T. " +
			"Colonna «Banchi»: i banchi (da 1 a 16) di cui fa parte il canale, separati da una virgola; un canale può stare in più banchi. " +
			"I nomi dei banchi e i banchi attivi sono fra le impostazioni. " +
			"Dopo la scrittura spegni e riaccendi la radio: l'elenco dei banchi si forma all'accensione. " +
			"Non provata su una radio vera: prima la sola lettura."})
}

// noIdent: fuori dai gruppi di «Identifica» fatti in base al saluto (che è
// quello della BJ-8300 di serie). Dalla 4.73 «Identifica» la cerca con tentativi
// suoi, uno per velocità, subito dopo la BJ-8300 (identPlan, identify.go)
func (tempraFam) noIdent() {}

// tpSum: somma di controllo dei record di TEMPRA
func tpSum(d []byte) uint16 {
	t := uint16(0x1234)
	for _, b := range d {
		t = t<<1 + uint16(b)
	}
	return t
}

func tpPut16(d []byte, v uint16) { d[0], d[1] = byte(v), byte(v>>8) }
func tpGet16(d []byte) uint16    { return uint16(d[0]) | uint16(d[1])<<8 }

// tpFull: l'immagine ha anche la parte di TEMPRA (banchi e record)
func tpFull(img []byte) bool { return len(img) >= tpImgSize }

// tpRecOK: record a un blocco con la sigla e la somma giuste (somma negli ultimi
// due byte dei primi n)
func tpRecOK(blk []byte, magic string, n int) bool {
	return len(blk) >= n && string(blk[:4]) == magic && tpSum(blk[:n-2]) == tpGet16(blk[n-2:])
}

func tpSeal(blk []byte, n int) { tpPut16(blk[n-2:], tpSum(blk[:n-2])) }

// tpHeader: testata dei banchi così come la intende la radio. Una testata non
// valida vale «nessun banco attivo»; quella vecchia, con la sola prima somma
// giusta, ha su B e su C gli stessi banchi di A
func tpHeader(img []byte) []byte {
	h := append([]byte{}, img[tpBlobBase:tpBlobBase+tpHdrLen]...)
	if string(h[:4]) != "BNK3" || tpSum(h[:8]) != tpGet16(h[8:]) {
		return append([]byte("BNK3"), make([]byte, tpHdrLen-4)...)
	}
	if tpSum(h[:14]) != tpGet16(h[14:]) {
		copy(h[10:], h[4:6])
		copy(h[12:], h[4:6])
	}
	return h
}

func tpPutHeader(img, h []byte) {
	tpPut16(h[8:], tpSum(h[:8]))
	tpPut16(h[14:], tpSum(h[:14]))
	sec := img[tpBlobBase : tpBlobBase+tpSector]
	for i := range sec {
		sec[i] = 0xFF
	}
	copy(sec, h)
}

func tpBankOff(n int) int { return tpBlobBase + (n+1)*tpSector }

// tpBank: record del banco n; uno non valido vale «banco vuoto e senza nome»
func tpBank(img []byte, n int) []byte {
	d := img[tpBankOff(n) : tpBankOff(n)+tpRecLen]
	if tpRecOK(d, "BCO1", tpRecLen) {
		return append([]byte{}, d...)
	}
	return append([]byte("BCO1"), make([]byte, tpRecLen-4)...)
}

func tpPutBank(img []byte, n int, rec []byte) {
	tpSeal(rec, tpRecLen)
	sec := img[tpBankOff(n) : tpBankOff(n)+tpSector]
	for i := range sec {
		sec[i] = 0xFF
	}
	copy(sec, rec)
}

// tpChanBanks: banchi (1-16) di cui fa parte il canale i (da 0), «1,3,16»
func tpChanBanks(img []byte, i int) string {
	if !tpFull(img) {
		return ""
	}
	var l []string
	for n := 0; n < tpBanks; n++ {
		if tpBank(img, n)[16+i>>3]>>(uint(i)&7)&1 == 1 {
			l = append(l, strconv.Itoa(n+1))
		}
	}
	return strings.Join(l, ",")
}

// banksParse: elenco dei banchi scritto dall'utente («1, 3 16», «2;5») → maschera
// di bit e testo in ordine («1,3,16»); max = numero dei banchi della radio
func banksParse(s string, max int) (uint32, string, bool) {
	var mask uint32
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }) {
		n, err := strconv.Atoi(f)
		if err != nil || n < 1 || n > max {
			return 0, "", false
		}
		mask |= 1 << uint(n-1)
	}
	var l []string
	for n := 0; n < max; n++ {
		if mask>>uint(n)&1 == 1 {
			l = append(l, strconv.Itoa(n+1))
		}
	}
	return mask, strings.Join(l, ","), true
}

// chanBanks: la radio ha i banchi (quanti), e un canale può stare in più di uno
func (tempraFam) chanBanks(m *genModel) int { return tpBanks }

// chanBanksFam: radio con i banchi; modelChanBanks: quanti (0 = non ne ha)
type chanBanksFam interface{ chanBanks(m *genModel) int }

func modelChanBanks(m *genModel) int {
	if cb, ok := m.Fam.(chanBanksFam); ok {
		return cb.chanBanks(m)
	}
	return 0
}

// tpSetChanBanks: mette il canale i nei banchi della maschera e lo toglie dagli
// altri; riscrive solo i banchi che cambiano
func tpSetChanBanks(img []byte, i int, mask uint32) {
	if !tpFull(img) {
		return
	}
	for n := 0; n < tpBanks; n++ {
		rec := tpBank(img, n)
		bit := byte(1) << (uint(i) & 7)
		in := rec[16+i>>3]&bit != 0
		want := mask>>uint(n)&1 == 1
		if in == want {
			continue
		}
		if want {
			rec[16+i>>3] |= bit
		} else {
			rec[16+i>>3] &^= bit
		}
		tpPutBank(img, n, rec)
	}
}

func (f tempraFam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.b.Get(m, img, i)
	if c != nil {
		c.Banks = tpChanBanks(img, i)
	}
	return c
}

func (f tempraFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	var mask uint32
	if c != nil && c.Banks != "" {
		var ok bool
		if mask, _, ok = banksParse(c.Banks, tpBanks); !ok {
			return fmt.Errorf("banchi non validi: scrivi i numeri dei banchi da 1 a %d separati da una virgola (es. 1,3)", tpBanks)
		}
		if !tpFull(img) {
			return fmt.Errorf("questo file non ha la parte dei banchi: leggi la radio con questa scheda")
		}
	}
	if err := f.b.Set(m, img, i, c); err != nil {
		return err
	}
	// un canale cancellato esce da tutti i banchi
	tpSetChanBanks(img, i, mask)
	return nil
}

// tpProgrammed: la posizione i ha un canale (stessa regola della lettura)
func tpProgrammed(img []byte, i int) bool {
	r := img[i*32 : i*32+4]
	return r[0] != 0xFF && !bytes.Equal(r, []byte{0, 0, 0, 0})
}

// tpNormalize: le regole che la radio vuole prima della scrittura, applicate
// all'immagine (così ciò che si scrive è ciò che resta nel file e che la
// verifica rilegge): modo «tutti i canali» (i banchi prendono il posto delle
// zone, e TEMPRA non ha più la voce di menu per uscire dal modo a zone), niente
// doppio ascolto con l'ascolto singolo, nessun banco attivo senza canali
func tpNormalize(img []byte) {
	if len(img) < tpStock {
		return
	}
	img[0x9028] = 1
	if !tpFull(img) {
		return
	}
	if w := img[tpWatchBase : tpWatchBase+tpBlock]; tpRecOK(w, "WTC1", tpWatchLen) && w[4] == 1 {
		img[0x9004] &^= 1
	}
	var empty uint16
	for n := 0; n < tpBanks; n++ {
		rec, used := tpBank(img, n), false
		for i := 0; i < 960 && !used; i++ {
			used = rec[16+i>>3]>>(uint(i)&7)&1 == 1 && tpProgrammed(img, i)
		}
		if !used {
			empty |= 1 << uint(n)
		}
	}
	h, changed := tpHeader(img), false
	for _, at := range tpWatchMaskAt {
		if v := tpGet16(h[at:]); v&empty != 0 {
			tpPut16(h[at:], v&^empty)
			changed = true
		}
	}
	if changed {
		tpPutHeader(img, h)
	}
}

func (f tempraFam) Finish(m *genModel, img []byte) { tpNormalize(img) }

// afterSettings: dopo una modifica alle impostazioni si rifanno le somme dei
// record di TEMPRA e si applicano le regole della radio
func (tempraFam) afterSettings(img []byte) {
	if !tpFull(img) {
		return
	}
	tpTextSeal(img)
	tpSealAll(img)
	if v := img[tpVfcBase : tpVfcBase+2*tpBlock]; string(v[:4]) == "VFC1" {
		tpSeal(v, tpVfcLen)
	}
	tpNormalize(img)
}

// tpSealAll: somme dei record che hanno la sigla giusta (testata, banchi, WTC1,
// MRS1, APR1, XTR1)
func tpSealAll(img []byte) {
	if h := img[tpBlobBase : tpBlobBase+tpHdrLen]; string(h[:4]) == "BNK3" {
		tpPut16(h[8:], tpSum(h[:8]))
		tpPut16(h[14:], tpSum(h[:14]))
	}
	for n := 0; n < tpBanks; n++ {
		if r := img[tpBankOff(n) : tpBankOff(n)+tpRecLen]; string(r[:4]) == "BCO1" {
			tpSeal(r, tpRecLen)
		}
	}
	for _, x := range tpRecords {
		if r := img[x.base : x.base+x.n]; string(r[:4]) == x.magic {
			tpSeal(r, x.n)
		}
	}
}

// record a un blocco: posizione nel file, indirizzo nella radio, sigla, lunghezza
var tpRecords = []struct {
	base, addr int
	magic      string
	n          int
}{
	{tpWatchBase, tpWatchAddr, "WTC1", tpWatchLen},
	{tpMorseBase, tpMorseAddr, "MRS1", tpMorseLen},
	{tpAprsBase, tpAprsAddr, "APR1", tpAprsLen},
	{tpExtraBase, tpExtraAddr, "XTR1", tpExtraLen},
}

// tpMaterialize: i record senza sigla o con la somma sbagliata (radio che non li
// ha mai scritti) diventano record validi con i valori predefiniti, cioè quello
// che la radio stessa intende quando non li trova: serve prima di mostrare o
// cambiare le impostazioni che vivono lì dentro
func tpMaterialize(img []byte) {
	if !tpFull(img) {
		return
	}
	if h := img[tpBlobBase : tpBlobBase+tpHdrLen]; string(h[:4]) != "BNK3" || tpSum(h[:8]) != tpGet16(h[8:]) || tpSum(h[:14]) != tpGet16(h[14:]) {
		tpPutHeader(img, tpHeader(img))
	}
	for n := 0; n < tpBanks; n++ {
		if !tpRecOK(img[tpBankOff(n):tpBankOff(n)+tpRecLen], "BCO1", tpRecLen) {
			tpPutBank(img, n, tpBank(img, n))
		}
	}
	for _, x := range tpRecords {
		blk := img[x.base : x.base+tpBlock]
		if tpRecOK(blk, x.magic, x.n) {
			continue
		}
		for i := range blk {
			blk[i] = 0xFF
		}
		copy(blk, x.magic)
		for i := 4; i < x.n; i++ {
			blk[i] = 0
		}
		tpSeal(blk, x.n)
	}
}

// ---------------------------------------------------------------- collegamento

// tpVersion: versione dichiarata dalla radio nel blocco letto a 0x3F0000
func tpVersion(blk []byte) string {
	if !bytes.HasPrefix(blk, []byte("TEMPRA ")) {
		return ""
	}
	e := 7
	for e < len(blk) && blk[e] > 32 && blk[e] < 127 {
		e++
	}
	return string(blk[7:e])
}

// tpVerNum: «V4.6T» → [4 6]
func tpVerNum(v string) []int {
	v = strings.TrimRight(strings.TrimLeft(strings.TrimSpace(v), "vV"), "tT")
	var l []int
	for _, f := range strings.Split(v, ".") {
		n, err := strconv.Atoi(f)
		if err != nil {
			n = 0
		}
		l = append(l, n)
	}
	return l
}

func tpVerCmp(a, b string) int {
	x, y := tpVerNum(a), tpVerNum(b)
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			if p < q {
				return -1
			}
			return 1
		}
	}
	return 0
}

func tpVerOK(v string) bool {
	return v != "" && tpVerCmp(v, tpVerMin) >= 0 && tpVerCmp(v, tpVerMax) <= 0
}

func tpCmd(letter byte, addr int) []byte {
	return []byte{letter, byte(addr >> 8), byte(addr), 0x80 | byte(addr>>16)}
}

// readExt: 64 byte in chiaro da un indirizzo di 24 bit
func (s *rt900Sess) tpRead(addr int) ([]byte, error) {
	cmd := tpCmd('R', addr)
	if err := s.p.Write(cmd); err != nil {
		return nil, err
	}
	h, err := s.recv(4)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(h[:3], cmd[:3]) {
		return nil, rErr("risposta inattesa della radio (% X)", h)
	}
	if h[3] != tpBlock {
		// firmware di serie: manda tanti byte quanti ne dice il quarto; si
		// scartano, così il collegamento resta in passo e si esce puliti
		_, _ = s.recv(int(h[3]))
		return nil, rErr("questa radio non ha il firmware TEMPRA: usa la scheda «Bajeton BJ-8300» del firmware originale")
	}
	return s.recv(tpBlock)
}

func (s *rt900Sess) tpWrite(addr int, d []byte) error {
	if err := s.p.Write(append(tpCmd('W', addr), d...)); err != nil {
		return err
	}
	ack, err := s.recv(1)
	if err != nil {
		return err
	}
	if ack[0] != 0x06 {
		return rErr("la radio ha rifiutato il blocco")
	}
	return nil
}

// tpCheck: la radio ha TEMPRA, in una versione che questa scheda conosce. Va
// fatto prima di ogni scrittura: sul firmware di serie una scrittura estesa
// finirebbe sopra i canali
func (s *rt900Sess) tpCheck() error {
	if _, err := s.tpRead(tpHdrAddr); err != nil {
		return err
	}
	blk, err := s.tpRead(tpVerAddr)
	if err != nil {
		return err
	}
	if v := tpVersion(blk); !tpVerOK(v) {
		if v == "" {
			v = "?"
		}
		return rErr("versione di TEMPRA non gestita (%s): questa scheda lavora con le versioni da %s a %s", v, tpVerMin, tpVerMax)
	}
	return nil
}

// tpOpen: apre la porta e entra in programmazione, provando le tre velocità
// (la più alta per prima, come fa il programma dell'autore: i tentativi alla
// velocità sbagliata arrivano alla radio come rumore e non la disturbano)
func tpOpen(ctx context.Context, m *genModel, port string) (*rt900Sess, error) {
	bauds := []int{460800, 115200, 57600}
	// 4.73: «Identifica» prova una velocità per tentativo (vedi tpBaudKey)
	if b, ok := ctx.Value(tpBaudKey{}).(int); ok && b != 0 {
		p, err := openPort(port, b)
		if err != nil {
			return nil, err
		}
		s := &rt900Sess{ctx: ctx, p: p, m: m}
		if err := s.enter(); err != nil {
			if !s.silent {
				s.exit()
			}
			p.Close()
			return nil, genFail("Identificazione", err)
		}
		tpBaudSeen.Store(port, b)
		return s, nil
	}
	// la velocità che ha funzionato l'ultima volta su questa porta si prova per
	// prima: lettura, copia di sicurezza, scrittura e verifica aprono ognuna la
	// sua sessione, e ogni velocità sbagliata costa alcuni secondi
	if v, ok := tpBaudSeen.Load(port); ok {
		last := v.(int)
		rest := []int{last}
		for _, b := range bauds {
			if b != last {
				rest = append(rest, b)
			}
		}
		bauds = rest
	}
	for k, b := range bauds {
		p, err := openPort(port, b)
		if err != nil {
			return nil, err
		}
		s := &rt900Sess{ctx: ctx, p: p, m: m}
		err = s.enter()
		if err == nil {
			tpBaudSeen.Store(port, b)
			return s, nil
		}
		if err == errCancelled || !s.silent || k == len(bauds)-1 {
			s.exit()
			p.Close()
			return nil, genFail("Identificazione", err)
		}
		p.Close()
	}
	return nil, genFail("Identificazione", rErr("la radio non risponde"))
}

// tpBaudSeen: porta → velocità dell'ultima sessione riuscita (solo in memoria)
var tpBaudSeen sync.Map

// tpBaudKey (4.73): velocità imposta dal contesto. «Identifica» abbandona un
// tentativo dopo meno di un secondo di silenzio: le tre velocità di TEMPRA sono
// quindi tre tentativi distinti, ognuno con la sua
type tpBaudKey struct{}

// tpGuard (4.73): durante «Identifica», prima di chiudere una sessione riuscita
// con una scheda del firmware originale che usa il saluto della BJ-8300
// («PROGRAMBT11U»: BJ-8300 a 990 canali, BJ-7800, RT-920), una lettura estesa
// dice se la radio ha TEMPRA: in quel caso risponderebbe anche a quella scheda,
// e si aprirebbe la scheda sbagliata. Solo in «Identifica»: lettura e scrittura
// normali restano byte per byte quelle di sempre. Una radio che non risponde
// come TEMPRA vale «firmware originale»
func (s *rt900Sess) tpGuard(ctx context.Context) error {
	if ctx.Value(identRunKey{}) == nil || s.m.ID == tempraID || string(rt900o(s.m).magic) != "PROGRAMBT11U" {
		return nil
	}
	blk, err := s.tpRead(tpVerAddr)
	if err != nil {
		return nil
	}
	v := tpVersion(blk)
	if v == "" {
		v = "?"
	}
	return &btTempraErr{ver: v}
}

// tpBauds: le velocità nell'ordine in cui «Identifica» le prova
var tpBauds = []int{460800, 115200, 57600}

// quick (4.73): controllo breve con la scheda già aperta (identquick.go, caso
// 2): ingresso in programmazione, controllo del firmware (due letture) e uscita
func (f tempraFam) quick(ctx context.Context, m *genModel, port string) error {
	s, err := tpOpen(ctx, m, port)
	if err != nil {
		return err
	}
	defer s.p.Close()
	err = s.tpCheck()
	s.exit()
	if err != nil {
		return genFail("Lettura", err)
	}
	return nil
}

func tpSectorAddrs() []int {
	l := []int{tpHdrAddr}
	for n := 0; n < tpBanks; n++ {
		l = append(l, tpBankAddr+n*0x1000)
	}
	return l
}

func (f tempraFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, tpImgSize, "Collegamento con la radio…")
	s, err := tpOpen(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	fail := func(step string, err error) ([]byte, string, error) {
		s.exit()
		return nil, "", genFail(step, err)
	}
	// 4.73: in «Identifica» prima il controllo del firmware (due letture): una
	// radio con il firmware originale si scopre subito e non dopo averla letta
	// tutta. La lettura normale resta nell'ordine del modulo dell'autore (prima
	// la memoria, poi il controllo), byte per byte
	if _, ident := ctx.Value(tpBaudKey{}).(int); ident {
		if err := s.tpCheck(); err != nil {
			return fail("Lettura", err)
		}
	}
	key := []byte(btSymbols[1])
	data := make([]byte, 0, tpImgSize)
	for a := 0; a < tpStock; a += tpBlock {
		if ctx.Err() != nil {
			s.exit()
			return nil, "", errCancelled
		}
		prog(a, tpImgSize, "Lettura…")
		blk, err := s.readArea(a, a+tpBlock, key, tpBlock)
		if err != nil {
			s.exit()
			return nil, "", err
		}
		data = append(data, blk...)
	}
	data = data[:tpStock]
	if err := s.tpCheck(); err != nil {
		return fail("Lettura", err)
	}
	var addrs []int
	for _, a := range tpSectorAddrs() {
		addrs = append(addrs, a, a+tpBlock, a+2*tpBlock)
	}
	addrs = append(addrs, tpWatchAddr, tpVfcAddr, tpVfcAddr+tpBlock, tpMorseAddr, tpAprsAddr, tpExtraAddr)
	for _, a := range addrs {
		if ctx.Err() != nil {
			s.exit()
			return nil, "", errCancelled
		}
		prog(len(data), tpImgSize, "Lettura…")
		blk, err := s.tpRead(a)
		if err != nil {
			return fail(fmt.Sprintf("Lettura (0x%06X)", a), err)
		}
		data = append(data, blk...)
	}
	s.exit()
	prog(tpImgSize, tpImgSize, "Lettura completata")
	return data, "", nil
}

func (f tempraFam) Upload(ctx context.Context, m *genModel, port string, src []byte, prog Progress) (string, error) {
	o := rt900o(m)
	if len(src) < tpStock {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(src), tpStock)
	}
	img := append([]byte{}, src...)
	tpNormalize(img)
	total := 0
	for _, r := range o.ranges {
		total += r[1] - r[0]
	}
	if tpFull(img) {
		total += tpBlobSize + 6*tpBlock
	}
	prog(0, total, "Collegamento con la radio…")
	s, err := tpOpen(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	fail := func(step string, err error) (string, error) {
		s.exit()
		return "", genFail(step, err)
	}
	if err := s.tpCheck(); err != nil {
		return fail("Scrittura", err)
	}
	key := []byte(btSymbols[1])
	done := 0
	for _, r := range o.ranges {
		for a := r[0]; a < r[1]; a += tpBlock {
			prog(done, total, "Scrittura…")
			blk := append([]byte{}, img[a:a+tpBlock]...)
			if a < 0xF000 {
				btCrypt(blk, key)
			}
			if err := s.p.Write(append([]byte{'W', byte(a >> 8), byte(a), tpBlock}, blk...)); err != nil {
				return "", err
			}
			ack, err := s.recv(1)
			if err == nil && ack[0] != 0x06 {
				err = rErr("la radio ha rifiutato il blocco")
			}
			if err != nil {
				return fail(fmt.Sprintf("Scrittura (0x%04X)", a), err)
			}
			done += tpBlock
		}
	}
	if !tpFull(img) {
		// file senza la parte di TEMPRA (letto con la scheda del firmware di
		// serie): banchi e record della radio restano come sono
		s.exit()
		prog(total, total, "Scrittura completata")
		return "", nil
	}
	// banchi: si scrivono solo i settori diversi da quelli della radio (il primo
	// blocco cancella il settore)
	for k, a := range tpSectorAddrs() {
		prog(done, total, "Scrittura…")
		want := img[tpBlobBase+k*tpSector : tpBlobBase+(k+1)*tpSector]
		var cur []byte
		for b := 0; b < 3; b++ {
			blk, err := s.tpRead(a + b*tpBlock)
			if err != nil {
				return fail(fmt.Sprintf("Lettura (0x%06X)", a), err)
			}
			cur = append(cur, blk...)
		}
		if !bytes.Equal(cur, want) {
			for b := 0; b < 3; b++ {
				if err := s.tpWrite(a+b*tpBlock, want[b*tpBlock:(b+1)*tpBlock]); err != nil {
					return fail(fmt.Sprintf("Scrittura (0x%06X)", a), err)
				}
			}
		}
		done += tpSector
	}
	// record a un blocco: solo se il file ne ha uno valido e diverso da quello
	// della radio; riletto, perché una versione che non lo conosce conferma la
	// scrittura senza eseguirla
	for _, x := range tpRecords {
		prog(done, total, "Scrittura…")
		done += tpBlock
		if err := s.tpUploadRec(img, x.base, x.addr, x.magic, x.n); err != nil {
			return fail("Scrittura", err)
		}
		if x.magic == "WTC1" {
			// subito dopo l'ascolto, il VFO di C
			if err := s.tpUploadVfc(img); err != nil {
				return fail("Scrittura", err)
			}
		}
	}
	s.exit()
	prog(total, total, "Scrittura completata")
	return "", nil
}

// tpUploadRec: un record a un blocco
func (s *rt900Sess) tpUploadRec(img []byte, base, addr int, magic string, n int) error {
	want := img[base : base+tpBlock]
	// l'ascolto si legge comunque; gli altri record solo se il file ne ha uno
	if magic != "WTC1" && !tpRecOK(want, magic, n) {
		return nil
	}
	cur, err := s.tpRead(addr)
	if err != nil {
		return err
	}
	if !tpRecOK(want, magic, n) {
		return nil
	}
	if magic == "WTC1" {
		want = tpWatchMerge(want, cur)
	}
	if bytes.Equal(cur[:n], want[:n]) {
		return nil
	}
	if err := s.tpWrite(addr, want); err != nil {
		return err
	}
	back, err := s.tpRead(addr)
	if err != nil {
		return err
	}
	if !bytes.Equal(back[:n], want[:n]) {
		return rErr("la radio non ha conservato una parte delle impostazioni di TEMPRA (%s): serve la versione %s. Canali e banchi sono stati scritti", magic, tpVerMax)
	}
	return nil
}

// tpUploadVfc: VFO C (due blocchi). Del file vale solo il VFO di C; quello di B
// messo da parte è della radio, e finché C è sul lato B tutto il blocco è suo e
// non si tocca. Un file senza un blocco valido lascia quello della radio
func (s *rt900Sess) tpUploadVfc(img []byte) error {
	w, err := s.tpRead(tpWatchAddr)
	if err != nil {
		return err
	}
	onB := tpRecOK(w, "WTC1", tpWatchLen) && w[8] != 0
	var cur []byte
	for b := 0; b < 2; b++ {
		blk, err := s.tpRead(tpVfcAddr + b*tpBlock)
		if err != nil {
			return err
		}
		cur = append(cur, blk...)
	}
	mine := img[tpVfcBase : tpVfcBase+2*tpBlock]
	if onB || !tpRecOK(mine, "VFC1", tpVfcLen) {
		return nil
	}
	rec := append([]byte{}, mine[:tpVfcLen]...)
	if tpRecOK(cur, "VFC1", tpVfcLen) {
		copy(rec, cur[:tpVfcLen])
	}
	copy(rec[4:36], mine[4:36])
	tpSeal(rec, tpVfcLen)
	if bytes.Equal(rec, cur[:tpVfcLen]) {
		return nil
	}
	want := append(rec, bytes.Repeat([]byte{0xFF}, 2*tpBlock-tpVfcLen)...)
	for b := 0; b < 2; b++ {
		if err := s.tpWrite(tpVfcAddr+b*tpBlock, want[b*tpBlock:(b+1)*tpBlock]); err != nil {
			return err
		}
	}
	var back []byte
	for b := 0; b < 2; b++ {
		blk, err := s.tpRead(tpVfcAddr + b*tpBlock)
		if err != nil {
			return err
		}
		back = append(back, blk...)
	}
	if !bytes.Equal(back[:tpVfcLen], rec) {
		return rErr("la radio non ha conservato una parte delle impostazioni di TEMPRA (%s): serve la versione %s. Canali e banchi sono stati scritti", "VFC1", tpVerMax)
	}
	return nil
}

// tpWatchMerge: record WTC1 da scrivere. Del file valgono il modo, la forma del
// nome su C e il canale di C (byte 4-7); «C sul lato B», il canale e il modo di
// B messi da parte sono lo stato della radio in quel momento e restano i suoi.
// Il modo di lavoro di C (bit 0 del byte 9) è del file solo se C non è sul lato B
func tpWatchMerge(want, cur []byte) []byte {
	rec := append([]byte("WTC1"), make([]byte, tpWatchLen-4)...)
	if tpRecOK(cur, "WTC1", tpWatchLen) {
		copy(rec, cur[:tpWatchLen])
	}
	copy(rec[4:8], want[4:8])
	if rec[8] == 0 {
		rec[9] = rec[9]&^1 | want[9]&1
	}
	tpSeal(rec, tpWatchLen)
	return append(rec, bytes.Repeat([]byte{0xFF}, tpBlock-tpWatchLen)...)
}

// tpBankNames: nomi dei 16 banchi (per l'elenco mostrato accanto alla colonna)
func tpBankNames(img []byte) []string {
	l := make([]string, tpBanks)
	if !tpFull(img) {
		return l
	}
	for n := range l {
		nm := tpBank(img, n)[4 : 4+tpNameLen]
		if i := bytes.IndexByte(nm, 0); i >= 0 {
			nm = nm[:i]
		}
		l[n] = strings.TrimRight(string(nm), " ")
	}
	return l
}

// banksSorted: testo dei banchi in forma canonica («3, 1» → «1,3»); "" se non valido
func banksSorted(s string, max int) string {
	l, ok := banksList(s, max)
	if !ok {
		return ""
	}
	t := make([]string, len(l))
	for k, n := range l {
		t[k] = strconv.Itoa(n)
	}
	return strings.Join(t, ",")
}

// banksList (4.103): come banksParse, ma senza il limite dei 32 banchi (le zone
// delle Ailunce HD1 e HD2 sono 250 e 256): numeri in ordine, ognuno una volta
func banksList(s string, max int) ([]int, bool) {
	seen := map[int]bool{}
	var l []int
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }) {
		n, err := strconv.Atoi(f)
		if err != nil || n < 1 || n > max {
			return nil, false
		}
		if !seen[n] {
			seen[n] = true
			l = append(l, n)
		}
	}
	sort.Ints(l)
	return l, true
}
