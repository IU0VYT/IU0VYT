// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro con Ferrite o con Hiram: il modulo SSB (4.66).
//
// Prove di Daniele del 17/12/2026 con la 4.65: dopo l'installazione di Hiram la
// radio avvisa che manca il modulo SSB («SSB patch») e che senza riceve solo in
// AM e FM. Il modulo è un blocco di dati per l'integrato del ricevitore, che
// sta dentro il firmware originale di Radtel: gli autori di Ferrite e di Hiram
// non lo distribuiscono e nemmeno questo programma. Lo si prende dal file .BTF
// originale che l'utente ha già (lo stesso che serve per tornare indietro) e lo
// si consegna alla radio accesa, che lo controlla e lo conserva lei.
//
// Scritto da zero dai soli fatti pubblicati dagli autori (Ferrite 0.9.14 e
// Hiram d4c5d6f, controllati il 18/12/2026; uguali nei due): nel firmware
// originale il modulo è la serie più lunga di record da 8 byte che cominciano
// con 0x15 (il primo di un blocco) o 0x16; alla radio va con il comando 0x64
// (controllo, inizio con lunghezza e SHA-256, pezzi da 64 byte al massimo,
// fine). La radio accetta solo il modulo che conosce e rifiuta gli altri prima
// di cancellare qualcosa. Nessuna riga del codice dei due firmware; il
// programma non contiene il modulo né la sua impronta.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const (
	ferSsbWrite   = 0x64
	ferSsbBegin   = 0
	ferSsbProgram = 1
	ferSsbFinish  = 2
	ferSsbCheck   = 3
	ssbRec        = 8
	ssbPiece      = 64
	ssbMinRecs    = 500   // il modulo vero ha circa 2000 record: una serie corta è altro
	ssbMaxLen     = 60000 // la posizione di un pezzo sta in due byte
)

// ssbFind: posizione e numero di record della serie più lunga di record da 8
// byte che cominciano con 0x15 (il primo di un blocco) o con 0x16; la serie
// comincia sempre con 0x15. La posizione del modulo nel firmware cambia da una
// versione all'altra e non è allineata: si provano le otto fasi.
func ssbFind(img []byte) (off, n int) {
	for phase := 0; phase < ssbRec && phase < len(img); phase++ {
		start, run := 0, 0
		closeRun := func() {
			if run > n {
				off, n = start, run
			}
			run = 0
		}
		for o := phase; o+ssbRec <= len(img); o += ssbRec {
			switch b := img[o]; {
			case b == 0x15 && run == 0:
				start, run = o, 1
			case (b == 0x15 || b == 0x16) && run > 0:
				run++
			default:
				closeRun()
			}
		}
		closeRun()
	}
	return off, n
}

var (
	errSsbNotStock = errors.New("questo file non è un firmware originale di Radtel per la RT-950 Pro: scegli il file .BTF scaricato dal sito di Radtel")
	errSsbNone     = errors.New("in questo file non c'è il modulo SSB: scegli il file .BTF del firmware originale di Radtel per la RT-950 Pro")
)

// ssbFromStock: il modulo SSB dentro un file .BTF del firmware originale di
// Radtel, così come lo pubblica Radtel (cifrato).
//
// 4.67, riscritta dopo le prove di Daniele del 18/12/2026 (passo B1 con i file
// veri V0.27, V0.29 e V0.30: «in questo file non c'è il modulo SSB»). La 4.66
// scartava i file non lunghi un numero intero di blocchi da 1 KB, e i file veri
// finiscono tutti con un blocco corto. Ora: 1) il file deve avere la sigla della
// RT-950 Pro, altrimenti lo si dice; 2) lo si mette in chiaro fino all'ultimo
// blocco, intero o corto, che è già in chiaro; 3) il modulo si cerca nella sola
// immagine del firmware (non nell'intestazione né nel blocco della chiave).
func ssbFromStock(raw []byte) ([]byte, error) {
	if !rt950IsStockBtf(raw) {
		return nil, errSsbNotStock
	}
	img := rt950BtfPlain(raw)[rt950BtfEncFrom:]
	off, n := ssbFind(img)
	if n < ssbMinRecs || n*ssbRec > ssbMaxLen {
		return nil, errSsbNone
	}
	return append([]byte{}, img[off:off+n*ssbRec]...), nil
}

// ssbCheck: il modulo che la radio ha già (nil = nessuno); «occupato» si riprova
func (s *ferSess) ssbCheck() ([]byte, error) {
	d, err := s.cmd(ferSsbWrite, []byte{ferSsbCheck})
	if err != nil {
		return nil, err
	}
	switch {
	case len(d) >= 1 && d[0] == 0:
		return nil, nil
	case len(d) == 33 && d[0] == 1:
		return d[1:], nil
	}
	return nil, rErr("risposta inattesa della radio")
}

// ferSsbInstall consegna il modulo alla radio accesa. already = la radio aveva
// già lo stesso modulo e non è stato scritto niente.
func ferSsbInstall(ctx context.Context, port string, patch []byte, writing func(), prog Progress) (already bool, err error) {
	m := genByID[ferriteID] // il collegamento è lo stesso per Ferrite e per Hiram
	prog(0, len(patch), "Collegamento con la radio…")
	s, err := ferOpen(ctx, m, port)
	if err != nil {
		return false, err
	}
	defer s.p.Close()
	s.busyWait, s.busyTries = ferBusyWait, 150 // la radio scrive nella sua memoria: fino a 30 s di «occupato»
	sum := sha256.Sum256(patch)
	have, err := s.ssbCheck()
	if _, refused := err.(ferRefusal); refused {
		return false, errors.New("questa versione del firmware non riceve il modulo SSB dal cavo: aggiorna prima il firmware della radio")
	}
	if err != nil {
		return false, err
	}
	if bytes.Equal(have, sum[:]) {
		prog(len(patch), len(patch), "Scrittura completata")
		return true, nil
	}
	n := len(patch)
	d, err := s.cmd(ferSsbWrite, append([]byte{ferSsbBegin, byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}, sum[:]...))
	if err != nil {
		return false, err
	}
	if len(d) >= 1 && d[0] == 1 {
		prog(n, n, "Scrittura completata")
		return true, nil
	}
	writing()
	s.ctx = context.WithoutCancel(ctx) // da qui la memoria del modulo è cancellata: si va fino in fondo
	for off := 0; off < n; off += ssbPiece {
		piece := patch[off:min(off+ssbPiece, n)]
		if _, err := s.cmd(ferSsbWrite, append([]byte{ferSsbProgram, byte(off), byte(off >> 8)}, piece...)); err != nil {
			return false, ferSsbFail(err)
		}
		prog(off+len(piece), n, "Scrittura del modulo SSB…")
	}
	if _, err := s.cmd(ferSsbWrite, []byte{ferSsbFinish}); err != nil {
		return false, ferSsbFail(err)
	}
	// controllo finale: la radio deve dire di avere proprio questo modulo
	have, err = s.ssbCheck()
	if err != nil {
		return false, ferSsbFail(err)
	}
	if !bytes.Equal(have, sum[:]) {
		return false, ferSsbFail(rErr("verifica dopo la scrittura non riuscita"))
	}
	prog(n, n, "Scrittura completata")
	return false, nil
}

func ferSsbFail(err error) error {
	return fmt.Errorf("scrittura del modulo SSB interrotta (%v). La radio funziona lo stesso in AM e FM: ripeti l'operazione con la radio accesa e il cavo ben inserito", err)
}

// apiFwSsbPick: l'utente indica il suo file .BTF originale; il programma ci
// cerca il modulo e lo tiene in memoria per il lavoro (niente radio, niente file scritti)
func (a *App) apiFwSsbPick(r *http.Request) (interface{}, error) {
	p, err := a.dialog(false, "Scegli il file .BTF del firmware originale di Radtel", "Firmware originale di Radtel (*.btf)|*.btf|Tutti i file|*.*", "", "")
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > ffwBTFMax {
		return nil, errSsbNotStock
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	patch, err := ssbFromStock(raw)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(patch)
	a.fw.mu.Lock()
	a.fw.ssb = patch
	a.fw.mu.Unlock()
	return map[string]interface{}{"path": p, "bytes": len(patch), "records": len(patch) / ssbRec, "sha256": hex.EncodeToString(sum[:])}, nil
}

// apiFwSsb: consegna alla radio accesa (con Ferrite o Hiram) il modulo scelto
func (a *App) apiFwSsb(r *http.Request) (interface{}, error) {
	var req struct {
		Port string `json:"port"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	a.fw.mu.Lock()
	patch := a.fw.ssb
	a.fw.mu.Unlock()
	if len(patch) == 0 {
		return nil, errSsbNone
	}
	return a.startJob("ferritessb", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set("Attesa della radio", true)
		already, err := ferSsbInstall(ctx, req.Port, patch, func() {
			j.set("Scrittura nella radio: non spegnere e non scollegare", false)
		}, j.prog)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"ssb": true, "already": already}, nil
	})
}
