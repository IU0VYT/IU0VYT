// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

//go:build !windows

package main

import (
	"bytes"
	"testing"
)

// TestPassword498: byte attesi scritti a mano dalla scheda dei fatti (settings498.go)
func TestPassword498(t *testing.T) {
	// Wouxun KG-1000G Plus: sei cifre in tre byte, zeri iniziali compresi
	img := make([]byte, 0x8000)
	m := genByID["wx-kg1000gplus"]
	before := len(chirpSettings()[m.RClass].Settings)
	if tb := settingsFor(m.ID, img); tb == nil || len(tb.Settings) != before+1 {
		t.Fatalf("KG-1000G Plus: tabella senza la voce nuova")
	}
	d := pw496Def(t, m.ID, "oem.mode_psw", img)
	if v, err := readSetting(d, img); err != nil || v != "000000" {
		t.Fatalf("KG-1000G Plus: letto %q (%v)", v, err)
	}
	old := append([]byte{}, img...)
	if err := writeSetting(d, img, "012345"); err != nil {
		t.Fatal(err)
	}
	copy(old[0x4C:], []byte{0x01, 0x23, 0x45})
	if !bytes.Equal(old, img) {
		t.Fatalf("KG-1000G Plus: scritto % X", img[0x4A:0x50])
	}
	if v, _ := readSetting(d, img); v != "012345" {
		t.Fatalf("KG-1000G Plus: riletto %q", v)
	}
	for _, bad := range []string{"1234567", "12A456", "-1"} {
		if writeSetting(d, img, bad) == nil {
			t.Errorf("KG-1000G Plus: accettata %q", bad)
		}
	}
	// AnyTone AT-5888UV III
	m = genByID["at-5888uviii"]
	img = make([]byte, 0x8000)
	img[0x859] = 0xA4 // gli altri sette bit del byte non si toccano
	before = len(chirpSettings()[m.RClass].Settings)
	if tb := settingsFor(m.ID, img); tb == nil || len(tb.Settings) != before+2 {
		t.Fatalf("AT-5888UV III: tabella senza le voci nuove")
	}
	pw, on := pw496Def(t, m.ID, "boot_password", img), pw496Def(t, m.ID, "boot_pw_on", img)
	after := m.Fam.(interface{ afterSettings([]byte) }).afterSettings
	if v, err := readSetting(pw, img); err != nil || v != "" {
		t.Fatalf("AT-5888UV III: password assente letta %q (%v)", v, err)
	}
	// richiesta accesa senza password: si spegne da sola
	if err := writeSetting(on, img, "true"); err != nil {
		t.Fatal(err)
	}
	if img[0x859] != 0xA5 {
		t.Fatalf("AT-5888UV III: interruttore = %02X", img[0x859])
	}
	after(img)
	if img[0x859] != 0xA4 {
		t.Fatalf("AT-5888UV III: richiesta rimasta accesa senza password (%02X)", img[0x859])
	}
	if err := writeSetting(pw, img, "0425"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img[0x8A0:0x8A7], []byte{'0', '4', '2', '5', 0, 0, 0}) {
		t.Fatalf("AT-5888UV III: scritto % X", img[0x8A0:0x8A7])
	}
	_ = writeSetting(on, img, "true")
	after(img)
	if v, _ := readSetting(on, img); img[0x859] != 0xA5 || v != "true" {
		t.Fatalf("AT-5888UV III: con la password la richiesta deve restare accesa (%02X, %q)", img[0x859], v)
	}
	if v, _ := readSetting(pw, img); v != "0425" {
		t.Fatalf("AT-5888UV III: riletto %q", v)
	}
	if err := writeSetting(pw, img, "1234567"); err != nil || !bytes.Equal(img[0x8A0:0x8A7], []byte("1234567")) {
		t.Fatalf("AT-5888UV III: sette cifre: %v", err)
	}
	for _, bad := range []string{"12345678", "12a4", "1 2"} {
		if writeSetting(pw, img, bad) == nil {
			t.Errorf("AT-5888UV III: accettata %q", bad)
		}
	}
	if err := writeSetting(pw, img, ""); err != nil {
		t.Fatal(err)
	}
	after(img)
	if !bytes.Equal(img[0x8A0:0x8A7], make([]byte, 7)) || img[0x859] != 0xA4 {
		t.Fatalf("AT-5888UV III: password tolta: % X, interruttore %02X", img[0x8A0:0x8A7], img[0x859])
	}
}
