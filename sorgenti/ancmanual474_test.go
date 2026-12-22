//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.74: Bajeton BJ-8300 messa a mano in modalità aggiornamento (accesa con i due
// tasti PTT laterali premuti, «UPDATE» sul display). In quello stato la radio
// tace finché il PC non manda il comando 06 (il pulsante «Update» del programma
// del costruttore): la 4.73 restava solo in ascolto (attesa della «modalità di
// recupero») e dopo 10 secondi rinunciava senza aver inviato niente (registro
// di Daniele del 22/12/2026). La modalità «manual» manda il comando 06 senza
// identificare la radio.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// la radio in «UPDATE» messa a mano non si presenta da sola: l'attesa senza
// invii (ciò che faceva la 4.73) finisce a vuoto, senza un solo pacchetto
func TestAncManual474SoloAscoltoNonBasta(t *testing.T) {
	fw := fakeFirmware(60000, bj8300Platform)
	e := newAncEmu(fw, false) // tace finché non arriva 06
	e.defaultPlan(20000)
	old := openPortFunc
	openPortFunc = ancEmuPorts(e)
	defer func() { openPortFunc = old }()
	started := false
	sent, err := ancUpdate(context.Background(), "COM6", fw, ancOpts{Recovery: true, Baud: 115200}, noProg, nil, func() { started = true })
	log, _, state, _ := e.snapshot()
	if err != errTimeout || started || sent != 0 || len(log) != 0 || state != "app" {
		t.Fatalf("attesa: nessun invio e tempo scaduto; avuto err=%v started=%v sent=%d log=%v stato=%s", err, started, sent, log, state)
	}
}

func TestAncManual474API(t *testing.T) {
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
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
	plain := fakeFirmware(150000, bj8300Platform)
	fp := filepath.Join(dir, "BJ8300_V0.12_20251112.anc")
	os.WriteFile(fp, ancDecrypt(plain), 0o644)
	r, code := call("fw/load", map[string]string{"source": "file", "path": fp})
	if code != 200 || r["state"] != "ready" {
		t.Fatalf("%d %v", code, r)
	}
	sha := r["firmware"].(map[string]interface{})["sha256"].(string)

	e := newAncEmu(plain, false)
	e.defaultPlan(30000)
	var bauds []int
	old := openPortFunc
	defer func() { openPortFunc = old }()
	openPortFunc = func(name string, baud int) (Port, error) {
		e.mu.Lock()
		bauds = append(bauds, baud)
		e.mu.Unlock()
		a, b := newPipe()
		a.baud = baud
		go e.serve(b, baud)
		return a, nil
	}
	base := map[string]interface{}{"port": "COM6", "mode": "manual", "baud": 115200, "sha256": sha, "confirmModel": true}
	// senza il nome scritto a mano la modalità manuale è rifiutata (la radio non viene identificata)
	if r, code := call("fw/start", base); code != 400 {
		t.Fatalf("accettato senza conferma scritta: %v", r)
	}
	base["confirmText"] = "bj-8300"
	if r, code := call("fw/start", base); code != 200 {
		t.Fatalf("%d %v", code, r)
	}
	var stt map[string]interface{}
	for i := 0; i < 400; i++ {
		stt, _ = call("cable/status", nil)
		if stt["state"] != "running" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if stt["state"] != "done" {
		t.Fatalf("%v", stt)
	}
	log, errs, state, got := e.snapshot()
	if len(errs) > 0 || state != "done" || got != expectedBytes(e) {
		t.Fatalf("radio simulata: %v stato %s ricevuti %d attesi %d", errs, state, got, expectedBytes(e))
	}
	// primo pacchetto: il comando 06 a 9600 baud; nessun tentativo di identificazione a 57600
	if len(log) == 0 || log[0] != fmt.Sprintf("9600:%x", ancPack([]byte{6})) {
		t.Fatalf("primo pacchetto: %v", log)
	}
	e.mu.Lock()
	bb := append([]int{}, bauds...)
	e.mu.Unlock()
	if len(bb) != 3 || bb[0] != 9600 || bb[1] != 10000 || bb[2] != 115200 {
		t.Fatalf("velocità aperte: %v", bb)
	}
	res := stt["result"].(map[string]interface{})
	if res["backup"] != nil || res["radioId"] != nil {
		t.Fatalf("la modalità manuale non identifica e non legge la radio: %v", res)
	}
	if lg, _ := json.Marshal(stt["log"]); !strings.Contains(string(lg), "già in modalità aggiornamento") {
		t.Fatalf("registro: %s", lg)
	}
}

// radio non in «UPDATE»: errore chiaro, niente inviato oltre al comando 06 ripetuto
func TestAncManual474RadioMuta(t *testing.T) {
	if testing.Short() {
		t.Skip("12 secondi")
	}
	dir := t.TempDir()
	st, _ := openStore(dir)
	app := newApp(st)
	plain := fakeFirmware(150000, bj8300Platform)
	img := analyzeANC("BJ8300_V0.12_20251112.anc", "", ancDecrypt(plain))
	e := newAncEmu(plain, false)
	e.silent = true
	old := openPortFunc
	openPortFunc = ancEmuPorts(e)
	defer func() { openPortFunc = old }()
	j := &cableJob{}
	_, err := app.runFirmware(context.Background(), j, &fwStartReq{Port: "COM6", Mode: "manual", Baud: 115200}, img, false)
	if err == nil || !strings.Contains(err.Error(), "due tasti PTT laterali") || strings.Contains(err.Error(), "modalità di recupero") {
		t.Fatalf("errore: %v", err)
	}
}

// la finestra del firmware usa la modalità «manual» per la BJ-8300 (non più la sola attesa «recovery» della 4.73)
func TestAncManual474Finestra(t *testing.T) {
	b, err := os.ReadFile("ui/firmware.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "is8300() ? 'manual'") || strings.Contains(s, "is8300() ? 'recovery'") {
		t.Fatal("ui/firmware.js: per la BJ-8300 la modalità deve essere «manual»")
	}
}
