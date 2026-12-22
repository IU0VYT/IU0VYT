// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con BARA (KG5ZZB), 4.76: scelta della lingua.
//
// L'autore pubblica un firmware .btf per ogni lingua e, accanto, un file dei
// testi «.ext.bin». Il caricatore di serie non scrive la parte di memoria dove
// stanno quei testi: dopo il firmware li scrive la radio stessa, su richiesta
// dal cavo, con il «collegamento» binario di BARA.
//
// Il programma NON contiene e NON ridistribuisce nessun file di BARA: su
// scelta dell'utente li scarica dalla pagina delle versioni dell'autore, a
// indirizzo fisso, e li controlla con l'elenco delle impronte SHA-256 che
// l'autore pubblica nella stessa pagina.
//
// Fatti ricavati dallo studio da fermo di BARA App 2.2.3 (testi di
// documentazione e costanti dei moduli; nessuna riga di codice ripresa) e dai
// file pubblici della versione 2.2.7; scheda in
// APPOGGIO\ANALISI_BARA_lingua_2026-12-22.md. Codice scritto da zero.
//
// File .ext.bin: 2048 byte di testata (32 byte utili, il resto FF) + i dati.
//   +0 «BEXT»  +4 versione u16 = 1  +6 lingua  +7 zero  +8 indirizzo dei dati
//   +12 lunghezza dei dati  +16 CRC-32 dei dati  +20 identificativo del
//   firmware (CRC-32 dell'immagine)  +24 FFFFFFFF  +28 CRC-32 dei byte 0-27
//
// Collegamento: comando di console «link» → «ok link v1»; poi pacchetti
//   B1 canale numero zero dati… CRC-16/CCITT-FALSE (LE), in forma COBS, chiusi
//   da 00. Canale 0 = controllo. Saluto 01, commiato 07 → «ok text».
// Messaggi della lingua (primo byte dei dati): 16 stato?, 17 stato, 18 apri
//   (con le due parole di sblocco della memoria del processore, quelle del
//   manuale del costruttore del chip: la radio ne controlla l'impronta), 19
//   cancella un settore, 20 scrivi una riga (4-248 byte), 21 leggi, 22 dati,
//   23 CRC-32 di una zona, 24 conferma con la testata, 25 chiudi, 26 esito
//   (messaggio, codice, valore u32). Cancellazioni e scritture le fa la radio,
//   solo dentro la sua zona, rileggendo ogni parola; la testata va per ultima.

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// baraRelBase: pagina delle versioni dell'autore, ultima versione (indirizzo
// fisso; una variabile solo per le prove)
var baraRelBase = "https://github.com/jeypnet/KG5ZZB-BARA-RT-950-Pro/releases/latest/download/"

const (
	baraSumsMax = 64 << 10
	baraBtfMax  = 2 << 20
	baraPackMax = 1 << 20

	baraExtHdrAt  = 0x080A8000 // settore della testata
	baraExtDataAt = 0x080A8800
	baraExtEnd    = 0x080F0000
	baraExtSector = 2048
	baraExtHdrLen = 32
	baraExtRow    = 248

	baraLinkMagic = 0xB1
	baraLinkMax   = 255

	// messaggi di controllo del collegamento
	baraMsgHello = 1
	baraMsgBye   = 7
	baraMsgError = 8
	// messaggi della lingua
	baraExtStatusReq = 16
	baraExtStatus    = 17
	baraExtBegin     = 18
	baraExtErase     = 19
	baraExtWrite     = 20
	baraExtRead      = 21
	baraExtData      = 22
	baraExtCRC       = 23
	baraExtCommit    = 24
	baraExtEndMsg    = 25
	baraExtAck       = 26

	// stati della lingua nella radio
	baraStValid = 1
	// codici dell'esito
	baraCodeOK        = 0
	baraCodeKey       = 2
	baraCodeSupply    = 3
	baraCodeHeader    = 7
	baraCodeBuild     = 9
	baraCodeSize      = 10
	baraCodeTx        = 11
	baraCodeNotNeeded = 12

	baraPackTries = 3
)

// baraSumsNames: nomi con cui l'autore pubblica l'elenco delle impronte. Dalla
// versione 2.0 il file si chiama «SHA256SUMS», senza estensione (controllato
// il 22/12/2026 sulle versioni 2.2.7 e 2.2.9); fino alla 1.7.9 era
// «SHA256SUMS.txt». La 4.76 chiedeva solo il secondo: «404 Not Found».
var baraSumsNames = []string{"SHA256SUMS", "SHA256SUMS.txt"}

// parole di sblocco della memoria del processore (AT32F403A, manuale di
// riferimento del costruttore, sezione sulla memoria flash): la radio non le
// contiene e ne controlla l'impronta prima di usarle
var baraFlashKeys = [2]uint32{0x45670123, 0xCDEF89AB}

var (
	errBaraPackBad    = errors.New("questo non è un file della lingua di BARA (.ext.bin)")
	errBaraPackBuild  = rErr("questo file della lingua è di un'altra versione di BARA: serve quello pubblicato insieme al firmware che è nella radio")
	errBaraPackSupply = rErr("batteria troppo scarica per scrivere la lingua: carica la radio e riprova")
	errBaraPackTx     = rErr("la radio sta trasmettendo: aspetta che sia a riposo e riprova")
	errBaraPackOld    = rErr("il firmware BARA nella radio non usa il file della lingua (serve BARA 2.2 o successivo)")
	errBaraPackFail   = rErr("la lingua non è stata installata: la radio resta in inglese. Riprova")
	errBaraPackNone   = errors.New("scegli prima la lingua (o un file .ext.bin già scaricato)")
	errBaraRel        = errors.New("l'elenco delle lingue di BARA non è leggibile: riprova più tardi o scarica i file dalla pagina dell'autore")
	errBaraSum        = errors.New("il file scaricato non corrisponde all'impronta pubblicata dall'autore: non viene usato")
)

// ---------------------------------------------------------------- file della lingua

type baraPack struct {
	Lang   byte
	Length uint32
	CRC    uint32
	Build  uint32
	Header []byte // 32 byte
	Data   []byte
}

// baraPackParse controlla un file .ext.bin per intero
func baraPackParse(b []byte) (*baraPack, error) {
	if len(b) < baraExtSector+4 || len(b) > baraPackMax {
		return nil, errBaraPackBad
	}
	h := b[:baraExtHdrLen]
	le := binary.LittleEndian
	if string(h[:4]) != "BEXT" || le.Uint16(h[4:]) != 1 || h[7] != 0 || le.Uint32(h[8:]) != baraExtDataAt ||
		le.Uint32(h[24:]) != 0xFFFFFFFF || le.Uint32(h[28:]) != crc32.ChecksumIEEE(h[:28]) {
		return nil, errBaraPackBad
	}
	for _, x := range b[baraExtHdrLen:baraExtSector] {
		if x != 0xFF {
			return nil, errBaraPackBad
		}
	}
	p := &baraPack{Lang: h[6], Length: le.Uint32(h[12:]), CRC: le.Uint32(h[16:]), Build: le.Uint32(h[20:]),
		Header: append([]byte{}, h...), Data: b[baraExtSector:]}
	if int(p.Length) != len(p.Data) || p.Length%4 != 0 || p.Length > baraExtEnd-baraExtDataAt || crc32.ChecksumIEEE(p.Data) != p.CRC {
		return nil, errBaraPackBad
	}
	return p, nil
}

// baraBuildOf: identificativo del firmware di un file .btf di BARA (CRC-32
// dell'immagine senza il riempimento finale). Solo un aiuto per accorgersi
// prima di una coppia sbagliata: a decidere è sempre la radio
func baraBuildOf(btf []byte) (uint32, bool) {
	if len(btf) < 0x1000 || !rt950IsBara(btf) {
		return 0, false
	}
	for _, x := range btf[0x400:0x410] {
		if x != 0 {
			return 0, false
		}
	}
	img := append(append([]byte{}, btf[:0x400]...), btf[0x800:]...)
	return crc32.ChecksumIEEE(bytes.TrimRight(img, "\xFF")), true
}

// ---------------------------------------------------------------- pagina delle versioni

type baraLang struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Pack bool   `json:"pack"`
	btf  string
	ext  string
}

type baraRelease struct {
	Version string
	Langs   []baraLang
	sums    map[string]string
}

// nomi delle lingue come li scrive l'autore (una lingua nuova compare con la
// sua sigla)
var baraLangNames = map[string]string{"en": "English", "es": "Español", "zh": "中文", "ja": "日本語", "it": "Italiano",
	"fr": "Français", "de": "Deutsch", "pt": "Português", "ru": "Русский", "ko": "한국어", "pl": "Polski", "nl": "Nederlands"}

var reBaraSum = regexp.MustCompile(`^([0-9a-fA-F]{64})\s+\*?(rt950-bara-(\d+(?:\.\d+){1,3})-([a-z]{2,3})\.(btf|ext\.bin))$`)

// baraParseSums legge l'elenco delle impronte della versione
func baraParseSums(text string) (*baraRelease, error) {
	rel := &baraRelease{sums: map[string]string{}}
	by := map[string]*baraLang{}
	for _, line := range strings.Split(text, "\n") {
		m := reBaraSum.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		if rel.Version == "" {
			rel.Version = m[3]
		}
		if m[3] != rel.Version {
			continue
		}
		rel.sums[m[2]] = strings.ToLower(m[1])
		l := by[m[4]]
		if l == nil {
			name := baraLangNames[m[4]]
			if name == "" {
				name = strings.ToUpper(m[4])
			}
			l = &baraLang{Code: m[4], Name: name}
			by[m[4]] = l
		}
		if m[5] == "btf" {
			l.btf = m[2]
		} else {
			l.ext, l.Pack = m[2], true
		}
	}
	for _, l := range by {
		if l.btf != "" {
			rel.Langs = append(rel.Langs, *l)
		}
	}
	if len(rel.Langs) == 0 {
		return nil, errBaraRel
	}
	sort.Slice(rel.Langs, func(i, j int) bool { return rel.Langs[i].Code < rel.Langs[j].Code })
	return rel, nil
}

// errBaraMissing: il file chiesto non c'è nella pagina dell'autore (404)
type baraMissing struct{}

func (baraMissing) Error() string { return errBaraRel.Error() }

var errBaraMissing error = baraMissing{}

func baraFetch(name string, max int) ([]byte, error) {
	req, err := http.NewRequest("GET", baraRelBase+name, nil)
	if err != nil {
		return nil, fmt.Errorf("download non riuscito: %v", err)
	}
	req.Header.Set("User-Agent", "IU0VYT-Flash/"+appVersion)
	resp, err := fwHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download non riuscito: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, errBaraMissing
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("download non riuscito: il server ha risposto %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, int64(max)+1))
	if err != nil {
		return nil, fmt.Errorf("download interrotto: %v", err)
	}
	if len(b) > max {
		return nil, errors.New("il file da scaricare è troppo grande")
	}
	return b, nil
}

// baraFetchRelease: l'elenco delle impronte dell'ultima versione, cercato con
// tutti i nomi usati dall'autore; un nome che non c'è (404) o un file che non
// elenca nessuna lingua fa provare il successivo
func baraFetchRelease() (*baraRelease, error) {
	var last error = errBaraRel
	for _, name := range baraSumsNames {
		b, err := baraFetch(name, baraSumsMax)
		if err == errBaraMissing {
			continue
		}
		if err != nil {
			return nil, err
		}
		rel, err := baraParseSums(string(b))
		if err == nil {
			return rel, nil
		}
		last = err
	}
	return nil, last
}

// file: scarica un file della versione e lo confronta con la sua impronta
func (rel *baraRelease) file(name string, max int) ([]byte, error) {
	want := rel.sums[name]
	if want == "" {
		return nil, errBaraRel
	}
	b, err := baraFetch(name, max)
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(sha(b)) != want {
		return nil, errBaraSum
	}
	return b, nil
}

// ---------------------------------------------------------------- pacchetti del collegamento

func baraCRC16(b []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, x := range b {
		crc ^= uint16(x) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func baraCobsEnc(b []byte) []byte {
	out := []byte{0}
	at, code := 0, byte(1)
	for _, x := range b {
		if x == 0 {
			out[at] = code
			at, code = len(out), 1
			out = append(out, 0)
			continue
		}
		out = append(out, x)
		if code++; code == 0xFF {
			out[at] = code
			at, code = len(out), 1
			out = append(out, 0)
		}
	}
	out[at] = code
	return out
}

func baraCobsDec(b []byte) ([]byte, bool) {
	var out []byte
	for i := 0; i < len(b); {
		code := int(b[i])
		if code == 0 || i+code > len(b) {
			return nil, false
		}
		out = append(out, b[i+1:i+code]...)
		i += code
		if code != 0xFF && i < len(b) {
			out = append(out, 0)
		}
	}
	return out, true
}

// baraFrame: un pacchetto pronto per il cavo
func baraFrame(ch, seq byte, payload []byte) []byte {
	raw := append([]byte{baraLinkMagic, ch, seq, 0}, payload...)
	raw = binary.LittleEndian.AppendUint16(raw, baraCRC16(raw))
	return append(baraCobsEnc(raw), 0)
}

// baraUnframe: da un pacchetto ricevuto (senza lo 00 finale) a canale e dati
func baraUnframe(enc []byte) (ch byte, payload []byte, ok bool) {
	raw, good := baraCobsDec(enc)
	if !good || len(raw) < 6 || len(raw) > 4+baraLinkMax+2 || raw[0] != baraLinkMagic {
		return 0, nil, false
	}
	n := len(raw) - 2
	if baraCRC16(raw[:n]) != binary.LittleEndian.Uint16(raw[n:]) {
		return 0, nil, false
	}
	return raw[1], raw[4:n], true
}

// ---------------------------------------------------------------- collegamento

// baraExtErr: rifiuto della radio con il suo codice
type baraExtErr struct {
	code int // -1 = nessuna risposta, -2 = firmware senza la lingua dal cavo
	msg  byte
}

// l'utente vede sempre il messaggio scelto da baraPackErr
func (e baraExtErr) Error() string { return errBaraPackFail.Error() }

type baraLink struct {
	s    *baraSess
	seq  byte
	last byte
}

// baraLinkRefused (4.78): la console ha risposto al comando «link» con una riga
// di errore che non è «comando sconosciuto» (riga rovinata, radio occupata…).
// Non dice niente sulla versione del firmware: si riprova
type baraLinkRefused struct{ text string }

func (baraLinkRefused) Error() string { return errBaraPackFail.Error() }

// quiet (4.78): butta via ciò che la radio ha ancora da dire (righe arrivate in
// ritardo dopo l'avvio o dopo un comando precedente): finisce dopo «gap» di
// silenzio, al massimo dopo «max»
func (s *baraSess) quiet(gap, max time.Duration) error {
	deadline := time.Now().Add(max)
	for time.Until(deadline) > 0 {
		_, err := readByte(s.ctx, s.p, min(gap, time.Until(deadline)))
		if err == errTimeout {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// link: dalla console di testo al collegamento binario.
// 4.78 (segnalazione di Daniele del 22/12/2026): la risposta si legge riga per
// riga e solo DOPO aver svuotato ciò che era rimasto in arrivo. Prima bastava
// una riga «err…» qualsiasi, anche vecchia (la console di BARA ne manda per
// una riga arrivata a metà mentre la radio riparte), per concludere «firmware
// senza la lingua dal cavo»: vale solo per «unknown command»
func (s *baraSess) link() (*baraLink, error) {
	if err := s.quiet(150*time.Millisecond, time.Second); err != nil {
		return nil, err
	}
	if err := s.p.Write([]byte("\x15link\r\n")); err != nil {
		return nil, err
	}
	var line []byte
	deadline := time.Now().Add(4 * time.Second)
	for linked := false; !linked; {
		left := time.Until(deadline)
		if left <= 0 {
			return nil, rErr("la radio non risponde")
		}
		b, err := readByte(s.ctx, s.p, left)
		if err == errTimeout {
			continue
		}
		if err != nil {
			return nil, err
		}
		if b != '\n' {
			if len(line) < 512 {
				line = append(line, b)
			}
			continue
		}
		t := strings.TrimSpace(string(line))
		line = line[:0]
		switch {
		case strings.HasSuffix(t, "ok link v1"):
			linked = true
		case strings.HasPrefix(t, "err") && strings.Contains(t, "unknown command"):
			return nil, errBaraPackOld
		case strings.HasPrefix(t, "err"):
			return nil, baraLinkRefused{t}
		}
	}
	l := &baraLink{s: s}
	if err := s.p.Write([]byte{0}); err != nil {
		return nil, err
	}
	name := "IU0VYT Flash"
	if err := l.send(append([]byte{baraMsgHello, 1, byte(len(name))}, name...)); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *baraLink) send(payload []byte) error {
	l.last = payload[0]
	f := baraFrame(0, l.seq, payload)
	l.seq++
	return l.s.p.Write(f)
}

// close: commiato e ritorno alla console di testo
func (l *baraLink) close() {
	_ = l.s.p.Write(baraFrame(0, l.seq, []byte{baraMsgBye}))
	want := []byte("ok text\r\n")
	var tail []byte
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Until(deadline) > 0 {
		b, err := readByte(l.s.ctx, l.s.p, time.Until(deadline))
		if err == errTimeout {
			continue
		}
		if err != nil {
			return
		}
		if tail = append(tail, b); bytes.HasSuffix(tail, want) {
			return
		}
	}
	_ = l.s.toConsole()
}

// reply aspetta il messaggio voluto (o un esito che parla del messaggio mandato)
func (l *baraLink) reply(want byte, about int, d time.Duration) ([]byte, error) {
	deadline := time.Now().Add(d)
	var enc []byte
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil, baraExtErr{code: -1, msg: l.last}
		}
		b, err := readByte(l.s.ctx, l.s.p, left)
		if err == errTimeout {
			continue
		}
		if err != nil {
			return nil, err
		}
		if b != 0 {
			if len(enc) < 600 {
				enc = append(enc, b)
			}
			continue
		}
		ch, p, ok := baraUnframe(enc)
		enc = enc[:0]
		if !ok || ch != 0 || len(p) == 0 {
			continue
		}
		if p[0] == baraMsgError && len(p) >= 3 && p[2] == l.last {
			return nil, baraExtErr{code: -2, msg: l.last}
		}
		if p[0] < 16 || p[0] > 31 {
			continue
		}
		if p[0] == want && (about < 0 || (len(p) > 1 && int(p[1]) == about)) {
			return p, nil
		}
		// un esito al posto dei dati chiesti = rifiuto
		if p[0] == baraExtAck && want != baraExtAck && len(p) >= 7 && p[1] == l.last {
			return nil, baraExtErr{code: int(p[2]), msg: l.last}
		}
	}
}

// request: un messaggio che ha per risposta un esito; restituisce il valore
func (l *baraLink) request(payload []byte, d time.Duration) (uint32, error) {
	if err := l.send(payload); err != nil {
		return 0, err
	}
	p, err := l.reply(baraExtAck, int(payload[0]), d)
	if err != nil {
		return 0, err
	}
	if len(p) < 7 {
		return 0, baraExtErr{code: -1, msg: payload[0]}
	}
	if p[2] != baraCodeOK {
		return 0, baraExtErr{code: int(p[2]), msg: payload[0]}
	}
	return binary.LittleEndian.Uint32(p[3:]), nil
}

type baraExtState struct {
	Needed   bool
	State    byte
	Lang     byte
	OwnID    uint32 // identificativo del firmware nella radio
	Expected uint32 // lunghezza dei dati che il firmware si aspetta
	HdrLen   uint32
	HdrCRC   uint32
	HdrBuild uint32
}

func (l *baraLink) status() (*baraExtState, error) {
	if err := l.send([]byte{baraExtStatusReq}); err != nil {
		return nil, err
	}
	p, err := l.reply(baraExtStatus, -1, 3*time.Second)
	if err != nil {
		return nil, err
	}
	if len(p) < 32 {
		return nil, baraExtErr{code: -1, msg: baraExtStatusReq}
	}
	le := binary.LittleEndian
	return &baraExtState{Needed: p[1] != 0, State: p[2], Lang: p[3], OwnID: le.Uint32(p[4:]), Expected: le.Uint32(p[8:]),
		HdrLen: le.Uint32(p[12:]), HdrCRC: le.Uint32(p[16:]), HdrBuild: le.Uint32(p[20:])}, nil
}

// esiti di baraPackInstall
const (
	baraPackWritten = iota
	baraPackAlready
	baraPackNoNeed
)

// baraPackErr: dal codice della radio al messaggio per l'utente
func baraPackErr(err error) error {
	var e baraExtErr
	if !errors.As(err, &e) {
		return err
	}
	switch e.code {
	case baraCodeSupply:
		return errBaraPackSupply
	case baraCodeTx:
		return errBaraPackTx
	case baraCodeBuild, baraCodeSize, baraCodeHeader:
		return errBaraPackBuild
	case baraCodeNotNeeded, -2:
		return errBaraPackOld
	case -1:
		return rErr("la radio non risponde")
	}
	return errBaraPackFail
}

// baraPackFatal: rifiuti che riprovare non cambia
func baraPackFatal(err error) bool {
	var e baraExtErr
	if !errors.As(err, &e) {
		return true
	}
	switch e.code {
	case baraCodeSupply, baraCodeTx, baraCodeKey, baraCodeBuild, baraCodeSize, baraCodeNotNeeded, baraCodeHeader, -2:
		return true
	}
	return false
}

// write: una scrittura completa, dall'apertura alla conferma
func (l *baraLink) write(p *baraPack, started func(), prog Progress) error {
	le := binary.LittleEndian
	begin := []byte{baraExtBegin}
	begin = le.AppendUint32(le.AppendUint32(begin, baraFlashKeys[0]), baraFlashKeys[1])
	if _, err := l.request(begin, 5*time.Second); err != nil {
		return err
	}
	if started != nil {
		started()
	}
	total := len(p.Data)
	for a := 0; a < total; a += baraExtSector {
		if _, err := l.request(le.AppendUint32([]byte{baraExtErase}, uint32(baraExtDataAt+a)), 5*time.Second); err != nil {
			return err
		}
	}
	for off := 0; off < total; off += baraExtRow {
		row := p.Data[off:min(off+baraExtRow, total)]
		if len(bytes.TrimRight(row, "\xFF")) > 0 { // una riga tutta FF è già così dopo la cancellazione
			if _, err := l.request(append(le.AppendUint32([]byte{baraExtWrite}, uint32(baraExtDataAt+off)), row...), 3*time.Second); err != nil {
				return err
			}
		}
		prog(off+len(row), total, "")
	}
	crcReq := le.AppendUint32(le.AppendUint32([]byte{baraExtCRC}, baraExtDataAt), uint32(total))
	got, err := l.request(crcReq, 10*time.Second)
	if err != nil {
		return err
	}
	if got != p.CRC {
		return baraExtErr{code: 8, msg: baraExtCRC}
	}
	state, err := l.request(append([]byte{baraExtCommit}, p.Header...), 5*time.Second)
	if err != nil {
		return err
	}
	st, err := l.status()
	if err != nil {
		return err
	}
	if state != baraStValid || st.State != baraStValid {
		return baraExtErr{code: 6, msg: baraExtCommit}
	}
	return nil
}

// baraPackInstall scrive nella radio accesa con BARA i testi della lingua.
// find sceglie il file adatto al firmware che è nella radio (nil = nessuno).
// Con wait > 0 aspetta che la radio risponda (dopo un aggiornamento riparte)
func baraPackInstall(ctx context.Context, port string, find func(build, length uint32) *baraPack, wait time.Duration, started func(), prog Progress) (int, error) {
	return baraPackRun(ctx, port, find, wait, started, prog, nil)
}

// baraLinkTries: quante volte si chiede il collegamento a una radio che ha
// risposto con un errore passeggero (senza attesa della ripartenza)
const baraLinkTries = 3

// baraPackRun (4.78): come baraPackInstall, con il registro. Una radio appena
// ripartita può rispondere al riconoscimento e non ancora al collegamento:
// finché dura l'attesa (wait) si riprova dal riconoscimento; senza attesa
// tre tentativi. logf riceve ciò che la radio ha risposto davvero
func baraPackRun(ctx context.Context, port string, find func(build, length uint32) *baraPack, wait time.Duration, started func(), prog Progress, logf func(string, ...interface{})) (int, error) {
	if logf == nil {
		logf = func(string, ...interface{}) {}
	}
	s, err := baraOpen(ctx, port)
	if err != nil {
		return 0, err
	}
	defer s.p.Close()
	deadline := time.Now().Add(wait)
	pause := func() {
		select {
		case <-ctx.Done():
		case <-time.After(1500 * time.Millisecond):
		}
	}
	var l *baraLink
	for try := 1; ; try++ {
		if err = s.info(); err == nil {
			if try == 1 || wait > 0 {
				logf("La radio risponde con BARA %s", s.version)
			}
			if l, err = s.link(); err == nil {
				break
			}
			var ref baraLinkRefused
			if errors.As(err, &ref) {
				logf("Collegamento per i testi, tentativo %d: la radio ha risposto «%s»", try, ref.text)
			} else {
				logf("Collegamento per i testi, tentativo %d: %v", try, err)
			}
			if err == errBaraPackOld {
				return 0, err
			}
			if wait <= 0 && try >= baraLinkTries {
				return 0, err
			}
			if e := s.toConsole(); e != nil {
				return 0, e
			}
		} else if wait <= 0 {
			return 0, err
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if wait > 0 && time.Now().After(deadline) {
			return 0, err
		}
		pause()
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
	}
	defer l.close()
	st, err := l.status()
	if err != nil {
		logf("Scrittura dei testi, tentativo %d: %v", 0, baraDiag(err))
		return 0, baraPackErr(err)
	}
	logf("ext status: needed=%v state=%d build=%08X length=%d", st.Needed, st.State, st.OwnID, st.Expected)
	if !st.Needed {
		return baraPackNoNeed, nil
	}
	p := find(st.OwnID, st.Expected)
	if p == nil {
		return 0, errBaraPackBuild
	}
	if st.State == baraStValid && st.HdrCRC == p.CRC && st.HdrBuild == p.Build {
		return baraPackAlready, nil
	}
	for try := 1; ; try++ {
		err = l.write(p, started, prog)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		// chiusura: sempre, anche dopo un errore (la radio richiude la sua memoria)
		_, _ = l.request([]byte{baraExtEndMsg}, 2*time.Second)
		if err == nil {
			return baraPackWritten, nil
		}
		logf("Scrittura dei testi, tentativo %d: %v", try, baraDiag(err))
		if baraPackFatal(err) || try >= baraPackTries {
			return 0, baraPackErr(err)
		}
	}
}

// baraDiag (4.78): per il registro, il rifiuto della radio con i suoi numeri
func baraDiag(err error) string {
	var e baraExtErr
	if errors.As(err, &e) {
		return fmt.Sprintf("rifiuto della radio, codice %d al messaggio %d", e.code, e.msg)
	}
	return err.Error()
}

// ---------------------------------------------------------------- API

func (a *App) baraDir() string {
	d := filepath.Join(a.fwDir(), "bara")
	_ = os.MkdirAll(d, 0o755)
	return d
}

// apiFwBaraLangs: le lingue dell'ultima versione pubblicata dall'autore
func (a *App) apiFwBaraLangs(r *http.Request) (interface{}, error) {
	rel, err := baraFetchRelease()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"version": rel.Version, "langs": rel.Langs}, nil
}

// apiFwBaraGet: scarica firmware e testi della lingua scelta, li controlla, li
// salva nella cartella dei firmware e sceglie il firmware per il passo 1
func (a *App) apiFwBaraGet(r *http.Request) (interface{}, error) {
	var req struct {
		Lang string `json:"lang"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	rel, err := baraFetchRelease()
	if err != nil {
		return nil, err
	}
	var l *baraLang
	for i := range rel.Langs {
		if rel.Langs[i].Code == req.Lang {
			l = &rel.Langs[i]
		}
	}
	if l == nil {
		return nil, errBaraRel
	}
	btf, err := rel.file(l.btf, baraBtfMax)
	if err != nil {
		return nil, err
	}
	build, ok := baraBuildOf(btf)
	if !ok {
		return nil, errBaraSum
	}
	var pack *baraPack
	var ext []byte
	if l.ext != "" {
		if ext, err = rel.file(l.ext, baraPackMax); err != nil {
			return nil, err
		}
		if pack, err = baraPackParse(ext); err != nil {
			return nil, err
		}
		if pack.Build != build {
			return nil, errBaraPackBuild
		}
	}
	dir := a.baraDir()
	if err := os.WriteFile(filepath.Join(dir, l.btf), btf, 0o644); err != nil {
		return nil, fmt.Errorf("impossibile salvare il file: %v", err)
	}
	if ext != nil {
		if err := os.WriteFile(filepath.Join(dir, l.ext), ext, 0o644); err != nil {
			return nil, fmt.Errorf("impossibile salvare il file: %v", err)
		}
	}
	s := &a.fw
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exp = newExpander(l.btf, baraRelBase+l.btf, btf)
	s.source = "url"
	s.img = nil
	s.cands = nil
	s.baraPack = pack
	res, err := a.fwResult()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"fw": res, "lang": l.Code, "name": l.Name, "version": rel.Version, "pack": pack != nil, "dir": dir}, nil
}

// apiFwBaraPackPick: un file .ext.bin già scaricato
func (a *App) apiFwBaraPackPick(r *http.Request) (interface{}, error) {
	p, err := a.dialog(false, "Scegli il file della lingua di BARA", "File della lingua di BARA (*.ext.bin)|*.ext.bin;*.bin|Tutti i file|*.*", a.baraDir(), "")
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > baraPackMax {
		return nil, errBaraPackBad
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	pack, err := baraPackParse(raw)
	if err != nil {
		return nil, err
	}
	a.fw.mu.Lock()
	a.fw.baraPack = pack
	a.fw.mu.Unlock()
	return map[string]interface{}{"path": p, "bytes": len(pack.Data)}, nil
}

// baraFindPack: il file della lingua adatto al firmware nella radio: quello
// scelto in questa finestra, altrimenti uno di quelli già scaricati
func (a *App) baraFindPack(chosen *baraPack) func(build, length uint32) *baraPack {
	return func(build, length uint32) *baraPack {
		if chosen != nil && chosen.Build == build && chosen.Length == length {
			return chosen
		}
		names, _ := filepath.Glob(filepath.Join(a.baraDir(), "*.ext.bin"))
		sort.Strings(names)
		for _, n := range names {
			fi, err := os.Stat(n)
			if err != nil || !fi.Mode().IsRegular() || fi.Size() > baraPackMax {
				continue
			}
			raw, err := os.ReadFile(n)
			if err != nil {
				continue
			}
			if p, err := baraPackParse(raw); err == nil && p.Build == build && p.Length == length {
				return p
			}
		}
		return nil
	}
}

// apiFwBaraPack: scrive i testi della lingua nella radio accesa con BARA
func (a *App) apiFwBaraPack(r *http.Request) (interface{}, error) {
	var req struct {
		Port string `json:"port"`
		Wait bool   `json:"wait"` // dopo un aggiornamento: aspetta che la radio riparta
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	a.fw.mu.Lock()
	chosen := a.fw.baraPack
	a.fw.mu.Unlock()
	if chosen == nil {
		if names, _ := filepath.Glob(filepath.Join(a.baraDir(), "*.ext.bin")); len(names) == 0 {
			return nil, errBaraPackNone
		}
	}
	wait := time.Duration(0)
	if req.Wait {
		wait = baraPackWait
	}
	return a.startJob("barapack", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set("Attesa della radio", true)
		how, err := baraPackRun(ctx, req.Port, a.baraFindPack(chosen), wait, func() {
			j.set("Scrittura nella radio: non spegnere e non scollegare", false)
		}, j.prog, j.logf)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"baraPack": true, "already": how == baraPackAlready, "noNeed": how == baraPackNoNeed}, nil
	})
}

// baraPackWait: per quanto si aspetta la radio dopo un aggiornamento
var baraPackWait = 75 * time.Second
