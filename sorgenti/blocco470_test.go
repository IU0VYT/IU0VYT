//go:build !windows

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
)

// 4.70: immagini di prova di CHIRP con la variante nel nome
func init() {
	chirpTestImage["qs-uvk5-dondji"] = "Quansheng_UV-K5_Dondji.img"
	chirpTestImage["kw-tmd710-clone"] = "Kenwood_TM-D710_CloneMode.img"
	chirpTestImage["kw-tmd710g-clone"] = "Kenwood_TM-D710G_CloneMode.img"
}

// chirpEncodeFix (solo prove): le due differenze volute da dondji.py (vedi in
// testa a drv_dondji.go). 1) Canale scritto in una posizione vuota: CHIRP lascia
// a 1 i bit che non scrive (blocco della trasmissione, canale occupato, inversione,
// byte 13 e 15), qui il record parte da zero. 2) Modulazione: quella del canale
// se la frequenza non cambia, AM nella banda aerea; CHIRP la porta sempre a FM
// perché il confronto gli passa solo FM / NFM.
func (f dondjiFam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if f.empty(out, i) || f.empty(ref, i) {
			continue
		}
		r := f.rec(ref, i)
		if f.empty(base, i) {
			r[12] &= 0x1E
			r[13], r[15] = 0, 0
		}
		if mod := f.rec(out, i)[11] >> 4; mod != 0 {
			r[11] = mod<<4 | r[11]&0x0F
			if mod == 2 {
				r[12] &^= 0x02
			}
		}
	}
}

// Dondji via cavo: la scrittura si ferma a 0x90FF, impostazioni e taratura della
// radio restano com'erano; con un altro firmware non si legge e non si scrive
func TestDondjiCable470(t *testing.T) {
	m := genByID["qs-uvk5-dondji"]
	f := m.Fam.(dondjiFam)
	radio := make([]byte, dondjiReadSize)
	for i := range radio {
		radio[i] = byte(i*7 + i>>8)
	}
	e := f.emu(m, radio).(*uvk5Emu)
	nop := func(int, int, string) {}
	emuRun(e, func() {
		img, _, err := f.Download(context.Background(), m, "COMx", nop)
		if err != nil || !bytes.Equal(img, radio) {
			t.Fatalf("lettura: %v", err)
		}
		for i := range img {
			img[i] ^= 0x5A
		}
		if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
			t.Fatal(err)
		}
		got := e.image()
		if !bytes.Equal(got[:0x9100], img[:0x9100]) {
			t.Error("zona dei canali non scritta per intero")
		}
		if !bytes.Equal(got[0x9100:], radio[0x9100:]) {
			t.Error("scritto oltre 0x90FF (impostazioni o taratura)")
		}
	})
	e.fw = "F4HWN v5.3.1"
	emuRun(e, func() {
		if _, _, err := f.Download(context.Background(), m, "COMx", nop); err == nil {
			t.Error("letto con un altro firmware")
		}
		if _, err := f.Upload(context.Background(), m, "COMx", radio, nop); err == nil {
			t.Error("scritto con un altro firmware")
		}
	})
}

// chirpInvalid (solo prove): combinazioni di toni che la radio non ha (anche
// CHIRP le rifiuta); le copre TestTMD710Clone470
func (f tmd710Fam) chirpInvalid(m *genModel, c *Chan) bool {
	t, _ := genToneParse(c.TxTone)
	r, _ := genToneParse(c.RxTone)
	return !f.toneOK(t, r)
}

// chirpEncodeFix (solo prove): AM resta se la frequenza non cambia, e un canale
// nuovo nella banda aerea nasce in AM; al confronto CHIRP riceve solo FM / NFM
func (f tmd710Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if !f.empty(out, i) && !f.empty(ref, i) && f.rec(out, i)[5] == 2 {
			f.rec(ref, i)[5] = 2
		}
	}
}

// Kenwood TM-D710 / TM-D710G in modo clone: canali, toni, AM, cavo, modello sbagliato
func TestTMD710Clone470(t *testing.T) {
	chirpDir(t)
	for _, id := range []string{"kw-tmd710-clone", "kw-tmd710g-clone"} {
		g := id == "kw-tmd710g-clone"
		good := []*Chan{
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0 Monte", Scan: true},
			{Rx: 433500000, Tx: 433500000, TxTone: "123.0", RxTone: "123.0", Name: "TSQL", Narrow: true},
			{Rx: 430100000, Tx: 435100000, TxTone: "D023N", RxTone: "D023N", Name: "DCS", Scan: true},
			{Rx: 145500000, Tx: 435500000, Name: "SPLIT", Scan: true},
			{Rx: 118100000, Tx: 118100000, Name: "TWR", Scan: true},
			{Rx: 1299995000, Tx: 1299995000, Name: "", Scan: true},
		}
		bad := []*Chan{
			{Rx: 117995000, Tx: 117995000, Scan: true},
			{Rx: 600000000, Tx: 600000000, Scan: true},
			{Rx: 145000000, Tx: 60000000, Scan: true},
			{Rx: 145000000, Tx: 145000000, TxTone: "159.8", Scan: true},
			{Rx: 145000000, Tx: 145000000, TxTone: "D023I", RxTone: "D023I", Scan: true},
			{Rx: 145000000, Tx: 145000000, RxTone: "88.5", Scan: true},
			{Rx: 145000000, Tx: 145000000, TxTone: "D023N", RxTone: "D754N", Scan: true},
			{Rx: 145000000, Tx: 145000000, TxOff: true, Scan: true},
			{Rx: 145000000, Tx: 145000000, Name: "è", Scan: true},
		}
		if g {
			good = append(good,
				&Chan{Rx: 145000000, Tx: 145000000, TxTone: "77.0", RxTone: "203.5", Name: "T-T", Scan: true},
				&Chan{Rx: 145000000, Tx: 145000000, TxTone: "100.0", RxTone: "D023N", Name: "T-D", Scan: true},
				&Chan{Rx: 145000000, Tx: 145000000, TxTone: "D754N", RxTone: "67.0", Name: "D-T", Scan: true})
		} else {
			bad = append(bad,
				&Chan{Rx: 145000000, Tx: 145000000, TxTone: "77.0", RxTone: "203.5", Scan: true},
				&Chan{Rx: 145000000, Tx: 145000000, TxTone: "100.0", RxTone: "D023N", Scan: true})
		}
		m, img := giro455(t, id, 90, good, bad)
		f := m.Fam.(tmd710Fam)
		_, offs, sstep := f.pos(m)
		// canale 4·90+1: banda aerea, nato in AM; cambia nome: resta AM; cambia banda: FM
		n := 4*90 + 1
		if f.rec(img, n)[5] != 2 || f.cmap(img, n)[0] != 0 {
			t.Errorf("%s: canale aereo %d: modo %d, banda %d", id, n, f.rec(img, n)[5], f.cmap(img, n)[0])
		}
		c := f.Get(m, img, n)
		c.Name = "TORRE"
		if err := f.Set(m, img, n, c); err != nil || f.rec(img, n)[5] != 2 {
			t.Errorf("%s: AM non conservata (%v)", id, err)
		}
		c.Rx, c.Tx = 145000000, 145000000
		if err := f.Set(m, img, n, c); err != nil || f.rec(img, n)[5] != 0 || f.cmap(img, n)[0] != 5 {
			t.Errorf("%s: canale portato in VHF: modo %d, banda %d (%v)", id, f.rec(img, n)[5], f.cmap(img, n)[0], err)
		}
		// split: frequenza di trasmissione nel campo dello scostamento e passo che la raggiunge
		r := f.rec(img, 3*90+1)
		if r[6]&0x0F != 4 || binary.LittleEndian.Uint32(r[offs:]) != 435500000 || r[sstep] != 0 {
			t.Errorf("%s: split: % X", id, r)
		}
		// salto nella scansione
		if f.cmap(img, 90+1)[1] != 1 || f.cmap(img, 1)[1] != 0 {
			t.Errorf("%s: salto nella scansione", id)
		}
		// la scheda dell'altro modello non legge e non scrive
		other := genByID["kw-tmd710-clone"]
		if !g {
			other = genByID["kw-tmd710g-clone"]
		}
		e := emuFor(other, make([]byte, tmd710o(other).size)).(*tmd710Emu)
		before := e.image()
		emuRun(e, func() {
			if _, _, err := f.Download(context.Background(), m, "EMU", func(int, int, string) {}); err == nil {
				t.Errorf("%s: letta la radio dell'altro modello", id)
			}
			if _, err := f.Upload(context.Background(), m, "EMU", img, func(int, int, string) {}); err == nil {
				t.Errorf("%s: scritta la radio dell'altro modello", id)
			}
		})
		if !bytes.Equal(before, e.image()) {
			t.Errorf("%s: memoria dell'altro modello toccata", id)
		}
	}
	if tmd710SplitStep(145612500) != 4 || tmd710SplitStep(145006250) != 1 || tmd710SplitStep(118008330) != 2 || tmd710SplitStep(145001000) != 0 {
		t.Error("passo dello split")
	}
}
