// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// 4.62: esportazione di una copia di sicurezza
func TestBackupExport462(t *testing.T) {
	store, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(store)
	st := a.store.Get()
	work := t.TempDir()
	st.LastDir = work
	if err := a.store.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(a.backupDir(), "K67_letta_2026-12-16_10-00-00.xlc")
	data := bytes.Repeat([]byte{0x5A, 0x01, 0xFF}, 1000)
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	old := fileDialog
	defer func() { fileDialog = old }()
	var pickOpen, pickSave, gotSuggest string
	fileDialog = func(save bool, title, filter, initial, defExt string) (string, error) {
		if save {
			gotSuggest = initial
			return pickSave, nil
		}
		return pickOpen, nil
	}
	call := func() (interface{}, error) {
		return a.apiBackupExport(httptest.NewRequest("POST", "/api/backup/export", nil))
	}
	// esportazione riuscita: stesso contenuto, originale intatto, cartella di lavoro non cambiata dalla scelta
	dst := filepath.Join(work, "fuori", "copia.xlc")
	_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	pickOpen, pickSave = src, dst
	res, err := call()
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dst); !bytes.Equal(got, data) {
		t.Fatal("copia esportata diversa dall'originale")
	}
	if got, _ := os.ReadFile(src); !bytes.Equal(got, data) {
		t.Fatal("l'originale è cambiato")
	}
	if res.(map[string]interface{})["bytes"].(int) != len(data) {
		t.Errorf("risultato: %v", res)
	}
	if gotSuggest != filepath.Join(work, filepath.Base(src)) {
		t.Errorf("nome proposto: %q", gotSuggest)
	}
	// un file fuori dalla cartella delle copie non si esporta da qui
	other := filepath.Join(work, "altro.bin")
	_ = os.WriteFile(other, []byte("x"), 0o644)
	pickOpen = other
	if _, err := call(); err == nil {
		t.Error("accettato un file fuori dalla cartella delle copie")
	}
	// la destinazione non può essere la cartella delle copie (né l'originale stesso)
	pickOpen = src
	for _, d := range []string{src, filepath.Join(a.backupDir(), "doppione.xlc")} {
		pickSave = d
		if _, err := call(); err == nil {
			t.Errorf("accettata la destinazione %s", d)
		}
	}
	if got, _ := os.ReadFile(src); !bytes.Equal(got, data) {
		t.Fatal("l'originale è cambiato dopo i rifiuti")
	}
	if _, err := os.Stat(filepath.Join(a.backupDir(), "doppione.xlc")); err == nil {
		t.Error("creato un file nella cartella delle copie")
	}
	// annullando non succede niente
	pickOpen = ""
	if _, err := call(); err != errCancel {
		t.Errorf("annullamento: %v", err)
	}
}
