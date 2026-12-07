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
	"testing"
)

// chirpEncodeFix (solo prove), IC-2720H: il passo di sintonia di un canale
// modificato qui resta, CHIRP lo riporta a 5 kHz
func (f ic2720Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, base, i) != nil && f.Get(m, ref, i) != nil {
			st := f.rec(i).F("tuning_step")
			if st.Int(out) == st.Int(base) {
				st.SetInt(ref, st.Int(base))
			}
		}
	}
}

// chirpEncodeFix (solo prove), IC-2300H: CHIRP memorizza ogni canale con il
// passo di 5 kHz, anche una frequenza che non ne è multipla (145,6125 MHz
// diventa 145,610); qui si usa un passo di cui frequenza e scostamento sono
// multipli (quello del canale, se va bene)
func (f ic2300Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		if f.Get(m, out, i) == nil || f.flg(i).F("empty").Bool(ref) {
			continue
		}
		r := f.rec(i)
		so, sr := r.F("tuning_step").Int(out), r.F("tuning_step").Int(ref)
		if so == sr || sr >= int64(len(ic2300Steps)) {
			continue
		}
		// stessa frequenza (a meno del troncamento di CHIRP) e stesso scostamento
		fo, fr := r.F("frequency").Int(out)*ic2300Steps[so], r.F("frequency").Int(ref)*ic2300Steps[sr]
		if d := fo - fr; d >= 0 && d < ic2300Steps[sr] {
			for _, k := range []string{"frequency", "offset", "tuning_step"} {
				r.F(k).SetInt(ref, r.F(k).Int(out))
			}
		}
	}
}

func init() { chirpTestImage["ic-id800h"] = "Icom_ID-800H_v2.img" }

// chirpRefFix (solo prove): il salto «P» di Icom (canale escluso anche dalla
// scansione programmata) qui è un canale fuori dalla scansione
func (ic2820Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) {
	if c != nil && c.Skip == "P" {
		c.Scan = false
	}
}
func (ic208Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) { ic2820Fam{}.chirpRefFix(m, g, c) }
func (id800Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) { ic2820Fam{}.chirpRefFix(m, g, c) }
func (id5100Fam) chirpRefFix(m *genModel, g *Chan, c *chirpChan) {
	ic2820Fam{}.chirpRefFix(m, g, c)
}

// chirpEncodeFix (solo prove), IC-2820H: un canale in modo digitale DV qui
// resta DV quando lo si modifica, CHIRP lo riporta in FM
func (f ic2820Fam) chirpEncodeFix(m *genModel, base, ref, out []byte) {
	for i := 0; i < m.Slots; i++ {
		md := f.rec(i).F("mode")
		if f.Get(m, base, i) != nil && f.Get(m, ref, i) != nil && md.Int(base) == 4 && md.Int(out) == 4 && md.Int(ref) <= 1 {
			md.SetInt(ref, 4)
		}
	}
}

// 4.53: veicolari Icom (il confronto byte per byte con CHIRP è nelle prove
// TestChirp*; qui i casi che quelle non toccano e il collegamento via cavo)
func TestIcomVeicolari453(t *testing.T) {
	ctx := context.Background()
	nop := func(int, int, string) {}
	for _, id := range []string{"ic-2100h", "ic-2200h", "ic-208h", "ic-2720h", "ic-2300h", "ic-2820h", "ic-id800h", "ic-id4100"} {
		m := genByID[id]
		o, ok := icomOptOf(m)
		if m == nil || !ok || m.NoChirp || !m.NoTxOff || !m.HasScan {
			t.Fatalf("%s: dati del modello", id)
		}
		if _, no := m.Fam.(interface{ noIdent() }); no {
			t.Fatalf("%s: le Icom passano da «Identifica» (richiesta del modello)", id)
		}
		img := loadImg(t, chirpImageFor(t, m))
		if len(img) != o.size {
			t.Fatalf("%s: immagine di %d byte, attesi %d", id, len(img), o.size)
		}
		for i := 0; i < m.Slots; i++ {
			_ = m.Fam.Set(m, img, i, nil)
			if m.Fam.Get(m, img, i) != nil {
				t.Fatalf("%s: canale %d non cancellato", id, i)
			}
		}
		dcs, named := len(m.DCS) > 0, m.NameMax > 0
		nm := func(s string) string {
			if named {
				return s
			}
			return ""
		}
		pw := func(k int) int { return m.Powers[k%len(m.Powers)].Sem }
		chs := []*Chan{
			{Rx: 145500000, Tx: 145500000, Scan: true, Name: nm("S20"), Power: pw(0)},
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: nm("R0"), Power: pw(1)},
			{Rx: 145612500, Tx: 145012500, TxTone: "123.0", RxTone: "123.0", Name: nm("TSQL"), Power: pw(2)},
			{Rx: 146520000, Tx: 146520000, TxTone: "254.1", Scan: true, Narrow: m.Narrow, Power: pw(3)},
		}
		if dcs {
			chs = append(chs, &Chan{Rx: 145212500, Tx: 145212500, TxTone: "D754I", RxTone: "D754N", Scan: true, Name: nm("DCS"), Power: pw(0)})
		}
		for k, c := range chs {
			n := k*7 + 1
			if err := m.Fam.Set(m, img, n, c); err != nil {
				t.Fatalf("%s canale %d: %v", id, n, err)
			}
			if g := m.Fam.Get(m, img, n); g == nil || *g != *c {
				t.Fatalf("%s canale %d riletto diverso: %+v / %+v", id, n, g, c)
			}
		}
		if m.Fam.Get(m, img, 0) != nil || m.Fam.Get(m, img, m.Slots-1) != nil {
			t.Errorf("%s: canale vuoto letto come occupato", id)
		}
		bad := []*Chan{
			{Rx: 145500000, Tx: 145500000, RxTone: "88.5"},
			{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "100.0"},
			{Rx: 145500000, Tx: 145500000, TxTone: "88.5", RxTone: "D023N"},
		}
		if id == "ic-id4100" { // ha anche i toni diversi nei due versi
			bad = bad[:1]
		}
		bad = append(bad, &Chan{Rx: 145500100, Tx: 145500100})
		if !dcs {
			bad = append(bad, &Chan{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D023N"})
		}
		before := append([]byte{}, img...)
		for _, c := range bad {
			if err := m.Fam.Set(m, img, 40, c); err == nil {
				t.Errorf("%s: canale non valido accettato: %+v", id, c)
			}
		}
		if !bytes.Equal(before, img) {
			t.Errorf("%s: un canale rifiutato ha lasciato tracce", id)
		}
		// spostamento, cancellazione e canale nuovo nello stesso posto
		m.Fam.PutRec(m, img, 50, m.Fam.Rec(m, img, 8))
		if a, b := m.Fam.Get(m, img, 8), m.Fam.Get(m, img, 50); a == nil || b == nil || *a != *b {
			t.Errorf("%s: canale spostato diverso: %+v / %+v", id, a, b)
		}
		if err := m.Fam.Set(m, img, 8, nil); err != nil || m.Fam.Get(m, img, 8) != nil {
			t.Errorf("%s: canale non cancellato", id)
		}
		if err := m.Fam.Set(m, img, 8, chs[0]); err != nil {
			t.Fatal(err)
		}
		if g := m.Fam.Get(m, img, 8); g == nil || *g != *chs[0] {
			t.Errorf("%s: canale nuovo dopo la cancellazione %+v", id, g)
		}
		// canale simplex modificato: lo scostamento che c'era resta memorizzato
		rec := append([]byte{}, m.Fam.Rec(m, img, 15)...)
		c2 := *chs[2]
		c2.Tx = c2.Rx
		if err := m.Fam.Set(m, img, 15, &c2); err != nil {
			t.Fatal(err)
		}
		if err := m.Fam.Set(m, img, 15, chs[2]); err != nil || !bytes.Equal(rec, m.Fam.Rec(m, img, 15)) {
			t.Errorf("%s: canale tornato com'era ma con dati diversi (%v)", id, err)
		}
		// cavo: lettura e scrittura con la radio simulata
		e := newIcomEmu(o, img)
		icomRun(e, func() {
			got, _, err := m.Fam.Download(ctx, m, "COM9", nop)
			if err != nil || !bytes.Equal(got, img) {
				t.Fatalf("%s: lettura: %v", id, err)
			}
			mod := append([]byte{}, got...)
			if err := m.Fam.Set(m, mod, 20, &Chan{Rx: 145700000, Tx: 145100000, TxTone: "100.0", Scan: true, Name: nm("NEW"), Power: pw(0)}); err != nil {
				t.Fatal(err)
			}
			if _, err := m.Fam.Upload(ctx, m, "COM9", mod, nop); err != nil {
				t.Fatalf("%s: scrittura: %v", id, err)
			}
			if d := diffRanges(e.image(), mod); !bytes.Equal(e.image(), mod) && id != "ic-2200h" {
				t.Errorf("%s: memoria finale diversa: %s", id, d)
			}
			if g := m.Fam.Get(m, e.image(), 20); g == nil || g.Rx != 145700000 || g.TxTone != "100.0" {
				t.Errorf("%s: canale scritto non ritrovato nella radio: %+v", id, g)
			}
			if _, err := m.Fam.Upload(ctx, m, "COM9", mod[:len(mod)-1], nop); err == nil {
				t.Errorf("%s: immagine corta accettata", id)
			}
		})
		// un'altra radio Icom collegata: non si legge e non si scrive
		e = newIcomEmu(icx8xClone, nil)
		icomRun(e, func() {
			if _, _, err := m.Fam.Download(ctx, m, "COM9", nop); err == nil {
				t.Errorf("%s: letta una radio di un altro modello", id)
			}
			if _, err := m.Fam.Upload(ctx, m, "COM9", img, nop); err == nil || e.writes != 0 {
				t.Errorf("%s: scrittura su un altro modello: %v", id, err)
			}
		})
	}
	// IC-2100H: codifica della frequenza a 12,5 kHz e scostamenti non memorizzabili
	m := genByID["ic-2100h"]
	f := ic2100Fam{}
	img := make([]byte, 2016)
	if err := f.Set(m, img, 0, &Chan{Rx: 145612500, Tx: 145012500, Scan: true, Name: "AB-1/2"}); err != nil {
		t.Fatal(err)
	}
	// 1456 | 1 e 2 con il bit dei 12,5 kHz | scostamento 0600 | nome
	if r := f.rec(0).Raw(img); !bytes.Equal(r[:3], []byte{0x14, 0x56, 0x14}) || !bytes.Equal(r[4:6], []byte{0x06, 0x00}) || r[6] != 0xAC || string(r[9:15]) != "AB-1/2" {
		t.Fatalf("IC-2100H: canale % X", r)
	}
	if err := f.Set(m, img, 1, &Chan{Rx: 145600000, Tx: 144988000}); err == nil {
		t.Error("IC-2100H: scostamento di 612 kHz accettato")
	}
	// IC-2300H: il passo segue la frequenza
	m = genByID["ic-2300h"]
	g := ic2300Fam{}
	img = make([]byte, 6304)
	g.flg(3).F("empty").SetBool(img, true)
	if err := g.Set(m, img, 3, &Chan{Rx: 145612500, Tx: 145012500}); err != nil || g.rec(3).F("tuning_step").Int(img) != 1 || g.rec(3).F("frequency").Int(img) != 23298 {
		t.Fatalf("IC-2300H: 145,6125 MHz: %v, passo %d", err, g.rec(3).F("tuning_step").Int(img))
	}
	if err := g.Set(m, img, 3, &Chan{Rx: 145600000, Tx: 145000000}); err != nil || g.Get(m, img, 3).Tx != 145000000 {
		t.Fatalf("IC-2300H: cambio di frequenza: %v", err)
	}
	// ID-5100: tre dimensioni della memoria; toni diversi nei due versi; canale D-STAR nuovo
	m = genByID["ic-id5100"]
	d := id5100Fam{}
	for _, size := range []int{0x3FB40, 0x242C0, 0x2A380} {
		o := d.optFor(m, size)
		if o == nil || o.size != size || o.end != id5100Ends[size] || !d.Match(m, make([]byte, size)) {
			t.Fatalf("ID-5100: memoria di %d byte non riconosciuta", size)
		}
		mem := make([]byte, size)
		for k := 0; k < 125; k++ {
			mem[0xC040+k] = 0xFF // tutti i canali vuoti
		}
		chs := []*Chan{
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", RxTone: "D023I", Scan: true, Name: "Tone-DCS"},
			{Rx: 430012500, Tx: 431612500, TxTone: "D754I", RxTone: "100.0", Scan: true, Name: "DCS-Tone"},
			{Rx: 433500000, Tx: 433500000, TxTone: "67.0", RxTone: "254.1", Name: "Sixteen chars ok"},
			{Rx: 145375000, Tx: 145375000, Dig: true, Scan: true, Name: "DV"},
			{Rx: 118008333, Tx: 118008333, Scan: true, Name: "AIR 8.33"},
		}
		for k, c := range chs {
			if err := d.Set(m, mem, k*9, c); err != nil {
				t.Fatalf("ID-5100 canale %d: %v", k, err)
			}
			if g := d.Get(m, mem, k*9); g == nil || *g != *c {
				t.Fatalf("ID-5100 canale %d riletto diverso: %+v / %+v", k, g, c)
			}
		}
		if r := d.rec(27); !bytes.Equal(r.F("urcall").Raw(mem), id31Call("CQCQCQ")) || r.F("mode").Int(mem) != 5 || d.rec(36).F("mode").Int(mem) != 3 {
			t.Fatal("ID-5100: canale D-STAR nuovo senza «CQCQCQ» o banda aerea non in AM")
		}
		if err := d.Set(m, mem, 50, &Chan{Rx: 145500000, Tx: 145500000, TxTone: "D023N"}); err == nil {
			t.Error("ID-5100: DCS solo in trasmissione accettato")
		}
		// cavo: la radio manda la memoria della sua versione; la scrittura usa la firma giusta
		e := newIcomEmu(o, mem)
		icomRun(e, func() {
			got, _, err := d.Download(ctx, m, "COM9", nop)
			if err != nil || !bytes.Equal(got, mem) {
				t.Fatalf("ID-5100 (%d byte): lettura: %v", size, err)
			}
			mod := append([]byte{}, got...)
			if err := d.Set(m, mod, 1, chs[0]); err != nil {
				t.Fatal(err)
			}
			if _, err := d.Upload(ctx, m, "COM9", mod, nop); err != nil || !bytes.Equal(e.image(), mod) {
				t.Fatalf("ID-5100 (%d byte): scrittura: %v", size, err)
			}
		})
		// una memoria di un'altra versione non si scrive in questa radio
		other := 0x242C0
		if size == other {
			other = 0x2A380
		}
		icomRun(newIcomEmu(o, mem), func() {
			if _, err := d.Upload(ctx, m, "COM9", make([]byte, other), nop); err == nil {
				t.Errorf("ID-5100: memoria di %d byte scritta in una radio da %d", other, size)
			}
		})
	}
	if d.Match(m, make([]byte, 0x2A3C0)) || !d.Match(genByID["ic-id4100"], make([]byte, 0x2A3C0)) || d.Match(genByID["ic-id4100"], make([]byte, 0x2A380)) {
		t.Error("ID-4100 / ID-5100: riconoscimento della dimensione")
	}
	// IC-208H: nome nell'alfabeto di 6 bit
	m = genByID["ic-208h"]
	h := ic208Fam{}
	img = make([]byte, 0x2600)
	h.flg(0).F("empty").SetBool(img, true)
	if err := h.Set(m, img, 0, &Chan{Rx: 433500000, Tx: 433500000, Name: "A+B=9", Scan: true}); err != nil || h.Get(m, img, 0).Name != "A+B=9" {
		t.Fatalf("IC-208H: nome: %v", err)
	}
}
