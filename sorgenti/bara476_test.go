//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// baraTestPack: firmware finto di BARA (chiave a zero, segni dell'autore) e il
// suo file della lingua
func baraTestPack(n int, lang byte) (btf, ext []byte) {
	btf = fakeBJ9000(300000)
	for i := 0x400; i < 0x800; i++ {
		btf[i] = 0
	}
	copy(btf[5000:], "hello radio \x00 brand=\x00rf.jeyp.net")
	btf = append(btf, bytes.Repeat([]byte{0xFF}, 700)...) // riempimento finale, come nei file veri
	build, _ := baraBuildOf(btf)
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i*7 + i>>8)
	}
	copy(data[1000:], bytes.Repeat([]byte{0xFF}, 600)) // righe vuote: non si scrivono
	le := binary.LittleEndian
	h := []byte("BEXT")
	h = le.AppendUint16(h, 1)
	h = append(h, lang, 0)
	h = le.AppendUint32(h, baraExtDataAt)
	h = le.AppendUint32(h, uint32(n))
	h = le.AppendUint32(h, crc32.ChecksumIEEE(data))
	h = le.AppendUint32(h, build)
	h = le.AppendUint32(h, 0xFFFFFFFF)
	h = le.AppendUint32(h, crc32.ChecksumIEEE(h))
	ext = append(append(h, bytes.Repeat([]byte{0xFF}, baraExtSector-len(h))...), data...)
	return btf, ext
}

// pacchetti del collegamento: CRC-16/CCITT-FALSE, COBS, andata e ritorno
func TestBaraCollegamento476(t *testing.T) {
	if c := baraCRC16([]byte("123456789")); c != 0x29B1 {
		t.Fatalf("CRC-16 = %04X", c)
	}
	for _, c := range []struct{ in, out string }{
		{"00", "0101"}, {"0000", "010101"}, {"11220033", "0311220233"}, {"11223344", "0511223344"}, {"11000000", "0211010101"},
	} {
		in, _ := hex.DecodeString(c.in)
		if got := hex.EncodeToString(baraCobsEnc(in)); got != c.out {
			t.Errorf("COBS di %s = %s, atteso %s", c.in, got, c.out)
		}
	}
	for _, n := range []int{0, 1, 253, 254, 255, 256, 600} {
		in := make([]byte, n)
		for i := range in {
			in[i] = byte(i%7) * byte(i%3)
		}
		enc := baraCobsEnc(in)
		if bytes.IndexByte(enc, 0) >= 0 {
			t.Fatalf("%d byte: zero nel pacchetto", n)
		}
		if out, ok := baraCobsDec(enc); !ok || !bytes.Equal(out, in) {
			t.Fatalf("%d byte: andata e ritorno diversa", n)
		}
	}
	f := baraFrame(0, 3, []byte{baraExtStatusReq})
	if f[len(f)-1] != 0 {
		t.Fatal("pacchetto senza lo zero finale")
	}
	ch, p, ok := baraUnframe(f[:len(f)-1])
	if !ok || ch != 0 || !bytes.Equal(p, []byte{baraExtStatusReq}) {
		t.Fatalf("pacchetto riletto: %v %d % X", ok, ch, p)
	}
	f[2] ^= 0x10
	if _, _, ok := baraUnframe(f[:len(f)-1]); ok {
		t.Error("pacchetto guasto accettato")
	}
}

// file della lingua: controlli della testata e dei dati; file veri dell'autore
// con IU0VYT_BARA_VERI=<cartella>
func TestBaraFileLingua476(t *testing.T) {
	btf, ext := baraTestPack(5000, 4)
	p, err := baraPackParse(ext)
	if err != nil || p.Lang != 4 || len(p.Data) != 5000 {
		t.Fatalf("file buono: %v %+v", err, p)
	}
	if b, ok := baraBuildOf(btf); !ok || b != p.Build {
		t.Fatalf("identificativo del firmware %08X, nel file %08X", b, p.Build)
	}
	for name, mod := range map[string]func(b []byte) []byte{
		"corto":          func(b []byte) []byte { return b[:1000] },
		"sigla":          func(b []byte) []byte { b[0] = 'X'; return b },
		"testata":        func(b []byte) []byte { b[6] ^= 1; return b },
		"dati":           func(b []byte) []byte { b[baraExtSector+50] ^= 1; return b },
		"coda":           func(b []byte) []byte { return append(b, 0, 0, 0, 0) },
		"settore sporco": func(b []byte) []byte { b[100] = 0; return b },
	} {
		if _, err := baraPackParse(mod(append([]byte{}, ext...))); err != errBaraPackBad {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, ok := baraBuildOf(fakeBJ9000(300000)); ok {
		t.Error("un firmware che non è BARA ha un identificativo")
	}
	dir := os.Getenv("IU0VYT_BARA_VERI")
	if dir == "" {
		t.Log("file veri non provati (IU0VYT_BARA_VERI)")
		return
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*.ext.bin"))
	if len(names) == 0 {
		t.Fatal("nessun file .ext.bin nella cartella")
	}
	for _, n := range names {
		raw, _ := os.ReadFile(n)
		p, err := baraPackParse(raw)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(n), err)
			continue
		}
		b, _ := os.ReadFile(strings.TrimSuffix(n, ".ext.bin") + ".btf")
		if build, ok := baraBuildOf(b); !ok || build != p.Build {
			t.Errorf("%s: firmware %08X, file della lingua %08X", filepath.Base(n), build, p.Build)
		}
		t.Logf("%s: lingua %d, %d byte, firmware %08X", filepath.Base(n), p.Lang, len(p.Data), p.Build)
	}
}

const baraSumsTest = `f11913ce52e3e75d7ed8cc9214e1e675ef7683a54cc07bbd65c121c4e4c921b9 *BARA-App-2.2.3-Linux-x86_64.tar.gz
99e06614e6024bfbac61cc71e7d0bdd33ae04de740cdc5ff557d216619aeb346 *BARA-App-2.2.3-Windows.zip
e01f7be7b845f8cf660f6799ac8b2a839df947a3cd2457be9f743fb241470afd *rt950-bara-2.2.7-en.btf
bbb12b9d0c0ac4212260b8df1c3bcae939a08fdba8be12dfe5f8f1beaeead3e5 *rt950-bara-2.2.7-en.ext.bin
6d3f1e4343d4c495143984dea43998154665103a4c4050ddddb9e5b7a902a6e6 *rt950-bara-2.2.7-it.btf
3aa5d64ccf09e24b60d837f17275e43fc64dc366fa53571f084f3883d2af5441 *rt950-bara-2.2.7-it.ext.bin
7db5933d8e14a98c332fff160e9e8a877af90851c1c79d2eb97b37fee860bff1  rt950-bara-2.2.7-ja.btf
6b989a038c51a0a237f183216c01d07ee790fd37ca6f9d7a49db5b264f65c20f *rt950-bara-2.2.7-xx.btf
6b989a038c51a0a237f183216c01d07ee790fd37ca6f9d7a49db5b264f65c20f *../rt950-bara-2.2.7-zh.btf
6b989a038c51a0a237f183216c01d07ee790fd37ca6f9d7a49db5b264f65c20f *rt950-bara-2.2.6-es.btf
`

// elenco delle impronte: lingue, versione, nomi che non sono file della versione
func TestBaraElenco476(t *testing.T) {
	rel, err := baraParseSums(baraSumsTest)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range rel.Langs {
		got = append(got, fmt.Sprintf("%s=%s/%v", l.Code, l.Name, l.Pack))
	}
	want := "en=English/true it=Italiano/true ja=日本語/false xx=XX/false"
	if rel.Version != "2.2.7" || strings.Join(got, " ") != want {
		t.Fatalf("versione %q, lingue %q", rel.Version, strings.Join(got, " "))
	}
	if _, err := baraParseSums("niente di utile\n"); err != errBaraRel {
		t.Errorf("elenco vuoto: %v", err)
	}
}

// scrittura dei testi nella radio simulata: tutto il giro e i rifiuti
func TestBaraLingua476(t *testing.T) {
	m, f, radio := baraTestRadio(t)
	btf, ext := baraTestPack(5000, 4)
	pack, err := baraPackParse(ext)
	if err != nil {
		t.Fatal(err)
	}
	build, _ := baraBuildOf(btf)
	nop := func(int, int, string) {}
	find := func(p *baraPack) func(uint32, uint32) *baraPack {
		return func(b, n uint32) *baraPack {
			if p != nil && p.Build == b && p.Length == n {
				return p
			}
			return nil
		}
	}
	radioWith := func(x *baraEmuExt) *baraEmu {
		e := f.emu(m, radio).(*baraEmu)
		e.ext = x
		return e
	}
	// 1) radio senza testi: scrittura, poi «già presente»
	x := newBaraEmuExt(build, 5000, 4)
	e := radioWith(x)
	emuRun(e, func() {
		started := 0
		how, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, func() { started++ }, nop)
		if err != nil || how != baraPackWritten || started != 1 {
			t.Fatalf("scrittura: %v, esito %d, avvii %d", err, how, started)
		}
		if !bytes.Equal(x.flash[:baraExtHdrLen], pack.Header) || !bytes.Equal(x.flash[baraExtSector:baraExtSector+5000], pack.Data) {
			t.Fatal("la memoria della radio non contiene il file della lingua")
		}
		if x.state() != baraStValid || x.open || x.ends != 1 || x.hello != "IU0VYT Flash" {
			t.Fatalf("stato %d, aperta %v, chiusure %d, saluto %q", x.state(), x.open, x.ends, x.hello)
		}
		if x.erases != 3 || x.writes >= 21 { // 5000 byte = 3 settori; 21 righe, due tutte FF
			t.Errorf("cancellazioni %d, righe scritte %d", x.erases, x.writes)
		}
		for i := baraExtSector + 5000; i < len(x.flash); i++ {
			if x.flash[i] != 0xFF {
				t.Fatalf("byte scritto fuori dai dati a %d", i)
			}
		}
		how, err = baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop)
		if err != nil || how != baraPackAlready || x.begins != 1 {
			t.Fatalf("seconda volta: %v, esito %d, aperture %d", err, how, x.begins)
		}
		// dopo il collegamento la console di testo risponde ancora
		if err := f.quick(context.Background(), m, "COMx"); err != nil {
			t.Errorf("console dopo il collegamento: %v", err)
		}
	})
	// 2) rifiuti che non scrivono niente
	for name, c := range map[string]struct {
		set  func(x *baraEmuExt)
		pack *baraPack
		want error
		beg  int
	}{
		"batteria":        {func(x *baraEmuExt) { x.lowBatt = true }, pack, errBaraPackSupply, 1},
		"trasmissione":    {func(x *baraEmuExt) { x.tx = true }, pack, errBaraPackTx, 1},
		"altra versione":  {func(x *baraEmuExt) { x.ownID++ }, pack, errBaraPackBuild, 0},
		"altra lunghezza": {func(x *baraEmuExt) { x.expected = 5004 }, pack, errBaraPackBuild, 0},
		"nessun file":     {func(x *baraEmuExt) {}, nil, errBaraPackBuild, 0},
	} {
		x := newBaraEmuExt(build, 5000, 4)
		c.set(x)
		emuRun(radioWith(x), func() {
			_, err := baraPackInstall(context.Background(), "COMx", find(c.pack), 0, nil, nop)
			if err != c.want || x.begins != c.beg || x.erases != 0 || x.writes != 0 {
				t.Errorf("%s: %v, aperture %d, cancellazioni %d, scritture %d", name, err, x.begins, x.erases, x.writes)
			}
		})
	}
	// 3) firmware che non ne ha bisogno; firmware senza il collegamento
	x = newBaraEmuExt(build, 0, 0)
	x.needed = false
	emuRun(radioWith(x), func() {
		if how, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop); err != nil || how != baraPackNoNeed || x.begins != 0 {
			t.Errorf("non serve: %v, esito %d", err, how)
		}
	})
	emuRun(radioWith(nil), func() {
		if _, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop); err != errBaraPackOld {
			t.Errorf("BARA senza il collegamento: %v", err)
		}
	})
	// 4) una risposta persa a metà: si ricomincia dall'apertura e si arriva in fondo
	x = newBaraEmuExt(build, 5000, 4)
	x.dropAck = 5
	emuRun(radioWith(x), func() {
		how, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop)
		if err != nil || how != baraPackWritten || x.begins != 2 || x.state() != baraStValid {
			t.Fatalf("ripresa: %v, esito %d, aperture %d, stato %d", err, how, x.begins, x.state())
		}
	})
	// 5) testi vecchi di un'altra versione nella radio: vengono sostituiti
	x = newBaraEmuExt(build, 5000, 4)
	_, oldExt := baraTestPack(5000, 1)
	copy(x.flash, oldExt)
	binary.LittleEndian.PutUint32(x.flash[20:], build+1)
	emuRun(radioWith(x), func() {
		if how, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop); err != nil || how != baraPackWritten || x.state() != baraStValid {
			t.Fatalf("sostituzione: %v, esito %d, stato %d", err, how, x.state())
		}
	})
	// 5 bis) testi validi per questo firmware ma diversi da quelli del file (stessa
	// lunghezza, altro contenuto): non vale «già presenti», si riscrivono
	x = newBaraEmuExt(build, 5000, 4)
	other := append([]byte{}, ext...)
	other[baraExtSector+10] ^= 0x55
	binary.LittleEndian.PutUint32(other[16:], crc32.ChecksumIEEE(other[baraExtSector:]))
	binary.LittleEndian.PutUint32(other[28:], crc32.ChecksumIEEE(other[:28]))
	copy(x.flash, other)
	if x.state() != baraStValid {
		t.Fatal("preparazione: i testi vecchi dovevano risultare validi")
	}
	emuRun(radioWith(x), func() {
		how, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop)
		if err != nil || how != baraPackWritten || x.begins != 1 || !bytes.Equal(x.flash[baraExtSector:baraExtSector+5000], pack.Data) {
			t.Fatalf("testi diversi: %v, esito %d, aperture %d", err, how, x.begins)
		}
	})
	// 6) radio che non è BARA: nessun collegamento
	baraEmuBrand = "ALTRO"
	defer func() { baraEmuBrand = "BARA" }()
	x = newBaraEmuExt(build, 5000, 4)
	emuRun(radioWith(x), func() {
		if _, err := baraPackInstall(context.Background(), "COMx", find(pack), 0, nil, nop); err == nil || x.hello != "" {
			t.Errorf("radio non BARA: %v, saluto %q", err, x.hello)
		}
	})
}

// dalla finestra: elenco delle lingue, scaricamento controllato con le impronte
// dell'autore, firmware pronto al passo 1, testi scritti nella radio
func TestBaraLinguaAPI476(t *testing.T) {
	btf, ext := baraTestPack(5000, 4)
	_, extEs := baraTestPack(5000, 1)
	files := map[string][]byte{"rt950-bara-9.9.9-it.btf": btf, "rt950-bara-9.9.9-it.ext.bin": ext,
		"rt950-bara-9.9.9-es.btf": btf, "rt950-bara-9.9.9-es.ext.bin": extEs, "rt950-bara-9.9.9-en.btf": btf}
	sums := ""
	for n, b := range files {
		sums += hex.EncodeToString(sha(b)) + " *" + n + "\n"
	}
	files["rt950-bara-9.9.9-es.ext.bin"] = append([]byte{}, extEs[:len(extEs)-1]...) // file diverso dall'impronta
	asked := []string{}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := strings.TrimPrefix(r.URL.Path, "/")
		asked = append(asked, n)
		if n == "SHA256SUMS" { // il nome vero nella pagina dell'autore
			w.Write([]byte(sums))
		} else if b, ok := files[n]; ok {
			w.Write(b)
		} else {
			http.NotFound(w, r)
		}
	}))
	defer web.Close()
	oldBase, oldWait := baraRelBase, baraPackWait
	baraRelBase, baraPackWait = web.URL+"/", 3*time.Second
	defer func() { baraRelBase, baraPackWait = oldBase, oldWait }()

	c := newAPIClient(t)
	if _, err := c.call("fw/bara/pack", map[string]interface{}{"port": "COM7"}); err == nil || !strings.Contains(err.Error(), errBaraPackNone.Error()) {
		t.Fatalf("senza lingua scelta: %v", err)
	}
	r := c.must("fw/bara/langs", map[string]interface{}{})
	if r["version"] != "9.9.9" || len(r["langs"].([]interface{})) != 3 {
		t.Fatalf("elenco: %v", r)
	}
	if _, err := c.call("fw/bara/get", map[string]interface{}{"lang": "es"}); err == nil || !strings.Contains(err.Error(), errBaraSum.Error()) {
		t.Fatalf("file diverso dall'impronta: %v", err)
	}
	if _, err := c.call("fw/bara/get", map[string]interface{}{"lang": "../x"}); err == nil {
		t.Fatal("lingua inventata accettata")
	}
	r = c.must("fw/bara/get", map[string]interface{}{"lang": "it"})
	fw, _ := r["fw"].(map[string]interface{})
	info, _ := fw["firmware"].(map[string]interface{})
	if r["pack"] != true || r["name"] != "Italiano" || info == nil || info["flavor"] != "bara" || info["valid"] != true {
		t.Fatalf("lingua scaricata: %v", r)
	}
	dir := c.app.baraDir()
	for _, n := range []string{"rt950-bara-9.9.9-it.btf", "rt950-bara-9.9.9-it.ext.bin"} {
		if b, err := os.ReadFile(filepath.Join(dir, n)); err != nil || !bytes.Equal(b, files[n]) {
			t.Fatalf("%s non salvato: %v", n, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "rt950-bara-9.9.9-es.ext.bin")); err == nil {
		t.Error("il file rifiutato è stato salvato")
	}
	for _, n := range asked {
		if n != "SHA256SUMS" && files[n] == nil {
			t.Errorf("richiesta inattesa: %q", n)
		}
	}
	// scrittura nella radio accesa con BARA (che riparte dopo un po')
	m, f, radio := baraTestRadio(t)
	build, _ := baraBuildOf(btf)
	x := newBaraEmuExt(build, 5000, 4)
	e := f.emu(m, radio).(*baraEmu)
	e.ext = x
	emuRun(e, func() {
		c.must("fw/bara/pack", map[string]interface{}{"port": "COM7", "wait": true})
		st, _ := c.wait("")
		res, _ := st["result"].(map[string]interface{})
		if st["state"] != "done" || res["baraPack"] != true || res["already"] != false || x.state() != baraStValid {
			t.Fatalf("lavoro: %v", st)
		}
		// senza lingua scelta in questa finestra: si usa il file già scaricato
		c.app.fw.baraPack = nil
		c.must("fw/bara/pack", map[string]interface{}{"port": "COM7"})
		st, _ = c.wait("")
		res, _ = st["result"].(map[string]interface{})
		if st["state"] != "done" || res["already"] != true {
			t.Fatalf("file già scaricato: %v", st)
		}
	})
}
