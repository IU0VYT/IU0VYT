package main

import "testing"

// TestPutRecFusion454: nel formato F4HWN Fusion 5.x l'attributo del canale è
// di 2 byte (attributo + scanlist) e i byte grezzi di un canale sono 34, non
// 33: PutRec deve usare le lunghezze vere dei tre elementi. Non serve il driver
// esterno: si lavora su una memoria vuota della misura giusta.
func TestPutRecFusion454(t *testing.T) {
	for _, m := range genModels {
		f, ok := m.Fam.(uvk5xFam)
		if !ok {
			continue
		}
		r, a, n := f.recs(0)
		size := f.mem().ByteLen()
		img := make([]byte, size)
		for i := range img {
			img[i] = byte(i*7 + 3)
		}
		raw := f.Rec(m, img, 0)
		if len(raw) != r.ByteLen()+a.ByteLen()+n.ByteLen() {
			t.Fatalf("%s: Rec dà %d byte, gli elementi ne occupano %d", m.ID, len(raw), r.ByteLen()+a.ByteLen()+n.ByteLen())
		}
		f.PutRec(m, img, 1, raw)
		got := f.Rec(m, img, 1)
		if string(got) != string(raw) {
			t.Fatalf("%s: PutRec non ha copiato i byte grezzi (% x invece di % x)", m.ID, got, raw)
		}
		if m.ID == "qs-uvk1-f4hwn5" && a.ByteLen() != 2 {
			t.Fatalf("%s: attributo di %d byte, attesi 2", m.ID, a.ByteLen())
		}
	}
}
