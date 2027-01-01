// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package main

// 4.103: Ailunce HD1 e HD2, zone (colonna «Zone») e impostazioni. Posizioni e
// valori attesi scritti a mano dalla scheda dei fatti.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"
)

// hd1TestZone: canali (da 0) della zona z (da 0) letti direttamente dalla pagina 2200
func hd1TestZone(o *hd1Opt, img []byte, z int) (count int, list []int, name string) {
	r := img[o.bulkAt(0x2200)+z*0x91:][:0x91]
	for k := 0; k < 64; k++ {
		if v := binary.LittleEndian.Uint16(r[1+2*k:]); v != 0xFFFF {
			list = append(list, int(v))
		}
	}
	return int(r[0]), list, string(bytes.TrimRight(r[0x81:0x91], "\x00"))
}

func TestHd1Zone4103(t *testing.T) {
	for _, id := range []string{"rt-hd1", "rt-hd2"} {
		m := genByID[id]
		o := hd1o(m)
		e := newHd1Emu()
		if id == "rt-hd2" {
			e = newHd2Emu()
		}
		img := e.image()
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		// lettura: zona 1 = canali 1, 3, 10; zona 2 = canali 3 e 3000
		// (nella HD2 simulata il canale 3 è anche nell'ultima zona, la 256)
		three := "1,2"
		if id == "rt-hd2" {
			three = "1,2,256"
		}
		for i, want := range map[int]string{0: "1", 1: "", 2: three, 9: "1", 2999: "2"} {
			if c := get(i); c == nil || c.Banks != want {
				t.Fatalf("%s canale %d: zone %+v, attese «%s»", id, i+1, c, want)
			}
		}
		if n := modelChanBanks(m); n != o.zones || (id == "rt-hd1" && n != 250) || (id == "rt-hd2" && n != 256) {
			t.Fatalf("%s: %d zone", id, n)
		}
		if d := m.def(); !d.BanksZones || d.ChanBanks != o.zones {
			t.Fatalf("%s: scheda senza la colonna delle zone: %+v", id, d)
		}
		// un canale riscritto com'è non cambia niente
		before := append([]byte{}, img...)
		for _, i := range []int{0, 1, 2, 9, 2999} {
			if err := m.Fam.Set(m, img, i, get(i)); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: riscrivere i canali com'erano ha cambiato la memoria", id)
		}
		// il canale 2 entra nella zona 2 (in coda) e nella zona 7, che non c'era
		c := get(1)
		c.Banks = "7, 2"
		if err := m.Fam.Set(m, img, 1, c); err != nil {
			t.Fatal(err)
		}
		if got := get(1).Banks; got != "2,7" {
			t.Fatalf("%s: zone del canale 2 = «%s»", id, got)
		}
		if n, l, name := hd1TestZone(o, img, 1); n != 3 || len(l) != 3 || l[0] != 2 || l[1] != 2999 || l[2] != 1 || name != "Zona 2" {
			t.Fatalf("%s zona 2: %d %v «%s»", id, n, l, name)
		}
		if n, l, name := hd1TestZone(o, img, 6); n != 1 || len(l) != 1 || l[0] != 1 || name != "Zone 7" {
			t.Fatalf("%s zona 7: %d %v «%s»", id, n, l, name)
		}
		// il canale 3 esce dalla zona 1 e resta nella 2: la zona 1 si accorcia in fila
		c = get(2)
		c.Banks = "2"
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		if n, l, _ := hd1TestZone(o, img, 0); n != 2 || len(l) != 2 || l[0] != 0 || l[1] != 9 {
			t.Fatalf("%s zona 1 dopo l'uscita: %d %v", id, n, l)
		}
		r := img[o.bulkAt(0x2200):][:0x91]
		if binary.LittleEndian.Uint16(r[1+2*2:]) != 0xFFFF {
			t.Fatalf("%s: la posizione liberata non è tornata a FFFF", id)
		}
		// zone non valide: errore e memoria intatta
		before = append([]byte{}, img...)
		for _, bad := range []string{"0", "1,x", "999", "-1"} {
			c = get(0)
			c.Banks = bad
			c.Name = "CAMBIATO"
			if err := m.Fam.Set(m, img, 0, c); err == nil || !strings.Contains(err.Error(), "zone non valide") {
				t.Fatalf("%s: zone «%s» accettate (%v)", id, bad, err)
			}
		}
		// ultima zona ammessa sì, quella dopo no
		c = get(0)
		c.Banks = hd1ZoneText([]int{o.zones + 1})
		if err := m.Fam.Set(m, img, 0, c); err == nil {
			t.Fatalf("%s: zona %d accettata", id, o.zones+1)
		}
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: un rifiuto ha cambiato la memoria", id)
		}
		c.Banks = hd1ZoneText([]int{1, o.zones})
		if err := m.Fam.Set(m, img, 0, c); err != nil || get(0).Banks != c.Banks {
			t.Fatalf("%s: ultima zona: %v «%s»", id, err, get(0).Banks)
		}
		// zona piena: 64 canali, il sessantacinquesimo è rifiutato senza cambiare niente
		for k := 0; k < 64; k++ {
			if err := m.Fam.Set(m, img, 100+k, &Chan{Name: "PIENA", Rx: 145500000, Tx: 145500000, Narrow: true, Banks: "20"}); err != nil {
				t.Fatal(err)
			}
		}
		if n, l, _ := hd1TestZone(o, img, 19); n != 64 || len(l) != 64 || l[0] != 100 || l[63] != 163 {
			t.Fatalf("%s zona 20: %d %v", id, n, l)
		}
		before = append([]byte{}, img...)
		err := m.Fam.Set(m, img, 200, &Chan{Name: "TROPPI", Rx: 145500000, Tx: 145500000, Narrow: true, Banks: "3,20"})
		if err == nil || !strings.Contains(err.Error(), "zona 20 è piena") || !bytes.Equal(before, img) {
			t.Fatalf("%s: zona piena: %v", id, err)
		}
		// un canale già nella zona piena si può modificare
		c = get(100)
		c.Name = "ANCORA"
		if err := m.Fam.Set(m, img, 100, c); err != nil || get(100).Name != "ANCORA" || get(100).Banks != "20" {
			t.Fatalf("%s: modifica nella zona piena: %v", id, err)
		}
		// cancellazione: il canale esce da tutte le zone
		if err := m.Fam.Set(m, img, 1, nil); err != nil {
			t.Fatal(err)
		}
		if n, l, _ := hd1TestZone(o, img, 6); n != 0 || len(l) != 0 {
			t.Fatalf("%s zona 7 dopo la cancellazione: %d %v", id, n, l)
		}
		if n, l, _ := hd1TestZone(o, img, 1); n != 2 || l[0] != 2 || l[1] != 2999 {
			t.Fatalf("%s zona 2 dopo la cancellazione: %d %v", id, n, l)
		}
		// senza zone: il canale esce da tutte
		c = get(2)
		c.Banks = ""
		if err := m.Fam.Set(m, img, 2, c); err != nil || get(2).Banks != "" {
			t.Fatalf("%s: canale senza zone: %v", id, err)
		}
		// solo le pagine delle zone e dei canali e le due tabelle di bit sono cambiate
		orig := e.image()
		lo, hi := o.bulkAt(hd1ChPage), o.bulkAt(hd1ZonePage)+o.zones*0x91
		for p := range img {
			if img[p] != orig[p] && !(p >= lo && p < hi) && !(p >= o.smallAt(0x2000) && p < o.smallAt(0x2000)+0x300) {
				t.Fatalf("%s: cambiato il byte %d fuori da canali, zone e tabelle di bit", id, p)
			}
		}
	}
}

// la scrittura dall'elenco dei canali (genWrite) porta le zone e il confronto finale le accetta
func TestHd1ZoneScrittura4103(t *testing.T) {
	m := genByID["rt-hd1"]
	img := newHd1Emu().image()
	chs := genChans(m, img)
	chs[50] = &Chan{Name: "R5 Monte", Rx: 145725000, Tx: 145125000, TxTone: "82.5", Narrow: true, Scan: true, Banks: "2;1"}
	chs[9].Banks = ""
	out, err := genWrite(m, img, chs, &Report{})
	if err != nil {
		t.Fatal(err)
	}
	if c := m.Fam.Get(m, out, 50); c == nil || c.Banks != "1,2" {
		t.Fatalf("ponte nelle zone: %+v", c)
	}
	if c := m.Fam.Get(m, out, 9); c == nil || c.Banks != "" {
		t.Fatalf("canale 10: %+v", c)
	}
	if _, l, _ := hd1TestZone(hd1O, out, 0); len(l) != 3 || l[0] != 0 || l[1] != 2 || l[2] != 50 {
		t.Fatalf("zona 1: %v", l)
	}
	// un ponte adattato da un'altra radio arriva senza zone
	n := genAdapt(&Chan{Name: "ALTRA", Rx: 145600000, Tx: 145000000, Narrow: true, Banks: "1,300", Raw: "zz"}, m, "prova", &Report{})
	if n == nil || n.Banks != "" {
		t.Fatalf("adattamento: %+v", n)
	}
}

func TestBanksList4103(t *testing.T) {
	for _, v := range []struct {
		in   string
		max  int
		want string
		ok   bool
	}{{"", 16, "", true}, {"3, 1;16 3", 16, "1,3,16", true}, {"17", 16, "", false}, {"250,33,1", 250, "1,33,250", true}, {"251", 250, "", false}, {"a", 250, "", false}, {"256", 256, "256", true}} {
		l, ok := banksList(v.in, v.max)
		if ok != v.ok || (ok && hd1ZoneText(l) != v.want) || banksSorted(v.in, v.max) != v.want {
			t.Errorf("«%s» su %d: %v %v «%s»", v.in, v.max, l, ok, banksSorted(v.in, v.max))
		}
		// con al massimo 32 banchi il risultato è quello di sempre
		if v.max <= 32 {
			if _, s, ok2 := banksParse(v.in, v.max); ok2 != ok || s != v.want {
				t.Errorf("«%s»: banksParse dà «%s» %v", v.in, s, ok2)
			}
		}
	}
}

func TestHd1Impostazioni4103(t *testing.T) {
	for _, id := range []string{"rt-hd1", "rt-hd2"} {
		m := genByID[id]
		o := hd1o(m)
		e := newHd1Emu()
		if id == "rt-hd2" {
			e = newHd2Emu()
		}
		// valori messi a mano nella radio simulata, alle posizioni della scheda
		binary.LittleEndian.PutUint32(e.small[0x4000:], 2221234)
		copy(e.small[0x4004:], "IU0AAA\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")
		e.small[0x2970] = 4
		e.small[0x2971] = 0xDF // bit 5 spento, gli altri accesi
		// 4.104: un terzo ID nella radio (il secondo resta libero, a FF)
		binary.LittleEndian.PutUint32(e.small[0x4000+40:], 2225555)
		copy(e.small[0x4004+40:], "CLUB\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")
		img := e.image()
		if !settingsAvailable(id) {
			t.Fatalf("%s: impostazioni non offerte", id)
		}
		tab := settingsFor(id, img)
		// 4 voci generali più il nome di ogni zona presente (2 nella HD1 simulata, 3 nella HD2)
		nz := 2
		if id == "rt-hd2" {
			nz = 3
		}
		// (4.104) e numero e nome di ogni altro ID presente: qui il terzo
		if tab == nil || len(tab.Settings) != 4+nz+2 {
			t.Fatalf("%s: tabella %+v", id, tab)
		}
		// niente impostazioni in una memoria non letta da una radio
		if settingsFor(id, m.Fam.(hd1Fam).blankImg(m)) != nil {
			t.Fatalf("%s: impostazioni offerte in una scheda nuova", id)
		}
		byKey := map[string]*setDef{}
		for k := range tab.Settings {
			byKey[tab.Settings[k].Key] = &tab.Settings[k]
		}
		// 4.104: il terzo ID si legge e si cambia al suo posto; il secondo, libero, non è offerto
		if byKey["radio_id_2"] != nil || byKey["radio_name_2"] != nil || byKey["radio_id_4"] != nil {
			t.Fatalf("%s: offerto un ID che la radio non ha", id)
		}
		id3 := o.smallAt(0x4000) + 40
		if got, err := readSetting(byKey["radio_id_3"], img); err != nil || got != "2225555" {
			t.Fatalf("%s: terzo ID «%s» (%v)", id, got, err)
		}
		if got, err := readSetting(byKey["radio_name_3"], img); err != nil || got != "CLUB" {
			t.Fatalf("%s: nome del terzo ID «%s» (%v)", id, got, err)
		}
		pre3 := append([]byte{}, img...)
		if err := writeSetting(byKey["radio_id_3"], img, "2226666"); err != nil {
			t.Fatal(err)
		}
		if err := writeSetting(byKey["radio_name_3"], img, "SEZIONE"); err != nil {
			t.Fatal(err)
		}
		if binary.LittleEndian.Uint32(img[id3:]) != 2226666 || !bytes.Equal(img[id3+4:id3+20], append([]byte("SEZIONE"), make([]byte, 9)...)) {
			t.Fatalf("%s: terzo ID scritto % X", id, img[id3:id3+20])
		}
		for p := range img {
			if img[p] != pre3[p] && !(p >= id3 && p < id3+20) {
				t.Fatalf("%s: il terzo ID ha cambiato il byte %d", id, p)
			}
		}
		if err := writeSetting(byKey["radio_id_3"], img, "16777216"); err == nil {
			t.Fatalf("%s: terzo ID fuori dai limiti accettato", id)
		}
		for key, want := range map[string]string{"radio_id": "2221234", "radio_name": "IU0AAA", "squelch": "4", "voice": "false"} {
			if got, err := readSetting(byKey[key], img); err != nil || got != want {
				t.Fatalf("%s %s: «%s» (%v), atteso «%s»", id, key, got, err, want)
			}
		}
		before := append([]byte{}, img...)
		for key, v := range map[string]string{"radio_id": "2229999", "radio_name": "IU0VYT Daniele", "squelch": "9", "voice": "true"} {
			if err := writeSetting(byKey[key], img, v); err != nil {
				t.Fatalf("%s %s: %v", id, key, err)
			}
		}
		ids, set := o.smallAt(0x4000), o.smallAt(0x2950)
		if binary.LittleEndian.Uint32(img[ids:]) != 2229999 || !bytes.Equal(img[ids+4:ids+20], append([]byte("IU0VYT Daniele"), 0, 0)) ||
			img[set+0x20] != 9 || img[set+0x21] != 0xFF {
			t.Fatalf("%s: byte scritti % X / % X", id, img[ids:ids+20], img[set+0x20:set+0x22])
		}
		for p := range img {
			if img[p] != before[p] && !(p >= ids && p < ids+20) && p != set+0x20 && p != set+0x21 {
				t.Fatalf("%s: cambiato il byte %d", id, p)
			}
		}
		for key, bad := range map[string]string{"radio_id": "16777216", "radio_name": "DICIASSETTE CARAT", "squelch": "10"} {
			if err := writeSetting(byKey[key], img, bad); err == nil {
				t.Fatalf("%s %s: «%s» accettato", id, key, bad)
			}
		}
		if err := writeSetting(byKey["radio_id"], img, "0"); err == nil {
			t.Fatalf("%s: ID 0 accettato", id)
		}
		if _, err := json.Marshal(tab); err != nil {
			t.Fatal(err)
		}
		// nomi delle zone: letti, cambiati al loro posto, e la zona nuova compare nella tabella
		if byKey["zone_name_3"] != nil || (id == "rt-hd2") != (byKey["zone_name_256"] != nil) {
			t.Fatalf("%s: voci delle zone sbagliate", id)
		}
		if got, err := readSetting(byKey["zone_name_2"], img); err != nil || got != "Zona 2" {
			t.Fatalf("%s: nome della zona 2 «%s» (%v)", id, got, err)
		}
		before = append([]byte{}, img...)
		if err := writeSetting(byKey["zone_name_2"], img, "Ponti del Lazio"); err != nil {
			t.Fatal(err)
		}
		if n, l, name := hd1TestZone(o, img, 1); n != 2 || len(l) != 2 || name != "Ponti del Lazio" {
			t.Fatalf("%s zona 2 dopo il nuovo nome: %d %v «%s»", id, n, l, name)
		}
		zn := o.bulkAt(0x2200) + 0x91 + 0x81
		for p := range img {
			if img[p] != before[p] && !(p >= zn && p < zn+16) {
				t.Fatalf("%s: il nome della zona ha cambiato il byte %d", id, p)
			}
		}
		if err := writeSetting(byKey["zone_name_2"], img, "DICIASSETTE CARAT"); err == nil {
			t.Fatalf("%s: nome di 17 caratteri accettato", id)
		}
		c := m.Fam.Get(m, img, 0)
		c.Banks = "1,40"
		if err := m.Fam.Set(m, img, 0, c); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range settingsFor(id, img).Settings {
			if d.Key == "zone_name_40" {
				found = true
				if got, err := readSetting(&d, img); err != nil || got != "Zone 40" {
					t.Fatalf("%s: nome della zona nuova «%s» (%v)", id, got, err)
				}
			}
		}
		if !found {
			t.Fatalf("%s: la zona nuova non è fra le impostazioni", id)
		}
	}
}

// codice colore, slot e contatto dei canali DMR (posizioni dalla scheda dei fatti)
func TestHd1Dmr4103(t *testing.T) {
	for _, id := range []string{"rt-hd1", "rt-hd2"} {
		m := genByID[id]
		o := hd1o(m)
		e := newHd1Emu()
		if id == "rt-hd2" {
			e = newHd2Emu()
		}
		// il canale 3 (DMR) nella radio simulata: codice colore 7, slot 2, contatto «Italia» (voce 2, gruppo 92)
		row := e.chanRow(2)
		row[0xAA] = 7<<4 | 1
		binary.LittleEndian.PutUint32(row[0x9C:], 100001+1)
		img := e.image()
		if d := m.def(); !d.DmrCols {
			t.Fatalf("%s: scheda senza le colonne DMR", id)
		}
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		if c := get(2); c.CC != "7" || c.Slot != 2 || c.Contact != "92" {
			t.Fatalf("%s canale 3: %+v", id, c)
		}
		if c := get(0); c.CC != "" || c.Slot != 0 || c.Contact != "" {
			t.Fatalf("%s: dati DMR su un canale analogico: %+v", id, c)
		}
		// riscritto com'è: niente cambia
		before := append([]byte{}, img...)
		if err := m.Fam.Set(m, img, 2, get(2)); err != nil || !bytes.Equal(before, img) {
			t.Fatalf("%s: riscrittura: %v", id, err)
		}
		// codice colore 12, slot 1, contatto già presente (gruppo 91 = voce 1)
		c := get(2)
		c.CC, c.Slot, c.Contact = "12", 1, "91"
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		r := o.row(img, 2)
		if r[0xAA] != 12<<4 || binary.LittleEndian.Uint32(r[0x9C:]) != 100001 {
			t.Fatalf("%s: byte AA = %02X, contatto %d", id, r[0xAA], binary.LittleEndian.Uint32(r[0x9C:]))
		}
		// contatto nuovo: gruppo 222 → prima voce libera (la quarta), nome «TG 222», bit della tabella a 0
		c.Contact = "222"
		c.CC, c.Slot = "", 0 // vuoti = restano com'erano
		if err := m.Fam.Set(m, img, 2, c); err != nil {
			t.Fatal(err)
		}
		k := img[o.bulkAt(0x1B84)+3*0x48:][:0x48]
		bit := img[o.bulkAt(0x1BCA)+0x140]
		if binary.LittleEndian.Uint32(k) != 222 || k[4] != 4 || string(k[5:11]) != "TG 222" || k[11] != 0 || k[0x45] != 0xFF || bit&0x0F != 0 || bit&0x10 == 0 ||
			binary.LittleEndian.Uint32(r[0x9C:]) != 100004 || r[0xAA] != 12<<4 {
			t.Fatalf("%s: contatto nuovo % X, bit %02X, riferimento %d", id, k[:12], bit, binary.LittleEndian.Uint32(r[0x9C:]))
		}
		if got := get(2); got.Contact != "222" || got.CC != "12" || got.Slot != 1 {
			t.Fatalf("%s: riletto %+v", id, got)
		}
		// chiamata privata e chiamata a tutti; lo stesso contatto non si crea due volte
		for i, v := range []string{"p2221234", "*", "P2221234", "222"} {
			n := &Chan{Name: "DMR", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "1", Slot: 2, Contact: v}
			if err := m.Fam.Set(m, img, 300+i, n); err != nil {
				t.Fatal(err)
			}
		}
		for i, want := range []string{"P2221234", "*", "P2221234", "222"} {
			if got := get(300 + i); got.Contact != want || got.CC != "1" || got.Slot != 2 {
				t.Fatalf("%s canale %d: %+v", id, 301+i, got)
			}
		}
		used := 0
		for q := 0; q < 1000; q++ {
			if hd1Used(img[o.bulkAt(0x1B84)+q*0x48:][:0x48]) {
				used++
			}
		}
		if used != 6 { // 3 di partenza + 222 + privata + a tutti
			t.Fatalf("%s: %d contatti", id, used)
		}
		// canale DMR nuovo senza dati: codice colore 1, slot 1, nessun contatto
		if err := m.Fam.Set(m, img, 400, &Chan{Name: "NUOVO", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true}); err != nil {
			t.Fatal(err)
		}
		if got := get(400); got.CC != "1" || got.Slot != 1 || got.Contact != "" {
			t.Fatalf("%s: canale nuovo %+v", id, got)
		}
		// contatto tolto
		c = get(2)
		c.Contact = ""
		if err := m.Fam.Set(m, img, 2, c); err != nil || binary.LittleEndian.Uint32(r[0x9C:]) != 0 {
			t.Fatalf("%s: contatto tolto: %v", id, err)
		}
		// rifiuti: niente cambia
		before = append([]byte{}, img...)
		for _, bad := range []Chan{{CC: "16"}, {CC: "x"}, {Slot: 3}, {Contact: "0"}, {Contact: "16777216"}, {Contact: "P"}, {Contact: "TG"}} {
			n := *get(300)
			n.Name = "CAMBIATO"
			if bad.CC != "" {
				n.CC = bad.CC
			}
			if bad.Slot != 0 {
				n.Slot = bad.Slot
			}
			if bad.Contact != "" {
				n.Contact = bad.Contact
			}
			if err := m.Fam.Set(m, img, 300, &n); err == nil || !bytes.Equal(before, img) {
				t.Fatalf("%s: accettato %+v (%v)", id, bad, err)
			}
		}
		// elenco dei contatti pieno: un contatto nuovo è rifiutato, uno che c'è si usa
		for q := 0; q < 1000; q++ {
			if k := img[o.bulkAt(0x1B84)+q*0x48:][:0x48]; !hd1Used(k) {
				k[0], k[4] = 0, 9
			}
		}
		n := *get(300)
		n.Contact = "333"
		if err := m.Fam.Set(m, img, 300, &n); err == nil || !strings.Contains(err.Error(), "non c'è posto") {
			t.Fatalf("%s: elenco pieno: %v", id, err)
		}
		n.Contact = "92"
		if err := m.Fam.Set(m, img, 300, &n); err != nil || get(300).Contact != "92" {
			t.Fatalf("%s: contatto presente con l'elenco pieno: %v", id, err)
		}
	}
	// scrittura dall'elenco: i dati DMR spariscono dai canali analogici e dalle radio che non li gestiscono
	m := genByID["rt-hd1"]
	img := newHd1Emu().image()
	chs := genChans(m, img)
	chs[0].CC, chs[0].Slot, chs[0].Contact = "5", 2, "222"
	out, err := genWrite(m, img, chs, &Report{})
	if err != nil || !bytes.Equal(out, img) {
		t.Fatalf("dati DMR su un canale analogico: %v", err)
	}
	if n := genAdapt(&Chan{Name: "DMR", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "3", Slot: 2, Contact: "222"}, m, "prova", &Report{}); n == nil || n.CC != "3" || n.Slot != 2 || n.Contact != "222" {
		t.Fatalf("adattamento verso la HD1: %+v", n)
	}
	other := genByID["bf-t9"]
	if n := genAdapt(&Chan{Name: "FM", Rx: 446006250, Tx: 446006250, Narrow: true, CC: "3", Slot: 2, Contact: "222"}, other, "prova", &Report{}); n == nil || n.hasDmr() {
		t.Fatalf("adattamento verso una radio analogica: %+v", n)
	}
}
