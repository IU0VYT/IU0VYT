// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// I comandi delle voci e la forma dei loro valori vengono dai driver
// kenwood_live.py e kenwood_d7.py di CHIRP (https://chirpmyradio.com, GNU GPL):
// l'elenco è in settings_kwlive.json, ricavato con
// verifica/chirp/kwlive_settings.py. Il codice è scritto da zero in Go da
// Daniele "IU0VYT" Bonifazi, dicembre 2026.

package main

// 4.102: impostazioni delle Kenwood che si programmano con i comandi del PC
// (TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700). Queste radio non hanno una
// memoria da leggere in blocco: ogni voce è un comando («APO» → «APO 1»,
// «SQ 0» → «SQ 0,03»). Per usarle con la finestra delle impostazioni, che lavora
// sulla memoria aperta, la lettura via cavo aggiunge in coda all'immagine dei
// canali un blocco con una casella per voce:
//
//	byte 0   stato: 1 = valore letto dalla radio, 0 = la radio non l'ha dato
//	poi      il valore: sì/no (1 byte), posizione nell'elenco (2 byte), numero
//	         (4 byte, tolto il minimo), testo (un byte per carattere, zeri in
//	         coda), posizione (le 17 cifre della radio), limiti di banda (2 + 2 byte)
//
// In scrittura la radio viene riletta e si mandano solo le voci cambiate. Le voci
// che la radio non ha dato non si mostrano. Un file salvato prima della 4.102
// (senza il blocco) si apre come sempre: le impostazioni compaiono dopo una
// lettura della radio.

import (
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed settings_kwlive.json
var kwlSetJSON []byte

type kwlSetSpec struct {
	Cmd     string      `json:"cmd"`
	Key     string      `json:"key"`
	Group   string      `json:"group"`
	Label   string      `json:"label"`
	Type    string      `json:"type"` // bool | list | map | int | str | dtmf | pos | pv
	Options []string    `json:"options"`
	Wire    []string    `json:"wire"`
	Digits  int         `json:"digits"`
	Min     int64       `json:"min"`
	Max     int64       `json:"max"`
	MaxLen  int         `json:"maxlen"`
	Charset string      `json:"charset"`
	GetReq  [][2]string `json:"get_requires"`
	SetReq  [][2]string `json:"set_requires"`

	at, size int      // casella nel blocco (stato compreso)
	ro       bool     // solo lettura
	orig     []string // scelte scritte come in CHIRP (per i confronti)
}

const kwlPosLen = 17 // «ddmmhhSSdddmmhhWW»

var (
	kwlSetOnce sync.Once
	kwlSetTabs map[string][]*kwlSetSpec
)

// kwlSets: voci del modello che risponde «id» al comando ID (nil: nessuna)
func kwlSets(id string) []*kwlSetSpec {
	kwlSetOnce.Do(func() {
		kwlSetTabs = map[string][]*kwlSetSpec{}
		var all map[string][]*kwlSetSpec
		if err := json.Unmarshal(kwlSetJSON, &all); err != nil {
			return
		}
		for id, list := range all {
			at := 0
			for _, s := range list {
				switch s.Type {
				case "bool":
					s.size = 2
				case "list", "map":
					s.size = 3
				case "int":
					s.size = 5
				case "str", "dtmf":
					s.size = 1 + s.MaxLen
				case "pos":
					// il comando di scrittura di CHIRP per la posizione è dubbio
					// (ripete il numero e arrotonda i minuti): qui si legge soltanto
					s.size, s.ro = 1+kwlPosLen, true
				case "pv":
					s.size = 5
				}
				// «CP» è la velocità della porta del PC: cambiarla a collegamento
				// aperto lo farebbe cadere
				if s.Cmd == "CP" {
					s.ro = true
				}
				if s.Key == "" {
					s.Key = s.Cmd
				}
				// le scelte si confrontano senza spazi in coda; due uguali si distinguono
				seen := map[string]int{}
				s.orig = append([]string{}, s.Options...)
				for i, o := range s.Options {
					o = strings.TrimSpace(o)
					seen[o]++
					if seen[o] > 1 {
						o = fmt.Sprintf("%s (%d)", o, seen[o])
					}
					s.Options[i] = o
				}
				s.at = at
				at += s.size
			}
			kwlSetTabs[id] = list
		}
	})
	return kwlSetTabs[id]
}

// kwlModelSets: voci del modello; nil per quelli che non ne hanno (comprese le
// TM-V7 / TM-G707, che usano i comandi della TH-G71 ma non le sue voci)
func kwlModelSets(m *genModel) []*kwlSetSpec {
	o, ok := m.Opt.(*kwlOpt)
	if !ok || o.v7 {
		return nil
	}
	return kwlSets(o.id)
}

func kwlSetArea(m *genModel) int {
	n := 0
	for _, s := range kwlModelSets(m) {
		n += s.size
	}
	return n
}

// kwlFullSize: immagine con il blocco delle impostazioni
func kwlFullSize(m *genModel) int { return kwlSize(m) + kwlSetArea(m) }

// d7: famiglia TH-D7 (kenwood_d7.py): un sì/no può avere altri campi dopo il primo
func (s *kwlSetSpec) spaced() bool { return strings.Contains(s.Cmd, " ") }

// kwlDTMF: le radio scrivono «E» e «F» per * e #
var (
	kwlDTMFIn  = strings.NewReplacer("E", "*", "F", "#")
	kwlDTMFOut = strings.NewReplacer("*", "E", "#", "F")
)

// parse: il valore dato dalla radio nella casella (false: non si capisce)
func (s *kwlSetSpec) parse(v string, slot []byte, d7 bool) bool {
	for i := range slot {
		slot[i] = 0
	}
	p := slot[1:]
	switch s.Type {
	case "bool":
		if d7 {
			v = strings.SplitN(v, ",", 2)[0]
		}
		if v != "0" && v != "1" {
			return false
		}
		p[0] = v[0] - '0'
	case "list":
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n >= len(s.Options) {
			return false
		}
		binary.BigEndian.PutUint16(p, uint16(n))
	case "map":
		k := -1
		for i, w := range s.Wire {
			if w == v {
				k = i
				break
			}
		}
		if k < 0 {
			return false
		}
		binary.BigEndian.PutUint16(p, uint16(k))
	case "int":
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < s.Min || n > s.Max {
			return false
		}
		binary.BigEndian.PutUint32(p, uint32(n-s.Min))
	case "str", "dtmf":
		if s.Type == "dtmf" {
			v = kwlDTMFIn.Replace(v)
		}
		if len(v) > s.MaxLen || strings.IndexByte(v, 0) >= 0 {
			return false
		}
		copy(p, v)
	case "pos":
		if len(v) != kwlPosLen {
			return false
		}
		for _, c := range []byte(v) {
			if c < '0' || c > '9' {
				return false
			}
		}
		copy(p, v)
	case "pv":
		f := strings.Split(v, ",")
		if len(f) != 2 {
			return false
		}
		lo, e1 := strconv.Atoi(f[0])
		hi, e2 := strconv.Atoi(f[1])
		if e1 != nil || e2 != nil || lo < 0 || hi < 0 || lo > 0xFFFF || hi > 0xFFFF {
			return false
		}
		binary.BigEndian.PutUint16(p, uint16(lo))
		binary.BigEndian.PutUint16(p[2:], uint16(hi))
	default:
		return false
	}
	slot[0] = 1
	return true
}

// wire: il valore della casella come lo vuole la radio
func (s *kwlSetSpec) wire(slot []byte) (string, error) {
	p := slot[1:]
	bad := fmt.Errorf("impostazione «%s»: valore non valido", s.Label)
	switch s.Type {
	case "bool":
		if p[0] > 1 {
			return "", bad
		}
		return strconv.Itoa(int(p[0])), nil
	case "list":
		n := int(binary.BigEndian.Uint16(p))
		if n >= len(s.Options) {
			return "", bad
		}
		return fmt.Sprintf("%0*d", s.Digits, n), nil
	case "map":
		n := int(binary.BigEndian.Uint16(p))
		if n >= len(s.Wire) {
			return "", bad
		}
		return s.Wire[n], nil
	case "int":
		n := int64(binary.BigEndian.Uint32(p)) + s.Min
		if n > s.Max {
			return "", bad
		}
		return fmt.Sprintf("%0*d", s.Digits, n), nil
	case "str", "dtmf":
		v := kwlText(p)
		ok := s.Charset
		for _, c := range v {
			if ok != "" && !strings.ContainsRune(ok, c) {
				return "", fmt.Errorf("impostazione «%s»: carattere non ammesso (%q)", s.Label, string(c))
			}
		}
		if s.Type == "dtmf" {
			v = kwlDTMFOut.Replace(v)
		}
		return v, nil
	case "pos":
		return kwlText(p), nil
	case "pv":
		lo, hi := int64(binary.BigEndian.Uint16(p)), int64(binary.BigEndian.Uint16(p[2:]))
		if lo < s.Min || hi > s.Max || lo > hi {
			return "", fmt.Errorf("impostazione «%s»: i limiti devono stare fra %d e %d MHz, il primo non oltre il secondo", s.Label, s.Min, s.Max)
		}
		return fmt.Sprintf("%05d,%05d", lo, hi), nil
	}
	return "", bad
}

// ---------------------------------------------------------------- tabella

func kwlHexP(b ...byte) *string { s := hex.EncodeToString(b); return &s }

func kwlStrEnc(off, n int, charset string) *setEnc {
	zero := 0
	e := &setEnc{Kind: "str", Map: map[string]int{}, Pad: &zero}
	for i := 0; i < n; i++ {
		e.Offs = append(e.Offs, off+i)
	}
	for _, c := range charset {
		e.Map[string(c)] = int(c)
	}
	return e
}

const kwlASCII = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

// kwlSetTable: tabella per la finestra delle impostazioni, con le sole voci che
// la radio ha dato (nil se l'immagine non ha il blocco)
func kwlSetTable(m *genModel, img []byte) *setTable {
	sets := kwlModelSets(m)
	if sets == nil || len(img) != kwlFullSize(m) {
		return nil
	}
	base := kwlSize(m)
	t := &setTable{Class: "IU0VYT_KenwoodLive_" + kwlo(m).id, Size: len(img), Source: "CHIRP"}
	num := func(off int, mask string, min int64) *setEnc {
		return &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(off), mask}}, Endian: "be", Num: 1, Den: 1, Add: -min}
	}
	for _, s := range sets {
		off := base + s.at
		if img[off] != 1 {
			continue
		}
		off++
		d := setDef{Key: s.Key, Group: s.Group, Label: s.Label, RO: s.ro}
		switch s.Type {
		case "bool":
			d.Type = "bool"
			d.Enc = &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(off), "ff"}}, Table: []*string{kwlHexP(0), kwlHexP(1)}}
		case "list", "map":
			d.Type, d.Options = "list", s.Options
			e := &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(off), "ffff"}}}
			for i := range s.Options {
				e.Table = append(e.Table, kwlHexP(byte(i>>8), byte(i)))
			}
			d.Enc = e
		case "int":
			d.Type, d.Min, d.Max = "int", float64(s.Min), float64(s.Max)
			d.Enc = num(off, "ffffffff", s.Min)
		case "str", "dtmf":
			cs := s.Charset
			if cs == "" {
				cs = kwlASCII
			}
			d.Type, d.MaxLen, d.Charset = "str", s.MaxLen, cs
			d.Enc = kwlStrEnc(off, s.MaxLen, cs)
		case "pos":
			const roPos = "Posizione memorizzata nella radio: qui si legge soltanto."
			dig := func(key, label, it string, at, n int, max float64) setDef {
				x := setDef{Key: s.Key + "." + key, Group: s.Group + " / " + s.Label, Label: label, Type: "int", Max: max, RO: true,
					ItLabel: it, ItDesc: roPos}
				x.Enc = &setEnc{Kind: "num", Fields: [][2]interface{}{{float64(off + at), strings.Repeat("0f", n)}}, Endian: "be",
					Fmt: "digits", Num: 1, Den: 1}
				return x
			}
			flag := func(key, label, it string, at int) setDef {
				return setDef{Key: s.Key + "." + key, Group: s.Group + " / " + s.Label, Label: label, Type: "bool", RO: true,
					ItLabel: it, ItDesc: roPos,
					Enc: &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(off + at), "0f0f"}}, Table: []*string{kwlHexP(0, 0), kwlHexP(0, 1)}}}
			}
			min := func(x setDef) setDef {
				x.Type, x.Dec, x.Res, x.Max = "float", 2, 0.01, 59.99
				x.Enc.Scale = 100
				return x
			}
			t.Settings = append(t.Settings,
				dig("latd", "Latitude degrees", "Latitudine, gradi", 0, 2, 90),
				min(dig("latm", "Latitude minutes", "Latitudine, minuti", 2, 4, 0)), flag("south", "South", "Sud", 6),
				dig("longd", "Longitude degrees", "Longitudine, gradi", 8, 3, 180),
				min(dig("longm", "Longitude minutes", "Longitudine, minuti", 11, 4, 0)), flag("west", "West", "Ovest", 15))
			continue
		case "pv":
			its := []string{"Limite inferiore (MHz)", "Limite superiore (MHz)"}
			for k, lab := range []string{"Lower Limit", "Upper Limit"} {
				x := setDef{Key: s.Key + "." + lab[:1], Group: s.Group + " / " + s.Label, Label: lab, Type: "int",
					Min: float64(s.Min), Max: float64(s.Max), Enc: num(off+2*k, "ffff", 0), ItLabel: its[k],
					ItDesc: "Limite del VFO programmabile di questa banda, in MHz: il limite inferiore non può superare quello superiore."}
				t.Settings = append(t.Settings, x)
			}
			continue
		default:
			continue
		}
		t.Settings = append(t.Settings, d)
	}
	return t
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			return m != nil && kwlModelSets(m) != nil
		},
		get: func(kind string, img []byte) *setTable { return kwlSetTable(genByID[kind], img) },
	})
}

// ---------------------------------------------------------------- collegamento

// setLine: una riga di comando e la sua risposta. La TM-D700 può far precedere
// la risposta dalla lettura dell'S-meter («SM 0,00»), che si salta
func (s *kwlSess) setLine(cmd string) (string, error) {
	r, err := s.line(cmd)
	for n := 0; err == nil && strings.HasPrefix(r, "SM ") && n < 4; n++ {
		var buf []byte
		deadline := time.Now().Add(2 * time.Second)
		for (len(buf) == 0 || buf[len(buf)-1] != '\r') && time.Now().Before(deadline) {
			buf = append(buf, readUpTo(s.ctx, s.p, 1, time.Until(deadline))...)
			if s.ctx.Err() != nil {
				return "", errCancelled
			}
		}
		if r = strings.TrimSpace(string(buf)); r == "" {
			return "", errTimeout
		}
	}
	return r, err
}

// query: valore di un comando di lettura; ok = false se la radio lo rifiuta o
// risponde altro
func (s *kwlSess) query(cmd string) (string, bool, error) {
	r, err := s.setLine(cmd)
	if err != nil {
		return "", false, err
	}
	if kwlRefused(r) {
		return "", false, nil
	}
	if strings.Contains(cmd, " ") {
		if strings.HasPrefix(r, cmd+",") {
			return r[len(cmd)+1:], true, nil
		}
		// una memoria vuota può tornare senza la virgola («DM 03»)
		return "", r == cmd, nil
	}
	if r == cmd {
		return "", true, nil
	}
	if strings.HasPrefix(r, cmd+" ") {
		return r[len(cmd)+1:], true, nil
	}
	return "", false, nil
}

// put: scrive un valore; ok = false se la radio lo rifiuta
func (s *kwlSess) put(cmd, v string) (bool, error) {
	sep := " "
	if strings.Contains(cmd, " ") {
		sep = ","
	}
	r, err := s.setLine(cmd + sep + v)
	if err != nil {
		return false, err
	}
	// TM-D700: «CH 1» può rispondere «N» (canale attuale non valido) ed entrare
	// lo stesso nel modo a canali
	if s.o.kind == kwlD700 && cmd == "CH" && v == "1" && r == "N" {
		return true, nil
	}
	word := strings.SplitN(cmd, " ", 2)[0]
	return !kwlRefused(r) && strings.HasPrefix(r, word), nil
}

// need: mette la radio nello stato che il comando richiede (per esempio le due
// bande accese) e restituisce la funzione che rimette com'era; ok = false se lo
// stato non si può leggere o cambiare
func (s *kwlSess) need(req [][2]string) (func() error, bool, error) {
	var undo [][2]string
	back := func() error {
		var first error
		for i := len(undo) - 1; i >= 0; i-- {
			if _, err := s.put(undo[i][0], undo[i][1]); err != nil && first == nil {
				first = err
			}
		}
		return first
	}
	for _, q := range req {
		cur, ok, err := s.query(q[0])
		if err != nil {
			back()
			return nil, false, err
		}
		if !ok {
			return back, false, back()
		}
		cur = strings.SplitN(cur, ",", 2)[0]
		if cur == q[1] {
			continue
		}
		ok, err = s.put(q[0], q[1])
		if err != nil {
			back()
			return nil, false, err
		}
		if !ok {
			return back, false, back()
		}
		undo = append(undo, [2]string{q[0], cur})
	}
	return back, true, nil
}

// kwlNoSets: la radio ha dato i canali ma non risponde ai comandi delle impostazioni
const kwlNoSets = "La radio non ha risposto ai comandi delle impostazioni: sono stati letti solo i canali, e le impostazioni non si possono vedere né cambiare."

// readSets: il blocco delle impostazioni letto dalla radio
func (s *kwlSess) readSets(m *genModel, prog Progress, what string) ([]byte, error) {
	sets := kwlModelSets(m)
	area := make([]byte, kwlSetArea(m))
	d7 := s.o.kind != kwlF6
	silent := 0
	for i, sp := range sets {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		prog(i, len(sets), what)
		slot := area[sp.at : sp.at+sp.size]
		back, ok, err := s.need(sp.GetReq)
		var v string
		if err == nil && ok {
			v, ok, err = s.query(sp.Cmd)
			if e := back(); err == nil {
				err = e
			}
		}
		if err == errCancelled {
			return nil, err
		}
		if err != nil {
			// una voce senza risposta si salta; tre di fila: la radio non risponde
			// a questi comandi (o non c'è più)
			if silent++; silent >= 3 {
				return nil, genFail("Lettura", err)
			}
			// una risposta in ritardo non deve passare per quella del comando dopo
			readUpTo(s.ctx, s.p, 256, 300*time.Millisecond)
			continue
		}
		silent = 0
		if ok {
			sp.parse(v, slot, d7)
		}
	}
	return area, nil
}

// kwlCheckSets: le voci dell'immagine si possono mandare alla radio?
func kwlCheckSets(m *genModel, img []byte) error {
	if len(img) != kwlFullSize(m) {
		return nil
	}
	base := kwlSize(m)
	for _, sp := range kwlModelSets(m) {
		slot := img[base+sp.at : base+sp.at+sp.size]
		if slot[0] != 1 || sp.ro {
			continue
		}
		if _, err := sp.wire(slot); err != nil {
			return err
		}
	}
	return nil
}

// writeSets: manda alla radio le voci di img diverse da quelle che ha adesso.
// Se la radio non risponde ai comandi delle impostazioni la scrittura dei canali
// (già fatta) resta buona: lo dice la nota
func (s *kwlSess) writeSets(m *genModel, img []byte, prog Progress) (string, error) {
	sets := kwlModelSets(m)
	if sets == nil || len(img) != kwlFullSize(m) {
		return "", nil
	}
	cur, err := s.readSets(m, prog, "Lettura delle impostazioni prima della scrittura…")
	if err == errCancelled || s.ctx.Err() != nil {
		return "", errCancelled
	}
	if err != nil {
		return "I canali sono stati scritti. Le impostazioni no: la radio non ha risposto ai comandi delle impostazioni.", nil
	}
	want := img[kwlSize(m):]
	var refused []string
	for i, sp := range sets {
		if s.ctx.Err() != nil {
			return "", errCancelled
		}
		a, b := want[sp.at:sp.at+sp.size], cur[sp.at:sp.at+sp.size]
		if sp.ro || a[0] != 1 || b[0] != 1 || string(a) == string(b) {
			continue
		}
		prog(i, len(sets), "Scrittura delle impostazioni…")
		v, err := sp.wire(a)
		if err != nil {
			return "", err
		}
		back, ok, err := s.need(sp.SetReq)
		if err == nil && ok {
			ok, err = s.put(sp.Cmd, v)
			if e := back(); err == nil {
				err = e
			}
		}
		if err != nil {
			return "", genFail("Scrittura", err)
		}
		if !ok {
			refused = append(refused, sp.Label)
		}
	}
	if len(refused) > 0 {
		return "", rErr("la radio ha rifiutato queste impostazioni: %s (i canali e le altre voci sono stati scritti)", strings.Join(refused, ", "))
	}
	return "", nil
}
