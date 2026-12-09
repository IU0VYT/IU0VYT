//go:build !windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 4.59: Yaesu FT-70D riallineata a ft70.py del dicembre 2026. Quello che il
// confronto generale con CHIRP non copre (canali digitali, toni incrociati,
// AM, tipi di squelch conservati, banchi) si scrive qui con il programma e si
// rilegge con CHIRP, e viceversa.
func ft70Py(t *testing.T, script string, args ...string) string {
	t.Helper()
	dir := os.Getenv("CHIRP_DIR")
	cmd := exec.Command("python3", append([]string{"-c", "import sys, builtins\nbuiltins._ = lambda s: s\nsys.path.insert(0, sys.argv[1])\nfrom chirp.drivers import ft70\nfrom chirp import chirp_common\n" + script, dir}, args...)...)
	var eb bytes.Buffer
	cmd.Stderr = &eb
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("python: %v\n%s", err, eb.String())
	}
	return strings.TrimSpace(string(out))
}

func TestFT70Chirp459(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostata")
	}
	m := genByID["ys-ft70d"]
	f := m.Fam.(ysf70Fam)
	img, err := os.ReadFile(filepath.Join(dir, "tests", "images", "Yaesu_FT-70D.img"))
	if err != nil {
		t.Fatal(err)
	}
	img = img[:m.Opt.(*ysfOpt).clone.size]
	set := func(i int, c *Chan) {
		t.Helper()
		if err := f.Set(m, img, i, c); err != nil {
			t.Fatalf("canale %d: %v", i+1, err)
		}
	}
	chans := map[int]*Chan{
		10: {Rx: 145500000, Tx: 145500000, Dig: true, Scan: true, Name: "DIGI"},
		11: {Rx: 145600000, Tx: 145000000, TxTone: "88.5", RxTone: "D023N", Narrow: true, Scan: true, Name: "CROSS1"},
		12: {Rx: 433500000, Tx: 433500000, TxTone: "D071N", Scan: true, Name: "CROSS2"},
		13: {Rx: 433525000, Tx: 433525000, TxTone: "D132N", RxTone: "100.0", Name: "CROSS3"},
		14: {Rx: 118100000, Tx: 118100000, Scan: true, Name: "TWR"},
		15: {Rx: 430025000, Tx: 431625000, TxTone: "71.9", Power: m.Powers[2].Sem, Scan: true, Name: "RU1"},
	}
	for i, c := range chans {
		set(i, c)
	}
	// riletti dal programma: uguali
	for i, c := range chans {
		g := f.Get(m, img, i)
		if g == nil || g.Rx != c.Rx || g.Tx != c.Tx || g.TxTone != c.TxTone || g.RxTone != c.RxTone || g.Dig != c.Dig || g.Narrow != c.Narrow || g.Scan != c.Scan || g.Name != c.Name {
			t.Errorf("canale %d riletto diverso: %+v (atteso %+v)", i+1, g, c)
		}
	}
	// scrivere due volte lo stesso canale non cambia niente
	before := append([]byte{}, img...)
	for i, c := range chans {
		set(i, c)
	}
	if !bytes.Equal(before, img) {
		t.Error("la seconda scrittura degli stessi canali ha cambiato la memoria")
	}
	p := filepath.Join(t.TempDir(), "a.img")
	if err := os.WriteFile(p, img, 0o644); err != nil {
		t.Fatal(err)
	}
	// riletti da CHIRP; poi CHIRP mette due canali nel banco 4, un canale in
	// TSQL-R e uno in AMS con il modo VW
	got := ft70Py(t, `
r = ft70.FT70Radio(sys.argv[2])
for n in (11, 12, 13, 14, 15, 16):
    x = r.get_memory(n)
    print(n, x.freq, x.duplex, x.offset, x.mode, x.tmode, x.cross_mode if x.tmode == "Cross" else "-", x.rtone, x.dtcs, x.skip or "-", x.name, x.power)
bm = r.get_bank_model()
b = bm.get_mappings()[3]
bm.add_memory_to_mapping(r.get_memory(12), b)
bm.add_memory_to_mapping(r.get_memory(16), b)
x = r.get_memory(16)
x.tmode = "TSQL-R"
r.set_memory(x)
x = r.get_memory(11)
x.extra["ysf_ams"].value = True
x.extra["ysf_vw"].value = True
r.set_memory(x)
r.save_mmap(sys.argv[3])
`, p, p+".2")
	want := strings.Join([]string{
		"11 145500000  600000 DN  - 88.5 23 - DIGI Hi",
		"12 145600000 - 600000 NFM Cross Tone->DTCS 88.5 23 - CROSS1 Hi",
		"13 433500000  600000 FM Cross DTCS-> 88.5 71 - CROSS2 Hi",
		"14 433525000  600000 FM Cross DTCS->Tone 100.0 132 S CROSS3 Hi",
		"15 118100000  600000 AM  - 88.5 23 - TWR Hi",
		"16 430025000 + 1600000 FM Tone - 71.9 23 - RU1 Low",
	}, "\n")
	norm := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " | ")), " ") }
	if norm(got) != norm(want) {
		t.Errorf("CHIRP legge:\n%s\natteso:\n%s", got, want)
	}
	img2, err := os.ReadFile(p + ".2")
	if err != nil {
		t.Fatal(err)
	}
	img = img2[:len(img)]
	// TSQL-R: il programma non lo rappresenta; riscrivendo il canale senza toni resta
	if g := f.Get(m, img, 15); g == nil || g.TxTone != "" || g.RxTone != "" {
		t.Fatalf("canale in TSQL-R: %+v", g)
	}
	c15 := *f.Get(m, img, 15)
	set(15, &c15)
	// AMS + VW: canale digitale; riscritto resta AMS e VW; reso analogico resta AMS
	if g := f.Get(m, img, 10); g == nil || !g.Dig {
		t.Fatalf("canale AMS / VW: %+v", g)
	}
	c10 := *f.Get(m, img, 10)
	set(10, &c10)
	// banco 4: tolto il canale 12 (cancellato), resta il 16
	set(11, nil)
	if f.Get(m, img, 11) != nil {
		t.Fatal("canale 12 non cancellato")
	}
	out := append([]byte{}, img...)
	f.ft70FixBanks(m, out)
	if err := os.WriteFile(p+".3", out, 0o644); err != nil {
		t.Fatal(err)
	}
	got = ft70Py(t, `
r = ft70.FT70Radio(sys.argv[2])
x = r.get_memory(16)
print(x.tmode, x.rtone)
x = r.get_memory(11)
print(x.mode, bool(x.extra["ysf_ams"].value), bool(x.extra["ysf_vw"].value))
bm = r.get_bank_model()
b = bm.get_mappings()[3]
print(sorted(m.number for m in bm.get_mapping_memories(b)))
print(int(r._memobj.bank_used[3].in_use), int(r._memobj.vfo_a_bank.bank), int(r._memobj.vfo_a_bank.offset))
print(r.get_memory(12).empty)
`, p+".3")
	if want := "TSQL-R 71.9 | DN True True | [16] | 2 3 2 | True"; norm(got) != want {
		t.Errorf("dopo le modifiche CHIRP legge: %s (atteso %s)", norm(got), want)
	}
	// canale digitale reso analogico: AMS resta, il modo in uso diventa FM
	c10.Dig = false
	set(10, &c10)
	r := f.rec(m, 10)
	if r.F("digmode").Int(img) != ft70AMS || r.F("ams_mode").Int(img) != ft70CurFM {
		t.Errorf("AMS non conservato: digmode %d, ams_mode %d", r.F("digmode").Int(img), r.F("ams_mode").Int(img))
	}
}
