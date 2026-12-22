//go:build !windows

package main

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

// 4.73: firmware libero deltafw per UV-K1 / UV-K5 V3

func TestDeltaIdentifica473(t *testing.T) {
	identFast(t)
	m := genByID[deltaID]
	if m == nil {
		t.Fatal("modello non registrato")
	}
	mem := noChirpBase(t, m)
	emu := genEmuFor(m, append([]byte{}, mem...))
	identAttach(t, func(p Port) { emu.serve(p) }, "")
	c := newAPIClient(t)
	c.must("identify/start", map[string]string{"port": "COM7"})
	st := identWait(c)
	if st["state"] != "done" {
		t.Fatalf("ricerca: %v %v", st["state"], st["error"])
	}
	res := st["result"].(map[string]interface{})
	if res["found"] != true || res["kind"] != deltaID || res["card"] != "qs-uv-k1-deltafw" {
		t.Fatalf("risultato: kind %v, card %v, risposte %v", res["kind"], res["card"], res["answers"])
	}
}

// la scheda deltafw non legge una radio con un altro firmware, e viceversa
func TestDeltaAltroFirmware473(t *testing.T) {
	dl, f4 := genByID[deltaID], genByID["qs-uvk5-f4hwn"]
	nop := func(int, int, string) {}
	for _, c := range [][2]*genModel{{dl, f4}, {f4, dl}} {
		mem := bytes.Repeat([]byte{0xFF}, genMinSize(c[1]))
		emu := genEmuFor(c[1], mem)
		identAttach(t, func(p Port) { emu.serve(p) }, "")
		if _, _, err := c[0].Fam.Download(context.Background(), c[0], "COM7", nop); err == nil {
			t.Errorf("la scheda %s ha letto una radio con il firmware di %s", c[0].ID, c[1].ID)
		}
	}
}

func TestDeltaImpostazioni473(t *testing.T) {
	m := genByID[deltaID]
	img := bytes.Repeat([]byte{0}, genMinSize(m))
	tb := settingsFor(deltaID, img)
	if tb == nil {
		t.Fatal("nessuna tabella")
	}
	if len(tb.Settings) != len(deltaKeys) {
		t.Errorf("voci %d, attese %d", len(tb.Settings), len(deltaKeys))
	}
	for i := range tb.Settings {
		d := &tb.Settings[i]
		if d.Type == "list" && !slices.Contains([]string{"backlight_min", "backlight_max", "vox"}, d.Key) {
			t.Errorf("%s: elenco non confrontato con deltafw", d.Key)
		}
		if _, err := readSetting(d, img); err != nil {
			t.Errorf("%s: %v", d.Key, err)
		}
		if d.Key == "squelch" {
			if err := writeSetting(d, img, "5"); err != nil || img[0xE71] != 5 {
				t.Errorf("squelch: %v, byte %d", err, img[0xE71])
			}
		}
		if d.Key == "button_beep" {
			if err := writeSetting(d, img, "true"); err != nil || img[0xE90]&1 != 1 {
				t.Errorf("bip dei tasti: %v, byte %02X", err, img[0xE90])
			}
		}
	}
}

func deltaRawFw(n int) []byte {
	fw := k5v3Fake(n)
	copy(fw[0x1000:], "deltafw by qshosfw v1.8.7\r\n\x00")
	return fw
}

func TestDeltaFirmware473(t *testing.T) {
	fw := deltaRawFw(70000)
	if k5IsPacked(fw) || sniffKind("deltafw.bin", fw) != fwK5 {
		t.Fatal("file di deltafw non riconosciuto")
	}
	img := analyzeK5("deltafw.bin", "x", fw)
	in := img.Info
	if !in.Valid || in.Version != "deltafw v1.8.7" || !slices.Contains(in.Models, deltaID) || !bytes.Equal(img.Dec, fw) {
		t.Fatalf("analisi: %+v", in)
	}
	// senza la presentazione di deltafw, o per un altro microcontrollore: non è un file di deltafw
	if _, ok := k5RawDelta(k5v3Fake(70000)); ok {
		t.Error("programma senza la presentazione accettato")
	}
	bad := append([]byte{}, fw...)
	bad[7] = 0
	if _, ok := k5RawDelta(bad); ok {
		t.Error("programma con un altro indirizzo di avvio accettato")
	}
	oldW, oldB := k5BootWait, k5BlockWait
	k5BootWait, k5BlockWait = 3*time.Second, 400*time.Millisecond
	t.Cleanup(func() { k5BootWait, k5BlockWait = oldW, oldB })
	run := func(radio interface{ serve(Port) error }) (int64, bool, error) {
		old := openPortFunc
		openPortFunc = func(name string, baud int) (Port, error) {
			x, y := newPipe()
			go radio.serve(y)
			return x, nil
		}
		defer func() { openPortFunc = old }()
		started := false
		n, err := k5Update(context.Background(), "COM9", img.Ver, img.Dec, noProg, func(string) {}, func() { started = true })
		time.Sleep(50 * time.Millisecond)
		return n, started, err
	}
	for _, bl := range []string{"7.00.07", "7.03.01"} {
		e := newK5v3BootEmu(bl)
		n, _, err := run(e)
		e.mu.Lock()
		if err != nil || n != int64(len(fw)) || !e.done || len(e.errs) > 0 || !bytes.Equal(e.flash[:len(fw)], fw) {
			t.Fatalf("caricatore %s: %v, %d byte, %v", bl, err, n, e.errs)
		}
		e.mu.Unlock()
	}
	for _, bl := range []string{"2.00.06", "5.00.01"} {
		n, started, err := run(newK5BootEmu(bl))
		if err == nil || started || n != 0 {
			t.Fatalf("caricatore %s: deltafw non rifiutato", bl)
		}
		if !strings.Contains(err.Error(), "7") {
			t.Logf("caricatore %s: %v", bl, err)
		}
	}
}
