//go:build !windows

package main

// 4.58: elenchi alternativi dell'archivio dei ponti (dieci posizioni salvate; cinque nella 4.58)

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAltURL458(t *testing.T) {
	const csv = "Nome,Frequenza,Shift,Tono,Localita\nR0,145.600,-0.6,88.5,Roma\nRU1,430.025,1.6,71.9,Milano\n"
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ponti.csv", "/altro.csv":
			w.Write([]byte(csv))
		case "/vuoto.csv":
			w.Write([]byte("Nome,Frequenza,Shift,Tono,Localita\n"))
		case "/pagina":
			w.Write([]byte("<html><body>ciao</body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer web.Close()
	c := newAPIClient(t)
	alt := func() [altURLSlots]AltURL { return c.app.store.Get().AltURLs }
	save := func(pos int, u, label string, ow bool) (map[string]interface{}, error) {
		return c.call("import/alt", map[string]interface{}{"action": "save", "pos": pos, "url": u, "label": label, "overwrite": ow})
	}
	good := web.URL + "/ponti.csv"

	// indirizzi che non si devono salvare: nessuno cambia le impostazioni
	for _, bad := range []struct{ u, want string }{
		{"", "richiesta non valida"}, {"ftp://esempio/x.csv", "http://"}, {web.URL + "/manca.csv", "404"},
		{web.URL + "/pagina", "pagina web"}, {web.URL + "/vuoto.csv", ""}, {"http://127.0.0.1:1/x.csv", "download non riuscito"},
		{defaultURL, "richiesta non valida"},
	} {
		_, err := save(1, bad.u, "Prova", false)
		if err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Fatalf("%q: errore %v (atteso %q)", bad.u, err, bad.want)
		}
	}
	// etichette e posizioni non ammesse
	for _, l := range []string{"Ponti-Lazio", "a/b", "x_y", strings.Repeat("a", 31), "punto."} {
		if _, err := save(1, good, l, false); err == nil || !strings.Contains(err.Error(), "etichetta è facoltativa") {
			t.Fatalf("etichetta %q accettata (%v)", l, err)
		}
	}
	for _, p := range []int{0, altURLSlots + 1, -1} {
		if _, err := save(p, good, "", false); err == nil || !strings.Contains(err.Error(), "richiesta non valida") {
			t.Fatalf("posizione %d accettata (%v)", p, err)
		}
	}
	if alt() != [altURLSlots]AltURL{} {
		t.Fatalf("impostazioni cambiate da un salvataggio rifiutato: %+v", alt())
	}

	// salvataggio buono, con e senza etichetta (30 caratteri, lettere accentate)
	l30 := strings.Repeat("à", 29) + "1"
	r, err := save(3, "  "+good+" ", "  Ponti   Lazio 2 ", false)
	if err != nil || r["ponti"].(float64) != 2 {
		t.Fatalf("salvataggio: %v %v", r, err)
	}
	if _, err := save(altURLSlots, web.URL+"/altro.csv", l30, false); err != nil {
		t.Fatal(err)
	}
	if _, err := save(1, web.URL+"/altro.csv", "", false); err != nil {
		t.Fatal(err)
	}
	want := [altURLSlots]AltURL{0: {URL: web.URL + "/altro.csv"}, 2: {URL: good, Label: "Ponti Lazio 2"}, altURLSlots - 1: {URL: web.URL + "/altro.csv", Label: l30}}
	if alt() != want {
		t.Fatalf("posizioni: %+v", alt())
	}

	// posizione occupata: senza conferma non si scrive, e la risposta dice che cosa c'è
	r, err = save(3, web.URL+"/altro.csv", "Nuovo", false)
	if err != nil || r["occupied"] != true || r["current"].(map[string]interface{})["label"] != "Ponti Lazio 2" || alt() != want {
		t.Fatalf("sovrascrittura senza conferma: %v %v %+v", r, err, alt())
	}
	// con la conferma ma con un indirizzo che non funziona: resta quello di prima
	if _, err := save(3, web.URL+"/manca.csv", "Nuovo", true); err == nil || alt() != want {
		t.Fatalf("sovrascrittura con un indirizzo guasto: %v", err)
	}
	if _, err := save(3, web.URL+"/altro.csv", "Nuovo", true); err != nil {
		t.Fatal(err)
	}
	want[2] = AltURL{URL: web.URL + "/altro.csv", Label: "Nuovo"}
	if alt() != want {
		t.Fatalf("dopo la sovrascrittura: %+v", alt())
	}

	// le altre richieste delle impostazioni non toccano gli elenchi, che restano su disco
	if _, err := c.call("settings", map[string]interface{}{"url": good, "urls": []string{}, "modello": "{LOC}"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.call("import/load", map[string]interface{}{"source": "url", "url": good}); err != nil {
		t.Fatal(err)
	}
	if alt() != want {
		t.Fatalf("elenchi persi dopo altre richieste: %+v", alt())
	}
	b, err := os.ReadFile(filepath.Join(c.app.store.dir, "impostazioni.json"))
	if err != nil {
		t.Fatal(err)
	}
	var disk Settings
	if json.Unmarshal(b, &disk) != nil || disk.AltURLs != want {
		t.Fatalf("su disco: %+v", disk.AltURLs)
	}
	st2, err := openStore(c.app.store.dir)
	if err != nil || st2.Settings.AltURLs != want {
		t.Fatalf("riapertura: %v %+v", err, st2.Settings.AltURLs)
	}

	// eliminazione
	if _, err := c.call("import/alt", map[string]interface{}{"action": "delete", "pos": 1}); err != nil {
		t.Fatal(err)
	}
	want[0] = AltURL{}
	if alt() != want {
		t.Fatalf("dopo l'eliminazione: %+v", alt())
	}
	if _, err := c.call("import/alt", map[string]interface{}{"action": "boh", "pos": 1}); err == nil {
		t.Fatal("azione sconosciuta accettata")
	}
}

// impostazioni salvate da una versione precedente (senza «altUrls»): cinque posizioni vuote
func TestAltURLOldSettings458(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "impostazioni.json"), []byte(`{"url":"http://x/y.xls","urls":["http://x/y.xls"],"modello":"{LOC}"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := openStore(d)
	if err != nil || st.Settings.AltURLs != [altURLSlots]AltURL{} || st.Settings.URL != "http://x/y.xls" {
		t.Fatalf("%v %+v", err, st.Settings)
	}
	b, _ := json.Marshal(st.Settings)
	if !strings.Contains(string(b), `"altUrls":[{"url":"","label":""},`) {
		t.Fatalf("formato inatteso: %s", b)
	}
}

// 4.59: le posizioni sono dieci; un file della 4.58 (cinque posizioni) si
// legge com'è e le posizioni 6-10 sono libere e utilizzabili
func TestAltURLDieci459(t *testing.T) {
	if altURLSlots != 10 {
		t.Fatalf("posizioni: %d", altURLSlots)
	}
	d := t.TempDir()
	old := `{"url":"http://x/y.xls","modello":"{LOC}","altUrls":[{"url":"http://a/1.csv","label":"Uno"},{"url":"","label":""},{"url":"http://a/3.csv","label":""},{"url":"","label":""},{"url":"http://a/5.csv","label":"Cinque"}]}`
	if err := os.WriteFile(filepath.Join(d, "impostazioni.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	want := [altURLSlots]AltURL{0: {URL: "http://a/1.csv", Label: "Uno"}, 2: {URL: "http://a/3.csv"}, 4: {URL: "http://a/5.csv", Label: "Cinque"}}
	if st.Settings.AltURLs != want {
		t.Fatalf("lettura del file a cinque posizioni: %+v", st.Settings.AltURLs)
	}
	s2 := st.Get()
	s2.AltURLs[9] = AltURL{URL: "http://a/10.csv", Label: "Dieci"}
	if err := st.SaveSettings(s2); err != nil {
		t.Fatal(err)
	}
	st2, err := openStore(d)
	want[9] = AltURL{URL: "http://a/10.csv", Label: "Dieci"}
	if err != nil || st2.Settings.AltURLs != want {
		t.Fatalf("rilettura: %v %+v", err, st2.Settings.AltURLs)
	}
	// un file con più di dieci posizioni (scritto a mano) non rompe la lettura
	b, _ := json.Marshal(map[string]interface{}{"altUrls": make([]AltURL, 12)})
	if err := os.WriteFile(filepath.Join(d, "impostazioni.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := openStore(d); err != nil {
		t.Fatal(err)
	}
}
