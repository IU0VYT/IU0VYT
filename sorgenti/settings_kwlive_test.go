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
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var kwlSetModels = []string{"kw-thf6", "kw-thf7", "kw-thg71", "kw-thd7", "kw-thd7g", "kw-tmd700"}

func kwlSetPort(t *testing.T, e *kwlEmu) {
	old := openPortFunc
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		go e.serve(b)
		return a, nil
	}
	t.Cleanup(func() { openPortFunc = old })
}

// kwlRandWire: un valore a caso, valido, come lo darebbe la radio
func kwlRandWire(rnd *rand.Rand, s *kwlSetSpec) string {
	text := func(cs string, max int) string {
		if cs == "" {
			cs = kwlASCII
		}
		n := rnd.Intn(max + 1)
		b := make([]byte, n)
		for i := range b {
			b[i] = cs[rnd.Intn(len(cs))]
		}
		// gli spazi ai bordi non si conservano (la riga viene ripulita)
		return strings.TrimSpace(string(b))
	}
	switch s.Type {
	case "bool":
		return strconv.Itoa(rnd.Intn(2))
	case "list":
		return fmt.Sprintf("%0*d", s.Digits, rnd.Intn(len(s.Options)))
	case "map":
		return s.Wire[rnd.Intn(len(s.Wire))]
	case "int":
		return fmt.Sprintf("%0*d", s.Digits, s.Min+rnd.Int63n(s.Max-s.Min+1))
	case "str":
		return text(s.Charset, s.MaxLen)
	case "dtmf":
		return kwlDTMFOut.Replace(text(strings.ReplaceAll(s.Charset, " ", ""), s.MaxLen))
	case "pos":
		return fmt.Sprintf("%02d%02d%02d%02d%03d%02d%02d%02d", rnd.Intn(90), rnd.Intn(60), rnd.Intn(100), rnd.Intn(2),
			rnd.Intn(180), rnd.Intn(60), rnd.Intn(100), rnd.Intn(2))
	case "pv":
		lo := s.Min + rnd.Int63n(s.Max-s.Min+1)
		return fmt.Sprintf("%05d,%05d", lo, lo+rnd.Int63n(s.Max-lo+1))
	}
	return ""
}

func kwlRandState(rnd *rand.Rand, m *genModel) map[string]string {
	out := map[string]string{}
	for _, s := range kwlModelSets(m) {
		out[s.Cmd] = kwlRandWire(rnd, s)
	}
	return out
}

// le tabelle: caselle senza sovrapposizioni, chiavi uniche, scelte uniche
func TestKwlSetTabelle(t *testing.T) {
	want := map[string]int{"kw-thf6": 31, "kw-thf7": 31, "kw-thg71": 13, "kw-thd7": 69, "kw-thd7g": 92, "kw-tmd700": 115}
	for _, id := range kwlSetModels {
		m := genByID[id]
		sets := kwlModelSets(m)
		if len(sets) != want[id] {
			t.Errorf("%s: %d voci, attese %d", id, len(sets), want[id])
		}
		if !settingsAvailable(id) {
			t.Errorf("%s: impostazioni non disponibili", id)
		}
		at := 0
		cmds := map[string]bool{}
		for _, s := range sets {
			if s.at != at || s.size < 2 {
				t.Errorf("%s/%s: casella fuori posto", id, s.Cmd)
			}
			at += s.size
			if cmds[s.Cmd] {
				t.Errorf("%s: comando ripetuto %s", id, s.Cmd)
			}
			cmds[s.Cmd] = true
			seen := map[string]bool{}
			for _, o := range s.Options {
				if seen[o] || o != strings.TrimSpace(o) {
					t.Errorf("%s/%s: scelta ripetuta o con spazi %q", id, s.Cmd, o)
				}
				seen[o] = true
			}
			if s.Type == "map" && len(s.Wire) != len(s.Options) {
				t.Errorf("%s/%s: scelte e valori di lunghezza diversa", id, s.Cmd)
			}
			if (s.Type == "list" || s.Type == "int") && s.Digits < 1 {
				t.Errorf("%s/%s: numero di cifre assente", id, s.Cmd)
			}
		}
		if at != kwlSetArea(m) {
			t.Errorf("%s: blocco di %d byte, somma %d", id, kwlSetArea(m), at)
		}
	}
	// le veicolari con i comandi della TH-G71 non hanno queste voci
	for _, id := range []string{"kw-tmg707", "kw-tmv7-vhf", "kw-thk2", "kw-tmd710"} {
		if kwlModelSets(genByID[id]) != nil || kwlFullSize(genByID[id]) != kwlSize(genByID[id]) {
			t.Errorf("%s: non deve avere il blocco delle impostazioni", id)
		}
	}
}

// lettura, modifica di ogni voce, scrittura: la radio riceve solo le voci cambiate
func TestKwlSetGiro(t *testing.T) {
	for _, id := range kwlSetModels {
		id := id
		t.Run(id, func(t *testing.T) {
			m := genByID[id]
			rnd := rand.New(rand.NewSource(int64(len(id)) * 4102))
			for round := 0; round < 4; round++ {
				e := m.Fam.(interface {
					emu(m *genModel, img []byte) genEmu
				}).emu(m, kwlBlank(m)).(*kwlEmu)
				e.sets = kwlRandState(rnd, m)
				e.sm = id == "kw-tmd700" && round%2 == 1
				kwlSetPort(t, e)
				img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
				if err != nil {
					t.Fatal(err)
				}
				if len(img) != kwlFullSize(m) || !m.Fam.Match(m, img) || !bytes.Equal(img, e.image()) {
					t.Fatal("lettura diversa dalla radio")
				}
				if len(e.setLog) != 0 && !strings.HasPrefix(id, "kw-thd7") && id != "kw-tmd700" {
					t.Fatalf("la lettura ha scritto nella radio: %v", e.setLog)
				}
				for _, l := range e.setLog { // solo le due bande accese e rimesse com'erano
					if !strings.HasPrefix(l, "DL ") {
						t.Fatalf("la lettura ha scritto nella radio: %v", e.setLog)
					}
				}
				before := map[string]string{}
				for k, v := range e.sets {
					before[k] = v
				}
				tb := settingsFor(id, img)
				if tb == nil {
					t.Fatal("tabella assente")
				}
				// ogni voce si legge; quelle scrivibili prendono un valore nuovo
				want := append([]byte{}, img...)
				changed := 0
				for i := range tb.Settings {
					d := &tb.Settings[i]
					cur, err := readSetting(d, img)
					if err != nil {
						t.Fatalf("%s: %v", d.Key, err)
					}
					if d.RO {
						if writeSetting(d, want, cur) == nil {
							t.Fatalf("%s: una voce di sola lettura si è lasciata scrivere", d.Key)
						}
						continue
					}
					nv, ok := randSetVal(rnd, d, cur)
					if !ok || strings.HasPrefix(d.Key, "PV ") {
						continue
					}
					if d.Type == "str" && strings.TrimSpace(nv) == "" {
						continue
					}
					if err := writeSetting(d, want, nv); err != nil {
						t.Fatalf("%s = %q: %v", d.Key, nv, err)
					}
					if back, err := readSetting(d, want); err != nil || back != strings.TrimRight(nv, " ") && d.Type == "str" {
						t.Fatalf("%s: scritto %q, riletto %q (%v)", d.Key, nv, back, err)
					}
					changed++
				}
				if changed < len(tb.Settings)/2 {
					t.Fatalf("solo %d voci cambiate su %d", changed, len(tb.Settings))
				}
				e.setLog = nil
				if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(e.image(), want) {
					t.Fatal("impostazioni della radio diverse da quelle scritte")
				}
				// comandi ricevuti: solo voci davvero cambiate, una volta sola
				got := map[string]int{}
				for _, l := range e.setLog {
					cmd := l
					for _, s := range kwlModelSets(m) {
						if strings.HasPrefix(l, s.Cmd+" ") && !s.spaced() || strings.HasPrefix(l, s.Cmd+",") && s.spaced() {
							cmd = s.Cmd
						}
					}
					got[cmd]++
				}
				for _, s := range kwlModelSets(m) {
					diff := before[s.Cmd] != e.sets[s.Cmd]
					if s.Cmd == "DL" {
						continue // può essere accesa e rimessa com'era per le voci di banda
					}
					if diff && got[s.Cmd] != 1 || !diff && got[s.Cmd] != 0 {
						t.Fatalf("%s: cambiata=%v, comandi ricevuti %d", s.Cmd, diff, got[s.Cmd])
					}
					if s.ro && diff {
						t.Fatalf("%s: voce di sola lettura cambiata", s.Cmd)
					}
				}
				// una seconda scrittura non manda nulla
				e.setLog = nil
				if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
					t.Fatal(err)
				}
				for _, l := range e.setLog {
					if !strings.HasPrefix(l, "DL ") {
						t.Fatalf("scrittura ripetuta: %v", e.setLog)
					}
				}
			}
		})
	}
}

// casi particolari: file vecchi, voci rifiutate o assenti, limiti dei VFO
func TestKwlSetCasi(t *testing.T) {
	m := genByID["kw-thd7g"]
	mk := func() *kwlEmu {
		e := kwlFam{}.emu(m, kwlBlank(m)).(*kwlEmu)
		kwlSetPort(t, e)
		return e
	}
	ctx := context.Background()
	// file senza il blocco: si riconosce, si scrive, non tocca le impostazioni
	e := mk()
	old := kwlBlank(m)
	if !m.Fam.Match(m, old) || settingsFor(m.ID, old) != nil {
		t.Fatal("file senza impostazioni non riconosciuto")
	}
	if err := m.Fam.Set(m, old, 3, &Chan{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Fam.Upload(ctx, m, "COM7", old, noProg); err != nil {
		t.Fatal(err)
	}
	if len(e.setLog) != 0 || m.Fam.Get(m, e.image(), 3) == nil {
		t.Fatalf("scrittura del file vecchio: %v", e.setLog)
	}
	// una voce che la radio non ha non compare; le altre sì
	e = mk()
	delete(e.sets, "AIP")
	delete(e.sets, "MP 2")
	img, _, err := m.Fam.Download(ctx, m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	tb := settingsFor(m.ID, img)
	has := func(key string) *setDef {
		for i := range tb.Settings {
			if tb.Settings[i].Key == key {
				return &tb.Settings[i]
			}
		}
		return nil
	}
	if has("AIP") != nil || has("MP 2.latd") != nil || has("APO") == nil || has("MP 1.latd") == nil || has("PV 1.L") == nil {
		t.Fatal("voci mostrate sbagliate")
	}
	// le voci di una banda si leggono con le due bande accese, poi «DL» torna com'era
	if has("ASC 0") == nil || e.sets["DL"] != "0" {
		t.Fatalf("voci di banda: DL=%q", e.sets["DL"])
	}
	// voce rifiutata: errore con il suo nome, le altre vengono scritte
	e.deny = map[string]bool{"APO": true}
	want := append([]byte{}, img...)
	if err := writeSetting(has("APO"), want, has("APO").Options[1]); err != nil {
		t.Fatal(err)
	}
	if err := writeSetting(has("MES"), want, "CIAO"); err != nil {
		t.Fatal(err)
	}
	if err := writeSetting(has("ASC 1"), want, "On"); err != nil {
		t.Fatal(err)
	}
	_, err = m.Fam.Upload(ctx, m, "COM7", want, noProg)
	if err == nil || !strings.Contains(err.Error(), "Automatic Power Off") {
		t.Fatalf("errore atteso, ottenuto %v", err)
	}
	if e.sets["MES"] != "CIAO" || e.sets["APO"] != "0" || e.sets["ASC 1"] != "1,0" || e.sets["DL"] != "0" {
		t.Fatalf("stato dopo il rifiuto: %v %v %v %v", e.sets["MES"], e.sets["APO"], e.sets["ASC 1"], e.sets["DL"])
	}
	// limiti dei VFO: primo oltre il secondo, rifiutato prima di collegarsi
	e = mk()
	img, _, _ = m.Fam.Download(ctx, m, "COM7", noProg)
	tb = settingsFor(m.ID, img)
	want = append([]byte{}, img...)
	if err := writeSetting(has("PV 2.L"), want, "170"); err != nil {
		t.Fatal(err)
	}
	if err := writeSetting(has("PV 2.U"), want, "140"); err != nil {
		t.Fatal(err)
	}
	e.setLog = nil
	if _, err := m.Fam.Upload(ctx, m, "COM7", want, noProg); err == nil || len(e.setLog) != 0 {
		t.Fatalf("limiti a rovescio accettati: %v", err)
	}
	if err := writeSetting(has("PV 2.U"), want, "172"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Fam.Upload(ctx, m, "COM7", want, noProg); err != nil || e.sets["PV 2"] != "00170,00172" {
		t.Fatalf("limiti dei VFO: %v %q", err, e.sets["PV 2"])
	}
	// TM-D700: la velocità della porta si legge soltanto; «CH 1» può rispondere «N»
	m = genByID["kw-tmd700"]
	e = kwlFam{}.emu(m, kwlBlank(m)).(*kwlEmu)
	kwlSetPort(t, e)
	img, _, err = m.Fam.Download(ctx, m, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	tb = settingsFor(m.ID, img)
	if d := has("CP"); d == nil || !d.RO {
		t.Fatal("«CP» deve essere di sola lettura")
	}
	if d := has("OS"); d == nil || writeSetting(d, img, "-600000") != nil {
		t.Fatal("scostamento negativo non accettato")
	} else if v, _ := readSetting(d, img); v != "-600000" {
		t.Fatalf("scostamento riletto %q", v)
	}
	if _, err := m.Fam.Upload(ctx, m, "COM7", img, noProg); err != nil || e.sets["OS"] != "-00600000" {
		t.Fatalf("scostamento: %v %q", err, e.sets["OS"])
	}
}

// confronto con il codice di CHIRP (serve CHIRP_DIR): stessa radio finta, stessi
// valori letti, stesso stato della radio dopo le stesse modifiche
func TestKwlSetChirp(t *testing.T) {
	dir := os.Getenv("CHIRP_DIR")
	if dir == "" {
		t.Skip("CHIRP_DIR non impostata")
	}
	py, _ := filepath.Abs("verifica/chirp/kwlive_settings.py")
	run := func(args ...string) []byte {
		cmd := exec.Command("python3", append([]string{py}, args...)...)
		cmd.Env = append(os.Environ(), "CHIRP_DIR="+dir)
		out, err := cmd.Output()
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				t.Fatalf("kwlive_settings %v: %v\n%s", args, err, ee.Stderr)
			}
			t.Fatal(err)
		}
		return out
	}
	// la tabella nel programma è quella che si ricava oggi da CHIRP
	var a, b interface{}
	json.Unmarshal(run("extract"), &a)
	json.Unmarshal(kwlSetJSON, &b)
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if !bytes.Equal(ja, jb) {
		t.Fatal("settings_kwlive.json non corrisponde a CHIRP: rigenerarlo con kwlive_settings.py extract")
	}
	for _, id := range kwlSetModels {
		id := id
		t.Run(id, func(t *testing.T) {
			m := genByID[id]
			cls := kwlo(m).id
			rnd := rand.New(rand.NewSource(int64(len(id)) * 77))
			tmp := t.TempDir()
			for round := 0; round < 6; round++ {
				e := kwlFam{}.emu(m, kwlBlank(m)).(*kwlEmu)
				e.sets = kwlRandState(rnd, m)
				// CHIRP accende sempre le due bande per le voci di banda: si parte da lì
				if _, ok := e.sets["DL"]; ok {
					e.sets["DL"] = "1"
				}
				kwlSetPort(t, e)
				sp := filepath.Join(tmp, "stato.json")
				js, _ := json.Marshal(e.sets)
				os.WriteFile(sp, js, 0o600)
				img, _, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
				if err != nil {
					t.Fatal(err)
				}
				tb := settingsFor(id, img)
				var ref map[string]interface{}
				if err := json.Unmarshal(run("values", cls, sp), &ref); err != nil {
					t.Fatal(err)
				}
				byCmd := map[string]*kwlSetSpec{}
				for _, s := range kwlModelSets(m) {
					byCmd[s.Key] = s
				}
				// nome della voce in CHIRP e valore nel suo formato
				name := func(d *setDef) string {
					if k := strings.Index(d.Key, "."); k > 0 {
						base, sub := d.Key[:k], d.Key[k+1:]
						if strings.HasPrefix(base, "MP ") {
							return sub + base[3:]
						}
						return base + sub
					}
					return d.Key
				}
				val := func(d *setDef, v string) interface{} {
					switch d.Type {
					case "bool":
						return v == "true"
					case "int":
						n, _ := strconv.Atoi(v)
						return float64(n)
					case "float":
						f, _ := strconv.ParseFloat(v, 64)
						return f
					case "list":
						s := byCmd[d.Key]
						for i, o := range s.Options {
							if o == v {
								return s.orig[i]
							}
						}
					}
					return v
				}
				n := 0
				for i := range tb.Settings {
					d := &tb.Settings[i]
					cur, err := readSetting(d, img)
					if err != nil {
						t.Fatalf("%s: %v", d.Key, err)
					}
					w, ok := ref[name(d)]
					if !ok {
						t.Fatalf("%s: CHIRP non ha la voce %q", d.Key, name(d))
					}
					g := val(d, cur)
					if gs, ok := g.(string); ok {
						if ws, ok := w.(string); ok && strings.TrimRight(ws, " ") == gs {
							w = gs
						}
					}
					if fmt.Sprint(g) != fmt.Sprint(w) {
						t.Fatalf("%s: letto %v, CHIRP %v", d.Key, g, w)
					}
					n++
				}
				if n != len(ref) {
					t.Fatalf("%d voci, CHIRP ne ha %d", n, len(ref))
				}
				// modifiche a caso, uguali per noi e per CHIRP
				want := append([]byte{}, img...)
				mods := map[string]interface{}{}
				pv := map[string]bool{}
				for i := range tb.Settings {
					d := &tb.Settings[i]
					if d.RO || rnd.Intn(3) != 0 {
						continue
					}
					cur, _ := readSetting(d, img)
					nv, ok := randSetVal(rnd, d, cur)
					if !ok {
						continue
					}
					if d.Type == "str" && (strings.TrimSpace(nv) == "" || nv != strings.TrimSpace(nv)) {
						continue // testo vuoto o con spazi ai bordi: la radio finta di CHIRP lo ripulisce
					}
					// difetto di CHIRP 89f2e95d: nel NOME di una memoria DTMF («DMN nn»)
					// cambia * e # in E e F, come se fossero cifre: qui il nome resta com'è
					if strings.HasPrefix(d.Key, "DMN ") && strings.ContainsAny(nv, "*#") {
						continue
					}
					if d.Type == "list" {
						s := byCmd[d.Key]
						dup := 0
						for _, o := range s.orig {
							if strings.TrimSpace(o) == strings.TrimSpace(fmt.Sprint(val(d, nv))) {
								dup++
							}
						}
						if dup != 1 {
							continue // scelta con un nome ripetuto: CHIRP sceglie sempre la prima
						}
					}
					if strings.HasPrefix(d.Key, "PV ") {
						// un limite solo per banda, senza scavalcare l'altro
						base := d.Key[:strings.Index(d.Key, ".")]
						if pv[base] {
							continue
						}
						other := base + ".U"
						if strings.HasSuffix(d.Key, ".U") {
							other = base + ".L"
						}
						var ov string
						for k := range tb.Settings {
							if tb.Settings[k].Key == other {
								ov, _ = readSetting(&tb.Settings[k], img)
							}
						}
						x, _ := strconv.Atoi(nv)
						y, _ := strconv.Atoi(ov)
						if strings.HasSuffix(d.Key, ".L") && x > y || strings.HasSuffix(d.Key, ".U") && x < y {
							continue
						}
						pv[base] = true
					}
					if err := writeSetting(d, want, nv); err != nil {
						t.Fatalf("%s = %q: %v", d.Key, nv, err)
					}
					mods[name(d)] = val(d, nv)
				}
				mp := filepath.Join(tmp, "mod.json")
				js, _ = json.Marshal(mods)
				os.WriteFile(mp, js, 0o600)
				var res struct {
					Sent  []string          `json:"sent"`
					State map[string]string `json:"state"`
				}
				if err := json.Unmarshal(run("apply", cls, sp, mp), &res); err != nil {
					t.Fatal(err)
				}
				e.setLog = nil
				if _, err := m.Fam.Upload(context.Background(), m, "COM7", want, noProg); err != nil {
					t.Fatal(err)
				}
				for k, v := range res.State {
					if e.sets[k] != v {
						t.Fatalf("%s: nella radio %q, con CHIRP %q", k, e.sets[k], v)
					}
				}
				// stessi comandi (a parte «DL», che CHIRP manda anche quando non serve)
				strip := func(in []string) []string {
					var out []string
					for _, l := range in {
						if !strings.HasPrefix(l, "DL ") {
							out = append(out, l)
						}
					}
					return out
				}
				if g, w := strip(e.setLog), strip(res.Sent); strings.Join(g, "|") != strings.Join(w, "|") {
					t.Fatalf("comandi diversi:\n noi   %v\n CHIRP %v", g, w)
				}
			}
		})
	}
}

// una radio che dà i canali ma tace ai comandi delle impostazioni si legge e si
// scrive come prima della 4.102 (solo canali), con una nota
func TestKwlSetRadioMuta(t *testing.T) {
	m := genByID["kw-thg71"]
	base := kwlBlank(m)
	if err := m.Fam.Set(m, base, 2, &Chan{Rx: 145500000, Tx: 145500000, Scan: true, Name: "S20"}); err != nil {
		t.Fatal(err)
	}
	e := kwlFam{}.emu(m, base).(*kwlEmu)
	full := e.image()
	e.noSets = true
	kwlSetPort(t, e)
	img, note, err := m.Fam.Download(context.Background(), m, "COM7", noProg)
	if err != nil || note == "" {
		t.Fatalf("lettura: %v, nota %q", err, note)
	}
	if len(img) != kwlSize(m) || !bytes.Equal(img, base) || settingsFor(m.ID, img) != nil {
		t.Fatal("la memoria deve restare quella dei soli canali")
	}
	if err := m.Fam.Set(m, full, 5, &Chan{Rx: 433500000, Tx: 433500000, Scan: true, Name: "U20"}); err != nil {
		t.Fatal(err)
	}
	note, err = m.Fam.Upload(context.Background(), m, "COM7", full, noProg)
	if err != nil || note == "" || len(e.setLog) != 0 {
		t.Fatalf("scrittura: %v, nota %q, %v", err, note, e.setLog)
	}
	if c := m.Fam.Get(m, e.image(), 5); c == nil || c.Name != "U20" {
		t.Fatal("canale non scritto")
	}
}
