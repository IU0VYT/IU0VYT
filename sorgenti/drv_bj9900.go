// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Parti derivate da CHIRP (https://chirpmyradio.com, GNU GPL), driver:
// bj9900.py (4.55).
// Modifiche: riscritte in Go e adattate a IU0VYT Flash da Daniele "IU0VYT" Bonifazi,
// dicembre 2026 (elenco delle modifiche per versione in CHANGELOG.txt).

package main

// 4.55 (punto 5): veicolare bibanda Baojie BJ-9900, con il driver di CHIRP.
// Due liste di 128 canali, lato sinistro e lato destro: qui una lista sola
// (1-128 sinistro, 129-256 destro). Canale di 24 byte: frequenze di ricezione
// e di trasmissione in passi da 10 Hz, toni in 14 bit (decimi di Hz, o il
// codice DCS con il bit «digitale» e quello dell'inversione; 0x3FFF = nessun
// tono), potenza alta o bassa, banda larga o stretta, lunghezza e testo del
// nome (7 caratteri, senza spazi). Una posizione vuota comincia con FF.
//
// Collegamento a 115200 baud, senza saluto: «READ» + indirizzo + lunghezza
// (la radio risponde con i dati) e «WRIE» + indirizzo + lunghezza + dati (la
// radio conferma con 06). Sei zone, lette e scritte nell'ordine di CHIRP:
// i canali (0x0400-0x1BFF) e cinque blocchi di impostazioni, l'ultimo di 49
// byte. La memoria letta (6385 byte) finisce con «a capo»: se manca, la lettura
// si rifiuta (come CHIRP).
//
// CHIRP legge anche i file «.dat» del programma del costruttore (testo
// esadecimale): qui solo le immagini binarie.

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type bj99Fam struct{}

const bj99Format = `
struct {
    u32 rxfreq;
    u16 is_rxdigtone:1,
        rxdtcs_pol:1,
        rxtone:14;
    u8  rxdtmf:4,
        spmute:4;
    u8  unknown1;
    u32 txfreq;
    u16 is_txdigtone:1,
        txdtcs_pol:1,
        txtone:14;
    u8  txdtmf:4,
        pttid:4;
    u8  power:1,
        wide:1,
        compandor:1,
        unknown3:5;
    u8  namelen;
    char name[7];
} memory[256];
`

const bj99Size = 0x18F1

var (
	bj99Mem  = bwMust(bj99Format)
	bj99Side = bwMust(strings.Replace(bj99Format, "memory[256]", "memory[128]", 1))
	// zone della memoria della radio: primo indirizzo, numero di blocchi, lunghezza del blocco
	bj99Zones = [][3]int{{0x400, 128, 0x30}, {0x300, 1, 0x30}, {0x380, 1, 0x30}, {0x200, 1, 0x30}, {0x240, 1, 0x30}, {0x270, 1, 0x31}}
	bj99Wait  = 2 * time.Second
)

const bj99Charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890-"

func init() {
	genRegister(&genModel{ID: "bj-9900", Vendor: "Baojie", Model: "BJ-9900", RClass: "BJ9900Radio", Name: "Baojie BJ-9900",
		Slots: 256, First: 1, NameMax: 7, Charset: bj99Charset,
		Powers: []genPower{{"Bassa 20 W", 20, 2}, {"Alta 40 W", 40, 0}},
		Bands:  []band{{109000000, 174000000}, {400000000, 470000000}},
		Narrow: true, NoTxOff: true, DCS: dtcsCodes, Baud: 115200, Fam: bj99Fam{},
		Notes: icmobSlots(256, 1, 256, 7) + "Veicolare a due lati: i canali 1-128 sono quelli del lato sinistro, 129-256 quelli del lato destro. " +
			"Spegni la radio, togli il frontalino e collega il cavo dati alla presa del frontalino (non a quella del microfono). " + chirpExpNote})
}

// chirpExpNote: chiusura comune delle note dei driver sperimentali di CHIRP
const chirpExpNote = "Driver di CHIRP (sperimentale), provato con una radio simulata: prima la sola lettura."

// layout: la mappa di CHIRP è quella di un lato solo (128 canali)
func (bj99Fam) layout(m *genModel) *bwEl { return bj99Side }
func (bj99Fam) rec(i int) *bwEl          { return bj99Mem.F("memory").I(i) }

func (f bj99Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.rec(i).Raw(img)...)
}

func (f bj99Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) == f.rec(i).ByteLen() {
		f.rec(i).SetRaw(img, raw)
	}
}

func (bj99Fam) Match(m *genModel, img []byte) bool {
	return len(img) == bj99Size
}

// bj99Tail: la memoria letta dalla radio finisce con «a capo» (CHIRP lo
// controlla dopo la lettura; l'immagine di prova di CHIRP non lo ha)
func bj99Tail(img []byte) bool {
	return len(img) == bj99Size && img[bj99Size-2] == '\r' && img[bj99Size-1] == '\n'
}

// noIdent: la radio non ha un saluto; risponde solo alle richieste di lettura
func (bj99Fam) noIdent() {}

func (bj99Fam) toneOK(t, r genTone) bool {
	for _, g := range []genTone{t, r} {
		if g.Mode == "Tone" && (g.Hz10 <= 0 || g.Hz10 >= 0x3FFF) {
			return false
		}
		if g.Mode == "DTCS" && icomIndex(dtcsCodes, g.Code) < 0 {
			return false
		}
	}
	return true
}
func (bj99Fam) fitBySet() {}

func (f bj99Fam) Get(m *genModel, img []byte, i int) *Chan {
	r := f.rec(i)
	if r.Raw(img)[0] == 0xFF {
		return nil
	}
	c := &Chan{Rx: r.F("rxfreq").Int(img) * 10, Scan: true}
	c.Tx = c.Rx
	if tx := r.F("txfreq").Int(img); tx != 0xFFFFFFFF {
		c.Tx = tx * 10
	}
	tone := func(dig, pol, val string) string {
		v := int(r.F(val).Int(img))
		switch {
		case v == 0x3FFF:
			return ""
		case !r.F(dig).Bool(img):
			return fmtTone(v)
		case r.F(pol).Bool(img):
			return fmt.Sprintf("D%03dI", v)
		}
		return fmt.Sprintf("D%03dN", v)
	}
	c.TxTone = tone("is_txdigtone", "txdtcs_pol", "txtone")
	c.RxTone = tone("is_rxdigtone", "rxdtcs_pol", "rxtone")
	c.Power = m.powerSem(int(r.F("power").Int(img)))
	c.Narrow = !r.F("wide").Bool(img)
	name := r.F("name").Raw(img)
	if n := int(r.F("namelen").Int(img)); n < len(name) {
		name = name[:n]
	}
	c.Name = pyName(name, false)
	return c
}

func (f bj99Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	if c == nil {
		r.Fill(img, 0xFF)
		r.F("namelen").SetInt(img, 0)
		return nil
	}
	t, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if !f.toneOK(t, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if c.Rx%10 != 0 || c.Rx <= 0 || c.Tx%10 != 0 || c.Tx <= 0 {
		return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(c.Rx))
	}
	// da qui in poi nessun errore
	r.F("rxfreq").SetInt(img, c.Rx/10)
	r.F("txfreq").SetInt(img, c.Tx/10)
	name := m.cleanName(c.Name)
	if len(name) > 7 {
		name = name[:7]
	}
	r.F("namelen").SetInt(img, int64(len(name)))
	r.F("name").SetRaw(img, []byte(fmt.Sprintf("%-7s", name)))
	tone := func(g genTone, dig, pol, val string) {
		switch g.Mode {
		case "Tone":
			r.F(dig).SetInt(img, 0)
			r.F(pol).SetInt(img, 0)
			r.F(val).SetInt(img, int64(g.Hz10))
		case "DTCS":
			r.F(dig).SetInt(img, 1)
			r.F(pol).SetBool(img, g.Inv)
			r.F(val).SetInt(img, int64(g.Code))
		default:
			r.F(dig).SetInt(img, 1)
			r.F(pol).SetInt(img, 1)
			r.F(val).SetInt(img, 0x3FFF)
		}
	}
	tone(t, "is_txdigtone", "txdtcs_pol", "txtone")
	tone(rt, "is_rxdigtone", "rxdtcs_pol", "rxtone")
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	r.F("wide").SetBool(img, !c.Narrow)
	for _, k := range []string{"compandor", "pttid", "txdtmf", "rxdtmf", "spmute", "unknown3"} {
		r.F(k).SetInt(img, 0) // come CHIRP
	}
	return nil
}

func bj99Cmd(cmd string, addr, n int) []byte {
	return append([]byte(cmd), byte(addr>>8), byte(addr), byte(n>>8), byte(n))
}

func (f bj99Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, bj99Size, "Collegamento con la radio…")
	img := make([]byte, 0, bj99Size)
	for _, z := range bj99Zones {
		for k := 0; k < z[1]; k++ {
			if err := s.send(bj99Cmd("READ", z[0]+k*z[2], z[2])); err != nil {
				return nil, "", err
			}
			b := readUpTo(ctx, s.p, z[2], bj99Wait)
			if ctx.Err() != nil {
				return nil, "", errCancelled
			}
			if len(b) == 0 && len(img) == 0 {
				return nil, "", genFail("Collegamento", rErr("la radio non risponde"))
			}
			if len(b) != z[2] {
				return nil, "", rErr("lettura incompleta: %d byte su %d", len(img)+len(b), bj99Size)
			}
			img = append(img, b...)
			prog(len(img), bj99Size, "Lettura…")
		}
	}
	if !bj99Tail(img) {
		return nil, "", rErr("risposta inattesa della radio (%s)", fmt.Sprintf("%02X %02X", img[bj99Size-2], img[bj99Size-1]))
	}
	prog(bj99Size, bj99Size, "Lettura completata")
	return img, "", nil
}

func (f bj99Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, bj99Size, "Collegamento con la radio…")
	pos := 0
	for _, z := range bj99Zones {
		for k := 0; k < z[1]; k++ {
			a := z[0] + k*z[2]
			if err := s.send(append(bj99Cmd("WRIE", a, z[2]), img[pos:pos+z[2]]...)); err != nil {
				return "", err
			}
			ack := readUpTo(ctx, s.p, 1, bj99Wait)
			if ctx.Err() != nil {
				return "", errCancelled
			}
			switch {
			case len(ack) == 0 && pos == 0:
				return "", genFail("Collegamento", rErr("la radio non risponde"))
			case len(ack) == 0 || ack[0] != 0x06:
				return "", rErr("la radio non ha accettato il blocco 0x%04X", a)
			}
			pos += z[2]
			prog(pos, bj99Size, "Scrittura…")
		}
	}
	prog(bj99Size, bj99Size, "Scrittura completata")
	return "", nil
}
