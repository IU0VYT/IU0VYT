// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Retevis H777D, versioni FRS e PMR (4.49): 16 canali con i nomi.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Retevis_H777D.md, ricavata dai
// due programmi del costruttore «H777D-FRS» e «H777D-PMR» (Setup 0509, stessa
// famiglia «BF480» della B3S; fra loro cambiano solo nomi e testi). Qui non c'è
// codice loro.
//
// Stesso saluto della B3S e stessi canali di 16 byte da 0x0000 (frequenze, toni,
// potenza, scansione come nelle UV-5R). In più:
//   - si leggono 40 blocchi da 64 byte: 0x0000-0x00FF e 0x0800-0x10FF;
//   - i nomi stanno a 0x1000, una riga di 16 byte per canale: 12 byte di nome
//     (FF dove non c'è), gli ultimi 4 non si toccano. Il programma li tratta come
//     testo cinese (GB2312); qui solo ASCII, e un byte che non lo è si salta;
//   - un canale nuovo nasce a banda larga con la scansione, come nel programma
//     (che non lascia cambiare la banda);
//   - attese: quelle del file .ini installato con il programma (170 ms dopo ogni
//     invio, 185 per le righe scritte, 210 per i blocchi letti).
//
// Scrittura prudente: i 16 canali e le 16 righe dei nomi, poi la chiusura. Il
// programma scrive anche 0x0800, 0x0A00-0x0CFF, 0x0E00-0x0E8F e 0x0F00-0x0F6F
// (impostazioni e altro): qui non si scrivono finché non si sa che cosa
// contengono. Le scritture «di servizio» del programma (0x1EC0, 0x1EE0, 0x1FC0)
// mai.
//
// Come la B3S risponde al saluto delle UV-5R: resta fuori da «Identifica».

import (
	"bytes"
	"context"
	"time"
)

type h777dFam struct{ bf480Fam }

const (
	h777dNameAt  = 0x1000
	h777dNameLen = 12
	h777dWait    = 170 * time.Millisecond
	h777dWaitRow = 185 * time.Millisecond
	h777dWaitBlk = 210 * time.Millisecond
	h777dNote    = "Radio senza licenza con 16 canali e nomi fino a 12 caratteri; protocollo ricavato dal programma del costruttore. Si leggono e si scrivono i canali, i nomi e, " +
		"dopo una lettura della radio, le impostazioni (le tre righe che le contengono); il resto della memoria non viene toccato. «Identifica» non la distingue da una Baofeng UV-5R: scegli tu questa scheda. " +
		"Non provata su una radio vera: prima la sola lettura."
)

// blocchi da 64 byte che il programma legge: 0x0000-0x00FF e 0x0800-0x10FF
func h777dReadBlocks() []int {
	var out []int
	for a := 0; a < 0x0100; a += 64 {
		out = append(out, a)
	}
	for a := 0x0800; a < 0x1100; a += 64 {
		out = append(out, a)
	}
	return out
}

func init() {
	pw := []genPower{{"Alta", 0, 0}, {"Bassa", 0, 2}}
	for _, x := range [][3]string{{"rt-h777d-frs", "H777D", "FRS"}, {"rt-h777d-pmr", "H777D", "PMR"}} {
		o := uv5rOpt{neverOrig: true, bands: []band{{400000000, 470000000}}}
		genRegister(&genModel{ID: x[0], Vendor: "Retevis", Model: x[1], Variant: x[2], RClass: "IU0VYT_Retevis_H777D_" + x[2], Name: "Retevis H777D (" + x[2] + ")",
			Slots: bf480Slots, First: 1, NameMax: h777dNameLen, Charset: charsetASCII, Powers: pw, HasScan: true, NoTxOff: true, NoChirp: true,
			DCS: uv5rDTCS, Baud: 9600, Fam: h777dFam{}, Opt: &o, Notes: h777dNote})
	}
}

func (h777dFam) nameRow(img []byte, i int) []byte {
	a := 8 + h777dNameAt + 16*i
	return img[a : a+16]
}

func (f h777dFam) Get(m *genModel, img []byte, i int) *Chan {
	c := f.bf480Fam.Get(m, img, i)
	if c == nil {
		return nil
	}
	var name []byte
	for _, b := range f.nameRow(img, i)[:h777dNameLen] {
		if b == 0xFF || b == 0 {
			continue
		}
		if b >= 0x20 && b <= 0x7E {
			name = append(name, b)
		}
	}
	c.Name = string(bytes.TrimRight(name, " "))
	return c
}

func (f h777dFam) Set(m *genModel, img []byte, i int, c *Chan) error {
	mem, _ := f.recs(m, i)
	had := mem.Raw(img)[0] != 0xFF
	row := append([]byte{}, f.nameRow(img, i)...)
	if err := f.bf480Fam.Set(m, img, i, c); err != nil {
		return err
	}
	// la riga del nome: i 12 byte del nome, gli ultimi 4 come erano
	copy(f.nameRow(img, i), row)
	for k := 0; k < h777dNameLen; k++ {
		f.nameRow(img, i)[k] = 0xFF
	}
	if c == nil {
		return nil
	}
	copy(f.nameRow(img, i)[:h777dNameLen], m.cleanName(c.Name))
	if !had {
		img[mem.Off+15] |= 0x40 // canale nuovo: banda larga, come nel programma
	}
	return nil
}

func (f h777dFam) Download(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, string, error) {
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return nil, "", err
	}
	defer s.p.Close()
	blocks := h777dReadBlocks()
	total := len(blocks) * 64
	prog(0, total, "Collegamento con la radio…")
	id, err := s.bf480EnterW(h777dWait)
	if err != nil {
		return nil, "", genFail("Identificazione", err)
	}
	img := bytes.Repeat([]byte{0xFF}, genMinSize(m))
	copy(img, id)
	for k, a := range blocks {
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		prog(k*64, total, "Lettura…")
		cmd := []byte{'S', byte(a >> 8), byte(a), 0x40}
		skip := 4
		if k > 0 {
			// come il programma: la conferma del blocco prima parte con la richiesta
			cmd, skip = append([]byte{0x06}, cmd...), 5
		}
		if err := s.send(cmd); err != nil {
			return nil, "", err
		}
		if err := s.sleep(h777dWaitBlk); err != nil {
			return nil, "", err
		}
		d := readUpTo(ctx, s.p, skip+64, bf480Timeout)
		if ctx.Err() != nil {
			return nil, "", errCancelled
		}
		if len(d) != skip+64 || (k > 0 && d[0] != 0x06) {
			return nil, "", genFail("Lettura", rErr("lettura del blocco 0x%04X non riuscita", a))
		}
		copy(img[8+a:], d[skip:])
	}
	if err := s.send([]byte{0x06}); err != nil {
		return nil, "", err
	}
	prog(total, total, "Lettura completata")
	return img, "", nil
}

func (f h777dFam) Upload(ctx context.Context, m *genModel, port string, img []byte, prog Progress) (string, error) {
	if len(img) < genMinSize(m) {
		return "", rErr("immagine della memoria incompleta")
	}
	s, err := rawOpen(ctx, port, m.Baud)
	if err != nil {
		return "", err
	}
	defer s.p.Close()
	total := 2 * bf480Slots
	prog(0, total, "Collegamento con la radio…")
	if _, err := s.bf480EnterW(h777dWait); err != nil {
		return "", genFail("Identificazione", err)
	}
	empty4 := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	for i := 0; i < bf480Slots; i++ {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(i, total, "Scrittura…")
		rec := img[8+16*i : 8+16*i+16]
		if bytes.Equal(rec[:4], empty4) && i > 0 {
			err = s.bf480WriteW(16*i, []byte{0xFF}, h777dWait)
		} else {
			err = s.bf480WriteW(16*i, rec, h777dWaitRow)
		}
		if err != nil {
			return "", genFail("Scrittura", err)
		}
	}
	// 4.102: le tre righe delle impostazioni (0x0E20-0x0E4F), solo se l'immagine le
	// ha lette da una radio. Nel programma del costruttore vengono dopo i canali e
	// prima dei nomi, insieme ad altre righe che qui non si toccano
	if h777dHasSettings(img) {
		for a := h777dSetAt; a < h777dSetAt+h777dSetLen; a += 16 {
			if ctx.Err() != nil {
				return "", errCancelled
			}
			if err := s.bf480WriteW(a, img[8+a:8+a+16], h777dWaitRow); err != nil {
				return "", genFail("Scrittura", err)
			}
		}
	}
	// i nomi: una riga per canale; senza nome un solo byte FF, come il programma
	for i := 0; i < bf480Slots; i++ {
		if ctx.Err() != nil {
			return "", errCancelled
		}
		prog(bf480Slots+i, total, "Scrittura…")
		row := f.nameRow(img, i)
		a := h777dNameAt + 16*i
		if bytes.Equal(row[:h777dNameLen], bytes.Repeat([]byte{0xFF}, h777dNameLen)) {
			err = s.bf480WriteW(a, []byte{0xFF}, h777dWait)
		} else {
			err = s.bf480WriteW(a, row, h777dWaitRow)
		}
		if err != nil {
			return "", genFail("Scrittura", err)
		}
	}
	if err := s.bf480WriteW(0x1800, []byte{0xFF}, h777dWait); err != nil {
		return "", genFail("Scrittura", err)
	}
	prog(total, total, "Scrittura completata")
	return "", nil
}
