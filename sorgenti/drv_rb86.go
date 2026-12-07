// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RB86 (4.52, punto 4): veicolare GMRS, la stessa radio della TYT
// TH-8600. Non è in CHIRP: protocollo e memoria ricavati dal programma del
// costruttore «RB86» (202208012), scheda ANALISI_Retevis_RB86.md.
//
// La memoria (8864 byte) è quella della famiglia TYT TH-UV88 (drv_thuv88.go):
// canali di 21 byte da 0x0000, canali in uso a 0x1180, scansione a 0x11A0,
// nomi da 0x1960. Differenze: i tre bit alti del secondo byte delle opzioni
// sono il tipo di squelch (0 portante, 1 toni, 2 segnalazione, 3 toni o
// segnalazione, 4 toni e segnalazione) e, secondo il programma del costruttore,
// il DCS invertito in ricezione è il bit 6 e quello in trasmissione il bit 7
// dell'ultimo byte dei toni (il contrario dei nomi usati da CHIRP).
//
// Collegamento a 9600 baud (il programma del costruttore scrive sempre a 9600 e
// può leggere più in fretta dopo aver chiesto un'altra velocità: qui no).
// Stessi comandi della TH-UV88, ma indirizzo, lunghezza, dati e somma viaggiano
// come testo esadecimale maiuscolo:
//   saluto FE FE EE EF E0 27 99 00 00 FD → 36 byte che cominciano con
//   FE FE EF EE E1 27 99 00 00 e finiscono con FD; i byte 29 e 30 sono «45» se
//   nella radio c'è una password di programmazione: allora prima di proseguire
//   si manda FE FE EE EF E7 + 8 caratteri + FD e la radio conferma solo se è
//   quella giusta;
//   lettura: FE FE EE EF E2 27 99 00 00 FD → FE FE EF EE E6 00 FD; per ogni
//   blocco di 32 byte FE FE EE EF EB «aaaa» «20» FD → FE FE EF EE E4 «aaaa»
//   «20» + 64 cifre + 2 cifre di somma + FD (78 byte); i blocchi da 0x16C0 a
//   0x193F non si leggono;
//   scrittura: FE FE EE EF E3 27 99 00 00 FD → conferma; per ogni blocco
//   FE FE EE EF E4 «aaaa» «20» + 64 cifre + somma + FD → conferma; i blocchi da
//   0x1680 a 0x193F (limiti di frequenza e nome della radio) non si scrivono;
//   somma = complemento a 256 della somma di indirizzo, lunghezza e dati;
//   fine: FE FE EE EF E5 27 99 00 00 FD → conferma.

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

var rb86Tag = []byte{0x27, 0x99, 0x00, 0x00}

var rb86Wait = 2 * time.Second

type rb86Fam struct{ thuv88Fam }

func init() {
	genRegister(&genModel{ID: "rt-rb86", Vendor: "Retevis", Model: "RB86", RClass: "THUV88Radio", Name: "Retevis RB86",
		Slots: 199, First: 1, NameMax: 16, Charset: "ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz0123456789!\"#$%&'()*+,-./:;<=>?@[]^_",
		Powers: []genPower{{"Alta", 20, 0}, {"Media", 10, 1}, {"Bassa", 5, 2}},
		Bands:  []band{{134000000, 174000000}, {400000000, 480000000}}, Narrow: true, HasScan: true, NoChirp: true,
		DCS: dtcsCodes, Baud: 9600, Fam: rb86Fam{},
		Notes: "Veicolare GMRS (la stessa radio della TYT TH-8600). Collega il cavo e accendi la radio. Protocollo ricavato dal " +
			"programma del costruttore: 199 canali con il nome; i limiti di frequenza e il nome della radio non si scrivono. " +
			"Con un tono in ricezione lo squelch del canale passa «a toni». Non provata su una radio vera: prima la sola lettura."})
}

func (rb86Fam) blankImg(m *genModel) []byte {
	mem := bytes.Repeat([]byte{0xFF}, thuv88MemSize)
	for i := 0; i < 26; i++ {
		mem[0x1180+i], mem[0x11A0+i] = 0, 0
	}
	return mem
}

func (f rb86Fam) Match(m *genModel, img []byte) bool { return len(img) == thuv88MemSize }

func (f rb86Fam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.thuv88Fam.Get(m, img, i)
	if c == nil {
		return nil
	}
	r, _ := f.recs(i)
	if r.F("rxfreq").Int(img) == 0xFFFFFFFF {
		return nil
	}
	// le due inversioni del DCS secondo il programma del costruttore
	c.TxTone = thuv88ToneDec(r.F("txtone").Int(img), r.F("decodeDSCI").Bool(img))
	c.RxTone = thuv88ToneDec(r.F("rxtone").Int(img), r.F("encodeDSCI").Bool(img))
	// il tono in ricezione vale solo con lo squelch a toni
	if sq := r.F("unk4").Int(img); sq != 1 && sq != 3 && sq != 4 {
		c.RxTone = ""
	}
	c.Name = strings.TrimRight(c.Name, " \xff")
	return c
}

func (f rb86Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if c == nil {
		f.setBit(img, "chan_avail", i, false)
		return nil
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	txv, err := thuv88ToneEnc(tt)
	if err != nil {
		return err
	}
	rxv, err := thuv88ToneEnc(rt)
	if err != nil {
		return err
	}
	r, n := f.recs(i)
	if !f.getBit(img, "chan_avail", i) {
		// canale nuovo, come quelli di fabbrica: passo 12,5 kHz, niente blocco,
		// niente segnalazione
		r.SetRaw(img, append([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0xFF, 0x0F, 0xFF, 0x0F, 0x10, 0x00, 0x16}, "      "...))
	}
	f.setBit(img, "chan_avail", i, true)
	f.setBit(img, "chan_skip", i, c.Scan)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	nb := []byte(latin1Bytes(c.Name))
	if len(nb) > 16 {
		nb = nb[:16]
	}
	nb = append(nb, bytes.Repeat([]byte{' '}, 16-len(nb))...)
	r.F("name").SetRaw(img, nb[:6])
	n.F("extra_name").SetRaw(img, nb[6:])
	r.F("displayName").SetBool(img, strings.TrimSpace(c.Name) != "")
	r.F("rxtone").SetInt(img, rxv)
	r.F("encodeDSCI").SetBool(img, rt.Mode == "DTCS" && rt.Inv)
	r.F("txtone").SetInt(img, txv)
	r.F("decodeDSCI").SetBool(img, tt.Mode == "DTCS" && tt.Inv)
	wide := int64(1)
	if c.Narrow {
		wide = 2
	}
	r.F("wide").SetInt(img, wide)
	r.F("power").SetInt(img, int64(m.powerIndex(c.Power)))
	// tipo di squelch: a toni se c'è un tono in ricezione (una scelta «con
	// segnalazione» resta); senza tono non si tocca: i canali di fabbrica senza
	// toni hanno già lo squelch «a toni»
	sq := r.F("unk4")
	switch v := sq.Int(img); {
	case rt.Mode != "" && (v == 0 || v > 4):
		sq.SetInt(img, 1)
	case rt.Mode != "" && v == 2:
		sq.SetInt(img, 3)
	}
	return nil
}

// ---------------------------------------------------------------- via cavo

func rb86Cmd(cmd byte) []byte {
	return append(append([]byte{0xFE, 0xFE, 0xEE, 0xEF, cmd}, rb86Tag...), 0xFD)
}

func rb86Hex(b []byte) []byte { return []byte(strings.ToUpper(hex.EncodeToString(b))) }

func (s *rawSess) rb86Get(n int) ([]byte, error) {
	b := readUpTo(s.ctx, s.p, n, rb86Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(b) == 0 {
		return nil, rErr("la radio non risponde")
	}
	if len(b) != n || b[n-1] != 0xFD {
		return nil, rErr("risposta inattesa della radio")
	}
	return b, nil
}

func (s *rawSess) rb86Ack() error {
	b, err := s.rb86Get(7)
	if err != nil {
		return err
	}
	if !bytes.Equal(b, thuv88Ack) {
		return rErr("la radio non ha confermato")
	}
	return nil
}

// rb86Start: saluto, controllo della password, ingresso in lettura (E2) o in scrittura (E3)
func (s *rawSess) rb86Start(cmd byte) error {
	_ = s.p.Purge()
	if err := s.send(rb86Cmd(0xE0)); err != nil {
		return err
	}
	id, err := s.rb86Get(36)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(id, append([]byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE1}, rb86Tag...)) {
		return rErr("risposta inattesa al saluto (% X): è il modello giusto?", id[:12])
	}
	if id[29] == '4' && id[30] == '5' {
		// password di programmazione: FE FE EE EF E7 + 8 caratteri + FD → conferma
		pw, ok := rb86Pw(progPw(s.ctx))
		if !ok {
			_ = s.send(rb86Cmd(0xE5))
			return rErr("sulla radio è impostata una password di programmazione: scrivila nella finestra del cavo")
		}
		if err := s.send(append(append([]byte{0xFE, 0xFE, 0xEE, 0xEF, 0xE7}, pw...), 0xFD)); err != nil {
			return err
		}
		if err := s.rb86Ack(); err != nil {
			if err == errCancelled {
				return err
			}
			return rErr("la password di programmazione non è quella della radio")
		}
	}
	if err := s.send(rb86Cmd(cmd)); err != nil {
		return err
	}
	return s.rb86Ack()
}

// rb86Pw: la password come la manda il programma del costruttore: fino a 8
// caratteri fra cifre, lettere da A a F, «*» e «#», in maiuscolo, con gli zeri
// davanti fino a 8 (così il programma la scrive nella radio)
func rb86Pw(pw string) ([]byte, bool) {
	pw = strings.ToUpper(strings.TrimSpace(pw))
	if pw == "" || len(pw) > 8 {
		return nil, false
	}
	for _, c := range pw {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F' || c == '*' || c == '#') {
			return nil, false
		}
	}
	return []byte(strings.Repeat("0", 8-len(pw)) + pw), true
}

func (rb86Fam) progPwLen(m *genModel) int { return 8 }

func (s *rawSess) rb86End() error {
	if err := s.send(rb86Cmd(0xE5)); err != nil {
		return err
	}
	return s.rb86Ack()
}

func rb86Skip(a int, write bool) bool {
	if write {
		return a >= 0x1680 && a < 0x1940
	}
	return a >= 0x16C0 && a < 0x1940
}

func (f rb86Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, thuv88MemSize, "Collegamento con la radio…")
	if err := s.rb86Start(0xE2); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, thuv88MemSize)
	for a := 0; a < thuv88MemSize; a += thuv88Block {
		prog(a, thuv88MemSize, "Lettura…")
		if rb86Skip(a, false) {
			data = append(data, bytes.Repeat([]byte{0xFF}, thuv88Block)...)
			continue
		}
		head := rb86Hex([]byte{byte(a >> 8), byte(a), thuv88Block})
		if err := s.send(append(append([]byte{0xFE, 0xFE, 0xEE, 0xEF, 0xEB}, head...), 0xFD)); err != nil {
			return nil, "", err
		}
		b, err := s.rb86Get(14 + 2*thuv88Block)
		if err != nil {
			_ = s.send(rb86Cmd(0xE5))
			return nil, "", genFail("Lettura", err)
		}
		raw := make([]byte, 3+thuv88Block+1)
		if _, herr := hex.Decode(raw, b[5:len(b)-1]); herr != nil || !bytes.HasPrefix(b, []byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE4}) ||
			int(raw[0])<<8|int(raw[1]) != a || raw[2] != thuv88Block {
			_ = s.send(rb86Cmd(0xE5))
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		if thuv88Sum(raw[:3+thuv88Block]) != raw[3+thuv88Block] {
			_ = s.send(rb86Cmd(0xE5))
			return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", a))
		}
		data = append(data, raw[3:3+thuv88Block]...)
	}
	if err := s.rb86End(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(thuv88MemSize, thuv88MemSize, "Lettura completata")
	return data, "", nil
}

func (f rb86Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != thuv88MemSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, thuv88MemSize, "Collegamento con la radio…")
	if err := s.rb86Start(0xE3); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a < thuv88MemSize; a += thuv88Block {
		if rb86Skip(a, true) {
			continue
		}
		prog(a, thuv88MemSize, "Scrittura…")
		out := append([]byte{byte(a >> 8), byte(a), thuv88Block}, img[a:a+thuv88Block]...)
		out = append(out, thuv88Sum(out))
		if err := s.send(append(append([]byte{0xFE, 0xFE, 0xEE, 0xEF, 0xE4}, rb86Hex(out)...), 0xFD)); err != nil {
			return "", err
		}
		if err := s.rb86Ack(); err != nil {
			if err == errCancelled {
				return "", err
			}
			_ = s.send(rb86Cmd(0xE5))
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	if err := s.rb86End(); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(thuv88MemSize, thuv88MemSize, "Scrittura completata")
	return "", nil
}

// noIdent: veicolare, la scheda si sceglie a mano («Identifica» resta rapida)
func (rb86Fam) noIdent() {}
