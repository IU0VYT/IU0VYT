// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite e con Hiram: posizione del ponte per ogni
// canale (4.71), cioè il dato da cui la radio ricava la «Local zone».
//
// Segnalazione di Daniele del 20/12/2026: nei due firmware la voce di menu
// «Local zone» (Spenta, 10, 20, 30, 50, 80 km) fa comparire una zona calcolata
// dalla radio con i canali che hanno una posizione entro quella distanza da dove
// si trova la radio (GPS, o la posizione fissa del menu), i più vicini per
// primi. Perché funzioni ogni canale deve avere la sua posizione: il programma
// non la leggeva e non la scriveva, quindi i ponti caricati dall'Archivio non
// entravano mai nella zona.
//
// Scritto da zero dai soli fatti del collegamento come li pubblicano gli autori
// (Ferrite 0.9.16 e Hiram e2c3496, controllati il 20/12/2026; uguali nei due e
// presenti almeno dalla 0.9.8): la posizione è un record a parte, tipo 7, con lo
// stesso numero del canale; 8 byte, latitudine e longitudine in decimilionesimi
// di grado (nord ed est positivi, interi con segno, byte meno significativo per
// primo). READ_MANY elenca solo i canali che ne hanno una; WRITE_MANY con un
// record lungo 0 la toglie; scritta dopo il canale nella stessa consegna vale
// anche per un canale nuovo; riscrivere un canale non la cambia, cancellarlo la
// toglie. Nessuna riga del codice dei due firmware.
//
// Nell'immagine del programma le posizioni stanno in coda: per ogni canale un
// byte (1 = ha una posizione) e gli 8 byte così come li dà la radio. Un file
// salvato con una versione precedente non ha questa coda: si apre lo stesso, le
// posizioni della radio non vengono toccate e per usarle va riletta la radio.

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	ferWhatPos  = 7
	ferPosLen   = 8
	ferPosSlot  = 1 + ferPosLen
	ferPosBase  = ferImgZ
	ferImgP     = ferPosBase + ferMaxChan*ferPosSlot
	ferPosFrame = 16 // posizioni per pacchetto in scrittura (11 byte l'una)
	// canali chiesti per volta in lettura: per rispondere la radio rilegge il
	// record di ogni canale presente, e 4000 in una richiesta sola possono
	// richiedere alcuni secondi (più dell'attesa di una risposta)
	ferPosAsk = 200
	ferLatMax = 900000000  // 90°
	ferLonMax = 1800000000 // 180°
)

// ferHasZones: l'immagine ha la parte delle zone (4.66 e successive)
func ferHasZones(img []byte) bool { return len(img) == ferImgZ || len(img) == ferImgP }

// ferHasPos: l'immagine ha la parte delle posizioni (4.71)
func ferHasPos(img []byte) bool { return len(img) == ferImgP }

func ferPosRec(img []byte, i int) []byte {
	return img[ferPosBase+i*ferPosSlot : ferPosBase+(i+1)*ferPosSlot]
}

// chanLoc (4.71): ogni canale può avere la posizione del ponte
func (ferFam) chanLoc(m *genModel) bool { return true }

func ferPosDeg(r []byte) (lat, lon float64) {
	return float64(int32(binary.LittleEndian.Uint32(r))) / 1e7, float64(int32(binary.LittleEndian.Uint32(r[4:]))) / 1e7
}

func ferPosE7(lat, lon float64) (int32, int32) {
	return int32(math.Round(lat * 1e7)), int32(math.Round(lon * 1e7))
}

// ferPosOK: dentro il mondo, come lo controlla la radio
func ferPosOK(r []byte) bool {
	la, lo := int64(int32(binary.LittleEndian.Uint32(r))), int64(int32(binary.LittleEndian.Uint32(r[4:])))
	return la >= -ferLatMax && la <= ferLatMax && lo >= -ferLonMax && lo <= ferLonMax
}

// ferLocText: la posizione di un canale come testo ("" = nessuna)
func ferLocText(img []byte, i int) string {
	if !ferHasPos(img) {
		return ""
	}
	p := ferPosRec(img, i)
	if p[0] != 1 || !ferPosOK(p[1:]) {
		return ""
	}
	lat, lon := ferPosDeg(p[1:])
	return locShow(lat, lon, 5, func(a, b, c, d float64) bool {
		a1, b1 := ferPosE7(a, b)
		c1, d1 := ferPosE7(c, d)
		return a1 == c1 && b1 == d1
	})
}

// ferSetLoc: posizione voluta per il canale i (testo del canale). Lo stesso
// testo che la posizione presente già dà lascia i byte come sono.
func ferSetLoc(img []byte, i int, loc string) error {
	if !ferHasPos(img) {
		if loc != "" {
			return fmt.Errorf("La memoria aperta non contiene le posizioni dei canali (file salvato con una versione precedente): leggi di nuovo la radio via cavo.")
		}
		return nil
	}
	p := ferPosRec(img, i)
	if loc == "" {
		for k := range p {
			p[k] = 0
		}
		return nil
	}
	if loc == ferLocText(img, i) {
		return nil
	}
	lat, lon, _, ok := posParse(loc)
	if !ok {
		return locErr(i + 1)
	}
	la, lo := ferPosE7(lat, lon)
	p[0] = 1
	binary.LittleEndian.PutUint32(p[1:], uint32(la))
	binary.LittleEndian.PutUint32(p[5:], uint32(lo))
	return nil
}

// readPositions: le posizioni dei canali della radio, per numero di canale; nil
// (senza errore) se il firmware rifiuta la richiesta
func (s *ferSess) readPositions(prog Progress, what string) (map[int][]byte, error) {
	out := map[int][]byte{}
	for start := 0; start < ferMaxChan; {
		n := min(ferMaxChan-start, ferPosAsk)
		d, err := s.cmd(ferReadMany, []byte{ferWhatPos, byte(start), byte(start >> 8), byte(n), byte(n >> 8)})
		if _, refused := err.(ferRefusal); refused {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if len(d) < 2 {
			return nil, rErr("risposta inattesa della radio")
		}
		next := int(binary.LittleEndian.Uint16(d))
		for d = d[2:]; len(d) > 0; {
			if len(d) < 3 || int(d[2]) != ferPosLen || len(d) < 3+ferPosLen {
				return nil, rErr("risposta inattesa della radio")
			}
			idx := int(binary.LittleEndian.Uint16(d))
			if idx < start || idx >= start+n {
				return nil, rErr("risposta inattesa della radio")
			}
			out[idx] = append([]byte{}, d[3:3+ferPosLen]...)
			d = d[3+ferPosLen:]
		}
		// la risposta dice da dove proseguire: sempre oltre il punto di partenza
		if next <= start || next > start+n {
			return nil, rErr("risposta inattesa della radio")
		}
		start = next
		if prog != nil {
			prog(start, ferMaxChan, what)
		}
	}
	return out, nil
}

// ferPutPositions: posizioni lette dalla radio nell'immagine (solo per i canali presenti)
func ferPutPositions(img []byte, pos map[int][]byte) {
	if !ferHasPos(img) {
		return
	}
	f := ferFam{}
	for i := 0; i < ferMaxChan; i++ {
		p := ferPosRec(img, i)
		for k := range p {
			p[k] = 0
		}
		if r, ok := pos[i]; ok && len(r) == ferPosLen && f.slot(img, i)[0] == 1 {
			p[0] = 1
			copy(p[1:], r)
		}
	}
}

// ferPosPlan: posizioni da mandare alla radio (set, con gli 8 byte) e da
// togliere (clr), confrontando l'immagine con quelle che la radio ha adesso
func ferPosPlan(img []byte, have map[int][]byte) (set, clr []int) {
	f := ferFam{}
	for i := 0; i < ferMaxChan; i++ {
		if f.slot(img, i)[0] != 1 {
			continue // un canale che non c'è (o che viene cancellato) non ha posizione
		}
		p, cur := ferPosRec(img, i), have[i]
		switch {
		case p[0] == 1 && (cur == nil || string(cur) != string(p[1:])):
			set = append(set, i)
		case p[0] != 1 && cur != nil:
			clr = append(clr, i)
		}
	}
	return set, clr
}

// writePositions: posizioni (o cancellazioni, con rec lungo 0) in un pacchetto
func (s *ferSess) writePositions(img []byte, idx []int, clear bool) error {
	pl := []byte{ferWhatPos}
	for _, i := range idx {
		if clear {
			pl = append(pl, byte(i), byte(i>>8), 0)
			continue
		}
		pl = append(pl, byte(i), byte(i>>8), ferPosLen)
		pl = append(pl, ferPosRec(img, i)[1:]...)
	}
	d, err := s.cmd(ferWrMany, pl)
	if err != nil {
		return err
	}
	if len(d) < 1 || int(d[0]) != len(idx) {
		return rErr("la radio non ha confermato la scrittura")
	}
	return nil
}
