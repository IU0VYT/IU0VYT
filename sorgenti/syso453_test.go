// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"
	"unicode/utf16"
)

// 4.53: le proprietà dell'exe (Proprietà → Dettagli di Windows) stanno in
// rsrc_windows_amd64.syso, che va rigenerato da res/risorse.rc a ogni versione.
// Nella 4.52.0 risorse.rc era a 4.52.0 ma il .syso no: l'exe mostrava «Versione
// file 4.51.0.0» (trovato da Claude Code il 07/12/2026). Qui si controlla che il
// .syso porti la versione del programma, nel testo e nei numeri.

func sysoU16(s string) []byte {
	b := make([]byte, 0, 2*len(s)+2)
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return append(b, 0, 0)
}

// sysoVersions: FileVersion e ProductVersion (testo) e i quattro numeri della
// versione del file e del prodotto (VS_FIXEDFILEINFO) letti dal .syso
func sysoVersions(data []byte) (file, product string, nums [2][4]uint16, ok bool) {
	text := func(key string) string {
		k := sysoU16(key)
		p := bytes.Index(data, k)
		if p < 0 {
			return ""
		}
		p += len(k)
		for p%4 != 0 { // il valore è allineato a 4 byte
			p++
		}
		var u []uint16
		for ; p+1 < len(data); p += 2 {
			c := binary.LittleEndian.Uint16(data[p:])
			if c == 0 {
				break
			}
			u = append(u, c)
		}
		return string(utf16.Decode(u))
	}
	file, product = text("FileVersion"), text("ProductVersion")
	// VS_FIXEDFILEINFO: firma FEEF04BD, versione della struttura, poi versione del file e del prodotto
	p := bytes.Index(data, []byte{0xBD, 0x04, 0xEF, 0xFE})
	if p < 0 || p+24 > len(data) {
		return file, product, nums, false
	}
	for k := 0; k < 2; k++ {
		ms := binary.LittleEndian.Uint32(data[p+8+8*k:])
		ls := binary.LittleEndian.Uint32(data[p+12+8*k:])
		nums[k] = [4]uint16{uint16(ms >> 16), uint16(ms), uint16(ls >> 16), uint16(ls)}
	}
	return file, product, nums, file != "" && product != ""
}

func sysoWant(t *testing.T) (string, [4]uint16) {
	var n [4]uint16
	parts := strings.Split(appVersion, ".")
	if len(parts) != 3 {
		t.Fatalf("appVersion %q: attesi tre numeri", appVersion)
	}
	for k, s := range parts {
		v := 0
		for _, c := range s {
			if c < '0' || c > '9' {
				t.Fatalf("appVersion %q", appVersion)
			}
			v = v*10 + int(c-'0')
		}
		n[k] = uint16(v)
	}
	return appVersion, n
}

func TestSysoVersione453(t *testing.T) {
	data, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	want, n := sysoWant(t)
	file, product, nums, ok := sysoVersions(data)
	if !ok {
		t.Fatalf("rsrc_windows_amd64.syso: versione non trovata (FileVersion %q, ProductVersion %q)", file, product)
	}
	const how = "rigenerare il .syso da res/risorse.rc (il comando windres è in testa al file .rc)"
	if file != want+".0" || product != want {
		t.Errorf("rsrc_windows_amd64.syso: FileVersion %q e ProductVersion %q, attese %q e %q: %s", file, product, want+".0", want, how)
	}
	if nums[0] != n || nums[1] != n {
		t.Errorf("rsrc_windows_amd64.syso: numeri di versione %v (file) e %v (prodotto), attesi %v: %s", nums[0], nums[1], n, how)
	}
	// anche risorse.rc deve portare la stessa versione (se il file c'è: nello zip dei soli sorgenti sì)
	if rc, err := os.ReadFile("res/risorse.rc"); err == nil {
		if !bytes.Contains(rc, []byte(`"`+want+`.0"`)) && !bytes.Contains(rc, []byte(`"`+want+`.0\0"`)) {
			t.Errorf("res/risorse.rc non porta la versione %s.0", want)
		}
	}
	// il lettore riconosce un .syso rimasto alla versione precedente
	old := bytes.Replace(data, sysoU16(want + ".0")[:2*len(want)+4], sysoU16("4.51.0.0")[:2*len("4.51.0.0")], 1)
	if f, _, _, _ := sysoVersions(old); len(want) == len("4.51.0") && f != "4.51.0.0" {
		t.Errorf("controllo inverso: letto %q da un .syso con FileVersion 4.51.0.0", f)
	}
}
