//go:build !windows

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// TestTDM11Password452: la TD-M11 con la password di programmazione si legge e
// si scrive solo con la password scritta nella finestra del cavo; senza
// password nella radio il dialogo resta quello di CHIRP (sei FF).
func TestTDM11Password452(t *testing.T) {
	for _, m := range genModels {
		f, ok := m.Fam.(tdm11Fam)
		if !ok {
			continue
		}
		base := noChirpBaseOr(t, m)
		// identificativo della radio (blocco 0x0310): la scrittura lo controlla
		copy(base[0x0310:], []byte{0x00, 0x40, 0x00, 0x52, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
		e := f.emu(m, base).(*tdm11Emu)
		e.pw = "Ab12"
		bg := context.Background()
		emuRun(e, func() {
			if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "scrivila nella finestra") {
				t.Errorf("%s senza password: %v", m.ID, err)
			}
			if _, _, err := f.Download(withProgPw(bg, "ab12"), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "non è quella della radio") {
				t.Errorf("%s password sbagliata: %v", m.ID, err)
			}
			got, _, err := f.Download(withProgPw(bg, "Ab12"), m, "COM7", noProg)
			if err != nil || !bytes.Equal(got, e.image()) {
				t.Fatalf("%s lettura con la password: %v", m.ID, err)
			}
			if _, err := f.Upload(withProgPw(bg, "Ab12"), m, "COM7", got, noProg); err != nil {
				t.Errorf("%s scrittura con la password: %v", m.ID, err)
			}
			if _, err := f.Upload(bg, m, "COM7", got, noProg); err == nil {
				t.Errorf("%s scritta senza password", m.ID)
			}
		})
		if m.def().ProgPw != 6 {
			t.Errorf("%s: casella della password", m.ID)
		}
	}
	if b, ok := tdm11Pw("1234567"); ok || !bytes.Equal(b, bytes.Repeat([]byte{0xFF}, 6)) {
		t.Error("password troppo lunga accettata")
	}
	if _, ok := tdm11Pw("12 4"); ok {
		t.Error("password con uno spazio accettata")
	}
}

// noChirpBaseOr: memoria di partenza di un modello (vuota, della sua dimensione)
func noChirpBaseOr(t *testing.T, m *genModel) []byte {
	e := genEmuFor(m, nil)
	if e == nil {
		t.Fatalf("%s: nessuna radio simulata", m.ID)
	}
	return e.image()
}

// TestDR1801Password452: Baofeng DR-1801UV con la password di programmazione
func TestDR1801Password452(t *testing.T) {
	m := genByID["bf-dr1801uv"]
	if m == nil {
		for _, x := range genModels {
			if _, ok := x.Fam.(drFam); ok {
				m = x
			}
		}
	}
	f := m.Fam.(drFam)
	e := f.emu(m, nil).(*drEmu)
	e.pw = "Segreto1"
	bg := context.Background()
	emuRun(e, func() {
		if _, _, err := f.Download(bg, m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "scrivila nella finestra") {
			t.Errorf("senza password: %v", err)
		}
		if _, _, err := f.Download(withProgPw(bg, "segreto1"), m, "COM7", noProg); err == nil || !strings.Contains(err.Error(), "non è quella della radio") {
			t.Errorf("password sbagliata: %v", err)
		}
		got, _, err := f.Download(withProgPw(bg, "Segreto1"), m, "COM7", noProg)
		if err != nil || !bytes.Equal(got, e.image()) {
			t.Fatalf("lettura con la password: %v", err)
		}
		if _, err := f.Upload(withProgPw(bg, "Segreto1"), m, "COM7", got, noProg); err != nil {
			t.Errorf("scrittura con la password: %v", err)
		}
	})
	if drPwOK("123456789") || drPwOK("a b") || !drPwOK("A#1") || m.def().ProgPw != 8 {
		t.Error("regole della password")
	}
}
