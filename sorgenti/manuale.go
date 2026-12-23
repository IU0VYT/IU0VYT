// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Manuale utente in PDF (4.80). Il programma non lo contiene e il repository nemmeno
// (i PDF peserebbero circa 10 MB a ogni versione): i due file sono allegati a ogni
// release stabile, accanto al pacchetto, con un nome fisso. L'indirizzo
// «releases/latest/download» di GitHub porta sempre all'ultima release stabile:
// lo usano il programma (finestra «Aiuto»), il sito e i README, senza altri passi.
// Una copia di prova scarica lo stesso manuale: quello dell'ultima versione stabile.
//
// Italiano per l'interfaccia in italiano, inglese per tutte le altre lingue.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	manualFileIT = "Manuale_IU0VYT_Flash_IT.pdf"
	manualFileEN = "User_Manual_IU0VYT_Flash_EN.pdf"
	// tetto di sicurezza per il download (i manuali pesano pochi MB)
	manualMaxSize = 60 << 20
)

// indirizzo di base (variabile solo per le prove, vedi main_other.go)
var manualBase = "https://github.com/IU0VYT/IU0VYT/releases/latest/download/"

// file scaricati in questa sessione: solo questi si possono aprire da «Aiuto»
var manSaved = struct {
	mu sync.Mutex
	m  map[string]bool
}{m: map[string]bool{}}

// manualFile: il file per la lingua dell'interfaccia
func manualFile(lang string) string {
	if lang == "" || lang == "it" {
		return manualFileIT
	}
	return manualFileEN
}

// manualURL: l'indirizzo del manuale per la lingua dell'interfaccia
func manualURL(lang string) string { return manualBase + manualFile(lang) }

// errManualMissing: l'ultima release stabile non ha (ancora) il manuale allegato
var errManualMissing = errors.New("il manuale utente non è ancora disponibile sul server: riprova più tardi")

func downloadManual(u string) ([]byte, error) {
	resp, err := updRequest(u, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errManualMissing
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("il server degli aggiornamenti ha risposto «%s»: riprova più tardi", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, manualMaxSize+1))
	if err != nil {
		return nil, fmt.Errorf("download interrotto: %v", err)
	}
	if len(b) > manualMaxSize || !isPDF(b) {
		return nil, errors.New("il server ha restituito una pagina web invece del manuale in PDF")
	}
	return b, nil
}

// isPDF: intestazione «%PDF-» e segno di fine file negli ultimi byte
func isPDF(b []byte) bool {
	if len(b) < 1024 || !bytes.HasPrefix(b, []byte("%PDF-")) {
		return false
	}
	tail := b
	if len(tail) > 2048 {
		tail = tail[len(tail)-2048:]
	}
	return bytes.Contains(tail, []byte("%%EOF"))
}

func (a *App) apiManualSave(r *http.Request) (interface{}, error) {
	var req struct {
		Lang string `json:"lang"`
		Path string `json:"path"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	lang := req.Lang
	if !uiLangKnown(lang) {
		lang = uiLang()
	}
	name := manualFile(lang)
	// prima la scelta della cartella, poi il download (una volta sola)
	p := req.Path
	if p == "" {
		suggest := name
		if h, err := os.UserHomeDir(); err == nil {
			if d := filepath.Join(h, "Downloads"); dirExists(d) {
				suggest = filepath.Join(d, name)
			}
		}
		var err error
		if p, err = a.dialog(true, "Salva il manuale utente", "Documento PDF (*.pdf)|*.pdf", suggest, "pdf"); err != nil {
			return nil, err
		}
	}
	if !strings.EqualFold(filepath.Ext(p), ".pdf") {
		p += ".pdf"
	}
	b, err := downloadManual(manualURL(lang))
	if err != nil {
		return nil, err
	}
	if err := writeAtomic(p, b); err != nil {
		return nil, fmt.Errorf("impossibile salvare: %v", err)
	}
	manSaved.mu.Lock()
	manSaved.m[p] = true
	manSaved.mu.Unlock()
	return map[string]interface{}{"path": p, "size": len(b), "file": name}, nil
}

// apiManualOpen: apre il manuale appena scaricato con il lettore PDF del PC, o lo
// mostra nella sua cartella. Vale solo per i file salvati da apiManualSave.
func (a *App) apiManualOpen(r *http.Request) (interface{}, error) {
	var req struct {
		File string `json:"file"`
		Show bool   `json:"show"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	manSaved.mu.Lock()
	ok := manSaved.m[req.File]
	manSaved.mu.Unlock()
	if !ok || !strings.EqualFold(filepath.Ext(req.File), ".pdf") {
		return nil, errors.New("file non disponibile")
	}
	return map[string]bool{"opened": openExternal(req.File, req.Show)}, nil
}
