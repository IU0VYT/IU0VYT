//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.82: famiglia TYT MD-380. Confronto con dmrconfig (programma libero che
// gestisce le stesse radio), eseguito sulla stessa memoria:
//   DMRCONFIG=…/dmrconfig-tcp DMRCONFIG_EX=…/dmrconfig/examples
// 1) memoria di prova creata da dmrconfig con un suo file di esempio; un canale
//    cancellato qui è uguale byte per byte a uno vuoto di dmrconfig;
// 2) lettura: stessi canali;
// 3) modifiche fatte qui: dmrconfig rilegge i canali come sono stati scritti e,
//    ripartendo dalla memoria di prova con la sua stessa descrizione della
//    memoria modificata, ricostruisce una memoria identica (tranne la data);
// 4) protocollo DFU: lettura e scrittura di dmrconfig con la radio simulata
//    uguali a quelle di questo programma.

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestMD380Modelli482(t *testing.T) {
	ids := map[string]string{"tyt-md380": "DR780", "tyt-md390": "MD390", "zt-d900": "ZD3688", "zt-dp880": "TP660", "rtl-rt27d": "ZN><:"}
	for id, ident := range ids {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s non registrato", id)
		}
		f, ok := m.Fam.(md380Fam)
		if !ok || m.Opt.(*tytOpt).ident != ident || m.Slots != 1000 || m.Conn != "dfu" || !identCanMatch(m) {
			t.Errorf("%s: registrazione sbagliata", id)
		}
		img := f.blankImg(m)
		if !f.Match(m, img) || f.Match(m, img[:tytMemSize/4-1]) || f.Match(m, make([]byte, tytMemSize)) {
			t.Errorf("%s: riconoscimento dell'immagine", id)
		}
		for i := 0; i < m.Slots; i += 333 {
			if f.Get(m, img, i) != nil {
				t.Errorf("%s: canale %d non vuoto nella memoria vuota", id, i+1)
			}
		}
	}
}

// senza dmrconfig: canali, zone, liste di scansione, limiti
func TestMD380Canali482(t *testing.T) {
	m := genByID["tyt-md380"]
	f := m.Fam.(md380Fam)
	img := f.blankImg(m)
	ref := append([]byte{}, img...)
	chs := map[int]*Chan{
		0:   {Rx: 433450000, Tx: 433450000, Name: "Simplex", TxTone: "88.5", RxTone: "D023N", Power: 0},
		1:   {Rx: 430100000, Tx: 435100000, Name: "Ponte DMR", Dig: true, Narrow: true, Power: 2, CC: "1", Slot: 1}, // 4.103: un canale DMR nuovo nasce con codice colore 1 e slot 1
		16:  {Rx: 145500000, Tx: 145500000, Name: "Solo ascolto", TxOff: true, Narrow: true, Power: 0},
		999: {Rx: 446006250, Tx: 446006250, Name: "PMR 1 sedici car", Narrow: true, Power: 2},
	}
	for i, c := range chs {
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatal(i, err)
		}
		if back := f.Get(m, img, i); back == nil || *back != *c {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i+1, back, c)
		}
	}
	// potenza: bit 5 del byte 4; solo ricezione: bit 1 del byte 1; modo e banda nel byte 0
	if r := md380Rec(img, 0); r[4]&0x20 == 0 || r[0]&0x0F != 0x09 || r[1]&2 != 0 {
		t.Errorf("canale 1: % X", r[:8])
	}
	if r := md380Rec(img, 1); r[4]&0x20 != 0 || r[0]&0x0F != 0x02 {
		t.Errorf("canale 2: % X", r[:8])
	}
	if r := md380Rec(img, 16); r[1]&2 == 0 {
		t.Errorf("canale 17: % X", r[:8])
	}
	// i quattro canali nuovi sono finiti nella prima zona nuova
	if !tytZoneValid(img, 0) || tytStr(tytZone(img, 0), 16) != "Zone 1" || len(md380ZoneList(img, 0).get()) != 4 {
		t.Errorf("zona dei canali nuovi: %q %v", tytStr(tytZone(img, 0), 16), md380ZoneList(img, 0).get())
	}
	// una zona tiene 16 canali: il diciassettesimo apre la seconda
	for i := 100; i < 113; i++ {
		if err := f.Set(m, img, i, &Chan{Rx: 433500000, Tx: 433500000, Name: "X"}); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := md380ZoneList(img, 0).get(), md380ZoneList(img, 1).get(); len(a) != 16 || len(b) != 1 || b[0] != 113 {
		t.Errorf("zone piene: %v %v", a, b)
	}
	// cancellazione: record come quello vuoto, canale tolto dalla zona e da una lista di scansione
	sl := tytScan(img, 0)
	tytPutStr(sl, 16, "Lista")
	(tytList{sl[42:104]}).put([]uint16{1, 2, 17})
	sl[32], sl[33] = 2, 0 // canale prioritario 1 = canale 2
	if err := f.Set(m, img, 1, nil); err != nil || f.Get(m, img, 1) != nil {
		t.Fatal("cancellazione", err)
	}
	if !bytes.Equal(md380Rec(img, 1), md380Rec(ref, 1)) {
		t.Errorf("record cancellato diverso da quello vuoto: % X", md380Rec(img, 1)[:32])
	}
	for _, v := range md380ZoneList(img, 0).get() {
		if v == 2 {
			t.Error("canale cancellato ancora nella zona")
		}
	}
	if got := (tytList{sl[42:104]}).get(); len(got) != 2 || got[0] != 1 || got[1] != 17 || sl[32] != 0xFF || sl[33] != 0xFF {
		t.Errorf("lista di scansione dopo la cancellazione: %v % X", got, sl[32:38])
	}
	// un canale esistente modificato conserva le sue impostazioni DMR
	r := md380Rec(img, 999)
	r[0] = r[0]&^3 | 2
	r[1] = 2<<2 | 7<<4 // slot 2, color code 7
	r[6], r[12] = 5, 3 // contatto 5, lista dei gruppi 3
	c := f.Get(m, img, 999)
	c.Name, c.Power = "Altro nome", 0
	if err := f.Set(m, img, 999, c); err != nil {
		t.Fatal(err)
	}
	if r[1] != 2<<2|7<<4 || r[6] != 5 || r[12] != 3 || r[4]&0x20 == 0 {
		t.Errorf("impostazioni DMR cambiate: % X", r[:16])
	}
	// da DMR ad analogico: color code 1, slot 1, niente contatto né gruppi
	c.Dig, c.TxTone = false, "100.0"
	if err := f.Set(m, img, 999, c); err != nil {
		t.Fatal(err)
	}
	if r[1]&0xFC != 1<<2|1<<4 || r[6] != 0 || r[12] != 0 || r[0]&3 != 1 {
		t.Errorf("da DMR ad analogico: % X", r[:16])
	}
	// errori
	if err := f.Set(m, img, 1000, &Chan{Rx: 433000000, Tx: 433000000}); err == nil {
		t.Error("accettato il canale 1001")
	}
	if err := f.Set(m, img[:100], 0, &Chan{Rx: 433000000, Tx: 433000000}); err == nil {
		t.Error("accettata un'immagine corta")
	}
	// fuori da canali, zone e liste non cambia niente
	for a := range img {
		in := a >= md380ChOff && a < md380ChOff+md380NCh*64 || a >= tytZoneOff && a < tytZoneOff+tytNZones*64 || a >= tytScanOff && a < tytScanOff+tytNScan*tytScanSize
		if !in && img[a] != ref[a] {
			t.Fatalf("byte 0x%05X cambiato", a)
		}
	}
}

func TestMD380Dmrconfig482(t *testing.T) {
	bin, ex := os.Getenv("DMRCONFIG"), os.Getenv("DMRCONFIG_EX")
	if bin == "" || ex == "" {
		t.Skip("DMRCONFIG o DMRCONFIG_EX non impostati")
	}
	m := genByID["tyt-md380"]
	f := m.Fam.(md380Fam)
	dir := t.TempDir()
	run := func(env []string, args ...string) string {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)
		var out, msg bytes.Buffer // la descrizione esce su stdout, i messaggi su stderr
		cmd.Stdout, cmd.Stderr = &out, &msg
		if err := cmd.Run(); err != nil {
			t.Fatalf("dmrconfig %v: %v\n%s", args, err, msg.String())
		}
		return out.String()
	}
	load := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	save := func(name string, b []byte) { _ = os.WriteFile(filepath.Join(dir, name), b, 0o644) }
	// la data dell'ultima programmazione cambia a ogni scrittura di dmrconfig
	same := func(a, b []byte) bool {
		return len(a) == len(b) && bytes.Equal(a[:0x2001], b[:0x2001]) && bytes.Equal(a[0x200C:], b[0x200C:])
	}
	// 1) memoria di prova
	save("blank.img", bytes.Repeat([]byte{0xFF}, md380MemSize))
	run(nil, "-c", "blank.img", filepath.Join(ex, "md380-generic-norcal-uhf-20161103b.conf"))
	base := load("device.img")
	if len(base) != md380MemSize {
		t.Fatalf("memoria di prova di %d byte", len(base))
	}
	save("base.img", base)
	empty := -1
	for i := 0; i < m.Slots; i++ {
		if !md380Valid(base, i) && base[md380ChOff+i*64+19] == 0x40 {
			empty = i
			break
		}
	}
	if empty < 0 {
		t.Fatal("nessun canale vuoto di dmrconfig nella memoria di prova")
	}
	mine := make([]byte, 64)
	md380Erase(mine)
	if !bytes.Equal(mine, md380Rec(base, empty)) {
		t.Fatalf("canale vuoto: qui % X, dmrconfig % X", mine[:32], md380Rec(base, empty)[:32])
	}
	// 2) lettura
	tone := func(s string) string {
		if s == "-" {
			return ""
		}
		if strings.HasPrefix(s, "D") {
			return s
		}
		v, _ := strconv.ParseFloat(s, 64)
		return fmtTone(int(v*10 + 0.5))
	}
	check := func(img []byte, conf string) int {
		rows := rdtyDmrconfigChans(conf)
		n := 0
		for i := 0; i < m.Slots; i++ {
			c := f.Get(m, img, i)
			r, ok := rows[i+1]
			if (c != nil) != ok {
				t.Fatalf("canale %d: qui %v, dmrconfig %v", i+1, c, r)
			}
			if c == nil {
				continue
			}
			n++
			rx, _ := strconv.ParseFloat(r[2], 64)
			name := strings.ReplaceAll(r[1], "_", " ")
			pw := map[string]int{"High": 0, "Low": 2}[r[4]]
			if int64(rx*1e6+0.5) != c.Rx || name != c.Name || pw != c.Power || (r[0] == "Digital") != c.Dig || (r[7] == "+") != c.TxOff {
				t.Errorf("canale %d: dmrconfig %v, qui %+v", i+1, r, c)
			}
			// trasmissione: frequenza o scostamento («+5», «-0.6», «+0»)
			tx := c.Rx
			if s := r[3]; strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
				d, _ := strconv.ParseFloat(s, 64)
				tx = c.Rx + int64(d*1e6+0.5*float64(map[bool]int{true: 1, false: -1}[d >= 0]))
			} else {
				v, _ := strconv.ParseFloat(s, 64)
				tx = int64(v*1e6 + 0.5)
			}
			if tx != c.Tx {
				t.Errorf("canale %d: trasmissione dmrconfig %s, qui %d", i+1, r[3], c.Tx)
			}
			if r[0] == "Analog" && (tone(r[10]) != c.RxTone || tone(r[11]) != c.TxTone || (r[12] == "12.5") != c.Narrow) {
				t.Errorf("canale %d (analogico): dmrconfig %v, qui %+v", i+1, r, c)
			}
		}
		return n
	}
	n := check(base, run(nil, "base.img"))
	if n < 10 {
		t.Fatalf("solo %d canali nella memoria di prova", n)
	}
	// 3) modifiche: una cancellazione di un canale in una zona, un canale
	// analogico e uno DMR modificati (anche nel modo), canali nuovi
	mod := append([]byte{}, base...)
	inZone, ana, dig := -1, -1, -1
	for z := 0; z < tytNZones && inZone < 0; z++ {
		if tytZoneValid(base, z) {
			if v := md380ZoneList(base, z).get(); len(v) > 1 {
				inZone = int(v[1]) - 1
			}
		}
	}
	free := []int{}
	for i := 0; i < m.Slots; i++ {
		c := f.Get(m, base, i)
		switch {
		case c == nil && len(free) < 3 && i > 10:
			free = append(free, i)
		case c != nil && i != inZone && !c.Dig && ana < 0:
			ana = i
		case c != nil && i != inZone && c.Dig && dig < 0:
			dig = i
		}
	}
	if inZone < 0 || ana < 0 || dig < 0 || len(free) < 3 {
		t.Fatalf("memoria di prova inadatta: %d %d %d %v", inZone, ana, dig, free)
	}
	edits := map[int]*Chan{
		inZone:  nil,
		ana:     {Rx: 433450000, Tx: 433450000, Name: "Analogico", TxTone: "88.5", RxTone: "D023N", Power: 2},
		dig:     {Rx: 145600000, Tx: 145000000, Name: "Ora analogico", TxTone: "D754I", Narrow: true, Power: 0},
		free[0]: {Rx: 439987500, Tx: 430587500, Name: "Nuovo DMR", Dig: true, Narrow: true, Power: 0, CC: "1", Slot: 1}, // 4.103: come nasce un canale DMR nuovo
		free[1]: {Rx: 446006250, Tx: 446006250, Name: "Nuovo PMR", Narrow: true, TxTone: "67.0", RxTone: "67.0", Power: 2},
		free[2]: {Rx: 162550000, Tx: 162550000, Name: "Solo ascolto", TxOff: true, Power: 0},
	}
	// 4.103: codice colore, slot e contatto di un canale DMR che resta DMR (un
	// contatto che la memoria di prova ha già: dmrconfig qui non riscrive i contatti)
	dig2, ctext := -1, ""
	for k := 0; k < tytContMD.n && ctext == ""; k++ {
		ctext = tytContText(tytContMD.rec(base, k))
	}
	for i := 0; i < m.Slots && dig2 < 0; i++ {
		if c := f.Get(m, base, i); c != nil && c.Dig && i != dig && i != ana && i != inZone {
			dig2 = i
		}
	}
	if dig2 < 0 || ctext == "" {
		t.Fatalf("memoria di prova inadatta per i dati DMR: %d %q", dig2, ctext)
	}
	c2 := f.Get(m, base, dig2)
	c2.CC, c2.Slot, c2.Contact = "9", 3-c2.Slot, ctext
	if c2.Slot < 1 || c2.Slot > 2 {
		c2.Slot = 2
	}
	edits[dig2] = c2
	// in ordine di canale: i canali nuovi entrano nelle zone nell'ordine in cui
	// si scrivono, e dmrconfig descrive una zona con i canali in fila
	order := []int{}
	for i := range edits {
		order = append(order, i)
	}
	sort.Ints(order)
	for _, i := range order {
		c := edits[i]
		if err := f.Set(m, mod, i, c); err != nil {
			t.Fatal(i, err)
		}
		back := f.Get(m, mod, i)
		if back != nil && c != nil {
			c.Scan = back.Scan // la lista di scansione di un canale esistente resta la sua
		}
		if (c == nil) != (back == nil) || (c != nil && *back != *c) {
			t.Fatalf("canale %d: riletto %+v, scritto %+v", i+1, back, c)
		}
	}
	// un canale analogico diventato DMR
	c := f.Get(m, mod, ana)
	c.Dig, c.TxTone, c.RxTone, c.Narrow = true, "", "", true
	if err := f.Set(m, mod, ana, c); err != nil {
		t.Fatal(err)
	}
	save("mod.img", mod)
	conf := run(nil, "mod.img")
	if n2 := check(mod, conf); n2 != n+2 {
		t.Errorf("canali dopo le modifiche: %d, attesi %d", n2, n+2)
	}
	// dmrconfig, dalla memoria di prova e dalla sua descrizione di quella
	// modificata, deve ricostruire la stessa memoria
	save("mod.conf", []byte(conf))
	run(nil, "-c", "base.img", "mod.conf")
	if again := load("device.img"); !same(again, mod) {
		t.Fatalf("memoria ricostruita da dmrconfig diversa: %s", diffRanges(again, mod))
	}
	// 4) protocollo DFU
	emu := genEmuFor(m, base)
	addr, stop := serveRawTCP(func(p Port) { _ = emu.serve(p) })
	run([]string{"DMRCONFIG_DFU=" + addr}, "-r")
	stop()
	read := load("device.img")
	old := openPortFunc
	defer func() { openPortFunc = old }()
	var cur genEmu
	openPortFunc = func(string, int) (Port, error) {
		a, b := newPipe()
		go cur.serve(b)
		return a, nil
	}
	cur = genEmuFor(m, base)
	got, info, err := f.Download(context.Background(), m, "USB", noProg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read, got) || !bytes.Equal(got, base) || info != "DR780" {
		t.Fatalf("lettura di dmrconfig diversa (%q): %s", info, diffRanges(read, got))
	}
	eo := genEmuFor(m, md380SynthImage())
	addr, stop = serveRawTCP(func(p Port) { _ = eo.serve(p) })
	run([]string{"DMRCONFIG_DFU=" + addr}, "-w", "mod.img")
	stop()
	cur = genEmuFor(m, md380SynthImage())
	if _, err := f.Upload(context.Background(), m, "USB", mod, noProg); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(eo.image(), cur.image()) || !bytes.Equal(cur.image(), mod) {
		t.Fatalf("radio scritta da dmrconfig diversa: %s", diffRanges(eo.image(), cur.image()))
	}
	// una radio di un'altra famiglia (o con un altro nome) ferma tutto prima di leggere
	cur = genEmuFor(genByID["tyt-md390"], base)
	if _, _, err := f.Download(context.Background(), m, "USB", noProg); err == nil || !strings.Contains(err.Error(), "MD390") {
		t.Errorf("letta una MD-390 con la scheda MD-380: %v", err)
	}
	cur = genEmuFor(genByID["tyt-mduv380"], nil)
	if _, err := f.Upload(context.Background(), m, "USB", mod, noProg); err == nil {
		t.Error("scritta una MD-UV380 con la scheda MD-380")
	}
	t.Logf("%s: %d canali letti uguali a dmrconfig; %d modifiche rilette da dmrconfig e memoria ricostruita identica; lettura e scrittura DFU uguali", info, n, len(edits)+1)
}
