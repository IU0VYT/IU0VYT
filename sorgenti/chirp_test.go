//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Confronto dei driver delle radio con CHIRP (vedi verifica/chirp/chirpref.py).
// Si eseguono solo se CHIRP_DIR indica una copia dei sorgenti di CHIRP:
//   CHIRP_DIR=/percorso/chirp go test -mod=vendor -run TestChirp -v .
// Per ogni modello:
//   - mappa: la posizione di ogni campo descritto qui è la stessa di CHIRP;
//   - lettura: i canali letti da un'immagine sono gli stessi che legge CHIRP;
//   - scrittura: la stessa serie di modifiche (canali nuovi, modificati,
//     cancellati, con toni CTCSS/DCS di ogni tipo, potenze, banda stretta,
//     scansione, nomi, TX disabilitato, split) produce un'immagine identica
//     byte per byte a quella prodotta da CHIRP.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func chirpDir(t *testing.T) string {
	d := os.Getenv("CHIRP_DIR")
	if d == "" {
		t.Skip("CHIRP_DIR non impostata")
	}
	return d
}

func chirpRef(t *testing.T, args ...string) []byte {
	t.Helper()
	d := chirpDir(t)
	script, _ := filepath.Abs("verifica/chirp/chirpref.py")
	cmd := exec.Command("python3", append([]string{"-I", script}, args...)...)
	cmd.Env = append(os.Environ(), "CHIRP_DIR="+d)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("chirpref %v: %v\n%s\n%s", args, err, out, stderr.String())
	}
	return out
}

// immagine di prova per il modello: quella di CHIRP del modello, o della famiglia
var chirpTestImage = map[string]string{
	// 4.10: Feidaxin senza immagine propria in CHIRP: immagine di un modello della
	// stessa famiglia (fd268.py, stessa memoria)
	"fdx-288a": "Feidaxin_FD-288B.img", "fdx-150a": "Feidaxin_FD-268A.img", "fdx-160a": "Feidaxin_FD-268A.img",
	"fdx-450a": "Feidaxin_FD-268B.img", "fdx-460a": "Feidaxin_FD-268B.img", "fdx-460uh": "Feidaxin_FD-268B.img",
	"rt-h777v4": "Retevis_H777_V4.img", // 4.8: variante V4 (nome del file con la variante)
	"bf-v8a":    "Radtel_T18.img",
	"bf-g11s":   "Retevis_RB27.img",
	// stessa memoria e stesso protocollo della versione FRS
	"rt-h777h-pmr": "Retevis_H777H_FRS.img",
	// stessa radio della Retevis RT22 con un altro marchio (classi di CHIRP senza immagine)
	"wln-kdc1":   "Retevis_RT22.img",
	"zt-ztx6":    "Retevis_RT22.img",
	"lt-lt316":   "Retevis_RT22.img",
	"tid-tdm8":   "Retevis_RT22.img",
	"td-h6":      "Radioddity_GA-510.img",
	"rt-rt6":     "Baofeng_UV-82WP.img",
	"in-kt980hp": "Baofeng_BF-F8HP.img",
	"qs-uvk5":    "Quansheng_UV-K5.img",
	"mt-tk6":     "Quansheng_UV-K5.img",
	"qs-uvk1":    "Quansheng_UV-K5.img",
	// TIDRADIO TD-H8 terza generazione e TD-H3: stessa memoria della versione con immagine
	"td-tdh8g3":     "TIDRADIO_TD-H8-HAM_G3.img",
	"td-tdh8g3ham":  "TIDRADIO_TD-H8-HAM_G3.img",
	"td-tdh8g3gmrs": "TIDRADIO_TD-H8-HAM_G3.img",
	"td-tdh3ham":    "TIDRADIO_TD-H3.img",
	"td-tdh3gmrs":   "TIDRADIO_TD-H3.img",
	// 4.2: TYT TH-UV98 e Retevis RT85, stessa memoria della TH-UV88
	"tyt-thuv98": "TYT_TH-UV88.img",
	"rt-rt85":    "TYT_TH-UV88.img",
	// 4.2: famiglia Radtel RT-490, stessa radio con altri marchi
	"jjcc-jc8629": "Radtel_RT-490.img",
	"soc-jc8629":  "Radtel_RT-490.img",
	"soc-fb8629":  "Radtel_RT-490.img",
	"jp-8800plus": "Radtel_RT-490.img",
	"bor-8rs":     "Radtel_RT-490.img",
	"ab-ar869":    "Radtel_RT-490.img",
	"hg-hg590":    "Radtel_RT-490.img",
	// 4.2: Retevis RT21V, stessa memoria della RT21
	"rt-rt21v": "Retevis_RT21.img",
	// 4.6: radio con la memoria della SenhaiX 8800 senza un'immagine propria
	"cg-xtr5":  "SenhaiX_8800.img",
	"as-ac580": "SenhaiX_8800.img",
	"td-uv68":  "TIDRADIO_TD-H8.img",
	// 4.7
	"rd-ga510v2": "Radioddity_GA-510_V2.img",
	// 4.9: UV-K5 con firmware liberi (F4HWN: memoria dell'egzumer)
	"qs-uvk5-egz":      "Quansheng_UV-K5_egzumer.img",
	"qs-uvk5-nunu":     "Quansheng_UV-K5_egzumer.img", // 4.16: stessa memoria
	"qs-uvk5-f4hwn":    "Quansheng_UV-K5_egzumer.img",
	"qs-uvk5-losehu":   "Quansheng_UV-K5_losehu.img",
	"qs-uvk5-osfw":     "Quansheng_UV-K5.img",
	"mtc-uv5r3":        "BTECH_UV-5X3.img",
	"tdr-tdm11-16v095": "TIDRADIO_TD-M11_16_PMR.img",
	"tdr-tdm11-16":     "TIDRADIO_TD-M11_16_PMR.img", // 4.41
	"tdr-tdm11-22":     "TIDRADIO_TD-M11_22_FRS.img",
	// 4.50: famiglia AnyTone AT-778UV (i modelli con il VOX hanno i nomi di 6 caratteri)
	"yed-ycm04vus": "AnyTone_778UV.img", "at-778uvvox": "AnyTone_778UV.img", "rt-rt95vox": "Retevis_RT95.img", "crt-micronuvv2": "CRT_Micron_UV.img",
	// 4.50: veicolari di btech.py senza un'immagine propria (stessa memoria)
	"bt-uv2501": "BTECH_UV-5001.img", "qyt-ktuv980": "WACCOM_MINI-8900.img", "qyt-kt8900": "WACCOM_MINI-8900.img",
	"luiton-lt588uv": "WACCOM_MINI-8900.img", "qyt-kt8900r": "BTECH_UV-2501+220.img",
	"qyt-kt5800": "QYT_KT8900D.img", "qyt-kt980plus": "QYT_KT8900D.img", "rdty-db25g": "QYT_KT8900D.img",
	"bt-gmrsv1": "BTECH_GMRS-V1.img",
	"bt-gmrsv2": "BTECH_GMRS-V2.img",
	"bt-mursv1": "BTECH_MURS-V1.img",
	"bt-mursv2": "BTECH_MURS-V2.img",
	// 4.15: immagini con la variante nel nome
	"ys-ftm3200d": "Yaesu_FTM-3200D_R.img", "ys-ftm7250d": "Yaesu_FTM-7250D_R.img", // 4.54
	"ys-ft1d": "Yaesu_FT-1D_R.img", "ys-ft2d": "Yaesu_FT2D_R.img", "ys-ft2dv2": "Yaesu_FT2D_R.img",
	"ys-ft3d": "Yaesu_FT3D_R.img", "ys-ft5d": "Yaesu_FT5D_R.img",
	"kw-thd74": "Kenwood_TH-D74_clone_mode.img", "kw-thd72": "Kenwood_TH-D72_clone_mode.img",
}

// 4.9: metadati cambiati nell'immagine di prova (il driver di CHIRP la carica
// solo con la versione del firmware giusta)
var chirpImageMeta = map[string]map[string]interface{}{
	"qs-uvk5-osfw":     {"uvk5_firmware": "OSFW-bd90ca3", "variant": "OSFW"},
	"tdr-tdm11-16v095": {"rclass": "TDM11_16_1", "variant": "16 PMR v0.9.5"},
	"bj-uv55":          {},
	// 4.14: Yaesu FT-65/FT-25 con sottotipo 3 (scostamento in unità da 25 kHz)
	"ys-ft65r-s3": {"ft4_subtype": 3}, "ys-ft65e-s3": {"ft4_subtype": 3}, "ys-ft25r-s3": {"ft4_subtype": 3},
	"at-obltr8r": {},
}

// 4.9: classi di driver esterni a CHIRP (vedi verifica/chirp/chirpextra.py):
// le prove si fanno solo se CHIRP_EXTRA indica il file del driver
var chirpExtraClass = map[string]string{
	"UVK5RadioEgzumerF4HWN":    "driver F4HWN di armel (uvk5_egzumer_f4hwn_ver_4_3_0.py)",
	"RuyageUV58PlusRadioM7OCM": "driver di M7OCM per la RT-890 (chirp-next-radtel-rt-890-m7ocm.py)",
	// 4.15: driver pubblicato da F4HWN con il firmware «Fusion» (suffisso «Fusion»)
	"UVK5RadioEgzumerFusion": "driver F4HWN Fusion (f4hwn.fusion.chirp.v5.9.0.py:Fusion)",
	// 4.16: driver per CHIRP pubblicato da kamilsss655 (uvk5_egzumer_115200_baud.py, suffisso «Nunu»)
	"UVK5RadioEgzumerNunu": "driver di kamilsss655 (uvk5_egzumer_115200_baud.py:Nunu)",
	// 4.16: driver per CHIRP pubblicato con il firmware UV-KX di joaquim.org
	"UVKxRadio": "driver di joaquim.org (CHIRP_uvkx.py)",
}

func chirpImageFor(t *testing.T, m *genModel) string {
	d := chirpDir(t)
	if what, ok := chirpExtraClass[m.RClass]; ok && os.Getenv("CHIRP_EXTRA") == "" {
		t.Skipf("%s: serve il %s (variabile CHIRP_EXTRA)", m.Name, what)
	}
	cands := []string{chirpTestImage[m.ID], strings.ReplaceAll(m.Vendor+"_"+m.Model, " ", "_") + ".img"}
	// 4.9: immagini di prova dei driver esterni (nella cartella del driver)
	if name, ok := chirpExtraImage[m.ID]; ok {
		for _, it := range strings.Split(os.Getenv("CHIRP_EXTRA"), ";") {
			path, _, _ := strings.Cut(it, ":")
			if q := filepath.Join(filepath.Dir(path), name); path != "" {
				if _, err := os.Stat(q); err == nil {
					return q
				}
			}
		}
	}
	if f, ok := chirpFamilyImage[fmt.Sprintf("%T", m.Fam)]; ok {
		cands = append(cands, f)
	}
	for _, c := range cands {
		if c == "" {
			continue
		}
		p := filepath.Join(d, "tests", "images", c)
		if _, err := os.Stat(p); err == nil {
			if patch, ok := chirpImagePatch[m.ID]; ok {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				mem, old := splitImg(b)
				mem = append([]byte{}, mem...)
				patch(mem)
				q := filepath.Join(t.TempDir(), m.ID+".img")
				if err := os.WriteFile(q, makeImg(m, mem, old), 0o644); err != nil {
					t.Fatal(err)
				}
				return q
			}
			// 4.72: immagine di CHIRP allungata (BJ-8300 con TEMPRA: alla memoria
			// della BJ-7800 si aggiunge la parte dei banchi)
			if grow, ok := chirpImageGrow[m.ID]; ok {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				mem, old := splitImg(b)
				q := filepath.Join(t.TempDir(), m.ID+".img")
				if err := os.WriteFile(q, makeImg(m, grow(append([]byte{}, mem...)), old), 0o644); err != nil {
					t.Fatal(err)
				}
				return q
			}
			if meta, ok := chirpImageMeta[m.ID]; ok {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				mem, old := splitImg(b)
				for k, v := range meta {
					old[k] = v
				}
				q := filepath.Join(t.TempDir(), m.ID+".img")
				if err := os.WriteFile(q, makeImg(m, mem, old), 0o644); err != nil {
					t.Fatal(err)
				}
				return q
			}
			return p
		}
	}
	// 4.9: modelli senza un'immagine di prova in CHIRP: memoria vuota (FF) della
	// dimensione della radio, con i metadati; le prove di scrittura la riempiono
	// con le stesse modifiche qui e con CHIRP
	if n, ok := chirpBlankImage[m.ID]; ok {
		q := filepath.Join(t.TempDir(), m.ID+".img")
		fill := byte(0xFF)
		if b, ok := chirpBlankFill[m.ID]; ok {
			fill = b
		}
		blank := bytes.Repeat([]byte{fill}, n)
		if patch, ok := chirpImagePatch[m.ID]; ok {
			patch(blank) // 4.16: canali di partenza scritti qui (confronto di lettura e di modifica)
		}
		if err := os.WriteFile(q, makeImg(m, blank, map[string]interface{}{}), 0o644); err != nil {
			t.Fatal(err)
		}
		return q
	}
	t.Skipf("nessuna immagine di prova per %s", m.Name)
	return ""
}

// chirpImageGrow (4.72): come chirpImagePatch, ma la memoria può cambiare lunghezza
var chirpImageGrow = map[string]func([]byte) []byte{}

// chirpImagePatch (4.9): immagini di prova di CHIRP da ritoccare prima delle
// prove (Retevis HA1G: firmware 1.1.11.1, che CHIRP rifiuta via cavo; qui 1.1.12.0)
var chirpImagePatch = map[string]func([]byte){
	"rt-ha1g": func(b []byte) { copy(b[82+2:], []byte{1, 1, 12, 0}) },
	// 4.102: BJ-UV55, non ha un'immagine di prova in CHIRP: si parte da quella della UV-5R (stessa
	// famiglia), con limiti di banda (136-174 e 400-480 MHz) e frequenza della radio FM (96,0 MHz)
	// validi per la mappa della BJ-UV55, altrimenti CHIRP non riesce a mostrarne le impostazioni
	"bj-uv55": func(b []byte) {
		copy(b[0x1908:], []byte{1, 0x01, 0x36, 0x01, 0x74})
		copy(b[0x1918:], []byte{1, 0x04, 0x00, 0x04, 0x80})
		b[0x0F57] = 90
	},
	// 4.15: l'immagine di prova della FT5D viene da un file ADMS e non comincia con
	// la sigla che la radio manda via cavo; quella della FT2D serve anche per la
	// seconda serie
	"ys-ft5d":   func(b []byte) { copy(b, "AH82M") },
	"ys-ft2dv2": func(b []byte) { copy(b, "AH60G") },
	// 4.16: UV-KX, memoria di partenza con alcuni canali (larghezza di banda,
	// squelch, modulazione e guadagno diversi dal canale nuovo)
	"qs-uvk5-uvkx": func(b []byte) {
		m := genByID["qs-uvk5-uvkx"]
		f := m.Fam.(uvkxFam)
		cs := []*Chan{
			{Rx: 145600000, Tx: 145000000, TxTone: "88.5", Name: "R0", Scan: true},
			{Rx: 433500000, Tx: 433500000, TxTone: "D754I", RxTone: "D023N", Name: "DCS", Power: 2, Scan: true},
			{Rx: 118100000, Tx: 118100000, TxOff: true, Name: "TWR", Power: 1, Scan: true},
			{Rx: 145500000, Tx: 435500000, RxTone: "123.0", TxTone: "123.0", Name: "SPLIT", Scan: true},
			{Rx: 446006250, Tx: 446006250, Name: "PMR 1", Power: 2, Scan: true},
			{Rx: 431000000, Tx: 438600000, TxTone: "D023N", Name: "UP", Scan: true},
		}
		for i, c := range cs {
			if err := f.Set(m, b, i*3, c); err != nil {
				panic(err)
			}
			a := f.at(i * 3)
			b[a+24] = b[a+24]&0xF0 | byte(i+1)    // squelch
			b[a+25] = byte(i+2)<<4 | b[a+25]&0x0F // larghezza di banda
			b[a+26] |= byte(i) & 0x0F             // STE, compander
			b[a+27] = byte(i) * 0x11
			b[a+28] = byte(18-i) << 2 // guadagno
		}
	},
}

// chirpExtraImage (4.9): immagini di prova che accompagnano i driver esterni
var chirpExtraImage = map[string]string{
	"rtl-rt890-m7ocm": "EXAMPLE-CHIRP-NEXT.img",
}

// chirpBlankImage (4.9): dimensione della memoria dei modelli senza immagine di prova
var chirpBlankImage = map[string]int{
	"rt-rt76p": 0x2000,
	// 4.15: F4HWN Fusion (il driver non ha un'immagine di prova)
	"qs-uvk1-f4hwn5": uvk5f5MemSize,
	// 4.16: UV-KX (memoria a zero: per il driver un canale è vuoto con la frequenza 0)
	"qs-uvk5-uvkx": uvk5MemSize,
}

// chirpBlankFill (4.16): byte di riempimento della memoria vuota (0xFF se assente)
var chirpBlankFill = map[string]byte{"qs-uvk5-uvkx": 0}

// immagine di riferimento per i modelli della famiglia senza un'immagine propria
var chirpFamilyImage = map[string]string{
	"main.uv5rFam":  "Baofeng_UV-5R.img",
	"main.uv17Fam":  "Baofeng_UV-17Pro.img",
	"main.bfcFam":   "Baofeng_UV-9G.img",
	"main.h777Fam":  "Baofeng_BF-888.img",
	"main.uv17lFam": "Baofeng_UV-17.img",
	"main.gm30Fam":  "Radioddity_GM-30.img",
}

type chirpChan struct {
	Rx     int64  `json:"rx"`
	Tx     int64  `json:"tx"`
	TxOff  bool   `json:"txOff"`
	TxTone string `json:"txTone"`
	RxTone string `json:"rxTone"`
	Power  int    `json:"power"`
	Mode   string `json:"mode"`
	Skip   string `json:"skip"` // 4.15: salto di scansione come lo dà CHIRP ("", "S", "P")
	Scan   bool   `json:"scan"`
	Name   string `json:"name"`
	Dup    string `json:"dup,omitempty"`
}

func loadImg(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	mem, _ := splitImg(b)
	return mem
}

// chirpPowerOf (4.9): indice della potenza in CHIRP per il canale i (radio
// con più livelli di quelli del programma: F4HWN)
func chirpPowerOf(m *genModel, img []byte, i int, sem int) int {
	if h, ok := m.Fam.(interface {
		chirpPower(*genModel, []byte, int, int) int
	}); ok {
		return h.chirpPower(m, img, i, sem)
	}
	return m.powerIndex(sem)
}

func cmpChan(m *genModel, n int, g *Chan, c *chirpChan) string {
	return cmpChanP(m, n, g, c, -1)
}

// cmpChanP: come cmpChan, con l'indice della potenza in CHIRP già calcolato (pi >= 0)
func cmpChanP(m *genModel, n int, g *Chan, c *chirpChan, pi int) string {
	if (g == nil) != (c == nil) {
		return fmt.Sprintf("canale %d: vuoto qui=%v CHIRP=%v (%+v / %+v)", n, g == nil, c == nil, g, c)
	}
	if g == nil {
		return ""
	}
	// 4.14: differenze volute e documentate rispetto a CHIRP (es. Yaesu FT-4X/FT-65:
	// il simplex che CHIRP mostra come trasmissione disabilitata)
	if fx, ok := m.Fam.(interface {
		chirpRefFix(*genModel, *Chan, *chirpChan)
	}); ok {
		cc := *c
		c = &cc
		fx.chirpRefFix(m, g, c)
	}
	var diffs []string
	if g.Rx != c.Rx {
		diffs = append(diffs, fmt.Sprintf("rx %d/%d", g.Rx, c.Rx))
	}
	if g.TxOff != c.TxOff {
		diffs = append(diffs, fmt.Sprintf("txoff %v/%v", g.TxOff, c.TxOff))
	}
	if !c.TxOff && g.Tx != c.Tx {
		diffs = append(diffs, fmt.Sprintf("tx %d/%d", g.Tx, c.Tx))
	}
	if g.TxTone != c.TxTone || g.RxTone != c.RxTone {
		diffs = append(diffs, fmt.Sprintf("toni %q,%q / %q,%q", g.TxTone, g.RxTone, c.TxTone, c.RxTone))
	}
	if pi < 0 && g != nil {
		pi = m.powerIndex(g.Power)
	}
	if c.Power >= 0 && pi != c.Power {
		diffs = append(diffs, fmt.Sprintf("potenza %d/%d", pi, c.Power))
	}
	if c.Mode == "FM" || c.Mode == "NFM" {
		if g.Narrow != (c.Mode == "NFM") {
			diffs = append(diffs, fmt.Sprintf("banda %v/%s", g.Narrow, c.Mode))
		}
	}
	if m.HasScan && g.Scan != c.Scan {
		diffs = append(diffs, fmt.Sprintf("scan %v/%v", g.Scan, c.Scan))
	}
	if g.Name != c.Name {
		diffs = append(diffs, fmt.Sprintf("nome %q/%q", g.Name, c.Name))
	}
	if len(diffs) > 0 {
		return fmt.Sprintf("canale %d: %s", n, strings.Join(diffs, ", "))
	}
	return ""
}

func chirpDecode(t *testing.T, m *genModel, img string) []*chirpChan {
	var res []*chirpChan
	if err := json.Unmarshal(chirpRef(t, "decode", m.RClass, img), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestChirpDecode(t *testing.T) {
	chirpDir(t)
	for _, m := range genModels {
		if m.NoChirp {
			continue
		}
		m := m
		t.Run(m.ID, func(t *testing.T) {
			p := chirpImageFor(t, m)
			img := loadImg(t, p)
			ref := chirpDecode(t, m, p)
			if len(ref) != m.Slots {
				t.Fatalf("CHIRP ha %d canali, qui %d", len(ref), m.Slots)
			}
			bad := 0
			used := 0
			for i := 0; i < m.Slots; i++ {
				g := genGet(m, img, i)
				if g != nil {
					used++
				}
				pi := -1
				if g != nil {
					pi = chirpPowerOf(m, img, i, g.Power)
				}
				if d := cmpChanP(m, i+m.First, g, ref[i], pi); d != "" {
					bad++
					if bad < 15 {
						t.Error(d)
					}
				}
			}
			t.Logf("%s: %d canali letti, %d differenze", filepath.Base(p), used, bad)
		})
	}
}

// serie di modifiche di prova per un modello
func chirpEdits(m *genModel, img []byte) []struct {
	N    int
	Chan *Chan
} {
	bands := m.Bands
	if b, ok := m.Fam.(interface {
		Bands(*genModel, []byte) []band
	}); ok {
		bands = b.Bands(m, img)
	}
	// una frequenza nella prima gamma "radioamatoriale" disponibile
	pick := func(pref []int64) int64 {
		for _, f := range pref {
			for _, b := range bands {
				if f >= b.Lo && f <= b.Hi {
					return f
				}
			}
		}
		return bands[0].Lo + 1000000
	}
	vhf := pick([]int64{145600000, 146520000, 155000000, 162400000})
	uhf := pick([]int64{430700000, 433500000, 446006250, 462562500, 145750000})
	// 4.9: radio senza DCS (TDXone TD-Q8A): codici di comodo, le modifiche con
	// il DCS si tolgono più sotto
	dcsCodes := m.DCS
	if len(dcsCodes) == 0 {
		dcsCodes = []int{23}
	}
	dcs1 := fmt.Sprintf("D%03d", dcsCodes[0])
	dcs2 := fmt.Sprintf("D%03d", dcsCodes[len(dcsCodes)/2])
	np := len(m.Powers)
	pw := func(k int) int { return m.Powers[k%np].Sem }
	name := func(s string) string { return m.cleanName(s) }
	locked := func(i int) bool {
		if lk, ok := m.Fam.(interface{ lockedSlot(*genModel, int) bool }); ok && lk.lockedSlot(m, i) {
			return true
		}
		lk, ok := m.Fam.(interface {
			lockedSlotImg(*genModel, []byte, int) bool
		})
		return ok && lk.lockedSlotImg(m, img, i)
	}
	var free, used []int
	for i := 0; i < m.Slots; i++ {
		if locked(i) {
			continue
		}
		if m.Fam.Get(m, img, i) == nil {
			free = append(free, i)
		} else {
			used = append(used, i)
		}
	}
	if len(free)+len(used) == 0 {
		return chirpFixedEdits(m, img, dcs1, dcs2)
	}
	chs := []*Chan{
		{Rx: vhf, Tx: vhf, Power: pw(0), Scan: true, Name: name("SIMPLEX")},
		{Rx: vhf, Tx: vhf - 600000, TxTone: "88.5", Power: pw(1), Scan: true, Name: name("RPT TONE")},
		{Rx: uhf, Tx: uhf + 5000000, TxTone: "123.0", RxTone: "123.0", Power: pw(2), Narrow: m.Narrow, Scan: false, Name: name("TSQL")},
		{Rx: uhf, Tx: uhf, TxTone: dcs1 + "N", RxTone: dcs1 + "N", Power: pw(0), Scan: true, Name: name("DCS NN")},
		{Rx: vhf, Tx: vhf, TxTone: dcs2 + "I", RxTone: dcs2 + "N", Power: pw(1), Scan: true, Name: name("DCS IN")},
		{Rx: vhf, Tx: vhf, TxTone: "100.0", RxTone: dcs1 + "I", Power: pw(0), Scan: true, Name: name("T-D")},
		{Rx: uhf, Tx: uhf, TxTone: dcs2 + "N", RxTone: "67.0", Power: pw(0), Scan: true, Name: name("D-T")},
		{Rx: vhf, Tx: vhf, RxTone: "254.1", Power: pw(0), Scan: true, Name: name("RXONLY")},
		{Rx: uhf, Tx: uhf, RxTone: dcs2 + "I", Power: pw(2), Scan: true, Name: ""},
		{Rx: vhf, Tx: vhf, TxTone: "77.0", RxTone: "203.5", Power: pw(0), Narrow: m.Narrow, Scan: true, Name: name("XTONE")},
		{Rx: vhf, Tx: vhf, TxOff: true, Power: pw(0), Scan: true, Name: name("NOTX")},
		{Rx: vhf, Tx: uhf, Power: pw(0), Scan: true, Name: name("SPLIT")},
		{Rx: uhf, Tx: uhf, Power: pw(np - 1), Narrow: m.Narrow, Scan: false, Name: name("ABCDEFGHIJKLMNOPQRST")},
		{Rx: vhf + 12500, Tx: vhf + 12500, Power: pw(0), Scan: true, Name: name("a-b.c/1")},
	}
	if cb, ok := m.Fam.(interface{ crossband() bool }); ok && cb.crossband() {
		// spostamento oltre 70 MHz: per CHIRP è «split», che questa radio non ha
		for k, c := range chs {
			if c.Name == name("SPLIT") {
				chs = append(chs[:k], chs[k+1:]...)
				break
			}
		}
	}
	if len(m.DCS) == 0 {
		var keep []*Chan
		for _, c := range chs {
			if !strings.HasPrefix(c.TxTone, "D") && !strings.HasPrefix(c.RxTone, "D") {
				keep = append(keep, c)
			}
		}
		chs = keep
	}
	// modifiche che CHIRP non ammette per questa radio (e non scrive)
	if ci, ok := m.Fam.(interface {
		chirpInvalid(*genModel, *Chan) bool
	}); ok {
		var keep []*Chan
		for _, c := range chs {
			if !ci.chirpInvalid(m, c) {
				keep = append(keep, c)
			}
		}
		chs = keep
	}
	if m.NoTxOff {
		for k, c := range chs {
			if c.TxOff {
				chs = append(chs[:k], chs[k+1:]...)
				break
			}
		}
	}
	var out []struct {
		N    int
		Chan *Chan
	}
	k := 0
	for _, c := range chs {
		var slot int
		if k%2 == 0 && len(free) > 0 {
			slot, free = free[0], free[1:]
		} else if len(used) > 0 {
			slot, used = used[0], used[1:]
		} else if len(free) > 0 {
			slot, free = free[0], free[1:]
		} else {
			break
		}
		k++
		out = append(out, struct {
			N    int
			Chan *Chan
		}{slot, c})
	}
	// cancellazione di un canale presente, poi un canale nuovo nella stessa
	// posizione e la cancellazione di un altro
	if len(used) > 1 {
		out = append(out, struct {
			N    int
			Chan *Chan
		}{used[len(used)-1], nil})
		out = append(out, struct {
			N    int
			Chan *Chan
		}{used[len(used)-1], &Chan{Rx: vhf, Tx: vhf, Power: pw(0), Scan: true, Name: name("NEW")}})
		out = append(out, struct {
			N    int
			Chan *Chan
		}{used[len(used)-2], nil})
	}
	// ultima posizione (se non è un canale fisso)
	if _, ok := m.Fam.(interface {
		lockedSlotImg(*genModel, []byte, int) bool
	}); !ok || !locked(m.Slots-1) {
		last := &Chan{Rx: uhf, Tx: uhf - 1600000, TxTone: "151.4", Power: pw(0), Scan: true, Name: name("LAST")}
		// 4.8: anche qui le modifiche che CHIRP non ammette (es. KSUN M6: solo «split»)
		if ci, ok := m.Fam.(interface {
			chirpInvalid(*genModel, *Chan) bool
		}); ok && ci.chirpInvalid(m, last) {
			if last.Tx = uhf; ci.chirpInvalid(m, last) {
				last.TxTone = "" // 4.41: radio senza toni (ricevitore AOR AR8200)
			}
		}
		out = append(out, struct {
			N    int
			Chan *Chan
		}{m.Slots - 1, last})
	}
	// posizioni in sola ricezione (es. GM-15 Pro): stesso canale senza TX
	if ro, ok := m.Fam.(interface{ rxOnlySlot(*genModel, int) bool }); ok {
		for k := range out {
			if c := out[k].Chan; c != nil && ro.rxOnlySlot(m, out[k].N) {
				cc := *c
				cc.TxOff, cc.Tx = true, cc.Rx
				out[k].Chan = &cc
			}
		}
	}
	// 4.9: modifiche che le regole della radio non ammettono (Locked): se possibile
	// lo stesso canale senza trasmissione, altrimenti la modifica si toglie
	if lk := genLockedFn(m, img); lk != nil {
		var keep []struct {
			N    int
			Chan *Chan
		}
		for _, e := range out {
			old := m.Fam.Get(m, img, e.N)
			if lk(e.N, old, e.Chan) != nil {
				if e.Chan == nil || m.NoTxOff {
					continue
				}
				cc := *e.Chan
				cc.TxOff, cc.Tx = true, cc.Rx
				if lk(e.N, old, &cc) != nil {
					continue
				}
				e.Chan = &cc
			}
			keep = append(keep, e)
		}
		out = keep
	}
	return out
}

// chirpPending (4.58): modelli il cui driver di CHIRP è cambiato dopo la
// versione seguita dal programma e che vanno ancora riallineati. Per loro il
// confronto della lettura resta attivo; quello della scrittura e della mappa
// è saltato con il motivo, finché il riallineamento non è fatto.
var chirpPending = map[string]string{}

func TestChirpEncode(t *testing.T) {
	chirpDir(t)
	tmp := t.TempDir()
	for _, m := range genModels {
		if m.NoChirp {
			continue
		}
		m := m
		t.Run(m.ID, func(t *testing.T) {
			if why := chirpPending[m.ID]; why != "" {
				t.Skip(why)
			}
			p := chirpImageFor(t, m)
			img := loadImg(t, p)
			edits := chirpEdits(m, img)
			if _, ok := m.Fam.(interface {
				lockedSlotImg(*genModel, []byte, int) bool
			}); ok && len(edits) < 4 {
				// immagine di prova con soli canali a frequenza fissa (FRS, PMR…):
				// metà dei canali portati su una frequenza libera, poi le stesse
				// modifiche qui e con CHIRP
				for i := 1; i < m.Slots; i += 2 {
					f := m.Bands[0].Lo + 3000000 + int64(i)*25000
					if err := m.Fam.Set(m, img, i, &Chan{Rx: f, Tx: f, Power: m.Powers[0].Sem, Scan: true}); err != nil {
						t.Fatal(err)
					}
				}
				p = filepath.Join(tmp, m.ID+"_base.img")
				if err := os.WriteFile(p, img, 0o644); err != nil {
					t.Fatal(err)
				}
				edits = chirpEdits(m, img)
				t.Logf("immagine di prova con %d canali a frequenza libera", m.Slots/2)
			}
			var js []map[string]interface{}
			out := append([]byte{}, img...)
			for _, e := range edits {
				var cj interface{}
				if e.Chan != nil {
					c := *e.Chan
					mode := "FM"
					if c.Narrow {
						mode = "NFM"
					}
					cj = map[string]interface{}{"rx": c.Rx, "tx": c.Tx, "txOff": c.TxOff, "txTone": c.TxTone, "rxTone": c.RxTone,
						"power": chirpPowerOf(m, out, e.N, c.Power), "mode": mode, "scan": c.Scan, "name": c.Name}
				}
				js = append(js, map[string]interface{}{"n": e.N + m.First, "chan": cj})
				if err := m.Fam.Set(m, out, e.N, e.Chan); err != nil {
					t.Fatalf("canale %d: %v", e.N, err)
				}
				// rilettura
				g := m.Fam.Get(m, out, e.N)
				if e.Chan == nil {
					if g != nil {
						t.Errorf("canale %d cancellato ma ancora presente", e.N)
					}
					continue
				}
				if g == nil {
					t.Errorf("canale %d scritto ma vuoto", e.N)
					continue
				}
				w := *e.Chan
				w.Raw, g.Raw = "", ""
				if w.TxOff {
					w.Tx = w.Rx
				}
				if !m.HasScan {
					w.Scan = g.Scan
				}
				if !m.Narrow {
					w.Narrow = g.Narrow
				}
				if pf, ok := m.Fam.(interface{ powerFixed(*genModel) bool }); ok && pf.powerFixed(m) {
					w.Power = g.Power
				}
				if *g != w {
					t.Errorf("canale %d riletto diverso:\n  scritto %+v\n  riletto %+v", e.N, w, *g)
				}
			}
			ej, _ := json.Marshal(js)
			ef := filepath.Join(tmp, m.ID+"_edits.json")
			of := filepath.Join(tmp, m.ID+"_out.img")
			_ = os.WriteFile(ef, ej, 0o644)
			res := chirpRef(t, "encode", m.RClass, p, ef, of)
			var rr struct {
				Errors [][]interface{} `json:"errors"`
			}
			_ = json.Unmarshal(res, &rr)
			for _, e := range rr.Errors {
				t.Logf("CHIRP segnala per il canale %v: %v", e[0], e[1])
			}
			ref, err := os.ReadFile(of)
			if err != nil {
				t.Fatal(err)
			}
			// 4.15: differenze volute e documentate nei byte scritti (es. Icom ID-51:
			// il salto «P» che resta sui canali modificati)
			if fx, ok := m.Fam.(interface {
				chirpEncodeFix(m *genModel, base, ref, out []byte)
			}); ok && len(ref) == len(out) {
				fx.chirpEncodeFix(m, img, ref, out)
			}
			if !bytes.Equal(ref, out) {
				t.Errorf("immagine diversa da quella di CHIRP: %s", diffRanges(ref, out))
			} else {
				t.Logf("%d modifiche: immagine identica a quella di CHIRP (%d byte)", len(edits), len(out))
			}
		})
	}
}

// la posizione dei campi della mappa coincide con quella di CHIRP
func TestChirpLayout(t *testing.T) {
	chirpDir(t)
	done := map[string]bool{}
	for _, m := range genModels {
		if m.NoChirp {
			continue
		}
		lf, ok := m.Fam.(interface{ layout(m *genModel) *bwEl })
		if !ok {
			continue
		}
		if _, no := m.Fam.(interface{ chirpNoLayout() }); no {
			continue // struttura non confrontabile campo per campo (dichiarato nel driver)
		}
		root := lf.layout(m)
		key := fmt.Sprintf("%p", root)
		if done[key] {
			continue
		}
		done[key] = true
		m := m
		t.Run(m.ID, func(t *testing.T) {
			if why := chirpPending[m.ID]; why != "" {
				t.Skip(why)
			}
			p := chirpImageFor(t, m)
			var ref map[string][]interface{}
			if err := json.Unmarshal(chirpRef(t, "layout", m.RClass, p), &ref); err != nil {
				t.Fatal(err)
			}
			n, bad := 0, 0
			root.Leaves("", func(path string, x *bwEl) {
				if m.ID == "rt-rt86a" && (strings.HasPrefix(path, "skipflags") || strings.HasPrefix(path, "levels") || strings.HasSuffix(path, "scramble_type")) {
					return // 4.90: spostati apposta (TestRT86A490)
				}
				// array di tipi semplici: CHIRP li riporta come un unico elemento
				base := path
				if i := strings.LastIndexByte(path, '['); i > 0 && strings.HasSuffix(path, "]") && x.Bits == 0 {
					if _, ok := ref[path]; !ok {
						base = path[:i]
					}
				}
				r, ok := ref[base]
				if !ok {
					bad++
					if bad < 10 {
						t.Errorf("campo %s non presente in CHIRP", path)
					}
					return
				}
				n++
				off := int(r[0].(float64))
				nb := int(r[2].(float64))
				sh := int(r[3].(float64))
				if base != path {
					// elemento di un array semplice
					if x.Off < off || x.Off >= off+int(r[1].(float64)) {
						bad++
						t.Errorf("%s: indirizzo 0x%X fuori dall'array CHIRP 0x%X", path, x.Off, off)
					}
					return
				}
				if x.Off != off || x.Bits != nb || (nb > 0 && x.Shift != sh) {
					bad++
					if bad < 10 {
						t.Errorf("%s: qui 0x%X bit %d/%d, CHIRP 0x%X bit %d/%d", path, x.Off, x.Bits, x.Shift, off, nb, sh)
					}
				}
			})
			t.Logf("%d campi confrontati, %d differenze", n, bad)
		})
	}
}

// chirpFixedEdits: radio con tutti i canali a frequenza fissa (FRS, PMR446,
// GMRS: famiglia Retevis RT21): sui canali presenti si cambiano toni, scansione
// e, dove la radio (e CHIRP) lo permettono, potenza, banda e trasmissione; ogni
// modifica non ammessa da Locked viene tolta.
func chirpFixedEdits(m *genModel, img []byte, dcs1, dcs2 string) []struct {
	N    int
	Chan *Chan
} {
	lk := genLockedFn(m, img)
	tones := [][2]string{{"88.5", ""}, {"123.0", "123.0"}, {dcs1 + "N", dcs1 + "N"}, {dcs2 + "I", dcs2 + "N"},
		{"100.0", dcs1 + "I"}, {dcs2 + "N", "67.0"}, {"", "254.1"}, {"", dcs2 + "I"}, {"77.0", "203.5"}, {"", ""}}
	var out []struct {
		N    int
		Chan *Chan
	}
	k := 0
	for i := 0; i < m.Slots; i++ {
		old := m.Fam.Get(m, img, i)
		if old == nil {
			continue
		}
		w := *old
		w.TxTone, w.RxTone = tones[k%len(tones)][0], tones[k%len(tones)][1]
		if m.HasScan && k%3 == 0 {
			w.Scan = !w.Scan
		}
		try := func(f func(c *Chan)) {
			c := w
			f(&c)
			if lk == nil || lk(i, old, &c) == nil {
				w = c
			}
		}
		if k%2 == 1 {
			try(func(c *Chan) { c.Power = m.Powers[(m.powerIndex(c.Power)+1)%len(m.Powers)].Sem })
		}
		if k%4 == 2 {
			try(func(c *Chan) { c.Narrow = !c.Narrow })
		}
		if k%5 == 3 {
			try(func(c *Chan) { c.TxOff, c.Tx = !c.TxOff, c.Rx })
		}
		if lk != nil && lk(i, old, &w) != nil {
			continue
		}
		out = append(out, struct {
			N    int
			Chan *Chan
		}{i, &w})
		k++
	}
	return out
}
