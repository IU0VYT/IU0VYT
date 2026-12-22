// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Aggiornamento del firmware (Bajeton BJ-8300/BJ-7800 .anc e BJ-9000 .Firmware, Baofeng .BF, .dat, .kdhx e .kdh,
// Quansheng UV-K5 .bin): API per l'interfaccia.
//
//   fw/load      sceglie il firmware: file del PC (.anc, .zip, .rar) o indirizzo Internet
//   fw/pick      scelta tra più firmware trovati negli archivi
//   fw/identify  identificazione della radio (protocollo della Bajeton 8300)
//   fw/start     aggiornamento (operazione in background: cable/status, cable/cancel)

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type fwSession struct {
	mu     sync.Mutex
	exp    *fwExpander
	source string // file | url
	cands  []fwCandidate
	img    *fwImage
	ident  *fwIdent
	// ffw (4.51): file di aggiornamento di Ferrite da cui viene il firmware scelto
	// (controllato per intero); le sue parti servono all'installazione completa
	ffw *ffwFile
	ssb []byte // 4.66: modulo SSB preso dal file .BTF originale scelto dall'utente (solo in memoria)
	// 4.69: copia intera della RT-950 Pro scelta nella finestra «Scegli» (il
	// ripristino legge solo questo file, mai un percorso mandato dalla pagina)
	restorePath string
	// 4.76: testi della lingua di BARA scelti in questa finestra (scaricati
	// dalla pagina dell'autore o presi da un file dell'utente; solo in memoria)
	baraPack *baraPack
}

type fwIdent struct {
	Port  string    `json:"port"`
	ID    string    `json:"id"`
	Proto string    `json:"proto"`
	At    time.Time `json:"at"`
}

func randID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *App) fwDir() string {
	d := filepath.Join(a.store.dir, "firmware")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func (a *App) fwHandlers(mux *http.ServeMux, api func(string, func(*http.Request) (interface{}, error))) {
	api("fw/load", a.apiFwLoad)
	api("fw/pick", a.apiFwPick)
	api("fw/identify", a.apiFwIdentify)
	api("fw/start", a.apiFwStart)
	api("fw/fullcopy", a.apiFwFullCopy)
	// 4.51 (dalla 4.62 in ogni versione): ripristino della copia
	// intera e parti di Ferrite
	api("fw/fullrestore/pick", a.apiFwRestorePick)
	api("fw/fullcopy/pick", a.apiFwCopyPick)
	api("fw/fullcopy/origin", a.apiFwCopyOrigin)
	api("fw/fullcopy/export", a.apiFwCopyExport)
	api("fw/fullrestore", a.apiFwRestore)
	api("fw/ferrite/parts", a.apiFwFerriteParts)
	api("fw/ssb/pick", a.apiFwSsbPick)
	api("fw/ssb", a.apiFwSsb)
	// 4.76: lingua di BARA (RT-950 Pro)
	api("fw/bara/langs", a.apiFwBaraLangs)
	api("fw/bara/get", a.apiFwBaraGet)
	api("fw/bara/pack/pick", a.apiFwBaraPackPick)
	api("fw/bara/pack", a.apiFwBaraPack)
	api("fw/info", func(r *http.Request) (interface{}, error) {
		return map[string]interface{}{"settings": a.store.Get(), "firmwareDir": a.fwDir(), "backupDir": a.backupDir(),
			"rt950exp": a.rt950ExpAllowed(), "rt950copy": a.rt950CopyState()}, nil
	})
}

// esito di fw/load, fw/pick
func (a *App) fwResult() (interface{}, error) {
	s := &a.fw
	exp := s.exp
	if exp == nil {
		return nil, errors.New("nessun firmware in elaborazione")
	}
	if err := exp.run(); err != nil {
		s.exp = nil
		return nil, err
	}
	skipped := append([]string{}, exp.skipped...)
	s.exp = nil
	s.ffw = exp.ffw
	cands := exp.found
	if len(cands) == 0 {
		msg := "nell'archivio non c'è nessun file firmware riconosciuto (.anc, .BF, .dat, .kdhx, .kdh, .Firmware, .bin della UV-K5 e della RA89, .BIN di TD-H3/TD-H8/RT-730)"
		if len(skipped) > 0 {
			msg += " (" + strings.Join(skipped, "; ") + ")"
		}
		return nil, errors.New(msg)
	}
	// lo stesso file presente più volte (es. sia sciolto sia dentro un archivio) conta una volta
	seen := map[string]bool{}
	uniq := cands[:0:0]
	for _, c := range cands {
		h := hex.EncodeToString(sha(c.data))
		if !seen[h] {
			seen[h] = true
			uniq = append(uniq, c)
		}
	}
	cands = uniq
	// prima i file che indicano la BJ-8300, poi per nome
	sort.SliceStable(cands, func(i, j int) bool {
		bi, bj := reModel.MatchString(cands[i].Name), reModel.MatchString(cands[j].Name)
		if bi != bj {
			return bi
		}
		return cands[i].Where < cands[j].Where
	})
	s.cands = cands
	if len(cands) > 1 {
		return map[string]interface{}{"state": "choose", "choices": cands, "skipped": skipped}, nil
	}
	return a.fwSelect(0, skipped)
}

func (a *App) fwSelect(i int, skipped []string) (interface{}, error) {
	s := &a.fw
	if i < 0 || i >= len(s.cands) {
		return nil, errors.New("scelta non valida")
	}
	c := s.cands[i]
	var img *fwImage
	switch sniffKind(c.Name, c.data) {
	case fwBF:
		img = analyzeBF(c.Name, c.Where, c.data)
	case fwRH5:
		img = analyze5RH(c.Name, c.Where, c.data)
	case fwKDHX:
		img = analyzeKDHX(c.Name, c.Where, c.data)
	case fwBJ9000:
		img = analyzeBJ9000(c.Name, c.Where, c.data)
	case fwKDH9G:
		img = analyzeKDH9G(c.Name, c.Where, c.data)
	case fwK5:
		img = analyzeK5(c.Name, c.Where, c.data)
	case fwTDH:
		img = analyzeTDH(c.Name, c.Where, c.data)
	case fwBTU:
		img = analyzeBTU(c.Name, c.Where, c.data)
	case fwTH8600:
		img = analyzeTH8600(c.Name, c.Where, c.data)
	case fwRT890:
		img = analyzeRT890(c.Name, c.Where, c.data)
	case fwDM1701:
		img = analyzeDM1701(c.Name, c.Where, c.data)
	case fwSGL:
		img = analyzeSGL(c.Name, c.Where, c.data)
	default:
		img = analyzeANC(c.Name, c.Where, c.data)
	}
	if s.ffw != nil && !bytes.Equal(c.data, s.ffw.BTF) {
		s.ffw = nil // è stato scelto un altro file dell'archivio
	}
	if s.ffw != nil {
		ffwDescribe(&img.Info, s.ffw)
	}
	if img.Info.Valid && s.source == "url" {
		p := filepath.Join(a.fwDir(), sanitizeName(c.Name))
		if old, err := os.ReadFile(p); err != nil || hex.EncodeToString(sha(old)) != img.Info.SHA256 {
			if err := writeAtomic(p, c.data); err == nil {
				img.Info.Saved = p
			}
		} else {
			img.Info.Saved = p
		}
	}
	s.img = img
	s.cands = nil
	if skipped == nil {
		skipped = []string{}
	}
	return map[string]interface{}{"state": "ready", "firmware": img.Info, "skipped": skipped}, nil
}

func (a *App) apiFwLoad(r *http.Request) (interface{}, error) {
	var req struct {
		Source string `json:"source"` // file | url
		Path   string `json:"path"`
		URL    string `json:"url"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	var data []byte
	var name, where string
	if req.Source == "url" {
		b, n, err := fwDownload(req.URL)
		if err != nil {
			return nil, err
		}
		data, name, where = b, n, strings.TrimSpace(req.URL)
		st := a.store.Get()
		st.FwURL = where
		_ = a.store.SaveSettings(st)
	} else {
		p := req.Path
		if p == "" {
			var err error
			if p, err = a.dialog(false, "Scegli il firmware",
				"Firmware o archivio (*.anc, *.BF, *.dat, *.kdhx, *.kdh, *.Firmware, *.bin, *.zip, *.rar)|*.anc;*.bf;*.dat;*.kdhx;*.kdh;*.firmware;*.btf;*.ffw;*.bin;*.zip;*.rar|Bajeton BJ-8300/BJ-7800 (*.anc)|*.anc|Bajeton BJ-9000 (*.Firmware)|*.firmware;*.btf|Baofeng UV-5RM/5RH (*.BF)|*.bf|Baofeng 5RH Pro (*.dat)|*.dat|Baofeng UV-25 Plus (*.kdhx)|*.kdhx|Baofeng UV-9G (*.kdh)|*.kdh|Quansheng UV-K5/K6/5R Plus (*.bin)|*.bin|Archivi (*.zip, *.rar)|*.zip;*.rar|Tutti i file|*.*", "", ""); err != nil {
				return nil, err
			}
		}
		fi, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("impossibile leggere il file: %v", err)
		}
		if fi.Size() > fwMaxDown {
			return nil, errors.New("il file è troppo grande per essere un firmware o un suo archivio")
		}
		if data, err = os.ReadFile(p); err != nil {
			return nil, fmt.Errorf("impossibile leggere il file: %v", err)
		}
		name, where = filepath.Base(p), p
	}
	s := &a.fw
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exp = newExpander(name, where, data)
	s.source = req.Source
	s.img = nil
	s.cands = nil
	return a.fwResult()
}

func (a *App) apiFwPick(r *http.Request) (interface{}, error) {
	var req struct {
		Index int `json:"index"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	s := &a.fw
	s.mu.Lock()
	defer s.mu.Unlock()
	return a.fwSelect(req.Index, nil)
}

// ---------------------------------------------------------------- operazioni con la radio

// startJob avvia un'operazione in background (come cable/start).
func (a *App) startJob(op string, canStop bool, run func(ctx context.Context, j *cableJob) (interface{}, error)) (map[string]interface{}, error) {
	ctx, cancel := context.WithCancel(context.Background())
	j := &cableJob{ID: randID(), Op: op, Radio: kindDAT, State: "running", cancel: cancel, started: time.Now(), Notes: []string{}, Log: []string{}, CanStop: canStop}
	a.yieldAuto()
	a.mu.Lock()
	if a.job != nil && a.job.isRunning() {
		a.mu.Unlock()
		cancel()
		return nil, errors.New("è già in corso un'operazione con la radio")
	}
	a.job = j
	a.mu.Unlock()
	go func() {
		defer cancel()
		var res interface{}
		var err error
		func() {
			defer func() {
				if e := recover(); e != nil {
					err = fmt.Errorf("errore interno: %v", e)
				}
			}()
			res, err = run(ctx, j)
		}()
		j.mu.Lock()
		defer j.mu.Unlock()
		switch {
		case err == errCancelled:
			j.State, j.Error = "cancelled", "Operazione annullata."
		case err != nil:
			j.State, j.Error = "error", err.Error()
		default:
			j.State, j.Result = "done", res
		}
		j.CanStop = false
	}()
	return j.snapshot(), nil
}

func (a *App) apiFwIdentify(r *http.Request) (interface{}, error) {
	var req struct {
		Port string `json:"port"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	st := a.store.Get()
	st.BajPort = req.Port
	_ = a.store.SaveSettings(st)
	return a.startJob("identify", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		j.set("Identificazione della radio", true)
		a.fw.mu.Lock()
		img := a.fw.img
		a.fw.mu.Unlock()
		var rid, proto string
		var err error
		if ancFamily(img) == "BJ7700" {
			proto = "BJ-7700 (Radtel RT-910)"
			err, rid = rt900Identify(ctx, genByID["bj-7700"], req.Port), "PROGRAMBT80U"
		} else {
			proto = "BT-11 (BJ-8300 / BJ-7800)"
			var info btInfo
			info, err = btIdentify(ctx, req.Port, j.prog)
			rid = strings.TrimSpace(info.ID)
		}
		if err != nil {
			if err == errCancelled {
				return nil, err
			}
			return nil, fmt.Errorf("la radio collegata a %s non ha risposto al protocollo %s. %v", req.Port, proto, err)
		}
		id := &fwIdent{Port: req.Port, ID: rid, Proto: proto, At: time.Now()}
		a.fw.mu.Lock()
		a.fw.ident = id
		a.fw.mu.Unlock()
		return id, nil
	})
}

type fwStartReq struct {
	Port           string `json:"port"`
	Mode           string `json:"mode"`  // anc: update | recovery | manual; bf, kdhx, bj9000, kdh9g: auto | manual; rh5: update; k5: manual
	Model          string `json:"model"` // bf: driver per la copia di sicurezza (es. bf-uv5rm)
	Baud           int    `json:"baud"`
	Backup         bool   `json:"backup"`
	SkipIdentify   bool   `json:"skipIdentify"`
	SHA256         string `json:"sha256"`
	ConfirmModel   bool   `json:"confirmModel"`
	ConfirmText    string `json:"confirmText"`
	AcceptWarnings bool   `json:"acceptWarnings"`
	// Card (4.59, Radtel RT-950 Pro): firmware della scheda da cui parte la
	// richiesta (orig | nicfw | ferrite); vuoto dalle altre finestre
	Card  string `json:"card"`
	Power string `json:"power"` // th8600 RT85: 5W | 10W
}

func normModel(s string) string {
	s = strings.ToUpper(s)
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '_' || r == '.' {
			return -1
		}
		return r
	}, s)
}

// fwCheckStart: controlli prima di toccare la radio
func fwCheckStart(req *fwStartReq, img *fwImage) error {
	if img == nil {
		return errors.New("scegli prima il file del firmware")
	}
	if req.SHA256 != img.Info.SHA256 {
		return errors.New("il firmware scelto è cambiato: ricaricalo")
	}
	if !img.Info.Valid {
		return errors.New("il file scelto non è un firmware valido per la radio a cui è destinato")
	}
	if img.Info.Warnings && !req.AcceptWarnings {
		return errors.New("il firmware ha delle segnalazioni: conferma di averle lette")
	}
	if strings.TrimSpace(req.Port) == "" {
		return errors.New("scegli la porta del cavo di programmazione")
	}
	switch img.Info.Kind {
	case "bf":
		if req.Mode != "auto" && req.Mode != "manual" {
			return errors.New("modalità sconosciuta")
		}
		if !req.ConfirmModel {
			return errors.New("conferma il modello della radio e il chip indicato dal firmware")
		}
		if (img.Info.Typed || fwOtherModel(req, img)) && normModel(req.ConfirmText) != img.Info.Confirm {
			return fmt.Errorf("firmware per una radio diversa dalla UV-5RM/5RH o da quella scelta: scrivi %s nella casella di conferma", img.Info.Confirm)
		}
		if req.Backup && req.Mode == "auto" {
			if _, ok := genByID[req.Model]; !ok {
				return errors.New("scegli il modello della radio per la copia di sicurezza")
			}
		}
		return nil
	case "kdhx", "bj9000", "kdh9g", "btu":
		if req.Mode != "auto" && req.Mode != "manual" {
			return errors.New("modalità sconosciuta")
		}
		if !req.ConfirmModel {
			return fmt.Errorf("conferma che la radio collegata è una %s", img.Info.Target)
		}
		if (img.Info.Typed || fwOtherModel(req, img) || kdh2NeedTyped(img.Info.Kind, req.Mode)) && normModel(req.ConfirmText) != img.Info.Confirm {
			return fmt.Errorf("il caricatore non controlla il modello del firmware che riceve: scrivi %s nella casella di conferma", img.Info.Confirm)
		}
		if req.Backup && req.Mode == "auto" {
			if _, ok := genByID[req.Model]; !ok {
				return errors.New("scegli il modello della radio per la copia di sicurezza")
			}
		}
		return nil
	case "k5":
		if req.Mode != "manual" {
			return errors.New("modalità sconosciuta")
		}
		if !req.ConfirmModel {
			return fmt.Errorf("conferma che la radio collegata è una %s ed è nel caricatore", img.Info.Target)
		}
		return nil
	case "tdh", "th8600", "rt890", "dm1701", "sgl":
		if req.Mode != "manual" {
			return errors.New("modalità sconosciuta")
		}
		if !req.ConfirmModel {
			return fmt.Errorf("conferma che la radio collegata è una %s ed è nel caricatore", img.Info.Target)
		}
		if normModel(req.ConfirmText) != img.Info.Confirm {
			return fmt.Errorf("il caricatore non controlla il modello del firmware che riceve: scrivi %s nella casella di conferma", img.Info.Confirm)
		}
		if img.Info.Power && req.Power != "5W" && req.Power != "10W" {
			return errors.New("scegli la potenza della radio (5 W o 10 W)")
		}
		return nil
	case "rh5":
		if req.Mode != "update" {
			return errors.New("modalità sconosciuta")
		}
		if req.Baud != 115200 && req.Baud != 38400 {
			return errors.New("velocità non valida")
		}
		if !req.ConfirmModel {
			return errors.New("conferma che la radio collegata è una 5RH Pro (o compatibile, es. K67 Pro)")
		}
		return nil
	}
	// 4.74 «manual»: radio messa a mano in modalità aggiornamento (BJ-8300: accesa con i due tasti PTT laterali
	// premuti). In quello stato tace finché non riceve il comando di avvio: niente identificazione, niente copia
	if req.Mode != "update" && req.Mode != "recovery" && req.Mode != "manual" {
		return errors.New("modalità sconosciuta")
	}
	if req.Baud != 115200 && req.Baud != 57600 {
		return errors.New("velocità non valida")
	}
	if !req.ConfirmModel {
		return fmt.Errorf("conferma che la radio collegata è una %s", img.Info.Target)
	}
	if (req.Mode == "recovery" || req.Mode == "manual" || req.SkipIdentify) && normModel(req.ConfirmText) != img.Info.Confirm {
		return fmt.Errorf("senza l'identificazione automatica della radio, scrivi %s nella casella di conferma", img.Info.Confirm)
	}
	return nil
}

func (a *App) apiFwStart(r *http.Request) (interface{}, error) {
	var req fwStartReq
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	a.fw.mu.Lock()
	img := a.fw.img
	a.fw.mu.Unlock()
	if err := fwCheckStart(&req, img); err != nil {
		return nil, err
	}
	// 4.59: RT-950 Pro, i passaggi fra firmware diversi ammessi da una scheda
	if img.Info.Kind == "bj9000" {
		if err := rt950SwapCheck(req.Card, img.Info.Flavor, a.rt950ExpAllowed(), a.rt950CopyState()); err != nil {
			return nil, err
		}
		// 4.60: da Ferrite al firmware originale, il file viene allungato fino alla pagina 0x080F0000
		if rt950FerLike(req.Card) && img.Info.Flavor == "orig" {
			end := rt950MarkerEnd
			if req.Card == "hiram" {
				end = ffwBTFMax - rt950BtfBlock // 4.65: l'immagine di Hiram arriva oltre la pagina 0x080F0000
			}
			raw, err := rt950PadStockTo(img.Raw, end)
			if err != nil {
				return nil, err
			}
			if len(raw) != len(img.Raw) {
				cp := *img
				cp.Raw = raw
				img = &cp
			}
		}
	}
	recovery := req.Mode == "recovery"
	st := a.store.Get()
	if img.Info.Kind == "anc" {
		st.BajPort, st.FwBaud = req.Port, req.Baud
	} else {
		st.GenPort = req.Port
	}
	if img.Info.Kind != "rh5" {
		st.FwNoBackup = !req.Backup
	}
	_ = a.store.SaveSettings(st)
	return a.startJob("firmware", true, func(ctx context.Context, j *cableJob) (interface{}, error) {
		return a.runFirmware(ctx, j, &req, img, recovery)
	})
}

func (a *App) runFirmware(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage, recovery bool) (interface{}, error) {
	switch img.Info.Kind {
	case "bf":
		return a.runFirmwareBF(ctx, j, req, img)
	case "rh5":
		return a.runFirmwareRH5(ctx, j, req, img)
	case "kdhx", "bj9000", "kdh9g", "btu":
		return a.runFirmwareKDH2(ctx, j, req, img)
	case "k5":
		return a.runFirmwareK5(ctx, j, req, img)
	case "tdh":
		return a.runFirmwareTDH(ctx, j, req, img)
	case "th8600":
		return a.runFirmwareTH8600(ctx, j, req, img)
	case "rt890":
		return a.runFirmwareRT890(ctx, j, req, img)
	case "dm1701":
		return a.runFirmwareDM1701(ctx, j, req, img)
	case "sgl":
		return a.runFirmwareSGL(ctx, j, req, img)
	}
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…)", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16])
	manual := req.Mode == "manual"
	if !recovery && !manual && !req.SkipIdentify {
		j.set("Identificazione della radio", true)
		var info btInfo
		var err error
		proto := "il protocollo di programmazione BT-11 di BJ-8300/BJ-7800"
		if ancFamily(img) == "BJ7700" {
			proto = "il protocollo di programmazione della BJ-7700 (Radtel RT-910)"
		}
		if ancFamily(img) == "BJ7700" {
			// BJ-7700: protocollo della RT-910 («PROGRAMBT80U»), anche per la copia
			m := genByID["bj-7700"]
			if req.Backup {
				j.logf("Lettura della radio con il driver della BJ-7700 (identificazione e copia di sicurezza)…")
				mem, _, err2 := m.Fam.Download(ctx, m, req.Port, j.prog)
				err = err2
				if err == nil {
					bp, err3 := a.saveGenBackup(m, mem, nil, "prima_del_firmware")
					if err3 != nil {
						return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): aggiornamento NON avviato", err3)
					}
					res["backup"] = bp
					j.note("Copia dei canali e delle impostazioni della radio salvata in %s", bp)
					j.logf("Copia di sicurezza salvata: %s", bp)
				}
			} else {
				j.logf("Identificazione della radio con il protocollo della BJ-7700…")
				err = rt900Identify(ctx, m, req.Port)
			}
			info.ID = "PROGRAMBT80U"
		} else if req.Backup && ancFamily(img) == "BJ7800" {
			// BJ-7800: stesso protocollo di identificazione, memoria diversa: copia con il driver della BJ-7800
			m := genByID["bj-7800"]
			if img.Info.Confirm == "RT920" {
				m = genByID["rt-rt920"] // 4.7: stessa radio, memoria letta con il driver della RT-920
			}
			j.logf("Identificazione della radio (protocollo BT-11)…")
			if info, err = btIdentify(ctx, req.Port, j.prog); err == nil {
				select {
				case <-ctx.Done():
					return nil, errCancelled
				case <-time.After(1500 * time.Millisecond):
				}
				j.logf("Lettura della radio con il driver della %s (copia di sicurezza)…", m.Name)
				mem, _, err2 := m.Fam.Download(ctx, m, req.Port, j.prog)
				if err2 == errCancelled {
					return nil, err2
				}
				if err2 != nil {
					return nil, fmt.Errorf("copia di sicurezza non riuscita (%v): aggiornamento NON avviato. Riprova o togli la spunta della copia di sicurezza", err2)
				}
				bp, err3 := a.saveGenBackup(m, mem, nil, "prima_del_firmware")
				if err3 != nil {
					return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): aggiornamento NON avviato", err3)
				}
				res["backup"] = bp
				j.note("Copia dei canali e delle impostazioni della radio salvata in %s", bp)
				j.logf("Copia di sicurezza salvata: %s", bp)
			}
		} else if req.Backup {
			j.logf("Lettura della radio con il protocollo della Bajeton 8300 (identificazione e copia di sicurezza)…")
			var mem []byte
			mem, info, err = btReadImage(ctx, req.Port, j.prog, nil)
			if err == nil {
				if dat, err2 := eepromToDAT(mem, a.bajTemplate()); err2 == nil {
					if bp, err3 := a.saveBackup(kindDAT, dat, "prima_del_firmware"); err3 == nil {
						res["backup"] = bp
						j.note("Copia dei canali e delle impostazioni della radio salvata in %s", bp)
						j.logf("Copia di sicurezza salvata: %s", bp)
					} else {
						j.note("Copia di sicurezza non salvata: %v", err3)
					}
				} else {
					j.note("Radio letta, ma i dati non sono convertibili in un file .dat: %v", err2)
				}
			}
		} else {
			j.logf("Identificazione della radio con il protocollo della Bajeton 8300…")
			info, err = btIdentify(ctx, req.Port, j.prog)
		}
		if err == errCancelled {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("la radio collegata a %s non ha risposto come una %s (%s): aggiornamento NON avviato, la radio non è stata modificata. "+
				"Controlla che la radio sia accesa, il cavo e la porta. Se la radio non si avvia più, usa la modalità di recupero. Dettaglio: %v", req.Port, img.Info.Target, proto, err)
		}
		rid := strings.TrimSpace(info.ID)
		res["radioId"] = rid
		j.logf("Radio identificata: risponde con %s (identificativo «%s»)", proto, rid)
		j.note("Radio identificata: risponde con %s (identificativo «%s»); modello confermato dall'utente: %s", proto, rid, img.Info.Target)
		// la radio esce dalla modalità di programmazione
		select {
		case <-ctx.Done():
			return nil, errCancelled
		case <-time.After(1500 * time.Millisecond):
		}
	} else if manual {
		j.logf("Radio già in modalità aggiornamento, messa a mano: non può essere identificata, confermata dall'utente come %s", img.Info.Target)
	} else if recovery {
		j.logf("Modalità di recupero: la radio non può essere identificata, confermata dall'utente come %s", img.Info.Target)
	} else {
		j.logf("Identificazione automatica saltata: radio confermata dall'utente come %s", img.Info.Target)
	}
	if err := ctx.Err(); err != nil {
		return nil, errCancelled
	}
	j.set("Aggiornamento del firmware", recovery || manual)
	started := false
	t0 := time.Now()
	sent, err := ancUpdate(ctx, req.Port, img.Dec, ancOpts{Recovery: recovery, Manual: manual, Baud: req.Baud}, j.prog,
		func(s string) { j.logf("%s", s) },
		func() {
			started = true
			j.mu.Lock()
			j.CanStop = false
			j.mu.Unlock()
		})
	res["sent"] = sent
	if err == errCancelled {
		return nil, err
	}
	if err != nil {
		if !started {
			if recovery {
				return nil, fmt.Errorf("la radio non si è presentata in modalità aggiornamento entro il tempo previsto: nessun dato è stato inviato. Ripeti la procedura (%v)", err)
			}
			if manual {
				return nil, fmt.Errorf("la radio non ha risposto al comando di avvio dell'aggiornamento: nessun dato è stato inviato e il firmware della radio non è cambiato. "+
					"Controlla che la radio sia in modalità aggiornamento (spenta e riaccesa tenendo premuti insieme i due tasti PTT laterali), il cavo e la porta, poi riprova (%v)", err)
			}
			hint := ""
			if !req.SkipIdentify {
				hint = " Se la radio era stata identificata ma non entra in modalità aggiornamento, riprova dopo averla riaccesa spuntando «salta l'identificazione automatica»."
			}
			return nil, fmt.Errorf("la radio non ha risposto alla richiesta di aggiornamento: nessun dato è stato inviato e il firmware della radio non è cambiato. "+
				"Spegni e riaccendi la radio e riprova; se non si avvia più, usa la modalità di recupero.%s (%v)", hint, err)
		}
		if manual {
			return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio potrebbe non avviarsi. Spegnila, riaccendila tenendo premuti insieme i due tasti PTT laterali "+
				"e ripeti l'aggiornamento (%v)", fmtBytes(int(sent)), err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio potrebbe non avviarsi. Non scollegare nulla, spegni e riaccendi la radio e ripeti l'aggiornamento; "+
			"se la radio non si avvia, ripetilo in modalità di recupero (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione all'accensione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// ---------------------------------------------------------------- Baofeng

// fwStarted: da qui l'aggiornamento non si può più interrompere
func fwStarted(j *cableJob, flag *bool) func() {
	return func() {
		*flag = true
		j.mu.Lock()
		j.CanStop = false
		j.mu.Unlock()
	}
}

func (a *App) runFirmwareBF(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…)", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16])
	manual := req.Mode == "manual"
	if !manual && req.Backup {
		m := genByID[req.Model]
		j.set("Copia di sicurezza: lettura della radio", true)
		j.logf("Lettura della radio come %s (copia di canali e impostazioni)…", m.Name)
		mem, _, err := m.Fam.Download(ctx, m, req.Port, j.prog)
		if err == errCancelled {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("la radio collegata a %s non ha risposto come una %s: aggiornamento NON avviato, la radio non è stata modificata. Controlla radio, cavo e porta (%v)", req.Port, m.Name, err)
		}
		bp, err := a.saveGenBackup(m, mem, nil, "prima_del_firmware")
		if err != nil {
			return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): aggiornamento NON avviato", err)
		}
		res["backup"] = bp
		j.note("Copia dei canali e delle impostazioni della radio salvata in %s", bp)
		j.logf("Copia di sicurezza salvata: %s", bp)
		select {
		case <-ctx.Done():
			return nil, errCancelled
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if manual {
		j.logf("Modalità manuale: la radio deve essere già nel caricatore (accesa tenendo premuto il PTT)")
	}
	j.set("Aggiornamento del firmware", true)
	started := false
	t0 := time.Now()
	sent, err := kdhUpdate(ctx, req.Port, img.Raw, kdhOpts{Manual: manual}, j.prog, func(s string) { j.logf("%s", s) }, fwStarted(j, &started))
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			if manual {
				return nil, fmt.Errorf("il caricatore della radio non ha risposto: nessun dato è stato inviato. Spegni la radio, riaccendila tenendo premuto il PTT (schermo spento) e riprova (%v)", err)
			}
			return nil, fmt.Errorf("la radio non ha accettato la richiesta di aggiornamento: nessun dato è stato inviato e il firmware non è cambiato. Controlla che la radio sia accesa, il cavo e la porta, oppure usa la modalità manuale (%v)", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio potrebbe non avviarsi. Spegnila, riaccendila tenendo premuto il PTT e ripeti l'aggiornamento in modalità manuale (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

func (a *App) runFirmwareRH5(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, %s, SHA-256 %s…)", img.Info.Name, fmtBytes(img.Info.Size), img.Info.Hw, img.Info.SHA256[:16])
	j.set("Aggiornamento del firmware", true)
	j.logf("La radio deve essere in modalità aggiornamento (accesa tenendo premuti i tasti indicati dal costruttore)")
	started := false
	t0 := time.Now()
	sent, err := rh5Update(ctx, req.Port, img.Raw, req.Baud, j.prog, func(s string) { j.logf("%s", s) }, fwStarted(j, &started))
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto dopo la cancellazione della memoria (%s inviati): la radio non si avvierà finché non ripeti l'aggiornamento (riportala in modalità aggiornamento e riprova). %v", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// fwOtherModel: la radio scelta nella finestra (modello della copia di
// sicurezza) non è tra quelle a cui è destinato il file: conferma scritta
func fwOtherModel(req *fwStartReq, img *fwImage) bool {
	return req.Model != "" && len(img.Info.Models) > 0 && !slices.Contains(img.Info.Models, req.Model)
}

// kdh2NeedTyped: conferma scritta quando la radio non controlla il firmware
// (UV-9G sempre; caricatore «Bootloader Pro» nella modalità manuale, senza il
// codice H802; sempre se il firmware non è quello della UV-25 Plus: fwInfo.Typed)
func kdh2NeedTyped(kind, mode string) bool {
	return kind == "kdh9g" || kind == "btu" || (kind == "kdhx" && mode == "manual")
}

// kdh2Manual: istruzioni del costruttore per portare la radio nel caricatore
var kdh2Manual = map[string]string{
	"kdhx":   "radio spenta: tieni premuti SK2 e SK3 (i due tasti sotto il PTT; sulle Radtel i tasti laterali 2 e 3) e accendila; l'indicatore diventa verde (procedura di Baofeng per la UV-25 Plus e di Radtel per RT-470, RT-495 e RT-630; per le altre radio segui le istruzioni fornite con il firmware)",
	"bj9000": "radio spenta: tieni premuti i tasti laterali 3 e 4 e accendila; compare la schermata «Update»",
	"kdh9g":  "radio spenta: tieni premuti i tasti 12 e 13 e accendila; si accende la torcia",
	"btu":    "radio spenta: tieni premuti i due tasti laterali sotto il PTT e accendila, il display mostra «UPDATE» (procedura di Radtel per RT-900 e RT-910; se non basta, togli la batteria per 10 minuti e riprova)",
}

func (a *App) runFirmwareKDH2(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…)", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16])
	manual := req.Mode == "manual"
	if !manual && req.Backup {
		m := genByID[req.Model]
		j.set("Copia di sicurezza: lettura della radio", true)
		j.logf("Lettura della radio come %s (copia di canali e impostazioni)…", m.Name)
		mem, _, err := m.Fam.Download(ctx, m, req.Port, j.prog)
		if err == errCancelled {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("la radio collegata a %s non ha risposto come una %s: aggiornamento NON avviato, la radio non è stata modificata. Controlla radio, cavo e porta (%v)", req.Port, m.Name, err)
		}
		bp, err := a.saveGenBackup(m, mem, nil, "prima_del_firmware")
		if err != nil {
			return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): aggiornamento NON avviato", err)
		}
		res["backup"] = bp
		j.note("Copia dei canali e delle impostazioni della radio salvata in %s", bp)
		j.logf("Copia di sicurezza salvata: %s", bp)
		select {
		case <-ctx.Done():
			return nil, errCancelled
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if manual {
		j.logf("Modalità manuale: la radio deve essere già nel caricatore (%s)", kdh2Manual[img.Info.Kind])
	}
	j.set("Aggiornamento del firmware", true)
	started := false
	t0 := time.Now()
	logf := func(s string) { j.logf("%s", s) }
	var sent int64
	var err error
	switch img.Info.Kind {
	case "kdh9g":
		sent, err = kdh9gUpdate(ctx, req.Port, img.Raw, manual, j.prog, logf, fwStarted(j, &started))
	case "bj9000":
		proto := bj9000Proto
		if req.Card == "bara" {
			proto = bj9000BaraProto // 4.75: dalla radio accesa con BARA si entra nel caricatore con il comando «boot»
		}
		sent, err = kdh2Update(ctx, req.Port, img.Raw, proto, manual, j.prog, logf, fwStarted(j, &started))
	case "btu":
		o := btuOpts
		o.Manual = manual
		sent, err = kdhUpdate(ctx, req.Port, img.Raw, o, j.prog, logf, fwStarted(j, &started))
	default:
		proto := kdhxProto
		if img.Info.Platform == "JJCC" {
			proto = kdhxJJProto // Radtel RT-470 / RT-495 / RT-630
		}
		sent, err = kdh2Update(ctx, req.Port, img.Raw, proto, manual, j.prog, logf, fwStarted(j, &started))
	}
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	how := kdh2Manual[img.Info.Kind]
	if err != nil {
		if !started {
			if manual {
				return nil, fmt.Errorf("il caricatore della radio non ha risposto: nessun dato è stato inviato. Spegni la radio, riportala nel caricatore (%s) e riprova (%v)", how, err)
			}
			return nil, fmt.Errorf("la radio non ha accettato la richiesta di aggiornamento: nessun dato è stato inviato e il firmware non è cambiato. Controlla che la radio sia accesa, il cavo e la porta, oppure usa la modalità manuale (%v)", err)
		}
		if sent == 0 {
			return nil, fmt.Errorf("aggiornamento non riuscito prima dell'invio dei dati: %v. Spegni e riaccendi la radio; se non si avvia, ripeti in modalità manuale (%s)", err, how)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio potrebbe non avviarsi. Spegnila, riportala nel caricatore (%s) e ripeti l'aggiornamento in modalità manuale (%v)", fmtBytes(int(sent)), how, err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	if img.Info.Kind == "bj9000" {
		a.rt950AfterLoad(req.Port, img.Info.Flavor) // 4.61
	}
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareK5: Quansheng UV-K5 / UV-K6 / UV-5R Plus nel caricatore (fwk5.go)
func (a *App) runFirmwareK5(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (versione %s, %s da inviare, SHA-256 %s…)", img.Info.Name, img.Info.Version, fmtBytes(len(img.Dec)), img.Info.SHA256[:16])
	j.set("In attesa della radio nel caricatore", true)
	started := false
	t0 := time.Now()
	sent, err := k5Update(ctx, req.Port, img.Ver, img.Dec, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio resta nel caricatore e non si avvia finché non ripeti l'aggiornamento "+
			"(spegnila, riaccendila tenendo premuto il PTT e riprova; le memorie dei canali e la taratura non sono state toccate). %v", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware %s inviato: %s in %d secondi. Spegni e riaccendi la radio: all'accensione mostra la nuova versione.", img.Info.Version, fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareTDH: TIDRADIO TD-H3 / TD-H8 e Radtel RT-730 nel caricatore (fwtdh.go)
func (a *App) runFirmwareTDH(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…) per %s", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16], img.Info.Target)
	j.set("In attesa della radio nel caricatore", true)
	started := false
	t0 := time.Now()
	sent, err := tdhUpdate(ctx, req.Port, img.Dec, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio resta nel caricatore. Spegnila, riaccendila tenendo premuto il PTT "+
			"e ripeti l'aggiornamento (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareTH8600: Retevis RA89 o RT85 in modalità di aggiornamento (fwth8600.go)
func (a *App) runFirmwareTH8600(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	blocks, err := thFwBlocks(img)
	if err != nil {
		return nil, err
	}
	pr, hello, who := thRA89, byte(thHelloRA89), img.Info.Target
	if img.Info.Power {
		pr, hello, who = thRT85, thHelloRT85_5W, img.Info.Target+" 5 W"
		if req.Power == "10W" {
			hello, who = thHelloRT85_10, img.Info.Target+" 10 W"
		}
	}
	j.logf("Firmware: %s (%s, SHA-256 %s…) per %s", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16], who)
	j.set("Presentazione alla radio", true)
	started := false
	t0 := time.Now()
	sent, err := thUpdate(ctx, req.Port, pr, hello, blocks, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati). NON accendere la radio normalmente: riportala in modalità di "+
			"aggiornamento come indicato da Retevis e ripeti subito l'aggiornamento (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareRT890 (4.10): Radtel RT-890 nel caricatore (fwrt890.go)
func (a *App) runFirmwareRT890(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…) per %s", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16], img.Info.Target)
	j.set("In attesa della radio nel caricatore", true)
	started := false
	t0 := time.Now()
	sent, err := rt890Update(ctx, req.Port, img.Dec, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio resta nel caricatore. Spegnila, riaccendila tenendo premuti "+
			"i due tasti laterali e ripeti l'aggiornamento (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareDM1701 (4.10): Baofeng DM-1701 via USB nel caricatore DFU (fwdm1701.go)
func (a *App) runFirmwareDM1701(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…) per %s", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16], img.Info.Target)
	j.set("Collegamento USB con il caricatore", true)
	started := false
	t0 := time.Now()
	sent, id, err := dm1701Update(ctx, img.Dec, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"], res["radio"] = sent, id
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): il caricatore della radio è intatto. Spegnila, riaccendila tenendo premuti "+
			"il PTT e il tasto sopra il PTT e ripeti l'aggiornamento (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}

// runFirmwareSGL (4.10): Baofeng RD-5R / DM-1801 via USB nel caricatore (fwsgl.go)
func (a *App) runFirmwareSGL(ctx context.Context, j *cableJob, req *fwStartReq, img *fwImage) (interface{}, error) {
	res := map[string]interface{}{"firmware": img.Info.Name, "version": img.Info.Version}
	j.logf("Firmware: %s (%s, SHA-256 %s…) per %s", img.Info.Name, fmtBytes(img.Info.Size), img.Info.SHA256[:16], img.Info.Target)
	j.set("Collegamento USB con il caricatore", true)
	started := false
	t0 := time.Now()
	sent, err := sglUpdate(ctx, img.Dec, j.prog, func(s string) { j.logf("%s", s) },
		func() { fwStarted(j, &started)(); j.set("Aggiornamento del firmware", false) })
	res["sent"] = sent
	if err == errCancelled && !started {
		return nil, err
	}
	if err != nil {
		if !started {
			return nil, fmt.Errorf("aggiornamento non avviato, la radio non è stata modificata: %v", err)
		}
		return nil, fmt.Errorf("aggiornamento interrotto (%s inviati): la radio resta nel caricatore. Spegnila, riaccendila nella modalità "+
			"di aggiornamento e ripeti l'aggiornamento (%v)", fmtBytes(int(sent)), err)
	}
	res["seconds"] = int(time.Since(t0).Seconds())
	j.note("Firmware inviato: %s in %d secondi. Spegni e riaccendi la radio e controlla la versione.", fmtBytes(int(sent)), int(time.Since(t0).Seconds()))
	return res, nil
}
