// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Impostazioni delle «gemelle» (4.42): radio che CHIRP non ha (NoChirp) ma che il
// programma del costruttore tratta con la stessa mappa della memoria di una radio di
// CHIRP (RClass). Fino alla 4.41 avevano solo i canali, perché la tabella di CHIRP
// vale per i modelli di CHIRP. Qui la tabella della classe di CHIRP si usa solo dopo
// averla confrontata, voce per voce, con il programma del costruttore del modello, e
// solo per le voci su cui i due sono d'accordo:
//
//   only   si tengono solo i gruppi di voci controllati sul programma;
//   drop   voci tolte: il programma non le ha o le scrive in modo diverso da CHIRP;
//   limit  scelte ridotte alle prime n: il programma ne ha meno di CHIRP.
//
// Baofeng UV-17R, UV-21R, UV-21L: il programma «T6UV Series EN CPS» dei tre pacchetti
// è, byte per byte, lo stesso file dei pacchetti di UV-17 Pro, UV-5RM, UV-5RH e
// K5 Plus, cioè delle radio per cui è nata la classe UV17Pro di CHIRP: tabella intera.
// La funzione Read del programma legge il blocco delle impostazioni (64 byte) alle
// stesse posizioni della struttura «settings» di CHIRP (squelch 0, risparmio 1, VOX 2,
// luce 3, doppio ascolto 4, TOT 5, beep 6, voce 7 e 8, … «hang-up» 0x39).
//
// Baofeng UV-25 Plus, UV-28 Pro, UV-29 Pro, UV-7B, AR-152 Pro: programma «BF-UVs CPS»
// (cinque versioni diverse). Il blocco delle impostazioni è letto e scritto alle
// stesse posizioni della classe UV17ProGPS in tutte e cinque, con tre differenze da
// CHIRP, uguali in tutte: il tasto laterale 2 (0x34) è scritto come numero d'ordine
// 0-3 e non con i codici dei tasti di CHIRP; il beep ha due scelte (spento, acceso) e
// non quattro; il ritardo dell'identificativo (0x0C) in lettura è ridotto a 0-6; il
// fuso orario del GPS non c'è. Quelle voci sono tolte o ridotte.
//   - UV-25 Plus e UV-28 Pro: il file del programma è lo stesso, byte per byte, di
//     quello della UV-32 e della UV-28 Plus (classi di CHIRP UV32 e UV28Plus, che
//     derivano da UV17ProGPS): restano anche VFO, DTMF e nomi dei banchi.
//   - UV-29 Pro, UV-7B e AR-152 Pro: le funzioni dei VFO e dei DTMF sono diverse da
//     quelle del programma della UV-32 (l'AR-152 Pro ha anche un blocco DTMF in più):
//     restano solo le voci del blocco delle impostazioni.
//
// Baofeng T22 (PMR446): il programma «Baofeng T22 CPS» legge e scrive il blocco a
// 0x100 alle posizioni della classe W31E di CHIRP (voce 0x12F, TOT 0x130, squelch
// 0x134, risparmio 0x135, beep 0x136, VOX 0x139, livello 0x13A, ritardo 0x13B, tasto
// 0x13E). Tolte «voice» (nel programma l'ordine è spento, inglese, cinese; in CHIRP
// spento, cinese, inglese) e «pf2key» (quattro scelte diverse dalle tre di CHIRP);
// il livello del VOX arriva a 5 e il ritardo ha sei valori (0,5-3 s).

import (
	"encoding/hex"
	"strings"
	"sync"
)

type twinSet struct {
	class string
	prog  string
	only  []string
	drop  []string
	limit map[string]int
	// 4.43: gemelle con una classe propria (RClass diversa) ma con il blocco delle
	// impostazioni allo stesso indirizzo di una classe di CHIRP
	anyClass bool
	within   [2]int   // se non zero: solo le voci con tutti i byte in [inizio, fine)
	size     int      // se non zero: lunghezza minima dell'immagine (al posto di quella di CHIRP)
	extra    []rtvSet // 4.90: voci che la classe di CHIRP non ha, ricavate dal programma
	pw       bool     // 4.94: in coda la password di programmazione dei «PHOGR», in sola lettura (settings494.go)
	// 4.90: voce di CHIRP → posizione giusta (il programma del costruttore e la memoria
	// di una radio vera dicono che quella di CHIRP è sbagliata). Vale anche per un modello
	// che CHIRP ha, purché own sia vero
	at   map[string]int
	own  bool
	repl map[string]twinRepl // scelte del programma del costruttore al posto di quelle di CHIRP
}

// twinRepl: le scelte di una voce come le ha il programma del costruttore (valori
// 0, 1, 2… nei bit della maschera)
type twinRepl struct {
	mask byte
	opts []string
}

var (
	twinUVsDrop  = []string{"settings.gpstimezone", "settings.key2short"}
	twinUVsLimit = map[string]int{"settings.beep": 2, "settings.pttdly": 7}
	twinT6       = twinSet{class: "UV17Pro", prog: "«T6UV Series EN CPS»"}
	twinUVs      = twinSet{class: "UV17ProGPS", prog: "«BF-UVs CPS»", drop: twinUVsDrop, limit: twinUVsLimit}
	twinUVsBase  = twinSet{class: "UV17ProGPS", prog: "«BF-UVs CPS»", only: []string{"settings."}, drop: twinUVsDrop, limit: twinUVsLimit}
)

// Radtel RT-400 e RT-330 (4.43): i programmi del costruttore («JJCC-7700 CPS» e «Radio
// CPS») leggono il blocco delle impostazioni a 0x9000 in tre righe di 16 byte
// (GetFunCfgImf_Part1 / 2 / 3) alle stesse posizioni della famiglia MML JC-8810 di
// CHIRP (classe RT470Radio): squelch 0, risparmio 1, VOX 2, luce 3, doppio ascolto 4,
// TOT 5, beep 6, voce 7 e 8, toni DTMF 9, scansione 0x0A, PTT-ID 0x0B e 0x0C, display
// 0x0D e 0x0E; blocco tasti 0x10, allarme 0x11 e 0x12, coda 0x14-0x16, fine
// trasmissione 0x17, radio FM 0x19, VFO / canali 0x1A, tastiera 0x1B, messaggio
// d'accensione 0x1C, tono 0x1E; ritardo del VOX 0x20, uscita dal menu 0x21.
// Differenze trovate confrontando voce per voce e scelta per scelta:
//   - TOT: nei due programmi le scelte sono spento, 30, 60 … 240 s (nove, a passi di
//     30 s); nella tabella di CHIRP sono sei con altri valori: si usano quelle dei
//     programmi;
//   - tasti laterali e superiore (0x2B-0x30): CHIRP usa codici non in fila, i
//     programmi elenchi diversi per modello (nella RT-400 0x2F è il tasto laterale 2
//     premuto a lungo, nella RT-330 il banco corrente; in CHIRP è «RX end tail»): tolti;
//   - RT-400: «QT save» ha l'ordine tutti, TX, RX (CHIRP: tutti, RX, TX);
//   - RT-330: non ha «QT save» né la trasmissione del doppio ascolto; la fine
//     trasmissione ha due scelte; l'identificativo ANI ha 20 valori invece di 60
//     (tolto); la prima scelta della luce è «OFF» (in CHIRP «On»).
//
// Le altre aree (VFO a 0x8000, DTMF a 0xA000, nomi ANI a 0xB000) non sono state
// confrontate e non si mostrano.
var (
	jcSetBlock = [2]int{0x9000, 0x9030}
	jcKeys     = []string{"skey2_sp", "skey2_lp", "skey3_sp", "skey3_lp", "topkey_sp", "rxendtail"}
	jcTOT      = []string{"Off", "30 seconds", "60 seconds", "90 seconds", "120 seconds", "150 seconds", "180 seconds", "210 seconds", "240 seconds"}
)

// 4.48: voci nascoste nelle finestre dei programmi di RT17, RT617, RT67 e RT667
var twin448Keys = []string{"sidekey2", "sidekey2S", "voiceprompt"}

var twinSettings = map[string]twinSet{
	"bf-uv17r": twinT6, "bf-uv21r": twinT6, "bf-uv21l": twinT6,
	"bf-uv25plus": twinUVs, "bf-uv28pro": twinUVs,
	"bf-uv29pro": twinUVsBase, "bf-uv7b": twinUVsBase, "bf-ar152pro": twinUVsBase,
	"rt-rt400": {class: "RT470Radio", prog: "«JJCC-7700 CPS» v1.0.8", anyClass: true, within: jcSetBlock, size: 0x9040,
		drop: jcKeys, repl: map[string]twinRepl{"tot": {0x0F, jcTOT}, "qtsave": {0x03, []string{"All", "TX", "RX"}}}},
	"rt-rt330": {class: "RT470Radio", prog: "«Radio CPS» v1.1.0 (RT-330)", anyClass: true, within: jcSetBlock, size: 0x9040,
		drop:  append([]string{"ani", "qtsave", "dualtx"}, jcKeys...),
		limit: map[string]int{"roger": 2},
		repl: map[string]twinRepl{"tot": {0x0F, jcTOT},
			"abr": {0x0F, []string{"Off", "5 seconds", "10 seconds", "15 seconds", "20 seconds", "30 seconds", "1 minute", "2 minutes", "3 minutes"}}}},
	// 4.48, gemelle Retevis ricavate dai programmi nativi del costruttore (drv_small.go):
	// il programma di RT17, RT617, RT67 e RT667 è lo stesso eseguibile di quello della RT47
	// (confronto byte per byte: cambiano solo le finestre), quello della RB635 è lo stesso
	// della RB19, quello della RT618 è lo stesso della RT18, sigla compresa. La memoria delle
	// impostazioni è quindi la stessa. Si tolgono le voci che la finestra della gemella
	// tiene nascoste: tasti laterali e guida vocale per le quattro gemelle della RT47; per
	// la RB635 l'interruttore del VOX (la finestra ha solo il livello, che ha già «Off»)
	// e il tasto laterale, che in CHIRP porta il nome di un tasto della RB19.
	"rt-rt17":  {class: "RT47Radio", prog: "«RT17» (Setup 1113)", anyClass: true, drop: twin448Keys},
	"rt-rt617": {class: "RT47Radio", prog: "«RT617» v1.39", anyClass: true, drop: twin448Keys},
	"rt-rt67":  {class: "RT47Radio", prog: "«RT67&667» v1.39", anyClass: true, drop: twin448Keys},
	"rt-rt667": {class: "RT47Radio", prog: "«RT67&667» v1.39", anyClass: true, drop: twin448Keys},
	"rt-rb635": {class: "RB19Radio", prog: "«RB635» v1.41", anyClass: true, drop: []string{"vox", "sidekey2"}},
	"rt-rt618": {class: "RT18Radio", prog: "«RT618» v1.39", anyClass: true},
	"bf-t22": {class: "W31E", prog: "«Baofeng T22 CPS» (PMR446)",
		only:  []string{"squelch", "tot", "vox", "voxgain", "voxdelay", "save", "beep"},
		limit: map[string]int{"voxgain": 6, "voxdelay": 6}},
	// 4.92, Radtel RT-10: il programma del costruttore «KD-C1» legge il blocco a 0x0100
	// alle posizioni della classe KDC1 di CHIRP (voce 0x12F: spento, cinese, inglese;
	// TOT 0x130: spento e 15-600 s; squelch 0x134: 0-9; risparmio 0x135; beep 0x136;
	// VOX 0x139; livello 0x13A: spento e 1-9; ritardo 0x13B: sei valori da 0,5 a 3 s;
	// tasto PF2 0x13E: scansione, allarme locale, allarme a distanza). I messaggi
	// incorporati della classe di CHIRP non si mostrano (non confrontati).
	"rtl-rt10": {class: "KDC1", prog: "«KD-C1» (Radtel RT-10)",
		only:  []string{"squelch", "tot", "voice", "pf2key", "vox", "voxgain", "voxdelay", "save", "beep"},
		limit: map[string]int{"voxgain": 10, "voxdelay": 6}},
	// 4.44, Radtel RT-69 GPS: la memoria è quella della Wouxun KG-UV8D Plus. Nel
	// programma del costruttore «RT-69 GPS» (889G.exe) le due griglie delle
	// impostazioni leggono e scrivono gli stessi indirizzi della classe
	// KGUV8DPlusRadio di CHIRP (griglia di sinistra: 0x818, 0x815, 0x856, 0x816,
	// 0x817, 0x821, 0x819-0x81D, 0x820, 0x838, 0x830, 0x831, 0x83B, 0x860, 0x81F,
	// 0x81E, 0x839, 0x83A, 0x83C, 0x82E; di destra: 0x855, 0x83D-0x83F, 0x846,
	// 0x847, 0x840, 0x864-0x867, 0x869, 0x800) e i titoli delle righe confermano il
	// significato. Si mostrano solo le voci di cui ho verificato anche le scelte: i
	// quindici interruttori (0 spento, 1 acceso) e gli elenchi che il programma
	// mostra con gli stessi valori di CHIRP. Differenze trovate: l'ascolto dei DTMF
	// ha un altro ordine (programma: spento, tastiera, identificativo, entrambi) e
	// l'impostazione del ponte a bande incrociate non è confrontabile: la prima ha le
	// scelte del programma, la seconda non si mostra. Tempi e livelli (TOT,
	// retroilluminazione, VOX, squilli, tempi DTMF e del ponte) non si mostrano
	// perché il numero di scelte del programma non è stato verificato.
	"rtl-rt69": {class: "KGUV8DPlusRadio", prog: "«RT-69 GPS» (889G)", anyClass: true, size: rt69Size,
		only: []string{"channel_menu", "voice", "power_save", "autolock", "keylock", "beep", "stopwatch", "ani_sw", "bcl_a", "bcl_b",
			"prich_sw", "rpt_spk", "rpt_ptt", "rpt_tone", "scan_det", "roger_beep", "ptt_id", "scan_rev", "alert", "language", "dtmf_st"},
		repl: map[string]twinRepl{"dtmf_st": {0x03, []string{"Off", "DT-ST", "ANI-ST", "DT-ANI"}}}},
}

// twinMatch: p è una chiave intera oppure, se finisce con «.» o «/», un prefisso
func twinMatch(key string, ps []string) bool {
	for _, p := range ps {
		if key == p || ((strings.HasSuffix(p, ".") || strings.HasSuffix(p, "/")) && strings.HasPrefix(key, p)) {
			return true
		}
	}
	return false
}

func twinTable(tw twinSet) *setTable {
	src := chirpSettings()[tw.class]
	if src == nil {
		return nil
	}
	// «CHIRP+»: l'interfaccia scrive che la tabella è di CHIRP, verificata sul programma
	t := &setTable{Class: src.Class, Size: src.Size, Source: "CHIRP+" + t17Src(tw.prog)}
	if tw.size > 0 {
		t.Size = tw.size
	}
	for _, d := range src.Settings {
		if len(tw.only) > 0 && !twinMatch(d.Key, tw.only) {
			continue
		}
		if twinMatch(d.Key, tw.drop) {
			continue
		}
		if tw.within != [2]int{} {
			offs, _, err := d.Enc.fields()
			in := err == nil && len(offs)+len(d.Enc.Offs) > 0
			for _, a := range append(offs, d.Enc.Offs...) {
				in = in && a >= tw.within[0] && a < tw.within[1]
			}
			if !in {
				continue
			}
		}
		if at, ok := tw.at[d.Key]; ok {
			_, masks, err := d.Enc.fields()
			if err != nil || len(masks) != 1 {
				panic("settings_twin: " + d.Key)
			}
			e := *d.Enc
			e.Fields = [][2]interface{}{{float64(at), hex.EncodeToString([]byte(masks[0]))}}
			d.Enc = &e
		}
		if r, ok := tw.repl[d.Key]; ok {
			offs, _, err := d.Enc.fields()
			if err != nil || len(offs) != 1 || d.Type != "list" {
				panic("settings_twin: " + d.Key)
			}
			sh := 0
			for r.mask>>sh&1 == 0 {
				sh++
			}
			e := &setEnc{Kind: "table", Fields: [][2]interface{}{{float64(offs[0]), hex.EncodeToString([]byte{r.mask})}}}
			for i := range r.opts {
				v := hex.EncodeToString([]byte{byte(i<<sh) & r.mask})
				e.Table = append(e.Table, &v)
			}
			d.Enc, d.Options = e, append([]string(nil), r.opts...)
		}
		if n, ok := tw.limit[d.Key]; ok && d.Type == "list" && d.Enc != nil && n < len(d.Options) {
			e := *d.Enc
			e.Table = e.Table[:n:n]
			d.Enc = &e
			d.Options = d.Options[:n:n]
		}
		t.Settings = append(t.Settings, d)
	}
	if len(tw.extra) > 0 {
		t.Settings = append(t.Settings, rtvBuildTable(tw.class, t.Size, "", tw.extra).Settings...)
	}
	if tw.pw {
		t.Settings = append(t.Settings, phogrPwDef())
	}
	return t
}

var (
	twinOnce   sync.Once
	twinTables map[string]*setTable
)

// twinTablesMap: le tabelle si preparano alla prima richiesta (serve la tabella di
// CHIRP, che si legge una volta sola)
func twinTablesMap() map[string]*setTable {
	twinOnce.Do(func() {
		twinTables = map[string]*setTable{}
		byDef := map[string]*setTable{}
		for id, tw := range twinSettings {
			m := genByID[id]
			if m == nil || !m.NoChirp && !tw.own || (m.RClass != tw.class && !tw.anyClass) {
				continue // la gemella deve dichiarare la stessa classe di CHIRP
			}
			k := id
			if !tw.anyClass {
				k = tw.class + "|" + strings.Join(tw.only, ",") + "|" + strings.Join(tw.drop, ",") + "|" + tw.prog
			}
			if byDef[k] == nil {
				byDef[k] = twinTable(tw)
			}
			if byDef[k] != nil {
				twinTables[id] = byDef[k]
			}
		}
	})
	return twinTables
}

func init() {
	settingsProviders = append(settingsProviders, settingsProvider{
		has: func(kind string) bool {
			if _, ok := twinSettings[kind]; !ok {
				return false
			}
			return twinTablesMap()[kind] != nil
		},
		get: func(kind string, img []byte) *setTable {
			if _, ok := twinSettings[kind]; !ok {
				return nil
			}
			t := twinTablesMap()[kind]
			if t == nil {
				return nil
			}
			// 4.43: l'immagine letta dal driver è più corta di quella di CHIRP (vedi fitSetTable)
			return fitSetTable(genByID[kind], t, img)
		},
	})
}
