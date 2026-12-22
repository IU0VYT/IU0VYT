// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Radtel RT-950 Pro: protezioni dei passaggi fra firmware (4.60, decisione di
// Daniele del 14/12/2026). Fino alla 4.61 i passaggi che coinvolgono Ferrite
// erano solo nelle versioni di prova; dalla 4.62 (prove dal vero superate il
// 15/12/2026) sono in ogni versione (rt950ExpAllowed). Chiedono sempre:
//
//   - una copia intera della memoria CONTROLLATA DAL PROGRAMMA: fatta da
//     questo programma oppure scelta dall'utente e riconosciuta valida (4 MiB
//     esatti, non vuota, con la taratura di fabbrica). Il programma ne ricorda
//     percorso e impronta e la ricontrolla ogni volta; che sia proprio di quella
//     radio lo dice il confronto della taratura al momento del ripristino;
//   - verso Ferrite: nella copia non deve esserci un aggiornamento del firmware
//     originale in sospeso (segno A5 5A a 0x300000: il caricatore lo scriverebbe
//     sopra Ferrite alla prossima accensione);
//   - da Ferrite verso un altro firmware: prima il ripristino della copia intera
//     riuscito con questo programma (nelle ultime 24 ore), poi il firmware. Il
//     firmware originale viene allungato con FF fino a coprire la pagina
//     0x080F0000 del microcontrollore, così il caricatore la cancella (il
//     firmware di Radtel ci tiene una sua parola, che una vecchia immagine di
//     Ferrite oltre 948 KB può aver coperto). La parola non viene riscritta: la
//     pagina torna vuota, come su una radio su cui non è mai stata impostata.
//
// Fatti presi dalla documentazione pubblica degli autori (formato dei .btf,
// zona dell'aggiornamento); nessuna riga del loro codice.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	rt950PendingAt   = 0x300000 // zona dell'aggiornamento ricevuto dal telefono
	rt950BtfBlock    = 0x400
	rt950BtfKeyAt    = 0x400
	rt950BtfEncFrom  = 0x800
	rt950MarkerEnd   = 0xED800 // posizione nell'immagine della fine della pagina 0x080F0000 (0x080F07FF + 1 - 0x08003000)
	rt950RestoreLife = 24 * time.Hour
)

// rt950Copy: la copia intera che il programma ha controllato per ultima
type rt950Copy struct {
	Path string `json:"path"`
	SHA  string `json:"sha256"`
	When string `json:"when"`           // quando è stata registrata
	Made bool   `json:"made,omitempty"` // fatta da questo programma (false: scelta dall'utente)
	// 4.78: firmware che la radio aveva quando la copia è stata fatta (scheda
	// aperta, oppure detto dall'utente: «orig» o «other»); vuoto = non si sa
	From string `json:"from,omitempty"`
}

// rt950Froms: le origini che il programma registra
var rt950Froms = map[string]bool{"orig": true, "nicfw": true, "ferrite": true, "hiram": true, "bara": true, "other": true}

// rt950OriginsMax: quante origini si ricordano (le copie di una radio sono poche)
const rt950OriginsMax = 64

// rt950CopyInfo: stato della copia per la finestra e per i controlli del server
type rt950CopyInfo struct {
	Path     string `json:"path"`
	When     string `json:"when"`
	Made     bool   `json:"made"`
	OK       bool   `json:"ok"`       // il file c'è, è integro ed è una copia plausibile
	Pending  bool   `json:"pending"`  // contiene un aggiornamento dell'originale in sospeso
	Restored bool   `json:"restored"` // ripristinata nella radio da meno di 24 ore
	From     string `json:"from"`     // 4.78: origine della copia («» = non si sa)
	Why      string `json:"why,omitempty"`
}

// spiPending: la copia contiene un aggiornamento in sospeso? (i due ordini dei byte)
func spiPending(img []byte) bool {
	if len(img) < rt950PendingAt+2 {
		return false
	}
	h := img[rt950PendingAt : rt950PendingAt+2]
	return (h[0] == 0xA5 && h[1] == 0x5A) || (h[0] == 0x5A && h[1] == 0xA5)
}

// rt950CopyState ricontrolla la copia registrata (nil = nessuna copia registrata)
func (a *App) rt950CopyState() *rt950CopyInfo {
	st := a.store.Get()
	c := st.RT950Copy
	if c == nil || c.Path == "" {
		return nil
	}
	out := &rt950CopyInfo{Path: c.Path, When: c.When, Made: c.Made, From: c.From}
	if out.From == "" {
		out.From = st.RT950Origins[c.SHA]
	}
	img, err := os.ReadFile(c.Path)
	if err != nil {
		out.Why = "il file della copia intera non si trova più"
		return out
	}
	if sum := sha256.Sum256(img); hex.EncodeToString(sum[:]) != c.SHA {
		out.Why = "il file della copia intera è cambiato dopo il controllo"
		return out
	}
	if err := spiFileCheck(img); err != nil {
		out.Why = err.Error()
		return out
	}
	out.OK, out.Pending = true, spiPending(img)
	if t, err := time.Parse(time.RFC3339, st.RT950Restored); err == nil && st.RT950RestoredSHA == c.SHA {
		d := time.Since(t)
		out.Restored = d >= 0 && d < rt950RestoreLife
	}
	return out
}

// rt950RememberCopy registra una copia controllata. from (4.78) = firmware che
// la radio aveva quando è stata fatta («» = non si sa: vale ciò che il
// programma ricorda di quel file)
func (a *App) rt950RememberCopy(path string, img []byte, made bool, from string) error {
	if err := spiFileCheck(img); err != nil {
		return err
	}
	sum := sha256.Sum256(img)
	sha := hex.EncodeToString(sum[:])
	st := a.store.Get()
	rt950SetOrigin(&st, sha, from, made)
	st.RT950Copy = &rt950Copy{Path: path, SHA: sha, When: time.Now().Format(time.RFC3339), Made: made, From: st.RT950Origins[sha]}
	return a.store.SaveSettings(st)
}

// rt950SetOrigin (4.78) ricorda l'origine di una copia. Ciò che il programma
// ha visto da sé (sure) vale più di ciò che ha detto l'utente; una copia fatta
// dalla scheda originale resta tale anche se la stessa memoria viene copiata
// di nuovo da un'altra scheda (è la stessa copia, byte per byte)
func rt950SetOrigin(st *Settings, sha, from string, sure bool) {
	if !rt950Froms[from] {
		return
	}
	old := st.RT950Origins[sha]
	if old == "orig" || (old != "" && !sure) {
		return
	}
	m := make(map[string]string, len(st.RT950Origins)+1)
	for k, v := range st.RT950Origins {
		m[k] = v
	}
	if len(m) >= rt950OriginsMax && old == "" {
		for k, v := range m { // si fa posto togliendo una copia non originale
			if v != "orig" {
				delete(m, k)
				break
			}
		}
	}
	m[sha] = from
	st.RT950Origins = m
}

// rt950RememberRestore: il ripristino di questa copia è riuscito adesso
func (a *App) rt950RememberRestore(path string, img []byte) {
	sum := sha256.Sum256(img)
	sha := hex.EncodeToString(sum[:])
	st := a.store.Get()
	if st.RT950Copy == nil || st.RT950Copy.SHA != sha {
		st.RT950Copy = &rt950Copy{Path: path, SHA: sha, When: time.Now().Format(time.RFC3339), From: st.RT950Origins[sha]}
	}
	st.RT950Restored, st.RT950RestoredSHA = time.Now().Format(time.RFC3339), sha
	_ = a.store.SaveSettings(st)
}

// apiFwCopyOrigin (4.78): l'utente dice con quale firmware è stata fatta la
// copia che ha indicato («orig» oppure «other»). Vale solo se il programma
// non lo sa già da sé
func (a *App) apiFwCopyOrigin(r *http.Request) (interface{}, error) {
	var req struct {
		From string `json:"from"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.From != "orig" && req.From != "other" {
		return nil, errors.New("richiesta non valida")
	}
	st := a.store.Get()
	c := st.RT950Copy
	if c == nil || c.Path == "" {
		return nil, errors.New("fai prima la copia intera della memoria")
	}
	if c.From == "" && st.RT950Origins[c.SHA] == "" {
		rt950SetOrigin(&st, c.SHA, req.From, false)
		cc := *c
		cc.From = req.From
		st.RT950Copy = &cc
		if err := a.store.SaveSettings(st); err != nil {
			return nil, err
		}
	}
	return a.rt950CopyState(), nil
}

// rt950AfterLoad (4.61): un firmware della RT-950 Pro è stato caricato fino in
// fondo. Due cose:
//
//   - un ripristino della copia intera vale per UN caricamento: appena un
//     firmware vero (non quello di servizio) è nella radio, il ripristino di
//     prima non conta più. Nella 4.60 restava buono per 24 ore: dopo
//     «ripristino, Ferrite, ritorno da Ferrite» il programma lasciava caricare il
//     firmware di arrivo senza un ripristino nuovo (difetto trovato il 14/12/2026);
//   - la radio su quella porta ora ha quel firmware: la sua scheda è la prima che
//     «Identifica» e l'identificazione automatica provano al prossimo giro.
func (a *App) rt950AfterLoad(port, flavor string) {
	kind := map[string]string{"orig": "bj-9000", "nicfw": nicfw950ID, "ferrite": ferriteID, "hiram": hiramID, "bara": baraID}[flavor]
	if kind == "" {
		return // firmware di servizio, di prova o non riconosciuto
	}
	if st := a.store.Get(); st.RT950Restored != "" || st.RT950RestoredSHA != "" {
		st.RT950Restored, st.RT950RestoredSHA = "", ""
		_ = a.store.SaveSettings(st)
	}
	a.rememberRadio(port, kind)
}

// apiFwCopyPick: l'utente indica una copia intera già fatta (per esempio prima
// di installare Ferrite con un'altra versione del programma); niente radio.
func (a *App) apiFwCopyPick(r *http.Request) (interface{}, error) {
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
	if err := a.rt950RememberCopy(p, img, false, ""); err != nil {
		return nil, err
	}
	return a.rt950CopyState(), nil
}

// rt950KeyExpand: la chiave di un .btf estesa a 128 byte (8 righe da 16: nella
// riga r i primi otto byte ruotati a sinistra di r bit, gli altri otto a destra)
func rt950KeyExpand(key []byte) []byte {
	out := make([]byte, 0, 128)
	for r := uint(0); r < 8; r++ {
		for i, b := range key[:16] {
			if i < 8 {
				out = append(out, b<<r|b>>(8-r))
			} else {
				out = append(out, b>>r|b<<(8-r))
			}
		}
	}
	return out
}

// rt950BtfXor cifra o decifra (è la stessa operazione) i byte di un .btf da from
// a to: XOR con la chiave estesa alla posizione nel file, tranne i byte che
// valgono 00, FF, il byte della chiave o il suo complemento.
func rt950BtfXor(f, kx []byte, from, to int) {
	for off := from; off < to; off++ {
		k, b := kx[off%128], f[off]
		if b != 0 && b != 0xFF && b != k && b != ^k {
			f[off] = b ^ k
		}
	}
}

// rt950PadStock allunga un .btf del firmware originale fino a coprire la pagina
// 0x080F0000: in un .btf l'ultimo blocco da 1 KB è in chiaro e gli altri (dalla
// posizione 0x800) cifrati, quindi il vecchio ultimo blocco va cifrato e i
// blocchi aggiunti, tutti a FF, restano uguali (FF non si cifra). Un file che
// arriva già fin lì torna com'è.
func rt950PadStock(raw []byte) ([]byte, error) { return rt950PadStockTo(raw, rt950MarkerEnd) }

// rt950PadStockTo (4.65): come sopra, fino alla posizione end dell'immagine.
// Tornando da Hiram si arriva alla fine della zona che il suo firmware può
// occupare (0xFD000, il limite dei file .ffw: l'immagine di Hiram supera la
// pagina 0x080F0000), così del firmware di prima non resta niente.
func rt950PadStockTo(raw []byte, end int) ([]byte, error) {
	if end < rt950MarkerEnd || end > ffwBTFMax-rt950BtfBlock || end%rt950BtfBlock != 0 {
		return nil, errors.New("questo file del firmware originale ha una forma che il programma non conosce: non viene caricato")
	}
	want := end + rt950BtfBlock // nel file l'immagine comincia 0x400 più avanti (blocco della chiave)
	if len(raw) >= want {
		return raw, nil
	}
	if !rt950IsStockBtf(raw) {
		return nil, errors.New("questo file del firmware originale ha una forma che il programma non conosce: non viene caricato")
	}
	out := make([]byte, want)
	for i := range out {
		out[i] = 0xFF
	}
	copy(out, raw)
	// il vecchio ultimo blocco (intero o corto) era in chiaro: ora va cifrato
	rt950BtfXor(out, rt950KeyExpand(raw[rt950BtfKeyAt:rt950BtfKeyAt+16]), rt950BtfPlainEnd(len(raw)), len(raw))
	// controprova (4.67): in chiaro il file allungato è quello di prima seguito da soli FF
	a, b := rt950BtfPlain(raw), rt950BtfPlain(out)
	if !bytes.Equal(b[:len(a)], a) || bytes.Count(b[len(a):], []byte{0xFF}) != len(b)-len(a) {
		return nil, errors.New("questo file del firmware originale ha una forma che il programma non conosce: non viene caricato")
	}
	return out, nil
}

// apiFwCopyExport (4.66, richiesta di Daniele dopo le prove con la 4.65): un
// secondo esemplare della copia intera controllata, in una cartella scelta
// dall'utente (chiavetta, disco esterno…). La copia nella cartella delle copie
// resta dov'è ed è sempre quella che il programma usa per i passaggi fra
// firmware; l'esemplare esportato viene riletto e confrontato.
func (a *App) apiFwCopyExport(r *http.Request) (interface{}, error) {
	st := a.store.Get()
	c := st.RT950Copy
	if c == nil || c.Path == "" {
		return nil, errors.New("fai prima la copia intera della memoria")
	}
	img, err := os.ReadFile(c.Path)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	if sum := sha256.Sum256(img); hex.EncodeToString(sum[:]) != c.SHA {
		return nil, errors.New("il file della copia intera è cambiato dopo il controllo")
	}
	suggest := filepath.Base(c.Path)
	if st.LastDir != "" {
		suggest = filepath.Join(st.LastDir, suggest)
	}
	dst, err := a.dialog(true, "Esporta la copia di sicurezza", "Copia intera della RT-950 Pro (*.950spi, *.bin)|*.950spi;*.bin|Tutti i file|*.*",
		suggest, strings.TrimPrefix(filepath.Ext(c.Path), "."))
	if err != nil {
		return nil, err
	}
	if same, _ := filepath.Abs(dst); same == c.Path || backupInside(a.backupDir(), dst) {
		return nil, errors.New("scegli una cartella diversa da quella delle copie di sicurezza")
	}
	if err := os.WriteFile(dst, img, 0o644); err != nil {
		return nil, fmt.Errorf("impossibile salvare il file: %v", err)
	}
	if back, err := os.ReadFile(dst); err != nil || !bytes.Equal(back, img) {
		return nil, errors.New("il file esportato non è uguale all'originale: riprova in un'altra cartella")
	}
	return map[string]interface{}{"to": dst, "bytes": len(img)}, nil
}

// rt950BtfPlainEnd (4.67): fin dove un file .btf è cifrato. L'ultimo blocco da
// 1 KB resta in chiaro anche quando è corto: i file veri di Radtel (V0.27,
// V0.29, V0.30) non sono lunghi un numero intero di blocchi.
func rt950BtfPlainEnd(n int) int {
	if n <= rt950BtfEncFrom {
		return n
	}
	return (n - 1) / rt950BtfBlock * rt950BtfBlock
}

// rt950BtfPlain (4.67): una copia del file .btf tutta in chiaro, con la stessa
// disposizione del file (blocco della chiave compreso)
func rt950BtfPlain(raw []byte) []byte {
	out := append([]byte{}, raw...)
	if len(raw) < rt950BtfEncFrom {
		return out
	}
	rt950BtfXor(out, rt950KeyExpand(raw[rt950BtfKeyAt:rt950BtfKeyAt+16]), rt950BtfEncFrom, rt950BtfPlainEnd(len(raw)))
	return out
}

// rt950IsStockBtf (4.67): il file ha la forma di un firmware originale della RT-950 Pro
func rt950IsStockBtf(raw []byte) bool {
	return len(raw) >= rt950BtfEncFrom+2*rt950BtfBlock && len(raw) <= ffwBTFMax &&
		bytes.Equal(raw[0x3E0:0x3EC], []byte("RT-950      "))
}
