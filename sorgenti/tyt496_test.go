// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// 4.96: impostazioni generali delle famiglie TYT MD-380 e MD-UV380.

// tyt496Yaml: le voci «chiave: valore» del file YAML di dmrconf (solo il nome
// della voce: bastano quelle del blocco delle impostazioni, che non si ripetono)
func tyt496Yaml(t *testing.T, path string) map[string]string {
	d, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, l := range strings.Split(string(d), "\n") {
		l = strings.TrimSpace(l)
		if i := strings.Index(l, ": "); i > 0 {
			if _, dup := out[l[:i]]; !dup {
				out[l[:i]] = strings.Trim(l[i+2:], "\"")
			}
		}
	}
	return out
}

// tyt496Want: che cosa deve mostrare la nostra tabella per i valori letti da qdmr
func tyt496Want(y map[string]string) map[string]string {
	b := func(k string, inv bool) string {
		v := y[k] == "true"
		if inv {
			v = !v
		}
		return strconv.FormatBool(v)
	}
	pick := func(cond bool, a, b string) string {
		if cond {
			return a
		}
		return b
	}
	bl := "0"
	if y["backlightAlwaysOn"] != "true" {
		n, _ := strconv.Atoi(y["backlightDuration"])
		bl = strconv.Itoa(n / 5)
	}
	return map[string]string{
		"intro1":      y["introLine1"],
		"intro2":      y["introLine2"],
		"boot_disp":   pick(y["bootPicture"] == "true", "0", "1"),
		"preamble":    y["txPreambleDuration"],
		"monitor":     pick(y["monitorType"] == "Open", "0", "1"),
		"lowbat":      y["lowBatteryWarnInterval"],
		"call_alert":  y["callAlertToneDuration"],
		"grp_hang":    y["groupCallHangTime"],
		"priv_hang":   y["privateCallHangTime"],
		"dig_permit":  b("talkPermitToneDigital", false),
		"ana_permit":  b("talkPermitToneAnalog", false),
		"free_tone":   b("channelFreeIndicationTone", false),
		"all_tones":   b("allTonesDisabled", true),
		"batsave_rx":  b("powerSaveMode", false),
		"batsave_pre": b("wakeupPreamble", false),
		"all_leds":    b("allLEDsDisabled", true),
		"backlight":   bl,
		"scan_dig":    y["digitalScanHangTime"],
		"scan_ana":    y["analogScanHangTime"],
	}
}

// TestTytImpostazioniQdmr496: le voci generali lette e scritte qui coincidono
// con quelle che legge dmrconf (qdmr) dalla stessa memoria, per la famiglia
// MD-380 (MD-390) e per la famiglia MD-UV380 (MD-UV390).
func TestTytImpostazioniQdmr496(t *testing.T) {
	bin := os.Getenv("QDMR_DMRCONF")
	if bin == "" {
		t.Skip("QDMR_DMRCONF non impostato")
	}
	for _, tc := range []struct {
		id, qd string
		blank  func() []byte
	}{
		{"tyt-md390", "md390", md380SynthImage},
		{"tyt-mduv390", "uv390", func() []byte { return make([]byte, tytMemSize) }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			dir := t.TempDir()
			run := func(args ...string) {
				cmd := exec.Command(bin, args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("dmrconf %v: %v\n%s", args, err, out)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "in.yaml"), []byte(qd578Yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			run("encode", "-y", "-R", tc.qd, "in.yaml", "a.dfu")
			run("decode", "-R", tc.qd, "a.dfu", "a.yaml")
			els := qdDfuRead(t, filepath.Join(dir, "a.dfu"))
			img := tc.blank()
			// famiglia MD-UV380: la memoria estesa (da 0x110000) segue i primi 0x40000 byte
			off := func(addr uint32) int {
				if addr >= 0x110000 {
					return int(addr) - 0x110000 + 0x40000
				}
				return int(addr)
			}
			at := -1
			for i, e := range els {
				if off(e.addr)+len(e.data) > len(img) {
					t.Fatalf("elemento %#x + %#x fuori dalla memoria", e.addr, len(e.data))
				}
				copy(img[off(e.addr):], e.data)
				if e.addr <= 0x2040 && int(e.addr)+len(e.data) >= 0x2040+0x90 {
					at = i
				}
			}
			if at < 0 {
				t.Fatal("nel file di qdmr manca il blocco delle impostazioni")
			}
			tbl := settingsFor(tc.id, img)
			if tbl == nil || len(tbl.Settings) != 22 {
				t.Fatalf("tabella: %v", tbl)
			}
			check := func(what, file string) {
				want := tyt496Want(tyt496Yaml(t, filepath.Join(dir, file)))
				seen := 0
				for i := range tbl.Settings {
					d := &tbl.Settings[i]
					w, ok := want[d.Key]
					if !ok {
						continue
					}
					seen++
					got, err := readSetting(d, img)
					if err != nil || got != w {
						t.Errorf("%s, %s: qui %q (%v), qdmr %q", what, d.Key, got, err, w)
					}
				}
				if seen != len(want) {
					t.Fatalf("%s: confrontate %d voci su %d", what, seen, len(want))
				}
			}
			check("lettura", "a.yaml")
			// ogni voce cambiata qui, poi riletta da qdmr
			nu := map[string]string{
				"intro1": "PROVA 1", "intro2": "RIGA DUE", "boot_disp": "1", "preamble": "960", "monitor": "1", "vox": "6",
				"lowbat": "45", "call_alert": "35", "grp_hang": "2500", "priv_hang": "5500", "dig_permit": "true", "ana_permit": "true",
				"free_tone": "false", "all_tones": "false", "batsave_rx": "false", "batsave_pre": "false",
				"all_leds": "false", "backlight": "3", "scan_dig": "2500", "scan_ana": "7000", "radio_id": "2221234", "radio_name": "IU0VYT",
			}
			before := append([]byte(nil), img...)
			for i := range tbl.Settings {
				d := &tbl.Settings[i]
				v, ok := nu[d.Key]
				if !ok {
					t.Fatalf("voce %s senza valore di prova", d.Key)
				}
				if err := writeSetting(d, img, v); err != nil {
					t.Fatalf("%s = %s: %v", d.Key, v, err)
				}
			}
			for k := range img {
				if img[k] != before[k] && (k < 0x2040 || k >= 0x2040+0x90) {
					t.Fatalf("scritto fuori dal blocco delle impostazioni: %#x", k)
				}
			}
			for i := range els {
				els[i].data = img[off(els[i].addr):][:len(els[i].data)]
			}
			qdDfuWrite(t, filepath.Join(dir, "b.dfu"), els)
			run("decode", "-R", tc.qd, "b.dfu", "b.yaml")
			check("scrittura", "b.yaml")
			y := tyt496Yaml(t, filepath.Join(dir, "b.yaml"))
			// il VOX di qdmr è un livello su una scala sua: qui si controlla il byte
			// (la scelta «6» è la settima dell'elenco: livello 7)
			raw, _ := os.ReadFile(filepath.Join(dir, "b.yaml"))
			if img[0x2040+0x4B] != 7 || !strings.Contains(string(raw), "name: IU0VYT, number: 2221234}") {
				t.Errorf("VOX %d, oppure nome e ID non letti da qdmr", img[0x2040+0x4B])
			}
			// le voci che qui non ci sono restano com'erano
			y0 := tyt496Yaml(t, filepath.Join(dir, "a.yaml"))
			for _, k := range []string{"passwordAndLock", "keypadLockManual", "keypadLockTime", "powerOnPassword", "radioProgPassword", "pcProgPassword",
				"loneWorkerResponseTime", "loneWorkerReminderTime", "channelMode"} {
				if y[k] != y0[k] {
					t.Errorf("%s cambiata: %q, prima %q", k, y[k], y0[k])
				}
			}
		})
	}
}

// TestTytImpostazioniSchede496: quali schede hanno le voci generali
func TestTytImpostazioniSchede496(t *testing.T) {
	for id, n := range map[string]int{"tyt-md380": 22, "tyt-md390": 22, "zt-d900": 22, "zt-dp880": 22, "rtl-rt27d": 22,
		"tyt-mduv380": 22, "tyt-mduv390": 22, "tyt-md2017": 22, "bf-dm1701": 22, "tyt-md9600": 4} {
		m := genByID[id]
		if m == nil {
			t.Fatalf("%s: scheda assente", id)
		}
		size := tytMemSize
		if _, ok := m.Fam.(md380Fam); ok {
			size = md380MemSize
		}
		img := make([]byte, size)
		for k := range img {
			img[k] = 0xFF
		}
		if tbl := settingsFor(id, img); tbl == nil || len(tbl.Settings) != 4 {
			t.Errorf("%s, memoria nuova: %v", id, tbl)
		}
		img[0x2040+0x41] = 0x3F
		if tbl := settingsFor(id, img); tbl == nil || len(tbl.Settings) != n {
			t.Errorf("%s: attese %d voci", id, n)
		}
	}
}
