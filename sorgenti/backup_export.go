// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.62: esportazione di una copia di sicurezza (richiesta di Daniele del
// 09/12/2026, dopo la segnalazione di un utente). La cartella predefinita delle
// copie resta com'è; da qui l'utente sceglie una copia di quella cartella e ne
// salva un duplicato dove vuole. L'originale non viene mai toccato né spostato.

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// backupInside: p è un file dentro la cartella delle copie (anche in una sottocartella)?
func backupInside(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}

func (a *App) apiBackupExport(r *http.Request) (interface{}, error) {
	dir := a.backupDir()
	last := a.store.Get().LastDir // la scelta dentro «copie_radio» non deve diventare la cartella di lavoro
	restore := func() {
		st := a.store.Get()
		if st.LastDir != last {
			st.LastDir = last
			_ = a.store.SaveSettings(st)
		}
	}
	src, err := a.dialog(false, "Scegli la copia di sicurezza da esportare", "Tutti i file|*.*", dir+string(os.PathSeparator), "")
	restore()
	if err != nil {
		return nil, err
	}
	if !backupInside(dir, src) {
		return nil, errors.New("scegli un file della cartella delle copie di sicurezza")
	}
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() {
		return nil, errors.New("impossibile leggere il file scelto")
	}
	suggest := filepath.Base(src)
	if last != "" {
		suggest = filepath.Join(last, suggest)
	}
	dst, err := a.dialog(true, "Esporta la copia di sicurezza", "Tutti i file|*.*", suggest, strings.TrimPrefix(filepath.Ext(src), "."))
	if err != nil {
		return nil, err
	}
	if backupInside(dir, dst) {
		restore()
		return nil, errors.New("scegli una cartella diversa da quella delle copie di sicurezza")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, fmt.Errorf("impossibile leggere il file: %v", err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return nil, fmt.Errorf("impossibile salvare il file: %v", err)
	}
	// riletto e confrontato: una copia di sicurezza esportata male non serve a niente
	if back, err := os.ReadFile(dst); err != nil || string(back) != string(data) {
		return nil, errors.New("il file esportato non è uguale all'originale: riprova in un'altra cartella")
	}
	return map[string]interface{}{"from": src, "to": dst, "bytes": len(data)}, nil
}
