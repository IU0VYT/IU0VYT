// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Caricatore della serie 5 delle Quansheng UV-K5 (4.63). Alcune UV-K5 della prima
// serie (microcontrollore DP32G030) hanno il caricatore 5.00.01 al posto del
// 2.00.06: si annuncia con il pacchetto 0x057A invece di 0x0518 e accetta solo
// blocchi cifrati in AES-128-CBC.
//
// Protocollo e chiave come pubblicati dal programma libero K5TOOL di qrp73
// (https://github.com/qrp73/K5TOOL, GNU GPL versione 3, la stessa licenza di
// questo programma), riscritto da zero in Go:
//   - PC -> radio 0x057D: versione del firmware (16 byte) e numero della chiave;
//   - la radio risponde con il suo annuncio 0x057A;
//   - PC -> radio 0x057B: identificativo (4 byte), numero del blocco e numero dei
//     blocchi (2 + 2 byte, il meno significativo per primo), lunghezza utile
//     (2 byte), 2 byte a zero, 256 byte cifrati; la catena CBC prosegue da un
//     blocco al successivo; l'ultimo blocco si completa con FF prima di cifrare;
//   - radio -> PC 0x057C: identificativo, numero del blocco, esito (0 = scritto).
// Delle 16 coppie chiave / vettore del caricatore serve solo la numero 0, come in
// K5TOOL: le altre non sono incluse.

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"time"
)

// coppia numero 0 nell'ordine in cui è pubblicata (parole da 32 bit da rovesciare)
const (
	k5v5Key0 = "e16e0d29e0c83418987f9433f5ff620e"
	k5v5Iv0  = "14b7a2be0223e259b2066d8886977e36"
)

// k5v5Words: rovescia i byte di ogni parola da 32 bit
func k5v5Words(s string) []byte {
	b, _ := hex.DecodeString(s)
	for i := 0; i+4 <= len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	return b
}

func k5v5Block() (cipher.Block, []byte) {
	c, err := aes.NewCipher(k5v5Words(k5v5Key0))
	if err != nil {
		panic(err)
	}
	return c, k5v5Words(k5v5Iv0)
}

// k5v5Seq: identificativo del trasferimento (lo stesso valore fisso del caricatore 2.x)
const k5v5Seq = 0x1D9F8D8A

// k5v5Update invia il firmware a un caricatore della serie 5 che si è già
// annunciato (bl = versione letta dall'annuncio).
func k5v5Update(ctx context.Context, p Port, bl string, ver, fw []byte, prog Progress, logf func(string), started func()) (int64, error) {
	if len(fw) == 0 || len(fw) > k5FwMax {
		return 0, fmt.Errorf("dimensione del firmware non valida")
	}
	v := make([]byte, k5FwVerLen)
	copy(v, ver)
	// stessa regola del caricatore 2.x: il primo carattere della versione deve
	// essere quello del caricatore, oppure «*»
	if v[0] != '*' && (bl == "" || v[0] != bl[0]) {
		return 0, rErr("il firmware (versione %s, per %s) non è per questa radio: il suo caricatore è il %s (%s). La radio non è stata modificata",
			k5VerString(v), k5Family(v[0]), bl, k5Family('5'))
	}
	logf("Caricatore della serie 5: trasferimento cifrato")
	req := append([]byte{0x7D, 0x05, 0x14, 0x00}, v...)
	req = append(req, 0x00, 0x00, 0x00, 0x00) // numero della chiave (0) e riempimento
	if err := p.Write(k5BootPacket(req)); err != nil {
		return 0, err
	}
	ok := false
	end := time.Now().Add(5 * time.Second)
	for !ok {
		if time.Now().After(end) {
			return 0, rErr("la radio non ha risposto alla versione del firmware")
		}
		f, err := k5ReadFrame(ctx, p, time.Second)
		if err == errCancelled {
			return 0, err
		}
		ok = err == nil && len(f) >= 2 && f[0] == 0x7A && f[1] == 0x05
	}
	blk, iv := k5v5Block()
	enc := cipher.NewCBCEncrypter(blk, iv)
	count := (len(fw) + k5FwBlock - 1) / k5FwBlock
	var sent int64
	for n := 0; n < count; n++ {
		if ctx.Err() != nil {
			return sent, errCancelled
		}
		a := n * k5FwBlock
		prog(a, len(fw), "Invio del firmware…")
		used := min(k5FwBlock, len(fw)-a)
		plain := make([]byte, k5FwBlock)
		for i := range plain {
			plain[i] = 0xFF
		}
		copy(plain, fw[a:a+used])
		data := make([]byte, k5FwBlock)
		enc.CryptBlocks(data, plain)
		cmd := append([]byte{0x7B, 0x05, 0x0C, 0x01,
			byte(k5v5Seq & 0xFF), byte(k5v5Seq >> 8 & 0xFF), byte(k5v5Seq >> 16 & 0xFF), byte(k5v5Seq >> 24),
			byte(n), byte(n >> 8), byte(count), byte(count >> 8), byte(used), byte(used >> 8), 0x00, 0x00}, data...)
		if n == 0 {
			started()
		}
		if err := p.Write(k5BootPacket(cmd)); err != nil {
			return sent, err
		}
		done := false
		bend := time.Now().Add(k5BlockWait)
		for !done {
			if time.Now().After(bend) {
				return sent, rErr("nessuna conferma della radio per il blocco 0x%04X", a)
			}
			f, err := k5ReadFrame(ctx, p, k5BlockWait)
			if err == errCancelled {
				return sent, err
			}
			if err != nil || len(f) < 2 || f[0] == 0x7A {
				continue // l'annuncio può ripetersi ancora
			}
			if len(f) >= 11 && f[0] == 0x7C && f[1] == 0x05 && int(f[8])|int(f[9])<<8 == n {
				if f[10] != 0 {
					return sent, rErr("la radio ha rifiutato il blocco 0x%04X (esito %d)", a, f[10])
				}
				done = true
			}
		}
		sent += int64(used)
	}
	prog(len(fw), len(fw), "Firmware inviato")
	logf(fmt.Sprintf("Firmware inviato: %d blocchi", count))
	return sent, nil
}
