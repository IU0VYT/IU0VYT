// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Impostazioni dei modelli aggiunti nella 4.90 e della Retevis RB68 / RB668 (4.85),
// ricavate dai programmi dei costruttori. Fatti e controlli nelle schede
// ANALISI_Retevis_Radtel_native_2026-12-26.md e ANALISI_Retevis_PHOGR_2026-12-26.md.
//
// Famiglia dei programmi nativi della RT47 (RT46, RB68, KDC70, RT12, H300, A09): la
// funzione che riempie le caselle è la stessa in tutti (squelch 0-9; TOT spento, 30-300 s;
// VOX spento, 1-9; ritardo 0,5-3 s); le voci dei tasti e della guida vocale sono nel file
// delle lingue di ciascun programma. Si offrono solo le voci che la finestra del modello
// mostra. Nella RT12 la guida vocale ha «Chinese» due volte e resta fuori.
//
// Famiglia «PHOGR» (RB37, RB637, RB689, RT86S EU, RT86A EU, RT48H, RT648H): le posizioni
// sono quelle delle classi di CHIRP RB26, RB89, RT86S e RT86A, confrontate voce per voce
// con le funzioni di lettura e di scrittura di ogni programma. La C5B e la C65B hanno una
// disposizione propria; i loro tasti laterali restano fuori (il programma ha due voci
// con lo stesso nome, non distinguibili).

// ijv10: valori 0, 1, 2… n-1
func ijv10(n int) []byte {
	o := make([]byte, n)
	for i := range o {
		o[i] = byte(i)
	}
	return o
}

var (
	set490Squelch = rtvSet{"squelch", "Livello dello squelch", 0x3C1, 0xFF, ijv10(10), ijvNums(0, 10, 1, "")}
	set490TOT     = rtvSet{"tot", "Tempo massimo di trasmissione (TOT)", 0x3C3, 0xFF, ijv10(11), append([]string{"Spento"}, ijvNums(30, 10, 30, " s")...)}
	set490Vox     = rtvSet{"voxlevel", "Livello del VOX", 0x3C4, 0xFF, ijv10(10), append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)}
	set490VoxD    = rtvSet{"voxdelay", "Ritardo del VOX", 0x3C7, 0xFF, ijv10(6), rtvHalf(6)}
	set490VoxSw   = rtvSet{"voxsw", "VOX", 0x3C0, 0x01, nil, nil}
	set490Beep    = rtvSet{"beep", "Bip dei tasti", 0x3C0, 0x01, nil, nil}
	set490Save    = rtvSet{"save", "Risparmio della batteria", 0x3C0, 0x02, nil, nil}
	set490Scan    = rtvSet{"scanmode", "Modo di scansione", 0x3C0, 0x40, []byte{0x00, 0x40}, []string{"Portante (CO)", "A tempo"}}
	set490Voice   = rtvSet{"voice", "Guida vocale", 0x3C0, 0x0C, []byte{0x00, 0x04, 0x08}, []string{"Nessuna", "Cinese", "Inglese"}}
	set490Roger   = rtvSet{"roger", "Tono di fine trasmissione (roger beep)", 0x3CD, 0x01, nil, nil}
)

func set490Key(key, label string, off int, opts ...string) rtvSet {
	return rtvSet{key, label, off, 0xFF, ijv10(len(opts)), opts}
}

func init() {
	rb68k := []string{"Monitor finché tieni premuto", "VOX", "Torcia", "Allarme (SOS)", "Scansione"}
	rb68 := []rtvSet{set490Squelch, set490TOT, set490Scan, set490Voice, set490Vox, set490VoxD, set490Save, set490Beep,
		{"tone1750", "Tono 1750 Hz", 0x3CD, 0x02, nil, nil},
		set490Key("key1s", "Tasto laterale 1 (pressione breve)", 0x3C2, rb68k...),
		set490Key("key2s", "Tasto laterale 2 (pressione breve)", 0x3C5, rb68k...),
		set490Key("key1l", "Tasto laterale 1 (pressione lunga)", 0x3C8, rb68k...),
		set490Key("key2l", "Tasto laterale 2 (pressione lunga)", 0x3C9, rb68k...)}
	h300k := []string{"Spento", "Monitor finché tieni premuto", "Potenza alta / bassa", "Scansione", "Allarme di emergenza", "Allarme a distanza"}
	n1k := []string{"Spento", "Monitor", "Scansione", "VOX", "Cambio di potenza"}
	kdc := []rtvSet{set490Squelch, set490TOT, set490Scan, set490Voice, set490VoxSw, set490Vox, set490VoxD, set490Save,
		set490Key("key", "Tasto laterale", 0x3C2, "Spento", "Scansione", "Allarme di emergenza")}
	c5b := []rtvSet{
		{"squelch", "Livello dello squelch", 0x02E, 0x0F, ijv10(10), ijvNums(0, 10, 1, "")},
		{"tot", "Tempo massimo di trasmissione (TOT)", 0x02F, 0x3F, ijv10(41), append([]string{"Spento"}, ijvNums(15, 40, 15, " s")...)},
		{"voice", "Guida vocale", 0x02D, 0x02, []byte{0x00, 0x02}, []string{"Nessuna", "Inglese"}},
		{"warn", "Allarme", 0x06D, 0x03, ijv10(3), []string{"Spento", "Allarme locale", "Allarme a distanza"}},
		{"voxsw", "VOX", 0x03D, 0x01, nil, nil},
		{"voxlevel", "Livello del VOX", 0x03E, 0x0F, ijv10(10), append([]string{"Spento"}, ijvNums(1, 9, 1, "")...)},
		{"voxdelay", "Ritardo del VOX", 0x03F, 0x07, ijv10(6), rtvHalf(6)},
	}
	for id, d := range map[string][]rtvSet{
		"rt-rb68": rb68, "rt-rb668": rb68,
		"rt-rt46":   {set490Squelch, set490TOT, set490Scan, set490Voice, set490Vox, set490VoxD, set490Save, set490Beep, set490Roger},
		"rtl-kdc70": kdc,
		"rtl-rt12": {set490Squelch, set490TOT, set490Scan, set490VoxSw, set490Vox, set490VoxD, set490Save,
			set490Key("key", "Tasto laterale", 0x3C2, "Spento", "Scansione", "Blocco del canale")},
		"rtl-rt67": {set490Squelch, set490TOT, set490Scan, set490Voice, set490Vox, set490VoxD, set490Save, set490Beep, set490Roger,
			set490Key("key1", "Tasto laterale 1", 0x3C2, h300k...), set490Key("key2", "Tasto laterale 2", 0x3C5, h300k...)},
		"rtl-a09": {set490Squelch, set490TOT, set490Scan, set490Voice, set490Vox, set490VoxD, set490Save, set490Beep},
		"rtl-n1": {set490Squelch, set490TOT, set490Scan, set490Voice, set490Vox, set490VoxD, set490Save, set490Beep,
			set490Key("key1l", "Tasto laterale 1 (pressione lunga)", 0x3C2, n1k...), set490Key("key2l", "Tasto laterale 2 (pressione lunga)", 0x3C5, n1k...)},
		"rt-c5b": c5b, "rt-c65b": c5b,
	} {
		rtvSetDefs[id] = d
	}
	for id, p := range map[string]rtvPw{
		"rt-rb68": {0x3B0, 6, 'A', false, true}, "rt-rb668": {0x3B0, 6, 'A', false, true},
		"rt-rt46": {0x3B0, 6, 'A', false, false}, "rtl-kdc70": {0x3B0, 6, 'A', false, false},
		"rtl-rt12": {0x3B0, 6, 'A', false, false}, "rtl-rt67": {0x3B0, 6, 'A', false, false},
		"rtl-a09": {0x3B0, 6, 'A', false, false}, "rtl-n1": {0x3B0, 6, 'D', false, false},
	} {
		rtvPwDefs[id] = p
	}

	// gemelle delle classi di CHIRP
	key := func(o ...string) twinRepl { return twinRepl{0x0F, o} }
	eu := key("None", "Monitor", "Scan", "Warn", "Power Change", "VOX", "Channel Lock", "Zone Change") // i18n:no
	offTo := func(n int) []string { return append([]string{"OFF"}, strNums(1, n, 1, "")...) }
	lock := []rtvSet{
		{"scanmode", "Modo di scansione", 0x09F, 0x01, []byte{0x00, 0x01}, []string{"TO (a tempo)", "CO (a portante)"}},
		{"keylockmode", "Tipo di blocco dei tasti", 0x0AF, 0x01, []byte{0x00, 0x01}, []string{"Manuale", "Automatico"}},
	}
	rt48 := func(prog string) twinSet {
		return twinSet{class: "RT86ARadio", prog: prog, anyClass: true, extra: lock,
			drop:  []string{"rt86a_group.groupcall", "rt86a_group.reverttime", "rt86a_flags.pttrevert"},
			limit: map[string]int{"rt86a_pf.pf1_long": 7, "rt86a_group.pf2_long": 7}}
	}
	vox86s := map[string]int{"voxl": 0x31E, "voxd": 0x31F}
	for id, t := range map[string]twinSet{
		"rt-rb37":  {class: "RB26Radio", prog: "«RB37»", anyClass: true},
		"rt-rb637": {class: "RB26Radio", prog: "«RB637»", anyClass: true},
		"rt-rb689": {class: "RB89Radio", prog: "«RB689» (28/9/2022)", anyClass: true},
		// VOX della RT86S: per CHIRP livello e ritardo sono a 0x3E e 0x3F, ma i due programmi
		// del costruttore (A9295A e A9295B) li leggono e li scrivono a 0x31E e 0x31F, e
		// nell'immagine di prova di CHIRP, letta da una radio vera, lì c'è un ritardo di 1,5 s
		// mentre a 0x3E e 0x3F ci sono zeri. Stesso posto della RB89
		"rt-rt86s":    {class: "RT86SRadio", prog: "«RT86S(A9295A)» (21/5/2024)", own: true, anyClass: true, at: vox86s},
		"rt-rt86s-eu": {class: "RT86SRadio", prog: "«RT86S(A9295B)» (28/5/2024)", anyClass: true, at: vox86s, drop: []string{"weather", "wxchnumber"}, repl: map[string]twinRepl{"pf2": {0x1F, offTo(16)}}},
		"rt-rt86a-eu": {class: "RT86ARadio", prog: "«RT86A(EU)» (3/9/2024)", anyClass: true,
			repl: map[string]twinRepl{"rt86a_pf.pf1_short": eu, "rt86a_pf.pf1_long": eu, "rt86a_pf.pf2_short": eu, "rt86a_group.pf2_long": eu,
				"rt86a_group.groupcall": {0x1F, offTo(16)}, "rt86a_group.reverttime": {0x1F, offTo(20)}}},
		// 4.95: ripetitore RT97 a frequenze libere, stessa radio e stesso blocco della RT97S
		"rt-rt97":   {class: "RT97SRadio", prog: "«RT97» 1.5", anyClass: true},
		"rt-rt48h":  rt48("«RT48H»"),
		"rt-rt648h": rt48("«RT648H»"),
	} {
		twinSettings[id] = t
	}
	// 4.94: i sette modelli «PHOGR» di questa tabella ricavati dai programmi del costruttore
	// (quelli la cui scrittura conserva la password della radio: drv_rt493.go) la mostrano
	// fra le impostazioni, in sola lettura
	for _, id := range []string{"rt-rb37", "rt-rb637", "rt-rb689", "rt-rt86s-eu", "rt-rt86a-eu", "rt-rt48h", "rt-rt648h"} {
		t := twinSettings[id]
		t.pw = true
		twinSettings[id] = t
	}
}
