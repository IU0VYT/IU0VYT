// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
//
// Derivato dal driver di CHIRP (https://chirpmyradio.com), GPL-3.0-or-later:
//   chirp/drivers/nx800.py   Copyright 2026 Dan Smith
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.83: Kenwood NX-700 (VHF) e NX-800 (UHF), veicolari analogici e NXDN,
// nx800.py di CHIRP.
//
// Come nei TK-x180 la memoria non ha posizioni fisse: le zone stanno una dopo
// l'altra da 0x5E00 (tabella degli indirizzi a 0x5D00), ognuna con
// un'intestazione di 64 byte e tanti canali di 64 byte quanti ne contiene; ogni
// canale porta il suo numero (1-250) dentro la zona. Aggiungere o togliere un
// canale sposta tutte le zone che seguono. I bit di esclusione dalla scansione
// stanno a 0x27B00, uno per canale nell'ordine della memoria; ogni zona ricorda
// da quale bit parte (da 1). La lista ha 250 posizioni per ognuna delle prime
// 32 zone: la posizione è il numero del canale nella zona.
//
// Canale: numero, ricezione e trasmissione in Hz (4 byte, FF FF FF FF = sola
// ricezione), toni come nei TK-x180, RAN di ricezione e di trasmissione (byte
// 16 e 18), nome di 14 caratteri; byte 60: bit 0 «solo analogico», bit 1
// «misto», bit 2 «trasmette in analogico»; byte 61 bit 2 potenza alta; byte 63:
// bit 1 analogico largo, bit 4 NXDN a 12,5 kHz (0 = 6,25 kHz).
//
// 9600 baud 8N2: «PROGRAM» → 16; si passa a 19200 baud → 06; 02 → 48 byte, i
// primi 8 sono la sigla; chiave del collegamento (qui 00, cioè in chiaro, come
// CHIRP) inviata come chiave XOR B2 seguita da 06 → 06; «P» → 12 byte, 06 → 06;
// «URK» → 34 byte, 06 → 06. Blocchi di 256 byte da 0x000 a 0x275: 'R' n(2) →
// 'W' dati somma (oppure 'Z' e un byte), 06 → 06; in scrittura 'W' n(2) dati
// somma → 06 ('Z' n(2) FF per un blocco tutto a FF). Poi 27 blocchi di 256 byte
// per indirizzo, tenuti in coda all'immagine da 0x27600: 'S' indirizzo(2) 00 →
// 'X' e 256 byte, 06 → 06; 'X' indirizzo(2) 00 dati → 06. 'E' → 06 per uscire;
// poi, come CHIRP, 'E' a 9600 e a 19200 baud alla fine di ogni collegamento.
//
// Differenza voluta da CHIRP: CHIRP legge 27 blocchi per indirizzo e ne riscrive
// 20, ma prende i tre ultimi (0x2D00, 0x2E00, 0x2F00) dalla posizione
// dell'immagine dove in lettura ha messo 0x8300, 0x8600 e 0x8700. Qui ogni
// blocco torna all'indirizzo da cui è stato letto: una lettura seguita da una
// scrittura lascia la radio com'era.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	kwnxSize    = 0x29100
	kwnxStarts  = 0x5D00
	kwnxSys     = 0x5E00
	kwnxHdr     = 0x40
	kwnxMem     = 0x40
	kwnxEnd     = 0x10000 // gli indirizzi delle zone sono di 16 bit
	kwnxSkip    = 0x27B00
	kwnxMax     = 512 // canali in tutta la radio (bit di scansione)
	kwnxPerZone = 250
	kwnxZones   = 32 // zone mostrate
	kwnxBlocks  = 0x276
	kwnxSBase   = 0x27600
)

// blocchi letti per indirizzo, nell'ordine in cui stanno in coda all'immagine
var kwnxSAddr = []int{
	0x0000, 0x0100, 0x0200, 0x0300, 0x0400, 0x0500, 0x0600, 0x0700, 0x0800,
	0x0900, 0x0A00, 0x0B00, 0x0C00, 0x0D00, 0x0E00, 0x0F00, 0x1000, 0x1100,
	0x8300, 0x8600, 0x8700, 0x8800, 0x8900, 0x8A00,
	0x2D00, 0x2E00, 0x2F00,
}

// i blocchi da 0x8300 a 0x8A00 si leggono soltanto
func kwnxWritable(addr int) bool { return addr < 0x8000 }

const kwnxNote = "Radio professionale veicolare, analogica e NXDN: si programma col cavo di programmazione Kenwood. La lista ha 250 " +
	"posizioni per ognuna delle prime 32 zone della radio: la posizione è il numero del canale nella zona. Le zone non si creano e " +
	"non si cancellano da qui; in tutto la radio tiene 512 canali. Di un canale NXDN si cambiano frequenze, nome e potenza: RAN e " +
	"larghezza restano quelli che ha. Le zone trunking non sono gestite: in quel caso la lettura viene rifiutata. Driver di CHIRP, " +
	"ancora poco provato; solo canali. Non provata su una radio vera: prima la sola lettura."

type kwnxFam struct{}

type kwnxOpt struct{ id string }

type kwnxZone struct{ addr, count int }

func init() {
	mk := func(id, model, class, ident string, lo, hi int64) *genModel {
		return &genModel{ID: id, Vendor: "Kenwood", Model: model, RClass: class, Name: "Kenwood " + model,
			Slots: kwnxZones * kwnxPerZone, First: 1, NameMax: 14, Charset: charsetASCII, Zones: kwnxZones,
			Powers: []genPower{{"Bassa", 5, 2}, {"Alta", 50, 0}},
			Bands:  []band{{lo, hi}}, Narrow: true, HasScan: true, DCS: dtcsCodes, Baud: 9600, Digital: "NXDN",
			Fam: kwnxFam{}, Opt: &kwnxOpt{id: ident}, Notes: kwnxNote}
	}
	// CHIRP non registra la NX-700 («serve una prova»): stessa classe, altra sigla
	nx700 := mk("kw-nx700", "NX-700", "KenwoodNX700Radio", kwnxID('7'), 136000000, 174000000)
	nx700.NoChirp = true
	genRegister(
		nx700,
		mk("kw-nx800", "NX-800", "KenwoodNX800Radio", kwnxID('8'), 400000000, 520000000),
	)
}

// sigla di 8 byte con cui la radio si presenta: «MNX 0» e il numero del modello
func kwnxID(n byte) string { return string([]byte{'M', 'N', 'X', ' ', '0', n, '0', '0'}) }

// blankImg: memoria senza canali con una zona convenzionale vuota (per la radio
// simulata e le prove: il programma parte sempre da una memoria letta)
func (kwnxFam) blankImg(m *genModel) []byte {
	mem := bytes.Repeat([]byte{0xFF}, kwnxSize)
	binary.LittleEndian.PutUint16(mem[kwnxStarts:], kwnxSys)
	h := mem[kwnxSys : kwnxSys+kwnxHdr]
	h[0], h[1], h[4] = 1, 0x31, 0
	binary.LittleEndian.PutUint16(h[2:], 1)
	copy(h[6:20], "  1\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")
	copy(mem[kwnxSkip:kwnxSkip+kwnxMax/8], make([]byte, kwnxMax/8))
	return mem
}

func kwnxo(m *genModel) *kwnxOpt { return m.Opt.(*kwnxOpt) }

func (kwnxFam) noIdent()  {}
func (kwnxFam) fitBySet() {}

func (kwnxFam) toneOK(t, r genTone) bool { return true }

// zone presenti (probe_layout di CHIRP); ok è falso se la memoria non è
// leggibile o ha una zona non convenzionale
func (kwnxFam) zones(img []byte) (zs []kwnxZone, ok bool) {
	if len(img) < kwnxSize {
		return nil, false
	}
	for i := 0; i < 128; i++ {
		a := int(binary.LittleEndian.Uint16(img[kwnxStarts+2*i:]))
		if a == 0xFFFF {
			break
		}
		if a < kwnxSys || a+kwnxHdr > kwnxEnd || img[a+1] != 0x31 {
			return nil, false
		}
		n := int(img[a+4])
		if a+kwnxHdr+n*kwnxMem > kwnxEnd {
			return nil, false
		}
		zs = append(zs, kwnxZone{a, n})
	}
	return zs, true
}

func (z kwnxZone) rec(img []byte, k int) []byte {
	o := z.addr + kwnxHdr + k*kwnxMem
	return img[o : o+kwnxMem]
}

// posizione nella zona del canale numero n, -1 se non c'è
func (z kwnxZone) find(img []byte, n int) int {
	for k := 0; k < z.count; k++ {
		if int(z.rec(img, k)[0]) == n {
			return k
		}
	}
	return -1
}

func (z kwnxZone) flagOff(img []byte) int { return int(binary.LittleEndian.Uint16(img[z.addr+2:])) }

func kwnxSkipGet(img []byte, off, k int) (skip, ok bool) {
	bit := off + k - 1
	if bit < 0 || bit >= kwnxMax {
		return false, false
	}
	return kwtkBit(img, kwnxSkip, bit), true
}

func kwnxSkipSet(img []byte, off, k int, skip bool) {
	if bit := off + k - 1; bit >= 0 && bit < kwnxMax {
		kwtkSetBit(img, kwnxSkip, bit, skip)
	}
}

// tipo del canale: 0 solo analogico, 1 solo NXDN, 2 misto
func kwnxType(r []byte) int {
	switch {
	case r[60]&0x02 != 0:
		return 2
	case r[60]&0x01 != 0:
		return 0
	}
	return 1
}

// il canale trasmette in NXDN (modo «NXDN» di CHIRP)
func kwnxDig(r []byte) bool {
	if kwnxType(r) == 2 {
		return r[60]&0x04 == 0
	}
	return kwnxType(r) == 1
}

func (f kwnxFam) Get(m *genModel, img []byte, i int) *Chan {
	zs, ok := f.zones(img)
	z, n := i/kwnxPerZone, i%kwnxPerZone+1
	if !ok || z >= len(zs) {
		return nil
	}
	k := zs[z].find(img, n)
	if k < 0 {
		return nil
	}
	r := zs[z].rec(img, k)
	rx, tx := binary.LittleEndian.Uint32(r[4:]), binary.LittleEndian.Uint32(r[8:])
	if rx == 0 || rx == 0xFFFFFFFF {
		return nil
	}
	c := &Chan{Rx: int64(rx), Tx: int64(rx)}
	if tx == 0xFFFFFFFF {
		c.TxOff = true
	} else {
		c.Tx = int64(tx)
	}
	c.Dig = kwnxDig(r)
	if c.Dig {
		c.Narrow = true
	} else {
		c.Narrow = r[63]&0x02 == 0
		c.RxTone = kwx140ToneDec(int64(binary.LittleEndian.Uint16(r[12:])))
		c.TxTone = kwx140ToneDec(int64(binary.LittleEndian.Uint16(r[14:])))
	}
	c.Name = strings.TrimRight(string(r[20:34]), "\x00 ")
	c.Power = m.powerSem(int(r[61] >> 2 & 1))
	skip, _ := kwnxSkipGet(img, zs[z].flagOff(img), k)
	c.Scan = !skip
	return c
}

// Rec / PutRec: il record del canale presente in quella posizione (vuoto se non c'è)
func (f kwnxFam) Rec(m *genModel, img []byte, i int) []byte {
	if zs, ok := f.zones(img); ok && i/kwnxPerZone < len(zs) {
		if k := zs[i/kwnxPerZone].find(img, i%kwnxPerZone+1); k >= 0 {
			return append([]byte{}, zs[i/kwnxPerZone].rec(img, k)...)
		}
	}
	return bytes.Repeat([]byte{0xFF}, kwnxMem)
}

func (f kwnxFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if zs, ok := f.zones(img); ok && i/kwnxPerZone < len(zs) && len(raw) == kwnxMem {
		if k := zs[i/kwnxPerZone].find(img, i%kwnxPerZone+1); k >= 0 {
			n := zs[i/kwnxPerZone].rec(img, k)[0]
			copy(zs[i/kwnxPerZone].rec(img, k), raw)
			zs[i/kwnxPerZone].rec(img, k)[0] = n
		}
	}
}

// la memoria non porta la sigla del modello: fra NX-700 e NX-800 decide la
// banda del primo canale presente (senza canali vanno bene tutte e due)
func (f kwnxFam) Match(m *genModel, img []byte) bool {
	if len(img) != kwnxSize {
		return false
	}
	zs, ok := f.zones(img)
	if !ok {
		return true
	}
	for _, z := range zs {
		for k := 0; k < z.count; k++ {
			rx := int64(binary.LittleEndian.Uint32(z.rec(img, k)[4:]))
			if rx != 0 && rx != 0xFFFFFFFF {
				return rx >= m.Bands[0].Lo && rx <= m.Bands[0].Hi
			}
		}
	}
	return true
}

// posizioni delle zone che la radio non ha: non si possono usare
func (f kwnxFam) lockedSlotImg(m *genModel, img []byte, i int) bool {
	zs, ok := f.zones(img)
	return !ok || i/kwnxPerZone >= len(zs)
}

func (f kwnxFam) LockedImg(m *genModel, img []byte, i int, old, want *Chan) error {
	if want == nil {
		return nil
	}
	zs, ok := f.zones(img)
	if !ok {
		return fmt.Errorf("la memoria ha zone non convenzionali: non si può modificare")
	}
	if i/kwnxPerZone >= len(zs) {
		return fmt.Errorf("la radio ha %d zone: la zona %d va creata con il programma del costruttore", len(zs), i/kwnxPerZone+1)
	}
	return nil
}

// shuffle_zone di CHIRP: i canali della zona in ordine di numero, con i loro
// bit di scansione
func (f kwnxFam) shuffle(img []byte, z kwnxZone) {
	n := z.count
	idx := make([]int, n)
	for k := range idx {
		idx[k] = k
	}
	sort.SliceStable(idx, func(a, b int) bool { return z.rec(img, idx[a])[0] < z.rec(img, idx[b])[0] })
	same := true
	for k, v := range idx {
		same = same && k == v
	}
	if same {
		return
	}
	off := z.flagOff(img)
	raw := make([][]byte, n)
	type flag struct{ v, ok bool }
	skip := make([]flag, n)
	for k, src := range idx {
		raw[k] = append([]byte{}, z.rec(img, src)...)
		skip[k].v, skip[k].ok = kwnxSkipGet(img, off, src)
	}
	for k := range idx {
		copy(z.rec(img, k), raw[k])
		if skip[k].ok {
			kwnxSkipSet(img, off, k, skip[k].v)
		}
	}
}

// expand_mmap di CHIRP: le zone con il nuovo numero di canali, a partire dalla
// memoria attuale (quello che resta oltre la fine non viene toccato)
func (f kwnxFam) relayout(img []byte, old []kwnxZone, counts []int) []kwnxZone {
	src := append([]byte{}, img...)
	zs := make([]kwnxZone, len(counts))
	addr := kwnxSys
	for k, n := range counts {
		zs[k] = kwnxZone{addr, n}
		addr += kwnxHdr + n*kwnxMem
	}
	for k := 0; k < 128; k++ {
		v := uint16(0xFFFF)
		if k < len(zs) {
			v = uint16(zs[k].addr)
		}
		binary.LittleEndian.PutUint16(img[kwnxStarts+2*k:], v)
	}
	scan := 1
	for k, z := range zs {
		o := old[k]
		copy(img[z.addr:z.addr+kwnxHdr], src[o.addr:o.addr+kwnxHdr])
		img[z.addr+4] = byte(z.count)
		oldOff := o.flagOff(src)
		for j := 0; j < z.count && j < o.count; j++ {
			copy(z.rec(img, j), o.rec(src, j))
			if v, ok := kwnxSkipGet(src, oldOff, j); ok {
				kwnxSkipSet(img, scan, j, v)
			}
		}
		binary.LittleEndian.PutUint16(img[z.addr+2:], uint16(scan))
		scan += z.count
	}
	return zs
}

// RAN come lo legge CHIRP: da 1 a 63
func kwnxRan(v byte) byte {
	switch {
	case v < 1:
		return 1
	case v > 63:
		return 63
	}
	return v
}

func (f kwnxFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	zs, ok := f.zones(img)
	z, n := i/kwnxPerZone, i%kwnxPerZone+1
	if !ok {
		return fmt.Errorf("la memoria ha zone non convenzionali: non si può modificare")
	}
	if z >= len(zs) {
		if c == nil {
			return nil
		}
		return fmt.Errorf("la radio ha %d zone: la zona %d va creata con il programma del costruttore", len(zs), z+1)
	}
	counts := make([]int, len(zs))
	total, bytesUsed := 0, 0
	for k, x := range zs {
		counts[k] = x.count
		total += x.count
		bytesUsed += kwnxHdr + x.count*kwnxMem
	}
	k := zs[z].find(img, n)
	if c == nil {
		if k < 0 {
			return nil
		}
		// come CHIRP: il canale in fondo alla zona, poi la zona più corta di uno
		zs[z].rec(img, k)[0] = 0xFF
		f.shuffle(img, zs[z])
		counts[z]--
		f.relayout(img, zs, counts)
		return nil
	}
	if c.Rx <= 0 || c.Rx >= 0xFFFFFFFF || c.Tx <= 0 || c.Tx >= 0xFFFFFFFF {
		return fmt.Errorf("frequenza non valida")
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
	}
	isNew := k < 0
	if isNew {
		if total >= kwnxMax || kwnxSys+bytesUsed+kwnxMem > kwnxEnd {
			return fmt.Errorf("la radio tiene al massimo %d canali in tutto", kwnxMax)
		}
		// come CHIRP: la zona più lunga di uno, il canale nuovo in fondo e poi al
		// suo posto in ordine di numero
		counts[z]++
		zs = f.relayout(img, zs, counts)
		r := zs[z].rec(img, zs[z].count-1)
		// CHIRP lascia nelle voci non note i byte che trova in quel punto della
		// memoria; qui il canale nuovo parte pulito, con i valori di un canale
		// di fabbrica
		copy(r, bytes.Repeat([]byte{0xFF}, kwnxMem))
		r[0] = byte(n)
		r[61] = 0xF9
		r[63] = 0x01
		kwnxSkipSet(img, zs[z].flagOff(img), zs[z].count-1, false)
		f.shuffle(img, zs[z])
		k = zs[z].find(img, n)
	}
	r := zs[z].rec(img, k)
	wasType, wasDig := kwnxType(r), !isNew && kwnxType(r) != 0
	typ := 0
	switch {
	case !isNew && wasType == 2:
		typ = 2
	case c.Dig:
		typ = 1
	}
	binary.LittleEndian.PutUint32(r[4:], uint32(c.Rx))
	if c.TxOff {
		copy(r[8:12], []byte{0xFF, 0xFF, 0xFF, 0xFF})
	} else {
		binary.LittleEndian.PutUint32(r[8:], uint32(c.Tx))
	}
	if !c.Dig {
		binary.LittleEndian.PutUint16(r[12:], kwx180ToneEnc(rt))
		binary.LittleEndian.PutUint16(r[14:], kwx180ToneEnc(tt))
	} else if !wasDig {
		copy(r[12:16], []byte{0xFF, 0xFF, 0xFF, 0xFF})
	}
	name := bytes.Repeat([]byte{' '}, 14)
	copy(name, strings.TrimRight(c.Name, " \t\r\n\v\f"))
	copy(r[20:34], name)
	r[61] &^= 0x04
	if m.powerIndex(c.Power) == 1 {
		r[61] |= 0x04
	}
	r[60] &^= 0x07
	if typ == 0 {
		r[60] |= 0x01
	}
	if typ == 2 {
		r[60] |= 0x02
	}
	if !c.Dig {
		r[60] |= 0x04
	}
	// byte 63: bit 4 NXDN a 12,5 kHz (resta com'è in un canale che c'era già),
	// bit 1 analogico largo, bit 7-5 e 3-2 come li scrive CHIRP
	b := r[63]&0x11 | 0x01
	if isNew {
		b |= 0x10
	}
	if typ == 2 && c.Dig {
		b |= r[63] & 0x02
	} else if !c.Dig && !c.Narrow {
		b |= 0x02
	}
	if typ == 1 {
		b |= 0x0C
	} else {
		b |= 0xE0
	}
	r[63] = b
	switch {
	case typ == 0:
		r[16], r[18] = 0xFF, 0xFF
	case wasDig:
		r[16], r[18] = kwnxRan(r[16]), kwnxRan(r[18])
	default:
		r[16], r[18] = 0, 0
	}
	kwnxSkipSet(img, zs[z].flagOff(img), k, !c.Scan)
	return nil
}

// ---------------------------------------------------------------- protocollo

// uscita come CHIRP, alla fine di ogni collegamento riuscito o no: 'E' alle due
// velocità
func (kwnxFam) bye(s *rawSess) {
	_ = s.p.SetBaud(9600)
	s.send([]byte{'E'})
	time.Sleep(300 * time.Millisecond)
	_ = s.p.SetBaud(19200)
	s.send([]byte{'E'})
}

func (f kwnxFam) open(ctx context.Context, m *genModel, port string) (*rawSess, error) {
	s, err := rawOpen(ctx, port, 9600)
	if err != nil {
		return nil, err
	}
	fail := func(e error) (*rawSess, error) {
		f.bye(s)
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
	b = readUpTo(ctx, s.p, 1, time.Second)
	if len(b) == 0 {
		return fail(errTimeout)
	}
	if b[0] != 0x06 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	s.send([]byte{0x02})
	id := readUpTo(ctx, s.p, 48, 2*time.Second)
	if len(id) != 48 {
		return fail(errTimeout)
	}
	if string(id[:8]) != kwnxo(m).id {
		for _, x := range genModels {
			if xo, ok := x.Opt.(*kwnxOpt); ok && xo.id == string(id[:8]) {
				return fail(rErr("la radio è un altro modello: apri la scheda «%s»", x.Name))
			}
		}
		return fail(rErr("la radio è un altro modello (%s)", strings.TrimRight(string(id[:8]), "\xff\x00 ")))
	}
	// chiave del collegamento 00 (in chiaro), inviata come 00 XOR B2
	s.send([]byte{0xB2, 0x06})
	b = readUpTo(ctx, s.p, 1, time.Second)
	if len(b) == 0 {
		return fail(errTimeout)
	}
	if b[0] != 0x06 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	for _, q := range []struct {
		cmd string
		n   int
	}{{"P", 12}, {string([]byte{'U', 'R', 'K'}), 34}} {
		s.send([]byte(q.cmd))
		if b := readUpTo(ctx, s.p, q.n, time.Second); len(b) != q.n {
			return fail(errTimeout)
		}
		if err := s.ack2(); err != nil {
			return fail(err)
		}
	}
	return s, nil
}

func (f kwnxFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, kwnxSize, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	defer f.bye(s)
	fail := func(e error) ([]byte, string, error) {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		return nil, "", e
	}
	data := make([]byte, 0, kwnxSize)
	for blk := 0; blk < kwnxBlocks; blk++ {
		prog(len(data), kwnxSize, "Lettura…")
		if err := s.send([]byte{'R', byte(blk >> 8), byte(blk)}); err != nil {
			return nil, "", err
		}
		c := readUpTo(ctx, s.p, 1, time.Second)
		switch {
		case len(c) != 1:
			return fail(genFail("Lettura", errTimeout))
		case c[0] == 'Z':
			if b := readUpTo(ctx, s.p, 1, time.Second); len(b) != 1 {
				return fail(genFail("Lettura", errTimeout))
			}
			data = append(data, bytes.Repeat([]byte{0xFF}, 256)...)
		case c[0] == 'W':
			b := readUpTo(ctx, s.p, 257, 2*time.Second)
			if len(b) != 257 {
				return fail(rErr("lettura del blocco 0x%04X non riuscita", blk*256))
			}
			if kwtkSum(b[:256]) != b[256] {
				return fail(rErr("somma di controllo errata: ripeti la lettura"))
			}
			data = append(data, b[:256]...)
		default:
			return fail(rErr("risposta inattesa della radio"))
		}
		if err := s.ack2(); err != nil {
			return fail(err)
		}
	}
	for _, a := range kwnxSAddr {
		prog(len(data), kwnxSize, "Lettura…")
		if err := s.send([]byte{'S', byte(a >> 8), byte(a), 0x00}); err != nil {
			return nil, "", err
		}
		b := readUpTo(ctx, s.p, 257, 2*time.Second)
		if len(b) != 257 || b[0] != 'X' {
			return fail(rErr("lettura del blocco 0x%04X non riuscita", a))
		}
		data = append(data, b[1:]...)
		if err := s.ack2(); err != nil {
			return fail(err)
		}
	}
	s.send([]byte{'E'})
	if b := readUpTo(ctx, s.p, 1, time.Second); len(b) != 1 || b[0] != 0x06 {
		return fail(rErr("la radio non ha confermato la fine della lettura"))
	}
	if _, ok := f.zones(data); !ok {
		return nil, "", rErr("la radio ha zone non convenzionali (trunking): non sono gestite")
	}
	prog(kwnxSize, kwnxSize, "Lettura completata")
	return data, "", nil
}

func (f kwnxFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != kwnxSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	if _, ok := f.zones(img); !ok {
		return "", fmt.Errorf("la memoria ha zone non convenzionali: non si può modificare")
	}
	prog(0, kwnxSize, "Collegamento con la radio…")
	s, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	defer f.bye(s)
	ack := func(a int) error {
		b := readUpTo(ctx, s.p, 1, 2*time.Second)
		if ctx.Err() != nil {
			return errCancelled
		}
		if len(b) != 1 || b[0] != 0x06 {
			return rErr("la radio non ha accettato il blocco 0x%04X", a)
		}
		return nil
	}
	for blk := 0; blk < kwnxBlocks; blk++ {
		prog(blk*256, kwnxSize, "Scrittura…")
		chunk := img[blk*256 : blk*256+256]
		frame := []byte{'Z', byte(blk >> 8), byte(blk), 0xFF}
		if !bytes.Equal(chunk, bytes.Repeat([]byte{0xFF}, 256)) {
			frame = append([]byte{'W', byte(blk >> 8), byte(blk)}, chunk...)
			frame = append(frame, kwtkSum(chunk))
		}
		if err := s.send(frame); err != nil {
			return "", err
		}
		if err := ack(blk * 256); err != nil {
			return "", err
		}
	}
	for k, a := range kwnxSAddr {
		if !kwnxWritable(a) {
			continue
		}
		at := kwnxSBase + k*256
		prog(at, kwnxSize, "Scrittura…")
		frame := append([]byte{'X', byte(a >> 8), byte(a), 0x00}, img[at:at+256]...)
		if err := s.send(frame); err != nil {
			return "", err
		}
		if err := ack(a); err != nil {
			return "", err
		}
	}
	s.send([]byte{'E'})
	if b := readUpTo(ctx, s.p, 1, time.Second); len(b) != 1 || b[0] != 0x06 {
		return "", rErr("la radio non ha confermato la fine della scrittura")
	}
	prog(kwnxSize, kwnxSize, "Scrittura completata")
	return "", nil
}

// tryUndecided (4.88): le zone sono quelle della radio; la prova di scrittura su una memoria vuota
// non decide (genTrySet)
func (kwnxFam) tryUndecided() {}
