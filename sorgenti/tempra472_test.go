//go:build !windows

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// 4.72: BJ-8300 con il firmware TEMPRA. Per i confronti con CHIRP (modulo
// dell'autore, variabile CHIRP_EXTRA, suffisso «Tempra») l'immagine di prova è
// quella della BJ-7800 di CHIRP con in coda la parte di TEMPRA, con i record
// validi e vuoti.
func init() {
	chirpExtraClass["BJ8300"] = "modulo di tempraturbo per CHIRP (bj8300_v4.6TEMPRA.py:Tempra)"
	chirpTestImage[tempraID] = "Bajeton_BJ7800.img"
	chirpImageGrow[tempraID] = tpGrow
}

func tpGrow(mem []byte) []byte {
	mem = append(mem[:tpStock:tpStock], bytes.Repeat([]byte{0xFF}, tpImgSize-tpStock)...)
	tpMaterialize(mem)
	tpCanon(mem)
	tpVfcMaterialize(mem) // 4.73: come lo lascia la finestra delle impostazioni
	mem[0x9028] = 1       // «tutti i canali», come lo lascia ogni scrittura nella radio
	return mem
}

func tpTestImg(t *testing.T) (*genModel, []byte) {
	t.Helper()
	m := genByID[tempraID]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	img := bytes.Repeat([]byte{0xFF}, tpImgSize)
	return m, img
}

func TestTempraSomma472(t *testing.T) {
	// valori calcolati a mano dalla regola: 0x1234, poi (somma << 1) + byte
	if got := tpSum(nil); got != 0x1234 {
		t.Errorf("somma vuota %04X", got)
	}
	if got := tpSum([]byte{1}); got != 0x2469 {
		t.Errorf("somma di 01: %04X", got)
	}
	// 0x1234<<1 = 0x2468, +0xFF = 0x2567; <<1 = 0x4ACE, +0 = 0x4ACE
	if got := tpSum([]byte{0xFF, 0x00}); got != 0x4ACE {
		t.Errorf("somma di FF 00: %04X", got)
	}
}

func TestTempraBanchi472(t *testing.T) {
	m, img := tpTestImg(t)
	f := m.Fam
	c := &Chan{Rx: 145500000, Tx: 145500000, Name: "PROVA", Banks: "3, 1 16"}
	if err := f.Set(m, img, 10, c); err != nil {
		t.Fatal(err)
	}
	g := f.Get(m, img, 10)
	if g == nil || g.Banks != "1,3,16" {
		t.Fatalf("banchi riletti: %+v", g)
	}
	// il record del banco è valido (sigla e somma) e ha il solo bit del canale
	for _, n := range []int{0, 2, 15} {
		r := img[tpBankOff(n) : tpBankOff(n)+tpRecLen]
		if !tpRecOK(r, "BCO1", tpRecLen) {
			t.Fatalf("banco %d non valido", n+1)
		}
		for i := 0; i < tpMapLen; i++ {
			want := byte(0)
			if i == 10/8 {
				want = 1 << (10 % 8)
			}
			if r[16+i] != want {
				t.Fatalf("banco %d, byte %d della mappa: %02X", n+1, i, r[16+i])
			}
		}
		if !bytes.Equal(img[tpBankOff(n)+tpRecLen:tpBankOff(n)+tpSector], bytes.Repeat([]byte{0xFF}, tpSector-tpRecLen)) {
			t.Errorf("banco %d: resto del settore non vuoto", n+1)
		}
	}
	// gli altri banchi non sono stati toccati
	if !bytes.Equal(img[tpBankOff(1):tpBankOff(2)], bytes.Repeat([]byte{0xFF}, tpSector)) {
		t.Error("banco 2 toccato")
	}
	// tolto da un banco, poi cancellato: esce da tutti
	c2 := *g
	c2.Banks = "16"
	if err := f.Set(m, img, 10, &c2); err != nil || f.Get(m, img, 10).Banks != "16" {
		t.Fatalf("modifica dei banchi: %v", err)
	}
	if err := f.Set(m, img, 10, nil); err != nil {
		t.Fatal(err)
	}
	if tpChanBanks(img, 10) != "" {
		t.Error("canale cancellato ancora in un banco")
	}
	// elenchi sbagliati
	for _, bad := range []string{"0", "17", "1,x", "-2"} {
		c3 := *c
		c3.Banks = bad
		if err := f.Set(m, img, 11, &c3); err == nil {
			t.Errorf("banchi %q accettati", bad)
		}
	}
	// file senza la parte di TEMPRA: i canali sì, i banchi no
	short := bytes.Repeat([]byte{0xFF}, tpStock)
	c4 := *c
	if err := f.Set(m, short, 3, &c4); err == nil {
		t.Error("banchi accettati in un file senza la parte dei banchi")
	}
	c4.Banks = ""
	if err := f.Set(m, short, 3, &c4); err != nil || f.Get(m, short, 3) == nil {
		t.Errorf("canale senza banchi in un file corto: %v", err)
	}
	// attraverso genWrite: forma ordinata, e nessun errore verso una radio senza banchi
	chs := make([]*Chan, m.Slots)
	chs[5] = &Chan{Rx: 433500000, Tx: 433500000, Name: "A", Banks: "2 1"}
	out, err := genWrite(m, bytes.Repeat([]byte{0xFF}, tpImgSize), chs, &Report{})
	if err != nil || f.Get(m, out, 5).Banks != "1,2" {
		t.Fatalf("genWrite: %v", err)
	}
	other := genByID["bj-7800"]
	out2, err := genWrite(other, bytes.Repeat([]byte{0xFF}, genMinSize(other)), chs[:other.Slots], &Report{})
	if err != nil || other.Fam.Get(other, out2, 5) == nil || other.Fam.Get(other, out2, 5).Banks != "" {
		t.Fatalf("genWrite verso una radio senza banchi: %v", err)
	}
	if a := genAdapt(chs[5], other, "x", &Report{}); a == nil || a.Banks != "" {
		t.Error("genAdapt verso una radio senza banchi")
	}
}

func TestTempraRegole472(t *testing.T) {
	m, img := tpTestImg(t)
	f := m.Fam
	tpMaterialize(img)
	if !tpRecOK(img[tpWatchBase:], "WTC1", tpWatchLen) || !tpRecOK(img[tpExtraBase:], "XTR1", tpExtraLen) ||
		!tpRecOK(img[tpMorseBase:], "MRS1", tpMorseLen) || !tpRecOK(img[tpAprsBase:], "APR1", tpAprsLen) {
		t.Fatal("record non resi validi")
	}
	again := append([]byte{}, img...)
	tpMaterialize(again)
	if !bytes.Equal(again, img) {
		t.Error("tpMaterialize cambia un'immagine già valida")
	}
	// banco 1 con un canale, banco 2 vuoto: tutti e due attivi su A, B, C
	if err := f.Set(m, img, 0, &Chan{Rx: 145500000, Tx: 145500000, Name: "A", Banks: "1"}); err != nil {
		t.Fatal(err)
	}
	h := tpHeader(img)
	for _, at := range tpWatchMaskAt {
		tpPut16(h[at:], 3)
	}
	tpPutHeader(img, h)
	img[0x9028], img[0x9004] = 0, 1
	img[tpWatchBase+4] = 1 // ascolto singolo
	tpSealAll(img)
	tpNormalize(img)
	if img[0x9028] != 1 {
		t.Error("modo «tutti i canali» non impostato")
	}
	if img[0x9004]&1 != 0 {
		t.Error("doppio ascolto rimasto con l'ascolto singolo")
	}
	h = tpHeader(img)
	for _, at := range tpWatchMaskAt {
		if tpGet16(h[at:]) != 1 {
			t.Errorf("banchi attivi %04X (atteso solo il banco 1)", tpGet16(h[at:]))
		}
	}
	if raw := img[tpBlobBase : tpBlobBase+tpHdrLen]; tpSum(raw[:8]) != tpGet16(raw[8:]) || tpSum(raw[:14]) != tpGet16(raw[14:]) {
		t.Error("somme della testata")
	}
	// testata vecchia (solo la prima somma): su B e C valgono i banchi di A
	old := append([]byte("BNK3"), 5, 0, 2, 0, 0, 0, 9, 9, 9, 9, 9, 9)
	tpPut16(old[8:], tpSum(old[:8]))
	copy(img[tpBlobBase:], old)
	if h := tpHeader(img); tpGet16(h[10:]) != 5 || tpGet16(h[12:]) != 5 || h[6] != 2 {
		t.Errorf("testata vecchia letta male: % X", h)
	}
}

func TestTempraImpostazioni472(t *testing.T) {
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
	for _, k := range []string{"settings_unknown_9033", "settings_unknown_9037", "settings_unknown_903b", "modem_gain"} {
		for i := range tb.Settings {
			if tb.Settings[i].Key == k {
				t.Errorf("voce di taratura %s presente", k)
			}
		}
	}
	set := func(k, v string) {
		t.Helper()
		if err := writeSetting(find(k), img, v); err != nil {
			t.Fatalf("%s = %s: %v", k, v, err)
		}
		m.Fam.(tempraFam).afterSettings(img)
	}
	get := func(k string) string {
		t.Helper()
		v, err := readSetting(find(k), img)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		return v
	}
	// nome e interruttori di un banco: un banco senza canali non resta attivo
	set("bank_3_name", "PONTI VHF")
	set("bank_3_enabled", "true")
	if get("bank_3_name") != "PONTI VHF" || get("bank_3_enabled") != "false" {
		t.Errorf("banco vuoto: nome %q, attivo %s", get("bank_3_name"), get("bank_3_enabled"))
	}
	if err := m.Fam.Set(m, img, 7, &Chan{Rx: 145600000, Tx: 145000000, Name: "R0", Banks: "3"}); err != nil {
		t.Fatal(err)
	}
	if get("bank_3_name") != "PONTI VHF" {
		t.Error("il nome del banco si perde scrivendo un canale")
	}
	set("bank_3_enabled", "true")
	set("bank_3_enabled_c", "true")
	if get("bank_3_enabled") != "true" || get("bank_3_enabled_b") != "false" || get("bank_3_enabled_c") != "true" {
		t.Error("interruttori del banco 3")
	}
	if h := tpHeader(img); tpGet16(h[4:]) != 4 || tpGet16(h[10:]) != 0 || tpGet16(h[12:]) != 4 {
		t.Errorf("testata: % X", h)
	}
	if !tpRecOK(img[tpBankOff(2):], "BCO1", tpRecLen) {
		t.Error("record del banco 3 non valido dopo le modifiche")
	}
	// voci dei record: la somma resta giusta
	set("sql_mode", "VOICE")
	set("watch_mode", "TRIPLE")
	if !tpRecOK(img[tpExtraBase:], "XTR1", tpExtraLen) || img[tpExtraBase+4] != 2 {
		t.Error("record XTR1 dopo la modifica")
	}
	if !tpRecOK(img[tpWatchBase:], "WTC1", tpWatchLen) || img[tpWatchBase+4] != 2 {
		t.Error("record WTC1 dopo la modifica")
	}
	// file senza la parte di TEMPRA: solo le voci della parte di serie
	short := bytes.Repeat([]byte{0xFF}, tpStock)
	ts := settingsFor(tempraID, short)
	if ts == nil || len(ts.Settings) == 0 {
		t.Fatal("nessuna voce per un file corto")
	}
	for _, d := range ts.Settings {
		if setDefEnd(&d) > tpStock {
			t.Errorf("voce %s oltre la fine del file corto", d.Key)
		}
	}
}

// byte «segno + valore»: senza il segno valgono i predefiniti, e dopo tpCanon
// ogni voce si legge e si scrive per intero (anche partendo dai valori che lascia
// il ripristino di fabbrica)
func TestTempraSegni472(t *testing.T) {
	_, img := tpTestImg(t)
	// valori che l'autore indica dopo un ripristino di fabbrica, o mai scritti
	for a, v := range map[int]byte{0x9022: 0x00, 0x9031: 0x01, 0x9032: 0xFF, 0x9034: 0xD0, 0x9035: 0xAB, 0x9036: 0xAB, 0x9039: 0xBD, 0x903A: 0xCA, 0x903C: 0xC7, 0x903F: 229} {
		img[a] = v
	}
	tb := settingsFor(tempraID, img)
	get := func(k string) string {
		t.Helper()
		for i := range tb.Settings {
			if tb.Settings[i].Key == k {
				v, err := readSetting(&tb.Settings[i], img)
				if err != nil {
					t.Fatalf("%s: %v", k, err)
				}
				return v
			}
		}
		t.Fatalf("voce %s assente", k)
		return ""
	}
	set := func(k, v string) {
		t.Helper()
		for i := range tb.Settings {
			if tb.Settings[i].Key == k {
				if err := writeSetting(&tb.Settings[i], img, v); err != nil {
					t.Fatalf("%s = %s: %v", k, v, err)
				}
			}
		}
	}
	for k, want := range map[string]string{"settings_unused_9022": "S1", "noise_gate": "Default", "settings_unknown_9032": "Default", "expander": "Off",
		"deemphasis": "On", "settings_unknown_9035": "Off", "settings_unknown_9036": "On", "settings_unknown_9039": "100%",
		"eq_rx_bass": "DEFAULT", "eq_rx_treble": "DEFAULT", "eq_tx_bass": "DEFAULT", "eq_tx_treble": "DEFAULT", "aprs_decode": "On"} {
		if got := get(k); got != want {
			t.Errorf("%s: %q invece di %q", k, got, want)
		}
	}
	set("settings_unused_9022", "S5")
	set("expander", "Mid")
	set("deemphasis", "Off")
	set("deemphasis", "On")
	set("eq_tx_treble", "+4 dB")
	set("eq_tx_bass", "-3 dB")
	set("noise_gate", "Off")
	set("aprs_decode", "Off")
	for a, want := range map[int]byte{0x9022: 0xD4, 0x9034: 0xC2, 0x903C: 0x80 | 6<<3 | 1, 0x9031: 0xE8, 0x903F: 0xB1, 0x903A: 0x80} {
		if img[a] != want {
			t.Errorf("0x%04X = %02X invece di %02X", a, img[a], want)
		}
	}
}

func TestTempraCavo472(t *testing.T) {
	m, _ := tpTestImg(t)
	f := m.Fam.(tempraFam)
	nop := func(int, int, string) {}
	radio := make([]byte, tpImgSize)
	for i := range radio {
		radio[i] = byte(i*13 + i>>7)
	}
	tpMaterialize(radio)
	radio[0x9028] = 1
	e := f.emu(m, radio).(*tempraEmu)
	emuRun(e, func() {
		img, _, err := f.Download(context.Background(), m, "COMx", nop)
		if err != nil {
			t.Fatalf("lettura: %v", err)
		}
		if !bytes.Equal(img, radio) {
			t.Fatal("la lettura non dà la memoria della radio")
		}
		// stessa immagine: nessuna scrittura estesa
		if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
			t.Fatal(err)
		}
		if len(e.wrote) != 0 {
			t.Errorf("settori scritti senza modifiche: %X", e.wrote)
		}
		// un banco e XTR1 cambiati: si scrivono solo quelli
		for i := 0; i < 960; i++ {
			_ = f.Set(m, img, i, nil)
		}
		if err := f.Set(m, img, 4, &Chan{Rx: 145500000, Tx: 145500000, Name: "X", Banks: "2"}); err != nil {
			t.Fatal(err)
		}
		img[tpExtraBase+4] = 1
		tpSealAll(img)
		tpNormalize(img)
		e.wrote = nil
		if _, err := f.Upload(context.Background(), m, "COMx", img, nop); err != nil {
			t.Fatal(err)
		}
		got := e.image()
		if !bytes.Equal(got[tpBlobBase:], img[tpBlobBase:]) {
			t.Error("la parte di TEMPRA nella radio non è quella del file")
		}
		for _, r := range rt900o(m).ranges {
			if !bytes.Equal(got[r[0]:r[1]], img[r[0]:r[1]]) {
				t.Errorf("area %04X-%04X non scritta", r[0], r[1])
			}
		}
		if !bytes.Equal(got[0xF000:tpStock], radio[0xF000:tpStock]) {
			t.Error("taratura toccata")
		}
		for _, a := range e.wrote {
			if a < tpHdrAddr || a >= 0x0D6000 && (a < tpExtraAddr || a >= tpExtraAddr+0x1000) {
				t.Errorf("scrittura estesa fuori dai settori di TEMPRA: %06X", a)
			}
		}
	})
	// file senza la parte di TEMPRA: banchi e record della radio restano
	e = f.emu(m, radio).(*tempraEmu)
	emuRun(e, func() {
		if _, err := f.Upload(context.Background(), m, "COMx", radio[:tpStock], nop); err != nil {
			t.Fatal(err)
		}
		if len(e.wrote) != 0 || !bytes.Equal(e.image()[tpBlobBase:], radio[tpBlobBase:]) {
			t.Error("un file corto ha cambiato i banchi della radio")
		}
	})
	// radio con il firmware di serie: non si legge e non si scrive niente
	e = f.emu(m, radio).(*tempraEmu)
	e.stock = true
	before := e.image()
	emuRun(e, func() {
		_, _, err := f.Download(context.Background(), m, "COMx", nop)
		if err == nil || !strings.Contains(err.Error(), "non ha il firmware TEMPRA") {
			t.Errorf("lettura con il firmware di serie: %v", err)
		}
		mod := append([]byte{}, radio...)
		mod[0] ^= 0x55
		_, err = f.Upload(context.Background(), m, "COMx", mod, nop)
		if err == nil || !strings.Contains(err.Error(), "non ha il firmware TEMPRA") {
			t.Errorf("scrittura con il firmware di serie: %v", err)
		}
	})
	if !bytes.Equal(e.image(), before) {
		t.Error("scritto su una radio con il firmware di serie")
	}
	// versioni fuori dall'intervallo, o TEMPRA vecchio senza versione
	for _, v := range []string{"V3.7T", "V4.7T", "V5.0T", ""} {
		e = f.emu(m, radio).(*tempraEmu)
		e.ver = v
		e.sect = map[int][]byte{}
		before := append([]byte{}, e.img...)
		emuRun(e, func() {
			if _, _, err := f.Download(context.Background(), m, "COMx", nop); err == nil || !strings.Contains(err.Error(), "non gestita") {
				t.Errorf("lettura con la versione %q: %v", v, err)
			}
			mod := append([]byte{}, radio...)
			mod[0] ^= 0x55
			if _, err := f.Upload(context.Background(), m, "COMx", mod, nop); err == nil {
				t.Errorf("scrittura con la versione %q", v)
			}
		})
		if !bytes.Equal(e.img, before) || len(e.wrote) != 0 {
			t.Errorf("scritto con la versione %q", v)
		}
	}
	for _, v := range []string{"V3.8T", "V4.0T", "V4.6T", "v4.5t"} {
		if !tpVerOK(v) {
			t.Errorf("versione %s rifiutata", v)
		}
	}
	// versione che non conosce XTR1: errore chiaro, canali e banchi scritti
	e = f.emu(m, radio).(*tempraEmu)
	e.noXtr = true
	emuRun(e, func() {
		mod := append([]byte{}, radio...)
		mod[tpExtraBase+4] ^= 1
		tpSealAll(mod)
		_, err := f.Upload(context.Background(), m, "COMx", mod, nop)
		if err == nil || !strings.Contains(err.Error(), "XTR1") {
			t.Errorf("XTR1 non conservato: %v", err)
		}
	})
	// WTC1: lo stato «C sul lato B» resta quello della radio
	cur := append([]byte("WTC1"), 0, 0, 5, 0, 1, 2, 7, 0, 0, 0)
	tpSeal(cur, tpWatchLen)
	want := append([]byte("WTC1"), 2, 1, 9, 0, 0, 1, 0, 0, 0, 0)
	tpSeal(want, tpWatchLen)
	w := tpWatchMerge(want, cur)
	if !tpRecOK(w, "WTC1", tpWatchLen) || w[4] != 2 || w[5] != 1 || w[6] != 9 || w[8] != 1 || w[9] != 2 || w[10] != 7 || len(w) != tpBlock {
		t.Errorf("fusione di WTC1: % X", w[:tpWatchLen])
	}
}

// velocità del cavo: una radio che risponde solo a 57600 baud si trova dopo le
// due velocità più alte, e la volta dopo si parte da quella giusta
func TestTempraVelocita472(t *testing.T) {
	m, _ := tpTestImg(t)
	f := m.Fam.(tempraFam)
	radio := bytes.Repeat([]byte{0xFF}, tpImgSize)
	tpMaterialize(radio)
	e := f.emu(m, radio)
	var tried []int
	old := openPortFunc
	defer func() { openPortFunc = old }()
	openPortFunc = func(name string, baud int) (Port, error) {
		tried = append(tried, baud)
		a, b := newPipe()
		if baud == 57600 {
			go e.serve(b)
		} else {
			go func() { // velocità sbagliata: la radio non capisce e non risponde
				for {
					if _, err := emuByte(b); err != nil {
						return
					}
				}
			}()
		}
		return a, nil
	}
	tpBaudSeen.Delete("COMv")
	nop := func(int, int, string) {}
	if _, _, err := f.Download(context.Background(), m, "COMv", nop); err != nil {
		t.Fatalf("lettura: %v", err)
	}
	if len(tried) != 3 || tried[0] != 460800 || tried[1] != 115200 || tried[2] != 57600 {
		t.Fatalf("velocità provate: %v", tried)
	}
	tried = nil
	if _, _, err := f.Download(context.Background(), m, "COMv", nop); err != nil {
		t.Fatalf("seconda lettura: %v", err)
	}
	if len(tried) != 1 || tried[0] != 57600 {
		t.Errorf("seconda lettura, velocità provate: %v", tried)
	}
	tpBaudSeen.Delete("COMv")
}
