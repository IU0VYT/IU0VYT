// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

import (
	"bytes"
	"errors"
	"fmt"
)

// 4.59: Radtel RT-950 Pro, sostituzione del firmware da una scheda con un
// altro firmware. Regole ricavate dallo studio del 09/12/2026 (scheda
// APPOGGIO\ANALISI_RT950Pro_sostituzione_firmware_2026-12-09.md; fatti presi
// dalla documentazione pubblica degli autori, nessun codice loro):
//
//   - tutti e tre i firmware si caricano con lo stesso caricatore di fabbrica
//     della radio, che sta nei primi 12 KB del microcontrollore e che nessun
//     file .btf riscrive: un caricamento interrotto o sbagliato si ripete;
//   - originale <-> nicFW950: basta il caricatore (è ciò che fanno gli
//     strumenti dell'autore di nicFW950); nicFW950 scrive i suoi dati in una
//     zona della memoria esterna lontana dalla taratura di fabbrica. Offerto
//     in ogni versione, con la procedura guidata della finestra;
//   - verso Ferrite: oltre al firmware servono la copia intera della memoria
//     e la scrittura delle parti del file .ffw (rt950restore.go,
//     ferrite_parts.go): fino alla 4.61 solo nelle versioni di prova, dalla
//     4.62 in ogni versione (prove dal vero superate il 15/12/2026);
//   - da Ferrite verso un altro firmware (4.60; dalla 4.62 in ogni versione):
//     prima il ripristino della copia intera con il firmware di servizio, poi il
//     firmware; quello originale viene allungato per far cancellare la pagina
//     0x080F0000 del microcontrollore (rt950guard.go).
//
// 4.65: Hiram (derivato da Ferrite) segue in tutto le regole di Ferrite: usa
// la stessa memoria esterna e si installa allo stesso modo. Anche fra Ferrite
// e Hiram si passa dal ripristino della copia intera, come verso ogni altro
// firmware: è la sola strada provata su una radio vera, e riporta la memoria
// allo stato da cui l'installazione di un firmware di quella famiglia è nota.
func rt950FerLike(s string) bool { return s == "ferrite" || s == "hiram" }

// 4.75: BARA (KG5ZZB) segue le regole di nicFW950: si carica e si toglie con il
// solo caricatore di fabbrica, usa i canali nella memoria di serie e non tocca
// la taratura. Verso e da Ferrite / Hiram valgono le regole di quei due.
// rt950BaraMarks: testi in chiaro nel firmware di BARA (byte, non testi
// dell'interfaccia)
var rt950BaraMarks = [][]byte{[]byte("rf.jeyp.net"), []byte(" brand=")}

func rt950IsBara(raw []byte) bool {
	for _, m := range rt950BaraMarks {
		if !bytes.Contains(raw, m) {
			return false
		}
	}
	return true
}

// rt950HiramMark: il nome con cui Hiram si presenta, scritto in chiaro nel suo
// firmware (byte, non un testo dell'interfaccia)
var rt950HiramMark = []byte{'H', 'i', 'r', 'a', 'm', ' ', '(', 'u', 'n', 'o', 'f', 'f', 'i', 'c', 'i', 'a', 'l', ')'}

// rt950SwapCheck: card = firmware della scheda (orig | nicfw | ferrite | hiram),
// file = firmware riconosciuto nel file (fwInfo.Flavor), exp = funzioni
// sperimentali ammesse, cp = stato della copia intera controllata dal programma
// (nil = nessuna). nil = si può caricare.
func rt950SwapCheck(card, file string, exp bool, cp *rt950CopyInfo) error {
	known := func(s string) bool { return s == "orig" || s == "nicfw" || s == "bara" || rt950FerLike(s) }
	if !known(card) || !known(file) || card == file {
		return nil // aggiornamento dello stesso firmware, firmware di servizio, file non riconosciuto, altre finestre
	}
	if !rt950FerLike(card) && !rt950FerLike(file) {
		return nil // originale <-> nicFW950: basta il caricatore
	}
	if !exp {
		if rt950FerLike(card) {
			return errors.New("Da questa scheda Ferrite si può solo aggiornare: per tornare al firmware di Radtel o passare a nicFW950 serve il ripristino della copia intera della memoria, che il programma non fa ancora in modo provato. Per farlo usa la funzione «Back to stock» del programma Ferrite Console dell'autore.")
		}
		return errors.New("Il passaggio a Ferrite non è offerto da qui: richiede funzioni ancora di prova, presenti solo nelle versioni di prova del programma. Per installare Ferrite usa il programma Ferrite Console dell'autore.")
	}
	if cp == nil {
		return errors.New("Manca la copia intera della memoria: falla con il pulsante «Copia intera della memoria» oppure indica al programma quella che hai già. Senza una copia controllata dal programma questo passaggio non parte.")
	}
	if !cp.OK {
		return fmt.Errorf("La copia intera della memoria registrata non è più valida (%s): falla di nuovo o indicane un'altra.", cp.Why)
	}
	if rt950FerLike(file) && cp.Pending {
		return errors.New("Nella copia intera c'è un aggiornamento del firmware originale in sospeso: alla prossima accensione il caricatore lo scriverebbe sopra Ferrite. Completa prima quell'aggiornamento con il firmware originale, poi rifai la copia intera.")
	}
	if rt950FerLike(card) && !cp.Restored {
		return errors.New("Prima di caricare questo firmware va ripristinata la copia intera della memoria: carica il firmware di servizio «Backup & Restore», usa «Ripristina una copia intera della memoria» e poi torna qui (entro 24 ore).")
	}
	return nil
}
