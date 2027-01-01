// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: parte comune delle colonne «Codice colore», «Slot» e «Contatto» per le
// radio DMR che tengono i contatti in un elenco a voci fisse. Ogni famiglia dice
// soltanto com'è fatta una voce (dmrBook); le regole sono le stesse delle TYT
// (dmr_tyt.go, 4.103) e delle Ailunce:
//   - il contatto è un testo: il numero del gruppo («222»), «P» e il numero per
//     una chiamata privata, «*» per la chiamata a tutti;
//   - si usa la voce che la radio ha già; se manca, nasce nella prima voce libera;
//   - un riferimento che non si sa mostrare resta com'è;
//   - codice colore e slot vuoti = restano quelli del canale; un canale DMR nuovo
//     (o che era analogico) senza dati nasce con codice colore 1, slot 1 e nessun
//     contatto;
//   - tutto si controlla PRIMA di toccare la riga del canale.

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	dmrGroup   = 1
	dmrPrivate = 2
	dmrAll     = 3
	dmrMaxID   = 16777215
)

// dmrBook: l'elenco dei contatti di una memoria
type dmrBook struct {
	n int
	// entry: tipo (dmrGroup, dmrPrivate, dmrAll; 0 = tipo non previsto) e numero
	// della voce k; used falso = voce libera
	entry func(k int) (kind byte, number uint32, used bool)
	// create scrive nella voce libera k un contatto nuovo con quel nome
	create func(k int, kind byte, number uint32, name []byte)
	// limit: i contatti nuovi nascono solo nelle prime limit voci (0 = in tutte)
	limit int
}

// dmrContText: testo della colonna per un contatto
func dmrContText(kind byte, number uint32) string {
	switch kind {
	case dmrGroup:
		return strconv.FormatUint(uint64(number), 10)
	case dmrPrivate:
		return "P" + strconv.FormatUint(uint64(number), 10)
	case dmrAll:
		return "*"
	}
	return ""
}

// dmrContName: nome di un contatto creato dal programma («TG n», «ID n»,
// «All Call»), scritto come byte perché non è un testo da tradurre
func dmrContName(kind byte, number uint32) []byte {
	switch kind {
	case dmrGroup:
		return append([]byte{0x54, 0x47, 0x20}, strconv.FormatUint(uint64(number), 10)...)
	case dmrPrivate:
		return append([]byte{0x49, 0x44, 0x20}, strconv.FormatUint(uint64(number), 10)...)
	}
	return []byte{0x41, 0x6C, 0x6C, 0x20, 0x43, 0x61, 0x6C, 0x6C}
}

// text: testo della colonna «Contatto» per il riferimento scritto nel canale
// (da 1; 0 o fuori dall'elenco = nessuno)
func (b *dmrBook) text(ref int) string {
	if ref < 1 || ref > b.n {
		return ""
	}
	kind, number, used := b.entry(ref - 1)
	if !used {
		return ""
	}
	return dmrContText(kind, number)
}

// dmrCall: che cosa fare del contatto di un canale
type dmrCall struct {
	keep   bool // resta com'è
	ref    int  // riferimento da scrivere nel canale (0 = nessun contatto)
	create int  // voce libera in cui creare il contatto (-1 = no)
	kind   byte
	number uint32
}

// dmrCallParse: testo della colonna → tipo, numero e forma normale del testo
func dmrCallParse(text string) (kind byte, number uint32, want string, err error) {
	text = strings.ToUpper(strings.TrimSpace(text))
	bad := fmt.Errorf("contatto non valido: scrivi il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234) oppure «*» per la chiamata a tutti")
	if text == "" {
		return 0, 0, "", nil
	}
	if text == "*" {
		return dmrAll, dmrMaxID, text, nil
	}
	kind, digits := byte(dmrGroup), text
	if text[0] == 'P' {
		kind, digits = dmrPrivate, text[1:]
	}
	n, perr := strconv.ParseUint(digits, 10, 32)
	if perr != nil || n < 1 || n > dmrMaxID || digits[0] == '+' {
		return 0, 0, "", bad
	}
	return kind, uint32(n), dmrContText(kind, uint32(n)), nil
}

// plan: testo della colonna → contatto. Qui non si cambia niente: si cerca la
// voce che c'è già, altrimenti si prenota la prima libera
func (b *dmrBook) plan(text string) (dmrCall, error) {
	kind, number, want, err := dmrCallParse(text)
	if err != nil {
		return dmrCall{}, err
	}
	call := dmrCall{create: -1, kind: kind, number: number}
	if kind == 0 {
		return call, nil
	}
	free := -1
	for k := 0; k < b.n; k++ {
		ek, en, used := b.entry(k)
		if !used {
			if free < 0 && (b.limit == 0 || k < b.limit) {
				free = k
			}
			continue
		}
		if dmrContText(ek, en) == want {
			call.ref = k + 1
			return call, nil
		}
	}
	if free < 0 || b.create == nil {
		if b.create == nil {
			return dmrCall{}, fmt.Errorf("il contatto %s non è nell'elenco della radio: il programma non aggiunge contatti a questa radio, crealo prima con il programma del costruttore", want)
		}
		room := b.n
		if b.limit != 0 {
			room = b.limit
		}
		return dmrCall{}, fmt.Errorf("il contatto %s non è nell'elenco della radio e non c'è posto per aggiungerlo (%d contatti)", want, room)
	}
	call.create, call.ref = free, free+1
	return call, nil
}

// apply crea il contatto se serve e restituisce il riferimento per il canale
func (b *dmrBook) apply(call dmrCall) int {
	if call.create >= 0 {
		b.create(call.create, call.kind, call.number, dmrContName(call.kind, call.number))
	}
	return call.ref
}

// dmrPlan: che cosa fare dei dati DMR della riga
type dmrPlan struct {
	cc   int // -1 = resta com'è
	slot int // 0 = resta com'è
	call dmrCall
}

// check controlla i tre dati PRIMA che la riga venga toccata. i: indice del
// canale; used: la riga è già un canale DMR (i dati vuoti restano i suoi);
// curRef: il riferimento che la riga ha adesso
func (b *dmrBook) check(i int, used bool, curRef int, c *Chan) (dmrPlan, error) {
	p := dmrPlan{cc: -1, call: dmrCall{keep: true, create: -1}}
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
		if p.cc < 0 {
			p.cc = 1
		}
		if p.slot == 0 {
			p.slot = 1
		}
	}
	if !used || c.Contact != b.text(curRef) {
		call, err := b.plan(c.Contact)
		if err != nil {
			return p, fmt.Errorf("canale %d: %v", i+1, err)
		}
		p.call = call
	}
	return p, nil
}

// bcd8: numero di otto cifre in quattro byte BCD, dal più significativo
func dmrBCD8(b []byte) (uint32, bool) {
	var n uint32
	for k := 0; k < 4; k++ {
		hi, lo := b[k]>>4, b[k]&15
		if hi > 9 || lo > 9 {
			return 0, false
		}
		n = n*100 + uint32(hi)*10 + uint32(lo)
	}
	return n, true
}

func dmrPutBCD8(b []byte, n uint32) {
	for k := 3; k >= 0; k-- {
		b[k] = byte(n/10%10)<<4 | byte(n%10)
		n /= 100
	}
}
