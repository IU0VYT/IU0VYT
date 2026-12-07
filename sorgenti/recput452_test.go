//go:build !windows

package main

import (
	"fmt"
	"testing"
)

// TestRecPutRec452: i byte grezzi di un canale (Rec) devono poter essere messi
// in un'altra posizione (PutRec) senza errori: è quello che fa genWrite quando
// un canale viene spostato. Per ogni modello con un'immagine di prova di CHIRP
// (serve CHIRP_DIR) o con una radio simulata.
var recPutTxOff = map[string]bool{"BTECH GMRS-50X1": true, "Baofeng GM-15 Pro": true, "Radioddity GM-30 (GMRS)": true, "Radioddity MU-5 (MURS)": true}

func TestRecPutRec452(t *testing.T) {
	n, bad := 0, 0
	for _, m := range genModels {
		m := m
		t.Run(m.ID, func(t *testing.T) {
			var img []byte
			if !m.NoChirp {
				img = loadImg(t, chirpImageFor(t, m))
			} else {
				img = noChirpBase(t, m)
			}
			if len(img) == 0 {
				t.Skip("nessuna immagine")
			}
			locked := func(i int) bool {
				if lk, ok := m.Fam.(interface{ lockedSlot(*genModel, int) bool }); ok && lk.lockedSlot(m, i) {
					return true
				}
				lk, ok := m.Fam.(interface {
					lockedSlotImg(*genModel, []byte, int) bool
				})
				return ok && lk.lockedSlotImg(m, img, i)
			}
			src := -1
			for i := 0; i < m.Slots && src < 0; i++ {
				if m.Fam.Get(m, img, i) != nil {
					src = i
				}
			}
			if src < 0 {
				// immagine senza canali: se ne scrive uno
				for i := 0; i < m.Slots && src < 0; i++ {
					if locked(i) {
						continue
					}
					f := m.Bands[0].Lo + 1000000
					if m.Fam.Set(m, img, i, &Chan{Rx: f, Tx: f, Power: m.Powers[0].Sem, Scan: true}) == nil && m.Fam.Get(m, img, i) != nil {
						src = i
					}
				}
			}
			if src < 0 {
				t.Skip("nessun canale nell'immagine")
			}
			dst := -1
			for i := m.Slots - 1; i >= 0; i-- {
				if i != src && !locked(i) {
					dst = i
					break
				}
			}
			if dst < 0 {
				t.Skip("nessuna posizione libera")
			}
			if m.Name == "Icom IC-W32A" || m.Name == "Icom IC-W32E" {
				dst = 99 // le due metà della radio hanno gamme diverse: si resta nella prima
				if dst == src {
					dst = 98
				}
			}
			n++
			err := func() (err error) {
				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf("panic: %v", r)
					}
				}()
				raw := m.Fam.Rec(m, img, src)
				if len(raw) != len(m.Fam.Rec(m, img, dst)) {
					return nil // genWrite non chiama PutRec
				}
				out := append([]byte{}, img...)
				m.Fam.PutRec(m, out, dst, raw)
				want := m.Fam.Get(m, img, src)
				if err := m.Fam.Set(m, out, dst, want); err != nil {
					return fmt.Errorf("Set dopo PutRec: %v", err)
				}
				got := m.Fam.Get(m, out, dst)
				if got == nil {
					return fmt.Errorf("canale spostato vuoto")
				}
				a, b := *want, *got
				a.Raw, b.Raw = "", ""
				if recPutTxOff[m.Name] {
					// radio GMRS / MURS: fuori dalle posizioni dei canali fissi si riceve soltanto
					b.TxOff = a.TxOff
				}
				if a != b {
					return fmt.Errorf("canale spostato diverso:\n  prima %+v\n  dopo  %+v", a, b)
				}
				return nil
			}()
			if err != nil {
				bad++
				t.Errorf("%s: da %d a %d: %v", m.Name, src, dst, err)
			}
		})
	}
	t.Logf("%d modelli provati, %d con errori", n, bad)
}
