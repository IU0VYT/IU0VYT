// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.75: Radtel RT-950 Pro con il firmware non originale BARA (KG5ZZB,
// github.com/jeypnet/KG5ZZB-BARA-RT-950-Pro). Codice scritto da zero dalla
// scheda APPOGGIO\ANALISI_BARA_RT950Pro_2026-12-22.md: dell'autore si usano
// solo i fatti del collegamento (byte, indirizzi, tempi), nessuna riga del suo
// codice.
//
// Collegamento: 115200 baud 8N1. A riposo il cavo è una console di testo: un
// comando per riga (15 esadecimale davanti per cancellare una riga a metà),
// righe di risposta, poi «ok» oppure «err <motivo>». «info» risponde con coppie
// nome=valore, fra cui brand=BARA e version=…: è il riconoscimento.
//
// Canali: BARA risponde anche alla sessione di programmazione di serie della
// radio («PROGRAMBT9000U» → 06; «F» → 16 byte; «M» → 12 byte; pacchetto «SEND»
// → 06), con i canali nella forma di Radtel (32 byte l'uno, drv_rt900.go). Si
// leggono e si scrivono solo i blocchi da 128 byte dei canali 1-960 (indirizzi
// sotto 0x7800); a ogni altro indirizzo la radio risponde 15. La radio risponde
// alla lettura «R» con la lettera «W» seguita dai tre byte ricevuti e dai 128
// byte, cifrati come nella sessione di serie. «E» chiude la sessione.
//
// Impostazioni: un record a parte, letto con la lettera «T» (risposta «U») e
// scritto con la lettera «U», a indirizzi che non sono indirizzi di memoria:
// 128 = testata («BRS1», lunghezza del record su 2 byte, CRC-32 del record su
// 4, tutti con il byte basso per primo), da 256 in poi il record a blocchi da
// 128 byte. Scrittura: i blocchi del record, poi la testata letta dalla radio
// con il CRC-32 del record nuovo nei byte 10-13: la radio controlla e applica
// tutto insieme. Poi si rilegge e si confronta.
//
// File .img: la parte di serie (0xD300 byte, fuori dai canali tutta a FF: la
// radio non la dà), poi la testata (128 byte) e il record delle impostazioni
// (fino a 2048 byte, completato con zeri).

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"strings"
	"time"
)

const (
	baraID = "rtl-rt950pro-bara"

	baraBaud      = 115200
	baraBlock     = 0x80
	baraChanBytes = 0x7800 // canali 1-960
	baraStock     = 0xD300 // parte di serie del file
	baraHdrAt     = baraStock
	baraRecAt     = baraHdrAt + baraBlock
	baraRecMax    = 2048
	baraImgSize   = baraRecAt + baraRecMax

	baraMeta     = 128  // «indirizzo» della testata delle impostazioni
	baraFirst    = 256  // «indirizzo» del primo blocco del record
	baraRecMin   = 1567 // record più corto che la scheda conosce
	baraLayoutAt = 483  // byte del record con la versione della disposizione
	baraLayout   = 5

	baraAnswer = 2 * time.Second
	baraData   = 3 * time.Second
	baraWrite  = 8 * time.Second // la radio scrive nella memoria prima di rispondere
)

var (
	baraHello = []byte("PROGRAMBT9000U")
	// uscita dal modo KISS del cavo (ritorno KISS), prima di parlare alla console
	baraKissReturn = []byte{0xC0, 0xFF, 0xC0}
	// pacchetto della cifratura: «SEND», un codice, 20 byte con il numero della
	// chiave nella posizione che il codice indica (qui codice 0x24, chiave 6)
	baraKeyCode, baraKeySym = byte(0x24), byte(6)
)

func baraKeyPacket() []byte {
	p := append([]byte("SEND"), baraKeyCode)
	p = append(p, make([]byte, 20)...)
	at := 5 + int(baraKeyCode&15)*2
	if baraKeyCode>>4 == 2 {
		at++
	}
	p[at] = baraKeySym
	return p
}

// baraFam usa la famiglia della RT-950 Pro di serie per la forma dei canali,
// senza incorporarla: così non ne eredita il controllo breve di «Identifica»
type baraFam struct{ b rt900Fam }

func (f baraFam) layout(m *genModel) *bwEl                        { return f.b.layout(m) }
func (f baraFam) Rec(m *genModel, img []byte, i int) []byte       { return f.b.Rec(m, img, i) }
func (f baraFam) PutRec(m *genModel, img []byte, i int, r []byte) { f.b.PutRec(m, img, i, r) }
func (f baraFam) Match(m *genModel, img []byte) bool              { return false }
func (f baraFam) Finish(m *genModel, img []byte)                  {}

// identLast: il tentativo di «Identifica» con la console di BARA sta in coda al
// giro (un saluto nuovo non deve rallentare le altre radio); passa subito dopo
// la scheda di serie quando quella ha avuto risposta ma non ha letto (identify.go)
func (baraFam) identLast() {}

func init() {
	base := genByID["bj-9000"]
	o := *rt900o(base)
	o.hi = [2]int{}
	o.txen = false // il permesso di trasmettere è una scelta per canale (vedi Set)
	genRegister(&genModel{ID: baraID, Vendor: "Radtel", Model: "RT-950 Pro BARA", RClass: "RT950ProBARA", NoChirp: true,
		Name: "Radtel RT-950 Pro (firmware BARA)", Slots: 960, First: 1, NameMax: 12,
		Charset: base.Charset, Powers: base.Powers, Bands: base.Bands, Narrow: true, HasScan: true,
		DCS: base.DCS, Baud: baraBaud, Fam: baraFam{}, Opt: &o,
		Notes: "Accendi la radio con il cavo collegato. " +
			"Questa scheda vale solo per la RT-950 Pro con il firmware non originale BARA (dalla versione 2.2). " +
			"Canali da 1 a 960, nelle zone da 99 di BARA: zona 1 = canali 1-99, zona 2 = 100-198 e così via; i canali da 961 a 990 non passano dal cavo e restano quelli della radio. " +
			"Un canale trasmette solo se la sua frequenza di trasmissione è nelle gamme della radio di serie (18-64, 137-175, 200-275 e 350-550 MHz) e non è in AM: gli altri restano di solo ascolto. " +
			"I nomi delle zone sono fra le impostazioni. " +
			"Non provata su una radio vera: prima la sola lettura."})
}

// baraTxAllowed: frequenza di trasmissione dentro le gamme della radio di serie
// (64 MHz e 137,000 MHz esclusi)
func baraTxAllowed(hz int64) bool {
	return (hz >= 18000000 && hz < 64000000) || (hz > 137000000 && hz <= 175000000) ||
		(hz >= 200000000 && hz <= 275000000) || (hz >= 350000000 && hz <= 550000000)
}

func (f baraFam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.b.Get(m, img, i)
	if c != nil && !c.TxOff && !f.b.rec(m, i).F("txen").Bool(img) {
		c.TxOff = true // solo ascolto: la frequenza di trasmissione resta nel record
	}
	return c
}

func (f baraFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r := f.b.rec(m, i)
	old := append([]byte{}, r.Raw(img)...)
	oldUsed := rt950RecUsed(old)
	var oldTxen bool
	var oldRx int64
	var oldTx []byte
	if oldUsed {
		oldTxen = r.F("txen").Bool(img)
		oldRx = r.F("rxfreq").Int(img) * 10
		oldTx = append([]byte{}, r.F("txfreq").Raw(img)...)
	}
	if err := f.b.Set(m, img, i, c); err != nil {
		return err
	}
	if c == nil {
		return nil
	}
	if c.TxOff {
		// canale di solo ascolto: se era già così e la frequenza non cambia, la
		// frequenza di trasmissione che la radio teneva nel record resta
		if oldUsed && !oldTxen && oldRx == c.Rx && !bytes.Equal(oldTx, []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
			r.F("txfreq").SetRaw(img, oldTx)
		}
		r.F("txen").SetInt(img, 0)
		return nil
	}
	am := r.F("am_modulation").Bool(img)
	ok := !am && baraTxAllowed(c.Tx)
	// un canale che nella radio trasmetteva già, sulla stessa frequenza, resta com'era
	if !ok && oldUsed && oldTxen && oldRx == c.Rx && bytes.Equal(oldTx, r.F("txfreq").Raw(img)) {
		ok = true
	}
	if ok {
		r.F("txen").SetInt(img, 1)
	} else {
		r.F("txen").SetInt(img, 0)
	}
	return nil
}

// ---------------------------------------------------------------- file

// baraRecord: testata e record delle impostazioni del file; ok = false se il
// file non li ha (file senza coda, radio che non li ha dati) o non sono validi
func baraRecord(img []byte) (hdr, rec []byte, ok bool) {
	if len(img) < baraImgSize {
		return nil, nil, false
	}
	hdr = img[baraHdrAt : baraHdrAt+baraBlock]
	n := int(binary.LittleEndian.Uint16(hdr[4:6]))
	if string(hdr[:4]) != "BRS1" || n < baraRecMin || n > baraRecMax {
		return nil, nil, false
	}
	return hdr, img[baraRecAt : baraRecAt+n], true
}

// baraKnown: quanti byte del record la scheda conosce, per un record lungo n
// (le versioni più nuove aggiungono voci in coda; ciò che sta oltre non si tocca)
func baraKnown(n int) int {
	const profiles, repeater, cw, final = baraRecMin + 204, baraRecMin + 208, baraRecMin + 208, baraRecMin + 209
	switch {
	case n < profiles:
		if n == baraRecMin+4 {
			return n
		}
		return baraRecMin
	case n < cw:
		return profiles
	}
	_ = repeater
	return min(n, final)
}

// ---------------------------------------------------------------- collegamento

type baraSess struct {
	ctx     context.Context
	p       Port
	key     []byte
	in      bool   // sessione di programmazione aperta
	version string // versione di BARA letta con «info»
}

// errBaraNak: la radio ha rifiutato il blocco (byte 15)
var errBaraNak = errors.New("la radio ha rifiutato il blocco")

func baraOpen(ctx context.Context, port string) (*baraSess, error) {
	p, err := openPort(port, baraBaud)
	if err != nil {
		return nil, err
	}
	return &baraSess{ctx: ctx, p: p}, nil
}

func (s *baraSess) recv(n int, d time.Duration) ([]byte, error) {
	b := make([]byte, n)
	if err := s.p.ReadFull(s.ctx, b, d); err != nil {
		if err == errTimeout {
			return nil, rErr("la radio non risponde")
		}
		return nil, err
	}
	return b, nil
}

// drain: butta via ciò che la radio dice per il tempo indicato
func (s *baraSess) drain(d time.Duration) error {
	deadline := time.Now().Add(d)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil
		}
		if _, err := readByte(s.ctx, s.p, left); err != nil && err != errTimeout {
			return err
		}
	}
}

// toConsole: riporta il cavo alla console di testo (esce dal modo KISS e da un
// collegamento binario rimasto aperto, cancella una riga a metà)
func (s *baraSess) toConsole() error {
	for _, st := range []struct {
		b []byte
		d time.Duration
	}{
		{append(append([]byte{}, baraKissReturn...), '\r', '\n'), 300 * time.Millisecond},
		{[]byte("\x00exit\r\n"), 400 * time.Millisecond},
		{[]byte("\x15\r\n"), 200 * time.Millisecond},
	} {
		if err := s.p.Write(st.b); err != nil {
			return err
		}
		if err := s.drain(st.d); err != nil {
			return err
		}
	}
	return nil
}

// command: un comando della console; restituisce le righe di risposta prima di
// «ok». saw = è arrivato almeno un byte
func (s *baraSess) command(cmd string, d time.Duration) (lines []string, saw bool, err error) {
	if err := s.p.Write([]byte("\x15" + cmd + "\r\n")); err != nil {
		return nil, false, err
	}
	deadline := time.Now().Add(d)
	var line []byte
	for {
		left := time.Until(deadline)
		if left <= 0 {
			if saw {
				return nil, true, rErr("risposta della radio incompleta")
			}
			return nil, false, rErr("la radio non risponde")
		}
		b, err := readByte(s.ctx, s.p, left)
		if err == errTimeout {
			continue
		}
		if err != nil {
			return nil, saw, err
		}
		saw = true
		if b != '\n' {
			if len(line) < 512 {
				line = append(line, b)
			}
			continue
		}
		t := strings.TrimRight(string(line), "\r")
		line = line[:0]
		switch {
		case t == "ok":
			return lines, true, nil
		case strings.HasPrefix(t, "err"):
			return nil, true, rErr("risposta inattesa")
		case strings.TrimSpace(t) == "" || strings.HasPrefix(t, "hello "):
		default:
			lines = append(lines, t)
		}
	}
}

// info: riconoscimento di BARA. Prima il comando da solo (una radio a riposo
// risponde subito); se arriva qualcosa che non è la risposta giusta, si riporta
// il cavo alla console e si riprova una volta
func (s *baraSess) info() error {
	lines, saw, err := s.command("info", 700*time.Millisecond)
	if err != nil && saw && s.ctx.Err() == nil {
		if e := s.toConsole(); e != nil {
			return e
		}
		lines, _, err = s.command("info", baraAnswer)
	}
	if err != nil {
		return err
	}
	kv := map[string]string{}
	for _, l := range lines {
		for _, f := range strings.Fields(l) {
			if k, v, ok := strings.Cut(f, "="); ok {
				kv[k] = v
			}
		}
	}
	if kv["brand"] != "BARA" {
		return rErr("la radio non ha il firmware BARA")
	}
	if kv["mode"] == "rescue" {
		return rErr("la radio è nella console di soccorso di BARA (gli ultimi avvii non sono riusciti): spegnila e riaccendila, oppure ricarica il firmware")
	}
	s.version = kv["version"]
	return nil
}

// begin: apre la sessione di programmazione
func (s *baraSess) begin() error {
	if err := s.p.Write(append([]byte{0x15}, baraHello...)); err != nil {
		return err
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return rErr("la radio non risponde")
		}
		b, err := readByte(s.ctx, s.p, left)
		if err == errTimeout {
			continue
		}
		if err != nil {
			return err
		}
		if b == 0x06 {
			break
		}
	}
	s.in = true
	if err := s.p.Write([]byte{'F'}); err != nil {
		return err
	}
	if _, err := s.recv(16, baraAnswer); err != nil {
		return err
	}
	if err := s.p.Write([]byte{'M'}); err != nil {
		return err
	}
	if _, err := s.recv(12, baraAnswer); err != nil {
		return err
	}
	if err := s.p.Write(baraKeyPacket()); err != nil {
		return err
	}
	ack, err := s.recv(1, baraAnswer)
	if err != nil {
		return err
	}
	if ack[0] != 0x06 {
		return rErr("errore nell'impostazione della cifratura")
	}
	s.key = []byte(btSymbols[baraKeySym])
	return nil
}

func (s *baraSess) end() {
	if s.in {
		_ = s.p.Write([]byte{'E'})
		_ = s.drain(300 * time.Millisecond)
		s.in = false
	}
}

// readBlock: op = 'R' (canali) o 'T' (impostazioni)
func (s *baraSess) readBlock(op byte, addr int) ([]byte, error) {
	cmd := []byte{op, byte(addr >> 8), byte(addr), baraBlock}
	if err := s.p.Write(cmd); err != nil {
		return nil, err
	}
	head, err := s.recv(1, baraAnswer)
	if err != nil {
		return nil, err
	}
	if head[0] == 0x15 {
		return nil, errBaraNak
	}
	rest, err := s.recv(3, baraAnswer)
	if err != nil {
		return nil, err
	}
	want := map[byte]byte{'R': 'W', 'T': 'U'}[op]
	if (head[0] != want && head[0] != op) || !bytes.Equal(rest, cmd[1:]) {
		return nil, rErr("risposta inattesa")
	}
	d, err := s.recv(baraBlock, baraData)
	if err != nil {
		return nil, err
	}
	btCrypt(d, s.key)
	return d, nil
}

// writeBlock: op = 'W' (canali) o 'U' (impostazioni); d = 128 byte
func (s *baraSess) writeBlock(op byte, addr int, d []byte) error {
	blk := append([]byte{}, d...)
	btCrypt(blk, s.key)
	if err := s.p.Write(append([]byte{op, byte(addr >> 8), byte(addr), baraBlock}, blk...)); err != nil {
		return err
	}
	ack, err := s.recv(1, baraWrite)
	if err != nil {
		return err
	}
	if ack[0] != 0x06 {
		return errBaraNak
	}
	return nil
}

// errBaraLayout: il record delle impostazioni non è fra quelli che la scheda conosce
var errBaraLayout = rErr("le impostazioni del file sono di un'altra versione di BARA rispetto a quella della radio: leggi di nuovo la radio e rifai le modifiche. Nessun dato è stato scritto")

// readSettings: testata e record letti dalla radio. errBaraNak = questa
// versione di BARA non dà le impostazioni dal cavo; errBaraLayout = le dà in
// una forma che la scheda non conosce
func (s *baraSess) readSettings() (hdr, rec []byte, err error) {
	if hdr, err = s.readBlock('T', baraMeta); err != nil {
		return nil, nil, err
	}
	n := int(binary.LittleEndian.Uint16(hdr[4:6]))
	if string(hdr[:4]) != "BRS1" || n < baraRecMin || n > baraRecMax {
		return nil, nil, errBaraLayout
	}
	for off := 0; off < n; off += baraBlock {
		if s.ctx.Err() != nil {
			return nil, nil, errCancelled
		}
		d, err := s.readBlock('T', baraFirst+off)
		if err != nil {
			return nil, nil, err
		}
		rec = append(rec, d...)
	}
	rec = rec[:n]
	if crc32.ChecksumIEEE(rec) != binary.LittleEndian.Uint32(hdr[6:10]) {
		return nil, nil, rErr("il controllo delle impostazioni lette non torna: leggi di nuovo la radio")
	}
	if rec[baraLayoutAt] != baraLayout {
		return nil, nil, errBaraLayout
	}
	return hdr, rec, nil
}

// quick: controllo breve con la scheda già aperta: la console risponde come BARA
func (f baraFam) quick(ctx context.Context, m *genModel, port string) error {
	s, err := baraOpen(ctx, port)
	if err != nil {
		return err
	}
	defer s.p.Close()
	if err := s.info(); err != nil {
		return genFail("Identificazione", err)
	}
	return nil
}

func (f baraFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := baraOpen(ctx, port)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	total := baraChanBytes + baraBlock + baraRecMax
	prog(0, total, "Collegamento con la radio…")
	if err := s.info(); err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	if err := s.begin(); err != nil {
		s.end()
		return nil, "", genFail("Identificazione", err)
	}
	img := bytes.Repeat([]byte{0xFF}, baraStock)
	img = append(img, make([]byte, baraImgSize-baraStock)...)
	for a := 0; a < baraChanBytes; a += baraBlock {
		if ctx.Err() != nil {
			s.end()
			return nil, "", errCancelled
		}
		prog(a, total, "Lettura…")
		d, err := s.readBlock('R', a)
		if err != nil {
			s.end()
			return nil, "", genFail(fmt.Sprintf("Lettura (0x%04X)", a), err)
		}
		copy(img[a:], d)
	}
	prog(baraChanBytes, total, "Lettura delle impostazioni…")
	note := ""
	hdr, rec, err := s.readSettings()
	switch {
	case err == errCancelled:
		s.end()
		return nil, "", err
	case err == errBaraNak:
		note = "Questa versione di BARA non dà le impostazioni dal cavo: sono stati letti solo i canali."
	case err == errBaraLayout:
		note = "Le impostazioni di questa versione di BARA sono disposte in un modo che il programma non conosce: sono stati letti solo i canali."
	case err != nil:
		s.end()
		return nil, "", genFail("Lettura", err)
	default:
		copy(img[baraHdrAt:], hdr)
		copy(img[baraRecAt:], rec)
	}
	s.end()
	prog(total, total, "Lettura completata")
	return img, note, nil
}

func (f baraFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < baraChanBytes {
		return "", fmt.Errorf("immagine della memoria incompleta (%d byte invece di %d)", len(img), baraChanBytes)
	}
	s, err := baraOpen(ctx, port)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	total := 2 * baraChanBytes
	prog(0, total, "Collegamento con la radio…")
	if err := s.info(); err != nil {
		return "", genFail("Identificazione", err)
	}
	if err := s.begin(); err != nil {
		s.end()
		return "", genFail("Identificazione", err)
	}
	// impostazioni: prima si guarda che cosa ha la radio, e se il record del file
	// non è della stessa versione ci si ferma prima di scrivere qualsiasi cosa
	var curHdr, newRec []byte
	if _, want, ok := baraRecord(img); ok && want[baraLayoutAt] == baraLayout {
		hdr, cur, err := s.readSettings()
		if err == errBaraNak || (err == nil && len(cur) != len(want)) {
			err = errBaraLayout
		}
		if err != nil {
			s.end()
			return "", genFail("Lettura", err)
		}
		// ciò che sta oltre le voci conosciute resta quello della radio
		prop := append([]byte{}, want...)
		copy(prop[baraKnown(len(cur)):], cur[baraKnown(len(cur)):])
		if !bytes.Equal(prop, cur) {
			curHdr, newRec = hdr, prop
		}
	}
	// canali: si scrivono solo i blocchi diversi da quelli che la radio ha già
	done := 0
	for a := 0; a < baraChanBytes; a += baraBlock {
		if ctx.Err() != nil && done == 0 {
			s.end()
			return "", errCancelled
		}
		prog(a, total, "Lettura…")
		cur, err := s.readBlock('R', a)
		if err != nil {
			s.end()
			return "", genFail(fmt.Sprintf("Lettura (0x%04X)", a), err)
		}
		if bytes.Equal(cur, img[a:a+baraBlock]) {
			continue
		}
		prog(a, total, "Scrittura…")
		if err := s.writeBlock('W', a, img[a:a+baraBlock]); err != nil {
			s.end()
			return "", genFail(fmt.Sprintf("Scrittura (0x%04X)", a), err)
		}
		done++
	}
	if newRec != nil {
		prog(baraChanBytes, total, "Scrittura…")
		for off := 0; off < len(newRec); off += baraBlock {
			blk := make([]byte, baraBlock)
			copy(blk, newRec[off:min(off+baraBlock, len(newRec))])
			if err := s.writeBlock('U', baraFirst+off, blk); err != nil {
				s.end()
				return "", genFail("Scrittura", err)
			}
		}
		commit := append([]byte{}, curHdr...)
		binary.LittleEndian.PutUint32(commit[10:14], crc32.ChecksumIEEE(newRec))
		if err := s.writeBlock('U', baraMeta, commit); err != nil {
			s.end()
			if err == errBaraNak {
				err = rErr("la radio ha rifiutato le impostazioni: controlla i valori e leggi di nuovo la radio. I canali sono stati scritti")
			}
			return "", genFail("Scrittura", err)
		}
		_, got, err := s.readSettings()
		if err == nil && !bytes.Equal(got, newRec) {
			err = rErr("le impostazioni rilette dalla radio sono diverse da quelle scritte: scollega il cavo, ricollegalo e leggi di nuovo la radio")
		}
		if err != nil {
			s.end()
			return "", genFail("Scrittura", err)
		}
	}
	s.end()
	prog(total, total, "Scrittura completata")
	return "", nil
}
