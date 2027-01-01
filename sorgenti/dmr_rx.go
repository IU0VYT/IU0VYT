// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: gruppi di ricezione dei canali DMR (colonna «Gruppi RX»).
//
// Nella scheda sono un testo: i numeri dei gruppi che il canale ascolta, in
// ordine crescente e separati da virgole («222,2221,22251»). Vuoto = nessuno.
// Ogni famiglia li tiene a modo suo (una lista a parte a cui il canale rimanda,
// oppure l'elenco dentro il canale): qui c'è solo la parte uguale per tutte.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// dmrRxJoin: numeri dei gruppi → testo della colonna (ordinati, senza doppioni)
func dmrRxJoin(nums []uint32) string {
	if len(nums) == 0 {
		return ""
	}
	s := append([]uint32(nil), nums...)
	sort.Slice(s, func(a, b int) bool { return s[a] < s[b] })
	var sb strings.Builder
	for k, n := range s {
		if k > 0 && n == s[k-1] {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatUint(uint64(n), 10))
	}
	return sb.String()
}

// dmrRxParse: testo della colonna → numeri dei gruppi, ordinati e senza
// doppioni, e lo stesso testo in forma normale. I numeri si separano con
// virgole, punti e virgola o spazi; max = quanti ne tiene la radio
func dmrRxParse(text string, max int) ([]uint32, string, error) {
	bad := fmt.Errorf("gruppi di ricezione non validi: scrivi i numeri dei gruppi separati da virgole (es. 222, 2221), al massimo %d", max)
	var nums []uint32
	for _, tok := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }) {
		n, err := strconv.ParseUint(tok, 10, 32)
		if err != nil || n < 1 || n > dmrMaxID || tok[0] == '+' {
			return nil, "", bad
		}
		nums = append(nums, uint32(n))
	}
	norm := dmrRxJoin(nums)
	nums = nums[:0]
	if norm != "" {
		for _, tok := range strings.Split(norm, ",") {
			n, _ := strconv.ParseUint(tok, 10, 32)
			nums = append(nums, uint32(n))
		}
	}
	if len(nums) > max {
		return nil, "", bad
	}
	return nums, norm, nil
}

// modelDmrRx: quanti gruppi di ricezione tiene un canale DMR della famiglia
// (0 = la scheda non ha la colonna «Gruppi RX»)
func modelDmrRx(m *genModel) int {
	if !modelDmr(m) {
		return 0
	}
	// famiglie in cui il numero cambia da una scheda all'altra
	if rx, ok := m.Fam.(interface{ dmrRxGroupsOf(m *genModel) int }); ok {
		return rx.dmrRxGroupsOf(m)
	}
	if rx, ok := m.Fam.(interface{ dmrRxGroups() int }); ok {
		return rx.dmrRxGroups()
	}
	return 0
}

// ---- liste di ricezione a cui il canale rimanda (famiglie con la rubrica comune
// dmrBook). Nella scheda si vedono i numeri dei gruppi della lista; se si
// cambiano, si usa la lista della radio che ha proprio quei gruppi, e se non c'è
// si crea nella prima libera, con i contatti che mancano. Le liste che ci sono
// già non si cambiano mai: altri canali possono usarle.

// dmrRxLists: le liste di ricezione di una memoria
type dmrRxLists struct {
	n   int // quante liste
	max int // quanti gruppi il programma mette in una lista
	// members: riferimenti ai contatti (da 1) della lista k; used falso = lista libera
	members func(k int) (refs []int, used bool)
	// create scrive nella lista libera k una lista nuova con quel nome
	create func(k int, name []byte, refs []int)
}

// groups: numeri dei gruppi della lista k (i contatti che non sono gruppi, o che
// non ci sono più, non contano)
func (l *dmrRxLists) groups(b *dmrBook, k int) ([]uint32, bool) {
	refs, used := l.members(k)
	if !used {
		return nil, false
	}
	var nums []uint32
	for _, ref := range refs {
		if ref < 1 || ref > b.n {
			continue
		}
		if kind, num, ok := b.entry(ref - 1); ok && kind == dmrGroup {
			nums = append(nums, num)
		}
	}
	return nums, true
}

// text: testo della colonna «Gruppi RX» per il numero di lista scritto nel canale (da 1)
func (l *dmrRxLists) text(b *dmrBook, ref int) string {
	if ref < 1 || ref > l.n {
		return ""
	}
	nums, _ := l.groups(b, ref-1)
	return dmrRxJoin(nums)
}

// dmrRxPlan: che cosa fare della lista di ricezione di un canale
type dmrRxPlan struct {
	keep   bool      // resta com'è
	ref    int       // numero da scrivere nel canale (0 = nessuna lista)
	create int       // lista libera da creare (-1 = no)
	name   []byte    // nome della lista nuova
	refs   []int     // contatti della lista nuova
	make   []dmrCall // contatti da creare prima
}

// plan: testo della colonna → lista. Qui non si cambia niente. pend: il contatto
// che lo stesso canale sta per creare (la sua voce non è più libera, e se è
// proprio uno dei gruppi chiesti si usa quella)
func (l *dmrRxLists) plan(b *dmrBook, text string, pend dmrCall) (dmrRxPlan, error) {
	nums, norm, err := dmrRxParse(text, l.max)
	if err != nil {
		return dmrRxPlan{}, err
	}
	p := dmrRxPlan{create: -1}
	if norm == "" {
		return p, nil
	}
	free := -1
	for k := 0; k < l.n; k++ {
		g, used := l.groups(b, k)
		if !used {
			if free < 0 {
				free = k
			}
			continue
		}
		if dmrRxJoin(g) == norm {
			p.ref = k + 1
			return p, nil
		}
	}
	if free < 0 {
		return dmrRxPlan{}, fmt.Errorf("nella radio non c'è una lista di ricezione con i gruppi %s e non c'è posto per aggiungerla (%d liste)", norm, l.n)
	}
	pending := !pend.keep && pend.create >= 0
	have := map[uint32]int{}
	var spare []int
	room := b.n
	if b.limit != 0 {
		room = b.limit
	}
	for k := 0; k < b.n; k++ {
		kind, num, used := b.entry(k)
		if !used {
			if k < room && !(pending && pend.create == k) && len(spare) < len(nums) {
				spare = append(spare, k)
			}
			continue
		}
		if kind == dmrGroup {
			if _, ok := have[num]; !ok {
				have[num] = k + 1
			}
		}
	}
	if pending && pend.kind == dmrGroup {
		have[pend.number] = pend.ref
	}
	for _, n := range nums {
		ref, ok := have[n]
		if !ok {
			if len(spare) == 0 || b.create == nil {
				return dmrRxPlan{}, fmt.Errorf("il gruppo %d non è fra i contatti della radio e non c'è posto per aggiungerlo (%d contatti)", n, room)
			}
			ref = spare[0] + 1
			p.make = append(p.make, dmrCall{create: spare[0], ref: ref, kind: dmrGroup, number: n})
			spare = spare[1:]
		}
		p.refs = append(p.refs, ref)
	}
	p.create, p.ref = free, free+1
	p.name = append([]byte{0x52, 0x58, 0x20}, norm...) // «RX » e i numeri
	return p, nil
}

// apply crea contatti e lista, se servono, e restituisce il numero da scrivere
// nel canale
func (l *dmrRxLists) apply(b *dmrBook, p dmrRxPlan) int {
	if p.create < 0 {
		return p.ref
	}
	for _, c := range p.make {
		b.apply(c)
	}
	l.create(p.create, p.name, p.refs)
	return p.ref
}

// check: il piano per i gruppi di un canale. used: la riga è già un canale DMR;
// curRef: la lista che la riga ha adesso; pend: il contatto del piano dei dati DMR
func (l *dmrRxLists) check(b *dmrBook, i int, used bool, curRef int, c *Chan, pend dmrCall) (dmrRxPlan, error) {
	if !c.Dig || used && c.RxGroups == l.text(b, curRef) {
		return dmrRxPlan{keep: true, create: -1}, nil
	}
	p, err := l.plan(b, c.RxGroups, pend)
	if err != nil {
		return p, fmt.Errorf("canale %d: %v", i+1, err)
	}
	return p, nil
}
