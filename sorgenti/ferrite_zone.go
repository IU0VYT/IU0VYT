// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite e con Hiram: le zone (4.66).
//
// Prove di Daniele del 17/12/2026 con la 4.65 (passo B6, firmware Hiram): un
// canale scritto dal programma finiva nella radio senza zona e sul display non
// compariva finché non gli si dava una zona dal menu della radio. In questi
// firmware la zona è un dato del canale (un canale sta in una zona sola, o in
// nessuna) e le zone sono un elenco a parte: nome e poche scelte per zona.
//
// Scritto da zero dai soli fatti del collegamento come li pubblicano gli autori
// (Ferrite 0.9.14 e Hiram d4c5d6f, controllati il 18/12/2026; uguali nei due):
// le zone si leggono con READ_MANY e si scrivono con WRITE_MANY (tipo 3), una
// zona nuova si aggiunge solo in coda, la cancellazione dell'ultima la toglie e
// lascia senza zona i suoi canali. Nessuna riga del codice dei due firmware.
//
// Nell'immagine del programma le zone stanno in coda: un contatore (0xFFFF =
// «non lette»: file salvato con una versione precedente, o file nuovo) e 512
// record da 26 byte così come li dà la radio. Finché le zone sono «non lette»
// il programma non le tocca e ogni canale conserva la zona che ha.

import (
	"encoding/binary"
	"fmt"
)

const (
	ferWhatZone = 3
	ferZoneMax  = 512 // zone al massimo
	ferZoneCap  = 256 // canali per zona al massimo
	ferZoneLen  = 26  // nome (16), tre scelte, ripresa, sosta, riserva, due canali prioritari
	ferZoneName = 16

	ferZonesAt      = ferImgFull
	ferZoneBase     = ferImgFull + 2
	ferImgZ         = ferZoneBase + ferZoneMax*ferZoneLen
	ferZonesUnknown = 0xFFFF
)

// ferZoneCount: quante zone ha l'immagine; ok = false se non sono state lette
func ferZoneCount(img []byte) (int, bool) {
	if len(img) != ferImgZ {
		return 0, false
	}
	n := int(binary.LittleEndian.Uint16(img[ferZonesAt:]))
	if n > ferZoneMax {
		return 0, false
	}
	return n, true
}

func ferZoneRec(img []byte, z int) []byte {
	return img[ferZoneBase+z*ferZoneLen : ferZoneBase+(z+1)*ferZoneLen]
}

// ferZoneNew: record di una zona nuova, con le scelte che la radio dà a una
// zona creata dal suo menu (nella scansione generale, mostrata, sosta della radio)
func ferZoneNew(name string) []byte {
	r := make([]byte, ferZoneLen)
	copy(r, name)
	r[16], r[17], r[20] = 1, 1, 0xFF
	r[22], r[23], r[24], r[25] = 0xFF, 0xFF, 0xFF, 0xFF
	return r
}

func ferZoneNameOf(r []byte) string {
	n := 0
	for n < ferZoneName && r[n] != 0 {
		n++
	}
	return string(r[:n])
}

// ferZoneNameOK: da 1 a 16 caratteri ASCII stampabili (regola della radio)
func ferZoneNameOK(s string) bool {
	if len(s) < 1 || len(s) > ferZoneName {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

// ferPutZones: zone lette dalla radio nell'immagine (nil = non lette)
func ferPutZones(img []byte, zones [][]byte) {
	if len(img) != ferImgZ {
		return
	}
	for i := ferZoneBase; i < ferImgZ; i++ {
		img[i] = 0
	}
	if zones == nil {
		binary.LittleEndian.PutUint16(img[ferZonesAt:], ferZonesUnknown)
		return
	}
	binary.LittleEndian.PutUint16(img[ferZonesAt:], uint16(len(zones)))
	for z, r := range zones {
		copy(ferZoneRec(img, z), r)
	}
}

// ZoneNames (zoneNamer): i nomi delle zone dell'immagine
func (ferFam) ZoneNames(m *genModel, img []byte) ([]string, int, bool) {
	n, ok := ferZoneCount(img)
	if !ok {
		return nil, 0, false
	}
	names := make([]string, n)
	for z := range names {
		names[z] = ferZoneNameOf(ferZoneRec(img, z))
	}
	return names, ferZoneName, true
}

// zoneResize (4.66): l'elenco delle zone si può allungare e accorciare (fino a 512)
func (ferFam) zoneResize(m *genModel) int { return ferZoneMax }

// chanZones (4.66): ogni canale porta la sua zona (0 = nessuna)
func (ferFam) chanZones(m *genModel) (zones, perZone int) { return ferZoneMax, ferZoneCap }

// SetZoneNames: l'elenco dei nomi sostituisce quello di prima. Una zona in più
// nasce in coda con le scelte predefinite; le zone in meno si tolgono dalla
// coda e i loro canali restano senza zona (come fa la radio). Le altre scelte
// di una zona che resta (scansione, canali prioritari…) non cambiano.
func (f ferFam) SetZoneNames(m *genModel, img []byte, names []string) error {
	n, ok := ferZoneCount(img)
	if !ok {
		return fmt.Errorf("La memoria aperta non contiene i nomi delle zone (file salvato con una versione precedente o firmware senza nomi delle zone): leggi di nuovo la radio via cavo.")
	}
	if len(names) > ferZoneMax {
		return fmt.Errorf("troppe zone: la radio ne ha al massimo %d", ferZoneMax)
	}
	for z, s := range names {
		if !ferZoneNameOK(s) {
			return fmt.Errorf("zona %d: il nome deve avere da 1 a %d caratteri (lettere senza accenti, cifre e simboli)", z+1, ferZoneName)
		}
	}
	for z, s := range names {
		if z >= n {
			copy(ferZoneRec(img, z), ferZoneNew(s))
			continue
		}
		r := ferZoneRec(img, z)
		for i := 0; i < ferZoneName; i++ {
			r[i] = 0
		}
		copy(r, s)
	}
	for z := len(names); z < n; z++ {
		r := ferZoneRec(img, z)
		for i := range r {
			r[i] = 0
		}
	}
	if len(names) < n {
		for i := 0; i < ferMaxChan; i++ {
			s := f.slot(img, i)
			if s[0] != 1 {
				continue
			}
			if zn := binary.LittleEndian.Uint16(s[1+2:]); zn != ferNoZone && int(zn) >= len(names) {
				binary.LittleEndian.PutUint16(s[1+2:], ferNoZone)
			}
		}
	}
	binary.LittleEndian.PutUint16(img[ferZonesAt:], uint16(len(names)))
	return nil
}

// ferZoneCheck: prima di scrivere, nessuna zona può avere più canali di quanti
// la radio ne tiene (limit = quante zone esistono)
func ferZoneCheck(f ferFam, img []byte, limit int) error {
	count := make(map[int]int)
	for i := 0; i < ferMaxChan; i++ {
		s := f.slot(img, i)
		if s[0] != 1 {
			continue
		}
		zn := binary.LittleEndian.Uint16(s[1+2:])
		if zn == ferNoZone {
			continue
		}
		if int(zn) >= limit {
			return fmt.Errorf("canale %d: la zona %d non esiste nella radio", i+1, int(zn)+1)
		}
		count[int(zn)]++
		if count[int(zn)] > ferZoneCap {
			return fmt.Errorf("zona %d: troppi canali (la radio ne tiene al massimo %d per zona)", int(zn)+1, ferZoneCap)
		}
	}
	return nil
}

// readZones: le zone della radio, nell'ordine; nil (senza errore) se il
// firmware rifiuta la richiesta
func (s *ferSess) readZones() ([][]byte, error) {
	zones := [][]byte{}
	for start := 0; start < ferZoneMax; {
		n := ferZoneMax - start
		d, err := s.cmd(ferReadMany, []byte{ferWhatZone, byte(start), byte(start >> 8), byte(n), byte(n >> 8)})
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
			if len(d) < 3 || int(d[2]) != ferZoneLen || len(d) < 3+ferZoneLen {
				return nil, rErr("risposta inattesa della radio")
			}
			if idx := int(binary.LittleEndian.Uint16(d)); idx != len(zones) {
				return nil, rErr("risposta inattesa della radio")
			}
			zones = append(zones, append([]byte{}, d[3:3+ferZoneLen]...))
			d = d[3+ferZoneLen:]
		}
		if next <= start || next > ferZoneMax {
			break
		}
		start = next
	}
	return zones, nil
}

// writeZone: una zona per pacchetto (una zona nuova si può aggiungere solo
// subito dopo l'ultima: l'ordine conta)
func (s *ferSess) writeZone(z int, rec []byte) error {
	pl := append([]byte{ferWhatZone, byte(z), byte(z >> 8), ferZoneLen}, rec...)
	d, err := s.cmd(ferWrMany, pl)
	if err != nil {
		return err
	}
	if len(d) < 1 || d[0] != 1 {
		return rErr("la radio non ha confermato la scrittura")
	}
	return nil
}
