//go:build !windows

package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 4.51: la password di programmazione dichiarata con PASSSTA non ferma più la
// DM-32UV (la radio non la fa rispettare) né, se la radio prosegue, la famiglia
// GM-30; se è la radio a fermarsi, il messaggio lo dice.
func TestPassSta451(t *testing.T) {
	d := chirpDir(t)
	nop := func(int, int, string) {}
	// DM-32UV: lettura e scrittura con tutte e due le password dichiarate
	m := genByID["bf-dm32uv"]
	img := loadImg(t, filepath.Join(d, "tests", "images", "Baofeng_DM-32UV.img"))
	e := m.Fam.(interface {
		emu(*genModel, []byte) genEmu
	}).emu(m, img).(*dm32Emu)
	e.pass = [2]byte{0xA5, 0xA5}
	var got []byte
	emuRun(e, func() {
		var err error
		if got, _, err = m.Fam.Download(context.Background(), m, "EMU", nop); err != nil {
			t.Fatalf("DM-32UV, lettura con la password dichiarata: %v", err)
		}
	})
	if !bytes.Equal(got, e.image()) {
		t.Fatal("DM-32UV: memoria letta diversa da quella della radio")
	}
	want := append([]byte{}, got...)
	if err := m.Fam.Set(m, want, 20, &Chan{Rx: 433500000, Tx: 433500000, Name: "PW451"}); err != nil {
		t.Fatal(err)
	}
	emuRun(e, func() {
		if _, err := m.Fam.Upload(context.Background(), m, "EMU", want, nop); err != nil {
			t.Fatalf("DM-32UV, scrittura con la password dichiarata: %v", err)
		}
	})
	if c := m.Fam.Get(m, e.image(), 20); c == nil || c.Name != "PW451" {
		t.Fatal("DM-32UV: il canale scritto non è arrivato alla radio")
	}
	// GM-30: la radio dichiara la password ma prosegue → si legge
	g := genByID["rd-gm30"]
	if g == nil {
		t.Fatal("scheda rd-gm30 assente")
	}
	gimg := loadImg(t, filepath.Join(d, "tests", "images", "Radioddity_GM-30.img"))
	ge := g.Fam.(interface {
		emu(*genModel, []byte) genEmu
	}).emu(g, gimg).(*gm30Emu)
	ge.pass = [2]byte{0xA5, 0}
	emuRun(ge, func() {
		if got, _, err := g.Fam.Download(context.Background(), g, "EMU", nop); err != nil || !bytes.Equal(got, ge.image()) {
			t.Fatalf("GM-30 con la password dichiarata, radio che prosegue: %v", err)
		}
	})
	// la radio non prosegue → il motivo è detto
	ge.enforce = true
	old := gm30WaitTest(300 * time.Millisecond)
	defer old()
	emuRun(ge, func() {
		if _, _, err := g.Fam.Download(context.Background(), g, "EMU", nop); err == nil || !strings.Contains(err.Error(), "password di programmazione") {
			t.Fatalf("GM-30 che si ferma: %v", err)
		}
	})
}

func gm30WaitTest(d time.Duration) func() {
	old := gm30Timeout
	gm30Timeout = d
	return func() { gm30Timeout = old }
}
