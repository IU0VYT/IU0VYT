package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// 4.69: il ripristino della copia intera legge solo il file scelto nella
// finestra «Scegli», mai un percorso arrivato con la richiesta
func TestFwRestoreSoloFileScelto469(t *testing.T) {
	store, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(store)
	st := a.store.Get()
	st.LastStable = "1.0.0"
	if err := a.store.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	if !a.rt950ExpAllowed() {
		t.Skip("funzioni della RT-950 Pro non offerte")
	}
	body := `{"port":"COM1","typed":"` + spiRestoreWord + `","path":"/etc/passwd","sha256":"y"}`
	// nessun file scelto
	if _, err := a.apiFwRestore(httptest.NewRequest("POST", "/api/fw/fullrestore", strings.NewReader(body))); err == nil || !strings.Contains(err.Error(), "sceglilo di nuovo") {
		t.Errorf("senza file scelto: %v", err)
	}
	// file scelto diverso da quello della richiesta
	a.fw.mu.Lock()
	a.fw.restorePath = t.TempDir() + "/copia.950spi"
	a.fw.mu.Unlock()
	if _, err := a.apiFwRestore(httptest.NewRequest("POST", "/api/fw/fullrestore", strings.NewReader(body))); err == nil || !strings.Contains(err.Error(), "sceglilo di nuovo") {
		t.Errorf("percorso diverso da quello scelto: %v", err)
	}
}
