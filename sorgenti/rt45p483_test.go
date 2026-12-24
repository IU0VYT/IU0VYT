//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// memoria di una radio come nel file di fabbrica europeo fra 0x2A0 e 0x2FF
// (canale del VFO, impostazioni, limiti di frequenza)
func rt45pRadio483(t *testing.T) []byte {
	t.Helper()
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	img := f.blankImg(m)
	for a := 0x2A4; a < 0x2C0; a++ {
		img[a] = byte(a)
	}
	copy(img[0x2C0:], []byte{0xA4, 0x76, 0x1C, 0x1C, 0xC0, 0x80, 0x09, 0x01})
	copy(img[0x2D0:], []byte{0x00, 0x85, 0xCF, 0x00, 0xC0, 0x80, 0x09, 0x01})
	copy(img[0x2F0:], []byte{0x00, 0x5A, 0x62, 0x02, 0x00, 0x6C, 0xDC, 0x02, 0x00, 0x5A, 0x62, 0x02, 0x00, 0x6C, 0xDC, 0x02})
	for a := 0x300; a < rt45pSize; a++ {
		img[a] = byte(a * 3)
	}
	// trentaduesimo canale (non mostrato) e il suo bit «in uso»
	for a := 31 * 21; a < 32*21; a++ {
		img[a] = byte(a)
	}
	img[0x2A3] |= 0x80
	for k := 0; k < 8; k++ {
		if err := f.Set(m, img, k, &Chan{Rx: 446006250 + int64(k)*12500, Tx: 446006250 + int64(k)*12500, TxTone: "114.8", RxTone: "114.8", Narrow: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
	}
	return img
}

// scheda nuova: una memoria senza i limiti di frequenza
func rt45pNuova483(m *genModel) []byte {
	card := m.Fam.(rt45pFam).blankImg(m)
	copy(card[0x2F0:0x300], bytes.Repeat([]byte{0xFF}, 16))
	return card
}

// 4.83, protezione in più: il programma scrive sempre partendo da una memoria
// letta dalla radio (o da un suo file), ma se al driver arrivasse una memoria
// senza limiti di frequenza (una scheda nuova) scriverla com'è porterebbe a FF
// impostazioni, limiti e canale del VFO. In quel caso il driver legge prima la
// radio e manda solo i 31 canali e la loro mappa
func TestRT45PSchedaNuova483(t *testing.T) {
	oldW, oldP := rt45pWait, rt45pPause
	rt45pWait, rt45pPause = 300*time.Millisecond, 0
	defer func() { rt45pWait, rt45pPause = oldW, oldP }()
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	radio := rt45pRadio483(t)
	card := rt45pNuova483(m)
	if !rt45pFresh(card) || rt45pFresh(radio) {
		t.Fatal("riconoscimento della scheda nuova")
	}
	want := map[int]*Chan{
		2:  {Rx: 446031250, Tx: 446031250, Narrow: true, Power: 2},
		30: {Rx: 446093750, Tx: 446093750, TxTone: "D023N", RxTone: "D023N", Narrow: true},
	}
	for i, c := range want {
		if err := f.Set(m, card, i, c); err != nil {
			t.Fatal(err)
		}
	}
	bg := context.Background()
	e := f.emu(m, radio).(*rt45pEmu)
	emuRun(e, func() {
		if _, err := f.Upload(bg, m, "COM7", card, noProg); err != nil {
			t.Fatalf("scrittura di una scheda nuova: %v", err)
		}
	})
	now := e.image()
	if e.readAll != 32 || e.wrote != 24 {
		t.Errorf("blocchi letti %d (attesi 32), scritti %d (attesi 24)", e.readAll, e.wrote)
	}
	for i := 0; i < 31; i++ {
		g, w := f.Get(m, now, i), want[i]
		if (g == nil) != (w == nil) || (g != nil && *g != *w) {
			t.Errorf("canale %d nella radio: %+v, atteso %+v", i+1, g, w)
		}
	}
	if !bytes.Equal(now[31*21:32*21], radio[31*21:32*21]) || now[0x2A3]&0x80 == 0 {
		t.Error("il trentaduesimo canale della radio è cambiato")
	}
	if !bytes.Equal(now[0x2A4:], radio[0x2A4:]) {
		t.Errorf("canale del VFO, impostazioni, limiti o dati di fabbrica cambiati: %s", diffRanges(radio[0x2A4:], now[0x2A4:]))
	}
	// una scheda letta dalla radio si scrive senza rileggere
	e = f.emu(m, radio).(*rt45pEmu)
	emuRun(e, func() {
		if _, err := f.Upload(bg, m, "COM7", radio, noProg); err != nil {
			t.Fatal(err)
		}
	})
	if e.readAll != 0 || e.wrote != 24 || !bytes.Equal(e.image(), radio) {
		t.Errorf("scheda letta dalla radio: blocchi letti %d, scritti %d", e.readAll, e.wrote)
	}
	// radio assente: errore, nessuna scrittura
	if _, err := f.Upload(bg, m, "EMU-ASSENTE", card, noProg); err == nil {
		t.Error("scheda nuova verso una porta che non esiste: nessun errore")
	}
}

// 4.83, impostazioni della RT45P: solo in una memoria letta dalla radio; ogni
// voce legge il valore di fabbrica giusto e cambia solo i suoi bit
func TestRT45PImpostazioni483(t *testing.T) {
	m := genByID["rt-rt45p"]
	f := m.Fam.(rt45pFam)
	if settingsFor("rt-rt45p", rt45pNuova483(m)) != nil || rt45pFresh(f.blankImg(m)) || !settingsAvailable("rt-rt45p") {
		t.Fatal("impostazioni offerte in una scheda nuova, o non dichiarate")
	}
	img := rt45pRadio483(t)
	tb := settingsFor("rt-rt45p", img)
	if tb == nil || len(tb.Settings) != 11 {
		t.Fatalf("tabella delle impostazioni: %v", tb)
	}
	// valori del file di fabbrica europeo (A4 76 1C 1C C0) e bit di ogni voce
	fab := map[string]struct {
		val  string
		off  int
		mask byte
		n    int
	}{
		"volume": {"7", 1, 0x70, 8}, "beep": {"false", 4, 0x10, 2}, "dualwatch": {"false", 0, 0x10, 2}, "tail": {"1", 0, 0x0C, 2},
		"calltone": {"0", 4, 0x0F, 10}, "voxsw": {"false", 2, 0x80, 2}, "voxlevel": {"4", 2, 0x07, 5}, "voxdelay": {"3", 2, 0x78, 10},
		"babysw": {"false", 3, 0x80, 2}, "babylevel": {"4", 3, 0x07, 7}, "babytime": {"3", 3, 0x78, 10},
	}
	var all [5]byte
	for i := range tb.Settings {
		d := &tb.Settings[i]
		w, ok := fab[d.Key]
		if !ok {
			t.Fatalf("voce non prevista: %s", d.Key)
		}
		if all[w.off]&w.mask != 0 {
			t.Errorf("%s: bit già usati da un'altra voce", d.Key)
		}
		all[w.off] |= w.mask
		if got, err := readSetting(d, img); err != nil || got != w.val {
			t.Errorf("%s: valore di fabbrica %q (%v), atteso %q", d.Key, got, err, w.val)
		}
		if d.Type == "list" && len(d.Options) != w.n {
			t.Errorf("%s: %d scelte, attese %d", d.Key, len(d.Options), w.n)
		}
		vals := []string{"true", "false"}
		if d.Type == "list" {
			vals = d.Options
		}
		for _, v := range vals {
			mod := append([]byte{}, img...)
			if err := writeSetting(d, mod, v); err != nil {
				t.Fatalf("%s = %s: %v", d.Key, v, err)
			}
			if got, _ := readSetting(d, mod); got != v {
				t.Errorf("%s: scritto %s, riletto %s", d.Key, v, got)
			}
			mod[rt45pSetAt+w.off] = mod[rt45pSetAt+w.off]&^w.mask | img[rt45pSetAt+w.off]&w.mask
			if !bytes.Equal(mod, img) {
				t.Errorf("%s = %s: cambiati byte fuori dai bit della voce: %s", d.Key, v, diffRanges(img, mod))
			}
		}
	}
	// bit che nessuna voce tocca: luminosità, casella spenta, copia del bip e i
	// bit che il programma non conosce
	if all != [5]byte{0x1C, 0x70, 0xFF, 0xFF, 0x1F} {
		t.Errorf("bit coperti dalle voci: % X", all)
	}
}

// memoria (1024 byte) da un file .icf del programma del costruttore
func rt45pIcf483(t *testing.T, p string) []byte {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	img := bytes.Repeat([]byte{0xFF}, rt45pSize)
	lines := strings.FieldsFunc(string(raw), func(r rune) bool { return r == '\r' || r == '\n' })
	for _, l := range lines[3:] {
		if len(l) < 6 {
			continue
		}
		a, e1 := strconv.ParseUint(l[:4], 16, 32)
		n, e2 := strconv.ParseUint(l[4:6], 16, 32)
		if e1 != nil || e2 != nil || len(l) < 6+int(n)*2 {
			continue
		}
		d, err := hex.DecodeString(l[6 : 6+int(n)*2])
		if err != nil || int(a) >= rt45pSize {
			continue
		}
		copy(img[a:], d)
	}
	return img
}

// 4.83, controprova con i file di fabbrica del costruttore: ogni voce offerta
// ha nei due file un valore che è fra le sue scelte
func TestRT45PImpostazioniFabbrica483(t *testing.T) {
	for _, env := range []string{"RT45P_ICF_EU", "RT45P_ICF_US"} {
		p := os.Getenv(env)
		if p == "" {
			t.Skip("servono RT45P_ICF_EU e RT45P_ICF_US")
		}
		img := rt45pIcf483(t, p)
		tb := settingsFor("rt-rt45p", img)
		if tb == nil {
			t.Fatalf("%s: memoria di fabbrica presa per una scheda nuova", env)
		}
		for i := range tb.Settings {
			d := &tb.Settings[i]
			v, err := readSetting(d, img)
			if err != nil {
				t.Errorf("%s, %s: %v", env, d.Key, err)
				continue
			}
			ok := v == "true" || v == "false"
			for _, o := range d.Options {
				ok = ok || o == v
			}
			if !ok || (d.Type == "list") == (v == "true" || v == "false") {
				t.Errorf("%s, %s: valore di fabbrica %q fuori dalle scelte", env, d.Key, v)
			}
			t.Logf("%s %s = %s", env, d.Key, v)
		}
	}
}
