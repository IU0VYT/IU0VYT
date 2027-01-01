// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// API per le radio gestite con i driver portati da CHIRP ("generiche"):
// catalogo dei modelli, apertura e salvataggio dei file .img (compatibili con
// CHIRP), adattamento dei canali, lettura e scrittura via cavo con copia di
// sicurezza e verifica.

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
	"regexp"
	"strings"
	"time"
)

const imgFilter = "Immagine della radio, compatibile con CHIRP (*.img)|*.img|Tutti i file|*.*"

// definizioni dei modelli per l'interfaccia (galleria e schede)
func (a *App) apiCatalog(r *http.Request) (interface{}, error) {
	defs := map[string]genDef{}
	for _, m := range genModels {
		defs[m.ID] = m.def()
	}
	return map[string]interface{}{"catalog": catalog, "defs": defs, "noDriver": catalogNoDriver}, nil
}

func genModelOf(kind string) (*genModel, error) {
	m, ok := genByID[kind]
	if !ok {
		return nil, errors.New("radio sconosciuta")
	}
	return m, nil
}

type genResp struct {
	Kind     string   `json:"kind"`
	Path     string   `json:"path"`
	Channels []*Chan  `json:"channels"`
	Warnings []string `json:"warnings"`
	Def      genDef   `json:"def"`
	// Single (4.3): la radio mostra i canali in un unico elenco (vedi genDivides)
	Single bool `json:"single,omitempty"`
}

// genOpen: file .img (anche salvato da CHIRP) per la radio indicata (o riconosciuta)
func (a *App) genOpen(p string, b []byte, prefer string) (interface{}, error) {
	m, mem, meta, err := detectGen(b, prefer)
	if err != nil {
		return nil, err
	}
	rep := &Report{}
	if prefer != "" && isGenKind(prefer) && m.ID != prefer {
		pm := genByID[prefer]
		if pm.Fam2() == m.Fam2() || fmt.Sprintf("%T", pm.Fam) == fmt.Sprintf("%T", m.Fam) && pm.RClass == m.RClass {
			m = pm
		} else {
			rep.warn("Il file è di un %s, non di un %s: aperto come %s", m.Name, pm.Name, m.Name)
		}
	}
	if len(mem) < genMinSize(m) {
		return nil, fmt.Errorf("file incompleto: %d byte, troppo pochi per un %s", len(mem), m.Name)
	}
	a.mu.Lock()
	a.radios[m.ID] = &radioSession{Path: p, Base: mem, Meta: meta}
	a.mu.Unlock()
	return genResp{Kind: m.ID, Path: p, Channels: genChans(m, mem), Warnings: rep.Warnings, Def: m.def(), Single: genSingle(m.ID, mem)}, nil
}

// dimensione minima dell'immagine: deve contenere tutti i canali
func genMinSize(m *genModel) int {
	if lf, ok := m.Fam.(interface{ layout(m *genModel) *bwEl }); ok {
		return lf.layout(m).ByteLen()
	}
	// 4.41: radio «live» con immagine propria (senza mappa della memoria)
	if sf, ok := m.Fam.(interface{ imgSize(m *genModel) int }); ok {
		return sf.imgSize(m)
	}
	return 0
}

var reBadFileChar = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// radioFileBase (4.6): nome dei file della radio: quello della radio scelta tra le
// radio con la stessa gestione (es. Radtel_RT-950_Pro invece di Bajeton_BJ-9000)
func (a *App) radioFileBase(m *genModel) string {
	if c, sure := a.kindCard(m.ID); sure {
		return strings.Trim(reBadFileChar.ReplaceAllString(c.Brand+"_"+c.Name, "_"), "_")
	}
	return genFileBase(m)
}

func genFileBase(m *genModel) string {
	return strings.Trim(reBadFileChar.ReplaceAllString(m.Vendor+"_"+m.Model, "_"), "_")
}

func (a *App) genSave(kind string, chs []*Chan, saveAs bool, path string) (interface{}, error) {
	m, err := genModelOf(kind)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	sess := a.radios[kind]
	a.mu.Unlock()
	if sess == nil {
		return nil, errors.New("nessun file aperto per questa radio")
	}
	p := path
	if p == "" && !saveAs {
		p = sess.Path
	}
	if p == "" {
		suggest := a.radioFileBase(m) + ".img"
		if sess.Path != "" {
			suggest = sess.Path
		} else if a.store.Get().LastDir != "" {
			suggest = filepath.Join(a.store.Get().LastDir, suggest)
		}
		if p, err = a.dialog(true, "Salva il file della "+m.Name, imgFilter, suggest, "img"); err != nil {
			return nil, err
		}
	}
	rep := &Report{}
	mem, err := genWrite(m, sess.Base, chs, rep)
	if err != nil {
		return nil, err
	}
	if err := verifySaved(chs, genChans(m, mem)); err != nil {
		return nil, fmt.Errorf("errore interno, file non salvato: %v", err)
	}
	out := makeImg(m, mem, sess.Meta)
	if old, err := os.ReadFile(p); err == nil && !bytes.Equal(old, out) {
		_ = os.WriteFile(p+".bak", old, 0o644)
	}
	if err := writeAtomic(p, out); err != nil {
		return nil, fmt.Errorf("impossibile salvare: %v", err)
	}
	a.mu.Lock()
	a.radios[kind] = &radioSession{Path: p, Base: mem, Meta: sess.Meta}
	a.mu.Unlock()
	return map[string]interface{}{"path": p, "warnings": rep.Warnings}, nil
}

// genAdapt prepara un canale (da un'altra radio o dall'archivio) per il modello m.
func genAdapt(c *Chan, m *genModel, label string, rep *Report) *Chan {
	n := *c
	foreign := false
	if _, ok := genUnraw(m, n.Raw); !ok {
		foreign = true
		if n.Raw != "" {
			n.Zone = 0   // 4.66: anche la zona è dell'altra radio (un canale nuovo, senza dati grezzi, tiene quella scelta)
			n.Banks = "" // 4.72: e così i banchi
		}
		n.Raw = "" // i dati non interpretati appartengono a un'altra radio
	}
	// 4.71: la posizione del ponte passa solo alle radio che la tengono, e solo
	// se è scritta bene (un locatore sbagliato dell'archivio non ferma l'inoltro)
	if n.Loc != "" {
		if _, _, _, ok := posParse(n.Loc); !ok || !modelChanLoc(m) {
			n.Loc = ""
		}
	}
	// 4.72: i banchi passano solo alle radio che li hanno, in forma ordinata
	if n.Banks != "" {
		n.Banks = banksSorted(n.Banks, modelChanBanks(m))
	}
	// 4.103: i dati DMR passano solo ai canali digitali delle radio che li gestiscono
	if !modelDmr(m) || !n.Dig {
		n.CC, n.Slot, n.Contact = "", 0, ""
	}
	// 4.104: i gruppi di ricezione passano solo alle radio che li gestiscono; se
	// la radio ne tiene di meno, la copia non si ferma: restano i primi
	if n.RxGroups != "" {
		max := modelDmrRx(m)
		nums, norm, err := dmrRxParse(n.RxGroups, 1<<30)
		switch {
		case max == 0 || !n.Dig || err != nil:
			n.RxGroups = ""
		case len(nums) > max:
			n.RxGroups = dmrRxJoin(nums[:max])
			rep.warn("%s: gruppi di ricezione ridotti ai primi %d (la radio non ne tiene di più)", label, max)
		default:
			n.RxGroups = norm
		}
	}
	// 4.104: il contatto di un canale che viene da fuori non passa alle radio che
	// non lo gestiscono né a quelle dove si sceglie solo fra i contatti che hanno
	// già (lì un contatto che manca fermerebbe tutta la copia)
	if n.Contact != "" && (modelDmrNoContact(m) || foreign && modelDmrPick(m)) {
		if !modelDmrNoContact(m) {
			rep.warn("%s: contatto %s non copiato: su questa radio va scelto fra i contatti che ha già", label, n.Contact)
		}
		n.Contact = ""
	}
	name := m.cleanName(n.Name)
	// nome troppo lungo: prima si tolgono gli spazi («PMR CH 12» → «PMRCH12»),
	// così i nomi restano distinti anche sulle radio con pochi caratteri
	if m.NameMax > 0 && len(strings.TrimSpace(asciiName(n.Name))) > m.NameMax {
		if alt := m.cleanName(strings.ReplaceAll(strings.TrimSpace(n.Name), " ", "")); alt != "" {
			name = alt
		}
	}
	if name != n.Name {
		rep.warn("%s: nome «%s» → «%s»", label, n.Name, name)
	}
	n.Name = name
	if len(m.Powers) > 0 {
		k := m.powerIndex(n.Power)
		if m.Powers[k].Sem != n.Power {
			rep.warn("%s: potenza %s non disponibile, impostata %s", label, powerName(n.Power), m.Powers[k].Label)
		}
		n.Power = m.Powers[k].Sem
	}
	if n.Narrow && !m.Narrow {
		rep.warn("%s: banda stretta non disponibile, impostata larga", label)
		n.Narrow = false
	}
	if !m.HasScan {
		n.Scan = true
	}
	if n.Dig && m.Digital == "" {
		rep.warn("%s: canale digitale, ma la %s ha solo canali analogici: canale non copiato", label, m.Name)
		return nil
	}
	if n.TxOff && m.NoTxOff {
		rep.warn("%s: questa radio non permette canali di sola ricezione: canale non copiato", label)
		return nil
	}
	if n.TxOff {
		n.Tx = n.Rx
	}
	for _, t := range []*string{&n.TxTone, &n.RxTone} {
		if *t == "" {
			continue
		}
		if v, ok := parseTone(*t); ok {
			*t = toneStr(v)
			continue
		}
		code, inv, ok := dcsParse(*t)
		if ok && m.dcsOK(code) {
			s := "D" + code + "N"
			if inv {
				s = "D" + code + "I"
			}
			*t = s
			continue
		}
		rep.warn("%s: tono «%s» non disponibile su questa radio, impostato OFF", label, *t)
		*t = ""
	}
	if m.OneDCS {
		tc, tinv, tok := dcsParse(n.TxTone)
		rc, _, rok := dcsParse(n.RxTone)
		if tok && rok && tc != rc {
			s := "D" + rc + "N"
			if tinv {
				s = "D" + rc + "I"
			}
			rep.warn("%s: la %s usa lo stesso codice DCS in trasmissione e in ricezione: TX %s → %s", label, m.Name, n.TxTone, s)
			n.TxTone = s
		}
	}
	// 4.14: radio che hanno solo alcune combinazioni di toni (Yaesu FT-4, FT-65,
	// FT-60, Icom): si toglie prima il tono in ricezione, poi anche l'altro, invece
	// di fermare tutta la conversione o l'inoltro alla scrittura
	if f, ok := m.Fam.(interface {
		toneOK(t, r genTone) bool
	}); ok {
		t, e1 := genToneParse(n.TxTone)
		r, e2 := genToneParse(n.RxTone)
		if e1 == nil && e2 == nil && !f.toneOK(t, r) {
			drop := []*string{&n.RxTone}
			if n.RxTone == "" || !f.toneOK(t, genTone{}) {
				drop = []*string{&n.TxTone, &n.RxTone}
			}
			for _, p := range drop {
				if *p != "" {
					rep.warn("%s: tono «%s» non disponibile su questa radio, impostato OFF", label, *p)
					*p = ""
				}
			}
		}
	}
	if !m.inBands(n.Rx) {
		rep.warn("%s: %s MHz fuori dalle gamme della radio", label, fmtMHz(n.Rx))
	}
	// 4.8: limiti della memoria della radio (es. passo di 500 Hz della KSUN M6,
	// frequenze a 24 bit della Retevis RT21H)
	if f, ok := m.Fam.(interface {
		fit(m *genModel, c *Chan) (keep bool, why string)
	}); ok {
		keep, why := f.fit(m, &n)
		if !keep {
			rep.warn("%s: %s: canale non copiato", label, why)
			return nil
		}
		if why != "" {
			rep.warn("%s: %s", label, why)
		}
	}
	// 4.14 (Yaesu, Icom): prova di scrittura del canale su una memoria di lavoro. Se
	// la radio non può memorizzarlo (passo della frequenza, limiti della banda,
	// scostamento) il canale non viene copiato, invece di fermare la conversione o
	// l'inoltro quando si scrive
	if _, ok := m.Fam.(interface{ fitBySet() }); ok {
		if err := genTrySet(m, &n); err != nil {
			rep.warn("%s: %s: canale non copiato", label, err)
			return nil
		}
	}
	return &n
}

// genTrySet scrive il canale nella prima posizione di una memoria vuota, solo per
// sapere se il driver lo accetta
func genTrySet(m *genModel, c *Chan) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = nil // la prova non decide: vale il controllo fatto alla scrittura
		}
	}()
	// 4.88: radio dove ciò che si può scrivere dipende da come è fatta la memoria
	// di QUELLA radio (zone che ci sono, canali che esistono già): una memoria di
	// lavoro vuota non può decidere e rifiutava ogni canale. Decide la scrittura
	// vera, posizione per posizione (LockedImg e Set sulla memoria letta).
	if _, ok := m.Fam.(interface{ tryUndecided() }); ok {
		return nil
	}
	n := *c
	slot := 0
	if f, ok := m.Fam.(interface {
		trySlot(m *genModel, c *Chan) int
	}); ok {
		slot = f.trySlot(m, &n) // 4.39: radio con posizioni riservate a una banda (Icom IC-W32)
	}
	// 4.71: la posizione del ponte è già stata controllata da chi chiama, e
	// l'immagine di lavoro (la più piccola ammessa) può non avere il suo posto
	n.Loc = ""
	n.Banks = ""    // 4.72: come sopra
	n.Contact = ""  // 4.103: il contatto si cerca nella memoria vera
	n.RxGroups = "" // 4.104: come sopra
	return m.Fam.Set(m, genTryImg(m), slot, &n)
}

// genTryImg (4.88): memoria di lavoro per la prova di scrittura. Di norma è una
// memoria a zero della dimensione minima; le famiglie senza una dimensione
// dichiarata ma con una «scheda nuova» (blankImg: Retevis RT68D, RT668D, P4, P64)
// usano quella: prima la prova partiva da zero byte e rifiutava ogni canale.
func genTryImg(m *genModel) []byte {
	if n := genMinSize(m); n > 0 {
		return make([]byte, n)
	}
	if b, ok := m.Fam.(interface{ blankImg(*genModel) []byte }); ok {
		return b.blankImg(m)
	}
	return nil
}

// ---------------------------------------------------------------- cavo

func (a *App) saveGenBackup(m *genModel, mem []byte, meta map[string]interface{}, what string) (string, error) {
	p := filepath.Join(a.backupDir(), fmt.Sprintf("%s_%s_%s.img", a.radioFileBase(m), what, time.Now().Format("2006-01-02_15-04-05")))
	return p, os.WriteFile(p, makeImg(m, mem, meta), 0o644)
}

func (a *App) genCableStart(req *cableReq) (interface{}, error) {
	m, err := genModelOf(req.Radio)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Port) == "" {
		return nil, errors.New("scegli la porta del cavo di programmazione")
	}
	a.mu.Lock()
	sess := a.radios[req.Radio]
	a.mu.Unlock()
	var payload []byte
	var rep Report
	switch req.Op {
	case "write":
		if sess == nil {
			return nil, errors.New("leggi prima la radio o apri un suo file .img: le impostazioni della radio vengono conservate e si modificano solo i canali")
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
		if payload, err = genWrite(m, sess.Base, req.Channels, &rep); err != nil {
			return nil, err
		}
	case "read":
	default:
		return nil, errors.New("operazione sconosciuta")
	}
	st := a.store.Get()
	if m.Conn == "" {
		st.GenPort = req.Port
	}
	if req.Op == "write" {
		st.CableBackup, st.CableVerify = req.Backup, req.Verify
	}
	_ = a.store.SaveSettings(st)

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	ctx, cancel := context.WithCancel(context.Background())
	j := &cableJob{ID: hex.EncodeToString(b), Op: req.Op, Radio: req.Radio, State: "running", cancel: cancel, started: time.Now(), Notes: []string{}, Log: []string{}}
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
	var meta map[string]interface{}
	if sess != nil {
		meta = sess.Meta
	}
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
			res, err = a.runGenCable(ctx, j, m, req, payload, meta)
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

// metaDownloader: famiglia che legge dalla radio anche dei metadati del file .img
type metaDownloader interface {
	DownloadMeta(ctx context.Context, m *genModel, port string, prog Progress) ([]byte, map[string]interface{}, string, error)
}

func (a *App) runGenCable(ctx context.Context, j *cableJob, m *genModel, req *cableReq, payload []byte, meta map[string]interface{}) (interface{}, error) {
	// 4.52: la password di programmazione scritta nella finestra del cavo arriva
	// ai driver delle radio che la chiedono (vedi progPw)
	ctx = withProgPw(ctx, req.Password)
	read := func(phase string) ([]byte, error) {
		j.set(phase, true)
		var mem []byte
		var note string
		var err error
		if md, ok := m.Fam.(metaDownloader); ok {
			// metadati letti dalla radio (es. versione del firmware della UV-K5)
			var extra map[string]interface{}
			mem, extra, note, err = md.DownloadMeta(ctx, m, req.Port, j.prog)
			if err == nil && len(extra) > 0 {
				nm := map[string]interface{}{}
				for k, v := range meta {
					nm[k] = v
				}
				for k, v := range extra {
					nm[k] = v
				}
				meta = nm
			}
		} else {
			mem, note, err = m.Fam.Download(ctx, m, req.Port, j.prog)
		}
		if err != nil {
			return nil, err
		}
		if note != "" {
			j.note("%s", note)
		}
		if len(mem) < genMinSize(m) {
			return nil, fmt.Errorf("dati letti incompleti (%d byte)", len(mem))
		}
		return mem, nil
	}
	if req.Op == "read" {
		mem, err := read("Lettura della radio")
		if err != nil {
			return nil, err
		}
		// 4.6: versione della radio adatta alla memoria letta (es. BJ-9000 / RT-950
		// Pro con 960 o 990 canali): i canali si aprono nella sua scheda
		if m2, why := genPickLayout(m, mem); m2 != m || why != "" {
			if why != "" {
				j.note("%s", why)
			}
			m = m2
		}
		bp, berr := a.saveGenBackup(m, mem, meta, "letta")
		if berr == nil {
			j.note("Copia della lettura salvata in %s", bp)
		}
		a.mu.Lock()
		a.radios[m.ID] = &radioSession{Base: mem, Meta: meta}
		a.mu.Unlock()
		resp := genResp{Kind: m.ID, Channels: genChans(m, mem), Def: m.def(), Warnings: []string{}, Single: genSingle(m.ID, mem)}
		return map[string]interface{}{"radio": resp, "backup": bp}, nil
	}
	res := map[string]interface{}{}
	if req.Backup {
		mem, err := read("Copia di sicurezza: lettura della radio")
		if err != nil {
			return nil, fmt.Errorf("copia di sicurezza non riuscita, nessun dato è stato scritto. %v", err)
		}
		// 4.6: la radio ha l'altra versione della memoria dei canali (960 o 990)?
		if m2, _ := genPickLayout(m, mem); m2 != m {
			bp, _ := a.saveGenBackup(m2, mem, meta, "prima_della_scrittura")
			return nil, fmt.Errorf("la radio collegata ha il %s, ma questa scheda è per il %s: i canali finirebbero in posizioni diverse. "+
				"Nessun dato è stato scritto (copia della radio in %s). Rileggi la radio: i canali si apriranno nella scheda giusta", nameQualifier(m2.Name), nameQualifier(m.Name), bp)
		}
		bp, err := a.saveGenBackup(m, mem, meta, "prima_della_scrittura")
		if err != nil {
			return nil, fmt.Errorf("impossibile salvare la copia di sicurezza (%v): nessun dato è stato scritto", err)
		}
		res["backup"] = bp
		j.note("Copia di sicurezza della radio salvata in %s", bp)
		// come CHIRP: tra due collegamenti la radio deve uscire dalla programmazione
		select {
		case <-ctx.Done():
			return nil, errCancelled
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, errCancelled
	}
	j.set("Scrittura nella radio", false)
	var note string
	err := writeAfterBackup(ctx, j, verifyPlanFor(m.Fam), req.Backup, func(prog func(int, int, string)) error {
		var e error
		note, e = m.Fam.Upload(withImgMeta(withProgPw(context.Background(), req.Password), meta), m, req.Port, payload, prog)
		return e
	})
	if note != "" {
		j.note("%s", note)
	}
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	if s := a.radios[m.ID]; s != nil {
		s.Base = payload
	}
	a.mu.Unlock()
	if req.Verify {
		var mem []byte
		err := verifyRead(ctx, j, verifyPlanFor(m.Fam), func(phase string) error {
			var e error
			mem, e = read(phase)
			return e
		})
		switch {
		case err == errCancelled:
			j.note("Verifica annullata: la scrittura era già completata.")
		case err != nil:
			j.note("%s", verifyFailNote(err))
			res["verified"] = false
			res["verifyNoRead"] = true
		default:
			var bad []string
			for i := 0; i < m.Slots; i++ {
				w, g := m.Fam.Get(m, payload, i), m.Fam.Get(m, mem, i)
				if !chanEqual(w, g) {
					bad = append(bad, fmt.Sprint(i+m.First))
				}
			}
			res["verified"] = len(bad) == 0
			if len(bad) == 0 {
				j.note("Verifica: i canali riletti dalla radio corrispondono a quelli scritti.")
			} else {
				if len(bad) > 20 {
					bad = append(bad[:20], "…")
				}
				j.note("Verifica: differenze nei canali %s", strings.Join(bad, ", "))
			}
		}
	}
	return res, nil
}
