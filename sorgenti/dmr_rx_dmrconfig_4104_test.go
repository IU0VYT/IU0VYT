//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: i gruppi di ricezione delle due famiglie TYT, della RD-5R e della DM-1801
// confrontati con dmrconfig
// (https://github.com/OpenRTX/dmrconfig), che qui fa da lettore indipendente.
// Servono DMRCONFIG (il programma) e DMRCONFIG_EX (la sua cartella «examples»).

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// dcTables: le tabelle «Digital», «Contact» e «Grouplist» di una configurazione
// scritta da dmrconfig (righe per numero, a campi)
func dcTables(conf string) map[string]map[int][]string {
	out := map[string]map[int][]string{"Digital": {}, "Contact": {}, "Grouplist": {}}
	table := ""
	for _, l := range strings.Split(conf, "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		f := strings.Fields(l)
		if len(f) == 0 {
			table = ""
			continue
		}
		if _, ok := out[f[0]]; ok {
			table = f[0]
			continue
		}
		if n, err := strconv.Atoi(f[0]); err == nil && table != "" {
			out[table][n] = f
		} else if err != nil {
			table = ""
		}
	}
	return out
}

// dcRange: «17-19,24,30» → numeri
func dcRange(s string) []int {
	var out []int
	if s == "-" {
		return out
	}
	for _, p := range strings.Split(s, ",") {
		a, b, isRange := strings.Cut(p, "-")
		x, _ := strconv.Atoi(a)
		y := x
		if isRange {
			y, _ = strconv.Atoi(b)
		}
		for ; x <= y; x++ {
			out = append(out, x)
		}
	}
	return out
}

// dcRx: i gruppi di ricezione del canale n secondo dmrconfig, come testo della colonna
func dcRx(tb map[string]map[int][]string, n int) string {
	f := tb["Digital"][n]
	if f == nil || f[11] == "-" {
		return ""
	}
	gl, _ := strconv.Atoi(f[11])
	g := tb["Grouplist"][gl]
	if g == nil {
		return ""
	}
	var nums []uint32
	for _, c := range dcRange(g[2]) {
		if ct := tb["Contact"][c]; ct != nil && ct[2] == "Group" {
			id, _ := strconv.ParseUint(ct[3], 10, 32)
			nums = append(nums, uint32(id))
		}
	}
	return dmrRxJoin(nums)
}

func TestTytRxDmrconfig4104(t *testing.T) {
	bin, ex := os.Getenv("DMRCONFIG"), os.Getenv("DMRCONFIG_EX")
	if bin == "" || ex == "" {
		t.Skip("DMRCONFIG o DMRCONFIG_EX non impostati")
	}
	for _, tc := range []struct {
		id, conf string
		size     int
	}{
		{"bf-dm1701", "md-uv380_bm_2018-08-07.conf", tytMemSize},
		{"tyt-md380", "md380-generic-norcal-uhf-20161103b.conf", md380MemSize},
		{"bf-rd5r", "rd5r-south-bay-area.conf", rdtyMemSize},
		{"bf-dm1801", "dm1801-south-bay-area.conf", rdtyMemSize},
	} {
		m := genByID[tc.id]
		dir := t.TempDir()
		run := func(args ...string) string {
			cmd := exec.Command(bin, args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("dmrconfig %v: %v\n%s", args, err, out)
			}
			return string(out)
		}
		blank := bytes.Repeat([]byte{0xFF}, tc.size)
		if _, ok := m.Fam.(rdtyFam); ok {
			copy(blank, rdtyo(m).hdr) // dmrconfig riconosce la radio dall'intestazione
		}
		_ = os.WriteFile(filepath.Join(dir, "blank.img"), blank, 0o644)
		run("-c", "blank.img", filepath.Join(ex, tc.conf))
		img, err := os.ReadFile(filepath.Join(dir, "device.img"))
		if err != nil || len(img) != tc.size {
			t.Fatalf("%s: memoria di prova: %v (%d byte)", tc.id, err, len(img))
		}
		_ = os.WriteFile(filepath.Join(dir, "base.img"), img, 0o644)
		tb := dcTables(run("base.img"))
		// 1) lettura: ogni canale digitale ha i gruppi che dice dmrconfig
		nDig, nRx, first := 0, 0, -1
		for i := 0; i < m.Slots; i++ {
			c := m.Fam.Get(m, img, i)
			f := tb["Digital"][i+1]
			if c == nil || !c.Dig {
				if f != nil {
					t.Fatalf("%s canale %d: digitale per dmrconfig, non qui", tc.id, i+1)
				}
				continue
			}
			if f == nil {
				t.Fatalf("%s canale %d: digitale qui, non per dmrconfig", tc.id, i+1)
			}
			nDig++
			want := dcRx(tb, i+1)
			if c.RxGroups != want {
				t.Fatalf("%s canale %d: gruppi %q, dmrconfig %q (lista %s)", tc.id, i+1, c.RxGroups, want, f[11])
			}
			if want != "" {
				nRx++
				// non un canale di sola ricezione: lì la scrittura mette la
				// trasmissione uguale alla ricezione, per scelta del programma
				if first < 0 && !c.TxOff {
					first = i
				}
			}
		}
		if nDig < 10 || nRx < 10 {
			t.Fatalf("%s: memoria di prova povera: %d canali digitali, %d con i gruppi", tc.id, nDig, nRx)
		}
		// 2) scrittura: una lista che non c'è, con un gruppo che c'è e due nuovi
		var known uint32
		for _, ct := range tb["Contact"] {
			if ct[2] == "Group" {
				id, _ := strconv.ParseUint(ct[3], 10, 32)
				if known == 0 || uint32(id) < known {
					known = uint32(id)
				}
			}
		}
		newSet := dmrRxJoin([]uint32{known, 16000001, 16000002})
		c := m.Fam.Get(m, img, first)
		c.RxGroups = newSet
		if err := m.Fam.Set(m, img, first, c); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "new.img"), img, 0o644)
		tb2 := dcTables(run("new.img"))
		if got := dcRx(tb2, first+1); got != newSet {
			t.Fatalf("%s: dopo la scrittura dmrconfig legge %q, atteso %q", tc.id, got, newSet)
		}
		if len(tb2["Grouplist"]) != len(tb["Grouplist"])+1 || len(tb2["Contact"]) != len(tb["Contact"])+2 {
			t.Fatalf("%s: liste %d → %d, contatti %d → %d", tc.id, len(tb["Grouplist"]), len(tb2["Grouplist"]), len(tb["Contact"]), len(tb2["Contact"]))
		}
		// tutto il resto è rimasto com'era: canali, contatti e liste di prima
		for name, rows := range tb {
			var keys []int
			for n := range rows {
				keys = append(keys, n)
			}
			sort.Ints(keys)
			for _, n := range keys {
				a, b := strings.Join(rows[n], " "), strings.Join(tb2[name][n], " ")
				if name == "Digital" && n == first+1 {
					fa, fb := rows[n], tb2[name][n]
					fa = append(append([]string{}, fa[:11]...), fa[12:]...)
					fb = append(append([]string{}, fb[:11]...), fb[12:]...)
					a, b = strings.Join(fa, " "), strings.Join(fb, " ")
				}
				if a != b {
					t.Fatalf("%s: %s %d cambiato: %q → %q", tc.id, name, n, a, b)
				}
			}
		}
		// 3) gli stessi gruppi su un altro canale: stessa lista, niente di nuovo
		second := -1
		for i := first + 1; i < m.Slots; i++ {
			if c := m.Fam.Get(m, img, i); c != nil && c.Dig && !c.TxOff {
				second = i
				break
			}
		}
		c = m.Fam.Get(m, img, second)
		c.RxGroups = newSet
		if err := m.Fam.Set(m, img, second, c); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "new2.img"), img, 0o644)
		tb3 := dcTables(run("new2.img"))
		if tb3["Digital"][second+1][11] != tb2["Digital"][first+1][11] || len(tb3["Grouplist"]) != len(tb2["Grouplist"]) || len(tb3["Contact"]) != len(tb2["Contact"]) {
			t.Fatalf("%s: il secondo canale non usa la lista già creata", tc.id)
		}
	}
}
