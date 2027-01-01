// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RT83 (4.88; punto 4 dell'ordine dei lavori). Non è in CHIRP, in
// dmrconfig né in qdmr: collegamento e memoria sono scritti da zero dalla scheda
// dei fatti ricavata, per l'interoperabilità, dal programma del costruttore
// «RT83» 1.0.0.0 (scheda in APPOGGIO: ANALISI_Retevis_RT83_2026-12-26.md).
//
// 57600 baud 8N1. Pacchetto nei due versi: 68 cmd op rr sH sL nL nH dati 10
// (cmd = 0F dal PC; somma = complemento della somma a 16 bit delle parole del
// pacchetto con i due byte della somma a zero, riporti ripiegati). Il cavo può
// rimandare indietro ciò che il PC invia: un pacchetto uguale a quello appena
// inviato si scarta.
//   identificativo: rr AA             → 6 caratteri («TYT368»)
//   ingresso:       rr 04, dato 02 (lettura) o 01 (scrittura) → 58 dati
//   lettura:        op 01 rr 02, poi op 04 rr 01 per ogni blocco seguente
//                   → rr 00 + un byte + 64 di memoria (FF = ripeti, F1 = rifiuto)
//   orologio:       rr 88 + anno, mese, giorno, ora, minuti, secondi, giorno
//                   della settimana → rr 01
//   scrittura:      op 01 rr 00 + numero del blocco (byte basso) + 64 byte
//                   → rr 01 (FF = ripeti, F0 = rifiuto)
// La radio va avanti da sola, senza indirizzi; non c'è un pacchetto di chiusura.
//
// Memoria: 112731 byte (1762 blocchi da 64, l'ultimo di 27), scritta per intero
// come fa il programma del costruttore. Qui si toccano soltanto:
//   65850   64 zone da 539 byte: nome (10), numero (1), 16 canali da 33 byte
//   100346  dati aggiuntivi dei canali, 4 byte per posizione dell'elenco
//   105466  GPS dei canali, 2 byte per posizione
//   107611  modo misto dei canali, 5 byte per posizione
// Le zone sono un elenco compatto (numero = posizione + 1; la prima con numero 0
// chiude l'elenco); anche i canali di una zona sono un elenco compatto, e il
// byte 0 di ogni canale è il suo numero nella zona (1-16), non la posizione
// nell'elenco. Posizione di questo programma: (zona − 1) × 16 + numero.
// Canale: 1-10 nome, 11 ricezione e 20 trasmissione (MHz in virgola mobile a
// 64 bit), 30 bit 0 potenza alta, bit 6 digitale, bit 7 banda larga (analogico);
// analogico: tipo del tono nei bit 0-2 del byte 19 (ricezione) e 3-5 del byte 30
// (trasmissione), 1 CTCSS, 2 DCS, 4 DCS invertito, indice nei byte 31 e 32.
// «Solo ricezione» è il bit 2 del terzo byte dei dati aggiuntivi.
//
// La password di lettura e di scrittura è un controllo del solo programma del
// costruttore (la radio gliela consegna e non rifiuta niente): come deciso per
// le altre radio, qui non ferma né la lettura né la scrittura, e resta com'è.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	rt83Size    = 112731
	rt83Block   = 64
	rt83Zones   = 64
	rt83PerZone = 16
	rt83Rec     = 33
	rt83ZoneRec = 11 + rt83PerZone*rt83Rec // 539
	rt83ZoneOff = 65850
	rt83SupOff  = 100346 // 4 byte per posizione
	rt83GpsOff  = 105466 // 2 byte per posizione
	rt83MixOff  = 107611 // 5 byte per posizione
	rt83Name    = 10
	rt83RangeAt = 39
	rt83ID      = "TYT368"
)

// tempi del programma del costruttore (nelle prove si accorciano)
var (
	rt83Wait      = 1800 * time.Millisecond // risposta a un pacchetto
	rt83WriteWait = 2000 * time.Millisecond // conferma di un blocco scritto
	rt83Settle    = 210 * time.Millisecond  // fra l'ingresso e il primo blocco
	rt83Gap       = 5 * time.Millisecond    // fra un blocco letto e l'altro
	rt83Retry     = 50 * time.Millisecond   // prima di ripetere una richiesta
	rt83Tries     = 3
)

// gamme della radio (byte 39): il programma del costruttore accetta le
// frequenze strettamente dentro la gamma. Un canale si può comporre in una
// qualunque delle gamme (rt83InRange); che stia nella gamma di QUELLA radio si
// controlla prima di scrivere (rt83Check), con la memoria letta davanti.
var rt83Ranges = [][2]int64{{400000000, 470000000}, {400000000, 480000000}, {220000000, 260000000}, {136000000, 174000000}, {350000000, 390000000}}

var rt83CTCSS = []int{625, 670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273,
	1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966, 1995, 2035, 2065,
	2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

var rt83DCS = []int{23, 25, 26, 31, 32, 43, 47, 51, 54, 65, 71, 72, 73, 74, 114, 115, 116, 125, 131, 132, 134, 143, 152, 155, 156, 162, 165,
	172, 174, 205, 223, 226, 243, 244, 245, 251, 261, 263, 265, 271, 306, 311, 315, 331, 343, 346, 351, 364, 365, 371, 411, 412, 413, 423,
	431, 432, 445, 464, 465, 466, 503, 506, 516, 532, 546, 565, 606, 612, 624, 627, 631, 632, 654, 662, 664, 703, 712, 723, 731, 732, 734,
	743, 754}

type rt83Fam struct{}

const rt83Note = "Palmare DMR e analogico, 64 zone da 16 canali, 57600 baud. Collega il cavo di programmazione e accendi la radio. " +
	"Protocollo ricavato dal programma del costruttore. Qui si modificano i canali (nome, frequenze, potenza, toni, banda, sola ricezione; per i canali DMR anche codice colore, slot e contatto, nelle colonne della scheda: il contatto che manca viene aggiunto all'elenco della radio, fino a 255), " +
	"i nomi delle zone e alcune impostazioni generali; gli altri contatti, i gruppi, chiavi, liste di scansione e il resto restano quelli della radio. Un canale messo in una zona che non c'è ancora crea le zone che mancano. " +
	"La lettura di tutta la memoria dura circa un minuto. Non provata su una radio vera: prima la sola lettura."

func init() {
	genRegister(&genModel{ID: "rt-rt83", Vendor: "Retevis", Model: "RT83", RClass: "IU0VYT_RT83", Name: "Retevis RT83",
		Slots: rt83Zones * rt83PerZone, First: 1, Zones: rt83Zones, NameMax: rt83Name, Charset: charsetASCII,
		Powers: []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}},
		Bands:  []band{{400000000, 480000000}}, Narrow: true, NoChirp: true,
		DCS: rt83DCS, Baud: 57600, Fam: rt83Fam{}, Digital: "DMR", Notes: rt83Note})
}

func (rt83Fam) imgSize(m *genModel) int            { return rt83Size }
func (rt83Fam) Match(m *genModel, img []byte) bool { return len(img) == rt83Size }
func (rt83Fam) fitBySet()                          {}

// identLast: saluto proprio, in coda a «Identifica»
func (rt83Fam) identLast() {}

func rt83Zone(img []byte, z int) []byte {
	return img[rt83ZoneOff+z*rt83ZoneRec:][:rt83ZoneRec]
}

// rt83Ch: record k (posizione nell'elenco, 0-15) della zona z
func rt83Ch(img []byte, z, k int) []byte { return rt83Zone(img, z)[11+k*rt83Rec:][:rt83Rec] }

// rt83Extra: dati per posizione dell'elenco (aggiuntivi, GPS, modo misto)
func rt83Extra(img []byte, off, size, z, k int) []byte {
	return img[off+(z*rt83PerZone+k)*size:][:size]
}

var rt83Extras = [3][2]int{{rt83SupOff, 4}, {rt83GpsOff, 2}, {rt83MixOff, 5}}

// rt83ZoneCount: zone dell'elenco (numero diverso da zero, dall'inizio)
func rt83ZoneCount(img []byte) int {
	n := 0
	for n < rt83Zones && rt83Zone(img, n)[10] != 0 {
		n++
	}
	return n
}

// rt83Count: canali nell'elenco della zona (fino al primo record vuoto)
func rt83Count(img []byte, z int) int {
	k := 0
	for k < rt83PerZone {
		if no := rt83Ch(img, z, k)[0]; no == 0 || no > rt83PerZone {
			break
		}
		k++
	}
	return k
}

// rt83Find: posizione nell'elenco del canale numero no della zona z (-1 = non c'è)
func rt83Find(img []byte, z, no int) int {
	if z >= rt83ZoneCount(img) {
		return -1
	}
	for k, n := 0, rt83Count(img, z); k < n; k++ {
		if int(rt83Ch(img, z, k)[0]) == no {
			return k
		}
	}
	return -1
}

func rt83Hz(b []byte) int64 {
	f := math.Float64frombits(binary.LittleEndian.Uint64(b))
	if math.IsNaN(f) || f <= 0 || f > 10000 {
		return 0
	}
	return int64(math.Round(f * 1e6))
}

// rt83PutHz: il programma del costruttore scrive il numero letto dal testo con
// cinque decimali: stesso numero, bit per bit
func rt83PutHz(b []byte, hz int64) {
	f, _ := strconv.ParseFloat(fmt.Sprintf("%d.%05d", hz/1000000, hz%1000000/10), 64)
	binary.LittleEndian.PutUint64(b, math.Float64bits(f))
}

func rt83InRange(hz int64) bool {
	for _, r := range rt83Ranges {
		if hz > r[0] && hz < r[1] {
			return true
		}
	}
	return false
}

// rt83StepOK: multipli di 500 Hz o di 6,25 kHz, come ammette il programma del costruttore
func rt83StepOK(hz int64) bool { return hz > 0 && (hz%500 == 0 || hz%6250 == 0) }

func rt83Text(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c < 0x20 || c > 0x7E {
			c = '?' // nomi in cinese (due byte per carattere): non si mostrano
		}
		out = append(out, c)
	}
	return strings.TrimRight(string(out), " ")
}

func rt83ToneDec(kind, idx byte) string {
	switch kind {
	case 1:
		if int(idx) < len(rt83CTCSS) {
			return fmtTone(rt83CTCSS[idx])
		}
	case 2, 4:
		if int(idx) < len(rt83DCS) {
			if kind == 4 {
				return fmt.Sprintf("D%03dI", rt83DCS[idx])
			}
			return fmt.Sprintf("D%03dN", rt83DCS[idx])
		}
	}
	return ""
}

func rt83ToneEnc(t genTone) (kind, idx byte, ok bool) {
	switch t.Mode {
	case "":
		return 0, 0, true
	case "Tone":
		for i, v := range rt83CTCSS {
			if v == t.Hz10 {
				return 1, byte(i), true
			}
		}
	case "DTCS":
		for i, v := range rt83DCS {
			if v == t.Code {
				if t.Inv {
					return 4, byte(i), true
				}
				return 2, byte(i), true
			}
		}
	}
	return 0, 0, false
}

func (rt83Fam) toneOK(t, r genTone) bool {
	_, _, a := rt83ToneEnc(t)
	_, _, b := rt83ToneEnc(r)
	return a && b
}

func (f rt83Fam) Get(m *genModel, img []byte, i int) *Chan {
	if len(img) != rt83Size || i < 0 || i >= rt83Zones*rt83PerZone {
		return nil
	}
	z := i / rt83PerZone
	k := rt83Find(img, z, i%rt83PerZone+1)
	if k < 0 {
		return nil
	}
	r := rt83Ch(img, z, k)
	rx, tx := rt83Hz(r[11:]), rt83Hz(r[20:])
	if rx == 0 {
		return nil
	}
	c := &Chan{Rx: rx, Tx: tx, Name: rt83Text(r[1:11]), Dig: r[30]&0x40 != 0, Power: m.powerSem(1)}
	if r[30]&1 != 0 {
		c.Power = m.powerSem(0)
	}
	if tx == 0 || rt83Extra(img, rt83SupOff, 4, z, k)[2]&0x04 != 0 {
		c.TxOff, c.Tx = true, rx
	}
	if c.Dig {
		c.Narrow = true
		// 4.104: byte 31 del canale digitale: bit 2-5 codice colore, bit 6-7 slot (0 = 1, 1 = 2)
		c.CC = fmt.Sprint(int(r[31] >> 2 & 0x0F))
		if s := r[31] >> 6; s <= 1 {
			c.Slot = int(s) + 1
		}
		c.Contact = rt83Book(img).text(int(r[28]))
	} else {
		c.Narrow = r[30]&0x80 == 0
		c.RxTone = rt83ToneDec(r[19]&7, r[31])
		c.TxTone = rt83ToneDec(r[30]>>3&7, r[32])
	}
	return c
}

// dmrFields (4.104): la scheda ha le colonne «Codice colore», «Slot» e «Contatto»
func (rt83Fam) dmrFields() {}

// 4.104: contatti (programma del costruttore, libreria HCP.Dal: SContact e
// SRadio.GetContact, AddContact, GetValidContactCount, GetMaxContactCttIndex;
// MainFrm.AddAnaContact_Click; controprova sui file di fabbrica «def.dat»):
// 1000 voci da 15 byte a 15350. 0 numero del contatto (un byte, da 1; 0 = voce
// libera); 1 tipo: 4 gruppo, 5 chiamata privata, 6 a tutti (1-3 gli stessi per
// l'analogico); 2-11 nome (al massimo 9 caratteri, zeri in coda); 12-14 numero
// DMR, dal byte basso. Una voce vale se numero del contatto, tipo e numero DMR
// sono diversi da zero. Il canale digitale porta nel byte 28 il NUMERO DEL
// CONTATTO (non la posizione nell'elenco): il programma cerca la prima voce
// che ha quel numero.
// Un contatto nuovo, come nel programma: numero = il più alto in uso + 1, nella
// prima posizione dopo le voci valide. Il numero sta in un byte: oltre 255 non
// si aggiunge. Si aggiunge solo se le voci valide sono in fila dall'inizio (il
// programma scrive il contatto nuovo alla posizione «numero delle voci
// valide»: con un buco finirebbe sopra un altro contatto).
const (
	rt83ContOff  = 15350
	rt83Contacts = 1000
	// numeri ammessi dal programma per gruppi e chiamate private (costanti
	// DIG_OTHCALL_MIN e DIG_OTHCALL_MAX); la chiamata a tutti è 16777215
	rt83MaxCall = 16776415
)

func rt83Book(img []byte) *dmrBook {
	rec := func(k int) []byte { return img[rt83ContOff+k*15:][:15] }
	id := func(r []byte) uint32 { return uint32(r[12]) | uint32(r[13])<<8 | uint32(r[14])<<16 }
	valid := func(k int) bool { r := rec(k); return r[0] != 0 && r[1] != 0 && id(r) != 0 }
	count, top, row := 0, 0, true // voci valide, numero più alto, voci in fila
	for k := 0; k < rt83Contacts; k++ {
		if !valid(k) {
			continue
		}
		if k != count {
			row = false
		}
		count++
		if int(rec(k)[0]) > top {
			top = int(rec(k)[0])
		}
	}
	// le «voci» dell'elenco sono i numeri di contatto da 1 a 255
	b := &dmrBook{n: 255}
	b.entry = func(k int) (byte, uint32, bool) {
		if k+1 > top {
			return 0, 0, false
		}
		for p := 0; p < rt83Contacts; p++ {
			if r := rec(p); int(r[0]) == k+1 {
				if !valid(p) {
					break
				}
				switch r[1] {
				case 4:
					return dmrGroup, id(r), true
				case 5:
					return dmrPrivate, id(r), true
				case 6:
					return dmrAll, id(r), true
				}
				break
			}
		}
		return 0, 0, true // numero già usato o di un tipo che qui non si mostra: non si riassegna
	}
	if !row || count >= rt83Contacts {
		return b
	}
	b.create = func(k int, kind byte, number uint32, name []byte) {
		r := rec(count)
		for j := range r {
			r[j] = 0
		}
		if len(name) > 9 { // nome di 9 caratteri: se «TG n» non ci sta resta il numero
			name = []byte(strconv.FormatUint(uint64(number), 10))
		}
		r[0], r[1] = byte(k+1), map[byte]byte{dmrGroup: 4, dmrPrivate: 5, dmrAll: 6}[kind]
		copy(r[2:11], name)
		r[12], r[13], r[14] = byte(number), byte(number>>8), byte(number>>16)
		count++
		if k+1 > top {
			top = k + 1
		}
	}
	return b
}

// rt83Remove: toglie il record k dall'elenco della zona; i seguenti scalano di
// un posto insieme ai loro dati per posizione (il programma del costruttore fa
// scalare solo i dati GPS e lascia agli altri canali i dati aggiuntivi del
// vicino: qui ogni canale si porta dietro i suoi)
func rt83Remove(img []byte, z, k int) {
	for j := k; j < rt83PerZone-1; j++ {
		copy(rt83Ch(img, z, j), rt83Ch(img, z, j+1))
		for _, e := range rt83Extras {
			copy(rt83Extra(img, e[0], e[1], z, j), rt83Extra(img, e[0], e[1], z, j+1))
		}
	}
	last := rt83PerZone - 1
	for _, b := range append([][]byte{rt83Ch(img, z, last)}, rt83Extra(img, rt83SupOff, 4, z, last),
		rt83Extra(img, rt83GpsOff, 2, z, last), rt83Extra(img, rt83MixOff, 5, z, last)) {
		for x := range b {
			b[x] = 0
		}
	}
}

// rt83Slot: posizione nell'elenco del canale numero no della zona z; se non c'è
// lo crea vuoto in coda (e crea le zone che mancano, in coda all'elenco delle
// zone, con il nome «Zone n» dei file di fabbrica in inglese)
func rt83Slot(img []byte, z, no int) (k int, isNew bool, err error) {
	for nz := rt83ZoneCount(img); nz <= z; nz++ {
		zr := rt83Zone(img, nz)
		for x := range zr {
			zr[x] = 0
		}
		copy(zr, fmt.Sprintf("Zone %d", nz+1))
		zr[10] = byte(nz + 1)
		for k := 0; k < rt83PerZone; k++ {
			for _, e := range rt83Extras {
				b := rt83Extra(img, e[0], e[1], nz, k)
				for x := range b {
					b[x] = 0
				}
			}
		}
	}
	if k = rt83Find(img, z, no); k >= 0 {
		return k, false, nil
	}
	if k = rt83Count(img, z); k >= rt83PerZone {
		return 0, false, fmt.Errorf("canale %d fuori dalla memoria", z*rt83PerZone+no)
	}
	r := rt83Ch(img, z, k)
	for x := range r {
		r[x] = 0
	}
	for _, e := range rt83Extras {
		b := rt83Extra(img, e[0], e[1], z, k)
		for x := range b {
			b[x] = 0
		}
	}
	r[0] = byte(no)
	return k, true, nil
}

// rt83Kind: byte di un canale nuovo, o di un canale che cambia tipo, come li
// mette il programma del costruttore; un canale digitale prende contatto, gruppo
// di ricezione, codice colore e slot dal primo canale digitale che c'è già
func rt83Kind(img []byte, r []byte, dig bool) {
	r[19], r[28], r[29], r[30], r[31], r[32] = 0, 0, 0, 0x02, 0, 0
	if !dig {
		return
	}
	r[19], r[28], r[30], r[31] = 0x01, 0x01, 0x52, 0x04
	for z, nz := 0, rt83ZoneCount(img); z < nz; z++ {
		for k, n := 0, rt83Count(img, z); k < n; k++ {
			if o := rt83Ch(img, z, k); &o[0] != &r[0] && o[30]&0x40 != 0 && rt83Hz(o[11:]) != 0 {
				r[19], r[28], r[29], r[30], r[31] = o[19], o[28], o[29], o[30]&^1, o[31]
				return
			}
		}
	}
}

// rt83Range: gamma dichiarata dalla memoria di una radio (ok = false: memoria
// di lavoro senza il blocco dell'apparecchio, o gamma sconosciuta)
func rt83Range(img []byte) (lo, hi int64, ok bool) {
	if bytes.Equal(img[:rt83RangeAt], make([]byte, rt83RangeAt)) || int(img[rt83RangeAt]) >= len(rt83Ranges) {
		return 0, 0, false
	}
	r := rt83Ranges[img[rt83RangeAt]]
	return r[0], r[1], true
}

// Bands: con la memoria di una radio, la gamma che quella radio dichiara
func (rt83Fam) Bands(m *genModel, img []byte) []band {
	if len(img) == rt83Size {
		if lo, hi, ok := rt83Range(img); ok {
			return []band{{lo, hi}}
		}
	}
	return m.Bands
}

// rt83Check: prima di scrivere, ogni canale dentro la gamma dichiarata dalla radio
func rt83Check(m *genModel, img []byte) error {
	lo, hi, ok := rt83Range(img)
	if !ok {
		return nil
	}
	for i := 0; i < rt83Zones*rt83PerZone; i++ {
		c := rt83Fam{}.Get(m, img, i)
		if c == nil {
			continue
		}
		for _, fr := range []int64{c.Rx, c.Tx} {
			if fr <= lo || fr >= hi {
				return fmt.Errorf("canale %d: %s", i+1,
					fmt.Sprintf("frequenza %s MHz fuori dalla gamma dichiarata dalla radio (%s-%s MHz)", fmtMHz(fr), fmtMHz(lo), fmtMHz(hi)))
			}
		}
	}
	return nil
}

func (f rt83Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if len(img) != rt83Size || i < 0 || i >= rt83Zones*rt83PerZone {
		return fmt.Errorf("canale %d fuori dalla memoria", i+1)
	}
	z, no := i/rt83PerZone, i%rt83PerZone+1
	if c == nil {
		if k := rt83Find(img, z, no); k >= 0 {
			rt83Remove(img, z, k)
		}
		return nil
	}
	var tt, rt genTone
	if !c.Dig {
		var err error
		if tt, err = genToneParse(c.TxTone); err != nil {
			return err
		}
		if rt, err = genToneParse(c.RxTone); err != nil {
			return err
		}
		if !f.toneOK(tt, rt) {
			return fmt.Errorf("tono non disponibile su questa radio")
		}
	}
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	for _, fr := range []int64{c.Rx, tx} {
		if !rt83StepOK(fr) || !rt83InRange(fr) {
			return fmt.Errorf("la radio non può memorizzare la frequenza %s MHz", fmtMHz(fr))
		}
	}
	// 4.104: codice colore, slot e contatto si controllano prima di toccare la
	// memoria. Il contatto vuoto resta quello che c'è (in un canale DMR nuovo
	// quello che mette il programma del costruttore)
	var dmr dmrPlan
	book := rt83Book(img)
	if c.Dig {
		cur := 0
		if kk := rt83Find(img, z, no); kk >= 0 {
			if old := rt83Ch(img, z, kk); old[30]&0x40 != 0 {
				cur = int(old[28])
			}
		}
		if kind, num, _, perr := dmrCallParse(c.Contact); perr == nil && (kind == dmrGroup || kind == dmrPrivate) && num > rt83MaxCall {
			return fmt.Errorf("canale %d: la radio accetta numeri di gruppo e di chiamata privata fino a %d", i+1, rt83MaxCall)
		}
		var err error
		if dmr, err = book.check(i, true, cur, c); err != nil {
			return err
		}
		if c.Contact == "" {
			dmr.call.keep = true
		}
	}
	k, isNew, err := rt83Slot(img, z, no)
	if err != nil {
		return err
	}
	r := rt83Ch(img, z, k)
	if isNew || (r[30]&0x40 != 0) != c.Dig {
		rt83Kind(img, r, c.Dig)
	}
	if c.Dig {
		// senza dati restano quelli della riga (per un canale nuovo: quelli del primo
		// canale digitale della radio, altrimenti codice colore 1 e slot 1)
		if dmr.cc >= 0 {
			r[31] = r[31]&^0x3C | byte(dmr.cc)<<2
		}
		if dmr.slot != 0 {
			r[31] = r[31]&^0xC0 | byte(dmr.slot-1)<<6
		}
		if !dmr.call.keep {
			r[28] = byte(book.apply(dmr.call))
		}
	}
	name := asciiName(c.Name)
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("CH %d", i+1)
	}
	if len(name) > rt83Name {
		name = name[:rt83Name]
	}
	copy(r[1:11], make([]byte, rt83Name))
	copy(r[1:11], name)
	rt83PutHz(r[11:], c.Rx)
	rt83PutHz(r[20:], tx)
	if m.powerIndex(c.Power) == 0 {
		r[30] |= 1
	} else {
		r[30] &^= 1
	}
	if !c.Dig {
		if c.Narrow {
			r[30] &^= 0x80
		} else {
			r[30] |= 0x80
		}
		rk, ri, _ := rt83ToneEnc(rt)
		tk, ti, _ := rt83ToneEnc(tt)
		r[19] = r[19]&^7 | rk
		r[30] = r[30]&^0x38 | tk<<3
		r[31], r[32] = ri, ti
	}
	sup := rt83Extra(img, rt83SupOff, 4, z, k)
	if c.TxOff {
		sup[2] |= 0x04
	} else {
		sup[2] &^= 0x04
	}
	r[0] = byte(no)
	return nil
}

// Rec: record del canale con i suoi dati per posizione (aggiuntivi, GPS, modo
// misto), per conservarli negli spostamenti; nil se la posizione è vuota
func (f rt83Fam) Rec(m *genModel, img []byte, i int) []byte {
	if len(img) != rt83Size || i < 0 || i >= rt83Zones*rt83PerZone {
		return nil
	}
	z := i / rt83PerZone
	k := rt83Find(img, z, i%rt83PerZone+1)
	if k < 0 {
		return make([]byte, rt83Rec+11)
	}
	out := append([]byte{}, rt83Ch(img, z, k)...)
	for _, e := range rt83Extras {
		out = append(out, rt83Extra(img, e[0], e[1], z, k)...)
	}
	return out
}

func (f rt83Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != rt83Rec+11 || len(img) != rt83Size || i < 0 || i >= rt83Zones*rt83PerZone {
		return
	}
	z, no := i/rt83PerZone, i%rt83PerZone+1
	if raw[0] == 0 || raw[0] > rt83PerZone {
		if k := rt83Find(img, z, no); k >= 0 {
			rt83Remove(img, z, k)
		}
		return
	}
	k, _, err := rt83Slot(img, z, no)
	if err != nil {
		return
	}
	copy(rt83Ch(img, z, k), raw[:rt83Rec])
	rt83Ch(img, z, k)[0] = byte(no)
	p := rt83Rec
	for _, e := range rt83Extras {
		copy(rt83Extra(img, e[0], e[1], z, k), raw[p:p+e[1]])
		p += e[1]
	}
}

// ZoneNames, SetZoneNames (zoneNamer): le zone che ci sono si possono
// rinominare. Un nome in cinese si mostra con «?» e resta com'è finché non lo
// si cambia.
func (rt83Fam) ZoneNames(m *genModel, img []byte) ([]string, int, bool) {
	if len(img) != rt83Size {
		return nil, 0, false
	}
	n := rt83ZoneCount(img)
	if n == 0 {
		return nil, 0, false
	}
	names := make([]string, n)
	for z := range names {
		names[z] = rt83Text(rt83Zone(img, z)[:rt83Name])
	}
	return names, rt83Name, true
}

func (f rt83Fam) SetZoneNames(m *genModel, img []byte, names []string) error {
	cur, _, ok := f.ZoneNames(m, img)
	if !ok {
		return fmt.Errorf("nella memoria non ci sono zone")
	}
	if len(names) != len(cur) {
		return fmt.Errorf("servono %d nomi, ricevuti %d", len(cur), len(names))
	}
	for z, n := range names {
		n = strings.TrimSpace(n)
		if n == cur[z] {
			names[z] = n
			continue
		}
		bad := n == "" || len([]rune(n)) > rt83Name
		for _, c := range n {
			if c < 0x20 || c > 0x7E {
				bad = true
			}
		}
		if bad {
			return fmt.Errorf("zona %d: il nome deve avere da 1 a %d caratteri (lettere senza accenti, cifre e simboli)", z+1, rt83Name)
		}
		names[z] = n
	}
	for z, n := range names {
		if n != cur[z] {
			zr := rt83Zone(img, z)
			copy(zr[:rt83Name], make([]byte, rt83Name))
			copy(zr[:rt83Name], n)
		}
	}
	return nil
}

// ---------------------------------------------------------------- via cavo

// rt83Sum: somma di controllo di un pacchetto (i byte 4 e 5 contano zero)
func rt83Sum(p []byte) uint16 {
	var s uint32
	for i := 0; i < len(p); i += 2 {
		w := uint32(0)
		if i != 4 {
			w = uint32(p[i]) << 8
			if i+1 < len(p) {
				w |= uint32(p[i+1])
			}
		}
		s += w
	}
	for s>>16 != 0 {
		s = s&0xFFFF + s>>16
	}
	return ^uint16(s)
}

func rt83Pkt(op, rr byte, data []byte) []byte {
	p := append([]byte{0x68, 0x0F, op, rr, 0, 0, byte(len(data)), byte(len(data) >> 8)}, data...)
	p = append(p, 0x10)
	s := rt83Sum(p)
	p[4], p[5] = byte(s>>8), byte(s)
	return p
}

// rt83Reply: un pacchetto valido della radio. Si scartano i byte che non sono
// un pacchetto e il pacchetto uguale a quello appena inviato (eco del cavo):
// senza una radio la lettura finisce per tempo scaduto.
// errRT83Bad: è arrivato un pacchetto, ma non è buono (somma o coda sbagliate)
var errRT83Bad = rErr("risposta inattesa della radio")

func (s *rawSess) rt83Reply(sent []byte, wait time.Duration) (rr byte, data []byte, err error) {
	end := time.Now().Add(wait)
	fail := func() (byte, []byte, error) {
		if s.ctx.Err() != nil {
			return 0, nil, errCancelled
		}
		return 0, nil, rErr("la radio non risponde")
	}
	head := make([]byte, 8)
	have := 0
	for skipped := 0; ; {
		left := time.Until(end)
		if left <= 0 || skipped > 40000 {
			return fail()
		}
		if err := s.p.ReadFull(s.ctx, head[have:], left); err != nil {
			return fail()
		}
		n := int(binary.LittleEndian.Uint16(head[6:]))
		okOp := head[2] <= 2 || head[2] == 4 || head[2] == 0x11 || head[2] == 0x12
		if head[0] != 0x68 || head[1] < 1 || head[1] > 0x21 || !okOp || n > 512 {
			copy(head, head[1:])
			have = 7
			skipped++
			continue
		}
		rest := make([]byte, n+1)
		if left = time.Until(end); left <= 0 {
			return fail()
		}
		if err := s.p.ReadFull(s.ctx, rest, left); err != nil {
			return fail()
		}
		pkt := append(append([]byte{}, head...), rest...)
		have = 0
		if bytes.Equal(pkt, sent) {
			continue // eco del cavo
		}
		if rest[n] != 0x10 || rt83Sum(pkt) != uint16(head[4])<<8|uint16(head[5]) {
			return 0, nil, errRT83Bad
		}
		return head[3], rest[:n], nil
	}
}

// rt83Ask: invia un pacchetto e aspetta la risposta; ripete se la radio tace o
// risponde con un pacchetto rovinato
func (s *rawSess) rt83Ask(op, rr byte, data []byte, wait time.Duration, tries int) (byte, []byte, error) {
	var err error
	p := rt83Pkt(op, rr, data)
	for try := 0; try < tries; try++ {
		if try > 0 {
			if e := s.sleep(rt83Retry); e != nil {
				return 0, nil, errCancelled
			}
		}
		if err = s.send(p); err != nil {
			return 0, nil, err
		}
		var r byte
		var d []byte
		if r, d, err = s.rt83Reply(p, wait); err == nil || err == errCancelled {
			return r, d, err
		}
	}
	return 0, nil, err
}

// rt83Start: identificativo e ingresso (mode 2 = lettura, 1 = scrittura), come
// il programma del costruttore
func (s *rawSess) rt83Start(m *genModel, mode byte) error {
	tries := rt83Tries
	if inIdentify(s.ctx) {
		tries = 1 // «Identifica» prova un saluto alla volta
	}
	_ = s.p.Purge()
	_, id, err := s.rt83Ask(1, 0xAA, nil, rt83Wait, tries)
	if err != nil {
		return err
	}
	if len(id) < 6 {
		return rErr("risposta inattesa della radio (% X)", id)
	}
	if got := strings.Trim(string(id[:6]), "\x00? "); got != rt83ID {
		return rErr("modello errato: la radio si identifica come %s (attesa %s)", cleanText([]byte(got)), m.Name)
	}
	_, d, err := s.rt83Ask(1, 0x04, []byte{mode}, rt83Wait, rt83Tries)
	if err != nil {
		return err
	}
	if len(d) != 58 {
		return rErr("la radio ha rifiutato la modalità di programmazione")
	}
	return nil
}

func (f rt83Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	prog(0, rt83Size, "Collegamento con la radio…")
	if err := s.rt83Start(m, 2); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	// il programma del costruttore chiede l'ingresso una seconda volta, poi aspetta
	if _, d, err := s.rt83Ask(1, 0x04, []byte{2}, rt83Wait, rt83Tries); err != nil || len(d) != 58 {
		if err == nil {
			err = rErr("la radio ha rifiutato la modalità di programmazione")
		}
		return nil, "", genFail("Identificazione", err)
	}
	if err := s.sleep(rt83Settle); err != nil {
		return nil, "", errCancelled
	}
	img := make([]byte, 0, rt83Size)
	op, ask := byte(1), byte(2)
	for len(img) < rt83Size {
		prog(len(img), rt83Size, "Lettura…")
		want := rt83Size - len(img)
		if want > rt83Block {
			want = rt83Block
		}
		var d []byte
		req := ask
		for try := 0; ; try++ {
			// la richiesta «blocco successivo» fa avanzare la radio: se la radio
			// tace non si ripete (si aspetta soltanto, come il programma del
			// costruttore); se la risposta è rovinata si chiede di ripeterla (FF)
			var rr byte
			rr, d, err = s.rt83Ask(op, req, nil, time.Duration(rt83Tries)*rt83Wait, 1)
			if err != nil && err != errRT83Bad {
				return nil, "", genFail("Lettura", err)
			}
			if err == nil && rr == 0 && (len(d) == want+1 || len(d) == rt83Block+1) {
				break
			}
			if rr == 0xF1 || try >= rt83Tries-1 {
				return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X non riuscita", len(img)/rt83Block))
			}
			req = 0xFF // la radio chiede di ripetere (o la risposta non è un blocco)
		}
		img = append(img, d[1:1+want]...)
		op, ask = 4, 1
		if err := s.sleep(rt83Gap); err != nil {
			return nil, "", errCancelled
		}
	}
	prog(rt83Size, rt83Size, "Lettura completata")
	return img, "", nil
}

// rt83Now: ora per l'orologio della radio (nelle prove è fissa)
var rt83Now = time.Now

func (f rt83Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != rt83Size {
		return "", fmt.Errorf("immagine della memoria non valida (%d byte)", len(img))
	}
	if _, _, ok := rt83Range(img); !ok {
		// dentro la memoria ci sono modello, gamma e identificativi di QUELLA radio
		return "", fmt.Errorf("questa memoria non è stata letta da una radio: leggi prima la radio, poi modifica e scrivi")
	}
	if err := rt83Check(m, img); err != nil {
		return "", err
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	prog(0, rt83Size, "Collegamento con la radio…")
	if err := s.rt83Start(m, 1); err != nil {
		return "", genFail("Identificazione", err)
	}
	// orologio della radio, come il programma del costruttore prima di scrivere
	t := rt83Now()
	clock := []byte{byte(t.Year() - 2000), byte(t.Month()), byte(t.Day()), byte(t.Hour()), byte(t.Minute()), byte(t.Second()), byte(t.Weekday())}
	if rr, _, err := s.rt83Ask(1, 0x88, clock, rt83WriteWait, rt83Tries); err != nil || rr != 1 {
		if err == nil {
			err = rErr("la radio ha rifiutato la modalità di programmazione")
		}
		return "", genFail("Scrittura", err)
	}
	for a := 0; a < rt83Size; a += rt83Block {
		prog(a, rt83Size, "Scrittura…")
		e := a + rt83Block
		if e > rt83Size {
			e = rt83Size
		}
		body := append([]byte{byte(a / rt83Block)}, img[a:e]...)
		req := byte(0)
		for try := 0; ; try++ {
			rr, _, err := s.rt83Ask(1, req, body, rt83WriteWait, rt83Tries)
			if err != nil {
				return "", genFail("Scrittura", err)
			}
			if rr == 1 {
				break
			}
			if rr == 0xF0 || try >= rt83Tries-1 {
				return "", genFail("Scrittura", rErr("la radio non ha confermato il blocco 0x%04X", a/rt83Block))
			}
			req = 0xFF
		}
	}
	prog(rt83Size, rt83Size, "Scrittura completata")
	return "", nil
}
