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
// controlla e li salva lei. La taratura non si scrive (4.66: le zone sì, vedi
// ferrite_zone.go).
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
	"strings"
	"time"
)

const (
	ferProto   = 1 // versione del collegamento (Ferrite dalla 0.8.5 in poi: 1; il 3 delle versioni precedenti non esiste più)
	ferHead    = 32
	ferSlot    = 1 + ferChanLen
	ferImgSize = ferHead + ferMaxChan*ferSlot // immagine delle versioni 4.49 e 4.50: solo i canali
	// 4.51: in coda il record delle impostazioni come lo dà la radio (lunghezza in
	// due byte, 0 = non letto, poi il record)
	ferSetMax   = 1022
	ferSetLenAt = ferImgSize
	ferSetBase  = ferImgSize + 2
	ferImgFull  = ferSetBase + ferSetMax
	ferImgMagic = "IU0VYT-FERRITE\x00\x01"

	ferHello = 0x01
	// 4.62: bit 6 del tipo di compilazione nella risposta al saluto = non è una
	// versione ufficiale di Ferrite (fatto della documentazione pubblica)
	ferUnofficial = 0x40
	ferDelete     = 0x12
	ferBegin      = 0x13
	ferEnd        = 0x14
	ferUsed       = 0x15
	ferReadMany   = 0x17
	ferWrMany     = 0x18

	ferWhatChan = 2
	ferPerFrame = 5 // canali per pacchetto (un record con indice e lunghezza occupa 44 byte)

	ferBusyWait  = 200 * time.Millisecond
	ferBusyTries = 25

	// valori di un canale nuovo, presi dall'esempio della documentazione
	ferNewStep    = 10
	ferNewSquelch = 10 // 10 = squelch generale
)

// attesa di una risposta (una variabile solo per le prove)
var ferReplyWait = 2 * time.Second

type ferFam struct{}

const (
	ferriteID = "rtl-rt950pro-ferrite"
	hiramID   = "rtl-rt950pro-hiram"
)

func init() {
	genRegister(&genModel{ID: ferriteID, Vendor: "Radtel", Model: "RT-950 Pro", Variant: "Ferrite", RClass: "IU0VYT_Ferrite",
		Name: "Radtel RT-950 Pro (firmware Ferrite)", Slots: ferMaxChan, First: 1, NameMax: ferNameLen, Charset: charsetASCII,
		Powers: []genPower{{"Alta", 0, 0}, {"Media", 0, 1}, {"Bassa", 0, 2}},
		Bands:  []band{{nicfwMinHz, nicfwMaxHz}}, Narrow: true, NoChirp: true, DCS: dtcsCodes, Baud: 115200, Fam: ferFam{},
		Notes: "Radtel RT-950 Pro con il firmware Ferrite: 4000 canali con nomi fino a 16 caratteri. Cavo di programmazione della radio, " +
			"115200 baud, radio accesa. Prima leggi la radio e conserva la copia. " +
			"Il programma consegna canali e zone alla radio, che li controlla e li salva lei: la taratura non viene mai scritta; " +
			"ogni canale può stare in una zona (colonna «Zona»; le zone si creano con «✎ Nomi delle zone»); " +
			"le impostazioni si leggono e, se le cambi, le controlla e le applica la radio; " +
			"prima di scrivere il programma rilegge la radio e manda solo i canali cambiati. "})
	// 4.65: scheda propria per i firmware derivati da Ferrite (Hiram). Stesso
	// collegamento e stessi canali: la radio si distingue dal bit «non ufficiale»
	// del saluto. Registrata DOPO Ferrite: la capofila del gruppo di «Identifica»
	// resta la scheda Ferrite.
	genRegister(&genModel{ID: hiramID, Vendor: "Radtel", Model: "RT-950 Pro", Variant: "Hiram", RClass: "IU0VYT_Hiram",
		Name: "Radtel RT-950 Pro (firmware Hiram)", Slots: ferMaxChan, First: 1, NameMax: ferNameLen, Charset: charsetASCII,
		Powers: []genPower{{"Alta", 0, 0}, {"Media", 0, 1}, {"Bassa", 0, 2}},
		Bands:  []band{{nicfwMinHz, nicfwMaxHz}}, Narrow: true, NoChirp: true, DCS: dtcsCodes, Baud: 115200, Fam: ferFam{},
		Notes: "Radtel RT-950 Pro con il firmware Hiram: 4000 canali con nomi fino a 16 caratteri. Cavo di programmazione della radio, " +
			"115200 baud, radio accesa. Prima leggi la radio e conserva la copia. " +
			"Il programma consegna canali e zone alla radio, che li controlla e li salva lei: la taratura non viene mai scritta; " +
			"ogni canale può stare in una zona (colonna «Zona»; le zone si creano con «✎ Nomi delle zone»); " +
			"le impostazioni si leggono e, se le cambi, le controlla e le applica la radio; " +
			"prima di scrivere il programma rilegge la radio e manda solo i canali cambiati. "})
}

// ferIsHiram: la scheda dei firmware derivati da Ferrite
func ferIsHiram(m *genModel) bool { return m != nil && m.ID == hiramID }

// ferWrongCard (4.65): la radio collegata ha l'altro firmware della famiglia
// (ufficiale con la scheda Hiram, o derivato con la scheda Ferrite)
func ferWrongCard(m *genModel, unofficial bool) error {
	if unofficial == ferIsHiram(m) {
		return nil
	}
	got := "Ferrite"
	if unofficial {
		got = "Hiram"
	}
	return rErr("modello errato: la radio si identifica come %s (attesa %s)", got, m.Name)
}

// 4.61: Ferrite entra nel giro di «Identifica» e nell'identificazione automatica
// (prove di Daniele del 14/12/2026, passi 4.2 e 6.2: dopo l'installazione la
// radio non veniva riconosciuta e la scheda andava scelta a mano; fino alla 4.60
// il saluto era fuori dal giro perché nessuna radio vera lo aveva confermato).
// In coda al giro: per le altre radio la ricerca resta quella di prima.
func (ferFam) identLast() {}

// quick (4.61): controllo breve con la scheda già aperta. È il solo saluto, che
// Ferrite riceve in funzionamento normale e che non cambia niente nella radio
// (caso 1 di identquick.go); ferOpen controlla versione del collegamento e
// consenso della radio.
func (ferFam) quick(ctx context.Context, m *genModel, port string) error {
	s, err := ferOpen(ctx, m, port)
	if err != nil {
		return err
	}
	defer s.p.Close()
	// 4.65: la scheda aperta deve essere quella del firmware che risponde
	if err := ferWrongCard(m, s.unofficial); err != nil {
		return genFail("Identificazione", err)
	}
	return nil
}

func (ferFam) imgSize(m *genModel) int { return ferImgFull }
func (ferFam) fitBySet()               {}

func ferBlank() []byte {
	img := make([]byte, ferImgP) // 4.71: in coda le posizioni dei canali (nessuna)
	copy(img, ferImgMagic)
	img[16], img[17] = ferProto, ferChanLen
	ferPutZones(img, nil) // 4.66: zone «non lette» finché non si legge la radio
	return img
}

// ferBlankFor: immagine vuota della scheda (quella di Hiram porta il segno «derivato»)
func ferBlankFor(m *genModel) []byte {
	img := ferBlank()
	if ferIsHiram(m) {
		img[ferDerivedAt] = 1
	}
	return img
}

func (ferFam) Match(m *genModel, img []byte) bool {
	// le copie salvate con la 4.49 e la 4.50 (senza le impostazioni in coda) si aprono ancora
	// (4.66: in coda anche le zone; le copie senza zone si aprono ancora;
	// 4.71: in coda anche le posizioni dei canali, come sopra)
	if !(len(img) == ferImgSize || len(img) == ferImgFull || len(img) == ferImgZ || len(img) == ferImgP) || !bytes.HasPrefix(img, []byte(ferImgMagic)) || img[17] != ferChanLen {
		return false
	}
	// 4.65: un'immagine letta da un firmware derivato è della scheda Hiram, le
	// altre della scheda Ferrite (anche i file «derivati» salvati con 4.63 e 4.64
	// dalla scheda Ferrite si aprono così nella scheda giusta)
	return ferDerived(img) == ferIsHiram(m)
}

func (ferFam) slot(img []byte, i int) []byte { return img[ferHead+i*ferSlot : ferHead+(i+1)*ferSlot] }

// Rec (4.71): con le posizioni nell'immagine i dati grezzi di un canale portano
// anche la sua posizione, così spostarlo non la arrotonda
func (f ferFam) Rec(m *genModel, img []byte, i int) []byte {
	r := append([]byte{}, f.slot(img, i)...)
	if ferHasPos(img) {
		r = append(r, ferPosRec(img, i)...)
	}
	return r
}

// PutRec: il record porta con sé il numero del canale, che va rimesso a posto
func (f ferFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	s := f.slot(img, i)
	copy(s, raw[:min(len(raw), ferSlot)])
	if s[0] == 1 {
		binary.LittleEndian.PutUint16(s[1:], uint16(i))
	}
	if ferHasPos(img) && len(raw) == ferSlot+ferPosSlot {
		copy(ferPosRec(img, i), raw[ferSlot:])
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
	// 4.66: la zona del canale (0 = nessuna). Una zona che non esiste più (la
	// radio può lasciarne il numero in un canale) vale «nessuna»
	c.Zone = fc.Zone
	if zn, known := ferZoneCount(img); known && c.Zone > zn {
		c.Zone = 0
	}
	c.Loc = ferLocText(img, i) // 4.71: posizione del ponte
	return c
}

func (f ferFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	s := f.slot(img, i)
	if c == nil {
		for k := range s {
			s[k] = 0
		}
		return ferSetLoc(img, i, "") // 4.71: con il canale va via la sua posizione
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
		fc.raw[2], fc.raw[3] = 0xFF, 0xFF
	}
	fc.Num, fc.RxHz, fc.Name = i+1, c.Rx, m.cleanName(c.Name)
	// 4.66: la zona si cambia solo se l'immagine ha le zone lette dalla radio;
	// altrimenti il canale tiene quella che ha (uno nuovo resta senza)
	if zn, known := ferZoneCount(img); known {
		if c.Zone < 0 || c.Zone > zn {
			return fmt.Errorf("canale %d: la zona %d non esiste nella radio", i+1, c.Zone)
		}
		fc.Zone = c.Zone
	}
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
	// 4.71: posizione del ponte (prima di toccare il canale: un testo sbagliato
	// non lascia il lavoro a metà)
	if err := ferSetLoc(img, i, c.Loc); err != nil {
		return err
	}
	s[0] = 1
	copy(s[1:], raw)
	return nil
}

// ferDerivedAt: byte dell'intestazione dell'immagine, 1 = letta da un firmware derivato
const ferDerivedAt = 18

func ferDerived(img []byte) bool { return len(img) >= ferImgFull && img[ferDerivedAt] == 1 }

// ---------------------------------------------------------------- collegamento

type ferSess struct {
	*rawSess
	seq  byte
	caps byte
	// 4.51: disposizione della memoria che il firmware usa e quella in cui sono i
	// dati (uguali quando tutto è a posto; -1 = la radio non le ha dette), e la
	// versione del firmware come la scrive la radio
	layOwn, layFound int
	version          string
	// 4.62: compilazione non ufficiale (bit 6 del tipo di compilazione): un
	// firmware derivato da Ferrite, per esempio Hiram. Stesso collegamento,
	// stessi canali e stesso record delle impostazioni (4.65: scheda propria)
	unofficial bool
	// attesa e tentativi per «occupato» (0 = quelli normali): la scrittura
	// diretta usa pause più corte per più tempo
	busyWait  time.Duration
	busyTries int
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
			wait, tries := ferBusyWait, ferBusyTries
			if s.busyTries > 0 {
				wait, tries = s.busyWait, s.busyTries
			}
			if try >= tries {
				return nil, errTimeout
			}
			if err := s.sleep(wait); err != nil {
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
	if len(d) < 4 {
		return fail(rErr("risposta inattesa della radio (% X)", d))
	}
	if d[0] != ferProto {
		// 4.60: un numero diverso è una versione di Ferrite che il programma non conosce
		return fail(rErr("questa versione di Ferrite non è ancora gestita dal programma (collegamento %d): per ora usa Ferrite Console", int(d[0])))
	}
	if d[2] != 1 {
		return fail(rErr("la radio ha rifiutato la modalità di programmazione"))
	}
	s.layOwn, s.layFound = -1, -1
	if n := 4 + int(d[3]); len(d) > n+1 {
		s.caps = d[n+1]
		s.version = ferText(d[4:n])
		s.unofficial = d[n]&ferUnofficial != 0
		if len(d) > n+3 {
			s.layOwn, s.layFound = int(d[n+2]), int(d[n+3])
		}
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
	// 4.65: letta dalla scheda sbagliata la radio non si legge. Durante
	// «Identifica» invece si legge comunque (il tentativo parte dalla capofila del
	// gruppo) e la scheda giusta la sceglie Match dal segno nell'immagine
	if !inIdentify(ctx) {
		if err := ferWrongCard(m, s.unofficial); err != nil {
			return nil, "", genFail("Identificazione", err)
		}
	}
	img, err := s.readAll(prog, "Lettura…")
	if err != nil {
		return nil, "", err
	}
	// 4.51: il record delle impostazioni; una radio che non lo dà resta senza
	rec, err := s.readSettings()
	if _, refused := err.(ferRefusal); err != nil && !refused {
		return nil, "", err
	}
	ferPutSettings(img, rec)
	// 4.66: le zone (nome e scelte di ognuna)
	zones, err := s.readZones()
	if err != nil {
		return nil, "", err
	}
	ferPutZones(img, zones)
	if zones != nil {
		// un canale può nominare una zona che non esiste più: vale «nessuna zona»
		for i := 0; i < ferMaxChan; i++ {
			if sl := f.slot(img, i); sl[0] == 1 {
				if zn := binary.LittleEndian.Uint16(sl[1+2:]); zn != ferNoZone && int(zn) >= len(zones) {
					binary.LittleEndian.PutUint16(sl[1+2:], ferNoZone)
				}
			}
		}
	}
	// 4.71: la posizione del ponte di ogni canale che ne ha una (un firmware che
	// non le dà lascia tutti i canali senza)
	pos, err := s.readPositions(prog, "Lettura delle posizioni dei canali…")
	if err != nil {
		return nil, "", err
	}
	ferPutPositions(img, pos)
	prog(1, 1, "Lettura completata")
	// 4.63: un firmware derivato (non ufficiale) resta segnato nell'immagine
	if s.unofficial {
		img[ferDerivedAt] = 1
	}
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
	// 4.65: scheda sbagliata per il firmware che risponde: non si scrive niente
	if err := ferWrongCard(m, s.unofficial); err != nil {
		return "", genFail("Identificazione", err)
	}
	now, err := s.readAll(prog, "Lettura della radio prima della scrittura…")
	if err != nil {
		return "", err
	}
	// 4.66: zone. Con le zone lette dalla radio nell'immagine, quelle cambiate o
	// nuove si scrivono PRIMA dei canali (in ordine: una zona nuova si aggiunge
	// solo in coda) e quelle tolte si cancellano DOPO, dall'ultima; senza, le zone
	// della radio restano come sono e i canali devono nominare zone che esistono
	have, err := s.readZones()
	if err != nil {
		return "", err
	}
	var zput, zdel []int
	if zn, known := ferZoneCount(img); known && have != nil {
		for z := 0; z < zn; z++ {
			if !ferZoneNameOK(ferZoneNameOf(ferZoneRec(img, z))) {
				return "", fmt.Errorf("zona %d: il nome deve avere da 1 a %d caratteri (lettere senza accenti, cifre e simboli)", z+1, ferZoneName)
			}
			if z >= len(have) || !bytes.Equal(have[z], ferZoneRec(img, z)) {
				zput = append(zput, z)
			}
		}
		for z := len(have) - 1; z >= zn; z-- {
			zdel = append(zdel, z)
		}
		if err := ferZoneCheck(f, img, zn); err != nil {
			return "", err
		}
	} else {
		limit := ferZoneMax // un firmware che non dà le zone: le controlla la radio
		if have != nil {
			limit = len(have)
		}
		if err := ferZoneCheck(f, img, limit); err != nil {
			return "", err
		}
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
	// 4.51: impostazioni. Si mandano solo se sono cambiate rispetto alla radio e se
	// il record ha la stessa lunghezza (stessa versione del firmware); la radio le
	// controlla, corregge i valori fuori posto e tiene per sé quelle protette
	note := ""
	if want := ferGetSettings(img); len(want) > 0 {
		have, err := s.readSettings()
		switch _, refused := err.(ferRefusal); {
		case err != nil && !refused:
			return "", err
		case refused || len(have) != len(want):
			note = "Le impostazioni non sono state scritte: il firmware della radio è di una versione diversa da quella del file. Leggi la radio e modificale di nuovo."
		case !bytes.Equal(have, want):
			if err := s.writeSettings(want); err != nil {
				return "", err
			}
		}
	}
	// 4.71: posizioni dei canali. Si confrontano con quelle che la radio ha adesso
	// e si mandano DOPO i canali (vale anche per un canale nuovo); un'immagine
	// senza posizioni (file di una versione precedente) lascia quelle della radio
	var pset, pclr []int
	if ferHasPos(img) {
		havePos, err := s.readPositions(nil, "")
		if err != nil {
			return "", err
		}
		for i := 0; i < ferMaxChan; i++ {
			if p := ferPosRec(img, i); f.slot(img, i)[0] == 1 && p[0] == 1 && !ferPosOK(p[1:]) {
				return "", locErr(i + 1)
			}
		}
		if havePos != nil {
			// la radio lascia a un canale riscritto la posizione che aveva: se
			// nell'immagine quel canale non ne ha più, va tolta
			pset, pclr = ferPosPlan(img, havePos)
		} else if set, _ := ferPosPlan(img, map[int][]byte{}); len(set) > 0 {
			note = strings.TrimSpace(note + " Le posizioni dei canali non sono state scritte: questa versione del firmware non le accetta via cavo.")
		}
	}
	total := len(put) + len(del) + len(zput) + len(zdel) + len(pset) + len(pclr)
	if total == 0 {
		prog(1, 1, "Scrittura completata")
		return note, nil
	}
	if _, err := s.cmd(ferBegin, []byte{byte(total), byte(total >> 8)}); err != nil {
		return "", err
	}
	done := 0
	work := func() error {
		for _, z := range zput {
			if err := s.writeZone(z, ferZoneRec(img, z)); err != nil {
				return err
			}
			done++
			prog(done, total, "Scrittura…")
		}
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
		// 4.71: posizioni, dopo i canali a cui appartengono
		for _, job := range []struct {
			idx   []int
			clear bool
		}{{pset, false}, {pclr, true}} {
			for idx := job.idx; len(idx) > 0; {
				n := min(len(idx), ferPosFrame)
				if err := s.writePositions(img, idx[:n], job.clear); err != nil {
					return err
				}
				idx = idx[n:]
				done += n
				prog(done, total, "Scrittura…")
			}
		}
		for _, i := range del {
			if _, err := s.cmd(ferDelete, []byte{ferWhatChan, byte(i), byte(i >> 8)}); err != nil {
				return err
			}
			done++
			prog(done, total, "Scrittura…")
		}
		for _, z := range zdel {
			if _, err := s.cmd(ferDelete, []byte{ferWhatZone, byte(z), byte(z >> 8)}); err != nil {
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
	return note, nil
}

// ---------------------------------------------------------------- impostazioni (4.51)

const (
	ferRead      = 0x10
	ferWrite     = 0x11
	ferWhatSet   = 1
	ferSetChunk  = 200
	ferReadChunk = 200
)

// ferGetSettings: record delle impostazioni conservato nell'immagine (nil = non letto)
func ferGetSettings(img []byte) []byte {
	if len(img) < ferImgFull {
		return nil
	}
	n := int(img[ferSetLenAt]) | int(img[ferSetLenAt+1])<<8
	if n == 0 || n > ferSetMax {
		return nil
	}
	return img[ferSetBase : ferSetBase+n]
}

func ferPutSettings(img, rec []byte) {
	if len(img) < ferImgFull || len(rec) > ferSetMax {
		return
	}
	img[ferSetLenAt], img[ferSetLenAt+1] = byte(len(rec)), byte(len(rec)>>8)
	copy(img[ferSetBase:], rec)
}

// readSettings: lettura a pezzi (cosa, indice 0, posizione, quanti byte); la
// risposta porta la lunghezza totale del record e poi i byte chiesti.
func (s *ferSess) readSettings() ([]byte, error) {
	var rec []byte
	for {
		off := len(rec)
		d, err := s.cmd(ferRead, []byte{ferWhatSet, 0, 0, byte(off), byte(off >> 8), ferReadChunk})
		if err != nil {
			return nil, err
		}
		if len(d) < 2 {
			return nil, rErr("risposta inattesa della radio")
		}
		total := int(d[0]) | int(d[1])<<8
		if total == 0 || total > ferSetMax || len(d)-2 > total-off || (len(d) == 2 && off < total) {
			return nil, rErr("risposta inattesa della radio")
		}
		rec = append(rec, d[2:]...)
		if len(rec) >= total {
			return rec, nil
		}
	}
}

// writeSettings: scrittura a pezzi, in ordine (cosa, indice 0, posizione,
// lunghezza totale, dati); la radio applica il record quando è completo.
func (s *ferSess) writeSettings(rec []byte) error {
	for off := 0; off < len(rec); off += ferSetChunk {
		end := min(off+ferSetChunk, len(rec))
		p := append([]byte{ferWhatSet, 0, 0, byte(off), byte(off >> 8), byte(len(rec)), byte(len(rec) >> 8)}, rec[off:end]...)
		if _, err := s.cmd(ferWrite, p); err != nil {
			return err
		}
	}
	return nil
}
