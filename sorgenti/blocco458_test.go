//go:build !windows

package main

// 4.58: palmari con i driver di CHIRP (Boristone BR-3, Weierwei VEV-V8 Plus e
// VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G) e veicolari. Oltre ai quattro
// confronti con CHIRP (TestChirp*), per ogni modello un giro completo con la
// radio simulata e le modifiche che CHIRP non ammette.

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// chirpInvalid (solo prove): la VEV-V8 Plus ha un elenco di toni suo, che si
// ferma a 229,1 Hz
func (f v8pFam) chirpInvalid(m *genModel, c *Chan) bool {
	tt, _ := genToneParse(c.TxTone)
	rt, _ := genToneParse(c.RxTone)
	return !f.toneOK(tt, rt)
}

// chirpInvalid (solo prove): la VEV-V6 non va oltre 25,5 MHz di scostamento
func (v6Fam) chirpInvalid(m *genModel, c *Chan) bool {
	d := c.Tx - c.Rx
	return d > 25500000 || d < -25500000
}

// chirpInvalid (solo prove): la TH-K20 non ha la polarità inversa del DCS, né
// un tono o un DCS in sola ricezione
func (f thk20Fam) chirpInvalid(m *genModel, c *Chan) bool {
	tt, _ := genToneParse(c.TxTone)
	rt, _ := genToneParse(c.RxTone)
	return !f.toneOK(tt, rt)
}

// chirpInvalid (solo prove): nella BCM-220 ricezione e trasmissione stanno
// tutte e due fra 219 e 220 MHz o tutte e due fuori (CHIRP lo segnala come
// errore di validazione, ma poi scrive lo stesso)
func (f bcmFam) chirpInvalid(m *genModel, c *Chan) bool {
	tt, _ := genToneParse(c.TxTone)
	rt, _ := genToneParse(c.RxTone)
	return bcmData(c.Rx) != bcmData(c.Tx) || !f.toneOK(tt, rt)
}

func init() { bcmPause = 20 * time.Millisecond }

// Boristone BR-3: DCS a 0x2800 + codice in ottale, 0x8000 = inverso, 0xFFFF = nessun tono
func TestBoristoneBR3x458(t *testing.T) {
	good := []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0"},
		{Rx: 439500000, Tx: 431900000, TxTone: "D023N", RxTone: "D023N", Scan: true, Name: "DCS", Power: 2},
		{Rx: 446006250, Tx: 446006250, TxTone: "D754I", RxTone: "67.0", Name: "PMR1", Narrow: true},
		{Rx: 433500000, Tx: 433500000, TxOff: true, RxTone: "D645N", Scan: true, Name: "RX"},
	}
	bad := []*Chan{
		{Rx: 145600000, Tx: 145600000, TxTone: "D023N", Scan: true}, // DCS in sola trasmissione
		{Rx: 145600000, Tx: 145600000, TxTone: "D777N", RxTone: "D777N", Scan: true},
	}
	m, img := giro455(t, "bor-br3", 25, good, bad)
	f := m.Fam.(tdq8aFam)
	r, _ := f.recs(1)
	if raw := r.Raw(img); r.F("txtone").Int(img) != 885 || r.F("rxtone").Int(img) != 0xFFFF || raw[12] != 0xFF {
		t.Errorf("canale 2: % X", raw)
	}
	if r, _ = f.recs(26); r.F("txtone").Int(img) != 0x2813 || r.F("rxtone").Int(img) != 0x2813 || r.F("highpower").Bool(img) {
		t.Errorf("canale 27: % X", r.Raw(img))
	}
	if r, _ = f.recs(51); r.F("txtone").Int(img) != 0xA9EC || r.F("rxtone").Int(img) != 670 || r.F("wide").Bool(img) || r.F("scan").Bool(img) {
		t.Errorf("canale 52: % X", r.Raw(img))
	}
	// canale cancellato: 0xFF anche nel byte dei bit (nella TD-Q8A è 0xBF)
	if r, _ = f.recs(5); r.Raw(img)[12] != 0xFF || r.Raw(img)[0] != 0xFF {
		t.Errorf("canale vuoto: % X", r.Raw(img))
	}
	// DTMF e blocco del canale occupato di un canale già scritto restano
	r, _ = f.recs(26)
	r.F("dtmf").SetInt(img, 0)
	r.F("bcl").SetInt(img, 0)
	g := f.Get(m, img, 26)
	g.Name = "NEW"
	if err := f.Set(m, img, 26, g); err != nil || r.F("dtmf").Int(img) != 0 || r.F("bcl").Int(img) != 0 {
		t.Errorf("DTMF / blocco non conservati (%v): % X", err, r.Raw(img))
	}
	// la TD-Q8A continua a non avere il DCS
	q := genByID["tdx-tdq8a"]
	if q.Fam.(tdq8aFam).toneOK(genTone{Mode: "DTCS", Code: 23}, genTone{Mode: "DTCS", Code: 23}) {
		t.Error("TD-Q8A: DCS accettato")
	}
}

// Weierwei VEV-V8 Plus: frequenze in BCD di kHz più il bit dei 500 Hz, toni per posizione
func TestWeierweiV8Plusx458(t *testing.T) {
	good := []*Chan{
		{Rx: 446006500, Tx: 446006500, Scan: true},
		{Rx: 439500000, Tx: 431900000, TxTone: "88.5", Scan: true, Power: 2},
		{Rx: 433500000, Tx: 433500000, TxTone: "63.0", RxTone: "229.1", Scan: true, Narrow: true},
		{Rx: 430012500, Tx: 430012500, TxOff: true, RxTone: "100.0", Scan: true},
	}
	bad := []*Chan{
		{Rx: 446006250, Tx: 446006250, Scan: true},                  // passo di 250 Hz
		{Rx: 446000000, Tx: 446000000, TxTone: "254.1", Scan: true}, // oltre 229,1 Hz
		{Rx: 446000000, Tx: 446000000, TxTone: "D023N", Scan: true},
	}
	m, img := giro455(t, "ww-vev-v8plus", 30, good, bad)
	f := m.Fam.(v8pFam)
	if r := f.rec(1); r.Off != 0x0310+16 {
		t.Fatalf("posizione del canale 2: 0x%X", r.Off)
	}
	want := []byte{0x44, 0x60, 0x06, 0x08, 0x44, 0x60, 0x06, 0x08, 0xFF, 0x00, 0xFF, 0x00, 0xFF, 0xFF, 0xFF, 0x70}
	if raw := f.rec(1).Raw(img); string(raw) != string(want) {
		t.Errorf("canale 2: % X", raw)
	}
	// 88,5 Hz è il decimo dell'elenco (63,0 è il primo); potenza bassa, banda larga
	if raw := f.rec(31).Raw(img); raw[10] != 10 || raw[11] != 0x81 || raw[8] != 0xFF || raw[9] != 0 || raw[14]&0xC0 != 0x40 || raw[3] != 0 {
		t.Errorf("canale 32: % X", raw)
	}
	if raw := f.rec(61).Raw(img); raw[10] != 1 || raw[8] != 47 || raw[9] != 0x82 || raw[14]&0xC0 != 0x80 {
		t.Errorf("canale 62: % X", raw)
	}
	if raw := f.rec(91).Raw(img); raw[4] != 0xFF || raw[7] != 0xFF || raw[3] != 0x08 {
		t.Errorf("canale 92 (senza trasmissione): % X", raw)
	}
}

// Weierwei VEV-V6: passi da 100 kHz più la parte fine da 5 o 6,25 kHz
func TestWeierweiV6x458(t *testing.T) {
	good := []*Chan{
		{Rx: 446006250, Tx: 446006250, Scan: true},
		{Rx: 439500000, Tx: 431900000, TxTone: "88.5", Scan: true, Power: 2},
		{Rx: 433525000, Tx: 438525000, TxTone: "67.0", RxTone: "254.1", Scan: true, Narrow: true},
		{Rx: 446012500, Tx: 446012500, RxTone: "100.0", Scan: true},
	}
	bad := []*Chan{
		{Rx: 446001000, Tx: 446001000, Scan: true}, // non è un multiplo di 5 né di 6,25 kHz
		{Rx: 430000000, Tx: 456000000, Scan: true}, // scostamento oltre 25,5 MHz
		{Rx: 446006250, Tx: 446011250, Scan: true}, // scostamento di 5 kHz con il passo da 6,25
		{Rx: 446000000, Tx: 446000000, TxOff: true, Scan: true},
		{Rx: 446000000, Tx: 446000000, TxTone: "D023N", Scan: true},
	}
	m, img := giro455(t, "ww-vev-v6", 25, good, bad)
	f := m.Fam.(v6Fam)
	// il canale 20 è il secondo della seconda pagina
	if r := f.rec(19); r.Off != 0x100+14 {
		t.Fatalf("posizione del canale 20: 0x%X", r.Off)
	}
	// 446,00625 MHz: 4460 passi da 100 kHz e 1 da 6,25; simplex = 0x0A con i due versi accesi
	r := f.rec(1)
	if r.F("freq").Int(img) != 4460 || r.F("fine").Int(img) != 1 || r.F("step_5k").Bool(img) || r.F("offset").Int(img) != 0x0A ||
		!r.F("offset_up").Bool(img) || !r.F("offset_down").Bool(img) || r.F("no_tx_tone").Int(img) != 3 || r.F("rx_tone").Bool(img) {
		t.Errorf("canale 2: % X", r.Raw(img))
	}
	// 439,5 − 7,6 MHz, passo da 5 kHz, 88,5 Hz (posizione 8) in trasmissione
	r = f.rec(26)
	if r.F("freq").Int(img) != 4395 || r.F("fine").Int(img) != 0 || !r.F("step_5k").Bool(img) || r.F("offset").Int(img) != 76 || r.F("offset_fine").Int(img) != 0 ||
		r.F("offset_up").Bool(img) || !r.F("offset_down").Bool(img) || r.F("ttone").Int(img) != 8 || r.F("no_tx_tone").Int(img) != 0 || r.F("high_power").Bool(img) {
		t.Errorf("canale 27: % X", r.Raw(img))
	}
	// 433,525 + 5 MHz: parte fine 5 (25 kHz a passi da 5); 254,1 Hz è l'ultimo dei 50 toni
	r = f.rec(51)
	if r.F("fine").Int(img) != 5 || r.F("offset").Int(img) != 50 || !r.F("offset_up").Bool(img) || r.F("offset_down").Bool(img) ||
		r.F("rtone").Int(img) != 49 || !r.F("rx_tone").Bool(img) || r.F("wide").Bool(img) {
		t.Errorf("canale 52: % X", r.Raw(img))
	}
}

// Kenwood TH-K20: modi dei toni e incroci come in CHIRP; il canale «Call» non si tocca
func TestKenwoodTHK20x458(t *testing.T) {
	good := []*Chan{
		{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Scan: true, Name: "R0"},
		{Rx: 145787500, Tx: 145787500, TxTone: "D023N", RxTone: "D023N", Name: "DCS", Narrow: true},
		{Rx: 156800000, Tx: 156800000, TxTone: "67.0", RxTone: "D754N", Scan: true, Name: "T-D/1"},
		{Rx: 145500000, Tx: 145500000, TxTone: "123.0", RxTone: "123.0", Scan: true, Name: "TSQL"},
		{Rx: 146520000, Tx: 147120000, TxTone: "D071N", RxTone: "254.1", Scan: true, Name: "D-T"},
		{Rx: 145500000, Tx: 145500000, TxTone: "D411N", Scan: true, Name: "D"},
	}
	bad := []*Chan{
		{Rx: 145500000, Tx: 145500000, TxTone: "D023I", RxTone: "D023I", Scan: true}, // polarità inversa
		{Rx: 145500000, Tx: 145500000, TxTone: "D023N", RxTone: "D071N", Scan: true}, // due codici diversi
		{Rx: 145500000, Tx: 145500000, RxTone: "88.5", Scan: true},                   // solo in ricezione
		{Rx: 145500000, Tx: 145500000, TxTone: "159.8", Scan: true},                  // fuori dai 42 toni
		{Rx: 145500000, Tx: 145500000, TxOff: true, Scan: true},
	}
	call := append([]byte{}, thk20Mem.F("call").Raw(loadImg(t, chirpImageFor(t, genByID["kw-thk20"])))...)
	m, img := giro455(t, "kw-thk20", 25, good, bad)
	f := m.Fam.(thk20Fam)
	if string(thk20Mem.F("call").Raw(img)) != string(call) {
		t.Error("canale «Call» cambiato")
	}
	type w struct {
		n                              int
		tmode, cross, rtone, ctone, dt int64
	}
	for _, x := range []w{{1, 8, 0, 8, 8, 0}, {26, 2, 0, 8, 8, 0}, {51, 1, 1, 0, 8, 103}, {76, 4, 0, 18, 18, 0}, {101, 1, 2, 8, 41, 12}, {126, 1, 0, 8, 8, 64}} {
		r, _, _ := f.recs(x.n)
		if r.F("tmode").Int(img) != x.tmode || r.F("cross").Int(img) != x.cross || r.F("rtone").Int(img) != x.rtone || r.F("ctone").Int(img) != x.ctone || r.F("dtcs").Int(img) != x.dt {
			t.Errorf("canale %d: % X", x.n, r.Raw(img))
		}
	}
	r, n, fl := f.recs(1)
	if r.F("shift").Int(img) != 2 || r.F("offset").Int(img) != 600000 || r.F("split").Bool(img) || string(n.Raw(img)) != "R0\xFF\xFF\xFF\xFF" || fl.Raw(img)[0] != 0 {
		t.Errorf("canale 1: % X / % X / % X", r.Raw(img), n.Raw(img), fl.Raw(img))
	}
	if _, _, fl = f.recs(26); fl.Raw(img)[0] != 0x80 {
		t.Errorf("canale 26 (fuori dalla scansione): % X", fl.Raw(img))
	}
	// inversione e «beat shift» di un canale già scritto restano; il passo vale anche in trasmissione
	r, _, _ = f.recs(51)
	r.F("reverse").SetInt(img, 1)
	r.F("beatshift").SetInt(img, 1)
	r.F("rxstep").SetInt(img, 3)
	g := f.Get(m, img, 51)
	g.Name = "NEW"
	if err := f.Set(m, img, 51, g); err != nil || r.F("reverse").Int(img) != 1 || r.F("beatshift").Int(img) != 1 || r.F("rxstep").Int(img) != 3 || r.F("txstep").Int(img) != 3 {
		t.Errorf("voci non conservate (%v): % X", err, r.Raw(img))
	}
}

// Wouxun KG-UV96G: il canale 1 è nella posizione 1 (la 0 non si usa); AM della banda aerea conservato
func TestWouxunKGUV96Gx458(t *testing.T) {
	good := []*Chan{
		{Rx: 462562500, Tx: 462562500, Scan: true, Name: "GMRS 1"},
		{Rx: 462550000, Tx: 467550000, TxTone: "88.5", Scan: true, Name: "RPT 15", Power: 2},
		{Rx: 462575000, Tx: 467575000, TxTone: "D645N", RxTone: "D023I", Name: "DCS", Narrow: true},
		{Rx: 162550000, Tx: 162550000, TxOff: true, Scan: true, Name: "NOAA WX 7 OK"},
		{Rx: 145500000, Tx: 145500000, RxTone: "100.0", Scan: true},
	}
	bad := []*Chan{{Rx: 462562500, Tx: 462562500, TxTone: "D777N", Scan: true}}
	m, img := giro455(t, "wx-kguv96g", 60, good, bad)
	f := m.Fam.(kg96Fam)
	r, n := f.recs(1)
	if r.Off != 0x05E0+2*16 || n.Off != 0x1F00+2*12 || img[0x3200+2] != kg96Valid || img[0x3200+1] != 0 {
		t.Fatalf("posizioni del canale 2: 0x%X 0x%X", r.Off, n.Off)
	}
	if r.F("rxfreq").Int(img) != 46256250 || r.F("txfreq").Int(img) != 46256250 || r.F("call_group").Int(img) != 1 || r.F("power").Int(img) != 1 ||
		string(n.Raw(img)) != "GMRS 1\x00\x00\x00\x00\x00\x00" || r.F("txtone").Int(img) != 0 {
		t.Errorf("canale 2: % X / % X", r.Raw(img), n.Raw(img))
	}
	if r, _ = f.recs(61); r.F("txtone").Int(img) != 0x8000+885 || r.F("power").Int(img) != 0 {
		t.Errorf("canale 62: % X", r.Raw(img))
	}
	// DCS 645 = 0o645 + 0x4000; 023 inverso = 0o23 + 0x4000 + 0x2000
	if r, _ = f.recs(121); r.F("txtone").Int(img) != 0x4000+0o645 || r.F("rxtone").Int(img) != 0x6000+0o23 || r.F("wide").Bool(img) || r.F("scan_add").Bool(img) {
		t.Errorf("canale 122: % X", r.Raw(img))
	}
	if r, _ = f.recs(181); r.F("txfreq").Int(img) != 0 {
		t.Errorf("canale 182 (senza trasmissione): % X", r.Raw(img))
	}
	// canale AM della banda aerea: resta AM se resta nella banda, torna FM se ne esce
	air := &Chan{Rx: 118100000, Tx: 118100000, TxOff: true, Scan: true, Name: "TWR"}
	if err := f.Set(m, img, 300, air); err != nil {
		t.Fatal(err)
	}
	r, _ = f.recs(300)
	r.F("am").SetInt(img, 1)
	r.F("compander").SetInt(img, 1)
	air.Name = "TOWER"
	if err := f.Set(m, img, 300, air); err != nil || r.F("am").Int(img) != 1 || r.F("compander").Int(img) != 1 {
		t.Errorf("AM non conservato (%v): % X", err, r.Raw(img))
	}
	air.Rx, air.Tx = 145500000, 145500000
	if err := f.Set(m, img, 300, air); err != nil || r.F("am").Int(img) != 0 || !r.F("wide").Bool(img) || r.F("compander").Int(img) != 1 {
		t.Errorf("uscita dalla banda aerea (%v): % X", err, r.Raw(img))
	}
}

// BridgeCom BCM-220: bit «in uso» e «in scansione», «solo dati» fra 219 e 220 MHz, canale 250 più corto
func TestBridgeComBCM220x458(t *testing.T) {
	good := []*Chan{
		{Rx: 223500000, Tx: 223500000, Scan: true, Name: "Simplex 223-5", Power: 0},
		{Rx: 224940000, Tx: 223340000, TxTone: "100.0", Scan: true, Name: "RPT", Power: 3},
		{Rx: 219500000, Tx: 219500000, TxTone: "D023N", RxTone: "D754I", Name: "DATA", Power: 2, Narrow: true},
		{Rx: 222100000, Tx: 222100000, RxTone: "250.3", Scan: true, Name: "CW", Power: 1},
	}
	bad := []*Chan{
		{Rx: 219500000, Tx: 223500000, Scan: true},                  // una banda per verso
		{Rx: 223500000, Tx: 223500000, TxTone: "69.3", Scan: true},  // tono che la radio non ha
		{Rx: 223500000, Tx: 223500000, TxTone: "D036N", Scan: true}, // codice che la radio non ha
		{Rx: 223500000, Tx: 223500000, TxOff: true, Scan: true},
	}
	m, img := giro455(t, "bc-bcm220", 40, good, bad)
	f := m.Fam.(bcmFam)
	r := f.rec(1)
	if r.Off != 0x0100+40 || r.F("rxfreq").Int(img) != 223500000 || r.F("power").Int(img) != 3 || r.F("unknown2").Int(img) != 9 || r.F("data").Bool(img) ||
		string(r.F("name").Raw(img)) != "Simplex 223-5   " || !f.bit("used", 1).Bool(img) || !f.bit("scanlist", 1).Bool(img) || f.bit("used", 2).Bool(img) {
		t.Errorf("canale 2: % X", r.Raw(img))
	}
	// 100,0 Hz è il dodicesimo dei 38 toni (manca 69,3); potenza minima
	if r = f.rec(41); r.F("txtone").Int(img) != 12 || r.F("rxtone").Int(img) != 0 || r.F("power").Int(img) != 0 {
		t.Errorf("canale 42: % X", r.Raw(img))
	}
	// 219,5 MHz: «solo dati» sempre; DCS 023 = 39, DCS 754 inverso = 122 + 82
	if r = f.rec(81); !r.F("data").Bool(img) || r.F("txtone").Int(img) != 39 || r.F("rxtone").Int(img) != 204 || f.bit("scanlist", 81).Bool(img) || r.F("wide").Bool(img) {
		t.Errorf("canale 82: % X", r.Raw(img))
	}
	// «solo dati» scelto dall'utente fuori da 219-220 MHz resta
	r = f.rec(1)
	r.F("data").SetInt(img, 1)
	g := f.Get(m, img, 1)
	g.Name = "NEW"
	if err := f.Set(m, img, 1, g); err != nil || !r.F("data").Bool(img) {
		t.Errorf("«solo dati» non conservato (%v)", err)
	}
	// canale 250: nome di 12 caratteri, fino alla fine della memoria
	last := &Chan{Rx: 223500000, Tx: 223500000, Scan: true, Name: "ABCDEFGHIJKLMNOP", Power: 0}
	if err := f.Set(m, img, 249, last); err != nil {
		t.Fatal(err)
	}
	if g := f.Get(m, img, 249); g == nil || g.Name != "ABCDEFGHIJKL" || f.rec(249).Off+24 != bcmSize {
		t.Errorf("canale 250: %+v", g)
	}
	// un canale normale spostato nel 250 e viceversa non esce dalla memoria
	f.PutRec(m, img, 249, f.Rec(m, img, 41))
	f.PutRec(m, img, 5, f.Rec(m, img, 249))
	if a, b := f.Get(m, img, 249), f.Get(m, img, 5); a == nil || b == nil || a.Rx != 224940000 || b.Rx != 224940000 || len(img) != bcmSize {
		t.Errorf("spostamento con il canale 250: %+v / %+v", a, b)
	}
}

// i file di CHIRP delle varianti già gestite da una scheda esistente si aprono
// con quella scheda (TH-9000D Plus, FT-2900 con la trasmissione estesa)
func TestChirpVariants458(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostata")
	}
	for file, id := range map[string]string{"TYT_TH9000_144_Plus.img": "tyt-th9000-144", "Yaesu_FT-2900R_1900R.img": "ys-ft2900"} {
		b, err := os.ReadFile(filepath.Join(dir, "tests", "images", file))
		if err != nil {
			t.Fatal(err)
		}
		m, mem, _, err := detectGen(b, "")
		if err != nil || m == nil || m.ID != id {
			t.Errorf("%s: %v %v", file, m, err)
			continue
		}
		n := 0
		for i := 0; i < m.Slots; i++ {
			if m.Fam.Get(m, mem, i) != nil {
				n++
			}
		}
		if n == 0 {
			t.Errorf("%s: nessun canale letto", file)
		}
	}
}
