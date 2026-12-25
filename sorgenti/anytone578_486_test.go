// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 4.86: veicolari AnyTone AT-D578UV (famiglia atFam, fatti da qdmr).

// Senza programmi esterni: le due schede esistono, non si scambiano fra loro né
// con le portatili, hanno le potenze di un veicolare e fra le impostazioni solo
// le quattro voci che stanno fuori dalle impostazioni generali.
func TestAnytone578Schede486(t *testing.T) {
	all := []string{"at-d868uv", "at-d878uv", "at-d878uv2", "bt-dmr6x2", "bt-dmr6x2pro", "at-d578uv", "at-d578uv2"}
	for _, id := range []string{"at-d578uv", "at-d578uv2"} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s: scheda assente", id)
		}
		if !ato(m).mob || ato(m).x6 {
			t.Fatalf("%s: opzioni sbagliate", id)
		}
		if len(m.Powers) != 3 || m.Powers[0].Watts != 25 || m.Powers[1].Watts != 10 || m.Powers[2].Watts != 1 {
			t.Fatalf("%s: potenze %v", id, m.Powers)
		}
		img := atSynthImage(m)
		for _, o := range all {
			if genByID[o].Fam.Match(genByID[o], img) != (o == id) {
				t.Fatalf("la memoria della %s è presa per una %s", id, o)
			}
		}
		if !settingsAvailable(id) {
			t.Fatalf("%s: impostazioni assenti", id)
		}
		tb := settingsFor(id, img)
		if tb == nil || len(tb.Settings) != 4 {
			t.Fatalf("%s: tabella %v", id, tb)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			for _, f := range d.Enc.Fields {
				off := int(f[0].(float64))
				if off >= atOffSettings && off < atOffSettings+0x640 {
					t.Fatalf("%s: la voce %s sta nelle impostazioni generali (0x%X)", id, d.Key, off)
				}
			}
		}
		// la potenza «turbo» della radio si legge «alta» e resta turbo se il
		// canale viene riscritto senza cambiare livello
		c := &Chan{Rx: 145500000, Tx: 145500000, Name: "PROVA", Power: 0}
		if err := m.Fam.Set(m, img, 0, c); err != nil {
			t.Fatal(err)
		}
		rec := img[atRegions[1].off:]
		rec[8] |= 3 << 2
		g := m.Fam.Get(m, img, 0)
		if g == nil || g.Power != 0 {
			t.Fatalf("%s: turbo letta %v", id, g)
		}
		g.Name = "ALTRO"
		if err := m.Fam.Set(m, img, 0, g); err != nil {
			t.Fatal(err)
		}
		if rec[8]>>2&3 != 3 {
			t.Fatalf("%s: la potenza turbo è stata cambiata (%d)", id, rec[8]>>2&3)
		}
		g.Power = 2
		if err := m.Fam.Set(m, img, 0, g); err != nil {
			t.Fatal(err)
		}
		if rec[8]>>2&3 != 0 {
			t.Fatalf("%s: potenza bassa scritta %d", id, rec[8]>>2&3)
		}
	}
}

// ---- confronto con qdmr (programma dmrconf, variabile QDMR_DMRCONF)

type qdElem struct {
	addr uint32
	data []byte
}

// file DFU di dmrconf: «DfuSe», un bersaglio, elementi (indirizzo, lunghezza, dati)
func qdDfuRead(t *testing.T, path string) []qdElem {
	d, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(d) < 11+274+16 || string(d[:5]) != "DfuSe" || string(d[11:17]) != "Target" {
		t.Fatal("file DFU non riconosciuto")
	}
	n := int(binary.LittleEndian.Uint32(d[11+270:]))
	p := 11 + 274
	var out []qdElem
	for i := 0; i < n; i++ {
		a, s := binary.LittleEndian.Uint32(d[p:]), int(binary.LittleEndian.Uint32(d[p+4:]))
		out = append(out, qdElem{a, d[p+8 : p+8+s]})
		p += 8 + s
	}
	return out
}

func qdDfuWrite(t *testing.T, path string, els []qdElem) {
	var body bytes.Buffer
	for _, e := range els {
		var h [8]byte
		binary.LittleEndian.PutUint32(h[:], e.addr)
		binary.LittleEndian.PutUint32(h[4:], uint32(len(e.data)))
		body.Write(h[:])
		body.Write(e.data)
	}
	tg := make([]byte, 274)
	copy(tg, "Target")
	tg[6] = 1
	binary.LittleEndian.PutUint32(tg[7:], 1)
	binary.LittleEndian.PutUint32(tg[266:], uint32(body.Len()))
	binary.LittleEndian.PutUint32(tg[270:], uint32(len(els)))
	var f bytes.Buffer
	f.WriteString("DfuSe")
	f.WriteByte(1)
	var sz [4]byte
	binary.LittleEndian.PutUint32(sz[:], uint32(11+274+body.Len()))
	f.Write(sz[:])
	f.WriteByte(1)
	f.Write(tg)
	f.Write(body.Bytes())
	// coda DFU: versione, prodotto, venditore, 1A 01, «UFD», 16, CRC
	suf := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x1A, 0x01, 'U', 'F', 'D', 16}
	f.Write(suf)
	crc := uint32(0xFFFFFFFF)
	for _, b := range f.Bytes() {
		crc ^= uint32(b)
		for k := 0; k < 8; k++ {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0xEDB88320
			} else {
				crc >>= 1
			}
		}
	}
	binary.LittleEndian.PutUint32(sz[:], crc)
	f.Write(sz[:])
	if err := os.WriteFile(path, f.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// posizione nell'immagine di un indirizzo della radio (-1 = fuori dalle aree)
func qdOff(addr uint32) int {
	for _, r := range atRegions {
		if addr >= r.addr && addr < r.addr+uint32(r.size) {
			return r.off + int(addr-r.addr)
		}
	}
	return -1
}

type qdChan struct {
	kind, name, bw, power, rxTone, txTone string
	rx, tx                                float64
	rxOnly                                bool
}

var qdKV = regexp.MustCompile(`^      ([A-Za-z]+): (.*)$`)

// canali e zone del file YAML scritto da dmrconf. Sulle AnyTone qdmr scrive
// le liste A e B di ogni sua zona come due zone della radio, una dopo l'altra:
// qui tornano in quell'ordine (A1, B1, A2, B2…)
func qdYaml(t *testing.T, path string) ([]qdChan, [][]int) {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var chans []qdChan
	var zones [][]int
	sec := ""
	var cur *qdChan
	for _, l := range strings.Split(string(b), "\n") {
		if len(l) > 0 && l[0] != ' ' && l[0] != '-' {
			sec, cur = strings.TrimSuffix(l, ":"), nil
			continue
		}
		switch sec {
		case "channels":
			if l == "  - dmr:" || l == "  - digital:" || l == "  - analog:" || l == "  - fm:" {
				kind := "dmr" // i nomi cambiano con la versione di qdmr
				if l == "  - analog:" || l == "  - fm:" {
					kind = "analog"
				}
				chans = append(chans, qdChan{kind: kind})
				cur = &chans[len(chans)-1]
				continue
			}
			m := qdKV.FindStringSubmatch(l)
			if m == nil || cur == nil {
				continue
			}
			switch m[1] {
			case "name":
				cur.name = m[2]
			case "rxFrequency":
				cur.rx, _ = strconv.ParseFloat(m[2], 64)
			case "txFrequency":
				cur.tx, _ = strconv.ParseFloat(m[2], 64)
			case "rxOnly":
				cur.rxOnly = m[2] == "true"
			case "bandwidth":
				cur.bw = m[2]
			case "power":
				cur.power = m[2]
			case "rxTone":
				cur.rxTone = m[2]
			case "txTone":
				cur.txTone = m[2]
			}
		case "zones":
			if s := strings.TrimSpace(l); strings.HasPrefix(s, "A: [") || strings.HasPrefix(s, "B: [") {
				var z []int
				for _, f := range strings.Split(strings.Trim(s[3:], "[]"), ",") {
					n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(f), "ch"))
					if err != nil {
						t.Fatalf("zona non capita: %q", l)
					}
					z = append(z, n)
				}
				zones = append(zones, z)
			}
		}
	}
	return chans, zones
}

// tono di dmrconf («{ctcss: 88.5}», «{dcs: 23}», «{dcs: -754}») nella forma del programma
func qdTone(s string) string {
	s = strings.Trim(s, "{} ")
	k, v, _ := strings.Cut(s, ": ")
	switch k {
	case "ctcss":
		f, _ := strconv.ParseFloat(v, 64)
		return atToneGet(true, false, byte(atCTCSSIdx(int(math.Round(f*10)))), 0, 0)
	case "dcs":
		n, _ := strconv.Atoi(v)
		inv := n < 0
		if inv {
			n = -n
		}
		o, _ := strconv.ParseUint(strconv.Itoa(n), 8, 16)
		if inv {
			o += 512
		}
		return atToneGet(false, true, 0, uint16(o), 0)
	}
	return ""
}

func qdCompare(t *testing.T, what string, m *genModel, img []byte, chans []qdChan) {
	t.Helper()
	for i := 0; i < m.Slots; i++ {
		c := m.Fam.Get(m, img, i)
		if i >= len(chans) {
			if c != nil {
				t.Fatalf("%s: canale %d presente qui e non in qdmr", what, i+1)
			}
			continue
		}
		q := chans[i]
		if c == nil {
			t.Fatalf("%s: canale %d (%s) assente qui", what, i+1, q.name)
		}
		pw := map[string]int{"Max": 0, "High": 0, "Mid": 1, "Low": 2}[q.power]
		tx := int64(math.Round(q.tx * 1e6))
		if q.rxOnly {
			tx = int64(math.Round(q.rx * 1e6))
		}
		got := fmt.Sprintf("%s|%d|%d|%v|%v|%d|%v|%s|%s", c.Name, c.Rx, c.Tx, c.TxOff, c.Dig, c.Power, c.Narrow, c.RxTone, c.TxTone)
		want := fmt.Sprintf("%s|%d|%d|%v|%v|%d|%v|%s|%s", q.name, int64(math.Round(q.rx*1e6)), tx, q.rxOnly, q.kind == "dmr", pw,
			q.kind == "analog" && q.bw == "Narrow" || q.kind == "dmr" && c.Narrow, qdTone(q.rxTone), qdTone(q.txTone))
		if got != want {
			t.Fatalf("%s: canale %d\n qui  %s\n qdmr %s", what, i+1, got, want)
		}
	}
}

const qd578Yaml = `---
version: 0.9.0
settings:
  introLine1: IU0VYT
  introLine2: FLASH
  micLevel: 3
  speech: false
  power: High
  squelch: 1
  vox: 0
  tot: 0
  defaultID: id1
radioIDs:
  - dmr: {id: id1, name: PROVA, number: 2220001}
contacts:
  - dmr: {id: cont1, name: Local, ring: false, type: GroupCall, number: 9}
  - dmr: {id: cont4, name: Italia, ring: false, type: GroupCall, number: 222}
groupLists:
  - {id: grp1, name: Local, contacts: [cont1]}
  - {id: grp2, name: Italia, contacts: [cont4]}
channels:
  - dmr:
      id: ch1
      name: DMR UNO
      rxFrequency: 439.5625
      txFrequency: 431.9625
      rxOnly: false
      admit: Always
      colorCode: 1
      timeSlot: TS2
      groupList: grp1
      contact: cont1
      power: High
      timeout: 0
      vox: 0
  - dmr:
      id: ch2
      name: DMR DUE
      rxFrequency: 430.9125
      txFrequency: 435.9125
      rxOnly: false
      admit: Always
      colorCode: 3
      timeSlot: TS1
      groupList: grp2
      contact: cont4
      power: Low
      timeout: 0
      vox: 0
  - analog:
      id: ch3
      name: R0 STRETTO
      rxFrequency: 145.6000
      txFrequency: 145.0000
      rxOnly: false
      admit: Always
      bandwidth: Narrow
      power: Mid
      timeout: 0
      vox: 0
      squelch: 1
      txTone: {ctcss: 88.5}
  - analog:
      id: ch4
      name: RU DCS
      rxFrequency: 430.1250
      txFrequency: 431.7250
      rxOnly: false
      admit: Always
      bandwidth: Wide
      power: High
      timeout: 0
      vox: 0
      squelch: 1
      rxTone: {dcs: 23}
      txTone: {dcs: -23}
  - analog:
      id: ch5
      name: SOLO RX
      rxFrequency: 162.5500
      txFrequency: 162.5500
      rxOnly: true
      admit: Always
      bandwidth: Wide
      power: Max
      timeout: 0
      vox: 0
      squelch: 1
      rxTone: {ctcss: 67.0}
scanLists:
  - id: scan1
    name: LISTA
    channels: [ch1, ch2, ch3]
zones:
  - id: zone1
    name: Casa
    A: [ch1, ch2, ch4]
    B: [ch3]
  - id: zone2
    name: Analogici
    A: [ch3, ch4, ch5]
    B: [ch1]
...
`

// TestAnytone578Qdmr486: qdmr scrive un codeplug per la AT-D578UV, qui si
// leggono canali e zone e devono essere quelli che legge qdmr; poi qui si
// modifica (canale cambiato, canale nuovo, canale cancellato) e qdmr deve
// rileggere gli stessi canali e le stesse zone dal file riscritto.
func TestAnytone578Qdmr486(t *testing.T) {
	bin := os.Getenv("QDMR_DMRCONF")
	if bin == "" {
		t.Skip("QDMR_DMRCONF non impostato")
	}
	m := genByID["at-d578uv"]
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("dmrconf %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "in.yaml"), []byte(qd578Yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	run("encode", "-y", "-R", "d578uv", "in.yaml", "a.dfu")
	run("decode", "-R", "d578uv", "a.dfu", "a.yaml")
	els := qdDfuRead(t, filepath.Join(dir, "a.dfu"))
	img := atSynthImage(m)
	for k := range img[atRegions[1].off:] { // tutto vuoto tranne il nome del modello
		img[atRegions[1].off+k] = 0xFF
	}
	mapped := 0
	for _, e := range els {
		if o := qdOff(e.addr); o >= 0 && qdOff(e.addr+uint32(len(e.data))-1) == o+len(e.data)-1 {
			copy(img[o:], e.data)
			mapped++
		}
	}
	if mapped < 20 {
		t.Fatalf("solo %d elementi del file di qdmr cadono nelle aree dell'immagine", mapped)
	}
	chans, zones := qdYaml(t, filepath.Join(dir, "a.yaml"))
	if len(chans) != 5 || len(zones) != 4 {
		t.Fatalf("letti da qdmr %d canali e %d zone", len(chans), len(zones))
	}
	// 1) lettura
	qdCompare(t, "lettura", m, img, chans)
	for z, want := range zones {
		var got []int // qui i canali contano da 0
		for _, n := range atList(atZoneList(img, z)) {
			got = append(got, int(n)+1)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("zona %d: qui %v, qdmr %v", z+1, got, want)
		}
	}
	// 2) modifiche fatte qui
	c := m.Fam.Get(m, img, 2)
	c.Name, c.Rx, c.Tx, c.Narrow, c.Power, c.TxTone, c.RxTone = "R1 NUOVO", 145625000, 145025000, false, 2, m.Fam.Get(m, img, 4).RxTone, ""
	if err := m.Fam.Set(m, img, 2, c); err != nil {
		t.Fatal(err)
	}
	nu := &Chan{Rx: 433500000, Tx: 433500000, Name: "DIRETTA", Power: 1, Narrow: true}
	if err := m.Fam.Set(m, img, 5, nu); err != nil {
		t.Fatal(err)
	}
	if err := m.Fam.Set(m, img, 1, nil); err != nil {
		t.Fatal(err)
	}
	// file per qdmr: gli stessi elementi con il contenuto dell'immagine, più i
	// canali per intero (il canale nuovo non aveva un elemento)
	var out []qdElem
	chAt := atRegions[1]
	out = append(out, qdElem{chAt.addr, append([]byte(nil), img[chAt.off:chAt.off+0x200]...)})
	for _, e := range els {
		if e.addr >= chAt.addr && e.addr < chAt.addr+0x200 {
			continue
		}
		d := append([]byte(nil), e.data...)
		if o := qdOff(e.addr); o >= 0 && qdOff(e.addr+uint32(len(d))-1) == o+len(d)-1 {
			copy(d, img[o:o+len(d)])
		}
		out = append(out, qdElem{e.addr, d})
	}
	qdDfuWrite(t, filepath.Join(dir, "b.dfu"), out)
	run("decode", "-R", "d578uv", "b.dfu", "b.yaml")
	chans2, zones2 := qdYaml(t, filepath.Join(dir, "b.yaml"))
	// qdmr numera i canali di seguito: il 2 è stato cancellato
	var here []int
	for i := 0; i < m.Slots; i++ {
		if m.Fam.Get(m, img, i) != nil {
			here = append(here, i)
		}
	}
	if len(here) != 5 || len(chans2) != 5 {
		t.Fatalf("dopo le modifiche: qui %d canali, qdmr %d", len(here), len(chans2))
	}
	for k, i := range here {
		cc := m.Fam.Get(m, img, i)
		q := chans2[k]
		if cc.Name != q.name || cc.Rx != int64(math.Round(q.rx*1e6)) || cc.Dig != (q.kind == "dmr") {
			t.Fatalf("dopo le modifiche, canale %d: qui %s %d, qdmr %s %v", i+1, cc.Name, cc.Rx, q.name, q.rx)
		}
		if !cc.Dig {
			pw := map[string]int{"Max": 0, "High": 0, "Mid": 1, "Low": 2}[q.power]
			if cc.Power != pw || cc.Narrow != (q.bw == "Narrow") || cc.RxTone != qdTone(q.rxTone) || cc.TxTone != qdTone(q.txTone) ||
				(!cc.TxOff && cc.Tx != int64(math.Round(q.tx*1e6))) {
				t.Fatalf("dopo le modifiche, canale %d (%s): qui %+v, qdmr %+v", i+1, cc.Name, *cc, q)
			}
		}
	}
	// zone: qdmr dà i canali per posizione fra quelli presenti (ch1, ch2…)
	pos := map[int]int{}
	for k, i := range here {
		pos[i+1] = k + 1
	}
	for z := range zones2 {
		var want []int
		for _, n := range atList(atZoneList(img, z)) {
			want = append(want, pos[int(n)+1])
		}
		if fmt.Sprint(want) != fmt.Sprint(zones2[z]) {
			t.Fatalf("dopo le modifiche, zona %d: qui %v, qdmr %v", z+1, want, zones2[z])
		}
	}
	// il canale nuovo è entrato in una zona, quello cancellato è uscito
	in := false
	for z := 0; z < 4; z++ {
		for _, n := range atList(atZoneList(img, z)) {
			if n == 1 {
				t.Fatal("il canale cancellato è ancora in una zona")
			}
			in = in || n == 5
		}
	}
	if !in {
		t.Fatal("il canale nuovo non è in nessuna zona")
	}
}
