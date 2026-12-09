// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.58: «Elenchi alternativi» dell'archivio dei ponti. Dieci posizioni
// numerate (cinque nella 4.58: un file di impostazioni con cinque posizioni
// si legge com'è, le altre cinque restano libere) in cui l'utente salva l'indirizzo di un elenco diverso da quello
// di IK2ANE, con un'etichetta facoltativa (lettere, cifre e spazi, al massimo
// 30 caratteri). Un indirizzo si salva solo se funziona: il programma lo
// scarica e ci deve trovare almeno un ponte. Una posizione occupata si
// sovrascrive solo con la conferma esplicita.

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	altURLSlots    = 10
	altURLLabelMax = 30
)

// AltURL: una posizione degli elenchi alternativi (vuota se URL è vuoto)
type AltURL struct {
	URL   string `json:"url"`
	Label string `json:"label"`
}

// altLabelClean: etichetta senza spazi ai bordi; errore se non è
// alfanumerica (lettere di qualsiasi lingua, cifre, spazi) o è troppo lunga
func altLabelClean(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	bad := utf8.RuneCountInString(s) > altURLLabelMax
	for _, r := range s {
		bad = bad || !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) && r != ' '
	}
	if bad {
		// stesso testo della finestra (che controlla prima di inviare)
		return "", errors.New("L'etichetta è facoltativa: solo lettere, cifre e spazi, al massimo 30 caratteri. Se la lasci vuota, nell'elenco comparirà l'indirizzo.")
	}
	return s, nil
}

// altURLCheck: l'indirizzo è valido e funziona (si scarica, è un elenco
// leggibile e contiene almeno un ponte). Restituisce il numero di ponti.
func altURLCheck(u string) (int, error) {
	u = strings.TrimSpace(u)
	b, err := download(u)
	if err != nil {
		return 0, err
	}
	sheets, err := readTable(b, u)
	if err != nil {
		return 0, err
	}
	res, err := importSheets(sheets, "", importOpts{Modello: "{LOC}"})
	if err != nil {
		return 0, err
	}
	if len(res.Ponti) == 0 {
		return 0, errors.New("l'indirizzo risponde, ma nell'elenco non c'è nessun ponte importabile")
	}
	return len(res.Ponti), nil
}

func (a *App) apiAltURL(r *http.Request) (interface{}, error) {
	var req struct {
		Action    string `json:"action"` // save | delete
		Pos       int    `json:"pos"`    // 1-10
		URL       string `json:"url"`
		Label     string `json:"label"`
		Overwrite bool   `json:"overwrite"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Pos < 1 || req.Pos > altURLSlots {
		return nil, errors.New("richiesta non valida")
	}
	i := req.Pos - 1
	switch req.Action {
	case "delete":
		st := a.store.Get()
		st.AltURLs[i] = AltURL{}
		if err := a.store.SaveSettings(st); err != nil {
			return nil, err
		}
		return map[string]interface{}{"settings": st}, nil
	case "save":
		u := strings.TrimSpace(req.URL)
		// indirizzo vuoto o predefinito: la finestra li ferma prima con un suo messaggio
		if u == "" || u == defaultURL {
			return nil, errors.New("richiesta non valida")
		}
		label, err := altLabelClean(req.Label)
		if err != nil {
			return nil, err
		}
		if cur := a.store.Get().AltURLs[i]; cur.URL != "" && !req.Overwrite {
			return map[string]interface{}{"occupied": true, "current": cur}, nil
		}
		n, err := altURLCheck(u)
		if err != nil {
			return nil, fmt.Errorf("indirizzo non salvato: %v", err)
		}
		// le impostazioni si rileggono dopo lo scaricamento (può durare alcuni secondi)
		st := a.store.Get()
		st.AltURLs[i] = AltURL{URL: u, Label: label}
		if err := a.store.SaveSettings(st); err != nil {
			return nil, err
		}
		return map[string]interface{}{"settings": st, "ponti": n}, nil
	}
	return nil, errors.New("richiesta non valida")
}
