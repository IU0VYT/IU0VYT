// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.91: sei Radtel della famiglia TD-H8 che non sono in CHIRP, ricavate dai programmi
// del costruttore (scheda dei byte: ANALISI_Radtel_famiglia_TDH8_2026-12-27.md, in
// APPOGGIO). Stesso collegamento (38400 baud, saluto di 7 byte, blocchi da 32 byte
// con la somma) e stessa mappa dei canali della RT-730 di CHIRP: canale n a n × 16,
// nomi di 8 caratteri da 0x0D40, canali usati a 0x1A00, scansione a 0x1A20.
// Cambiano il saluto, la fine della memoria, le potenze e le impostazioni generali
// (settings491.go). I programmi non leggono e non scrivono mai 0x1F40-0x1FFF.
// Dell'identificativo controllano solo «P31», il quarto byte e l'ultimo.
// Gamme: quelle predefinite dei programmi (136-174 e 400-480 MHz).

// tdh491Fam: la famiglia TD-H8 con i saluti nuovi in coda a «Identifica» (sei tentativi
// in più a 38400 baud: non devono rallentare il riconoscimento delle radio più diffuse)
type tdh491Fam struct{ tdh8Fam }

func (tdh491Fam) identLast() {}

func init() {
	type v struct {
		id, model, alias string
		magic            string
		memsize          int
		hole             bool
		loose            string
		mid              bool
	}
	list := []v{
		{"rtl-rt733", "RT-733", "RT733", "P\xa7OJHCD", 0x6400, true, "1", true},
		{"rtl-rt751", "RT-751", "RT751", "PjOJH#D", 0x6400, true, "1", false},
		{"rtl-rt463", "RT-463", "RT463", "PjOJH]\x14", 0x2A00, true, "1", false},
		{"rtl-rt770", "RT-770", "RT770", "PSNKX\xa5\x18", 0x4A00, true, "1", true},
		{"rtl-rt780", "RT-780", "RT780", "PWOJHDl", 0x1F20, false, "1", true},
		{"rtl-ip68", "IP68", "W4550", "PSNKX\x16x", 0x1F40, false, "15", false},
	}
	bands := []band{{136000000, 174000000}, {400000000, 480000000}}
	for _, x := range list {
		pow, powers := []int64{0, 1}, []genPower{{"Bassa", 0, 2}, {"Alta", 0, 0}}
		if x.mid {
			pow, powers = []int64{0, 1, 2}, []genPower{{"Bassa", 0, 2}, {"Media", 0, 1}, {"Alta", 0, 0}}
		}
		o := &tdh8Opt{magic: []byte(x.magic), ident: []byte("P311\xff\xff\xff\xff"), memsize: x.memsize, flags: 0x1A08,
			pow: pow, tx: bands, rt730: true, fwRead: true, loose: x.loose, hole: x.hole, keep: true}
		genRegister(&genModel{ID: x.id, Vendor: "Radtel", Model: x.model, RClass: "RTL491", NoChirp: true,
			Name: "Radtel " + x.model, Slots: 199, First: 1, NameMax: 8,
			Charset: charsetAlnum + "!@#$%^&*()+-=[]:\";'<>?,./",
			Powers:  powers, Bands: bands, Narrow: true, HasScan: true,
			DCS: dtcsCodes, Baud: 38400, Fam: tdh491Fam{}, Opt: o, Notes: tdh491Note})
	}
}

const tdh491Note = "Spegni la radio, collega il cavo, accendila con il volume alto, su un canale libero. Non è in CHIRP: collegamento e memoria " +
	"vengono dal programma del costruttore, che usa la mappa dei canali della Radtel RT-730, e sono provati solo con una radio simulata. " +
	"Canali (frequenze, toni, potenza, banda, scansione, nome) e impostazioni generali; il resto del canale resta com'è. " +
	"Non provata su una radio vera: prima la sola lettura."
