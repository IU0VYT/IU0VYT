//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// 4.52: la password di programmazione compare fra le impostazioni della TD-M11,
// si legge, si cambia e si toglie, e finisce nei 6 byte ASCII a 0x0320.
func TestTDM11PwSettings452(t *testing.T) {
	img := make([]byte, 0x450)
	copy(img[0x400:], "TD-M11")
	for k := 0; k < 6; k++ {
		img[0x320+k] = 0xFF // nessuna password
	}
	tb := settingsFor("tdr-tdm11-22", img)
	if tb == nil {
		t.Fatal("nessuna tabella di impostazioni")
	}
	var d *setDef
	for i := range tb.Settings {
		if tb.Settings[i].Key == "progpw" {
			d = &tb.Settings[i]
		}
	}
	if d == nil {
		t.Fatal("la password non è fra le impostazioni")
	}
	if got := readSettingMust(d, img); got != "" {
		t.Fatalf("password vuota letta come %q", got)
	}
	if err := writeSetting(d, img, "Ab12"); err != nil {
		t.Fatal(err)
	}
	if string(img[0x320:0x326]) != "Ab12\xff\xff" {
		t.Fatalf("byte della password: % X", img[0x320:0x326])
	}
	if got := readSettingMust(d, img); got != "Ab12" {
		t.Fatalf("riletta %q", got)
	}
	// un carattere non ammesso è un errore; togliere la password rimette FF
	if err := writeSetting(d, img, "a b"); err == nil {
		t.Error("accettato uno spazio nella password")
	}
	if err := writeSetting(d, img, ""); err != nil || string(img[0x320:0x326]) != strings.Repeat("\xff", 6) {
		t.Fatalf("password tolta: % X (%v)", img[0x320:0x326], err)
	}
}

func readSettingMust(d *setDef, img []byte) string {
	v, _ := readSetting(d, img)
	return v
}
