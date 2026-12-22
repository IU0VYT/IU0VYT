// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.73: impostazioni della scheda deltafw (UV-K1 / UV-K5 V3).
//
// deltafw nasce da F4HWN e via cavo ne conserva la memoria, ma alcune voci hanno
// cambiato posto o elenco di scelte. Qui si offrono solo le voci di F4HWN 4.x
// che nei sorgenti di deltafw (features/storage/storage.h: SettingsMain_t,
// SettingsExtra_t, FLockConfig_t) stanno nello stesso byte, negli stessi bit e
// con lo stesso significato, e che sono un numero, un interruttore o un testo:
// gli elenchi (tasti laterali, tempi, modi) restano fuori finché ogni scelta non
// è stata confrontata con quella di deltafw.

import "sync"

var deltaKeys = map[string]bool{
	"squelch": true, "backlight_min": true, "backlight_max": true, "vox": true, "button_beep": true,
	"key_lock": true, "ste": true, "s0_level": true, "s9_level": true, "int_350en": true,
	"dtmf_side_tone": true, "dtmf_separate_code": true, "dtmf_group_call_code": true,
	"dtmf_auto_reset_time": true, "dtmf_preload_time": true, "dtmf_first_code_persist_time": true,
	"dtmf_hash_persist_time": true, "dtmf_code_persist_time": true, "dtmf_code_interval_time": true,
	"dtmf_permit_remote_kill": true,
}

var (
	deltaSetOnce sync.Once
	deltaSetTab  *setTable
)

func deltaSettings() *setTable {
	deltaSetOnce.Do(func() {
		base := chirpSettings()["UVK5RadioEgzumerF4HWN"]
		if base == nil {
			return
		}
		t := &setTable{Class: "DeltaFW", Size: base.Size, Source: "sorgenti di deltafw e tabella di F4HWN 4.x (solo le voci uguali)"}
		for _, d := range base.Settings {
			if deltaKeys[d.Key] {
				t.Settings = append(t.Settings, d)
			}
		}
		deltaSetTab = t
	})
	return deltaSetTab
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool { return kind == deltaID && deltaSettings() != nil },
		get: func(kind string, img []byte) *setTable {
			t := deltaSettings()
			if t == nil {
				return nil
			}
			return fitSetTable(genByID[deltaID], t, img)
		},
	})
}
