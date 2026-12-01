// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con il firmware Ferrite (4.49, seconda parte): lettura e
// scrittura dei canali via cavo.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ferrite_RT950Pro.md (solo i
// fatti del collegamento come li pubblica l'autore del firmware nella sua
// documentazione, riletta il 30/11/2026). Il firmware Ferrite ha una licenza
// che non permette di riusarne il codice: qui non ce n'è nemmeno una riga.
//
// Il programma non tocca mai la memoria della radio: chiede i canali (USED,
// READ_MANY) e li consegna alla radio (BEGIN, WRITE_MANY, DELETE, END), che li
// controlla e li salva lei. Taratura, impostazioni e zone non si scrivono.
//
// L'immagine è del programma (la radio non ne ha una): intestazione di 32 byte e
// 4000 posizioni da 42 byte (un byte «occupato» e il record di 41 byte come lo dà
// la radio).
//
// Sperimentale: nessuna radio vera provata; la velocità del cavo (115200 baud)
// non è scritta nella documentazione e i tempi sono larghi apposta.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

const (
	ferProto    = 3 // versione del collegamento che il programma conosce
	ferHead     = 32
	ferSlot     = 1 + ferChanLen
	ferImgSize  = ferHead + ferMaxChan*ferSlot
	ferImgMagic = "IU0VYT-FERRITE\x00\x01"

	ferHello    = 0x01
	ferDelete   = 0x12
	ferBegin    = 0x13
	ferEnd      = 0x14
	ferUsed     = 0x15
	ferReadMany = 0x17
	ferWrMany   = 0x18

	ferWhatChan = 2
	ferPerFrame = 5 // canali per pacchetto (un record con indice e lunghezza occupa 44 byte)

	ferReplyWait = 2 * time.Second
	ferBusyWait  = 200 * time.Millisecond
	ferBusyTries = 25

	// valori di un canale nuovo, presi dall'esempio della documentazione
	ferNewStep    = 10
	ferNewSquelch = 10 // 10 = squelch generale
)

type ferFam struct{}

func init() {
	genRegister(&genModel{ID: "rtl-rt950pro-ferrite", Vendor: "Radtel", Model: "RT-950 Pro", Variant: "Ferrite", RClass: "IU0VYT_Ferrite",
		Name: "Radtel RT-950 Pro (firmware Ferrite)", Slots: ferMaxChan, First: 1, NameMax: ferNameLen, Charset: charsetASCII,
		Powers: []genPower{{"Alta", 0, 0}, {"Media", 0, 1}, {"Bassa", 0, 2}},
		Bands:  []band{{nicfwMinHz, nicfwMaxHz}}, Narrow: true, NoChirp: true, DCS: dtcsCodes, Baud: 115200, Fam: ferFam{},
		Notes: "Radtel RT-950 Pro con il firmware libero Ferrite: 4000 canali con nomi fino a 16 caratteri. Cavo di programmazione della radio, " +
			"115200 baud, radio accesa. Sperimentale: non ancora provato su una radio vera; prima leggi la radio e conserva la copia. " +
			"Il programma consegna i canali alla radio, che li controlla e li salva lei: taratura, impostazioni e zone non vengono mai scritte; " +
			"prima di scrivere il programma rilegge la radio e manda solo i canali cambiati. "})
}

// la scheda si sceglie a mano: il saluto di Ferrite non entra nel giro di «Identifica»
func (ferFam) noIdent() {}

func (ferFam) imgSize(m *genModel) int { return ferImgSize }
func (ferFam) fitBySet()               {}

func ferBlank() []byte {
	img := make([]byte, ferImgSize)
	copy(img, ferImgMagic)
	img[16], img[17] = ferProto, ferChanLen
	return img
}

func (ferFam) Match(m *genModel, img []byte) bool {
	return len(img) == ferImgSize && bytes.HasPrefix(img, []byte(ferImgMagic)) && img[17] == ferChanLen
}

func (ferFam) slot(img []byte, i int) []byte { return img[ferHead+i*ferSlot : ferHead+(i+1)*ferSlot] }

func (f ferFam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, f.slot(img, i)...)
}

// PutRec: il record porta con sé il numero del canale, che va rimesso a posto
func (f ferFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	s := f.slot(img, i)
	copy(s, raw)
	if s[0] == 1 {
		binary.LittleEndian.PutUint16(s[1:], uint16(i))
	}
}

func (f ferFam) Get(m *genModel, img []byte, i int) *Chan {
	s := f.slot(img, i)
	if s[0] != 1 {
		return nil
	}
	fc, err := ferChanDecode(s[1:])
	if err != nil || fc.RxHz < nicfwMinHz || fc.RxHz > nicfwMaxHz {
		return nil
	}
	c := &Chan{Rx: fc.RxHz, Tx: fc.RxHz + fc.Offset, Name: fc.Name, Narrow: fc.Mode == 1, Power: 2 - fc.Power, Scan: s[1+39]&1 == 0}
	if fc.Split {
		c.Tx = fc.Offset
	}
	if s[1+39]&4 != 0 || c.Tx < nicfwMinHz || c.Tx > nicfwMaxHz {
		c.TxOff, c.Tx = true, c.Rx
	}
	c.RxTone, c.TxTone = nicfwToneStr(fc.RxTone), nicfwToneStr(fc.TxTone)
	return c
}

func (f ferFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	s := f.slot(img, i)
	if c == nil {
		for k := range s {
			s[k] = 0
		}
		return nil
	}
	if c.Rx%10 != 0 || c.Rx < nicfwMinHz || c.Rx > nicfwMaxHz {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	if tx%10 != 0 || tx < nicfwMinHz || tx > nicfwMaxHz {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(tx))
	}
	rt, err := nicfwTone(c.RxTone)
	if err != nil {
		return err
	}
	tt, err := nicfwTone(c.TxTone)
	if err != nil {
		return err
	}
	var fc *ferChan
	if s[0] == 1 {
		fc, _ = ferChanDecode(s[1:])
	}
	if fc == nil {
		// canale nuovo: nessuna zona, passo e squelch come nell'esempio della documentazione
		fc = &ferChan{}
		fc.raw[35], fc.raw[36] = ferNewStep, ferNewSquelch
	}
	fc.Num, fc.RxHz, fc.Name = i+1, c.Rx, m.cleanName(c.Name)
	fc.RxTone, fc.TxTone = rt, tt
	if c.Power < 0 || c.Power > 2 {
		return fmt.Errorf("canale %d: valori che la radio non accetta", i+1)
	}
	fc.Power = 2 - c.Power
	switch {
	case c.Narrow:
		fc.Mode = 1
	case fc.Mode == 1:
		fc.Mode = 0 // l'AM (2) di un canale già presente resta com'è
	}
	if fc.Split {
		fc.Offset = tx // in «split» si scrive la frequenza di trasmissione
	} else {
		fc.Offset = tx - c.Rx
	}
	if c.TxOff && !fc.Split {
		fc.Offset = 0
	}
	raw, err := fc.encode()
	if err != nil {
		return err
	}
	raw[39] &^= 1 | 4
	if !c.Scan {
		raw[39] |= 1
	}
	if c.TxOff {
		raw[39] |= 4
	}
	s[0] = 1
	copy(s[1:], raw)
	return nil
}

// ---------------------------------------------------------------- collegamento

type ferSess struct {
	*rawSess
	seq  byte
	caps byte
}

// recv: un pacchetto (i byte fino al 00 di chiusura); i 00 isolati si saltano
func (s *ferSess) recv(to time.Duration) (typ, seq byte, payload []byte, err error) {
	deadline := time.Now().Add(to)
	var raw []byte
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return 0, 0, nil, errTimeout
		}
		b := make([]byte, 1)
		if err := s.p.ReadFull(s.ctx, b, left); err != nil {
			if s.ctx.Err() != nil {
				return 0, 0, nil, errCancelled
			}
			return 0, 0, nil, errTimeout
		}
		if b[0] != 0 {
			if raw = append(raw, b[0]); len(raw) > ferMaxPayload+8 {
				return 0, 0, nil, rErr("risposta inattesa della radio")
			}
			continue
		}
		if len(raw) == 0 {
			continue
		}
		typ, seq, payload, err = ferParse(raw)
		if err != nil {
			return 0, 0, nil, rErr("risposta inattesa della radio")
		}
		return typ, seq, payload, nil
	}
}

// ferRefusal: la radio ha risposto con un esito diverso da «bene»
type ferRefusal struct {
	code byte
	why  string
}

func (e ferRefusal) Error() string {
	if e.why != "" {
		return fmt.Sprintf("la radio ha rifiutato la scrittura (%q)", e.why)
	}
	return fmt.Sprintf("risposta inattesa della radio (%02X)", e.code)
}

// cmd: richiesta e risposta (senza il byte dell'esito). «Occupato» si riprova
// dopo una pausa; ogni altro esito diverso da «bene» è un errore.
func (s *ferSess) cmd(typ byte, payload []byte) ([]byte, error) {
	for try := 0; ; try++ {
		s.seq++
		pkt, err := ferFrame(typ, s.seq, payload)
		if err != nil {
			return nil, err
		}
		if err := s.send(pkt); err != nil {
			return nil, err
		}
		rt, rs, data, err := s.recv(ferReplyWait)
		if err != nil {
			return nil, err
		}
		if rt != typ|0x80 || rs != s.seq || len(data) < 1 {
			return nil, rErr("risposta inattesa della radio")
		}
		switch data[0] {
		case ferOK:
			return data[1:], nil
		case ferBusy:
			if try >= ferBusyTries {
				return nil, errTimeout
			}
			if err := s.sleep(ferBusyWait); err != nil {
				return nil, err
			}
		case ferInvalid:
			return data[1:], ferRefusal{data[0], ferText(data[1:])}
		default:
			return nil, ferRefusal{code: data[0]}
		}
	}
}

// ferText: testo stampabile di un motivo dato dalla radio
func ferText(b []byte) string {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c >= 0x20 && c <= 0x7E {
			out = append(out, c)
		}
	}
	return string(out)
}

func ferOpen(ctx context.Context, m *genModel, port string) (*ferSess, error) {
	rs, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, err
	}
	s := &ferSess{rawSess: rs}
	fail := func(err error) (*ferSess, error) {
		s.p.Close()
		return nil, genFail("Identificazione", err)
	}
	// un byte 00 per prendere la linea, poi il saluto (senza chiedere la compressione)
	if err := s.send([]byte{0}); err != nil {
		return fail(err)
	}
	hello := append([]byte{ferProto, 0, 0, 0, 0, 0, 0, 0, 0}, "IU0VYT Flash"...)
	d, err := s.cmd(ferHello, hello)
	if err != nil {
		return fail(err)
	}
	// risposta: protocollo, dati massimi, «si può proseguire», versione (lunghezza
	// e testo), tipo di compilazione, due byte di capacità, disposizione
	if len(d) < 4 || d[0] != ferProto {
		return fail(rErr("versione della radio sconosciuta (% X)", d[:min(len(d), 4)]))
	}
	if d[2] != 1 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	if n := 4 + int(d[3]); len(d) > n+1 {
		s.caps = d[n+1]
	}
	return s, nil
}

// readAll: i canali occupati della radio, nell'immagine del programma
func (s *ferSess) readAll(prog Progress, what string) ([]byte, error) {
	img := ferBlank()
	f := ferFam{}
	// mappa dei canali occupati
	used := make([]bool, ferMaxChan)
	total := 0
	for first := 0; first < ferMaxChan; {
		d, err := s.cmd(ferUsed, []byte{ferWhatChan, byte(first), byte(first >> 8)})
		if err != nil {
			return nil, err
		}
		if len(d) < 5 || int(binary.LittleEndian.Uint16(d[2:])) != first {
			return nil, rErr("risposta inattesa della radio")
		}
		bits := d[4:]
		for i := 0; i < len(bits)*8 && first+i < ferMaxChan; i++ {
			if bits[i/8]>>(i%8)&1 != 0 {
				used[first+i] = true
				total++
			}
		}
		first += len(bits) * 8
	}
	prog(0, total, what)
	got := 0
	for start := 0; start < ferMaxChan && got < total; {
		n := ferMaxChan - start
		d, err := s.cmd(ferReadMany, []byte{ferWhatChan, byte(start), byte(start >> 8), byte(n), byte(n >> 8)})
		if err != nil {
			return nil, err
		}
		if len(d) < 2 {
			return nil, rErr("risposta inattesa della radio")
		}
		next := int(binary.LittleEndian.Uint16(d))
		for d = d[2:]; len(d) > 0; {
			if len(d) < 3 || len(d) < 3+int(d[2]) {
				return nil, rErr("risposta inattesa della radio")
			}
			idx, n := int(binary.LittleEndian.Uint16(d)), int(d[2])
			rec := d[3 : 3+n]
			d = d[3+n:]
			fc, err := ferChanDecode(rec)
			if err != nil || idx >= ferMaxChan || fc.Num != idx+1 || !used[idx] || f.slot(img, idx)[0] == 1 {
				return nil, rErr("risposta inattesa della radio")
			}
			sl := f.slot(img, idx)
			sl[0] = 1
			copy(sl[1:], fc.raw[:])
			got++
		}
		if next <= start {
			break
		}
		start = next
		prog(got, total, what)
	}
	if got != total {
		return nil, rErr("risposta inattesa della radio")
	}
	return img, nil
}

func (f ferFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, 1, "Collegamento con la radio…")
	s, err := ferOpen(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	img, err := s.readAll(prog, "Lettura…")
	if err != nil {
		return nil, "", err
	}
	prog(1, 1, "Lettura completata")
	return img, "", nil
}

func (f ferFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if !f.Match(m, img) {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	prog(0, 1, "Collegamento con la radio…")
	s, err := ferOpen(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	now, err := s.readAll(prog, "Lettura della radio prima della scrittura…")
	if err != nil {
		return "", err
	}
	var put, del []int
	for i := 0; i < ferMaxChan; i++ {
		a, b := f.slot(img, i), f.slot(now, i)
		switch {
		case a[0] == 1 && !bytes.Equal(a, b):
			if fc, err := ferChanDecode(a[1:]); err != nil || fc.Num != i+1 {
				return "", fmt.Errorf("canale %d: valori che la radio non accetta", i+1)
			}
			put = append(put, i)
		case a[0] != 1 && b[0] == 1:
			del = append(del, i)
		}
	}
	total := len(put) + len(del)
	if total == 0 {
		prog(1, 1, "Scrittura completata")
		return "", nil
	}
	if _, err := s.cmd(ferBegin, []byte{byte(total), byte(total >> 8)}); err != nil {
		return "", err
	}
	done := 0
	work := func() error {
		for len(put) > 0 {
			n := min(len(put), ferPerFrame)
			pl := []byte{ferWhatChan}
			for _, i := range put[:n] {
				pl = append(pl, byte(i), byte(i>>8), ferChanLen)
				pl = append(pl, f.slot(img, i)[1:]...)
			}
			d, err := s.cmd(ferWrMany, pl)
			if err != nil {
				return err
			}
			if len(d) < 1 || int(d[0]) != n {
				return rErr("la radio non ha confermato la scrittura")
			}
			put = put[n:]
			done += n
			prog(done, total, "Scrittura…")
		}
		for _, i := range del {
			if _, err := s.cmd(ferDelete, []byte{ferWhatChan, byte(i), byte(i >> 8)}); err != nil {
				return err
			}
			done++
			prog(done, total, "Scrittura…")
		}
		return nil
	}
	werr := work()
	// la chiusura si manda sempre, anche dopo un errore: toglie dalla radio la
	// schermata di avanzamento
	_, eerr := s.cmd(ferEnd, nil)
	if werr != nil {
		return "", werr
	}
	if eerr != nil {
		return "", eerr
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
