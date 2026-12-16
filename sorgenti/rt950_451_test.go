//go:build !windows

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------- ripristino della copia intera

func restoreRun(t *testing.T, e *spiEmu, img []byte, force bool) (*spiRestoreRes, []byte, bool, error) {
	t.Helper()
	var res *spiRestoreRes
	var err error
	var before []byte
	wr := false
	spiRun(e, func() {
		res, err = spiRestore(context.Background(), "EMU", img, force,
			func(now []byte) (string, error) { before = append([]byte{}, now...); return "copia-prima.950spi", nil },
			func() { wr = true }, noProg)
	})
	return res, before, wr, err
}

func TestRT950Restore451(t *testing.T) {
	radio := spiTestMem()
	file := append([]byte{}, radio...)
	// la copia differisce dalla radio in tre blocchi (canali cambiati), la taratura è la stessa
	for _, a := range []int{0x000000, 0x123000, 0x2FF000} {
		file[a+5] ^= 0xA5
	}
	orig := append([]byte{}, radio...)
	e := &spiEmu{mem: radio, badAt: -1}
	res, before, wr, err := restoreRun(t, e, file, false)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(e.mem, file) {
		t.Fatal("la memoria della radio non è quella della copia")
	}
	// il riavvio non ha conferma: la radio simulata lo riceve dopo che il ripristino è già tornato
	for k := 0; k < 200; k++ {
		e.mu.Lock()
		n := e.reboots
		e.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !bytes.Equal(before, orig) {
		t.Fatal("la copia fatta prima di scrivere non è la memoria di prima")
	}
	if !wr || res.Written != 3 || res.Same != spiBlocks-3 || len(e.writes) != 3 || e.saved != 1 || e.reboots != 1 || len(e.other) != 0 {
		t.Fatalf("scritti %d, uguali %d, scritture %v, salva %d, riavvii %d, altri % X", res.Written, res.Same, e.writes, e.saved, e.reboots, e.other)
	}
	for _, a := range e.writes {
		if a == spiCalAddr {
			t.Fatal("scritta la taratura, che era uguale")
		}
	}
	// radio che ha già la copia: nessuna scrittura
	e2 := &spiEmu{mem: append([]byte{}, file...), badAt: -1}
	res, _, wr, err = restoreRun(t, e2, file, false)
	if err != nil || wr || res.Written != 0 || len(e2.writes) != 0 || e2.saved != 0 {
		t.Fatalf("radio già uguale: %v, %+v, scritture %v", err, res, e2.writes)
	}
}

func TestRT950RestoreRefusals451(t *testing.T) {
	radio := spiTestMem()
	file := append([]byte{}, radio...)
	file[0x1000] ^= 1
	check := func(name string, img []byte, force bool, want string) {
		t.Helper()
		e := &spiEmu{mem: append([]byte{}, radio...), badAt: -1}
		_, _, wr, err := restoreRun(t, e, img, force)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: errore %v (atteso «%s»)", name, err, want)
		}
		if wr || len(e.writes) != 0 || e.saved != 0 || e.reboots != 0 {
			t.Errorf("%s: la radio è stata scritta lo stesso (%v)", name, e.writes)
		}
	}
	check("file corto", file[:spiSize-1], false, "byte esatti")
	check("file vuoto", bytes.Repeat([]byte{0xFF}, spiSize), false, "vuoto")
	noCal := append([]byte{}, file...)
	copy(noCal[spiCalAddr:], bytes.Repeat([]byte{0xFF}, spiBlock))
	check("senza taratura", noCal, false, "taratura")
	other := append([]byte{}, file...)
	other[spiCalAddr+100] ^= 0x40 // la copia di un'altra radio
	check("altra radio", other, false, "non sembra di questa radio")
	// con la seconda conferma si prosegue, e la taratura della copia viene scritta
	e := &spiEmu{mem: append([]byte{}, radio...), badAt: -1}
	res, _, _, err := restoreRun(t, e, other, true)
	if err != nil || res.Written != 2 || !bytes.Equal(e.mem, other) {
		t.Fatalf("con la seconda conferma: %v %+v", err, res)
	}
	// la copia di prima non si salva: niente scritture
	e = &spiEmu{mem: append([]byte{}, radio...), badAt: -1}
	var err2 error
	spiRun(e, func() {
		_, err2 = spiRestore(context.Background(), "EMU", file, false,
			func([]byte) (string, error) { return "", context.DeadlineExceeded }, func() {}, noProg)
	})
	if err2 == nil || len(e.writes) != 0 {
		t.Fatalf("copia di prima non salvata: %v, scritture %v", err2, e.writes)
	}
	// radio con un altro firmware (non risponde): niente
	e = &spiEmu{mem: append([]byte{}, radio...), badAt: -1, deaf: true}
	if _, _, _, err := restoreRun(t, e, file, false); err == nil || len(e.writes) != 0 {
		t.Fatalf("radio muta: %v", err)
	}
}

func TestRT950RestoreFaults451(t *testing.T) {
	old := spiWaitTest(300 * time.Millisecond)
	defer old()
	radio := spiTestMem()
	file := append([]byte{}, radio...)
	for _, a := range []int{0x004000, 0x005000, 0x200000} {
		file[a+9] ^= 0x3C
	}
	// un blocco arriva rovinato una volta: la rilettura lo scopre e si riscrive
	e := &spiEmu{mem: append([]byte{}, radio...), badAt: -1, spoil: map[int]int{5: 1}}
	res, _, _, err := restoreRun(t, e, file, false)
	if err != nil || !bytes.Equal(e.mem, file) || len(e.writes) != 4 || res.Written != 3 {
		t.Fatalf("blocco rovinato una volta: %v, scritture %v", err, e.writes)
	}
	// rovinato sempre: ci si ferma, niente «salva», e il messaggio dice dove è la copia di prima
	e = &spiEmu{mem: append([]byte{}, radio...), badAt: -1, spoil: map[int]int{5: 99}}
	_, _, _, err = restoreRun(t, e, file, false)
	if err == nil || !strings.Contains(err.Error(), "copia-prima.950spi") || !strings.Contains(err.Error(), "0x005000") || e.saved != 0 || e.reboots != 0 {
		t.Fatalf("blocco rovinato sempre: %v (salva %d)", err, e.saved)
	}
	// la radio smette di confermare alla seconda scrittura
	e = &spiEmu{mem: append([]byte{}, radio...), badAt: -1, deadFrom: 2}
	_, _, _, err = restoreRun(t, e, file, false)
	if err == nil || e.saved != 0 {
		t.Fatalf("radio che non conferma: %v", err)
	}
	// dopo l'interruzione il ripristino si ripete e arriva in fondo
	e.deadFrom = 0
	if _, _, _, err = restoreRun(t, e, file, false); err != nil || !bytes.Equal(e.mem, file) {
		t.Fatalf("ripetizione dopo l'interruzione: %v", err)
	}
}

// «Interrompi» durante la scrittura non lascia la radio a metà
func TestRT950RestoreNoStop451(t *testing.T) {
	radio := spiTestMem()
	file := append([]byte{}, radio...)
	for a := 0; a < 40*spiBlock; a += spiBlock {
		if a != spiCalAddr {
			file[a+1] ^= 0x55
		}
	}
	e := &spiEmu{mem: append([]byte{}, radio...), badAt: -1}
	ctx, cancel := context.WithCancel(context.Background())
	var err error
	spiRun(e, func() {
		_, err = spiRestore(ctx, "EMU", file, false, func([]byte) (string, error) { return "x", nil }, cancel, noProg)
	})
	if err != nil || !bytes.Equal(e.mem, file) || e.saved != 1 {
		t.Fatalf("interrotto durante la scrittura: %v (salva %d)", err, e.saved)
	}
}

func TestRT950ExpSwitch451(t *testing.T) {
	// 4.62: l'interruttore è stato aperto dopo le prove dal vero di Daniele del
	// 15/12/2026: ripristino della copia intera e parti di Ferrite sono offerti
	// in ogni versione, qualunque sia l'ultima stabile vista
	if !rt950RestoreProven {
		t.Fatal("rt950RestoreProven è false: dalla 4.62 le funzioni della RT-950 Pro sono offerte anche nella versione stabile")
	}
	store, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(store)
	for _, stable := range []string{"", appVersion, "99.0.0", "1.0.0"} {
		st := a.store.Get()
		st.LastStable = stable
		if err := a.store.SaveSettings(st); err != nil {
			t.Fatal(err)
		}
		if !a.rt950ExpAllowed() {
			t.Errorf("ultima stabile %q: funzioni della RT-950 Pro non offerte", stable)
		}
	}
	// le protezioni restano: senza la parola di conferma giusta le funzioni rifiutano
	for path, h := range map[string]func(*http.Request) (interface{}, error){"fw/fullrestore": a.apiFwRestore, "fw/ferrite/parts": a.apiFwFerriteParts} {
		req := httptest.NewRequest("POST", "/api/"+path, strings.NewReader(`{"port":"COM1","typed":"no","path":"x","sha256":"y"}`))
		if _, err := h(req); err == nil || err == errRT950Exp {
			t.Errorf("%s con la conferma sbagliata: %v", path, err)
		}
	}
}

func spiWaitTest(d time.Duration) func() {
	old := spiWait
	oldW, oldS := spiWriteWait, spiSaveWait
	spiWait, spiWriteWait, spiSaveWait = d, d, d
	return func() { spiWait, spiWriteWait, spiSaveWait = old, oldW, oldS }
}

func ferReplyWaitTest(d time.Duration) func() {
	old := ferReplyWait
	ferReplyWait = d
	return func() { ferReplyWait = old }
}

// ---------------------------------------------------------------- file .ffw

type ffwTest struct {
	seed    []byte
	build   string
	btf     []byte
	parts   []ffwPart
	maxes   map[string]int
	edit    func(m map[string]interface{})
	noSig   bool
	extra   map[string][]byte
	spoilTC bool
	spoilM  bool // un byte del manifesto cambiato dopo la firma
}

func ffwTestPart(magic, build string, body []byte) []byte {
	h := make([]byte, 32)
	copy(h, magic)
	binary.LittleEndian.PutUint16(h[4:], 1)
	copy(h[8:24], build)
	binary.LittleEndian.PutUint32(h[24:], uint32(len(body)))
	binary.LittleEndian.PutUint32(h[28:], crc32.ChecksumIEEE(body))
	return append(h, body...)
}

func (c *ffwTest) make(t *testing.T) (file []byte, pub string) {
	t.Helper()
	sum := func(b []byte) string { x := sha256.Sum256(b); return hex.EncodeToString(x[:]) }
	files := []interface{}{map[string]interface{}{"file": "firmware.btf", "target": "mcu", "size": len(c.btf), "sha256": sum(c.btf), "max": ffwBTFMax}}
	for _, p := range c.parts {
		mx := 0x8000
		if v, ok := c.maxes[p.Name]; ok {
			mx = v
		}
		files = append(files, map[string]interface{}{"file": "spi/" + p.Name, "target": "spi", "addr": p.Addr, "max": mx, "size": len(p.Data), "sha256": sum(p.Data)})
	}
	m := map[string]interface{}{"format": ffwFormat, "build": c.build, "version": "0.9.0", "model": "RT-950", "kind": "tx", "layout": 3, "files": files}
	if c.edit != nil {
		c.edit(m)
	}
	mb, _ := json.MarshalIndent(m, "", " ")
	key := ed25519.NewKeyFromSeed(c.seed)
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	h := blake2b512(mb)
	sig := ed25519.Sign(key, h[:])
	comment := "prova"
	glob := ed25519.Sign(key, append(append([]byte{}, sig...), comment...))
	if c.spoilTC {
		comment = "prova cambiata"
	}
	minisig := "untrusted comment: firma di prova\n" + base64.StdEncoding.EncodeToString(append(append([]byte("ED"), id...), sig...)) +
		"\ntrusted comment: " + comment + "\n" + base64.StdEncoding.EncodeToString(glob) + "\n"
	pub = base64.StdEncoding.EncodeToString(append(append([]byte("Ed"), id...), key.Public().(ed25519.PublicKey)...))
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	put := func(name string, b []byte) {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		w.Write(b)
	}
	if c.spoilM {
		mb = bytes.Replace(mb, []byte(`"0.9.0"`), []byte(`"0.9.1"`), 1)
	}
	put("manifest.json", mb)
	if !c.noSig {
		put("manifest.minisig", []byte(minisig))
	}
	put("firmware.btf", c.btf)
	for _, p := range c.parts {
		put("spi/"+p.Name, p.Data)
	}
	for n, b := range c.extra {
		put(n, b)
	}
	z.Close()
	return buf.Bytes(), pub
}

func ffwTestBase() *ffwTest {
	build := "abc1234"
	seed := bytes.Repeat([]byte{7}, 32)
	text := ffwTestPart("FTXT", build, bytes.Repeat([]byte("testo di prova "), 700))
	logo := ffwTestPart("FLGO", build, append(bytes.Repeat([]byte{0xFF}, 300), bytes.Repeat([]byte{0x5A}, 900)...))
	return &ffwTest{seed: seed, build: build, btf: bytes.Repeat([]byte{1, 2, 3, 4}, 5000),
		parts: []ffwPart{{"text-en.bin", 0x090000, text}, {"logo.bin", 0x240000, logo}},
		maxes: map[string]int{"text-en.bin": 0x10000}}
}

func TestFfwParse451(t *testing.T) {
	c := ffwTestBase()
	file, pub := c.make(t)
	f, err := ffwParse(file, pub)
	if err != nil {
		t.Fatal(err)
	}
	if f.Version != "0.9.0" || f.Build != "abc1234" || !bytes.Equal(f.BTF, c.btf) || len(f.Parts) != 2 || f.Parts[0].Addr != 0x090000 || f.Parts[1].Name != "logo.bin" {
		t.Fatalf("file letto male: %+v", f)
	}
	// con la chiave di rilascio vera il file di prova (firmato con un'altra chiave) si rifiuta
	if _, err := ffwParse(file, ""); err == nil || !strings.Contains(err.Error(), "chiave diversa") {
		t.Errorf("chiave di rilascio: %v", err)
	}
	bad := func(name, want string, mod func(c *ffwTest), after func(b []byte) []byte) {
		t.Helper()
		c := ffwTestBase()
		if mod != nil {
			mod(c)
		}
		file, pub := c.make(t)
		if after != nil {
			file = after(file)
		}
		if _, err := ffwParse(file, pub); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v (atteso «%s»)", name, err, want)
		}
	}
	// 4.63: senza firma = firmware derivato, accettato con l'avviso (stessi controlli)
	{
		c := ffwTestBase()
		c.noSig = true
		file, pub := c.make(t)
		f, err := ffwParse(file, pub)
		if err != nil || !f.Unsigned {
			t.Errorf("file senza firma: %v", err)
		}
	}
	bad("commento della firma cambiato", "firma non corrisponde", func(c *ffwTest) { c.spoilTC = true }, nil)
	bad("un byte del manifesto cambiato", "firma non corrisponde", func(c *ffwTest) { c.spoilM = true }, nil)
	bad("archivio rovinato", "non valido", nil, func(b []byte) []byte {
		i := bytes.Index(b, []byte{1, 2, 3, 4, 1, 2, 3, 4})
		b[i] = 9
		return b
	})
	bad("impronta del firmware diversa", "impronta", func(c *ffwTest) {
		c.edit = func(m map[string]interface{}) {
			m["files"].([]interface{})[0].(map[string]interface{})["sha256"] = strings.Repeat("0", 64)
		}
	}, nil)
	bad("altro modello", "altra radio", func(c *ffwTest) { c.edit = func(m map[string]interface{}) { m["model"] = "RT-880" } }, nil)
	bad("altra disposizione", "disposizione", func(c *ffwTest) { c.edit = func(m map[string]interface{}) { m["layout"] = 4 } }, nil)
	bad("formato più nuovo", "più nuovo", func(c *ffwTest) { c.edit = func(m map[string]interface{}) { m["format"] = "ferrite-update-2" } }, nil)
	bad("file non elencato", "non valido", func(c *ffwTest) { c.extra = map[string][]byte{"spi/intruso.bin": {1}} }, nil)
	bad("parte di un'altra compilazione", "non valido", func(c *ffwTest) { c.parts[1].Data = ffwTestPart("FLGO", "zzz9999", []byte{1, 2, 3}) }, nil)
	bad("parte oltre il suo massimo", "più dei", func(c *ffwTest) { c.maxes["logo.bin"] = 100 }, nil)
	// zone vietate o fuori dalle zone ammesse, anche con la firma valida
	for _, z := range []struct {
		addr, max int
		want      string
	}{
		{0x00F000, 0x1000, "non si scrive mai"}, {0x00E000, 0x8000, "non si scrive mai"}, {0x000000, 0x1000, "non si scrive mai"},
		{0x300000, 0x8000, "non si scrive mai"}, {0x2FC000, 0x8000, "non si scrive mai"}, {0x010000, 0x8000, "fuori dalle zone"},
		{0x09F000, 0x8000, "fuori dalle zone"}, {0x090100, 0x8000, "settore"},
	} {
		z := z
		bad("zona", z.want, func(c *ffwTest) { c.parts[1].Addr = z.addr; c.maxes["logo.bin"] = z.max }, nil)
	}
	// la tabella delle compagnie aeree ha la sua intestazione
	rows := bytes.Repeat([]byte{3}, 40)
	tab := append(make([]byte, 16), rows...)
	copy(tab, "FAIR")
	binary.LittleEndian.PutUint16(tab[4:], 1)
	binary.LittleEndian.PutUint16(tab[6:], 2)
	binary.LittleEndian.PutUint32(tab[8:], crc32.ChecksumIEEE(rows))
	c = ffwTestBase()
	c.parts = append(c.parts, ffwPart{"airlines.bin", 0x0C0000, tab})
	file, pub = c.make(t)
	if _, err := ffwParse(file, pub); err != nil {
		t.Errorf("tabella delle compagnie aeree: %v", err)
	}
	bad("tabella con l'intestazione di una parte", "non valido", func(c *ffwTest) {
		c.parts = append(c.parts, ffwPart{"airlines.bin", 0x0C0000, ffwTestPart("FAIR", c.build, rows)})
	}, nil)
}

// l'archivio .ffw nella finestra del firmware: si offre solo firmware.btf, con gli avvisi
func TestFfwExpander451(t *testing.T) {
	c := ffwTestBase()
	file, _ := c.make(t)
	e := newExpander("ferrite-0.9.0.ffw", "ferrite-0.9.0.ffw", file)
	if err := e.run(); err == nil || !strings.Contains(err.Error(), "chiave diversa") {
		t.Fatalf("file firmato con un'altra chiave accettato: %v", err)
	}
	info := &fwInfo{}
	ffwDescribe(info, &ffwFile{Version: "0.9.0", Build: "abc1234", Parts: c.parts})
	if !info.Typed || !info.Warnings || len(info.Checks) != 4 || info.FfwParts != 2 {
		t.Fatalf("avvisi: %+v", info)
	}
}

// ---------------------------------------------------------------- parti di Ferrite

func ferPartsRun(t *testing.T, e *ferEmu, f *ffwFile, ctx context.Context) (bool, error) {
	t.Helper()
	old := openPortFunc
	defer func() { openPortFunc = old }()
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	wr := false
	err := ferWriteParts(ctx, "EMU", f, func() { wr = true }, noProg)
	return wr, err
}

func TestFerriteParts451(t *testing.T) {
	c := ffwTestBase()
	f := &ffwFile{Version: "0.9.0", Build: c.build, BTF: c.btf, Parts: c.parts}
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, eraseBusy: 3}
	wr, err := ferPartsRun(t, e, f, context.Background())
	if err != nil || !wr {
		t.Fatal(err)
	}
	for _, p := range f.Parts {
		if !bytes.Equal(e.chip[p.Addr:p.Addr+len(p.Data)], p.Data) {
			t.Fatalf("%s: la memoria della radio è diversa", p.Name)
		}
	}
	if e.stamps != 1 || e.layFnd != 3 || len(e.refused) != 0 || len(e.parts) != 2 || e.parts[1] != [2]byte{2, 2} {
		t.Fatalf("segni %d, dati in %d, rifiuti %v, avvisi %v", e.stamps, e.layFnd, e.refused, e.parts)
	}
	// niente fuori dalle due zone delle parti (a parte il segno di migrazione, cancellato dal segno finale)
	for i, b := range e.chip {
		in := (i >= 0x090000 && i < 0x0A0000) || (i >= 0x240000 && i < 0x248000)
		if !in && b != 0xFF {
			t.Fatalf("byte scritto fuori dalle parti: 0x%06X", i)
		}
	}
	// i 300 byte a FF del logo non sono stati programmati: comandi di programmazione = pezzi non vuoti
	want := 0
	for _, p := range f.Parts {
		for off := 0; off < len(p.Data); off += 64 {
			ch := p.Data[off:min(off+64, len(p.Data))]
			if bytes.Count(ch, []byte{0xFF}) != len(ch) {
				want++
			}
		}
	}
	if e.programs != want {
		t.Errorf("comandi di programmazione %d, attesi %d", e.programs, want)
	}
}

func TestFerritePartsRefusals451(t *testing.T) {
	oldW, oldR := ferStartWait, ferStartRetry
	ferStartWait, ferStartRetry = 400*time.Millisecond, 100*time.Millisecond
	defer func() { ferStartWait, ferStartRetry = oldW, oldR }()
	oldB := ferRawBusy
	ferRawBusy = 600 * time.Millisecond
	defer func() { ferRawBusy = oldB }()
	c := ffwTestBase()
	f := &ffwFile{Version: "0.9.0", Build: c.build, BTF: c.btf, Parts: c.parts}
	// la radio ha i dati in un'altra disposizione: niente scritto
	e := &ferEmu{chans: map[int][]byte{}, proto: 1, layOwn: 3, layFnd: 2}
	wr, err := ferPartsRun(t, e, f, context.Background())
	if err == nil || wr || e.chip != nil && e.programs != 0 {
		t.Fatalf("disposizione diversa: %v", err)
	}
	// una parte diretta alla taratura (file costruito a mano, senza passare da ffwParse): rifiutata prima di aprire la porta
	evil := &ffwFile{Parts: []ffwPart{{"x.bin", 0x00F000, []byte{1, 2, 3}}}}
	e = &ferEmu{chans: map[int][]byte{}, proto: 1}
	if wr, err := ferPartsRun(t, e, evil, context.Background()); err == nil || wr || len(e.log) != 0 {
		t.Fatalf("parte sulla taratura: %v, richieste % X", err, e.log)
	}
	// la radio simulata rifiuta da sola taratura e zona dell'aggiornamento
	e = &ferEmu{chans: map[int][]byte{}, proto: 1, layOwn: 3, layFnd: 3}
	for _, a := range []uint32{0x00F000, 0x00FFC0, 0x300000, 0x3FF000} {
		p := make([]byte, 5)
		binary.LittleEndian.PutUint32(p[1:], a)
		if st, _, _ := e.raw(0x62, p); st != 4 {
			t.Errorf("cancellazione a 0x%06X accettata dalla radio simulata", a)
		}
		p[0] = 1
		if st, _, _ := e.raw(0x62, append(p, 0)); st != 4 {
			t.Errorf("programmazione a 0x%06X accettata dalla radio simulata", a)
		}
	}
	// un byte arriva sbagliato nella memoria: il CRC riletto lo scopre, nessun segno finale
	e = &ferEmu{chans: map[int][]byte{}, proto: 1, spoilProgram: 7}
	if _, err = ferPartsRun(t, e, f, context.Background()); err == nil || !strings.Contains(err.Error(), "verifica") || e.stamps != 0 {
		t.Fatalf("byte sbagliato nella memoria: %v, segni %d", err, e.stamps)
	}
	// la radio smette di rispondere a metà: errore, nessun segno finale; poi si ripete e si completa
	e = &ferEmu{chans: map[int][]byte{}, proto: 1, dropProgram: 5}
	old := ferReplyWaitTest(300 * time.Millisecond)
	_, err = ferPartsRun(t, e, f, context.Background())
	old()
	if err == nil || e.stamps != 0 || e.layFnd != ferLayoutMoving {
		t.Fatalf("interruzione a metà: %v, segni %d, dati in %d", err, e.stamps, e.layFnd)
	}
	e.dropProgram = 0
	if _, err = ferPartsRun(t, e, f, context.Background()); err != nil || e.stamps != 1 || e.layFnd != 3 {
		t.Fatalf("ripetizione dopo l'interruzione: %v, segni %d", err, e.stamps)
	}
	for _, p := range f.Parts {
		if !bytes.Equal(e.chip[p.Addr:p.Addr+len(p.Data)], p.Data) {
			t.Fatalf("%s: dopo la ripetizione la memoria è diversa", p.Name)
		}
	}
}
