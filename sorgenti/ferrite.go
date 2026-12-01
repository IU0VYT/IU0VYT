// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Firmware Ferrite per la Radtel RT-950 Pro (4.49, prima parte): pacchetti del
// collegamento e record dei canali.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ferrite_RT950Pro.md, che riporta
// solo i fatti del protocollo come li pubblica l'autore del firmware nelle sue
// pagine di documentazione (ferritefw.dev/dev/link-protocol e /dev/codeplug,
// lette il 30/11/2026). Il firmware Ferrite ha una licenza che non permette di
// riusarne il codice: qui non ce n'è nemmeno una riga.
//
// Pacchetto: tipo (1 byte), sequenza (1), dati (0-240), CRC-16 (2 byte, il più
// basso per primo; CRC-16/CCITT-FALSE su tipo, sequenza e dati); il tutto
// codificato in COBS e chiuso da un byte 00. Le risposte hanno il tipo della
// richiesta con il bit 0x80 e il primo byte dei dati è l'esito.
//
// In questa prima parte NON c'è ancora il driver: mancano la conferma della
// velocità del cavo e dei tempi, che la documentazione non dà.

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	ferMaxPayload = 240
	ferChanLen    = 41 // record del canale (versione 2); le versioni vecchie ne hanno 40
	ferNameLen    = 16
	ferMaxChan    = 4000
	ferNoZone     = 0xFFFF
)

// esiti delle risposte
const (
	ferOK       = 0
	ferBadFrame = 1
	ferUnknown  = 2
	ferBadArg   = 3
	ferRefused  = 4
	ferNeedPIN  = 5
	ferBusy     = 7
	ferNotFound = 8
	ferInvalid  = 9
	ferUserStop = 10
)

// messaggi già tradotti nelle 12 lingue (non se ne aggiungono senza bisogno)
var errFerFrame = errors.New("risposta inattesa della radio")

// ferCRC: CRC-16/CCITT-FALSE (polinomio 0x1021, valore iniziale 0xFFFF)
func ferCRC(b []byte) uint16 {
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

// cobsEncode: codifica COBS (nessun byte 00 nel risultato; il 00 di chiusura lo
// aggiunge chi invia)
func cobsEncode(in []byte) []byte {
	out := make([]byte, 1, len(in)+len(in)/254+2)
	code, pos := byte(1), 0
	for _, b := range in {
		if b == 0 {
			out[pos] = code
			pos = len(out)
			out = append(out, 0)
			code = 1
			continue
		}
		out = append(out, b)
		code++
		if code == 0xFF {
			out[pos] = code
			pos = len(out)
			out = append(out, 0)
			code = 1
		}
	}
	out[pos] = code
	return out
}

// cobsDecode: decodifica (in senza il 00 di chiusura)
func cobsDecode(in []byte) ([]byte, error) {
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); {
		code := int(in[i])
		if code == 0 || i+code > len(in) {
			return nil, errFerFrame
		}
		out = append(out, in[i+1:i+code]...)
		i += code
		if code < 0xFF && i < len(in) {
			out = append(out, 0)
		}
	}
	return out, nil
}

// ferFrame: pacchetto pronto da inviare (con il 00 di chiusura)
func ferFrame(typ, seq byte, payload []byte) ([]byte, error) {
	if len(payload) > ferMaxPayload {
		return nil, errFerFrame
	}
	body := make([]byte, 0, len(payload)+4)
	body = append(body, typ, seq)
	body = append(body, payload...)
	body = binary.LittleEndian.AppendUint16(body, ferCRC(body))
	return append(cobsEncode(body), 0), nil
}

// ferParse: tipo, sequenza e dati di un pacchetto ricevuto (raw senza il 00 di
// chiusura); errore se il pacchetto è rovinato
func ferParse(raw []byte) (typ, seq byte, payload []byte, err error) {
	body, err := cobsDecode(raw)
	if err != nil || len(body) < 4 || len(body) > ferMaxPayload+4 {
		return 0, 0, nil, errFerFrame
	}
	n := len(body) - 2
	if binary.LittleEndian.Uint16(body[n:]) != ferCRC(body[:n]) {
		return 0, 0, nil, errFerFrame
	}
	return body[0], body[1], body[2:n], nil
}

// ferChan: canale di Ferrite, con i campi che il programma usa; gli altri byte
// del record restano quelli letti dalla radio (raw)
type ferChan struct {
	Num    int    // 1-4000
	Zone   int    // 1-512; 0 = nessuna
	RxHz   int64  // frequenza di ricezione
	Name   string // fino a 16 caratteri ASCII
	Mode   int    // 0 FM, 1 NFM, 2 AM
	RxTone uint16 // 0 nessuno; CTCSS in decimi di Hz; DCS: bit 15, bit 14 invertito, codice in base 8
	TxTone uint16
	Offset int64 // Hz, con segno; in «split» è la frequenza di trasmissione
	Power  int   // 0 bassa, 1 media, 2 alta
	Split  bool
	raw    [ferChanLen]byte
}

// ferChanDecode: record letto dalla radio (41 byte; 40 nelle versioni vecchie:
// l'ultimo byte vale zero)
func ferChanDecode(b []byte) (*ferChan, error) {
	if len(b) != ferChanLen && len(b) != ferChanLen-1 {
		return nil, errors.New("record troncato")
	}
	c := &ferChan{}
	copy(c.raw[:], b)
	r := c.raw[:]
	c.Num = int(binary.LittleEndian.Uint16(r[0:])) + 1
	if z := binary.LittleEndian.Uint16(r[2:]); z != ferNoZone {
		c.Zone = int(z) + 1
	}
	c.RxHz = int64(binary.LittleEndian.Uint32(r[4:])) * 10
	n := 0
	for n < ferNameLen && r[8+n] != 0 {
		n++
	}
	c.Name = string(r[8 : 8+n])
	c.Mode = int(r[24])
	c.RxTone = binary.LittleEndian.Uint16(r[26:])
	c.TxTone = binary.LittleEndian.Uint16(r[28:])
	c.Offset = int64(int32(binary.LittleEndian.Uint32(r[30:]))) * 10
	c.Power = int(r[34])
	c.Split = r[38]&2 != 0
	if c.Num > ferMaxChan || c.Mode > 2 || c.Power > 2 {
		return nil, errFerFrame
	}
	return c, nil
}

// encode: record da scrivere; i byte che il programma non conosce restano
// quelli letti
func (c *ferChan) encode() ([]byte, error) {
	if c.Num < 1 || c.Num > ferMaxChan || c.Zone < 0 || c.Zone > 512 || c.Mode < 0 || c.Mode > 2 || c.Power < 0 || c.Power > 2 {
		return nil, fmt.Errorf("canale %d: valori che la radio non accetta", c.Num)
	}
	if c.RxHz <= 0 || c.RxHz%10 != 0 || c.RxHz/10 > 0xFFFFFFFF || c.Offset%10 != 0 || c.Offset/10 < -1<<31 || c.Offset/10 > 1<<31-1 {
		return nil, fmt.Errorf("canale %d: frequenza RX non valida", c.Num)
	}
	if len(c.Name) > ferNameLen {
		return nil, fmt.Errorf("canale %d: valori che la radio non accetta", c.Num)
	}
	for i := 0; i < len(c.Name); i++ {
		if c.Name[i] < 0x20 || c.Name[i] > 0x7E {
			return nil, fmt.Errorf("canale %d: valori che la radio non accetta", c.Num)
		}
	}
	r := c.raw
	binary.LittleEndian.PutUint16(r[0:], uint16(c.Num-1))
	z := uint16(ferNoZone)
	if c.Zone > 0 {
		z = uint16(c.Zone - 1)
	}
	binary.LittleEndian.PutUint16(r[2:], z)
	binary.LittleEndian.PutUint32(r[4:], uint32(c.RxHz/10))
	for i := 0; i < ferNameLen; i++ {
		r[8+i] = 0
	}
	copy(r[8:], c.Name)
	r[24] = byte(c.Mode)
	r[25] = 0
	if c.Mode == 1 {
		r[25] = 1 // «stretto» va insieme a NFM
	}
	binary.LittleEndian.PutUint16(r[26:], c.RxTone)
	binary.LittleEndian.PutUint16(r[28:], c.TxTone)
	binary.LittleEndian.PutUint32(r[30:], uint32(int32(c.Offset/10)))
	r[34] = byte(c.Power)
	r[38] &^= 2
	if c.Split {
		r[38] |= 2
	}
	return r[:], nil
}
