//go:build !windows

// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
//
// Questo programma è software libero: puoi ridistribuirlo e/o modificarlo secondo
// i termini della GNU General Public License pubblicata dalla Free Software
// Foundation, versione 3 della licenza o (a tua scelta) qualsiasi versione
// successiva. È distribuito SENZA ALCUNA GARANZIA: vedi il file LICENSE.

package main

import "bytes"

// 4.70: UV-K5 con il firmware Dondji simulata (protocollo della UV-K5, memoria
// letta a blocchi interi fino a 0xB200)
func (dondjiFam) emu(m *genModel, img []byte) genEmu {
	e := &uvk5Emu{img: append([]byte{}, img...), fw: uvk5o(m).emuFW}
	if len(e.img) < dondjiReadSize {
		e.img = append(e.img, bytes.Repeat([]byte{0xFF}, dondjiReadSize-len(e.img))...)
	}
	e.img = e.img[:dondjiReadSize]
	return e
}
