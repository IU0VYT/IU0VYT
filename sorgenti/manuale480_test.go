//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Prove del download del manuale utente dalla finestra «Aiuto» (4.80).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pdfFinto: un file con la forma minima di un PDF e un testo che lo distingue
func pdfFinto(quale string) []byte {
	return []byte("%PDF-1.7\n% " + quale + "\n" + strings.Repeat("x", 1200) + "\n%%EOF\n")
}

func TestManualeURL480(t *testing.T) {
	if manualFile("it") != manualFileIT || manualFile("") != manualFileIT {
		t.Fatal("l'italiano deve avere il manuale in italiano")
	}
	for _, l := range []string{"en", "fr", "de", "es", "pt", "ru", "zh", "ja", "ko", "ar", "ms", "hi"} {
		if manualFile(l) != manualFileEN {
			t.Fatalf("%s: atteso il manuale in inglese", l)
		}
	}
	// indirizzo vero: gli allegati dell'ultima release stabile, sempre gli stessi nomi
	if want := "https://github.com/IU0VYT/IU0VYT/releases/latest/download/" + manualFileIT; manualURL("it") != want {
		t.Fatalf("%s invece di %s", manualURL("it"), want)
	}
	if want := "https://github.com/IU0VYT/IU0VYT/releases/latest/download/" + manualFileEN; manualURL("de") != want {
		t.Fatalf("%s invece di %s", manualURL("de"), want)
	}
}

func TestManualeAPI480(t *testing.T) {
	// quali file ha il server: si cambia durante la prova
	have := map[string][]byte{}
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		if r.URL.Path == "/latest/"+manualFileEN { // come GitHub: rinvio all'archivio dei file
			http.Redirect(w, r, "/oggetto/en", http.StatusFound)
			return
		}
		b, ok := have[r.URL.Path]
		if !ok {
			w.WriteHeader(404)
			return
		}
		w.Write(b)
	}))
	defer srv.Close()
	old := manualBase
	manualBase = srv.URL + "/latest/"
	defer func() { manualBase = old }()
	opened := ""
	oldOpen := openExternal
	openExternal = func(target string, sel bool) bool { opened = target; return true }
	defer func() { openExternal = oldOpen }()

	dir := t.TempDir()
	st, _ := openStore(dir)
	app := newApp(st)
	h := app.handler()
	call := func(name string, body interface{}) (map[string]interface{}, int) {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/api/"+name, bytes.NewReader(b))
		req.Header.Set("X-Token", app.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var out map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &out)
		return out, w.Code
	}
	get := func(lang, file string) (map[string]interface{}, int, []byte) {
		asked = nil
		p := filepath.Join(dir, file)
		os.Remove(p)
		r, code := call("manual/save", map[string]string{"lang": lang, "path": p})
		b, _ := os.ReadFile(p)
		return r, code, b
	}

	// 1. l'ultima release stabile non ha il manuale: errore chiaro, niente scritto
	if r, code, b := get("it", "a.pdf"); code == 200 || b != nil || !strings.Contains(r["error"].(string), "manuale") {
		t.Fatalf("senza file: %d %v", code, r)
	}
	have["/latest/"+manualFileIT] = pdfFinto("manuale it")
	have["/oggetto/en"] = pdfFinto("manuale en")

	// 2. italiano con l'italiano, inglese con le altre lingue (anche dopo un rinvio)
	r, code, b := get("it", "it.pdf")
	if code != 200 || !bytes.Contains(b, []byte("manuale it")) || len(asked) != 1 {
		t.Fatalf("it: %d %v", code, asked)
	}
	for _, l := range []string{"en", "de", "ja", "ar"} {
		if _, code, b := get(l, l+".pdf"); code != 200 || !bytes.Contains(b, []byte("manuale en")) {
			t.Fatalf("%s: %d", l, code)
		}
	}
	// una copia di prova (ultima stabile più vecchia) scarica lo stesso manuale
	s := app.store.Get()
	s.LastStable = "1.0.0"
	if err := app.store.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if _, code, b := get("it", "prova.pdf"); code != 200 || !bytes.Contains(b, []byte("manuale it")) {
		t.Fatalf("copia di prova: %d", code)
	}
	// il nome senza estensione riceve .pdf
	if r2, code, _ := get("it", "senza-estensione"); code != 200 || !strings.HasSuffix(r2["path"].(string), "senza-estensione.pdf") {
		t.Fatalf("estensione: %d %v", code, r2)
	}

	// 3. si apre solo il file appena salvato
	if o, code := call("manual/open", map[string]interface{}{"file": r["path"]}); code != 200 || o["opened"] != true || opened != r["path"] {
		t.Fatalf("apertura: %d %v %q", code, o, opened)
	}
	if _, code := call("manual/open", map[string]interface{}{"file": filepath.Join(dir, "impostazioni.json")}); code == 200 {
		t.Fatal("aperto un file non scaricato da qui")
	}

	// 4. una pagina web al posto del PDF: rifiutata, niente scritto
	have["/latest/"+manualFileIT] = []byte("<!doctype html><p>Pagina non trovata</p>" + strings.Repeat(" ", 2000))
	if r, code, b := get("it", "html.pdf"); code == 200 || b != nil || !strings.Contains(r["error"].(string), "PDF") {
		t.Fatalf("pagina web: %d %v", code, r)
	}
	// un PDF troncato (senza la fine del file): rifiutato
	have["/latest/"+manualFileIT] = []byte("%PDF-1.7\n" + strings.Repeat("x", 3000))
	if _, code, b := get("it", "tronco.pdf"); code == 200 || b != nil {
		t.Fatalf("PDF troncato accettato: %d", code)
	}
}
