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
	"strings"
	"testing"
	"time"
)

// 4.48, gemelle Retevis dei programmi nativi del costruttore: RT17 e RT617 («93OGR8B»),
// RT67 e RT667 («58OGRAP») con il programma della RT47; RB635 («12OGRAM») con quello
// della RB19; RT618 («JSOGRAP») con quello della RT18. La memoria di partenza e il
// dialogo atteso sono scritti a mano dalla scheda (ANALISI_Retevis_gemelle_native.md):
// saluto con la sigla, identificazione non controllata, blocchi da 8 byte, chiusura «b».
// Le prime cinque si provano due volte: con un cavo che non rimanda i byte inviati e con
// uno che li rimanda (il programma non lo dice: il driver lo riconosce dal saluto).
func TestT18Twin448(t *testing.T) {
	nop := func(int, int, string) {}
	for _, x := range []struct {
		id, cmd, lock string
		rt18          bool
	}{
		{"rt-rt17", "93OGR8B", "frs16", false}, {"rt-rt617", "93OGR8B", "pmr", false},
		{"rt-rt67", "58OGRAP", "frs16", false}, {"rt-rt667", "58OGRAP", "pmr", false},
		{"rt-rb635", "12OGRAM", "pmr", false}, {"rt-rt618", "JSOGRAP", "", true},
	} {
		id := x.id
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s: modello assente", id)
		}
		o := t18o(m)
		sp := o.spec
		if !m.NoChirp || m.Slots != 16 || o.vend || o.twin == "" || o.lock != x.lock || o.power != "rw" || o.reset != 0xF9 || o.reserved ||
			string(sp.magic) != "\x02"+x.cmd || sp.block != 8 || sp.memsize != 0x3F0 || !sp.noAck || sp.echo || string(sp.exit) != "b" ||
			sp.pwStep != x.rt18 || sp.anyID == x.rt18 || sp.echoAuto == x.rt18 || len(m.Bands) != 1 || m.Bands[0] != (band{400000000, 470000000}) {
			t.Fatalf("%s: modello con altri parametri", id)
		}
		if x.rt18 {
			// stessa voce della RT18 di CHIRP, parametro per parametro
			b := t18o(genByID["rt-rt18"]).spec
			if !bytes.Equal(sp.magic, b.magic) || sp.preDelay != 150*time.Millisecond || len(sp.fingers) != 1 || !bytes.Equal(sp.fingers[0], []byte{0x06}) ||
				sp.preDelay != b.preDelay || sp.noAck != b.noAck || sp.block != b.block {
				t.Fatalf("%s: non è la voce della RT18", id)
			}
		}
		radio := bytes.Repeat([]byte{0xFF}, 0x3F0)
		// canale 1 (0x0010): 462,5625 MHz in BCD, tono 67,0, opzioni EF (in scansione, bit 3 a 1, stretta)
		copy(radio[0x10:], []byte{0x50, 0x62, 0x25, 0x46, 0x50, 0x62, 0x25, 0x46, 0x70, 0x06, 0x70, 0x06, 0xEF, 0xFF, 0xFF, 0xFF})
		// canale 9 (0x0090): 446,10625 MHz, D026N, opzioni E7 (bit 3 a 0)
		copy(radio[0x90:], []byte{0x25, 0x06, 0x61, 0x44, 0x25, 0x06, 0x61, 0x44, 0x26, 0x80, 0x26, 0x80, 0xE7, 0xFF, 0xFF, 0xFF})
		// canale 16 (0x0100): 440,0000 MHz (non è un canale fisso), fuori dalla scansione, larga
		copy(radio[0x100:], []byte{0x00, 0x00, 0x00, 0x44, 0x00, 0x00, 0x00, 0x44, 0xFF, 0xFF, 0xFF, 0xFF, 0xFB, 0xFF, 0xFF, 0xFF})
		for k := 0x3C0; k < 0x3D0; k++ { // impostazioni: valori qualsiasi, da ritrovare intatti
			radio[k] = byte(k)
		}
		type want struct {
			i         int
			rx        int64
			rt        string
			scan, nar bool
			bit3      bool
		}
		for _, w := range []want{{0, 462562500, "67.0", true, true, true}, {8, 446106250, "D026N", true, true, false}, {15, 440000000, "", false, false, true}} {
			g := m.Fam.Get(m, radio, w.i)
			// bit 3 delle opzioni a 1: potenza alta; nella RT18 di CHIRP, e quindi nella RT618,
			// lo stesso bit a 1 vuol dire potenza bassa (retevis_rt18.py)
			bit3 := g != nil && g.Power == 0
			if x.rt18 {
				bit3 = g != nil && g.Power == 2
			}
			if g == nil || g.Rx != w.rx || g.Tx != w.rx || g.TxOff || g.RxTone != w.rt || g.TxTone != w.rt || g.Scan != w.scan || g.Narrow != w.nar || bit3 != w.bit3 {
				t.Fatalf("%s canale %d: %+v", id, w.i+1, g)
			}
		}
		if m.Fam.Get(m, radio, 1) != nil {
			t.Fatalf("%s: canale libero letto come occupato", id)
		}
		ident := []byte("SMP558\x00\x00")
		if x.rt18 {
			ident = []byte{0x06, 0, 0, 0, 0, 0, 0, 0}
		}
		echoes := []bool{false, true}
		if x.rt18 {
			echoes = []bool{false}
		}
		for _, echo := range echoes {
			esp := *sp
			esp.echo = echo // la radio simulata rimanda (o no) i byte ricevuti
			e := newRBEmu(&esp, radio)
			var tx, rx, wtx, wrx, img []byte
			step := func(send, reply []byte) {
				wtx = append(wtx, send...)
				if echo {
					wrx = append(wrx, send...)
				}
				wrx = append(wrx, reply...)
			}
			hello := func() {
				step(append([]byte{0x02}, x.cmd...), []byte{0x06})
				step([]byte{0x02}, ident)
				step([]byte{0x06}, []byte{0x06})
				if x.rt18 {
					step([]byte{0x05}, radio[0x3B0:0x3B6])
					step([]byte{0x06}, []byte{0x06})
				}
			}
			emuRunRec(e, &tx, &rx, func() {
				var err error
				if img, _, err = m.Fam.Download(context.Background(), m, "EMU", nop); err != nil {
					t.Fatalf("%s (eco %v): lettura: %v", id, echo, err)
				}
			})
			if !bytes.Equal(img, radio) {
				t.Fatalf("%s (eco %v): lettura diversa dalla memoria della radio", id, echo)
			}
			hello()
			for a := 0; a < 0x3F0; a += 8 {
				step([]byte{'R', byte(a >> 8), byte(a), 8}, append([]byte{'W', byte(a >> 8), byte(a), 8}, radio[a:a+8]...))
			}
			step([]byte{'b'}, nil)
			if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
				t.Fatalf("%s (eco %v): dialogo di lettura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", id, echo, len(tx), len(wtx), len(rx), len(wrx))
			}
			if sp.echo {
				t.Fatalf("%s: l'eco riconosciuto in una sessione è rimasto nel modello", id)
			}
			// canale 16 (libero da vincoli) modificato: tono e scansione
			mod := *m.Fam.Get(m, img, 15)
			mod.RxTone, mod.TxTone, mod.Scan = "88.5", "88.5", true
			if err := m.Fam.Set(m, img, 15, &mod); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(img[0x100:0x10C], []byte{0x00, 0x00, 0x00, 0x44, 0x00, 0x00, 0x00, 0x44, 0x85, 0x08, 0x85, 0x08}) || img[0x10C]&0x10 != 0 {
				t.Fatalf("%s: canale modificato scritto come % X", id, img[0x100:0x110])
			}
			tx, rx, wtx, wrx = nil, nil, nil, nil
			emuRunRec(e, &tx, &rx, func() {
				if _, err := m.Fam.Upload(context.Background(), m, "EMU", img, nop); err != nil {
					t.Fatalf("%s (eco %v): scrittura: %v", id, echo, err)
				}
			})
			hello()
			for a := 0; a < 0x3F0; a += 8 {
				step(append([]byte{'W', byte(a >> 8), byte(a), 8}, img[a:a+8]...), []byte{0x06})
			}
			step([]byte{'b'}, nil)
			if !bytes.Equal(tx, wtx) || !bytes.Equal(rx, wrx) {
				t.Fatalf("%s (eco %v): dialogo di scrittura diverso dalla scheda (%d/%d byte mandati, %d/%d ricevuti)", id, echo, len(tx), len(wtx), len(rx), len(wrx))
			}
			if got := e.image(); !bytes.Equal(got, img) || !bytes.Equal(got[0x3B0:], radio[0x3B0:]) {
				t.Fatalf("%s (eco %v): memoria della radio diversa dopo la scrittura (o impostazioni toccate)", id, echo)
			}
		}

		// canali fissi (FRS o PMR446), come nei modelli di CHIRP della stessa famiglia
		fixed := map[string]int{"frs16": 0, "pmr": 8}
		if i, ok := fixed[x.lock]; ok {
			old := m.Fam.Get(m, radio, i)
			chg := *old
			chg.Rx, chg.Tx = 440000000, 440000000
			lk := m.Fam.(t18Fam)
			if lk.Locked(m, i, old, &chg) == nil || lk.Locked(m, i, old, nil) == nil {
				t.Fatalf("%s: un canale fisso si lascia cambiare o cancellare", id)
			}
			same := *old
			same.RxTone = "88.5"
			if err := lk.Locked(m, i, old, &same); err != nil {
				t.Fatalf("%s: il tono di un canale fisso non si lascia cambiare: %v", id, err)
			}
		} else if err := m.Fam.(t18Fam).Locked(m, 0, m.Fam.Get(m, radio, 0), nil); err != nil {
			t.Fatalf("%s: canale non cancellabile: %v", id, err)
		}

		// impostazioni: la tabella del modello di CHIRP, senza le voci nascoste nella finestra della gemella
		tb := settingsFor(id, radio)
		if tb == nil || !strings.HasPrefix(tb.Source, "CHIRP+") {
			t.Fatalf("%s: tabella delle impostazioni assente", id)
		}
		keys := map[string]bool{}
		for _, d := range tb.Settings {
			keys[d.Key] = true
		}
		wantKeys := []string{"squelchlevel", "timeouttimer", "scanmode", "batterysaver", "beep", "voxlevel", "voxdelay"}
		var gone []string
		switch id {
		case "rt-rb635":
			wantKeys, gone = append(wantKeys, "voiceprompt"), []string{"vox", "sidekey2"}
		case "rt-rt618":
			wantKeys = append(wantKeys, "rt18_password")
		default:
			gone = []string{"sidekey2", "sidekey2S", "voiceprompt"}
		}
		for _, k := range wantKeys {
			if !keys[k] {
				t.Fatalf("%s: manca la voce %s", id, k)
			}
		}
		for _, k := range gone {
			if keys[k] {
				t.Fatalf("%s: la voce %s è nascosta nel programma e non va mostrata", id, k)
			}
		}
		if len(keys) != len(wantKeys) {
			t.Fatalf("%s: %d voci, attese %d", id, len(keys), len(wantKeys))
		}
	}

	// RT618: una password di programmazione già presente non ferma né la lettura né la scrittura
	m := genByID["rt-rt618"]
	locked := bytes.Repeat([]byte{0xFF}, 0x3F0)
	copy(locked[0x10:], []byte{0x25, 0x06, 0x00, 0x44, 0x25, 0x06, 0x00, 0x44, 0xFF, 0xFF, 0xFF, 0xFF, 0xEF, 0xFF, 0xFF, 0xFF})
	copy(locked[0x3B0:], []byte{1, 2, 3, 4, 5, 6})
	pwThrough447(t, m, m.Fam.(t18Fam).emu(m, locked), 0x3B0, []byte{1, 2, 3, 4, 5, 6}, func(mem []byte) {
		if err := m.Fam.Set(m, mem, 5, &Chan{Rx: 446093750, Tx: 446093750, Narrow: true, Scan: true, Power: 2}); err != nil {
			t.Fatal(err)
		}
	})
}

// Una radio che non risponde, con un cavo che rimanda i byte inviati: l'eco del saluto
// non va preso per una risposta
func TestT18Twin448EchoOnly(t *testing.T) {
	m := genByID["rt-rt17"]
	old := openPortFunc
	defer func() { openPortFunc = old }()
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		go func() {
			for {
				c, err := emuRead(b, 1)
				if err != nil {
					return
				}
				b.Write(c)
			}
		}()
		return a, nil
	}
	sp := *t18o(m).spec
	sp.to = 200 * time.Millisecond
	_, err := rbDownload(context.Background(), "EMU", 9600, &sp, func(int, int, string) {})
	if err == nil || !strings.Contains(err.Error(), "non risponde") {
		t.Fatalf("errore atteso «la radio non risponde», avuto %v", err)
	}
}
