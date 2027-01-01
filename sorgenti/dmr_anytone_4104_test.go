//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: codice colore, slot e contatto dei canali DMR nella famiglia AnyTone
// (il contatto si sceglie fra quelli della radio: il programma non ne aggiunge)

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnytoneDmr4104(t *testing.T) {
	n := 0
	for _, m := range genModels {
		if _, ok := m.Fam.(atFam); !ok {
			continue
		}
		n++
		id := m.ID
		if d := m.def(); !d.DmrCols {
			t.Fatalf("%s: scheda senza le colonne DMR", id)
		}
		img := bytes.Repeat([]byte{0xFF}, atSize)
		for k := 0; k < atNCh/8; k++ {
			img[atOffChMap+k] = 0
		}
		for k := 0; k < 32; k++ {
			img[atOffZoneMap+k], img[atOffScanMap+k] = 0, 0
		}
		// contatti: tutti non validi tranne 1 = gruppo 91, 2 = privata 2221001,
		// 4 = a tutti, 5 = tipo non previsto
		mk := func(k int, typ byte, num uint32) {
			r := img[atOffContacts+k*100:][:100]
			for q := range r {
				r[q] = 0
			}
			r[0] = typ
			copy(r[1:], "Voce")
			dmrPutBCD8(r[35:], num)
			atSetBit(img, atOffContactMap, k, false)
		}
		mk(0, 1, 91)
		mk(1, 0, 2221001)
		mk(3, 2, 16777215)
		mk(4, 9, 5)
		get := func(i int) *Chan { return m.Fam.Get(m, img, i) }
		set := func(i int, c *Chan) {
			t.Helper()
			if err := m.Fam.Set(m, img, i, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, i+1, err)
			}
		}
		set(0, &Chan{Name: "FM", Rx: 145500000, Tx: 145500000})
		if c := get(0); c.CC != "" || c.Slot != 0 || c.Contact != "" {
			t.Fatalf("%s: dati DMR su un canale analogico: %+v", id, c)
		}
		// canale DMR nuovo senza dati: codice colore 1, slot 1, primo contatto (com'era prima della 4.104)
		set(1, &Chan{Name: "DMR", Rx: 430100000, Tx: 435100000, Narrow: true, Dig: true})
		if c := get(1); c.CC != "1" || c.Slot != 1 || c.Contact != "91" {
			t.Fatalf("%s: canale DMR nuovo: %+v", id, c)
		}
		before := append([]byte{}, img...)
		set(1, get(1))
		if !bytes.Equal(before, img) {
			t.Fatalf("%s: la riscrittura cambia la memoria: %s", id, diffRanges(before, img))
		}
		c := get(1)
		c.CC, c.Slot, c.Contact = "12", 2, "p2221001"
		set(1, c)
		r := atRec(img, 1)
		if r[32] != 12 || r[33]&1 != 1 || binary.LittleEndian.Uint32(r[20:]) != 1 {
			t.Fatalf("%s: riga % X", id, r[20:34])
		}
		if g := get(1); g.CC != "12" || g.Slot != 2 || g.Contact != "P2221001" {
			t.Fatalf("%s: riletto %+v", id, g)
		}
		// vuoti = restano; chiamata a tutti
		c = get(1)
		c.CC, c.Slot, c.Contact = "", 0, "*"
		set(1, c)
		if g := get(1); g.CC != "12" || g.Slot != 2 || g.Contact != "*" || binary.LittleEndian.Uint32(r[20:]) != 3 {
			t.Fatalf("%s: chiamata a tutti %+v", id, g)
		}
		// contatto tolto
		c = get(1)
		c.Contact, c.Slot = "", 1
		set(1, c)
		if g := get(1); g.Contact != "" || g.Slot != 1 || binary.LittleEndian.Uint16(r[20:]) != 0xFFFF {
			t.Fatalf("%s: contatto tolto %+v % X", id, g, r[20:24])
		}
		// canale DMR nuovo con il contatto indicato
		set(2, &Chan{Name: "DMR2", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, CC: "3", Slot: 2, Contact: "*"})
		if g := get(2); g.CC != "3" || g.Slot != 2 || g.Contact != "*" {
			t.Fatalf("%s: canale DMR nuovo con i dati: %+v", id, g)
		}
		// un riferimento che non si sa mostrare resta com'è
		binary.LittleEndian.PutUint32(r[20:], 4)
		c = get(1)
		if c.Contact != "" {
			t.Fatalf("%s: voce di tipo sconosciuto mostrata come %q", id, c.Contact)
		}
		c.Name = "Rinominato"
		set(1, c)
		if binary.LittleEndian.Uint32(r[20:]) != 4 {
			t.Fatalf("%s: il riferimento sconosciuto è stato cambiato", id)
		}
		// errori: niente deve cambiare
		before = append(before[:0], img...)
		for _, bad := range []*Chan{
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, CC: "16"},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Slot: 3},
			{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "TG 5"},
		} {
			for _, i := range []int{1, 300} {
				if err := m.Fam.Set(m, img, i, bad); err == nil {
					t.Fatalf("%s: accettato %+v", id, bad)
				}
				if !bytes.Equal(before, img) {
					t.Fatalf("%s: un errore ha cambiato la memoria (%+v)", id, bad)
				}
			}
		}
		// il contatto che manca nasce nella prima voce libera (la terza), come lo
		// scrive dmrconfig: voce azzerata, tipo, nome, numero in BCD, bit della
		// tabella a 0, numero della voce in coda all'elenco
		c = get(1)
		c.Contact = "2227"
		set(1, c)
		want := make([]byte, 100)
		want[0] = 1
		copy(want[1:], "TG 2227")
		want[37], want[38] = 0x22, 0x27
		if !bytes.Equal(img[atOffContacts+200:][:100], want) || atBit(img, atOffContactMap, 2) ||
			binary.LittleEndian.Uint32(img[atOffContactList:]) != 2 || binary.LittleEndian.Uint32(img[atOffContactList+4:]) != 0xFFFFFFFF {
			t.Fatalf("%s: contatto aggiunto % X, elenco % X", id, img[atOffContacts+200:][:40], img[atOffContactList:][:8])
		}
		if g := get(1); g.Contact != "2227" || binary.LittleEndian.Uint32(r[20:]) != 2 {
			t.Fatalf("%s: canale con il contatto nuovo %+v", id, g)
		}
		// fuori dalla voce, dal suo bit e dall'elenco i contatti sono quelli di prima
		chk := append([]byte{}, img...)
		copy(chk[atOffContacts+200:], before[atOffContacts+200:][:100])
		chk[atOffContactMap] = before[atOffContactMap]
		copy(chk[atOffContactList:], before[atOffContactList:][:4])
		if !bytes.Equal(chk[atOffContactList:atOffContacts+atNContacts*100], before[atOffContactList:atOffContacts+atNContacts*100]) {
			t.Fatalf("%s: l'aggiunta ha toccato altro: %s", id, diffRanges(before, chk))
		}
		// non nasce due volte; privata nuova nella voce seguente libera (la sesta), in coda all'elenco
		set(2, &Chan{Name: "DMR2", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, Contact: "2227"})
		set(3, &Chan{Name: "DMR3", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, Contact: "P12345678"})
		if binary.LittleEndian.Uint32(atRec(img, 2)[20:]) != 2 || binary.LittleEndian.Uint32(atRec(img, 3)[20:]) != 5 ||
			img[atOffContacts+500] != 0 || !bytes.Equal(img[atOffContacts+535:][:4], []byte{0x12, 0x34, 0x56, 0x78}) ||
			binary.LittleEndian.Uint32(img[atOffContactList+4:]) != 5 || binary.LittleEndian.Uint32(img[atOffContactList+8:]) != 0xFFFFFFFF {
			t.Fatalf("%s: secondo contatto: elenco % X", id, img[atOffContactList:][:12])
		}
		// i contatti nuovi nascono solo nelle prime 1000 voci
		full := append([]byte{}, img...)
		for k := 0; k < atNewContacts; k++ {
			atSetBit(full, atOffContactMap, k, false)
		}
		keep := append([]byte{}, full...)
		err := m.Fam.Set(m, full, 1, &Chan{Name: "X", Rx: 430100000, Tx: 430100000, Dig: true, Contact: "P999"})
		if err == nil || !strings.Contains(err.Error(), "non c'è posto") || !strings.Contains(err.Error(), "1000") || !bytes.Equal(keep, full) {
			t.Fatalf("%s: elenco pieno: %v", id, err)
		}
	}
	if n < 5 {
		t.Fatalf("solo %d schede AnyTone", n)
	}
}

// atIDTab: l'indice per numero che la radio simulata ha ricevuto (blocchi da 16 byte)
func atIDTab(e *atEmu, addr uint32, n int) []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := bytes.Repeat([]byte{0xFF}, n)
	for k := 0; k < n; k += 16 {
		if d, ok := e.extra[addr+uint32(k)]; ok {
			copy(out[k:], d)
		}
	}
	return out
}

// 4.104: i contatti nuovi arrivano nella radio con voce, indice per numero,
// elenco e tabella delle voci valide; quelli che la radio ha già non si toccano
func TestAnytoneContatti4104(t *testing.T) {
	for id, tab := range map[string]uint32{"at-d868uv": 0x04340000, "at-d878uv": 0x04340000, "at-d168uv": 0x04340000, "bt-dmr6x2": 0x04340000,
		"bt-dmr6x2pro": 0x04340000, "at-d878uv2": 0x04800000, "at-d578uv": 0x04800000, "at-d578uv2": 0x04800000} {
		m := genByID[id]
		if atIDTable(m) != tab {
			t.Fatalf("%s: indice per numero a %08X", id, atIDTable(m))
		}
		base := atTestImg(t, m)
		// la radio ha già tre contatti: voce 1 gruppo 91, voce 2 privata 2221001, voce 4 gruppo 9
		mk := func(k int, typ byte, num uint32) {
			r := base[atOffContacts+k*100:][:100]
			for q := range r {
				r[q] = 0
			}
			r[0] = typ
			copy(r[1:], "Voce")
			dmrPutBCD8(r[35:], num)
			atSetBit(base, atOffContactMap, k, false)
		}
		mk(0, 1, 91)
		mk(1, 0, 2221001)
		mk(3, 1, 9)
		for q, v := range []uint32{0, 1, 3} {
			binary.LittleEndian.PutUint32(base[atOffContactList+q*4:], v)
		}
		e := genEmuFor(m, base).(*atEmu)
		// indice della radio, in ordine di numero: 9 gruppo (voce 4), 91 gruppo (voce 1), 2221001 privata (voce 2)
		e.extra[tab] = []byte{0x13, 0, 0, 0, 3, 0, 0, 0, 0x23, 0x01, 0, 0, 0, 0, 0, 0}
		e.extra[tab+16] = []byte{0x02, 0x20, 0x44, 0x04, 1, 0, 0, 0, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		atWithEmu(t, e)
		got, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, base) {
			t.Fatalf("%s: lettura: %v", id, err)
		}
		// niente di nuovo: nessun blocco dei contatti viene scritto
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err != nil {
			t.Fatal(err)
		}
		contactArea := func(a uint32) bool { return a >= atAddrContactList && a < 0x02900000 || a >= tab && a < tab+0x20000 }
		for _, a := range e.writes {
			if contactArea(a) {
				t.Fatalf("%s: blocco %08X dei contatti scritto senza contatti nuovi", id, a)
			}
		}
		// tre contatti nuovi: gruppo 222 (voce 3), privata 50 (voce 5), a tutti (voce 6); 91 c'è già
		for k, ct := range []string{"222", "P50", "*", "91"} {
			if err := m.Fam.Set(m, got, 40+k, &Chan{Name: "N", Rx: 430100000, Tx: 430100000, Narrow: true, Dig: true, Contact: ct}); err != nil {
				t.Fatal(err)
			}
		}
		w0 := len(e.writes)
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(e.image(), got) {
			t.Fatalf("%s: radio diversa dall'immagine: %s", id, diffRanges(e.image(), got))
		}
		// indice scritto a mano: 9 g, P50 (BCD 50h spostato = A0h), 91 g, 222 g (222h<<1|1 = 445h),
		// 2221001 p, a tutti (16777215h<<1 = 2CEEE42Ah), chiusura a FF
		wantIdx := []byte{
			0x13, 0, 0, 0, 3, 0, 0, 0, 0xA0, 0, 0, 0, 4, 0, 0, 0,
			0x23, 0x01, 0, 0, 0, 0, 0, 0, 0x45, 0x04, 0, 0, 2, 0, 0, 0,
			0x02, 0x20, 0x44, 0x04, 1, 0, 0, 0, 0x2A, 0xE4, 0xEE, 0x2C, 5, 0, 0, 0,
			0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		if g := atIDTab(e, tab, len(wantIdx)); !bytes.Equal(g, wantIdx) {
			t.Fatalf("%s: indice per numero\n% X\ninvece di\n% X", id, g, wantIdx)
		}
		wantList := []uint32{0, 1, 3, 2, 4, 5, 0xFFFFFFFF}
		for q, v := range wantList {
			if g := binary.LittleEndian.Uint32(e.mem[atOffContactList+q*4:]); g != v {
				t.Fatalf("%s: elenco delle voci, posizione %d: %d", id, q, g)
			}
		}
		if e.mem[atOffContactMap] != 0xC0 {
			t.Fatalf("%s: tabella delle voci valide %02X", id, e.mem[atOffContactMap])
		}
		// ordine: prima i contatti (voci, indice, elenco, tabella), poi i canali; i
		// blocchi delle voci scritti sono solo quelli che contengono le tre nuove
		phase, okVoci := 0, map[uint32]bool{}
		for _, k := range []int{2, 4, 5} {
			for a := k * 100 &^ 15; a < k*100+100; a += 16 {
				okVoci[atAddrContacts+uint32(a)] = true
			}
		}
		for _, a := range e.writes[w0:] {
			var ph int
			switch {
			case a >= atAddrContacts && a < 0x02900000:
				ph = 1
				if !okVoci[a] {
					t.Fatalf("%s: scritto il blocco %08X di un altro contatto", id, a)
				}
			case a >= tab && a < tab+0x20000:
				ph = 2
			case a >= atAddrContactList && a < atAddrContactMap:
				ph = 3
			case a >= atAddrContactMap && a < atAddrContacts:
				ph = 4
			default:
				ph = 5
			}
			if ph < phase {
				t.Fatalf("%s: blocco %08X scritto fuori ordine (fase %d dopo la %d)", id, a, ph, phase)
			}
			phase = ph
		}
		if phase != 5 {
			t.Fatalf("%s: dopo i contatti non sono stati scritti i canali", id)
		}
		// la voce 4 (già nella radio, nello stesso blocco della 3 e della 5) è rimasta com'era
		if !bytes.Equal(e.mem[atOffContacts+300:][:100], base[atOffContacts+300:][:100]) {
			t.Fatalf("%s: contatto già presente cambiato", id)
		}
		// seconda scrittura: i contatti ci sono già, niente da scrivere
		w0 = len(e.writes)
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err != nil {
			t.Fatal(err)
		}
		for _, a := range e.writes[w0:] {
			if contactArea(a) {
				t.Fatalf("%s: blocco %08X dei contatti riscritto", id, a)
			}
		}
		// indice della radio non in ordine: errore e nessuna scrittura, canali compresi
		e2 := genEmuFor(m, base).(*atEmu)
		e2.extra[tab] = []byte{0x23, 0x01, 0, 0, 0, 0, 0, 0, 0x13, 0, 0, 0, 3, 0, 0, 0}
		atWithEmu(t, e2)
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err == nil || !strings.Contains(err.Error(), "nessun contatto") || len(e2.writes) != 0 {
			t.Fatalf("%s: indice non valido: %v, %d blocchi scritti", id, err, len(e2.writes))
		}
		// scrittura di una voce rifiutata: errore, i canali non partono
		e3 := genEmuFor(m, base).(*atEmu)
		e3.nak = atAddrContacts + 0xC0
		atWithEmu(t, e3)
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err == nil {
			t.Fatalf("%s: scrittura rifiutata accettata", id)
		}
		for _, a := range e3.writes {
			if !contactArea(a) {
				t.Fatalf("%s: blocco %08X scritto dopo il rifiuto", id, a)
			}
		}
	}
}

// 4.104: confronto con dmrconfig (codice originale, vedi verifica/LEGGIMI_VERIFICA.txt).
// 1) I contatti creati qui sono byte per byte quelli che crea dmrconfig leggendo
// un file di configurazione (voce, tabella delle voci valide, elenco). 2) L'indice
// per numero che arriva alla radio è lo stesso che invia dmrconfig (che lo mette
// a un altro indirizzo: qui si segue qdmr).
func TestAnytoneContattiDmrconfig4104(t *testing.T) {
	bin, ex := os.Getenv("DMRCONFIG"), os.Getenv("DMRCONFIG_EX")
	if bin == "" || ex == "" {
		t.Skip("DMRCONFIG o DMRCONFIG_EX non impostati")
	}
	for _, tc := range []struct{ id, conf string }{
		{"at-d868uv", "d868uv-rmham-2018-10-20.conf"},
		{"bt-dmr6x2", "dmr6x2-rmham-2018-10-20.conf"},
		{"at-d868uv", "d868uv-norcal-ka7qqv-2017-11-04.conf"},
	} {
		m := genByID[tc.id]
		dir := t.TempDir()
		run := func(env []string, args ...string) {
			cmd := exec.Command(bin, args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), env...)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("dmrconfig %v: %v\n%s", args, err, out)
			}
		}
		_ = os.WriteFile(filepath.Join(dir, "blank.img"), atSynthImage(m), 0o644)
		run(nil, "-c", "blank.img", filepath.Join(ex, tc.conf))
		base, err := os.ReadFile(filepath.Join(dir, "device.img"))
		if err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "base.img"), base, 0o644)
		// 1) gli stessi contatti rifatti da zero con il codice di questo programma,
		// nell'ordine dell'elenco di dmrconfig
		mine := append([]byte{}, base...)
		for k := atOffContactList; k < atOffContactList+atNContacts*4; k++ {
			mine[k] = 0xFF
		}
		for k := atOffContactMap; k < atOffContactMap+0x500; k++ {
			mine[k] = 0xFF
		}
		for k := atOffContacts; k < atOffContacts+atNContacts*100; k++ {
			mine[k] = 0xFF
		}
		bb, mb := atBook(base), atBook(mine)
		n := 0
		for q := 0; q < atNContacts; q++ {
			k := binary.LittleEndian.Uint32(base[atOffContactList+q*4:])
			if k == 0xFFFFFFFF {
				break
			}
			kind, num, used := bb.entry(int(k))
			if !used || kind == 0 {
				t.Fatalf("%s: voce %d dell'elenco di dmrconfig non valida", tc.conf, k)
			}
			name := base[atOffContacts+int(k)*100+1:][:16]
			mb.create(int(k), kind, num, bytes.TrimRight(name, "\x00"))
			mine[atOffContacts+int(k)*100+39] = base[atOffContacts+int(k)*100+39] // avviso di chiamata: qui nasce a 0
			n++
		}
		if n < 5 {
			t.Fatalf("%s: solo %d contatti", tc.conf, n)
		}
		if !bytes.Equal(mine, base) {
			t.Fatalf("%s: contatti diversi da quelli di dmrconfig: %s", tc.conf, diffRanges(mine, base))
		}
		// 2) indice per numero: dmrconfig su una radio vuota, questo programma su un'altra
		eo := genEmuFor(m, atSynthImage(m)).(*atEmu)
		tty, stop := servePty(t, func(p Port) { _ = eo.serve(p) })
		run([]string{"DMRCONFIG_SERIAL=" + tty}, "-w", "base.img")
		stop()
		ec := genEmuFor(m, atSynthImage(m)).(*atEmu)
		atWithEmu(t, ec)
		if _, err := m.Fam.Upload(context.Background(), m, "COM7", base, noProg); err != nil {
			t.Fatal(err)
		}
		size := (n*8 + 8 + 15) &^ 15
		theirs, ours := atIDTab(eo, 0x04280000, size), atIDTab(ec, atIDTable(m), size)
		if !bytes.Equal(theirs, ours) || binary.LittleEndian.Uint32(ours[n*8:]) != 0xFFFFFFFF || binary.LittleEndian.Uint32(ours[n*8-8:]) == 0xFFFFFFFF {
			t.Fatalf("%s: indice per numero diverso da quello di dmrconfig: %s", tc.conf, diffRanges(theirs, ours))
		}
		// elenco, tabella e voci dei contatti nella radio: uguali a quelli scritti da dmrconfig
		// (messaggi e liste dei gruppi qui non si scrivono)
		lo, hi := atOffContactList, atOffContacts+atNContacts*100
		if !bytes.Equal(ec.image()[lo:hi], base[lo:hi]) || !bytes.Equal(eo.image()[lo:hi], base[lo:hi]) {
			t.Fatalf("%s: contatti nella radio diversi: %s", tc.conf, diffRanges(ec.image()[lo:hi], base[lo:hi]))
		}
		t.Logf("%s: %d contatti rifatti identici a dmrconfig; indice per numero identico (%d byte)", tc.conf, n, size)
	}
}
