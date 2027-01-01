// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Posizioni dei dati ricavate da dmrconfig (https://github.com/OpenRTX/dmrconfig,
// licenza BSD a 3 clausole, Copyright (C) 2018 Serge Vakulenko KK6ABQ): uv380.c e
// md380.c (strutture channel_t e contact_t). Codice scritto da zero in Go da
// Daniele "IU0VYT" Bonifazi, dicembre 2026.

package main

// 4.103: codice colore, slot e contatto dei canali DMR per le due famiglie TYT
// (memoria «MD-UV380»: DM-1701, RT84, MD-UV380, MD-UV390, RT3S, MD-2017, RT82,
// MD-9600, RT90; memoria «MD-380»: MD-380, MD-390, RT3, RT8, D900, DP880, RT-27D).
//
// Canale (64 byte): byte 1 bit 2-3 = slot (1 o 2), bit 4-7 = codice colore;
// byte 6-7 = numero del contatto (da 1; 0 = nessuno).
// Contatto (36 byte): 0-2 numero DMR; 3 bit 0-4 tipo (1 gruppo, 2 privata,
// 3 a tutti), bit 5 tono di ricezione, bit 6-7 a 1; 4-35 nome (16 caratteri a
// 16 bit). Una voce è usata se il tipo non è 0 e il nome non è vuoto; una voce
// cancellata ha i primi quattro byte a FF e il resto a zero.
//
// Nella scheda il contatto è un testo, come per le Ailunce: il numero del
// gruppo («222»), «P» e il numero per una chiamata privata, «*» per la chiamata
// a tutti. Si usa la voce che la radio ha già; se manca, il contatto si crea
// nella prima voce libera. Un riferimento che non si sa mostrare resta com'è.

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

const (
	tytContSize = 36
	tytMaxID    = 16777215
)

// tytCont: dove stanno i contatti nella memoria
type tytCont struct {
	off, n int
}

var (
	tytContUV = tytCont{off: 0x70000, n: 10000} // memoria «MD-UV380»
	tytContMD = tytCont{off: 0x05F80, n: 1000}  // memoria «MD-380»
)

func (t tytCont) rec(img []byte, k int) []byte { return img[t.off+k*tytContSize:][:tytContSize] }

func tytContUsed(r []byte) bool {
	v := binary.LittleEndian.Uint16(r[4:])
	return r[3]&0x1F != 0 && v != 0 && v != 0xFFFF
}

// tytContText: testo della colonna per una voce dei contatti («» se la voce è
// libera o di un tipo non previsto)
func tytContText(r []byte) string {
	if !tytContUsed(r) {
		return ""
	}
	n := uint64(r[0]) | uint64(r[1])<<8 | uint64(r[2])<<16
	switch r[3] & 0x1F {
	case 1:
		return strconv.FormatUint(n, 10)
	case 2:
		return "P" + strconv.FormatUint(n, 10)
	case 3:
		return "*"
	}
	return ""
}

// text: testo della colonna «Contatto» per il numero scritto nel canale
func (t tytCont) text(img []byte, ref uint16) string {
	if ref < 1 || int(ref) > t.n {
		return ""
	}
	return tytContText(t.rec(img, int(ref)-1))
}

// tytCall: che cosa fare del contatto di un canale
type tytCall struct {
	keep   bool   // resta com'è
	ref    uint16 // numero da scrivere nel canale (0 = nessun contatto)
	create int    // voce libera in cui creare il contatto (-1 = no)
	kind   byte
	number uint32
}

// plan: testo della colonna → contatto. Qui non si cambia niente: si cerca la
// voce che c'è già, altrimenti si prenota la prima libera
func (t tytCont) plan(img []byte, text string) (tytCall, error) {
	text = strings.ToUpper(strings.TrimSpace(text))
	if text == "" {
		return tytCall{create: -1}, nil
	}
	bad := fmt.Errorf("contatto non valido: scrivi il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234) oppure «*» per la chiamata a tutti")
	call := tytCall{create: -1, kind: 1}
	digits := text
	switch {
	case text == "*":
		call.kind, call.number, digits = 3, tytMaxID, ""
	case text[0] == 'P':
		call.kind, digits = 2, text[1:]
	}
	if call.kind != 3 {
		n, err := strconv.ParseUint(digits, 10, 32)
		if err != nil || n < 1 || n > tytMaxID || digits[0] == '+' {
			return tytCall{}, bad
		}
		call.number = uint32(n)
	}
	want := text
	if call.kind != 3 {
		// forma normale: senza zeri iniziali
		want = strconv.FormatUint(uint64(call.number), 10)
		if call.kind == 2 {
			want = "P" + want
		}
	}
	free := -1
	for k := 0; k < t.n; k++ {
		r := t.rec(img, k)
		if !tytContUsed(r) {
			if free < 0 {
				free = k
			}
			continue
		}
		if tytContText(r) == want {
			call.ref = uint16(k + 1)
			return call, nil
		}
	}
	if free < 0 {
		return tytCall{}, fmt.Errorf("il contatto %s non è nell'elenco della radio e non c'è posto per aggiungerlo (%d contatti)", want, t.n)
	}
	call.create, call.ref = free, uint16(free+1)
	return call, nil
}

// apply crea il contatto se serve (nome: «TG», «ID» o «All Call» e il numero) e
// restituisce il numero da scrivere nel canale
func (t tytCont) apply(img []byte, call tytCall) uint16 {
	if call.create < 0 {
		return call.ref
	}
	r := t.rec(img, call.create)
	for k := range r {
		r[k] = 0
	}
	r[0], r[1], r[2] = byte(call.number), byte(call.number>>8), byte(call.number>>16)
	r[3] = call.kind | 0xC0
	name := []byte{0x41, 0x6C, 0x6C, 0x20, 0x43, 0x61, 0x6C, 0x6C} // «All Call»
	switch call.kind {
	case 1:
		name = append([]byte{0x54, 0x47, 0x20}, strconv.FormatUint(uint64(call.number), 10)...) // «TG n»
	case 2:
		name = append([]byte{0x49, 0x44, 0x20}, strconv.FormatUint(uint64(call.number), 10)...) // «ID n»
	}
	tytPutStr(r[4:], 16, string(name))
	return call.ref
}

// tytDmrGet: i tre dati DMR di un canale digitale
func (t tytCont) get(img, r []byte, c *Chan) {
	c.CC = strconv.Itoa(int(r[1] >> 4))
	if s := int(r[1] >> 2 & 3); s == 1 || s == 2 {
		c.Slot = s
	}
	c.Contact = t.text(img, binary.LittleEndian.Uint16(r[6:]))
	c.RxGroups = t.rxText(img, r[12])
}

// tytDmrPlan: che cosa fare dei dati DMR della riga
type tytDmrPlan struct {
	cc   int // -1 = resta com'è
	slot int // 0 = resta com'è
	call tytCall
	rx   tytRxPlan
}

// check controlla i tre dati PRIMA che la riga venga toccata. used: la riga è
// già un canale DMR (i dati vuoti restano i suoi, e il suo contatto si confronta
// con quello chiesto)
func (t tytCont) check(img, r []byte, i int, used bool, c *Chan) (tytDmrPlan, error) {
	p := tytDmrPlan{cc: -1, call: tytCall{keep: true}}
	if !c.Dig {
		return p, nil
	}
	if c.CC != "" {
		cc, err := strconv.Atoi(c.CC)
		if err != nil || cc < 0 || cc > 15 {
			return p, fmt.Errorf("canale %d: codice colore non valido: scrivi un numero da 0 a 15", i+1)
		}
		p.cc = cc
	}
	if c.Slot < 0 || c.Slot > 2 {
		return p, fmt.Errorf("canale %d: slot non valido: 1 oppure 2", i+1)
	}
	p.slot = c.Slot
	if !used {
		// canale nuovo o che era analogico: quello che la riga aveva in quei byte non
		// conta. Senza dati: codice colore 1, slot 1, nessun contatto
		if p.cc < 0 {
			p.cc = 1
		}
		if p.slot == 0 {
			p.slot = 1
		}
	}
	if !used || c.Contact != t.text(img, binary.LittleEndian.Uint16(r[6:])) {
		call, err := t.plan(img, c.Contact)
		if err != nil {
			return p, fmt.Errorf("canale %d: %v", i+1, err)
		}
		p.call = call
	}
	// 4.104: gruppi di ricezione
	p.rx = tytRxPlan{keep: true}
	if !used || c.RxGroups != t.rxText(img, r[12]) {
		rx, err := t.rxPlan(img, c.RxGroups, p.call)
		if err != nil {
			return p, fmt.Errorf("canale %d: %v", i+1, err)
		}
		p.rx = rx
	}
	return p, nil
}

// put scrive i dati DMR nella riga di un canale digitale (dopo check)
func (t tytCont) put(img, r []byte, p tytDmrPlan) {
	if p.cc >= 0 {
		r[1] = r[1]&0x0F | byte(p.cc)<<4
	}
	if p.slot != 0 {
		r[1] = r[1]&^(3<<2) | byte(p.slot)<<2
	}
	if !p.call.keep {
		binary.LittleEndian.PutUint16(r[6:], t.apply(img, p.call))
	}
	if !p.rx.keep {
		r[12] = t.rxApply(img, p.rx)
	}
}

// ---- 4.104: liste dei gruppi di ricezione (dmrconfig, struttura grouplist_t).
// 250 liste da 96 byte a 0EC20h, in tutte e due le memorie: nome di 16 caratteri
// a 16 bit, poi 32 contatti (numero da 1; 0 = fine). Una lista è usata se il
// primo carattere del nome non è 0 né FFFF. Il canale dice quale usa al byte 12
// (da 1; 0 = nessuna).
//
// Nella scheda (colonna «Gruppi RX») si vedono i numeri dei gruppi della lista.
// Se si cambiano, si usa la lista della radio che ha proprio quei gruppi; se non
// c'è, si crea nella prima libera, con i contatti che mancano. Le liste che ci
// sono già non si cambiano mai: altri canali possono usarle.

const (
	tytGLOff     = 0x0EC20
	tytGLSize    = 96
	tytGLCount   = 250
	tytGLMembers = 32
)

func tytGLRec(img []byte, k int) []byte { return img[tytGLOff+k*tytGLSize:][:tytGLSize] }

func tytGLUsed(g []byte) bool {
	v := binary.LittleEndian.Uint16(g)
	return v != 0 && v != 0xFFFF
}

// dmrRxGroups: quanti gruppi di ricezione tiene un canale
func (tytFam) dmrRxGroups() int { return tytGLMembers }

// glGroups: numeri dei gruppi di una lista (i contatti che non sono gruppi, o che
// non ci sono più, non contano)
func (t tytCont) glGroups(img, g []byte) []uint32 {
	var nums []uint32
	for k := 0; k < tytGLMembers; k++ {
		ref := int(binary.LittleEndian.Uint16(g[32+2*k:]))
		if ref == 0 {
			break
		}
		if ref > t.n {
			continue
		}
		c := t.rec(img, ref-1)
		if tytContUsed(c) && c[3]&0x1F == 1 {
			nums = append(nums, uint32(c[0])|uint32(c[1])<<8|uint32(c[2])<<16)
		}
	}
	return nums
}

// rxText: testo della colonna «Gruppi RX» per il numero di lista scritto nel canale
func (t tytCont) rxText(img []byte, ref byte) string {
	if ref < 1 || int(ref) > tytGLCount {
		return ""
	}
	g := tytGLRec(img, int(ref)-1)
	if !tytGLUsed(g) {
		return ""
	}
	return dmrRxJoin(t.glGroups(img, g))
}

// tytRxPlan: che cosa fare della lista di ricezione di un canale
type tytRxPlan struct {
	keep    bool      // resta com'è
	ref     byte      // numero da scrivere nel canale (0 = nessuna lista)
	create  int       // lista libera da creare (-1 = no)
	name    string    // nome della lista nuova
	members []uint16  // contatti della lista nuova
	make    []tytCall // contatti da creare prima
}

// rxPlan: testo della colonna → lista. Qui non si cambia niente. pend: il
// contatto che lo stesso canale sta per creare (la sua voce non è più libera, e
// se è proprio uno dei gruppi chiesti si usa quella)
func (t tytCont) rxPlan(img []byte, text string, pend tytCall) (tytRxPlan, error) {
	nums, norm, err := dmrRxParse(text, tytGLMembers)
	if err != nil {
		return tytRxPlan{}, err
	}
	p := tytRxPlan{create: -1}
	if norm == "" {
		return p, nil
	}
	free := -1
	for k := 0; k < tytGLCount; k++ {
		g := tytGLRec(img, k)
		if !tytGLUsed(g) {
			if free < 0 {
				free = k
			}
			continue
		}
		if dmrRxJoin(t.glGroups(img, g)) == norm {
			p.ref = byte(k + 1)
			return p, nil
		}
	}
	if free < 0 {
		return tytRxPlan{}, fmt.Errorf("nella radio non c'è una lista di ricezione con i gruppi %s e non c'è posto per aggiungerla (%d liste)", norm, tytGLCount)
	}
	// i contatti dei gruppi: quelli che ci sono, poi le voci libere
	have := map[uint32]uint16{}
	var spare []int
	for k := 0; k < t.n; k++ {
		c := t.rec(img, k)
		if !tytContUsed(c) {
			if !(pend.create == k && !pend.keep) && len(spare) < len(nums) {
				spare = append(spare, k)
			}
			continue
		}
		if c[3]&0x1F == 1 {
			n := uint32(c[0]) | uint32(c[1])<<8 | uint32(c[2])<<16
			if _, ok := have[n]; !ok {
				have[n] = uint16(k + 1)
			}
		}
	}
	if !pend.keep && pend.create >= 0 && pend.kind == 1 {
		have[pend.number] = pend.ref
	}
	for _, n := range nums {
		ref, ok := have[n]
		if !ok {
			if len(spare) == 0 {
				return tytRxPlan{}, fmt.Errorf("il gruppo %d non è fra i contatti della radio e non c'è posto per aggiungerlo (%d contatti)", n, t.n)
			}
			k := spare[0]
			spare = spare[1:]
			ref = uint16(k + 1)
			p.make = append(p.make, tytCall{create: k, ref: ref, kind: 1, number: n})
		}
		p.members = append(p.members, ref)
	}
	p.create, p.ref = free, byte(free+1)
	p.name = "RX " + norm
	return p, nil
}

// rxApply crea contatti e lista, se servono, e restituisce il numero da
// scrivere nel canale
func (t tytCont) rxApply(img []byte, p tytRxPlan) byte {
	if p.create < 0 {
		return p.ref
	}
	for _, c := range p.make {
		t.apply(img, c)
	}
	g := tytGLRec(img, p.create)
	for k := range g {
		g[k] = 0
	}
	tytPutStr(g, 16, p.name)
	for k, ref := range p.members {
		binary.LittleEndian.PutUint16(g[32+2*k:], ref)
	}
	return p.ref
}
