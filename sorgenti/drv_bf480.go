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
	"time"
)

// 4.48: Retevis B3S e B63S, ricavate dai programmi del costruttore (famiglia di
// programmi .NET «BF480»; scheda ANALISI_Retevis_BF480.md, che non è nel repository).
// I due programmi hanno lo stesso codice.
//
// La radio parla come una Baofeng UV-5R, ma il programma ne usa solo una parte:
//   - saluto 50 BB FF 20 12 07 25 → 06; attesa di 300 ms; 02 → 8 byte, che il
//     programma non controlla; 06 → 06;
//   - lettura: «S» indirizzo 40 → 4 byte di intestazione + 64 di dati; dal secondo
//     blocco la richiesta parte insieme alla conferma del blocco prima (06 «S» …) e la
//     risposta comincia con 06. Si leggono solo i blocchi 0x0000-0x017F (canali),
//     0x0E00 (impostazioni) e 0x17C0. Alla fine 06;
//   - scrittura: «X» indirizzo 10 + 16 byte → 06 per ogni canale in uso (e per il primo
//     in ogni caso); «X» indirizzo 01 FF → 06 per un canale vuoto; chiusura
//     «X» 18 00 01 FF → 06.
//
// Canale di 16 byte da 0x0000, 16 canali, senza nomi: frequenze, toni, potenza, banda,
// scansione come nelle UV-5R (controprova con il file di fabbrica del programma). La
// trasmissione non si può spegnere: con i quattro byte a FF o a 00 il programma usa la
// frequenza di ricezione. La banda nel programma è in sola lettura: qui il bit si
// conserva (canale nuovo: stretta, come nel file di fabbrica). Gli altri bit del canale
// che il programma mostra (codice di segnalazione, PTT-ID, blocco su canale occupato e
// due opzioni del byte 14) si conservano com'erano.
//
// Dopo i canali il programma scrive nove righe di 16 byte, da 0x0E00 a 0x0E8F, ma più
// di metà di quei byte non li ha letti dalla radio (vengono dal suo file). Qui si
// scrivono solo le due righe delle impostazioni, 0x0E20 e 0x0E30, che il programma
// legge dalla radio (settings_bf480.go), e solo se l'immagine le contiene: in una
// scheda nuova sono vuote (FF) e la radio tiene le sue. Il resto non si tocca.
// L'immagine è quella delle UV-5R (8 byte di identificazione, poi la memoria), con FF
// dove non si legge.
//
// La radio risponde al saluto delle UV-5R: «Identifica» non la può distinguere da una
// UV-5R, quindi questa famiglia non partecipa alla ricerca (noIdent) e la scheda si
// sceglie a mano.

type bf480Fam struct{ uv5rFam }

const (
	bf480Slots = 16
	bf480Note  = "Radio senza licenza, senza nomi dei canali; protocollo ricavato dal programma del costruttore. Si leggono e si scrivono i canali (16) e, dopo una lettura dalla radio, " +
		"le impostazioni che il programma del costruttore mostra. «Identifica» non la distingue da una Baofeng UV-5R: scegli tu questa scheda. " +
		"Non provata su una radio vera: prima la sola lettura."
)

// blocchi da 64 byte che il programma legge
var bf480ReadBlocks = []int{0x0000, 0x0040, 0x0080, 0x00C0, 0x0100, 0x0140, 0x0E00, 0x17C0}

// attese del programma dopo ogni invio (RwLatency e RwLatency + 15) e attesa massima
const (
	bf480Wait     = 20 * time.Millisecond
	bf480WaitData = 35 * time.Millisecond
	bf480Timeout  = 2 * time.Second
)

func init() {
	pw := []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}}
	for _, x := range [][2]string{{"rt-b3s", "B3S"}, {"rt-b63s", "B63S"}} {
		o := uv5rOpt{neverOrig: true, bands: []band{{400000000, 470000000}}}
		genRegister(&genModel{ID: x[0], Vendor: "Retevis", Model: x[1], RClass: "IU0VYT_Retevis_" + x[1], Name: "Retevis " + x[1],
			Slots: bf480Slots, First: 1, Powers: pw, HasScan: true, NoTxOff: true, NoChirp: true, DCS: uv5rDTCS, Baud: 9600,
			Fam: bf480Fam{}, Opt: &o, Notes: bf480Note})
	}
}

func (bf480Fam) noIdent()                                 {}
func (bf480Fam) Match(m *genModel, img []byte) bool       { return false }
func (f bf480Fam) blankImg(m *genModel) []byte            { return bytes.Repeat([]byte{0xFF}, genMinSize(m)) }
func (f bf480Fam) chirpInvalid(m *genModel, c *Chan) bool { return c != nil && c.TxOff }

// Get: come le UV-5R, ma senza trasmissione spenta (il programma usa la ricezione)
func (f bf480Fam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.uv5rFam.Get(m, img, i)
	if c != nil && c.TxOff {
		c.TxOff, c.Tx = false, c.Rx
	}
	if c != nil {
		c.Name = ""
		// potenza: solo il bit 0 del byte 14 (nel programma i bit 1 e 2 sono altre due opzioni)
		mem, _ := f.recs(m, i)
		c.Power = m.powerSem(int(mem.Raw(img)[14] & 1))
	}
	return c
}

// Set: come le UV-5R; del canale che c'era restano banda, byte 13 e i bit 1-7 del byte
// 14 (la potenza è solo il bit 0); un canale nuovo è a banda stretta
func (f bf480Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	mem, _ := f.recs(m, i)
	old := append([]byte{}, mem.Raw(img)...)
	had := old[0] != 0xFF
	if c != nil {
		cc := *c
		cc.Name = ""
		if cc.TxOff {
			cc.TxOff, cc.Tx = false, cc.Rx
		}
		c = &cc
	}
	if err := f.uv5rFam.Set(m, img, i, c); err != nil {
		return err
	}
	if c == nil {
		return nil
	}
	at := mem.Off
	img[at+14] = byte(m.powerIndex(c.Power)) & 1
	img[at+15] &^= 0x40
	if had {
		img[at+13] = old[13]
		img[at+14] |= old[14] & 0xFE
		img[at+15] |= old[15] & 0x40
	}
	return nil
}

// bf480Enter: saluto e identificazione; restituisce gli 8 byte della radio
func (s *rawSess) bf480Enter() ([]byte, error) { return s.bf480EnterW(bf480Wait) }

// bf480EnterW (4.49): lo stesso saluto con l'attesa del programma di ogni modello
func (s *rawSess) bf480EnterW(wait time.Duration) ([]byte, error) {
	if err := s.send(uv5rModel291); err != nil {
		return nil, err
	}
	if err := s.sleep(wait); err != nil {
		return nil, err
	}
	b := readUpTo(s.ctx, s.p, 1, bf480Timeout)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	if len(b) != 1 {
		return nil, rErr("la radio non risponde")
	}
	if b[0] != 0x06 {
		return nil, rErr("la radio non è entrata in modalità di programmazione: controlla il cavo e riaccendi la radio")
	}
	if err := s.sleep(300 * time.Millisecond); err != nil {
		return nil, err
	}
	if err := s.send([]byte{0x02}); err != nil {
		return nil, err
	}
	if err := s.sleep(wait); err != nil {
		return nil, err
	}
	id := readUpTo(s.ctx, s.p, 8, bf480Timeout)
	if len(id) != 8 {
		return nil, rErr("la radio non ha inviato l'identificativo")
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, err
	}
	if err := s.sleep(wait); err != nil {
		return nil, err
	}
	if b := readUpTo(s.ctx, s.p, 1, bf480Timeout); len(b) != 1 || b[0] != 0x06 {
		return nil, rErr("la radio ha rifiutato la modalità di programmazione")
	}
	return id, nil
}

func (f bf480Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	size := genMinSize(m)
	total := len(bf480ReadBlocks) * 64
	prog(0, total, "Collegamento con la radio…")
	id, err := s.bf480Enter()
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	img := bytes.Repeat([]byte{0xFF}, size)
	copy(img, id)
	for k, a := range bf480ReadBlocks {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		prog(k*64, total, "Lettura…")
		cmd := []byte{'S', byte(a >> 8), byte(a), 0x40}
		skip := 4
		if k > 0 {
			// come il programma: la conferma del blocco prima parte con la richiesta
			cmd, skip = append([]byte{0x06}, cmd...), 5
		}
		if err := s.send(cmd); err != nil {
			return nil, "", err
		}
		if err := s.sleep(bf480WaitData); err != nil {
			return nil, "", err
		}
		d := readUpTo(ctx, s.p, skip+64, bf480Timeout)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(d) != skip+64 || (k > 0 && d[0] != 0x06) {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X non riuscita", a))
		}
		copy(img[8+a:], d[skip:])
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, "", err
	}
	prog(total, total, "Lettura completata")
	return img, "", nil
}

// bf480Write: un comando «X» e la sua conferma
func (s *rawSess) bf480Write(addr int, data []byte) error {
	return s.bf480WriteW(addr, data, bf480WaitData)
}

func (s *rawSess) bf480WriteW(addr int, data []byte, wait time.Duration) error {
	cmd := append([]byte{'X', byte(addr >> 8), byte(addr), byte(len(data))}, data...)
	if err := s.send(cmd); err != nil {
		return err
	}
	if err := s.sleep(wait); err != nil {
		return err
	}
	b := readUpTo(s.ctx, s.p, 1, bf480Timeout)
	if s.ctx.Err() != nil {
		return errCancelled
	}
	if len(b) != 1 || b[0] != 0x06 {
		return rErr("la radio ha rifiutato il blocco 0x%04X", addr)
	}
	return nil
}

func (f bf480Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < genMinSize(m) {
		return "", rErr("immagine della memoria incompleta")
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	// le due righe delle impostazioni: solo se sono state lette da una radio
	sets := bf480HasSettings(img)
	total := bf480Slots
	if sets {
		total += bf480SetLen / 16
	}
	prog(0, total, "Collegamento con la radio…")
	if _, err := s.bf480Enter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	for i := 0; i < bf480Slots; i++ {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(i, total, "Scrittura…")
		rec := img[8+16*i : 8+16*i+16]
		empty := bytes.Equal(rec[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF})
		if empty && i > 0 {
			err = s.bf480Write(16*i, []byte{0xFF})
		} else {
			err = s.bf480Write(16*i, rec)
		}
		if err != nil {
			return "", genFail("Scrittura", err)
		}
	}
	for a := bf480SetAt; sets && a < bf480SetAt+bf480SetLen; a += 16 {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(bf480Slots+(a-bf480SetAt)/16, total, "Scrittura…")
		if err := s.bf480Write(a, img[8+a:8+a+16]); err != nil {
			return "", genFail("Scrittura", err)
		}
	}
	if err := s.bf480Write(0x1800, []byte{0xFF}); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
