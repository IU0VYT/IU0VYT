// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis RA619, PMR446 (4.103): i 16 canali.
//
// Scritto da zero dalle schede APPOGGIO\ANALISI_Retevis_RA619_*.md, ricavate dal
// programma del costruttore («RA619», versione 1.01). Qui non c'è codice suo.
//
// Collegamento: 9600 baud, 8N1.
//   - saluto: i sei caratteri «PROT82»; la radio conferma con 06;
//   - «M» e 02: la radio manda 8 byte di identificazione;
//   - «R» 0D 20 10: la riga con la parola d'ordine di programmazione. Il programma
//     del costruttore la legge sempre in questo punto e poi la confronta con quella
//     scritta dall'utente: è un controllo suo, non della radio. Qui la riga si chiede
//     (è il dialogo) e si scarta: non si conserva e non ferma né lettura né scrittura;
//   - «R» + indirizzo (2 byte) + 10: la radio risponde con 20 byte, 4 di intestazione
//     e 16 di dati;
//   - «W» + indirizzo (2 byte) + 10 + 16 byte: la radio conferma con 06;
//   - «E»: fine.
//
// Memoria: righe di 16 byte; il canale n sta all'indirizzo 16 × (n − 1).
//   0-3   frequenza di ricezione, BCD a rovescio, in decine di Hz
//   4-7   frequenza di trasmissione, uguale
//   8-9   tono di ricezione: BCD a rovescio in decimi di Hz; per i DCS le tre cifre
//         del codice con 80 (normale) o C0 (invertito) nel secondo byte; secondo
//         byte FF = nessun tono
//   10-11 tono di trasmissione, uguale
//   12    opzioni del canale. Capiti dal programma del costruttore: 10 = banda larga
//         (0 = stretta), 08 = canale nella scansione («Add»; 0 = «Del»), 06 = blocco
//         su canale occupato (0 spento). I bit 20 e 01 sono due interruttori non
//         ancora riconosciuti; C0 non risulta usato
//   13-15 NON ancora capiti
//
// Scelte di prudenza (la radio non è stata provata dal vero):
//   - si leggono e si scrivono solo le 16 righe dei canali; il resto della memoria
//     (impostazioni, parola d'ordine, righe di servizio) non si chiede e non si tocca;
//   - di un canale si cambiano solo frequenze, toni e il bit della scansione; tutti
//     gli altri bit del byte 12 e i byte 13-15 restano quelli della radio, riletti
//     subito prima di scrivere;
//   - un canale vuoto non si crea e un canale esistente non si cancella: senza
//     conoscere le opzioni non si saprebbe che cosa scrivere nei byte 12-15;
//   - si scrive solo un file letto da una radio, e solo le righe cambiate.

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

const (
	ra619Slots   = 16
	ra619IDLen   = 8
	ra619MarkAt  = 8 // 1 = memoria letta da una radio
	ra619ChanAt  = 9
	ra619Size    = ra619ChanAt + 16*ra619Slots
	ra619PwdRow  = 0x0D20
	ra619Wait    = time.Second
	ra619ScanBit = 0x08 // byte 12: canale nella scansione
	ra619Note    = "Radio PMR446 con 16 canali, senza nomi; protocollo ricavato dal programma del costruttore. Si leggono i canali e si cambiano frequenze, toni e scansione di quelli che la radio ha già; " +
		"potenza, banda e impostazioni restano quelle della radio. Un canale vuoto non si crea e un canale non si cancella. Si scrive solo un file letto dalla radio. " +
		"Non provata su una radio vera: prima la sola lettura."
)

type ra619Fam struct{}

func init() {
	genRegister(&genModel{ID: "rt-ra619", Vendor: "Retevis", Model: "RA619", Name: "Retevis RA619 (PMR446)", NoChirp: true,
		Slots: ra619Slots, First: 1, NameMax: 0, Powers: []genPower{{"Predefinita", 0.5, 0}},
		Bands:  []band{{446000000, 446200000}},
		Narrow: true, HasScan: true, NoTxOff: true, DCS: dtcsCodes, Baud: 9600, Fam: ra619Fam{}, Notes: ra619Note})
}

func (ra619Fam) imgSize(m *genModel) int { return ra619Size }
func (ra619Fam) blankImg(m *genModel) []byte {
	img := bytes.Repeat([]byte{0xFF}, ra619Size)
	copy(img, make([]byte, ra619ChanAt))
	return img
}
func (ra619Fam) Match(m *genModel, img []byte) bool { return false }

// noIdent: gli 8 byte di identificazione non sono noti in anticipo (il programma del
// costruttore li confronta con quelli che ha già letto, non con un valore fisso)
func (ra619Fam) noIdent() {}

func ra619Row(img []byte, i int) []byte {
	o := ra619ChanAt + 16*i
	return img[o : o+16]
}

func (ra619Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, ra619Row(img, i)...)
}
func (ra619Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) >= 16 {
		copy(ra619Row(img, i), raw[:16])
	}
}

var ra619Empty4 = []byte{0xFF, 0xFF, 0xFF, 0xFF}

// ra619FreqDec: quattro byte BCD a rovescio in decine di Hz; ok = false se non sono cifre
func ra619FreqDec(b []byte) (hz int64, ok bool) {
	for k := 3; k >= 0; k-- {
		if b[k]>>4 > 9 || b[k]&0x0F > 9 {
			return 0, false
		}
		hz = hz*100 + bcdByte(b[k])
	}
	return hz * 10, hz > 0
}

func ra619FreqEnc(dst []byte, hz int64) {
	v := hz / 10
	for k := 0; k < 4; k++ {
		dst[k] = decToBCD(v % 100)
		v /= 100
	}
}

// ra619ToneDec: ok = false se i due byte non sono un tono riconoscibile
func ra619ToneDec(b []byte) (t genTone, ok bool) {
	if b[1] == 0xFF {
		return genTone{}, true
	}
	hi := b[1] & 0x3F
	if b[0]>>4 > 9 || b[0]&0x0F > 9 || hi>>4 > 9 || hi&0x0F > 9 {
		return genTone{}, false
	}
	v := int(bcdByte(hi))*100 + int(bcdByte(b[0]))
	switch b[1] >> 6 {
	case 0:
		return genTone{Mode: "Tone", Hz10: v}, v > 0
	case 2:
		return genTone{Mode: "DTCS", Code: v}, true
	case 3:
		return genTone{Mode: "DTCS", Code: v, Inv: true}, true
	}
	return genTone{}, false
}

func ra619ToneEnc(dst []byte, t genTone) {
	switch t.Mode {
	case "Tone":
		dst[0], dst[1] = decToBCD(int64(t.Hz10)%100), decToBCD(int64(t.Hz10)/100%100)
	case "DTCS":
		dst[0], dst[1] = decToBCD(int64(t.Code)%100), decToBCD(int64(t.Code)/100%100)
		if t.Inv {
			dst[1] |= 0xC0
		} else {
			dst[1] |= 0x80
		}
	default:
		dst[0], dst[1] = 0xFF, 0xFF
	}
}

func (f ra619Fam) Get(m *genModel, img []byte, i int) *Chan {
	if i < 0 || i >= m.Slots || len(img) < ra619Size {
		return nil
	}
	r := ra619Row(img, i)
	rx, ok := ra619FreqDec(r[0:4])
	if !ok {
		return nil
	}
	c := &Chan{Rx: rx, Tx: rx, Narrow: r[12]&0x10 == 0, Scan: r[12]&ra619ScanBit != 0, Power: m.powerSem(0)}
	if bytes.Equal(r[4:8], ra619Empty4) {
		c.TxOff = true
	} else if tx, ok := ra619FreqDec(r[4:8]); ok {
		c.Tx = tx
	}
	if t, ok := ra619ToneDec(r[8:10]); ok {
		c.RxTone = t.String()
	}
	if t, ok := ra619ToneDec(r[10:12]); ok {
		c.TxTone = t.String()
	}
	return c
}

// Set cambia solo ciò che è diverso dal canale che c'è già: frequenze (byte 0-7),
// toni (byte 8-11) e il bit della scansione (byte 12). La larghezza di banda si
// mostra ma non si cambia: è una PMR446. Il resto dei byte 12-15 non si tocca mai
func (f ra619Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if i < 0 || i >= m.Slots || len(img) < ra619Size {
		return fmt.Errorf("posizione %d fuori dalla memoria", i+1)
	}
	old := f.Get(m, img, i)
	if c == nil {
		if old == nil {
			return nil
		}
		return fmt.Errorf("il canale %d della %s non si può cancellare: il programma non conosce ancora le opzioni di questa radio", i+1, m.Name)
	}
	if old == nil {
		return fmt.Errorf("il canale %d della %s è vuoto nella radio: per ora si modificano solo i canali che la radio ha già", i+1, m.Name)
	}
	if c.Rx%10 != 0 || c.Tx%10 != 0 {
		return fmt.Errorf("frequenza non rappresentabile (passo di 10 Hz)")
	}
	if c.TxOff && !old.TxOff {
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	r := ra619Row(img, i)
	if c.Rx != old.Rx {
		ra619FreqEnc(r[0:4], c.Rx)
	}
	if !c.TxOff && (old.TxOff || c.Tx != old.Tx) {
		ra619FreqEnc(r[4:8], c.Tx)
	}
	if ot, ok := ra619ToneDec(r[8:10]); !ok || ot != rt {
		ra619ToneEnc(r[8:10], rt)
	}
	if ot, ok := ra619ToneDec(r[10:12]); !ok || ot != tt {
		ra619ToneEnc(r[10:12], tt)
	}
	if c.Scan != old.Scan {
		r[12] ^= ra619ScanBit
	}
	return nil
}

// Locked: messaggi chiari prima di arrivare alla scrittura
func (f ra619Fam) Locked(m *genModel, i int, old, want *Chan) error {
	switch {
	case old == nil && want != nil:
		return fmt.Errorf("il canale %d della %s è vuoto nella radio: per ora si modificano solo i canali che la radio ha già", i+1, m.Name)
	case old != nil && want == nil:
		return fmt.Errorf("il canale %d della %s non si può cancellare: il programma non conosce ancora le opzioni di questa radio", i+1, m.Name)
	case old != nil && want != nil && want.TxOff && !old.TxOff:
		return fmt.Errorf("questa radio non permette di disabilitare la trasmissione sul canale")
	}
	return nil
}

// ---- collegamento

type ra619Sess struct {
	*rawSess
	echo bool // il cavo restituisce i byte inviati
}

// ask: invia e legge n byte di risposta (scartando l'eco, se il cavo lo fa)
func (s *ra619Sess) ask(cmd []byte, n int) ([]byte, error) {
	if err := s.send(cmd); err != nil {
		return nil, err
	}
	if s.echo {
		if e := readUpTo(s.ctx, s.p, len(cmd), ra619Wait); len(e) != len(cmd) {
			if s.ctx.Err() != nil {
				return nil, errCancelled
			}
			return nil, rErr("la radio non risponde")
		}
	}
	d := readUpTo(s.ctx, s.p, n, ra619Wait)
	if s.ctx.Err() != nil {
		return nil, errCancelled
	}
	return d, nil
}

// open: saluto, identificazione e riga della parola d'ordine (letta e scartata)
func (f ra619Fam) open(ctx context.Context, m *genModel, port string) (*ra619Sess, []byte, error) {
	rs, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, nil, err
	}
	s := &ra619Sess{rawSess: rs}
	fail := func(err error) (*ra619Sess, []byte, error) {
		_ = s.send([]byte{'E'})
		s.p.Close()
		if err == errCancelled {
			return nil, nil, err
		}
		return nil, nil, genFail("Identificazione", err)
	}
	if err := s.sleep(100 * time.Millisecond); err != nil {
		s.p.Close()
		return nil, nil, err
	}
	magic := []byte("PROT82")
	if err := s.send(magic); err != nil {
		s.p.Close()
		return nil, nil, err
	}
	b := readUpTo(ctx, s.p, 1, ra619Wait)
	if ctx.Err() != nil {
		return fail(errCancelled)
	}
	if len(b) == 1 && b[0] == magic[0] {
		// il cavo restituisce ciò che si invia: scarta il resto del saluto e ricordalo
		if rest := readUpTo(ctx, s.p, len(magic)-1, ra619Wait); !bytes.Equal(rest, magic[1:]) {
			return fail(rErr("risposta della radio non riconosciuta: non è una %s %s", m.Vendor, m.Model))
		}
		s.echo = true
		b = readUpTo(ctx, s.p, 1, ra619Wait)
		if ctx.Err() != nil {
			return fail(errCancelled)
		}
	}
	switch {
	case len(b) == 0:
		return fail(rErr("la radio non risponde"))
	case b[0] != 0x06:
		return fail(rErr("risposta della radio non riconosciuta (%02X): non è una %s %s", b[0], m.Vendor, m.Model))
	}
	id, err := s.ask([]byte{'M', 0x02}, ra619IDLen)
	if err != nil {
		return fail(err)
	}
	if len(id) != ra619IDLen {
		return fail(rErr("identificazione incompleta (%d byte invece di %d)", len(id), ra619IDLen))
	}
	if _, err := s.read(ra619PwdRow); err != nil {
		return fail(err)
	}
	return s, id, nil
}

func (s *ra619Sess) read(a int) ([]byte, error) {
	d, err := s.ask([]byte{'R', byte(a >> 8), byte(a), 16}, 20)
	if err != nil {
		return nil, err
	}
	if len(d) != 20 {
		return nil, rErr("lettura del blocco 0x%04X non riuscita", a)
	}
	return d[4:], nil
}

func (f ra619Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	prog(0, ra619Slots, "Collegamento con la radio…")
	s, id, err := f.open(ctx, m, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	img := f.blankImg(m)
	copy(img, id)
	img[ra619MarkAt] = 1
	for i := 0; i < ra619Slots; i++ {
		prog(i, ra619Slots, "Lettura…")
		d, err := s.read(16 * i)
		if err != nil {
			_ = s.send([]byte{'E'})
			if err == errCancelled {
				return nil, "", err
			}
			return nil, "", genFail("Lettura", err)
		}
		copy(ra619Row(img, i), d)
	}
	_ = s.send([]byte{'E'})
	prog(ra619Slots, ra619Slots, "Lettura completata")
	return img, "", nil
}

func (f ra619Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < ra619Size {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(img), ra619Size)
	}
	if img[ra619MarkAt] != 1 {
		return "", rErr("questa scheda non è stata letta da una radio: niente è stato scritto. Leggi prima la radio e modifica i suoi canali")
	}
	prog(0, 2*ra619Slots, "Collegamento con la radio…")
	s, id, err := f.open(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	stop := func(err error) (string, error) {
		_ = s.send([]byte{'E'})
		if err == errCancelled {
			return "", err
		}
		return "", genFail("Scrittura", err)
	}
	if !bytes.Equal(id, img[:ra619IDLen]) {
		return stop(rErr("la radio collegata non è quella da cui è stato letto questo file (identificazione diversa): niente è stato scritto. Leggi prima la radio"))
	}
	// le 16 righe come sono adesso nella radio: servono per scrivere solo ciò che
	// cambia e per conservare i byte 12-15 di ogni canale
	type rowW struct {
		a int
		d []byte
	}
	var todo []rowW
	for i := 0; i < ra619Slots; i++ {
		prog(i, 2*ra619Slots, "Lettura…")
		cur, err := s.read(16 * i)
		if err != nil {
			return stop(err)
		}
		want := ra619Row(img, i)
		if bytes.Equal(want[:12], cur[:12]) && (want[12]^cur[12])&ra619ScanBit == 0 {
			continue
		}
		_, has := ra619FreqDec(cur[0:4])
		_, wants := ra619FreqDec(want[0:4])
		switch {
		case !wants:
			return stop(rErr("il canale %d nel file è vuoto e nella radio no: su questa radio i canali non si cancellano. Niente è stato scritto", i+1))
		case !has:
			return stop(rErr("il canale %d è vuoto nella radio: per ora si modificano solo i canali che la radio ha già. Niente è stato scritto", i+1))
		}
		row := append(append([]byte{}, want[:12]...), cur[12:16]...)
		row[12] = cur[12]&^ra619ScanBit | want[12]&ra619ScanBit
		todo = append(todo, rowW{16 * i, row})
	}
	for k, w := range todo {
		if ctx.Err() != nil {
			return stop(errCancelled)
		}
		prog(ra619Slots+k*ra619Slots/len(todo), 2*ra619Slots, "Scrittura…")
		r, err := s.ask(append([]byte{'W', byte(w.a >> 8), byte(w.a), 16}, w.d...), 1)
		if err != nil {
			return stop(err)
		}
		if len(r) != 1 || r[0] != 0x06 {
			return stop(rErr("la radio non ha accettato il blocco 0x%04X", w.a))
		}
	}
	_ = s.send([]byte{'E'})
	prog(2*ra619Slots, 2*ra619Slots, "Scrittura completata")
	return "", nil
}

// lockedSlotImg: le prove comuni di scrittura (che creano e cancellano canali) qui
// non valgono; quelle di questa radio sono in ra619_4103_test.go
func (ra619Fam) lockedSlotImg(m *genModel, img []byte, i int) bool { return true }
