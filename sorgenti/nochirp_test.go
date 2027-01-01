//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Modelli ricavati dai programmi dei costruttori (non presenti in CHIRP): lettura,
// modifica e scrittura via cavo con la radio simulata; la memoria finale deve
// contenere esattamente le modifiche fatte.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func noChirpBase(t *testing.T, m *genModel) []byte {
	// 4.73: deltafw ha la memoria di F4HWN 4.x: con CHIRP l'immagine di prova di quella classe
	if m.ID == deltaID {
		if d := os.Getenv("CHIRP_DIR"); d != "" {
			if b, err := os.ReadFile(filepath.Join(d, "tests/images", "Quansheng_UV-K5_egzumer.img")); err == nil {
				if mem, _ := splitImg(b); len(mem) >= genMinSize(m) {
					return mem[:genMinSize(m)]
				}
			}
		}
		return bytes.Repeat([]byte{0xFF}, genMinSize(m))
	}
	if _, uv17 := m.Opt.(*uv17Opt); uv17 && os.Getenv("CHIRP_DIR") != "" {
		d := os.Getenv("CHIRP_DIR")
		// immagine di prova di CHIRP della classe con la stessa mappa
		for _, n := range []string{"Baofeng_UV-17ProGPS.img", "Baofeng_UV-17Pro.img"} {
			if b, err := os.ReadFile(filepath.Join(d, "tests/images", n)); err == nil {
				mem, _ := splitImg(b)
				if lf, ok := m.Fam.(interface{ layout(m *genModel) *bwEl }); ok && len(mem) >= lf.layout(m).ByteLen() {
					return mem
				}
			}
		}
	}
	size := 0
	switch o := m.Opt.(type) {
	case *uv17Opt:
		size = o.total
	case *rt900Opt:
		size = o.memsize
	case *jc8810Opt: // 4.18: Radtel RT-330 e RT-400
		size = o.memsize
	case *h777Opt:
		size = o.memsize
	case *h777v4Opt: // 4.47: Retevis B3B, B63B, RT22P, RT622P
		size = o.memsize
	case *t18Opt: // 4.47: Retevis B3H, B63H, RB647, RT68H, RT668H, NR10, NR610
		size = o.spec.memsize
	case *rt21Opt: // 4.90: famiglia «PHOGR» di Retevis
		size = o.spec.memsize
	case *rb65Opt: // 4.47: Retevis RB65
		size = o.spec.memsize
	case *rt22Opt:
		size = o.memsize
	case *bfdOpt:
		size = bfdMemsize
	case *t17Opt:
		size = o.memsize()
	case *dm5kOpt:
		size = dm5kSize()
	case *rt4dOpt: // 4.20: Radtel RT-4D, RT-6D, RT-1000 Pro (4.44: con il blocco delle impostazioni in coda)
		size = rt4dSizeCfg
	case *rt5dOpt: // 4.21: Radtel RT-5D
		size = rt5dSize()
	case *rt480Opt: // 4.22: Radtel RT-480 e RT-68
		size = rt480Size()
	case *rt830Opt: // 4.22: Radtel RT-830 e RT-850
		size = o.size()
	case *rt13Opt: // 4.23: Radtel RT-13
		size = rt13Size
	case *rt69Opt: // 4.23: Radtel RT-69 GPS
		size = rt69Size
	case *auctusOpt: // 4.26: Retevis RB39 e RB639
		size = auctusSize
	case *wltOpt: // 4.27: Retevis C6, C66 e Radioddity Echo
		size = o.size()
	case *wfOpt: // 4.28: Radioddity UB15-G, DB-35G e DB35-UV
		size = o.size(m)
	case *tdh8Opt: // 4.29: modelli del programma TIDRadioCPS del 2026 (identificativo + 0x0000-0x1F3F)
		size = 8 + (o.memsize+0x1F)/0x20*0x20
	case *tdqOpt: // 4.30: TIDRADIO dei programmi TD-FRS / TD-PMR e TD-M2Pro
		_ = o
		size = tdqSize
	}
	mem := bytes.Repeat([]byte{0xFF}, size)
	if o, ok := m.Opt.(*wfOpt); ok { // memoria vuota come la scrive il programma; impostazioni: squelch 3, TOT 180 s, suono dei tasti
		mem = make([]byte, size)
		for i := 0; i < m.Slots; i++ {
			copy(mem[i*o.page+8:], []byte{0xFF, 0xFF, 0xFF, 0xFF})
			if o.name >= 0 {
				copy(mem[i*o.page+o.name:], "        ")
			}
		}
		mem[o.param(m)], mem[o.param(m)+1] = 3, 0x0B
	}
	if o, ok := m.Opt.(*wltOpt); ok { // gamma dichiarata dalla radio: tutta quella del modello; modello e area 0
		putBCDLE(mem[o.rng():o.rng()+2], m.Bands[0].Lo/100000)
		putBCDLE(mem[o.rng()+2:o.rng()+4], m.Bands[len(m.Bands)-1].Hi/100000)
		mem[o.rng()+4], mem[o.rng()+5] = 0, 0
	}
	if _, ok := m.Opt.(*auctusOpt); ok { // dati di sistema come li manda la radio (9 byte)
		mem = make([]byte, auctusSize)
		copy(mem[auctusSys:], []byte{9, 6, 0, 1, 2, 1, 1, 0, 2, 1})
		mem = auctusFam{}.emu(m, mem).image() // con la versione e il paese che la radio dichiara
	}
	if _, ok := m.Opt.(*drOpt); ok {
		mem = drSynthImage()
	}
	if _, ok := m.Fam.(ijvFam); ok { // 4.13: firmware IJV
		mem = ijvSynthImage(m)
	}
	if _, ok := m.Opt.(*rdtyOpt); ok {
		mem = rdtySynthImage(m)
	}
	if _, ok := m.Opt.(*tytOpt); ok {
		mem = tytSynthImage()
	}
	if _, ok := m.Fam.(ogdFam); ok { // 4.16: OpenGD77 (memoria vuota: nessun canale valido)
		mem = bytes.Repeat([]byte{0xFF}, ogdSize)
		for b := 0; b < 8; b++ {
			copy(mem[ogdBank(b):], make([]byte, 16))
		}
		copy(mem[rdtyZoneTab:], make([]byte, 32))
	}
	if _, ok := m.Opt.(*kwlOpt); ok { // 4.17: Kenwood programmate un canale per volta (4.79: anche kwlLateFam)
		mem = kwlBlank(m)
	}
	if b, ok := m.Fam.(interface{ blankImg(*genModel) []byte }); ok { // 4.41: radio «live» con immagine propria
		mem = b.blankImg(m)
	}
	if _, ok := m.Fam.(rt68dFam); ok { // 4.87: una radio ha sempre il blocco dell'identità (senza, è una scheda nuova)
		rt68dPutStr(mem[rt68dOff[1]:], 16, m.Model)
	}
	if _, ok := m.Fam.(rt83Fam); ok { // 4.88: memoria come quella dei file di fabbrica (modello, gamma, zone)
		return rt83SynthImage()
	}
	if _, ok := m.Fam.(ra619Fam); ok { // 4.103: RA619, i canali non si creano: memoria di una radio di fabbrica (inventata)
		return newRa619Emu(nil).image()
	}
	if _, ok := m.Fam.(kdrFam); ok { // 4.103: famiglia Kydera, i canali non si creano: memoria di prova inventata
		return m.Fam.(kdrFam).emu(m, nil).image()
	}
	if _, ok := m.Fam.(rt80Fam); ok { // 4.104: Retevis RT80, sola lettura: memoria di prova inventata
		return m.Fam.(rt80Fam).emu(m, nil).image()
	}
	if _, ok := m.Fam.(hd1Fam); ok { // 4.103: Ailunce HD1, si scrive solo una memoria letta da una radio: memoria di prova inventata
		return m.Fam.(hd1Fam).emu(m, nil).image()
	}
	if _, ok := m.Fam.(rt97Fam); ok { // 4.95: ripetitore RT97, memoria vuota senza la gamma dichiarata
		mem = bytes.Repeat([]byte{0xFF}, rt97sSize)
	}
	if _, ok := m.Fam.(fagciFam); ok { // 4.18: firmware R3b0rn di fagci (EEPROM originale di 8 KiB)
		mem = fagciBlank(2)
	}
	if f, ok := m.Fam.(iradioFam); ok { // 4.19: Radtel RT-817A / RT-871A
		mem = bytes.Repeat([]byte{0xFF}, f.proto().size)
	}
	switch m.Fam.(type) { // 4.15: firmware nicFW
	case nicfwFam:
		mem = nicfwTestImg(true)
	case nicfw880Fam:
		mem = bytes.Repeat([]byte{0xFF}, nicfw880Size)
		binary.LittleEndian.PutUint16(mem[nicfw880SetAt:], 0xABC6)
	}
	first := &Chan{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20"}
	if m.NameMax == 0 {
		first.Name = ""
	}
	if !m.inBands(first.Rx) { // 4.23: radio che rifiutano le frequenze fuori banda (Radtel RT-13, solo UHF)
		first.Rx, first.Tx = m.Bands[0].Lo+500000, m.Bands[0].Lo+500000
	}
	if err := m.Fam.Set(m, mem, 0, first); err != nil {
		t.Fatal(err)
	}
	return mem
}

func TestNoChirpModels(t *testing.T) {
	n := 0
	for _, m := range genModels {
		if !m.NoChirp {
			continue
		}
		n++
		m := m
		t.Run(m.ID, func(t *testing.T) {
			base := noChirpBase(t, m)
			emu := genEmuFor(m, base)
			old := openPortFunc
			openPortFunc = func(name string, baud int) (Port, error) {
				a, b := newPipe()
				a.baud = baud
				go emu.serve(b)
				return a, nil
			}
			defer func() { openPortFunc = old }()
			got, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, emu.image()) {
				t.Fatal("lettura diversa dalla memoria della radio")
			}
			if ro, ok := m.Fam.(interface{ readOnly(*genModel) bool }); ok && ro.readOnly(m) {
				// 4.103: scheda in sola lettura: la scrittura deve fermarsi senza toccare la radio
				if _, err := m.Fam.Upload(context.Background(), m, "COM7", got, noProg); err == nil || !bytes.Equal(emu.image(), got) {
					t.Fatalf("scheda in sola lettura: errore %v", err)
				}
				return
			}
			chs := genChans(m, got)
			for _, e := range chirpEdits(m, got) {
				chs[e.N] = e.Chan
			}
			rep := &Report{}
			want, err := genWrite(m, got, chs, rep)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(emu.image(), want) {
				t.Fatal("memoria della radio diversa da quella scritta")
			}
			for i, c := range chs {
				g := m.Fam.Get(m, want, i)
				_, tyt := m.Opt.(*tytOpt)
				if _, rt68d := m.Fam.(rt68dFam); rt68d {
					tyt = true // 4.87: anche RT68D / P4 (il programma del costruttore vuole un nome per ogni canale)
				}
				if _, rt83 := m.Fam.(rt83Fam); rt83 {
					tyt = true // 4.88: anche RT83
				}
				if tyt && c != nil && c.Name == "" && g != nil && g.Name == fmt.Sprintf("CH %d", i+1) {
					g.Name = "" // la DM-1701 vuole un nome: si usa «CH n»
				}
				if c == nil && g != nil || c != nil && (g == nil || g.Rx != c.Rx || g.Name != c.Name || g.TxTone != c.TxTone || g.RxTone != c.RxTone) {
					t.Fatalf("canale %d: scritto %+v, riletto %+v", i, c, g)
				}
			}
		})
	}
	if n == 0 {
		t.Skip("nessun modello")
	}
}

// la radio che si identifica con un altro modello viene rifiutata
func TestNoChirpWrongModel(t *testing.T) {
	m := genByID["bf-uv25plus"]
	other := genByID["bf-ar152pro"]
	emu := genEmuFor(other, noChirpBase(t, other))
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		go emu.serve(b)
		return a, nil
	}
	defer func() { openPortFunc = old }()
	_, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("AR152")) {
		t.Fatalf("errore atteso, ottenuto %v", err)
	}
}
