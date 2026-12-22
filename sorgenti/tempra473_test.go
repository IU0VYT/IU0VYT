//go:build !windows

package main

import (
	"bytes"
	"strings"
	"testing"
)

// 4.73: testi di APRS e Morse, canale di C e VFO di C
func TestTempraTesti473(t *testing.T) {
	m, img := tpTestImg(t)
	tb := settingsFor(tempraID, img)
	if tb == nil {
		t.Fatal("nessuna tabella")
	}
	find := func(k string) *setDef {
		for i := range tb.Settings {
			if tb.Settings[i].Key == k {
				return &tb.Settings[i]
			}
		}
		t.Fatalf("voce %s assente", k)
		return nil
	}
	set := func(k, v string) error {
		err := writeSetting(find(k), img, v)
		m.Fam.(tempraFam).afterSettings(img)
		return err
	}
	get := func(k string) string {
		t.Helper()
		v, err := readSetting(find(k), img)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		return v
	}
	for _, k := range []string{"aprs_callsign", "aprs_to", "aprs_message", "morse_message"} {
		if v := get(k); v != "" {
			t.Errorf("%s in una radio nuova: %q", k, v)
		}
	}
	if err := set("aprs_callsign", "ab1cde"); err != nil {
		t.Fatal(err)
	}
	if err := set("aprs_to", "xy9zz-7"); err != nil {
		t.Fatal(err)
	}
	if err := set("aprs_message", "Prova 73!"); err != nil {
		t.Fatal(err)
	}
	if err := set("morse_message", "CQ CQ DE TEST"); err != nil {
		t.Fatal(err)
	}
	a := img[tpAprsBase : tpAprsBase+tpAprsLen]
	mo := img[tpMorseBase : tpMorseBase+tpMorseLen]
	if get("aprs_callsign") != "AB1CDE" || a[4] != 6 || string(a[10:16]) != "AB1CDE" {
		t.Errorf("nominativo: %q, lunghezza %d", get("aprs_callsign"), a[4])
	}
	if get("aprs_to") != "XY9ZZ-7" || a[5] != 7 || !bytes.Equal(a[16:25], []byte("XY9ZZ-7\x00\x00")) {
		t.Errorf("destinatario: %q, lunghezza %d", get("aprs_to"), a[5])
	}
	if get("aprs_message") != "Prova 73!" || a[6] != 9 {
		t.Errorf("messaggio: %q, lunghezza %d", get("aprs_message"), a[6])
	}
	if get("morse_message") != "CQ CQ DE TEST" || mo[4] != 13 || string(mo[8:21]) != "CQ CQ DE TEST" || mo[21] != 0 {
		t.Errorf("Morse: %q, lunghezza %d", get("morse_message"), mo[4])
	}
	if !tpRecOK(a, "APR1", tpAprsLen) || !tpRecOK(mo, "MRS1", tpMorseLen) {
		t.Error("somme dei record non rifatte")
	}
	// le altre voci dello stesso record restano
	if err := set("aprs_ssid", "-9"); err != nil {
		t.Fatal(err)
	}
	if get("aprs_callsign") != "AB1CDE" || get("aprs_ssid") != "-9" {
		t.Error("nominativo perso cambiando l'SSID")
	}
	// caratteri non ammessi e testi troppo lunghi
	if err := set("aprs_message", "a{b"); err == nil {
		t.Error("carattere { accettato nel messaggio APRS")
	}
	if err := set("morse_message", strings.Repeat("A", tpMsgMax+1)); err == nil {
		t.Error("messaggio Morse di 38 caratteri accettato")
	}
	if err := set("aprs_callsign", "ABCDEFG"); err == nil {
		t.Error("nominativo di 7 caratteri accettato")
	}
	// testo accorciato: il resto del campo torna a zero
	if err := set("aprs_message", "OK"); err != nil {
		t.Fatal(err)
	}
	if a[6] != 2 || !bytes.Equal(a[25:25+tpMsgMax], append([]byte("OK"), make([]byte, tpMsgMax-2)...)) {
		t.Errorf("messaggio accorciato: % X", a[25:35])
	}
	// un record letto dalla radio con byte sporchi oltre la lunghezza
	copy(a[25:], "CIAOxxxx")
	a[6] = 4
	tpSeal(a, tpAprsLen)
	settingsFor(tempraID, img)
	if get("aprs_message") != "CIAO" {
		t.Errorf("testo con byte oltre la lunghezza: %q", get("aprs_message"))
	}
}

func TestTempraVfoC473(t *testing.T) {
	m, img := tpTestImg(t)
	copy(img[0x8020:0x8040], bytes.Repeat([]byte{0}, 32))
	tb := settingsFor(tempraID, img)
	keys := map[string]*setDef{}
	for i := range tb.Settings {
		keys[tb.Settings[i].Key] = &tb.Settings[i]
	}
	if !tpRecOK(img[tpVfcBase:tpVfcBase+2*tpBlock], "VFC1", tpVfcLen) {
		t.Fatal("record del VFO di C non creato")
	}
	if !bytes.Equal(img[tpVfcBase+4:tpVfcBase+36], img[0x8020:0x8040]) {
		t.Error("il VFO di C non nasce uguale al VFO B")
	}
	m.Fam.(tempraFam).afterSettings(img) // le regole della radio (tpNormalize) una volta prima
	n := 0
	for k, d := range keys {
		if !strings.HasPrefix(k, "vfo_c_") && !strings.HasPrefix(k, "vfo.c.") {
			continue
		}
		n++
		b := keys[strings.Replace(strings.Replace(k, "vfo_c_", "vfo_b_", 1), "vfo.c.", "vfo.b.", 1)]
		if b == nil {
			t.Fatalf("%s senza la voce del VFO B", k)
		}
		// l'ultima scelta della voce: cambia solo il VFO di C
		v := ""
		switch d.Type {
		case "list":
			v = d.Options[len(d.Options)-1]
		case "bool":
			v = "true"
		default:
			continue
		}
		before := append([]byte{}, img...)
		if err := writeSetting(d, img, v); err != nil {
			t.Fatalf("%s = %s: %v", k, v, err)
		}
		m.Fam.(tempraFam).afterSettings(img)
		if got, _ := readSetting(d, img); got != v {
			t.Errorf("%s: scritto %q, letto %q", k, v, got)
		}
		for i := range img {
			if img[i] != before[i] && (i < tpVfcBase+4 || i >= tpVfcBase+36) && (i < tpVfcBase+tpVfcLen-2 || i >= tpVfcBase+tpVfcLen) {
				t.Fatalf("%s ha cambiato il byte 0x%X fuori dal VFO di C", k, i)
			}
		}
	}
	if n < 8 {
		t.Errorf("voci del VFO di C: %d", n)
	}
	if !tpRecOK(img[tpVfcBase:tpVfcBase+2*tpBlock], "VFC1", tpVfcLen) {
		t.Error("somma del record VFC1 non rifatta")
	}
	// canale di C
	d := keys["watch_channel_c"]
	if d == nil {
		t.Fatal("canale di C assente")
	}
	if err := writeSetting(d, img, "321"); err != nil {
		t.Fatal(err)
	}
	m.Fam.(tempraFam).afterSettings(img)
	w := img[tpWatchBase : tpWatchBase+tpWatchLen]
	if tpGet16(w[6:]) != 320 || !tpRecOK(w, "WTC1", tpWatchLen) {
		t.Errorf("canale di C: %d", tpGet16(w[6:]))
	}
	if v, _ := readSetting(d, img); v != "321" {
		t.Errorf("canale di C riletto: %q", v)
	}
	if err := writeSetting(d, img, "961"); err == nil {
		t.Error("canale 961 accettato")
	}
	// con C sul lato B quelle voci non ci sono
	w[8] = 1
	tpSeal(w, tpWatchLen)
	for _, s := range settingsFor(tempraID, img).Settings {
		if tpOnBKeys(s.Key) {
			t.Errorf("con C sul lato B la voce %s è ancora mostrata", s.Key)
		}
	}
}
