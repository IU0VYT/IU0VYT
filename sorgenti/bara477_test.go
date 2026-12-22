//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 4.77 (segnalazione di Daniele del 22/12/2026): «Scegli la lingua…» dava
// «404 Not Found» perché l'elenco delle impronte veniva chiesto con il nome
// «SHA256SUMS.txt», mentre l'autore di BARA dalla 2.0 lo pubblica come
// «SHA256SUMS». Il server di prova risponde solo ai nomi che esistono davvero.
func TestBaraElencoNomi477(t *testing.T) {
	sums := strings.Repeat("a", 64) + " *rt950-bara-2.2.9-en.btf\n" + strings.Repeat("b", 64) + " *rt950-bara-2.2.9-it.btf\n" +
		strings.Repeat("c", 64) + " *rt950-bara-2.2.9-it.ext.bin\n" + strings.Repeat("d", 64) + " *BARA-App-2.2.3-Windows.zip\n"
	for _, tc := range []struct {
		name  string
		have  string
		langs int
	}{{"nome di oggi", "SHA256SUMS", 2}, {"nome delle versioni 1.x", "SHA256SUMS.txt", 2}, {"nessun elenco", "", 0}} {
		t.Run(tc.name, func(t *testing.T) {
			var asked []string
			web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := strings.TrimPrefix(r.URL.Path, "/")
				asked = append(asked, n)
				if tc.have != "" && n == tc.have {
					w.Write([]byte(sums))
					return
				}
				http.NotFound(w, r)
			}))
			defer web.Close()
			old := baraRelBase
			baraRelBase = web.URL + "/"
			defer func() { baraRelBase = old }()
			rel, err := baraFetchRelease()
			if tc.langs == 0 {
				if err != errBaraRel {
					t.Fatalf("senza elenco: voluto %v, avuto %v", errBaraRel, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("elenco non letto (richieste %v): %v", asked, err)
			}
			if rel.Version != "2.2.9" || len(rel.Langs) != tc.langs || rel.Langs[1].Code != "it" || !rel.Langs[1].Pack || rel.Langs[0].Pack {
				t.Fatalf("elenco: %+v", rel)
			}
			if asked[0] != "SHA256SUMS" {
				t.Errorf("il primo nome chiesto deve essere quello di oggi: %v", asked)
			}
		})
	}
	// un errore che non è «non trovato» non fa provare altri nomi
	n := 0
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n++; http.Error(w, "x", 503) }))
	defer web.Close()
	old := baraRelBase
	baraRelBase = web.URL + "/"
	defer func() { baraRelBase = old }()
	if _, err := baraFetchRelease(); err == nil || n != 1 {
		t.Fatalf("errore del server: %v dopo %d richieste", err, n)
	}
}
