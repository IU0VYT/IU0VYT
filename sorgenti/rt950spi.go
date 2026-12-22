// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro: copia intera della memoria (4 MiB), prima parte (4.49).
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_RT950Pro_copia_intera.md, che
// riporta solo i fatti del collegamento come li pubblica nicsure nel suo
// documento «Serial Protocol» (lettura a blocchi da 4096 byte, cambio di
// velocità). Qui non c'è codice suo.
//
// La radio risponde a questi comandi solo con il firmware «Backup & Restore» di
// nicsure (o con nicFW950) caricato: il file del firmware lo sceglie l'utente e
// non fa parte del programma.
//
// C'è SOLO la lettura: la copia non cambia niente nella radio. La offre la
// finestra del firmware (pulsante «Copia intera della memoria», decisione di
// Daniele del 30/11/2026). Il ripristino, che riscrive anche la taratura, non
// c'è: si farà solo dopo che la copia sarà stata provata su una radio vera.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	spiBlock    = 4096
	spiBlocks   = 1024
	spiSize     = spiBlock * spiBlocks // 4 MiB
	spiBaud0    = 38400                // velocità con cui la radio parte e a cui torna dopo 5 s di silenzio
	spiBaudFast = 115200
)

// attesa di una risposta (una variabile solo per le prove)
var spiWait = 5 * time.Second

// spiSum: somma (8 bit) dei quattro byte dell'indirizzo e dei dati
func spiSum(addr, data []byte) byte {
	var s byte
	for _, b := range addr {
		s += b
	}
	for _, b := range data {
		s += b
	}
	return s
}

// spiReadBlock: un blocco da 4096 byte. La richiesta si chiude con un byte 00,
// che fa partire la lettura.
func spiReadBlock(s *rawSess, addr int) ([]byte, error) {
	a := []byte{byte(addr), byte(addr >> 8), byte(addr >> 16), byte(addr >> 24)}
	if err := s.send(append(append([]byte{0xAA, 0x10}, a...), 0)); err != nil {
		return nil, err
	}
	b := make([]byte, 6+spiBlock+1)
	if err := s.p.ReadFull(s.ctx, b, spiWait); err != nil {
		if s.ctx.Err() != nil {
			return nil, errCancelled
		}
		return nil, errTimeout
	}
	if b[0] != 0xAA || b[1] != 0x10 || !bytes.Equal(b[2:6], a) {
		return nil, rErr("blocco della radio non valido (0x%04X)", addr)
	}
	if spiSum(a, b[6:6+spiBlock]) != b[6+spiBlock] {
		return nil, rErr("somma di controllo errata nel blocco 0x%04X: ripeti la lettura", addr)
	}
	return b[6 : 6+spiBlock], nil
}

// spiFaster: chiede alla radio la velocità più alta. La radio conferma alla
// velocità di prima e di nuovo, 100 ms dopo, a quella nuova. Se la seconda
// conferma non arriva si torna a 38400 e si aspetta che ci torni anche la radio
// (lo fa da sola dopo 5 secondi di silenzio): la copia va avanti, più lenta.
func spiFaster(s *rawSess) (fast bool, err error) {
	v := spiBaudFast
	if err := s.send([]byte{0xAA, 0x70, byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24), 0}); err != nil {
		return false, err
	}
	b := readUpTo(s.ctx, s.p, 2, 2*time.Second)
	if s.ctx.Err() != nil {
		return false, errCancelled
	}
	if len(b) == 0 {
		return false, errTimeout
	}
	if len(b) != 2 || b[0] != 0xAA || b[1] != 0x70 {
		return false, rErr("risposta inattesa della radio")
	}
	if err := s.p.SetBaud(v); err != nil {
		return false, err
	}
	b = readUpTo(s.ctx, s.p, 2, time.Second)
	if s.ctx.Err() != nil {
		return false, errCancelled
	}
	if len(b) == 2 && b[0] == 0xAA && b[1] == 0x70 {
		return true, nil
	}
	if err := s.p.SetBaud(spiBaud0); err != nil {
		return false, err
	}
	if err := s.sleep(spiWait + 500*time.Millisecond); err != nil {
		return false, err
	}
	return false, s.p.Purge()
}

// spiNoService (4.61): la radio non risponde al primo comando del firmware di
// servizio. Quasi sempre vuol dire che nella radio è acceso il firmware normale:
// il messaggio lo dice, con che cosa fare (richiesta di Daniele del 14/12/2026:
// all'utente deve essere chiaro quando serve il firmware di servizio).
func spiNoService(err error) error {
	if err != errTimeout {
		return genFail("Identificazione", err)
	}
	return errors.New("la radio non risponde ai comandi del firmware di servizio. Per la copia intera e per il ripristino nella radio deve essere acceso il firmware di servizio «Backup & Restore» (file rt950pro_flash_backup_restore.btf): metti la radio in modalità di aggiornamento, caricalo dal passo 1 di questa finestra, aspetta che sullo schermo compaia «BACKUP & RESTORE» e riprova. Se il firmware di servizio è già acceso, controlla cavo e porta")
}

// spiReadAll: l'intera memoria, 1024 blocchi da 4096 byte a partire da zero.
// Non scrive niente nella radio.
func spiReadAll(ctx context.Context, port string, prog Progress) ([]byte, error) {
	s, err := rawOpen(ctx, port, spiBaud0)
	if err != nil {
		return nil, err
	}
	defer s.p.Close()
	prog(0, spiSize, "Collegamento con la radio…")
	if _, err := spiFaster(s); err != nil {
		return nil, spiNoService(err)
	}
	img := make([]byte, 0, spiSize)
	for a := 0; a < spiSize; a += spiBlock {
		b, err := spiReadBlock(s, a)
		if err != nil {
			if a == 0 {
				return nil, genFail("Identificazione", err)
			}
			return nil, err
		}
		img = append(img, b...)
		prog(len(img), spiSize, "Lettura…")
	}
	if err := spiCheck(img); err != nil {
		return nil, err
	}
	prog(spiSize, spiSize, "Lettura completata")
	return img, nil
}

// spiCheck: una copia intera ha 4 MiB e non è vuota (una memoria tutta a FF o
// tutta a 00 vuol dire che la radio non ha dato i suoi dati)
func spiCheck(img []byte) error {
	if len(img) != spiSize {
		return rErr("risposta inattesa della radio")
	}
	ff, zero := true, true
	for _, b := range img {
		ff, zero = ff && b == 0xFF, zero && b == 0
		if !ff && !zero {
			return nil
		}
	}
	return rErr("risposta inattesa della radio")
}

// apiFwFullCopy (4.49): copia intera della memoria della RT-950 Pro dalla
// finestra del firmware. Solo lettura; il file va nella cartella delle copie.
func (a *App) apiFwFullCopy(r *http.Request) (interface{}, error) {
	var req struct {
		Port string `json:"port"`
		Card string `json:"card"` // 4.78: firmware della scheda aperta (origine della copia)
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	st := a.store.Get()
	st.GenPort = req.Port
	_ = a.store.SaveSettings(st)
	return a.startJob("fullcopy", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set("Lettura della radio", true)
		img, err := spiReadAll(ctx, req.Port, j.prog)
		if err != nil {
			return nil, err
		}
		p, err := spiSave(a.backupDir(), img, time.Now())
		if err != nil {
			return nil, err
		}
		// 4.60: è la copia controllata dal programma per i passaggi fra firmware
		if err := a.rt950RememberCopy(p, img, true, req.Card); err != nil {
			j.logf("Copia non registrata: %v", err)
		}
		sum := sha256.Sum256(img)
		j.logf("SHA-256 %s", hex.EncodeToString(sum[:]))
		return map[string]interface{}{"fullCopy": p, "sha256": hex.EncodeToString(sum[:])}, nil
	})
}

// spiSave: scrive la copia e la rilegge dal disco; un file già presente non si
// sovrascrive mai
func spiSave(dir string, img []byte, now time.Time) (string, error) {
	if err := spiCheck(img); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "Radtel_RT-950_Pro_copia_intera_"+now.Format("2006-01-02_15-04-05")+".950spi")
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	_, err = f.Write(img)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if back, err := os.ReadFile(p); err != nil || !bytes.Equal(back, img) {
		return "", errors.New("impossibile salvare la copia di sicurezza")
	}
	return p, nil
}
