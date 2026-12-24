// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RT45P (4.82, punto 4): palmare senza licenza (PMR446 in Europa, FRS
// negli Stati Uniti). Non è in CHIRP: protocollo e memoria ricavati dal
// programma del costruttore «RT45P V1.03» (lo stesso file per le due versioni),
// scheda ANALISI_Retevis_RT45P.md. Scritto da zero.
//
// Stessa famiglia di programmi di RB86 e RA89G / RA89R (drv_rb86.go,
// drv_ra89g.go), con la memoria corta: 1024 byte.
//   0x000  31 canali da 21 byte (lo stesso record della RA89G; il posto del
//          trentaduesimo non è usato dal programma e non si tocca)
//   0x2A0  canali in uso, un bit per canale
//   0x2C0  impostazioni generali (non toccate)
//   0x2D0, 0x2F0  limiti di frequenza (non toccati)
//   0x300 →  dati di fabbrica: si leggono, non si scrivono mai
// La radio non ha né i nomi lunghi né la mappa della scansione: nel programma
// del costruttore quei dati vivono solo nel file.
//
// Collegamento a 57600 baud, pacchetti binari di lunghezza fissa:
//   saluto FE FE EE EF E0 «UV87» FD → 36 byte che cominciano con
//   FE FE EF EE E1 «UV87» e finiscono con FD; i byte 29 e 30 sono «45» se nella
//   radio c'è una password di programmazione: allora FE FE EE EF E7 + 4 byte
//   (le 8 cifre esadecimali) + FD → conferma FE FE EF EE E6 00 FD;
//   lettura: FE FE EE EF E2 «UV87» FD → conferma; per ogni blocco di 32 byte
//   FE FE EE EF EB + indirizzo (4 byte, dal più alto) + lunghezza (2 byte) + FD
//   → FE FE EF EE E4 + indirizzo + lunghezza + dati + somma + FD (45 byte);
//   scrittura: FE FE EE EF E3 «UV87» FD → conferma; per ogni blocco
//   FE FE EE EF E4 + indirizzo + lunghezza + dati + somma + FD → conferma;
//   somma = complemento a 256 della somma di indirizzo, lunghezza e dati;
//   fine: FE FE EE EF E5 «UV87» FD → conferma.
// Si leggono i blocchi da 0x000 a 0x3FF e si scrivono quelli da 0x000 a 0x2FF,
// come fa il programma del costruttore.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

const rt45pFormat = `
struct {
  ul32 rxfreq;
  ul32 txfreq;
  ul16 scramble:4,
       rxtone:12;
  ul16 txinv:1,
       rxinv:1,
       unk1:1,
       unk2:1,
       txtone:12;
  u8   power:2,
       wide:2,
       b_lock:2,
       unk3:2;
  u8   unk4:3,
       signal:2,
       unk5:3;
  u8   unk6:2,
       pttid:2,
       step:4;
  u8   name[6];
} chan_mem[32];
#seekto 0x02A0;
struct {
  u8 bitmap[4];
} chan_avail;
`

const (
	rt45pSize  = 0x400 // memoria letta
	rt45pWrite = 0x300 // fine della parte che si scrive
	rt45pBlock = 32
	rt45pChans = 31 // canali mostrati (il trentaduesimo non si tocca)
	rt45pRec   = 21
	rt45pSetAt = 0x2C0 // impostazioni generali, 5 byte
)

var (
	rt45pMem  = bwMust(rt45pFormat)
	rt45pTag  = []byte("UV87")
	rt45pWait = 3 * time.Second
)

type rt45pFam struct{}

func init() {
	genRegister(&genModel{ID: "rt-rt45p", Vendor: "Retevis", Model: "RT45P", RClass: "IU0VYT_RT45P", Name: "Retevis RT45P",
		Slots: 31, First: 1, NameMax: 0,
		Powers: []genPower{{"Alta", 2, 0}, {"Bassa", 0.5, 2}},
		Bands:  []band{{400000000, 480000000}}, Narrow: true, NoChirp: true,
		DCS: dtcsCodes, Baud: 57600, Fam: rt45pFam{},
		Notes: "Palmare senza licenza (PMR446 o FRS secondo la versione). Collega il cavo e accendi la radio. Protocollo ricavato dal " +
			"programma del costruttore: canali senza nome; le impostazioni e i limiti di frequenza restano quelli della radio. " +
			"Non provata su una radio vera: prima la sola lettura."})
}

func (rt45pFam) layout(m *genModel) *bwEl { return rt45pMem }

// blankImg: memoria senza canali
func (rt45pFam) blankImg(m *genModel) []byte {
	mem := bytes.Repeat([]byte{0xFF}, rt45pSize)
	for i := 0; i < 4; i++ {
		mem[0x2A0+i] = 0
	}
	// limiti di frequenza come in una radio (400-480 MHz in decine di Hz): senza,
	// la memoria è presa per una scheda nuova (rt45pFresh)
	for k := 0; k < 2; k++ {
		binary.LittleEndian.PutUint32(mem[0x2F0+8*k:], 40000000)
		binary.LittleEndian.PutUint32(mem[0x2F4+8*k:], 48000000)
	}
	return mem
}

func (rt45pFam) Match(m *genModel, img []byte) bool { return len(img) == rt45pSize }

func (rt45pFam) rec(i int) *bwEl { return rt45pMem.F("chan_mem").I(i) }

func (rt45pFam) used(img []byte, i int) bool { return img[0x2A0+i/8]&(1<<(i%8)) != 0 }

func (rt45pFam) setUsed(img []byte, i int, v bool) {
	if v {
		img[0x2A0+i/8] |= 1 << (i % 8)
	} else {
		img[0x2A0+i/8] &^= 1 << (i % 8)
	}
}

// il record e, in un byte finale, il bit «in uso»
func (f rt45pFam) Rec(m *genModel, img []byte, i int) []byte {
	var st byte
	if f.used(img, i) {
		st = 1
	}
	return append(append([]byte{}, f.rec(i).Raw(img)...), st)
}

func (f rt45pFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != 22 {
		return
	}
	f.rec(i).SetRaw(img, raw[:21])
	f.setUsed(img, i, raw[21]&1 != 0)
}

func (rt45pFam) toneOK(t, r genTone) bool {
	for _, x := range []genTone{t, r} {
		if x.Mode == "Tone" && (x.Hz10 < 600 || x.Hz10 > 2600) {
			return false
		}
	}
	return true
}
func (rt45pFam) fitBySet() {}

func (f rt45pFam) Get(m *genModel, img []byte, i int) *Chan {
	if !f.used(img, i) {
		return nil
	}
	r := f.rec(i)
	rx := r.F("rxfreq").Int(img)
	if rx == 0 || rx == 0xFFFFFFFF {
		return nil
	}
	c := &Chan{Rx: rx * 10}
	if tx := r.F("txfreq").Int(img); tx == 0xFFFFFFFF || tx == 0 {
		c.TxOff, c.Tx = true, c.Rx
	} else {
		c.Tx = tx * 10
	}
	c.TxTone = thuv88ToneDec(r.F("txtone").Int(img), r.F("txinv").Bool(img))
	c.RxTone = thuv88ToneDec(r.F("rxtone").Int(img), r.F("rxinv").Bool(img))
	// potenza: 0 alta, il resto bassa (l'elenco del programma ha due voci)
	if r.F("power").Int(img) != 0 {
		c.Power = m.powerSem(1)
	} else {
		c.Power = m.powerSem(0)
	}
	c.Narrow = r.F("wide").Int(img) == 1
	return c
}

func (f rt45pFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if c == nil {
		f.setUsed(img, i, false)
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
	if !f.toneOK(tt, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	txv, err := thuv88ToneEnc(tt)
	if err != nil {
		return err
	}
	rxv, err := thuv88ToneEnc(rt)
	if err != nil {
		return err
	}
	for _, fr := range []int64{c.Rx, c.Tx} {
		if fr <= 0 || fr%10 != 0 || fr/10 >= 0xFFFFFFFF {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	r := f.rec(i)
	if !f.used(img, i) {
		// canale nuovo come lo crea il programma del costruttore: senza toni,
		// le opzioni 00 04 06, nome di spazi
		r.SetRaw(img, append([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0xFF, 0x0F, 0xFF, 0x0F, 0x00, 0x04, 0x06}, "      "...))
	}
	f.setUsed(img, i, true)
	r.F("rxfreq").SetInt(img, c.Rx/10)
	if c.TxOff {
		r.F("txfreq").SetInt(img, 0xFFFFFFFF)
	} else {
		r.F("txfreq").SetInt(img, c.Tx/10)
	}
	r.F("rxtone").SetInt(img, rxv)
	r.F("rxinv").SetBool(img, rt.Mode == "DTCS" && rt.Inv)
	r.F("txtone").SetInt(img, txv)
	r.F("txinv").SetBool(img, tt.Mode == "DTCS" && tt.Inv)
	if c.Narrow {
		r.F("wide").SetInt(img, 1)
	} else {
		r.F("wide").SetInt(img, 0)
	}
	// potenza: si cambia solo se cambia il significato (un valore diverso da 0
	// e da 1 già nella radio resta com'è finché la potenza resta «bassa»)
	low := m.powerIndex(c.Power) != 0
	switch p := r.F("power"); {
	case !low:
		p.SetInt(img, 0)
	case p.Int(img) == 0:
		p.SetInt(img, 1)
	}
	return nil
}

// ---------------------------------------------------------------- via cavo

func rt45pCmd(cmd byte, data []byte) []byte {
	return append(append([]byte{0xFE, 0xFE, 0xEE, 0xEF, cmd}, data...), 0xFD)
}

// rt45pSum: complemento a 256 della somma dei byte
func rt45pSum(b []byte) byte {
	var s byte
	for _, x := range b {
		s += x
	}
	return -s
}

// rt45pHead: indirizzo (4 byte, dal più alto) e lunghezza (2 byte) di un blocco
func rt45pHead(a, n int) []byte {
	return []byte{byte(a >> 24), byte(a >> 16), byte(a >> 8), byte(a), byte(n >> 8), byte(n)}
}

func (s *rawSess) rt45pGet(n int) ([]byte, error) {
	b := readUpTo(s.ctx, s.p, n, rt45pWait)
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

func (s *rawSess) rt45pAck() error {
	b, err := s.rt45pGet(7)
	if err != nil {
		return err
	}
	if !bytes.Equal(b, thuv88Ack) {
		return rErr("la radio non ha confermato")
	}
	return nil
}

// rt45pStart: saluto, controllo della password, ingresso in lettura (E2) o in
// scrittura (E3)
func (s *rawSess) rt45pStart(cmd byte) error {
	_ = s.p.Purge()
	if err := s.send(rt45pCmd(0xE0, rt45pTag)); err != nil {
		return err
	}
	id, err := s.rt45pGet(36)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(id, append([]byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE1}, rt45pTag...)) {
		return rErr("risposta inattesa al saluto (% X): è il modello giusto?", id[:12])
	}
	if id[29] == '4' && id[30] == '5' {
		pw, ok := ra89gPw(progPw(s.ctx))
		if !ok {
			_ = s.send(rt45pCmd(0xE5, rt45pTag))
			return rErr("sulla radio è impostata una password di programmazione: scrivila nella finestra del cavo")
		}
		if err := s.send(rt45pCmd(0xE7, pw)); err != nil {
			return err
		}
		if err := s.rt45pAck(); err != nil {
			if err == errCancelled {
				return err
			}
			return rErr("la password di programmazione non è quella della radio")
		}
	}
	if err := s.send(rt45pCmd(cmd, rt45pTag)); err != nil {
		return err
	}
	return s.rt45pAck()
}

func (rt45pFam) progPwLen(m *genModel) int { return 8 }

func (s *rawSess) rt45pEnd() error {
	if err := s.send(rt45pCmd(0xE5, rt45pTag)); err != nil {
		return err
	}
	return s.rt45pAck()
}

func (f rt45pFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt45pSize, "Collegamento con la radio…")
	if err := s.rt45pStart(0xE2); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	data := make([]byte, 0, rt45pSize)
	for a := 0; a < rt45pSize; a += rt45pBlock {
		prog(a, rt45pSize, "Lettura…")
		head := rt45pHead(a, rt45pBlock)
		if err := s.send(rt45pCmd(0xEB, head)); err != nil {
			return nil, "", err
		}
		b, err := s.rt45pGet(13 + rt45pBlock)
		if err != nil {
			_ = s.send(rt45pCmd(0xE5, rt45pTag))
			return nil, "", genFail("Lettura", err)
		}
		body := b[5 : len(b)-2] // indirizzo, lunghezza, dati
		if !bytes.HasPrefix(b, []byte{0xFE, 0xFE, 0xEF, 0xEE, 0xE4}) || !bytes.Equal(body[:6], head) {
			_ = s.send(rt45pCmd(0xE5, rt45pTag))
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X incompleta", a))
		}
		if rt45pSum(body) != b[len(b)-2] {
			_ = s.send(rt45pCmd(0xE5, rt45pTag))
			return nil, "", genFail("Lettura", rErr("somma di controllo errata nel blocco 0x%04X", a))
		}
		data = append(data, body[6:]...)
	}
	if err := s.rt45pEnd(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	prog(rt45pSize, rt45pSize, "Lettura completata")
	return data, "", nil
}

// rt45pFresh: scheda nuova, non letta da una radio (mancano i limiti di
// frequenza, che ogni radio ha a 0x2F0)
func rt45pFresh(img []byte) bool {
	return len(img) == rt45pSize && bytes.Equal(img[0x2F0:0x300], bytes.Repeat([]byte{0xFF}, 16))
}

// rt45pPause: attesa fra la lettura e la scrittura di una scheda nuova (nelle
// prove è zero)
var rt45pPause = 2 * time.Second

// rt45pMerge: i 31 canali e la loro mappa «in uso» della scheda dentro la
// memoria letta dalla radio; tutto il resto (trentaduesimo canale, canale del
// VFO, impostazioni, limiti di frequenza) resta quello della radio
func rt45pMerge(radio, card []byte) []byte {
	out := append([]byte{}, radio...)
	copy(out[:rt45pChans*rt45pRec], card[:rt45pChans*rt45pRec])
	for i := 0; i < rt45pChans; i++ {
		bit := byte(1) << (i % 8)
		out[0x2A0+i/8] = out[0x2A0+i/8]&^bit | card[0x2A0+i/8]&bit
	}
	return out
}

func (f rt45pFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != rt45pSize {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	if rt45pFresh(img) {
		// 4.83, protezione in più (il programma parte sempre da una memoria letta
		// dalla radio): una memoria senza limiti di frequenza ha a FF tutto quello
		// che non è un canale; scritta così com'è cancellerebbe nella radio
		// impostazioni e limiti. Prima si legge la radio, poi si scrivono solo i canali
		cur, _, err := f.Download(ctx, m, port, func(int, int, string) {})
		if err != nil {
			return "", err
		}
		if rt45pFresh(cur) {
			return "", rErr("risposta inattesa della radio")
		}
		img = rt45pMerge(cur, img)
		if err := sleepCtx(ctx, rt45pPause); err != nil {
			return "", errCancelled
		}
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, rt45pWrite, "Collegamento con la radio…")
	if err := s.rt45pStart(0xE3); err != nil {
		return "", genFail("Identificazione", err)
	}
	for a := 0; a < rt45pWrite; a += rt45pBlock {
		prog(a, rt45pWrite, "Scrittura…")
		out := append(rt45pHead(a, rt45pBlock), img[a:a+rt45pBlock]...)
		out = append(out, rt45pSum(out))
		if err := s.send(rt45pCmd(0xE4, out)); err != nil {
			return "", err
		}
		if err := s.rt45pAck(); err != nil {
			if err == errCancelled {
				return "", err
			}
			_ = s.send(rt45pCmd(0xE5, rt45pTag))
			return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a))
		}
	}
	if err := s.rt45pEnd(); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(rt45pWrite, rt45pWrite, "Scrittura completata")
	return "", nil
}

// identLast: saluto proprio, in coda a «Identifica»
func (rt45pFam) identLast() {}
