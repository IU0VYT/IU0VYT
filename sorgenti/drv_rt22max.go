// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RT22MAX (4.49): 14 canali senza nomi.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Retevis_RT22MAX.md, ricavata dal
// programma del costruttore «RT22MX-Software-Win 0615» e confrontata con il driver
// libero della Retevis RT22 di CHIRP (retevis_rt22.py): la mappa dei canali e
// delle impostazioni è la stessa della RT22 (rt22Fam, più sopra in drv_small.go).
// Qui non c'è codice del costruttore.
//
// Cambia il dialogo, che è quello del programma del costruttore:
//   - «PROGRGS» → 06; 02 → 8 byte che cominciano con «P32073» F8; 06 → 06;
//   - «R» 03 60 10 → la riga di 16 byte a 0x0360 (password di programmazione);
//   - niente byte 07 (CHIRP lo manda alle RT22: il programma di questa radio no);
//   - lettura: 06 → 06, poi 16 blocchi da 64 byte («R» indirizzo 40 → «W»
//     indirizzo 40 + dati), ognuno seguito da 06 → 06;
//   - scrittura: 06 → 06, poi righe da 16 byte («W» indirizzo 10 + dati → 06);
//     alla fine il byte 62, senza risposta.
// Attese: quelle del programma (15, 20, 25 e 100 ms dopo ogni invio).
//
// Password di programmazione: il programma del costruttore la confronta con quella
// scritta nella sua finestra e si ferma se è diversa; il controllo è solo suo (la
// radio manda la riga a chiunque). Qui, come CHIRP con la RT18, non ferma niente:
// è l'ultima voce delle impostazioni (settings_rtv447.go).
//
// Scrittura prudente. Il programma riscrive sempre tutte le 64 righe; qui:
//   - sempre le 14 righe dei canali;
//   - con una memoria letta dalla radio (riga 0x0000 con l'identificazione) anche
//     le righe 0x0000 e 0x0100-0x0170 (impostazioni e canali in scansione) e la
//     riga 0x0360 (password);
//   - con una scheda nuova, prima legge dalla radio il blocco 0x0140 e riscrive
//     la riga 0x0170 cambiando solo i due byte dei canali in scansione;
//   - mai 0x0180-0x035F e 0x0370-0x03FF, che non si sa che cosa contengano.
//
// La radio risponde al saluto «PROGRGS» come le RT22: «Identifica» non la può
// distinguere, quindi la scheda si sceglie a mano (noIdent).

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type rt22maxFam struct{ rt22Fam }

const (
	rt22maxSize  = 0x0400
	rt22maxSlots = 14
	rt22maxPwAt  = 0x0360
	rt22maxScan  = 0x017E
	rt22maxNote  = "Radio senza licenza con 14 canali senza nomi; stessa memoria della Retevis RT22, dialogo ricavato dal programma del costruttore. " +
		"Si leggono e si scrivono i canali e, dopo una lettura dalla radio, le impostazioni. La password di programmazione non ferma la lettura né la scrittura. " +
		"«Identifica» non la distingue dalle altre radio della famiglia RT22: scegli tu questa scheda. Non provata su una radio vera: prima la sola lettura."
)

var (
	rt22maxIdent   = []byte("P32073\xF8")
	rt22maxTimeout = 2 * time.Second
)

const rt22maxFormat = rt22Format + `
#seekto 0x03FF;
u8 last;
`

func init() {
	genRegister(&genModel{ID: "rt-rt22max", Vendor: "Retevis", Model: "RT22MAX", RClass: "IU0VYT_Retevis_RT22MAX", Name: "Retevis RT22MAX",
		Slots: rt22maxSlots, First: 1, Powers: []genPower{{"Bassa", 0, 2}, {"Alta", 0, 0}}, Bands: []band{{400000000, 480000000}},
		HasScan: true, NoTxOff: true, NoChirp: true, DCS: uv5rDTCS, Baud: 9600,
		Fam: rt22maxFam{}, Opt: &rt22Opt{memsize: rt22maxSize, cpsFill: true}, Notes: rt22maxNote})
}

func (rt22maxFam) noIdent()                                {}
func (rt22maxFam) layout(m *genModel) *bwEl                { return bwMust(rt22maxFormat) }
func (rt22maxFam) Match(m *genModel, img []byte) bool      { return false }
func (rt22maxFam) blankImg(m *genModel) []byte             { return bytes.Repeat([]byte{0xFF}, rt22maxSize) }
func (rt22maxFam) chirpInvalid(m *genModel, c *Chan) bool  { return c != nil && c.TxOff }
func (rt22maxFam) fit(m *genModel, c *Chan) (bool, string) { return genBandFit(m, c) }

// rt22maxFromRadio: l'immagine viene da una lettura (la riga 0x0000 della radio
// porta l'identificazione)
func rt22maxFromRadio(img []byte) bool {
	return len(img) >= rt22maxSize && bytes.HasPrefix(img, rt22maxIdent[:6])
}

func (f rt22maxFam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.rt22Fam.Get(m, img, i)
	if c != nil && c.TxOff {
		c.TxOff, c.Tx = false, c.Rx
	}
	return c
}

// Set: come la RT22; del canale che c'era restano la banda (che il programma non
// lascia cambiare) e gli altri bit del byte 13; un canale nuovo nasce stretto e
// con i bit dei canali di fabbrica (CC). I byte non usati vanno a FF.
func (f rt22maxFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.rec(i)
	old := append([]byte{}, r.Raw(img)...)
	had := !bytes.Equal(old[:4], []byte{0xFF, 0xFF, 0xFF, 0xFF}) && !bytes.Equal(old[:4], []byte{0, 0, 0, 0})
	if c != nil {
		cc := *c
		if cc.TxOff {
			cc.TxOff, cc.Tx = false, cc.Rx
		}
		c = &cc
	}
	if err := f.rt22Fam.Set(m, img, i, c); err != nil {
		return err
	}
	if c == nil {
		return nil
	}
	at := r.Off
	img[at+12], img[at+14], img[at+15] = 0xFF, 0xFF, 0xFF
	pw := img[at+13] & 0x20
	if had {
		img[at+12], img[at+14], img[at+15] = old[12], old[14], old[15]
		img[at+13] = old[13]&^0x20 | pw
	} else {
		img[at+13] = 0xCC | pw
	}
	return nil
}

// rt22maxAsk: un invio, l'attesa del programma, poi n byte di risposta
func (s *rawSess) rt22maxAsk(cmd []byte, wait time.Duration, n int) ([]byte, error) {
	if err := s.send(cmd); err != nil {
		return nil, err
	}
	if err := s.sleep(wait); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	b := readUpTo(s.ctx, s.p, n, rt22maxTimeout)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	return b, nil
}

func (s *rawSess) rt22maxAck() error {
	b, err := s.rt22maxAsk([]byte{0x06}, 15*time.Millisecond, 1)
	if err != nil {
		return err
	}
	if len(b) != 1 || b[0] != 0x06 {
		return rErr("la radio ha rifiutato la modalità di programmazione")
	}
	return nil
}

// rt22maxEnter: saluto, identificazione e lettura della riga della password
func (s *rawSess) rt22maxEnter() (id, pwRow []byte, err error) {
	b, err := s.rt22maxAsk([]byte("PROGRGS"), 15*time.Millisecond, 1)
	if err != nil {
		return nil, nil, err
	}
	if len(b) != 1 {
		return nil, nil, rErr("la radio non risponde")
	}
	if b[0] != 0x06 {
		return nil, nil, rErr("la radio non è entrata in modalità di programmazione: controlla il cavo e riaccendi la radio")
	}
	if id, err = s.rt22maxAsk([]byte{0x02}, 25*time.Millisecond, 8); err != nil {
		return nil, nil, err
	}
	if len(id) != 8 {
		return id, nil, rErr("la radio non ha inviato l'identificativo")
	}
	if !bytes.HasPrefix(id, rt22maxIdent) {
		return id, nil, rErr("modello errato: la radio si identifica come %q", id)
	}
	if b, err = s.rt22maxAsk([]byte{0x06}, 20*time.Millisecond, 1); err != nil {
		return id, nil, err
	}
	if len(b) != 1 || b[0] != 0x06 {
		return id, nil, rErr("la radio ha rifiutato la modalità di programmazione")
	}
	row, err := s.rt22maxRead(rt22maxPwAt, 16, 20*time.Millisecond)
	if err != nil {
		return id, nil, err
	}
	return id, row, nil
}

func (s *rawSess) rt22maxRead(addr, n int, wait time.Duration) ([]byte, error) {
	cmd := []byte{'R', byte(addr >> 8), byte(addr), byte(n)}
	d, err := s.rt22maxAsk(cmd, wait, 4+n)
	if err != nil {
		return nil, err
	}
	if len(d) != 4+n || d[0] != 'W' || !bytes.Equal(d[1:4], cmd[1:]) {
		return nil, rErr("lettura del blocco 0x%04X non riuscita", addr)
	}
	return d[4:], nil
}

func (f rt22maxFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt22maxSize, "Collegamento con la radio…")
	id, _, err := s.rt22maxEnter()
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	if err := s.rt22maxAck(); err != nil {
		return nil, "", genFail("Lettura", err)
	}
	img := make([]byte, 0, rt22maxSize)
	for a := 0; a < rt22maxSize; a += 64 {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		prog(a, rt22maxSize, "Lettura…")
		d, err := s.rt22maxRead(a, 64, 100*time.Millisecond)
		if err != nil {
			return nil, "", genFail("Lettura", err)
		}
		if err := s.rt22maxAck(); err != nil {
			return nil, "", genFail("Lettura", rErr("nessuna conferma leggendo il blocco 0x%04X", a))
		}
		img = append(img, d...)
	}
	prog(rt22maxSize, rt22maxSize, "Lettura completata")
	return img, fmt.Sprintf("identificativo %q", id), nil
}

// rt22maxRows: indirizzi delle righe da scrivere per l'immagine img
func rt22maxRows(img []byte) []int {
	var rows []int
	if rt22maxFromRadio(img) {
		for a := 0; a < 0x0180; a += 16 {
			rows = append(rows, a)
		}
		return append(rows, rt22maxPwAt)
	}
	for i := 0; i < rt22maxSlots; i++ {
		rows = append(rows, 0x10+16*i)
	}
	return append(rows, 0x0170)
}

func (f rt22maxFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < rt22maxSize {
		return "", rErr("immagine della memoria incompleta")
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	rows := rt22maxRows(img)
	prog(0, len(rows), "Collegamento con la radio…")
	if _, _, err := s.rt22maxEnter(); err != nil {
		return "", genFail("Identificazione", err)
	}
	if err := s.rt22maxAck(); err != nil {
		return "", genFail("Scrittura", err)
	}
	var scanRow []byte
	if !rt22maxFromRadio(img) {
		// scheda nuova: la riga dei canali in scansione si prende dalla radio e se ne
		// cambiano solo i due byte dei canali
		blk, err := s.rt22maxRead(0x0140, 64, 100*time.Millisecond)
		if err != nil {
			return "", genFail("Scrittura", err)
		}
		if err := s.rt22maxAck(); err != nil {
			return "", genFail("Scrittura", err)
		}
		scanRow = append([]byte{}, blk[0x30:0x40]...)
		copy(scanRow[14:], img[rt22maxScan:rt22maxScan+2])
	}
	for k, a := range rows {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(k, len(rows), "Scrittura…")
		row := append([]byte{}, img[a:a+16]...)
		if a == 0x0170 && scanRow != nil {
			row = scanRow
		}
		if a >= 0x10 && a < 0x10+16*rt22maxSlots && row[0] == 0xFF && row[1] == 0xFF && row[2] == 0xFF {
			for j := 3; j <= 10; j++ { // canale vuoto: come il programma
				row[j] = 0xFF
			}
		}
		b, err := s.rt22maxAsk(append([]byte{'W', byte(a >> 8), byte(a), 0x10}, row...), 15*time.Millisecond, 1)
		if err != nil {
			return "", err
		}
		if len(b) != 1 || b[0] != 0x06 {
			return "", genFail("Scrittura", rErr("la radio ha rifiutato il blocco 0x%04X", a))
		}
	}
	if _, err := s.rt22maxAsk([]byte{0x62}, 15*time.Millisecond, 0); err != nil {
		return "", err
	}
	prog(len(rows), len(rows), "Scrittura completata")
	return "", nil
}
