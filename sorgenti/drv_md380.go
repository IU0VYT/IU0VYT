// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
//
// Fonte dei fatti (mappa della memoria, valori di un canale cancellato, ordine
// dei blocchi): dmrconfig (https://github.com/OpenRTX/dmrconfig, licenza BSD a
// 3 clausole, Copyright (C) 2018 Serge Vakulenko KK6ABQ), md380.c. Codice scritto
// da zero in Go da Daniele "IU0VYT" Bonifazi, dicembre 2026.

package main

// Famiglia TYT MD-380 (4.82, punto 5): TYT MD-380 (anche Retevis RT3 e RT8),
// TYT MD-390, Zastone D900, Zastone DP880, Radtel RT-27D. Radio DMR a una banda
// con lo stesso collegamento USB in modalità DFU della famiglia MD-UV380
// (drv_tyt.go: richieste, identificazione, numerazione dei blocchi) e una
// memoria più piccola e diversa.
//
// Memoria (0x40000 byte, 256 blocchi da 1 KB): zone 250 da 64 byte a 0x149E0
// (nome e 16 canali, senza estensione); liste di scansione 250 da 104 byte a
// 0x18860; canali 1000 da 64 byte a 0x1EE00 (validi se il nome non è vuoto).
// Canale: 0 bit 0-1 modo (1 analogico, 2 DMR), bit 2-3 banda (0 12,5, 1 20,
// 2 25 kHz), bit 5 squelch; 1 bit 1 solo ricezione, bit 2-3 slot, bit 4-7 color
// code; 4 bit 5 potenza (1 alta, 0 bassa), bit 6-7 ammissione; 6 contatto;
// 8 TOT; 11 lista di scansione; 12 lista dei gruppi; 16 RX e 20 TX (BCD,
// 10 Hz); 24 tono RX e 26 tono TX; 32 nome (Unicode, 16 caratteri).
// Prima di scrivere si cancellano i quattro settori da 64 KB (0x00000-0x3FFFF).
//
// Come per la famiglia MD-UV380 si gestiscono i canali (frequenze, nome, modo,
// potenza, banda, toni, solo ricezione); le impostazioni DMR dei canali
// esistenti, i contatti, i gruppi, i messaggi e le impostazioni della radio
// restano come sono.

import (
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

const (
	md380MemSize = 0x40000
	md380ChOff   = 0x1EE00
	md380NCh     = 1000
)

type md380Fam struct{}

const md380Note = "Radio DMR a una banda. USB in modalità DFU: serve il driver USB del programma del costruttore (STTub30) oppure WinUSB installato con Zadig. " +
	"Memoria come nel programma libero dmrconfig, confrontata con il suo codice. Si modificano frequenze, nomi (16 caratteri), modo (analogico / DMR), " +
	"potenza, banda, toni e solo ricezione; per i canali DMR anche codice colore, slot, contatto e gruppi di ricezione, nelle colonne della scheda (un contatto o una lista dei gruppi che manca " +
	"nella radio viene aggiunto; un canale DMR nuovo nasce con codice colore 1 e slot 1). " +
	"Gli altri contatti, le altre liste dei gruppi, i messaggi e la rubrica non si toccano. " +
	"Se la radio risponde con un altro nome il programma si ferma prima di leggere o scrivere. Non provata su una radio vera: prima la sola lettura."

func init() {
	for _, x := range []struct{ id, vendor, model, name, ident string }{
		{"tyt-md380", "TYT", "MD-380", "TYT MD-380 / Retevis RT3 / RT8", "DR780"},
		{"tyt-md390", "TYT", "MD-390", "TYT MD-390", "MD390"},
		{"zt-d900", "Zastone", "D900", "Zastone D900", "ZD3688"},
		{"zt-dp880", "Zastone", "DP880", "Zastone DP880", "TP660"},
		{"rtl-rt27d", "Radtel", "RT-27D", "Radtel RT-27D", "ZN><:"},
	} {
		genRegister(&genModel{ID: x.id, Vendor: x.vendor, Model: x.model, RClass: "IU0VYT_MD380_" + strings.ToUpper(strings.ReplaceAll(x.id, "-", "")), Name: x.name,
			Slots: md380NCh, First: 1, NameMax: 16, Charset: charsetASCII,
			Powers: []genPower{{"Alta", 5, 0}, {"Bassa", 1, 2}},
			Bands:  []band{{136000000, 174000000}, {400000000, 480000000}}, Narrow: true, HasScan: false, NoChirp: true,
			DCS: dtcsCodes, Baud: 0, Fam: md380Fam{}, Opt: &tytOpt{ident: x.ident}, Digital: "DMR", Conn: "dfu", Notes: md380Note})
	}
}

func md380Rec(img []byte, i int) []byte { return img[md380ChOff+i*tytChSize:][:tytChSize] }

func md380Valid(img []byte, i int) bool {
	v := binary.LittleEndian.Uint16(md380Rec(img, i)[32:])
	return v != 0 && v != 0xFFFF
}

func (md380Fam) blankImg(m *genModel) []byte { return md380SynthImage() }

func (f md380Fam) Get(m *genModel, img []byte, i int) *Chan {
	if len(img) != md380MemSize || i < 0 || i >= md380NCh || !md380Valid(img, i) {
		return nil
	}
	r := md380Rec(img, i)
	rx, ok1 := rdtyFreq(r[16:])
	tx, ok2 := rdtyFreq(r[20:])
	if !ok1 || !ok2 || rx == 0 {
		return nil
	}
	c := &Chan{Rx: rx, Tx: tx, Name: tytStr(r[32:], 16)}
	c.Dig = r[0]&3 == 2
	c.Narrow = r[0]>>2&3 == 0
	if r[4]>>5&1 == 0 {
		c.Power = 2
	}
	c.TxOff = r[1]>>1&1 == 1
	c.Scan = r[11] != 0
	if !c.Dig {
		c.RxTone = rdtyTone(binary.LittleEndian.Uint16(r[24:]))
		c.TxTone = rdtyTone(binary.LittleEndian.Uint16(r[26:]))
	} else {
		tytContMD.get(img, r, c) // 4.103: codice colore, slot e contatto
	}
	return c
}

// dmrFields (4.103): la scheda ha le colonne «Codice colore», «Slot» e «Contatto»
func (md380Fam) dmrFields() {}

// dmrRxGroups (4.104): quanti gruppi di ricezione tiene un canale
func (md380Fam) dmrRxGroups() int { return tytGLMembers }

// md380Erase: canale cancellato, con gli stessi valori che dmrconfig mette in
// un canale vuoto (controllati byte per byte nelle prove)
func md380Erase(r []byte) {
	copy(r, []byte{
		1 | 1<<5 | 1<<6,    // analogico, 12,5 kHz, squelch normale, bit 6 a 1
		1<<2 | 1<<4,        // slot 1, color code 1
		0,                  // nessuna cifratura
		2<<4 | 1<<6 | 1<<7, // intestazione UDP non compressa, PTT ID non mostrato
		1<<2 | 1<<5,        // potenza alta, ammissione «sempre»
		3 << 6,
		0, 0, // contatto
		4, 0, // TOT 60 s, ritardo
		0, 0, 0, 0, 0, 0xFF, // emergenza, lista di scansione, gruppi
	})
	binary.LittleEndian.PutUint32(r[16:], 0x40000000)
	binary.LittleEndian.PutUint32(r[20:], 0x40000000)
	binary.LittleEndian.PutUint16(r[24:], 0xFFFF)
	binary.LittleEndian.PutUint16(r[26:], 0xFFFF)
	r[28], r[29], r[30], r[31] = 0, 0, 0xFF, 0xFF
	tytPutStr(r[32:], 16, "")
}

func (f md380Fam) Set(m *genModel, img []byte, i int, c *Chan) error {
	if len(img) != md380MemSize {
		return fmt.Errorf("i dati non sono una memoria della %s", m.Name)
	}
	if i < 0 || i >= md380NCh {
		return fmt.Errorf("canale %d fuori dalla memoria", i+1)
	}
	r := md380Rec(img, i)
	if c == nil {
		if md380Valid(img, i) {
			md380Erase(r)
			md380Unlink(img, i)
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
	}
	isNew := !md380Valid(img, i)
	wasDig := r[0]&3 == 2
	// 4.103: i dati DMR si controllano prima di toccare la riga
	dmr, err := tytContMD.check(img, r, i, !isNew && wasDig, c)
	if err != nil {
		return err
	}
	if isNew {
		md380Erase(r)
	}
	name := c.Name
	if strings.TrimSpace(name) == "" {
		// la radio considera vuoto un canale senza nome
		name = fmt.Sprintf("CH %d", i+1)
	}
	tytPutStr(r[32:], 16, name)
	rdtyPutFreq(r[16:], c.Rx)
	tx := c.Tx
	if c.TxOff {
		tx = c.Rx
	}
	rdtyPutFreq(r[20:], tx)
	if c.Dig {
		r[0] = r[0]&^3 | 2
		binary.LittleEndian.PutUint16(r[24:], 0xFFFF)
		binary.LittleEndian.PutUint16(r[26:], 0xFFFF)
		if isNew || !wasDig {
			r[0] &^= 3 << 2 // 12,5 kHz, come dmrconfig per i canali DMR
		}
		if r[4]>>6 == 2 {
			r[4] &^= 3 << 6 // ammissione «tono» non valida per un canale DMR
		}
		tytContMD.put(img, r, dmr)
	} else {
		r[0] = r[0]&^3 | 1
		binary.LittleEndian.PutUint16(r[24:], rdtyToneEnc(rt))
		binary.LittleEndian.PutUint16(r[26:], rdtyToneEnc(tt))
		bw := r[0] >> 2 & 3
		if c.Narrow {
			bw = 0
		} else if bw == 0 || bw == 3 {
			bw = 2
		}
		r[0] = r[0]&^(3<<2) | bw<<2
		if r[4]>>6 == 3 {
			r[4] &^= 3 << 6 // ammissione «color code» non valida in analogico
		}
		if wasDig && !isNew {
			// canale passato da DMR ad analogico: color code 1, slot 1,
			// nessun contatto e nessuna lista dei gruppi
			r[1] = r[1]&^0xFC | 1<<2 | 1<<4
			r[6], r[7], r[12] = 0, 0, 0
		}
	}
	if m.powerIndex(c.Power) == 0 {
		r[4] |= 1 << 5
	} else {
		r[4] &^= 1 << 5
	}
	if c.TxOff {
		r[1] |= 1 << 1
	} else {
		r[1] &^= 1 << 1
	}
	if isNew {
		md380ZoneAdd(img, i)
	}
	return nil
}

// ---------------------------------------------------------------- zone e liste

// le zone e le liste di scansione stanno agli stessi indirizzi della famiglia
// MD-UV380 (tytZone, tytScan), ma una zona ha solo i suoi 16 canali
func md380ZoneList(img []byte, z int) tytList { return tytList{tytZone(img, z)[32:64]} }

// md380Unlink toglie il canale i (numero i+1) da zone e liste di scansione
func md380Unlink(img []byte, i int) {
	cnum := uint16(i + 1)
	for z := 0; z < tytNZones; z++ {
		if tytZoneValid(img, z) {
			tytDrop(md380ZoneList(img, z), cnum)
		}
	}
	for s := 0; s < tytNScan; s++ {
		if !tytScanValid(img, s) {
			continue
		}
		sl := tytScan(img, s)
		tytDrop(tytList{sl[42:104]}, cnum)
		for _, p := range []int{32, 34, 36} {
			if binary.LittleEndian.Uint16(sl[p:]) == cnum {
				binary.LittleEndian.PutUint16(sl[p:], 0xFFFF)
			}
		}
	}
}

// md380ZoneAdd: canale nuovo nella prima zona con un posto libero, altrimenti
// in una zona nuova («Zone n»); se non c'è più posto il canale resta fuori
// dalle zone (si aggiunge dalla radio o dal programma del costruttore)
func md380ZoneAdd(img []byte, i int) {
	cnum := uint16(i + 1)
	for z := 0; z < tytNZones; z++ {
		if !tytZoneValid(img, z) {
			continue
		}
		for _, v := range md380ZoneList(img, z).get() {
			if v == cnum {
				return
			}
		}
	}
	for z := 0; z < tytNZones; z++ {
		if !tytZoneValid(img, z) {
			continue
		}
		l := md380ZoneList(img, z)
		if v := l.get(); len(v) < l.size() {
			l.put(append(v, cnum))
			return
		}
	}
	for z := 0; z < tytNZones; z++ {
		if tytZoneValid(img, z) {
			continue
		}
		zr := tytZone(img, z)
		for k := range zr {
			zr[k] = 0
		}
		tytPutStr(zr, 16, fmt.Sprintf("Zone %d", z+1))
		binary.LittleEndian.PutUint16(zr[32:], cnum)
		return
	}
}

func (f md380Fam) Rec(m *genModel, img []byte, i int) []byte {
	return append([]byte{}, md380Rec(img, i)...)
}

func (f md380Fam) PutRec(m *genModel, img []byte, i int, raw []byte) {
	if len(raw) != tytChSize {
		return
	}
	was := md380Valid(img, i)
	copy(md380Rec(img, i), raw)
	if !was && md380Valid(img, i) {
		md380ZoneAdd(img, i)
	}
}

func (f md380Fam) Match(m *genModel, img []byte) bool { return len(img) == md380MemSize }

// md380SynthImage: memoria vuota (canali, zone e liste cancellati come fa dmrconfig)
func md380SynthImage() []byte {
	img := make([]byte, md380MemSize)
	for k := range img {
		img[k] = 0xFF
	}
	for i := 0; i < md380NCh; i++ {
		md380Erase(md380Rec(img, i))
	}
	for z := 0; z < tytNZones; z++ {
		zr := tytZone(img, z)
		for k := range zr {
			zr[k] = 0
		}
	}
	for s := 0; s < tytNScan; s++ {
		sl := tytScan(img, s)
		for k := range sl {
			sl[k] = 0
		}
		binary.LittleEndian.PutUint16(sl[32:], 0xFFFF)
		binary.LittleEndian.PutUint16(sl[34:], 0xFFFF)
		binary.LittleEndian.PutUint16(sl[36:], 0xFFFF)
		sl[38], sl[39], sl[40], sl[41] = 0xF1, 500/25, 2000/250, 0xFF
	}
	return img
}

// ---------------------------------------------------------------- via USB

func (f md380Fam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	nb := md380MemSize / 1024
	prog(0, nb, "Collegamento con la radio…")
	s, info, err := tytOpen(ctx, m)
	if err != nil {
		return nil, info, err
	}
	defer s.p.Close()
	img := make([]byte, md380MemSize)
	for bno := 0; bno < nb; bno++ {
		prog(bno, nb, "Lettura…")
		d, err := s.ctl(true, dfuUpload, tytPhys(bno), nil, 1024)
		if err != nil {
			return nil, info, err
		}
		if len(d) != 1024 {
			return nil, info, rErr("blocco %d incompleto", bno)
		}
		copy(img[bno*1024:], d)
		if err := s.getStatus(); err != nil {
			return nil, info, err
		}
	}
	if err := s.reboot(); err != nil {
		return nil, info, err
	}
	prog(nb, nb, "Lettura completata")
	return img, info, nil
}

func (f md380Fam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) != md380MemSize {
		return "", fmt.Errorf("i dati non sono una memoria della %s", m.Name)
	}
	nb := md380MemSize / 1024
	sectors := []uint32{0, 0x10000, 0x20000, 0x30000}
	total := len(sectors) + nb
	prog(0, total, "Collegamento con la radio…")
	s, info, err := tytOpen(ctx, m)
	if err != nil {
		return info, err
	}
	defer s.p.Close()
	// cancellazione dei quattro settori, poi indirizzo 0
	if err := s.getStatus(); err != nil {
		return info, err
	}
	if err := s.waitIdle(); err != nil {
		return info, err
	}
	if err := s.command(0x91, 0x01); err != nil {
		return info, err
	}
	time.Sleep(100 * time.Millisecond)
	for k, a := range sectors {
		prog(k, total, "Cancellazione della memoria dei canali…")
		if err := s.addrCmd(0x41, a); err != nil {
			return info, err
		}
	}
	if err := s.addrCmd(0x21, 0); err != nil {
		return info, err
	}
	for bno := 0; bno < nb; bno++ {
		prog(len(sectors)+bno, total, "Scrittura…")
		if _, err := s.ctl(false, dfuDnload, tytPhys(bno), img[bno*1024:(bno+1)*1024], 0); err != nil {
			return info, err
		}
		if err := s.getStatus(); err != nil {
			return info, err
		}
		if err := s.waitIdle(); err != nil {
			return info, err
		}
	}
	if err := s.reboot(); err != nil {
		return info, err
	}
	prog(total, total, "Scrittura completata")
	return info, nil
}
