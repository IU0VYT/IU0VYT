// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro: ripristino della copia intera della memoria (4.51).
// Fino alla 4.61 visibile solo nelle versioni di prova (rt950ExpAllowed); dalla
// 4.62 in ogni versione, dopo le prove dal vero del 15/12/2026. Riscrive la memoria esterna della radio, taratura compresa.
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_RT950Pro_copia_intera.md (comandi
// del firmware di servizio «Backup & Restore» di nicsure, dal documento pubblico
// dell'autore: solo i fatti del protocollo). Protezioni:
//   - il file deve essere di 4 194 304 byte esatti, non vuoto, con la taratura;
//   - la taratura del file si confronta con quella della radio: se è diversa la
//     copia è di un'altra radio e il ripristino si ferma (si può proseguire solo
//     con una seconda conferma esplicita);
//   - prima di scrivere si legge e si salva la memoria che c'è ORA nella radio;
//   - si scrivono solo i blocchi diversi, ognuno riletto e confrontato;
//   - mentre si scrive l'operazione non si può interrompere dal programma;
//   - se qualcosa va storto il firmware di servizio resta nella radio: il
//     ripristino si può ripetere.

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
	"time"
)

// rt950RestoreProven: secondo interruttore, indipendente dal merge su main
// (decisione di Daniele del 02/12/2026). Finché era false, il ripristino della
// copia intera e l'installazione completa di Ferrite comparivano solo in una
// versione di prova (numero più alto dell'ultima stabile).
// 4.62: true. Il 15/12/2026 Daniele ha superato dal vero, sulla sua RT-950 Pro
// (firmware originale V0.30, cavo della Bajeton 9000), tutte le prove della
// scheda «Prove_RT-950_Pro_4.61.pdf»: originale <-> nicFW950, originale <->
// Ferrite, copia intera e ripristino al primo tentativo; il 16/12 ha chiesto
// di togliere Ferrite dalla fase sperimentale.
const rt950RestoreProven = true

const (
	spiCalAddr     = 0x00F000 // taratura di fabbrica (un blocco)
	spiWriteTries  = 3
	spiRestoreWord = "RIPRISTINA"
	spiForceWord   = "TARATURA DIVERSA"
)

// rt950ExpAllowed: le funzioni sperimentali della RT-950 Pro si possono usare?
// Una copia è «di prova» quando l'ultima versione stabile vista (salvata dal
// controllo degli aggiornamenti) ha un numero più basso; se non si sa, no.
func (a *App) rt950ExpAllowed() bool {
	if rt950RestoreProven {
		return true
	}
	s := a.store.Get().LastStable
	return s != "" && cmpVersion(s, appVersion) < 0
}

var errRT950Exp = errors.New("funzione sperimentale: disponibile solo nelle versioni di prova")

// spiFileCheck: il file è una copia intera plausibile?
func spiFileCheck(img []byte) error {
	if len(img) != spiSize {
		return fmt.Errorf("il file non è una copia intera della RT-950 Pro: deve essere di %d byte esatti (questo è di %d)", spiSize, len(img))
	}
	if spiCheck(img) != nil {
		return errors.New("il file è vuoto: non è la copia di una radio")
	}
	cal := img[spiCalAddr : spiCalAddr+spiBlock]
	if bytes.Count(cal, []byte{0xFF}) == spiBlock || bytes.Count(cal, []byte{0}) == spiBlock {
		return errors.New("nel file la taratura di fabbrica è vuota: non è la copia di una radio funzionante")
	}
	return nil
}

func spiAddr(addr int) []byte {
	return []byte{byte(addr), byte(addr >> 8), byte(addr >> 16), byte(addr >> 24)}
}

// spiWriteBlock: scrive un blocco e aspetta la conferma della radio.
func spiWriteBlock(s *rawSess, addr int, data []byte) error {
	a := spiAddr(addr)
	pkt := append(append([]byte{0xAA, 0x20}, a...), data...)
	pkt = append(pkt, spiSum(a, data))
	if err := s.send(pkt); err != nil {
		return err
	}
	b := make([]byte, 2)
	if err := s.p.ReadFull(s.ctx, b, spiWriteWait); err != nil {
		return errTimeout
	}
	if b[0] != 0xAA || b[1] != 0x20 {
		return rErr("la radio non ha confermato il blocco 0x%04X", addr)
	}
	return nil
}

type spiRestoreRes struct {
	Written int    `json:"written"` // blocchi scritti
	Same    int    `json:"same"`    // blocchi già uguali
	Before  string `json:"before"`  // copia della memoria fatta prima di scrivere
	NoSave  bool   `json:"noSave"`  // il firmware di servizio non ha «salva» e «riavvia»: la radio va spenta e riaccesa a mano
	Retries int    `json:"retries"` // blocchi che hanno avuto bisogno di più di un tentativo
}

// Attese della scrittura (variabili solo per le prove). 4.60: dieci secondi come
// nella pagina dell'autore (erano cinque: un'attesa più lunga non toglie niente).
var (
	spiWriteWait = 10 * time.Second
	spiSaveWait  = 10 * time.Second
)

// spiRestore riporta nella radio la copia img. save riceve la memoria letta
// dalla radio prima di qualunque scrittura e deve salvarla (se fallisce non si
// scrive niente). force: prosegui anche se la taratura è diversa.
func spiRestore(ctx context.Context, port string, img []byte, force bool, save func([]byte) (string, error), writing func(), prog Progress) (*spiRestoreRes, error) {
	return spiRestoreLog(ctx, port, img, force, save, writing, prog, func(string, ...interface{}) {})
}

// spiRestoreLog: come spiRestore, con il registro dei tempi e dei tentativi
// (4.60: serve per avere misure dalle prove sulla radio vera).
func spiRestoreLog(ctx context.Context, port string, img []byte, force bool, save func([]byte) (string, error), writing func(), prog Progress, logf func(string, ...interface{})) (*spiRestoreRes, error) {
	t0 := time.Now()
	if err := spiFileCheck(img); err != nil {
		return nil, err
	}
	s, err := rawOpen(ctx, port, spiBaud0)
	if err != nil {
		return nil, err
	}
	defer s.p.Close()
	prog(0, spiSize, "Collegamento con la radio…")
	if _, err := spiFaster(s); err != nil {
		return nil, spiNoService(err)
	}
	// 1. la taratura della radio, prima di tutto
	cal, err := spiReadBlock(s, spiCalAddr)
	if err != nil {
		return nil, genFail("Identificazione", err)
	}
	calSame := bytes.Equal(cal, img[spiCalAddr:spiCalAddr+spiBlock])
	if !calSame && !force {
		return nil, errors.New("la taratura di fabbrica della radio è diversa da quella del file: la copia non sembra di questa radio. Non è stato scritto niente")
	}
	// 2. tutta la memoria com'è ora, salvata su disco
	now := make([]byte, 0, spiSize)
	for a := 0; a < spiSize; a += spiBlock {
		b, err := spiReadBlock(s, a)
		if err != nil {
			return nil, err
		}
		now = append(now, b...)
		prog(len(now)/2, spiSize, "Lettura della memoria attuale…")
	}
	res := &spiRestoreRes{}
	if res.Before, err = save(now); err != nil {
		return nil, fmt.Errorf("copia della memoria attuale non salvata, niente è stato scritto: %v", err)
	}
	var todo []int
	for a := 0; a < spiSize; a += spiBlock {
		if bytes.Equal(now[a:a+spiBlock], img[a:a+spiBlock]) {
			res.Same++
		} else {
			todo = append(todo, a)
		}
	}
	logf("Lettura della memoria attuale: %d s; blocchi da scrivere %d, già uguali %d", int(time.Since(t0).Seconds()), len(todo), res.Same)
	if len(todo) == 0 {
		prog(spiSize, spiSize, "La radio contiene già questa copia")
		return res, nil
	}
	if ctx.Err() != nil {
		return nil, errCancelled
	}
	// 3. da qui non ci si ferma più a metà per un «Interrompi»
	writing()
	s.ctx = context.WithoutCancel(ctx)
	fail := func(addr int, err error) (*spiRestoreRes, error) {
		return res, fmt.Errorf("ripristino interrotto al blocco 0x%06X (%v). La radio ha ancora il firmware di servizio: lasciala accesa e ripeti il ripristino. La memoria di prima è salvata in %s", addr, err, res.Before)
	}
	t1 := time.Now()
	for k, a := range todo {
		prog(spiSize/2+(k*spiSize/2)/len(todo), spiSize, "Scrittura e verifica…")
		var last error
		ok := false
		for try := 0; try < spiWriteTries && !ok; try++ {
			if try == 1 {
				res.Retries++
			}
			if try > 0 {
				logf("Blocco 0x%06X: tentativo %d (%v)", a, try+1, last)
			}
			if last = spiWriteBlock(s, a, img[a:a+spiBlock]); last != nil {
				_ = s.p.Purge()
				continue
			}
			back, err := spiReadBlock(s, a)
			if err != nil {
				last = err
				_ = s.p.Purge()
				continue
			}
			if !bytes.Equal(back, img[a:a+spiBlock]) {
				last = rErr("verifica dopo la scrittura non riuscita")
				continue
			}
			ok = true
		}
		if !ok {
			return fail(a, last)
		}
		res.Written++
	}
	logf("Scrittura di %d blocchi: %d s; blocchi con più di un tentativo: %d", len(todo), int(time.Since(t1).Seconds()), res.Retries)
	// 4. rilettura finale di tutti i blocchi scritti, SUBITO (4.61). Il firmware di
	// servizio torna a 38400 dopo 5 s di silenzio: nella 4.60 questa rilettura
	// veniva dopo i 10 s di attesa del «salva» e la radio, che non sentiva più il
	// programma, sembrava muta («la radio non risponde» al primo blocco, a scrittura
	// già fatta: prove di Daniele del 14/12, passi 3.2, 5.5 e 7.5).
	for k, a := range todo {
		prog(spiSize/2+(k*spiSize/2)/len(todo), spiSize, "Controllo finale dei blocchi scritti…")
		back, err := spiReadBlock(s, a)
		if err != nil {
			return fail(a, err)
		}
		if !bytes.Equal(back, img[a:a+spiBlock]) {
			return fail(a, rErr("verifica dopo la scrittura non riuscita"))
		}
	}
	logf("Controllo finale: %d blocchi riletti, tutti uguali alla copia", len(todo))
	// 5. salva; il riavvio non ha conferma. Il firmware di servizio pubblico
	// (deposito dell'autore, 25/10/2026) non ha «salva» e «riavvia»: scrive ogni
	// blocco subito e a 48 non risponde. Il silenzio non è un errore: i blocchi
	// sono già stati riletti due volte. Dopo questa attesa alla radio non si
	// chiede più niente.
	if err := s.send([]byte{0xAA, 0x48}); err != nil {
		return fail(spiSize, err)
	}
	if b := readUpTo(s.ctx, s.p, 2, spiSaveWait); len(b) == 0 {
		res.NoSave = true
		logf("Nessuna conferma del salvataggio: è normale con il firmware di servizio, che scrive ogni blocco subito")
	} else if len(b) != 2 || b[0] != 0xAA || b[1] != 0x48 {
		return fail(spiSize, rErr("la radio non ha confermato il salvataggio"))
	}
	_ = s.send([]byte{0xAA, 0x50})
	logf("Ripristino completato in %d s", int(time.Since(t0).Seconds()))
	prog(spiSize, spiSize, "Ripristino completato")
	return res, nil
}

// apiFwRestorePick: sceglie il file della copia e lo controlla (niente radio).
func (a *App) apiFwRestorePick(r *http.Request) (interface{}, error) {
	if !a.rt950ExpAllowed() {
		return nil, errRT950Exp
	}
	p, err := a.dialog(false, "Scegli la copia intera della memoria",
		"Copia intera della RT-950 Pro (*.950spi, *.bin)|*.950spi;*.bin|Tutti i file|*.*", a.backupDir(), "")
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(p)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	if fi.Size() != spiSize {
		return nil, fmt.Errorf("il file non è una copia intera della RT-950 Pro: deve essere di %d byte esatti (questo è di %d)", spiSize, fi.Size())
	}
	img, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	if err := spiFileCheck(img); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(img)
	a.fw.mu.Lock()
	a.fw.restorePath = p
	a.fw.mu.Unlock()
	sha := hex.EncodeToString(sum[:])
	// 4.78: origine della copia, se il programma la conosce
	return map[string]interface{}{"path": p, "sha256": sha, "word": spiRestoreWord, "forceWord": spiForceWord, "from": a.store.Get().RT950Origins[sha]}, nil
}

// apiFwRestore: ripristino della copia intera (sperimentale).
func (a *App) apiFwRestore(r *http.Request) (interface{}, error) {
	var req struct {
		Port  string `json:"port"`
		Path  string `json:"path"`
		SHA   string `json:"sha256"`
		Typed string `json:"typed"`
		Force string `json:"force"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if !a.rt950ExpAllowed() {
		return nil, errRT950Exp
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	if strings.TrimSpace(req.Typed) != spiRestoreWord {
		return nil, fmt.Errorf("per confermare scrivi %s", spiRestoreWord)
	}
	force := false
	if req.Force != "" {
		if strings.TrimSpace(req.Force) != spiForceWord {
			return nil, fmt.Errorf("per confermare scrivi %s", spiForceWord)
		}
		force = true
	}
	// 4.69: si legge il file scelto nella finestra «Scegli», non un percorso
	// qualsiasi arrivato con la richiesta; quello della pagina deve coincidere
	a.fw.mu.Lock()
	picked := a.fw.restorePath
	a.fw.mu.Unlock()
	if picked == "" || req.Path != picked {
		return nil, errors.New("il file è cambiato dopo il controllo: sceglilo di nuovo")
	}
	img, err := os.ReadFile(picked)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	if err := spiFileCheck(img); err != nil {
		return nil, err
	}
	// il file è ancora quello controllato e mostrato all'utente?
	if sum := sha256.Sum256(img); hex.EncodeToString(sum[:]) != req.SHA {
		return nil, errors.New("il file è cambiato dopo il controllo: sceglilo di nuovo")
	}
	return a.startJob("fullrestore", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set("Lettura della radio", true)
		res, err := spiRestoreLog(ctx, req.Port, img, force,
			func(now []byte) (string, error) { return spiSave(a.backupDir(), now, time.Now()) },
			func() {
				j.set("Scrittura nella radio: non spegnere e non scollegare", false)
				j.logf("Scrittura dei blocchi diversi, ognuno riletto e confrontato")
			}, j.prog, j.logf)
		if res != nil && res.Before != "" {
			j.logf("Memoria di prima salvata in %s", res.Before)
		}
		if err != nil {
			return nil, err
		}
		a.rt950RememberRestore(req.Path, img) // 4.60: da qui si può caricare il firmware di arrivo
		return map[string]interface{}{"fullRestore": res}, nil
	})
}
