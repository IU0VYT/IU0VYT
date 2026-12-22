//go:build !windows

package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

// 4.73: «Identifica» e la BJ-8300 con TEMPRA (segnalazione di Daniele del
// 21/12/2026: con TEMPRA la radio non veniva riconosciuta e la scheda giusta non
// si apriva). La radio simulata risponde a una sola velocità, come quella vera.
func tpIdentRadio(t *testing.T) (*genModel, *tempraEmu) {
	t.Helper()
	m, img := tpTestImg(t)
	tpMaterialize(img)
	f := m.Fam.(tempraFam)
	if err := f.Set(m, img, 0, &Chan{Name: "PROVA", Rx: 145500000, Tx: 145500000}); err != nil {
		t.Fatal(err)
	}
	return m, f.emu(m, img).(*tempraEmu)
}

// porta su cui la radio capisce solo la velocità baud
func tpAttachAt(t *testing.T, baud int, serve func(p Port)) *[]int {
	t.Helper()
	var tried []int
	old := openPortFunc
	openPortFunc = func(name string, b int) (Port, error) {
		tried = append(tried, b)
		x, y := newPipe()
		x.baud = b
		if b == baud {
			go serve(y)
		} else {
			go func() {
				for {
					if _, err := emuByte(y); err != nil {
						return
					}
				}
			}()
		}
		return x, nil
	}
	t.Cleanup(func() { openPortFunc = old })
	return &tried
}

func tpIdentRun(t *testing.T, port string) map[string]interface{} {
	t.Helper()
	c := newAPIClient(t)
	c.must("identify/start", map[string]string{"port": port})
	st := identWait(c)
	if st["state"] != "done" {
		t.Fatalf("ricerca: %v %v", st["state"], st["error"])
	}
	res := st["result"].(map[string]interface{})
	if res["found"] == true {
		r := c.must("identify/open", nil)
		rad := r["radio"].(map[string]interface{})
		if rad["kind"] != res["kind"] {
			t.Fatalf("scheda aperta %v, riconosciuta %v", rad["kind"], res["kind"])
		}
	}
	return res
}

func TestTempraIdentifica473(t *testing.T) {
	for _, baud := range tpBauds {
		t.Run(itoa447(baud), func(t *testing.T) {
			identFast(t)
			_, e := tpIdentRadio(t)
			tpBaudSeen.Delete("COM8")
			tpAttachAt(t, baud, func(p Port) { _ = e.serve(p) })
			res := tpIdentRun(t, "COM8")
			if res["found"] != true || res["kind"] != tempraID {
				t.Fatalf("a %d baud: %v", baud, res)
			}
			if res["card"] != "bj-8300-tempra" {
				t.Errorf("scheda del catalogo: %v", res["card"])
			}
			if len(e.wrote) != 0 {
				t.Errorf("«Identifica» ha scritto nella radio: %v", e.wrote)
			}
		})
	}
}

// la BJ-8300 con il firmware originale resta la BJ-8300 di sempre
func TestTempraIdentificaOriginale473(t *testing.T) {
	identFast(t)
	btImg, err := datToEEPROM(mustRead(t, sampleDAT))
	if err != nil {
		t.Fatal(err)
	}
	bt := newBtEmu(btImg)
	tpAttachAt(t, 57600, func(p Port) { _ = bt.serve(p) })
	res := tpIdentRun(t, "COM8")
	if res["found"] != true || res["kind"] != kindDAT {
		t.Fatalf("risultato: %v", res)
	}
	if !bytes.Equal(bt.mem[:len(btImg)], btImg) {
		t.Errorf("memoria della radio cambiata")
	}
}

// lettura con la scheda del firmware originale e TEMPRA nella radio: si ferma e
// indica la scheda giusta
func TestTempraSchedaOriginale473(t *testing.T) {
	_, e := tpIdentRadio(t)
	tpAttachAt(t, 57600, func(p Port) { _ = e.serve(p) })
	_, _, err := btReadImage(context.Background(), "COM8", func(int, int, string) {}, nil)
	var te *btTempraErr
	if !errors.As(err, &te) || te.ver != tpEmuVer {
		t.Fatalf("errore: %v", err)
	}
	if _, err := btCheck(context.Background(), "COM8", func(int, int, string) {}); !errors.As(err, &te) {
		t.Fatalf("controllo breve: %v", err)
	}
}

// controllo breve di TEMPRA: non legge la memoria e riconosce il firmware originale
func TestTempraBreve473(t *testing.T) {
	m, e := tpIdentRadio(t)
	tpBaudSeen.Delete("COM8")
	tried := tpAttachAt(t, 115200, func(p Port) { _ = e.serve(p) })
	f := m.Fam.(tempraFam)
	ctx := context.WithValue(context.Background(), tpBaudKey{}, 115200)
	if err := f.quick(ctx, m, "COM8"); err != nil {
		t.Fatalf("controllo breve: %v", err)
	}
	if len(*tried) != 1 || (*tried)[0] != 115200 {
		t.Errorf("velocità provate: %v", *tried)
	}
	old := tpEmuStock
	tpEmuStock = true
	defer func() { tpEmuStock = old }()
	e2 := f.emu(m, bytes.Repeat([]byte{0xFF}, tpImgSize)).(*tempraEmu)
	tpAttachAt(t, 115200, func(p Port) { _ = e2.serve(p) })
	if err := f.quick(ctx, m, "COM8"); err == nil {
		t.Fatalf("firmware originale accettato dal controllo breve")
	}
}

// una scheda del firmware originale con lo stesso saluto (BJ-8300 a 990 canali),
// già nota su quella porta e quindi provata per prima: con TEMPRA nella radio
// «Identifica» deve comunque finire sulla scheda di TEMPRA
func TestTempraIdentificaSchedaNota473(t *testing.T) {
	identFast(t)
	_, e := tpIdentRadio(t)
	tpBaudSeen.Delete("COM8")
	tpAttachAt(t, 57600, func(p Port) { _ = e.serve(p) })
	c := newAPIClient(t)
	c.app.rememberRadio("COM8", "bj-8300-990")
	c.must("identify/start", map[string]string{"port": "COM8"})
	st := identWait(c)
	if st["state"] != "done" {
		t.Fatalf("ricerca: %v %v", st["state"], st["error"])
	}
	res := st["result"].(map[string]interface{})
	if res["found"] != true || res["kind"] != tempraID {
		t.Fatalf("risultato: %v", res)
	}
	// controllo breve della scheda originale: riconosce TEMPRA
	m := genByID["bj-8300-990"]
	ctx := context.WithValue(context.Background(), identRunKey{}, true)
	var te *btTempraErr
	if err := m.Fam.(genQuicker).quick(ctx, m, "COM8"); !errors.As(err, &te) {
		t.Fatalf("controllo breve della scheda originale con TEMPRA: %v", err)
	}
}
