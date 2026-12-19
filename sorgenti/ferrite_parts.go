// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite: installazione completa, cioè la scrittura delle
// parti «spi/» del file .ffw nella memoria esterna (4.51). FUNZIONE
// Fino alla 4.61 visibile solo nelle versioni di prova (rt950ExpAllowed); dalla
// 4.62 in ogni versione, dopo le prove dal vero del 15/12/2026.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ferrite_RT950Pro_ffw_e_installazione_2026-12-02.md
// (solo i fatti del collegamento; nessuna riga del codice dell'autore). È
// l'UNICO punto del programma che usa la scrittura diretta della memoria di
// Ferrite (comando 0x62), e la usa solo così:
//   - solo parti di un file .ffw con la firma dell'autore valida;
//   - ogni destinazione ricontrollata qui, con gli intervalli fissi di ffw.go:
//     mai la taratura, mai la zona dell'aggiornamento, mai l'intestazione;
//   - la radio stessa rifiuta quelle zone, per costruzione del firmware;
//   - ogni parte riletta dalla radio come CRC-32 e confrontata;
//   - il segno finale («disposizione 3») solo se tutte le parti sono a posto.
// Se la scrittura si interrompe la radio resta in attesa sulla pagina
// dell'aggiornamento: basta ripetere l'operazione.

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"net/http"
	"strings"
	"time"
)

const (
	ferDataRead  = 0x61
	ferDataWrite = 0x62
	// operazioni di 0x61 e 0x62
	ferOpRead, ferOpCRC                         = 0, 1
	ferOpErase, ferOpProgram, ferOpStamp, ferOp = 0, 1, 2, 3
	ferProgramMax                               = 64 // un quarto di pagina: un pezzo allineato non passa mai da una pagina all'altra
	ferMarkLo, ferMarkHi                        = 0x00E000, 0x00F000
	ferMarkMagic                                = 0x564D5246
	ferLayoutMoving                             = 255
	ferPartsWord                                = "FERRITE"
	hiramPartsWord                              = "HIRAM"
)

var (
	ferStartWait  = 45 * time.Second // tempo lasciato a Ferrite per partire dopo il caricamento del firmware
	ferStartRetry = 2 * time.Second
	ferRawBusy    = 15 * time.Second // una cancellazione di settore può far rispondere «occupato» a lungo
	ferRawPause   = 20 * time.Millisecond
)

// rawCmd: comando di lettura o scrittura diretta; a «occupato» si riprova ogni
// 20 ms fino a ferRawBusy (una cancellazione di settore tiene occupata la radio).
func (s *ferSess) rawCmd(typ byte, payload []byte) ([]byte, error) {
	s.busyWait, s.busyTries = ferRawPause, int(ferRawBusy/ferRawPause)
	defer func() { s.busyWait, s.busyTries = 0, 0 }()
	return s.cmd(typ, payload)
}

// ferMarkFrom: da quale disposizione era partito uno spostamento dei dati
// rimasto a metà (-1 = nessun segno). Record da 16 byte: sigla, disposizione di
// partenza, CRC-32 dei primi 12 byte in coda; ci si ferma al primo vuoto.
func (s *ferSess) ferMarkFrom() int {
	for at := ferMarkLo; at < ferMarkHi; at += 224 {
		n := min(224, ferMarkHi-at)
		p := []byte{ferOpRead, byte(at), byte(at >> 8), byte(at >> 16), byte(at >> 24), byte(n)}
		b, err := s.cmd(ferDataRead, p)
		if err != nil {
			return -1
		}
		for o := 0; o+16 <= len(b); o += 16 {
			rec := b[o : o+16]
			if strings.Count(string(rec), "\xff") == 16 {
				return -1
			}
			if binary.LittleEndian.Uint32(rec) == ferMarkMagic && binary.LittleEndian.Uint32(rec[12:]) == crc32.ChecksumIEEE(rec[:12]) {
				return int(binary.LittleEndian.Uint16(rec[4:]))
			}
		}
	}
	return -1
}

// ferWriteParts scrive le parti del file nella radio che ha già Ferrite in funzione.
func ferWriteParts(ctx context.Context, port string, f *ffwFile, writing func(), prog Progress) error {
	m := genByID[ferriteID]
	if f.Unsigned {
		m = genByID[hiramID] // 4.65: le parti di un file senza firma vanno a un firmware derivato (Hiram)
	}
	total := 0
	for _, p := range f.Parts {
		if why := ffwTargetProblem(p.Name, p.Addr, len(p.Data), len(p.Data)); why != "" {
			return fmt.Errorf("file di aggiornamento rifiutato: %s", why)
		}
		total += len(p.Data)
	}
	if len(f.Parts) == 0 || len(f.Parts) > 255 {
		return errors.New("il file di aggiornamento non ha parti da scrivere nella memoria esterna")
	}
	prog(0, total, "Collegamento con la radio…")
	var s *ferSess
	var err error
	for end := time.Now().Add(ferStartWait); ; {
		if s, err = ferOpen(ctx, m, port); err == nil {
			break
		}
		if ctx.Err() != nil {
			return errCancelled
		}
		if time.Now().After(end) {
			return err
		}
		select {
		case <-ctx.Done():
			return errCancelled
		case <-time.After(ferStartRetry):
		}
	}
	defer s.p.Close()
	// 4.65: le parti di Ferrite non si scrivono in una radio con Hiram, né il contrario
	if err := ferWrongCard(m, s.unofficial); err != nil {
		return err
	}
	if s.layOwn == ffwLayout && s.layFound == ferLayoutMoving && s.ferMarkFrom() == ffwLayout {
		// una scrittura delle parti interrotta prima del segno finale: rifarla la completa
		s.layFound = ffwLayout
	}
	if s.layOwn != ffwLayout || s.layFound != ffwLayout {
		return fmt.Errorf("la radio usa una disposizione della memoria (%d, dati in %d) diversa da quella del file: completa l'aggiornamento con il programma dell'autore di Ferrite", s.layOwn, s.layFound)
	}
	writing()
	s.ctx = context.WithoutCancel(ctx)
	u32 := func(v int) []byte { return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)} }
	done := 0
	for k, p := range f.Parts {
		// solo un avviso per lo schermo della radio («parte 2 di 4»): la risposta non conta
		_, _ = s.cmd(ferDataWrite, []byte{ferOp, byte(k + 1), byte(len(f.Parts))})
		for sec := p.Addr; sec < p.Addr+len(p.Data); sec += ffwSector {
			if _, err := s.rawCmd(ferDataWrite, append([]byte{ferOpErase}, u32(sec)...)); err != nil {
				return ferPartsFail(p.Name, err)
			}
		}
		for off := 0; off < len(p.Data); off += ferProgramMax {
			chunk := p.Data[off:min(off+ferProgramMax, len(p.Data))]
			if strings.Count(string(chunk), "\xff") != len(chunk) { // i byte già cancellati non si scrivono
				if _, err := s.rawCmd(ferDataWrite, append(append([]byte{ferOpProgram}, u32(p.Addr+off)...), chunk...)); err != nil {
					return ferPartsFail(p.Name, err)
				}
			}
			done += len(chunk)
			prog(done, total, "Scrittura delle parti…")
		}
		b, err := s.rawCmd(ferDataRead, append(append([]byte{ferOpCRC}, u32(p.Addr)...), u32(len(p.Data))...))
		if err != nil {
			return ferPartsFail(p.Name, err)
		}
		if len(b) < 4 || binary.LittleEndian.Uint32(b) != crc32.ChecksumIEEE(p.Data) {
			return ferPartsFail(p.Name, rErr("verifica dopo la scrittura non riuscita"))
		}
	}
	if _, err := s.rawCmd(ferDataWrite, []byte{ferOpStamp, ffwLayout, 0}); err != nil {
		return ferPartsFail("", err)
	}
	prog(total, total, "Parti scritte: la radio si riavvia")
	return nil
}

func ferPartsFail(name string, err error) error {
	return fmt.Errorf("scrittura delle parti interrotta (%s: %v). Il firmware funziona lo stesso, con i testi di riserva; la radio può restare in attesa sulla pagina dell'aggiornamento: lasciala accesa e ripeti l'operazione", name, err)
}

// apiFwFerriteParts: installazione completa di Ferrite, secondo passo (sperimentale).
func (a *App) apiFwFerriteParts(r *http.Request) (interface{}, error) {
	var req struct {
		Port  string `json:"port"`
		Typed string `json:"typed"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if !a.rt950ExpAllowed() {
		return nil, errRT950Exp
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	a.fw.mu.Lock()
	f := a.fw.ffw
	a.fw.mu.Unlock()
	// 4.66: il file di Hiram (senza firma) si conferma con la sua parola, così non
	// si scambia per quello di Ferrite
	word, wait := ferPartsWord, "Attesa della radio con Ferrite"
	if f != nil && f.Unsigned {
		word, wait = hiramPartsWord, "Attesa della radio con Hiram"
	}
	if strings.TrimSpace(req.Typed) != word {
		return nil, fmt.Errorf("per confermare scrivi %s", word)
	}
	if f == nil || len(f.Parts) == 0 {
		return nil, errors.New("carica prima il file di aggiornamento .ffw di Ferrite")
	}
	return a.startJob("ferriteparts", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set(wait, true)
		err := ferWriteParts(ctx, req.Port, f, func() {
			j.set("Scrittura nella radio: non spegnere e non scollegare", false)
		}, j.prog)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"ferriteParts": len(f.Parts), "hiram": f.Unsigned}, nil
	})
}
