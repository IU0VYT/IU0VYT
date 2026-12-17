//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// 4.64: la casella «Controlla gli aggiornamenti a ogni avvio» si ricorda dopo la
// chiusura del programma. Fino alla 4.63 la scelta stava nella memoria della
// pagina, legata a un indirizzo che cambia a ogni avvio: al riavvio era persa.
func TestAutoUpdRicordato464(t *testing.T) {
	dir := t.TempDir()
	avvio := func() (*apiClient, bool) {
		st, err := openStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		a := newApp(st)
		srv := httptest.NewServer(a.handler())
		t.Cleanup(srv.Close)
		c := &apiClient{t: t, srv: srv, app: a}
		set, _ := c.must("init", map[string]interface{}{})["settings"].(map[string]interface{})
		no, _ := set["noAutoUpd"].(bool)
		return c, no
	}
	c, no := avvio()
	if no {
		t.Fatal("primo avvio: il controllo deve essere acceso")
	}
	if _, err := c.call("autoupd", map[string]interface{}{}); err == nil {
		t.Error("richiesta senza scelta accettata")
	}
	if r := c.must("autoupd", map[string]interface{}{"on": false}); r["on"] != false {
		t.Fatalf("risposta: %v", r)
	}
	// le altre impostazioni non cancellano la scelta
	c.must("settings", map[string]interface{}{"url": "", "urls": []string{}, "modello": "{LOC}"})
	c.must("lang", map[string]interface{}{"lang": "en"})
	// riavvio: programma nuovo, indirizzo nuovo, stessa cartella dei dati
	c2, no := avvio()
	if !no {
		t.Fatal("dopo il riavvio la scelta «spento» è andata persa")
	}
	if c2.srv.URL == c.srv.URL {
		t.Fatal("la prova deve usare un indirizzo diverso, come un vero riavvio")
	}
	c2.must("autoupd", map[string]interface{}{"on": true})
	if _, no = avvio(); no {
		t.Fatal("dopo il riavvio la scelta «acceso» è andata persa")
	}
	// l'interfaccia non usa più la memoria della pagina per questa scelta
	for _, f := range []string{"ui/app.js", "ui/info.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "iu0vyt-noautoupd") {
			t.Errorf("%s usa ancora la memoria della pagina per il controllo degli aggiornamenti", f)
		}
	}
}
