// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Lettura e scrittura delle radio via cavo: operazioni in background con
// avanzamento, copia di sicurezza prima della scrittura e verifica finale.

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
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type cableJob struct {
	mu      sync.Mutex
	ID      string      `json:"id"`
	Op      string      `json:"op"`
	Radio   string      `json:"radio"`
	State   string      `json:"state"` // running | done | error | cancelled
	Phase   string      `json:"phase"`
	Done    int         `json:"done"`
	Total   int         `json:"total"`
	Msg     string      `json:"msg"`
	Error   string      `json:"error"`
	Notes   []string    `json:"notes"`
	Log     []string    `json:"log"` // messaggi in tempo reale (aggiornamento del firmware)
	Result  interface{} `json:"result"`
	CanStop bool        `json:"canStop"`
	// Auto: ricerca avviata dall'identificazione automatica (4.0): lascia il
	// posto a qualsiasi operazione chiesta dall'utente (yieldAuto)
	Auto bool `json:"auto"`
	// answered: durante la ricerca una radio ha risposto (identificazione automatica)
	answered atomic.Bool
	// probeAt / probeOf (4.49): tentativo in corso e tentativi previsti nel giro
	// di «Identifica»: l'interfaccia li mostra nella striscia della ricerca
	probeAt, probeOf atomic.Int32
	// reading (4.36): la radio che ha risposto si sta facendo LEGGERE (il saluto è
	// andato a buon fine e i dati della memoria stanno arrivando); readName: il
	// modello che la sta leggendo. Il riquadro «Identificazione Radio In Corso»
	// compare solo in questo caso (vedi autoident.go)
	reading  atomic.Bool
	readName string
	// knownFail (4.36, ricerca automatica): una radio già riconosciuta su questa
	// porta ha risposto al suo saluto ma la lettura non è riuscita. Di solito è
	// spenta (resta alimentata dal cavo) o si sta accendendo: l'interfaccia lo
	// dice subito, senza aspettare la fine del giro (vedi autoNoticeLocked)
	knownFail atomic.Bool
	// portDead (4.53): la ricerca si è fermata perché la porta non si apre
	// (vedi identOpenStat.dead); la ricerca automatica smette di riprovare di
	// continuo e lo dice nella riga di stato
	portDead atomic.Bool
	// sess: radio riconosciuta dalla ricerca (4.3: una per ricerca, più porte insieme)
	sess    *identSession
	cancel  context.CancelFunc
	started time.Time
}

func (j *cableJob) set(phase string, canStop bool) {
	j.mu.Lock()
	j.Phase, j.CanStop, j.Done, j.Total, j.Msg = phase, canStop, 0, 0, ""
	j.mu.Unlock()
}

func (j *cableJob) isRunning() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.State == "running"
}

func (j *cableJob) prog(done, total int, msg string) {
	j.mu.Lock()
	j.Done, j.Total, j.Msg = done, total, msg
	read := j.Op == "identify" && done > 0 && j.readName != ""
	j.mu.Unlock()
	if read {
		j.reading.Store(true)
	}
}

// readStart / readStop (4.36): tentativo di lettura di un modello durante
// «Identifica» (vedi cableJob.reading)
func (j *cableJob) readStart(name string) {
	j.reading.Store(false)
	j.mu.Lock()
	j.readName = name
	j.mu.Unlock()
}

func (j *cableJob) readStop() {
	j.mu.Lock()
	j.readName = ""
	j.mu.Unlock()
	j.reading.Store(false)
}

// readState: modello in lettura e percentuale (0-100)
func (j *cableJob) readState() (name string, pct int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.Total > 0 {
		pct = max(0, min(100, j.Done*100/j.Total))
	}
	return j.readName, pct
}

func (j *cableJob) note(f string, a ...interface{}) {
	j.mu.Lock()
	j.Notes = append(j.Notes, fmt.Sprintf(f, a...))
	j.mu.Unlock()
}

func (j *cableJob) logf(f string, a ...interface{}) {
	j.mu.Lock()
	j.Log = append(j.Log, time.Now().Format("15:04:05")+"  "+fmt.Sprintf(f, a...))
	j.mu.Unlock()
}

func (j *cableJob) snapshot() map[string]interface{} {
	j.mu.Lock()
	defer j.mu.Unlock()
	return map[string]interface{}{"id": j.ID, "op": j.Op, "radio": j.Radio, "state": j.State, "phase": j.Phase,
		"done": j.Done, "total": j.Total, "msg": j.Msg, "error": j.Error, "notes": j.Notes, "result": j.Result,
		"canStop": j.CanStop, "auto": j.Auto, "seconds": int(time.Since(j.started).Seconds()), "log": append([]string{}, j.Log...)}
}

type cableReq struct {
	Op       string  `json:"op"`    // read | write | forward
	Radio    string  `json:"radio"` // k67 | baj
	Port     string  `json:"port"`
	Baud     int     `json:"baud"`
	Password string  `json:"password"`
	Backup   bool    `json:"backup"`
	Verify   bool    `json:"verify"`
	Channels []*Chan `json:"channels"`
	// forward («Inoltra ad altra radio», 3.9.3): Channels sono i canali da inoltrare;
	// Mode "free" (posizioni libere) | "replace" (al posto di tutti i canali);
	// Adopt: la scheda della radio di destinazione non è aperta, i dati scritti
	// diventano i suoi (come dopo una lettura)
	Mode  string `json:"mode"`
	Adopt bool   `json:"adopt"`
}

func (a *App) backupDir() string {
	d := filepath.Join(a.store.dir, "copie_radio")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func (a *App) saveBackup(kind string, data []byte, what string) (string, error) {
	ext, name := ".xlc", "K67"
	if kind == kindDAT {
		ext, name = ".dat", "Bajeton"
	}
	p := filepath.Join(a.backupDir(), fmt.Sprintf("%s_%s_%s%s", name, what, time.Now().Format("2006-01-02_15-04-05"), ext))
	return p, os.WriteFile(p, data, 0o644)
}

func (a *App) apiCablePorts(r *http.Request) (interface{}, error) {
	ports := listPortsFunc()
	if ports == nil {
		ports = []PortInfo{}
	}
	// in ordine progressivo (COM1, COM2, COM3… COM10; ttyUSB0… ttyUSB10), vedi portLess
	sort.SliceStable(ports, func(i, j int) bool { return portLess(ports[i].Name, ports[j].Name) })
	return map[string]interface{}{"ports": ports, "settings": a.store.Get(), "backupDir": a.backupDir()}, nil
}

func (a *App) apiCableStart(r *http.Request) (interface{}, error) {
	var req cableReq
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Op == "forward" {
		return a.forwardStart(&req)
	}
	if isGenKind(req.Radio) {
		return a.genCableStart(&req)
	}
	if req.Radio != kindXLC && req.Radio != kindDAT {
		return nil, errors.New("radio sconosciuta")
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	a.yieldAuto()
	a.mu.Lock()
	busy := a.job != nil && a.job.isRunning()
	sess := a.radios[req.Radio]
	a.mu.Unlock()
	if busy {
		return nil, errors.New("è già in corso un'operazione con la radio")
	}
	// preparazione dei dati da scrivere prima di toccare la radio
	var payload []byte
	var rep Report
	if req.Op == "write" {
		if sess == nil {
			return nil, errors.New("nessun file aperto per questa radio")
		}
		n := 0
		for _, c := range req.Channels {
			if c != nil {
				n++
			}
		}
		if n == 0 {
			return nil, errors.New("la radio deve avere almeno un canale")
		}
		file, err := writeRadio(req.Radio, sess.Base, req.Channels, &rep)
		if err != nil {
			return nil, err
		}
		if req.Radio == kindXLC {
			payload = file
		} else {
			if _, err := datToEEPROM(file); err != nil {
				return nil, fmt.Errorf("dati non scrivibili nella radio: %v", err)
			}
			payload = file
		}
	} else if req.Op != "read" {
		return nil, errors.New("operazione sconosciuta")
	}
	// impostazioni ricordate
	st := a.store.Get()
	if req.Radio == kindXLC {
		st.K67Port, st.K67Baud, st.K67Pwd = req.Port, req.Baud, req.Password
	} else {
		st.BajPort = req.Port
	}
	if req.Op == "write" {
		st.CableBackup, st.CableVerify = req.Backup, req.Verify
	}
	_ = a.store.SaveSettings(st)

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	ctx, cancel := context.WithCancel(context.Background())
	j := &cableJob{ID: hex.EncodeToString(b), Op: req.Op, Radio: req.Radio, State: "running", cancel: cancel, started: time.Now(), Notes: []string{}}
	for _, w := range rep.Warnings {
		j.note("%s", w)
	}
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
			// un errore imprevisto non deve chiudere il programma (come genCableStart)
			defer func() {
				if e := recover(); e != nil {
					err = fmt.Errorf("errore interno: %v", e)
				}
			}()
			res, err = a.runCable(ctx, j, &req, payload)
		}()
		j.mu.Lock()
		defer j.mu.Unlock()
		switch {
		case err == errCancelled:
			j.State, j.Error = "cancelled", "Operazione annullata. Se la radio è rimasta in modalità programmazione, spegnila e riaccendila."
		case err != nil:
			j.State, j.Error = "error", err.Error()
		default:
			j.State, j.Result = "done", res
		}
		j.CanStop = false
	}()
	return j.snapshot(), nil
}

func (a *App) apiCableStatus(r *http.Request) (interface{}, error) {
	a.mu.Lock()
	j := a.job
	a.mu.Unlock()
	if j == nil {
		return map[string]interface{}{"state": "none"}, nil
	}
	return j.snapshot(), nil
}

func (a *App) apiCableCancel(r *http.Request) (interface{}, error) {
	a.mu.Lock()
	j := a.job
	a.mu.Unlock()
	if j == nil {
		return map[string]bool{"ok": true}, nil
	}
	j.mu.Lock()
	can, running := j.CanStop, j.State == "running"
	j.mu.Unlock()
	// 4.50: operazione già finita: non c'è niente da interrompere (prima
	// «Interrompi» premuto un attimo dopo la fine mostrava l'avviso della scrittura)
	if !running {
		return map[string]bool{"ok": true}, nil
	}
	if !can {
		if j.Op == "firmware" {
			return nil, errors.New("l'aggiornamento del firmware non si può interrompere: la radio resterebbe senza un firmware completo")
		}
		return nil, errors.New("la scrittura non si può interrompere: la radio resterebbe con dati incompleti")
	}
	j.cancel()
	return map[string]bool{"ok": true}, nil
}

// lettura della radio (immagine + file nel formato del programma originale)
func (a *App) cableRead(ctx context.Context, j *cableJob, req *cableReq) (file []byte, info interface{}, k6 bool, err error) {
	if req.Radio == kindXLC {
		img, ki, err := k67Read(ctx, req.Port, &k67Opts{Password: req.Password, Baud: req.Baud}, j.prog)
		if err != nil {
			return nil, ki, false, err
		}
		// come la variabile flagK6 del programma originale: ogni lettura (anche la
		// copia di sicurezza prima della scrittura) ricorda se la radio si è
		// identificata come «BF-K6»; la scrittura controlla poi lo stesso modello.
		// Il valore resta anche dopo la chiusura del programma.
		if st := a.store.Get(); st.K67K6 != ki.K6 || st.K67Band != ki.FreqBand || !st.K67Known {
			st.K67K6, st.K67Band, st.K67Known = ki.K6, ki.FreqBand, true
			_ = a.store.SaveSettings(st)
		}
		return xlcFileFromRadio(img, ki.FreqBand, ki.K6, time.Now()), ki, ki.K6, nil
	}
	img, bi, err := btReadImage(ctx, req.Port, j.prog, nil)
	if err != nil {
		return nil, bi, false, err
	}
	if bi.NewFw != "" && (req.Op != "write" || req.Backup) {
		// 4.25: firmware nuovo (in scrittura l'avviso arriva con la copia di sicurezza,
		// non con la rilettura di verifica)
		a.btNewFwOnce(j, bi.NewFw)
	}
	dat, err := eepromToDAT(img, a.bajTemplate())
	if err != nil {
		return nil, bi, false, fmt.Errorf("dati letti non convertibili: %v", err)
	}
	return dat, bi, false, nil
}

// btNewFwOnce (4.25): avviso del firmware nuovo, una volta sola per operazione
func (a *App) btNewFwOnce(j *cableJob, why string) {
	msg := fmt.Sprintf(btNewFwNote, why)
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, n := range j.Notes {
		if n == msg {
			return
		}
	}
	j.Notes = append(j.Notes, msg)
}

func (a *App) runCable(ctx context.Context, j *cableJob, req *cableReq, payload []byte) (interface{}, error) {
	if req.Op == "read" {
		j.set("Lettura della radio", true)
		file, info, k6, err := a.cableRead(ctx, j, req)
		if err != nil {
			return nil, err
		}
		rep := &Report{}
		kind, chs, err := readRadio(file, rep)
		if err != nil || kind != req.Radio {
			return nil, fmt.Errorf("dati letti non validi: %v", err)
		}
		bp, berr := a.saveBackup(req.Radio, file, "letta")
		if berr == nil {
			j.note("Copia della lettura salvata in %s", bp)
		}
		a.mu.Lock()
		a.radios[req.Radio] = &radioSession{Base: file, K6: k6}
		a.mu.Unlock()
		resp := radioResp{Kind: kind, Channels: chs, Warnings: rep.Warnings}
		if kind == kindXLC {
			resp.Bands = xlcBands(file, 0x10)
		} else {
			resp.DatVer, resp.Single = datVer(file), datSingleList(file)
		}
		return map[string]interface{}{"radio": resp, "info": info, "backup": bp}, nil
	}

	// scrittura
	res := map[string]interface{}{}
	if req.Backup {
		j.set("Copia di sicurezza: lettura della radio", true)
		file, _, _, err := a.cableRead(ctx, j, req)
		if err != nil {
			return nil, fmt.Errorf("copia di sicurezza non riuscita, nessun dato è stato scritto. %v", err)
		}
		bp, err := a.saveBackup(req.Radio, file, "prima_della_scrittura")
		if err != nil {
			return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): nessun dato è stato scritto", err)
		}
		res["backup"] = bp
		j.note("Copia di sicurezza della radio salvata in %s", bp)
	}
	if err := ctx.Err(); err != nil {
		return nil, errCancelled
	}
	j.set("Scrittura nella radio", false)
	var written []byte
	if req.Radio == kindXLC {
		a.mu.Lock()
		sess := a.radios[kindXLC]
		a.mu.Unlock()
		// modello dell'ultima radio letta (flagK6 del programma originale); in
		// mancanza di letture, quello indicato dalla sessione
		k6 := sess != nil && sess.K6
		if st := a.store.Get(); st.K67Known {
			k6 = st.K67K6
		}
		written = xlcImageForRadio(payload)
		var ki interface{}
		err := writeAfterBackup(ctx, j, stdVerifyPlan(), req.Backup, func(prog func(int, int, string)) error {
			i, e := k67Write(context.Background(), req.Port, written, &k67Opts{Password: req.Password, Baud: req.Baud,
				FreqBand: payload[xlcSize-1], K6: k6}, prog)
			ki = i
			return e
		})
		res["info"] = ki
		if err != nil {
			return nil, err
		}
	} else {
		img, err := datToEEPROM(payload)
		if err != nil {
			return nil, err
		}
		written = img
		var bi interface{}
		err = writeAfterBackup(ctx, j, stdVerifyPlan(), req.Backup, func(prog func(int, int, string)) error {
			i, e := btWriteImage(context.Background(), req.Port, img, prog, nil)
			bi = i
			return e
		})
		res["info"] = bi
		if err != nil {
			return nil, err
		}
	}
	if req.Verify {
		var file []byte
		err := verifyRead(ctx, j, stdVerifyPlan(), func(phase string) error {
			j.set(phase, true)
			var e error
			file, _, _, e = a.cableRead(ctx, j, req)
			return e
		})
		if err == errCancelled {
			j.note("Verifica annullata: la scrittura era già completata.")
		} else if err != nil {
			j.note("%s", verifyFailNote(err))
			res["verified"] = false
			res["verifyNoRead"] = true
		} else {
			bad := verifyWritten(req.Radio, written, file)
			res["verified"] = len(bad) == 0
			if len(bad) == 0 {
				j.note("Verifica: i canali riletti dalla radio corrispondono a quelli scritti.")
			} else {
				j.note("Verifica: differenze nei canali %s", strings.Join(bad, ", "))
			}
		}
	}
	return res, nil
}

// verifyWritten confronta i canali scritti con quelli riletti.
func verifyWritten(kind string, written, readFile []byte) []string {
	var bad []string
	if kind == kindXLC {
		for i := 0; i < xlcChannels; i++ {
			o := xlcChBase + xlcChSize*i
			if !bytes.Equal(written[o:o+xlcChSize], readFile[o:o+xlcChSize]) ||
				bitGet(written, xlcValid, i) != bitGet(readFile, xlcValid, i) || bitGet(written, xlcScanFlg, i) != bitGet(readFile, xlcScanFlg, i) {
				bad = append(bad, fmt.Sprint(i+1))
			}
		}
		return bad
	}
	img, err := datToEEPROM(readFile)
	if err != nil {
		return []string{"(rilettura non convertibile)"}
	}
	for i := 0; i < datZones*datPerZone; i++ {
		if !bytes.Equal(written[i*32:i*32+32], img[i*32:i*32+32]) {
			bad = append(bad, fmt.Sprintf("%d/%d", i/datPerZone+1, i%datPerZone+1))
		}
	}
	return bad
}

// ---------------------------------------------------------------- verifica dopo la scrittura

// Molte radio, alla fine della scrittura, escono dalla modalità di programmazione
// e si riavviano (la Bajeton BJ-8300, ad esempio): per qualche secondo non
// rispondono e, con le radio che hanno l'USB dentro, la porta può sparire e
// ricomparire. La rilettura di verifica perciò parte dopo una pausa e, se la
// radio non risponde (o la lettura si interrompe), si riprova finché la radio
// torna pronta, entro verifyMaxWait. Si legge soltanto: riprovare non cambia
// nulla nella radio.
var (
	verifyFirstWait = 3 * time.Second
	verifyRetryWait = 3 * time.Second
	verifyMaxWait   = 45 * time.Second
)

// 4.46: verifica «in silenzio». La Radtel RT-880G (e le gemelle del suo driver),
// finita la scrittura, salva i dati e si riavvia in un paio di secondi; la
// rilettura fatta a mano subito dopo il riavvio riesce, ma la verifica che la
// cercava dopo 3 secondi e poi ogni 3 secondi non ha mai avuto risposta in 45
// secondi (prove di Daniele del 20 e 21/11/2026). Per queste radio il programma,
// dopo la scrittura, non manda nulla per verifyQuietFirst e fra un tentativo e
// l'altro le lascia in pace per verifyQuietRetry. Le attese sono solo più lunghe
// di quelle di prima; le altre radio restano come prima.
var (
	verifyQuietFirst = 10 * time.Second
	verifyQuietRetry = 15 * time.Second
	verifyQuietMax   = 90 * time.Second
)

// verifyPlan: attese della rilettura di verifica
type verifyPlan struct{ first, retry, max time.Duration }

func stdVerifyPlan() verifyPlan { return verifyPlan{verifyFirstWait, verifyRetryWait, verifyMaxWait} }

// quietVerifier: famiglia di driver con radio da lasciare in pace dopo la scrittura
type quietVerifier interface{ quietAfterWrite() bool }

// verifyPlanFor: attese della verifica per la famiglia di driver fam
func verifyPlanFor(fam interface{}) verifyPlan {
	if q, ok := fam.(quietVerifier); ok && q.quietAfterWrite() {
		return verifyPlan{verifyQuietFirst, verifyQuietRetry, verifyQuietMax}
	}
	return stdVerifyPlan()
}

// writeAfterBackup (4.48): scrittura dopo la copia di sicurezza. Alcune radio si
// riavviano alla fine di OGNI collegamento, anche dopo la sola lettura (Baofeng
// UV-5R III con firmware HN5RV011 e UV-5R5 con N5R2407BFB297: segnalazioni di
// VA7XHB e K4EET del 24-29/11/2026, riavvio di circa 3 secondi): la scrittura
// partiva mentre la radio era spenta e finiva con «la radio non risponde». Se
// la scrittura fallisce prima che la radio abbia accettato qualcosa (nessun
// avanzamento segnalato dal driver), si aspetta e si riprova con le attese
// della verifica (plan.retry, in tutto al massimo plan.max). Senza copia di
// sicurezza (afterBackup falso) c'è un solo tentativo, come prima; lo stesso
// se la scrittura si interrompe dopo essere cominciata.
func writeAfterBackup(ctx context.Context, j *cableJob, plan verifyPlan, afterBackup bool, write func(prog func(int, int, string)) error) error {
	start := time.Now()
	for try := 1; ; try++ {
		var moved atomic.Bool
		err := write(func(done, total int, msg string) {
			if done > 0 {
				moved.Store(true)
			}
			j.prog(done, total, msg)
		})
		if err == nil {
			if try > 1 {
				j.note("La radio si è riavviata dopo la copia di sicurezza: la scrittura è partita al tentativo %d.", try)
			}
			return nil
		}
		if !afterBackup || moved.Load() || err == errCancelled || time.Since(start)+plan.retry >= plan.max {
			return err
		}
		j.logf("scrittura dopo la copia di sicurezza, tentativo %d: %v", try, err)
		j.set("Scrittura: attendo che la radio sia di nuovo pronta…", true)
		j.prog(0, 0, fmt.Sprintf("La radio non risponde ancora (forse si sta riavviando dopo la lettura): nuovo tentativo, il %d°…", try+1))
		select {
		case <-ctx.Done():
			return errCancelled
		case <-time.After(plan.retry):
		}
		j.set("Scrittura nella radio", false)
	}
}

// errVerify: rilettura di verifica non riuscita neppure riprovando
type errVerify struct {
	tries int
	secs  int
	last  error
}

func (e *errVerify) Error() string { return e.last.Error() }

// verifyRead: read(fase) viene chiamata finché riesce; restituisce nil,
// errCancelled o *errVerify
func verifyRead(ctx context.Context, j *cableJob, plan verifyPlan, read func(phase string) error) error {
	start := time.Now()
	wait := plan.first
	for try := 1; ; try++ {
		j.set("Verifica: attendo che la radio sia di nuovo pronta…", true)
		if try > 1 {
			j.prog(0, 0, fmt.Sprintf("La radio non risponde ancora (forse si sta riavviando dopo la scrittura): nuovo tentativo, il %d°…", try))
		}
		select {
		case <-ctx.Done():
			return errCancelled
		case <-time.After(wait):
		}
		phase := "Verifica: rilettura della radio"
		if try > 1 {
			phase += fmt.Sprintf(" (tentativo %d)", try)
		}
		err := read(phase)
		if err == nil {
			if try > 1 {
				j.note("La radio si è riavviata dopo la scrittura: la rilettura di verifica è riuscita al tentativo %d.", try)
			}
			return nil
		}
		if err == errCancelled || ctx.Err() != nil {
			return errCancelled
		}
		j.logf("verifica, tentativo %d: %v", try, err)
		if time.Since(start)+plan.retry >= plan.max {
			return &errVerify{tries: try, secs: int(time.Since(start).Round(time.Second).Seconds()), last: err}
		}
		wait = plan.retry
	}
}

func verifyFailNote(err error) string {
	if v, ok := err.(*errVerify); ok {
		t := fmt.Sprintf("%d tentativi", v.tries)
		if v.tries == 1 {
			t = "un tentativo"
		}
		return fmt.Sprintf("Scrittura completata, ma la rilettura di verifica non è riuscita dopo %s in %d secondi (%v). "+
			"La scrittura era già terminata: per controllare, quando la radio è di nuovo accesa e pronta usa «Leggi dalla radio».", t, v.secs, v.last)
	}
	return fmt.Sprintf("Scrittura completata, ma la rilettura di verifica non è riuscita: %v", err)
}
