// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.88: impostazioni generali della Retevis RT83 (scheda ANALISI_Retevis_RT83;
// finestra «impostazioni di base» del programma del costruttore). Solo le voci
// con un elenco che non dipende da altro:
//   69     bit 0 risparmio della batteria, bit 2 retroilluminazione, bit 3
//          blocco dei tasti, bit 4 lingua (0 cinese, 1 inglese); il bit 1 (GPS)
//          nel programma del costruttore è nascosto e qui non si tocca
//   70     ritardo del risparmio della batteria, da 10 a 60 s
//   13764  livello del VOX, 1-9
//   13765  livello dello squelch, 0-9
//   13766  tempo massimo di trasmissione: 0 spento, n = n × 30 s fino a 510 s
// Restano della radio: nome e ID DMR, password, guadagni del microfono, tasti,
// suoni, allarmi, «uomo a terra» e tutto il resto.
//
// Ogni voce cambia solo i suoi bit: il resto del byte resta com'è.

func rt83SetDefs() []rtvSet {
	delay := make([]byte, 51)
	for i := range delay {
		delay[i] = byte(10 + i)
	}
	return []rtvSet{
		{"squelch", "Livello dello squelch", 13765, 0xFF, rtvSeq(10), ijvNums(0, 10, 1, "")},
		{"voxlevel", "Livello del VOX", 13764, 0xFF, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, ijvNums(1, 9, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 13766, 0xFF, rtvSeq(18), append([]string{"Spento"}, ijvNums(30, 17, 30, " s")...)},
		{"save", "Risparmio della batteria", 69, 0x01, nil, nil},
		{"savedelay", "Ritardo del risparmio della batteria", 70, 0xFF, delay, ijvNums(10, 51, 1, " s")},
		{"backlight", "Retroilluminazione", 69, 0x04, nil, nil},
		{"keylock", "Blocco dei tasti", 69, 0x08, nil, nil},
		{"lang", "Lingua", 69, 0x10, []byte{0x00, 0x10}, []string{"Cinese", "Inglese"}},
	}
}

var rt83SetTable *setTable

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			m := genByID[kind]
			if m == nil {
				return false
			}
			_, ok := m.Fam.(rt83Fam)
			return ok
		},
		get: func(kind string, img []byte) *setTable {
			m := genByID[kind]
			if m == nil {
				return nil
			}
			if _, ok := m.Fam.(rt83Fam); !ok || len(img) != rt83Size {
				return nil
			}
			if _, _, read := rt83Range(img); !read {
				return nil // memoria di lavoro, mai letta da una radio
			}
			rtvSetMu.Lock()
			defer rtvSetMu.Unlock()
			if rt83SetTable == nil {
				rt83SetTable = rtvBuildTable(kind, rt83Size, "programma del costruttore "+m.Name, rt83SetDefs())
			}
			return rt83SetTable
		},
	})
}
