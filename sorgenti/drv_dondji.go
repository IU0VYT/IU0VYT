// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
//
// Questo programma è software libero: puoi ridistribuirlo e/o modificarlo secondo
// i termini della GNU General Public License pubblicata dalla Free Software
// Foundation, versione 3 della licenza o (a tua scelta) qualsiasi versione
// successiva. È distribuito SENZA ALCUNA GARANZIA: vedi il file LICENSE.

// 4.70: Quansheng UV-K5 / UV-K6 V3 con il firmware «Dondji» (叮咚鸡), che deriva
// da F4HWN 5.3.1. Mappa della memoria, regole dei canali e zona scritta sono i
// fatti descritti dal driver di CHIRP dondji.py (Copyright 2026 赵昕 BG8ADW,
// GPL-3.0-or-later); il codice è scritto da zero in Go. Il collegamento è
// quello della UV-K5 (drv_uvk5.go), a 38400 baud.
//
// Memoria: 1024 canali da 16 byte da 0x0000, 1024 nomi da 16 byte (UTF-8) da
// 0x4000, 1031 attributi da 2 byte da 0x8000. La radio risponde fino a 0xB190;
// impostazioni (0xA000) e taratura (0xB000) si leggono ma non si scrivono mai:
// la scrittura si ferma al blocco che contiene 0x90DF.
//
// Differenze volute dal driver di CHIRP:
//   - un canale scritto in una posizione vuota parte da un record azzerato (in
//     CHIRP restano i bit a 1 della memoria vuota: blocco della trasmissione e
//     «canale occupato» attivi);
//   - AM / USB di un canale restano se la frequenza non cambia; un canale nuovo
//     nella banda aerea nasce in AM.

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type dondjiFam struct{}

const dondjiFormat = `
struct {
  ul32 freq;
  ul32 offset;
  u8 rxcode;
  u8 txcode;
  u8 txcodeflag:4,
     rxcodeflag:4;
  u8 modulation:4,
     offsetDir:4;
  u8 __U1:1,
     txLock:1,
     busyLock:1,
     txpower:3,
     bandwidth:1,
     fRev:1;
  u8 __U2:4,
     dtmf_pttid:3,
     dtmf_decode:1;
  u8 step;
  u8 __U3;
} channel[1024];

struct {
  char name[16];
} channelname[1024];

struct {
  u8 __UNUSED04:3,
     compander:2,
     band:3;
  u8 scanlist;
} ch_attr[1031];
`

const (
	dondjiChans    = 1024
	dondjiNameAt   = 0x4000
	dondjiAttrAt   = 0x8000
	dondjiMemSize  = 0xB190 // memoria che la radio lascia leggere
	dondjiReadSize = 0xB200 // letta a blocchi interi da 0x80
	dondjiProgSize = 0x90E0 // zona scritta (l'ultimo blocco arriva a 0x90FF)
	dondjiNameMax  = 15     // byte UTF-8 del nome
	dondjiMinHz    = 18000000
	dondjiMaxHz    = 1300000000
	dondjiWait     = 6 * time.Second
)

func dondjiApprove(fw string) bool {
	return strings.HasPrefix(fw, "BD1AHN") || strings.HasPrefix(fw, "Dondji")
}

func init() {
	genRegister(&genModel{ID: "qs-uvk5-dondji", Vendor: "Quansheng", Model: "UV-K5", Variant: "Dondji", RClass: "DondjiRadio",
		Name:  "Quansheng UV-K5 / UV-K6 V3 (firmware Dondji)",
		Slots: dondjiChans, First: 1, NameMax: dondjiNameMax, Charset: "",
		Powers: []genPower{{"Bassa 1 W (o inferiore, se già impostata)", 1, 2}, {"Media 2 W", 2, 1}, {"Alta 5 W", 5, 0}},
		Bands:  []band{{dondjiMinHz, dondjiMaxHz}}, Narrow: true, HasScan: false, NoTxOff: true,
		DCS: dtcsCodes, Baud: 38400, Fam: dondjiFam{},
		Opt:   &uvk5Opt{approve: dondjiApprove, emuFW: "Dondji v1.0"},
		Notes: dondjiNote})
}

const dondjiNote = "Firmware libero Dondji per UV-K5 / UV-K6 V3 (la radio risponde «Dondji …» o «BD1AHN …»): 1024 canali, nomi anche in caratteri " +
	"cinesi. Accendi la radio, poi collega il cavo. Si scrivono solo i canali: impostazioni e taratura non si toccano mai. Driver di CHIRP."

func (dondjiFam) mem() *bwEl                 { return bwMust(dondjiFormat) }
func (f dondjiFam) layout(m *genModel) *bwEl { return f.mem() }

func (dondjiFam) rec(img []byte, i int) []byte  { return img[i*16 : i*16+16] }
func (dondjiFam) name(img []byte, i int) []byte { return img[dondjiNameAt+i*16 : dondjiNameAt+i*16+16] }
func (dondjiFam) attr(img []byte, i int) []byte { return img[dondjiAttrAt+i*2 : dondjiAttrAt+i*2+2] }

func (f dondjiFam) Rec(m *genModel, img []byte, i int) []byte {
	out := append([]byte{}, f.rec(img, i)...)
	out = append(out, f.name(img, i)...)
	return append(out, f.attr(img, i)...)
}

func (f dondjiFam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) < 34 {
		return
	}
	copy(f.rec(img, i), raw[:16])
	copy(f.name(img, i), raw[16:32])
	copy(f.attr(img, i), raw[32:34])
}

func (dondjiFam) Match(m *genModel, img []byte) bool { return false }
func (dondjiFam) crossband() bool                    { return true }

func (f dondjiFam) empty(img []byte, i int) bool {
	fr := binary.LittleEndian.Uint32(f.rec(img, i))
	return fr == 0 || fr == 0xFFFFFFFF
}

// banda del canale negli attributi (soglie del firmware)
func dondjiBand(hz int64) byte {
	for k, lim := range []int64{108000000, 137000000, 174000000, 350000000, 400000000, 470000000} {
		if hz < lim {
			return byte(k)
		}
	}
	return 6
}

// dondjiName: nome fino al primo 00 o FF, UTF-8 (un byte non valido diventa «�»)
func dondjiName(raw []byte) string {
	end := len(raw)
	for k, b := range raw {
		if b == 0x00 || b == 0xFF {
			end = k
			break
		}
	}
	return strings.TrimRight(strings.ToValidUTF8(string(raw[:end]), "\uFFFD"), " \t\r\n\v\f")
}

// dondjiNameBytes: nome in UTF-8 accorciato a caratteri interi entro 15 byte
func dondjiNameBytes(name string) []byte {
	for len(name) > dondjiNameMax {
		_, n := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-n]
	}
	return []byte(name)
}

func (f dondjiFam) Get(m *genModel, img []byte, i int) *Chan {
	if f.empty(img, i) {
		return nil
	}
	r := f.rec(img, i)
	le := binary.LittleEndian
	c := &Chan{Rx: int64(le.Uint32(r)) * 10, Scan: true}
	c.Tx = c.Rx
	off := int64(le.Uint32(r[4:])) * 10
	switch r[11] & 0x0F {
	case 1:
		c.Tx = c.Rx + off
	case 2:
		c.Tx = c.Rx - off
	}
	tf, rf := int64(r[10]>>4), int64(r[10]&0x0F)
	if tf <= 3 && rf <= 3 { // oltre 3: record mai inizializzato, nessun tono
		c.TxTone = uvk5ToneDec(tf, int64(r[9]))
		c.RxTone = uvk5ToneDec(rf, int64(r[8]))
	}
	c.Narrow = r[12]&0x02 != 0
	c.Power = f4PowerSem(int64(r[12] >> 2 & 7))
	c.Name = dondjiName(f.name(img, i))
	return c
}

func (dondjiFam) fit(m *genModel, c *Chan) (bool, string) {
	return genRangeFit(c, dondjiMinHz, dondjiMaxHz)
}

func (dondjiFam) toneOK(t, r genTone) bool {
	ok := func(g genTone) bool {
		switch g.Mode {
		case "Tone":
			return idxInt(chirpTones, g.Hz10) >= 0
		case "DTCS":
			return idxInt(dtcsCodes, g.Code) >= 0
		}
		return true
	}
	return ok(t) && ok(r)
}

// powerKeep: livello da scrivere (0-7); quello che c'è resta se ha lo stesso significato
func (f dondjiFam) powerKeep(img []byte, i int, sem int) int64 {
	if !f.empty(img, i) {
		if old := int64(f.rec(img, i)[12] >> 2 & 7); f4PowerSem(old) == sem {
			return old
		}
	}
	return f4PowerRaw(sem)
}

// chirpPower: indice della potenza in CHIRP (USER, LOW 1-5, MID, HIGH = valore del campo)
func (f dondjiFam) chirpPower(m *genModel, img []byte, i int, sem int) int {
	return int(f.powerKeep(img, i, sem))
}

func (f dondjiFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	r, nm, at := f.rec(img, i), f.name(img, i), f.attr(img, i)
	if c == nil {
		for k := range r {
			r[k] = 0xFF
		}
		for k := range nm {
			nm[k] = 0xFF
		}
		at[0], at[1] = 0xFF, 0xFF
		return nil
	}
	if c.TxOff {
		return fmt.Errorf("con il firmware F4HWN la trasmissione si blocca dal menu della radio (TxLock), non dal canale")
	}
	if c.Rx%10 != 0 || c.Rx < dondjiMinHz || c.Rx > dondjiMaxHz {
		return fmt.Errorf("frequenza %s MHz fuori dai limiti della radio", fmtMHz(c.Rx))
	}
	if c.Tx%10 != 0 || c.Tx < dondjiMinHz || c.Tx > dondjiMaxHz {
		return fmt.Errorf("la radio non può memorizzare la frequenza di trasmissione %s MHz", fmtMHz(c.Tx))
	}
	tt, err := genToneParse(c.TxTone)
	if err != nil {
		return err
	}
	rt, err := genToneParse(c.RxTone)
	if err != nil {
		return err
	}
	if !f.toneOK(tt, rt) {
		return fmt.Errorf("tono non disponibile su questa radio")
	}
	if !utf8.ValidString(c.Name) || strings.ContainsAny(c.Name, "\x00\uFFFD") {
		return fmt.Errorf("carattere non ammesso nel nome")
	}
	le := binary.LittleEndian
	power := f.powerKeep(img, i, c.Power)
	mod := byte(0)
	if f.empty(img, i) {
		// posizione vuota: si parte da un record azzerato (vedi in testa al file)
		for k := range r {
			r[k] = 0
		}
		if c.Rx >= 108000000 && c.Rx < 137000000 {
			mod = 1
		}
	} else if int64(le.Uint32(r))*10 == c.Rx {
		if mod = r[11] >> 4; mod > 2 {
			mod = 0
		}
	} else if c.Rx >= 108000000 && c.Rx < 137000000 {
		mod = 1
	}
	if r[14] >= 24 { // passo fuori tabella: il primo (2,5 kHz)
		r[14] = 0
	}
	le.PutUint32(r, uint32(c.Rx/10))
	dir := byte(0)
	switch {
	case c.Tx > c.Rx:
		dir = 1
		le.PutUint32(r[4:], uint32((c.Tx-c.Rx)/10))
	case c.Tx < c.Rx:
		dir = 2
		le.PutUint32(r[4:], uint32((c.Rx-c.Tx)/10))
	default:
		le.PutUint32(r[4:], 0)
	}
	r[11] = mod<<4 | dir
	tf, tc := uvk5ToneEnc(tt)
	rf, rc := uvk5ToneEnc(rt)
	r[8], r[9], r[10] = byte(rc), byte(tc), byte(tf)<<4|byte(rf)
	narrow := byte(0)
	if c.Narrow && mod != 2 {
		narrow = 0x02
	}
	r[12] = r[12]&0xE1 | byte(power)<<2 | narrow
	raw := dondjiNameBytes(strings.TrimRight(c.Name, " "))
	for k := range nm {
		nm[k] = 0
	}
	copy(nm, raw)
	comp, scan := byte(0), byte(1)
	if !(at[0] == 0xFF && at[1] == 0xFF) {
		comp = at[0] >> 3 & 3
		if scan = at[1]; scan == 0xFF {
			scan = 1
		}
	}
	at[0], at[1] = dondjiBand(c.Rx)|comp<<3, scan
	return nil
}

func (dondjiFam) connect(ctx context.Context, m *genModel, port string) (Port, *uvk5Sess, string, error) {
	p, err := openPort(port, 38400)
	if err != nil {
		return nil, nil, "", err
	}
	s := &uvk5Sess{ctx: ctx, p: p, wait: dondjiWait}
	fw, err := s.start(m)
	if err != nil {
		p.Close()
		return nil, nil, fw, err
	}
	return p, s, fw, nil
}

func (f dondjiFam) quick(ctx context.Context, m *genModel, port string) error {
	p, err := openPort(port, 38400)
	if err != nil {
		return err
	}
	defer p.Close()
	_, err = (&uvk5Sess{ctx: ctx, p: p}).start(m)
	return err
}

func (f dondjiFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	mem, _, note, err := f.DownloadMeta(ctx, m, port, prog)
	return mem, note, err
}

func (f dondjiFam) DownloadMeta(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, map[string]interface{}, string, error) {
	prog(0, dondjiReadSize, "Collegamento con la radio…")
	p, s, fw, err := f.connect(ctx, m, port)
	if err != nil {
		return nil, nil, "", err
	}
	defer p.Close()
	var data []byte
	for a := 0; a < dondjiMemSize; a += uvk5Block {
		if ctx.Err() != nil {
			return nil, nil, "", errCancelled
		}
		prog(a, dondjiReadSize, "Lettura…")
		b, err := s.readMem(a, uvk5Block)
		if err != nil {
			return nil, nil, "", err
		}
		data = append(data, b...)
	}
	prog(dondjiReadSize, dondjiReadSize, "Lettura completata")
	return data, map[string]interface{}{"uvk5_firmware": fw}, "Firmware della radio: " + fw, nil
}

func (f dondjiFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < dondjiMemSize {
		return "", fmt.Errorf("immagine della memoria incompleta")
	}
	prog(0, dondjiProgSize, "Collegamento con la radio…")
	p, s, fw, err := f.connect(ctx, m, port)
	if err != nil {
		return "", err
	}
	defer p.Close()
	// canali, nomi e attributi: impostazioni (0xA000) e taratura (0xB000) mai
	for a := 0; a < dondjiProgSize; a += uvk5Block {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(a, dondjiProgSize, "Scrittura…")
		if err := s.writeMem(a, img[a:a+uvk5Block]); err != nil {
			return "", err
		}
	}
	_ = s.cmd([]byte{0xdd, 0x05, 0x00, 0x00})
	prog(dondjiProgSize, dondjiProgSize, "Scrittura completata")
	return "Firmware della radio: " + fw, nil
}
