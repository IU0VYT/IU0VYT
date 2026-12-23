//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// Versione per Linux/macOS, usata per sviluppo e test automatici:
//   gestionecanali                      avvia l'interfaccia (indirizzo stampato a video)
//   gestionecanali converti IN OUT [BASE]  converte un file .xlc <-> .dat

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"time"
)

var fileDialogNative = false

// 4.69: indirizzi accettati per i server simulati delle prove: solo questo
// computer (un indirizzo qualsiasi preso dall'ambiente non si usa)
var reTestURL = regexp.MustCompile(`^http://(127\.0\.0\.1|localhost)(:[0-9]{1,5})?(/[A-Za-z0-9._~%/-]*)?$`)

func main() {
	if len(os.Args) >= 4 && os.Args[1] == "converti" {
		src, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		var base []byte
		if len(os.Args) > 4 {
			if base, err = os.ReadFile(os.Args[4]); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
		out, _, rep, err := Convert(src, base)
		if err != nil {
			fmt.Println("ERRORE:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(os.Args[3], out, 0o644); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		for _, w := range rep.Warnings {
			fmt.Println("-", w)
		}
		return
	}
	st, err := openStore(appDataDir())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if os.Getenv("GESTIONE_CANALI_EMU") == "1" {
		setupEmulatedRadios()
	}
	// solo per le prove (versione Linux): pacchetto degli aggiornamenti simulato
	// (4.69: solo indirizzi di questo computer, http://127.0.0.1 o localhost)
	if u := os.Getenv("GESTIONE_CANALI_UPD_URL"); u != "" && reTestURL.MatchString(u) {
		updateSource = u
	}
	// 4.47: elenco delle release e pacchetti delle pre-release simulati
	if u := os.Getenv("GESTIONE_CANALI_RELEASES_URL"); u != "" && reTestURL.MatchString(u) {
		releasesSource = u
	}
	if u := os.Getenv("GESTIONE_CANALI_RC_BASE"); u != "" && reTestURL.MatchString(u) {
		rcDownloadBase = u
	}
	// 4.76: pagina delle versioni di BARA simulata (lingue)
	if u := os.Getenv("GESTIONE_CANALI_BARA_URL"); u != "" && reTestURL.MatchString(u) {
		baraRelBase = u
	}
	// 4.80: indirizzo dei manuali simulato
	if u := os.Getenv("GESTIONE_CANALI_MAN_BASE"); u != "" && reTestURL.MatchString(u) {
		manualBase = u
	}
	app := newApp(st)
	if t := os.Getenv("GESTIONE_CANALI_TOKEN"); t != "" {
		app.token = t
	}
	app.startAutoIdent()
	identWarmUp()
	ln, url, err := app.listen()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(url)
	_ = http.Serve(ln, app.handler())
}

// Radio simulate per le prove dell'interfaccia (GESTIONE_CANALI_EMU=1):
// COM3 = K67 Pro, COM4 = Bajeton 8300, COM5 = nessuna radio collegata,
// COM6 = Bajeton 8300 bloccata in modalità aggiornamento del firmware.
type slowPort struct{ Port }

func (s slowPort) Write(b []byte) error { time.Sleep(4 * time.Millisecond); return s.Port.Write(b) }

func setupEmulatedRadios() {
	k67 := &k67Emu{mem: xlcImageForRadio(baseXLC), model: "5RH-PRO"}
	if os.Getenv("GESTIONE_CANALI_EMU_PWD") != "" {
		k67.password = os.Getenv("GESTIONE_CANALI_EMU_PWD")
	}
	btImg, err := datToEEPROM(baseDAT)
	if err != nil {
		panic(err)
	}
	bt := newBtEmu(btImg)
	// aggiornamento del firmware: radio accesa (COM4) e radio bloccata in modalità aggiornamento (COM6)
	ancOn := newAncEmu(nil, false)
	ancOn.planFor(677306, 0)
	ancOn.reboot = "app"
	ancOff := newAncEmu(nil, true)
	ancOff.planFor(677306, 0)
	ancOff.reboot = "boot"
	// radio generica (driver di CHIRP) letta da un file .img: COM7
	var gen genEmu
	genName := ""
	if p := os.Getenv("GESTIONE_CANALI_EMU_IMG"); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			if m, mem, _, err := detectGen(b, os.Getenv("GESTIONE_CANALI_EMU_MODEL")); err == nil {
				gen, genName = genEmuFor(m, mem), m.Name
				// 4.76: BARA simulata con la zona della lingua, vuota, per il file indicato
				if be, ok := gen.(*baraEmu); ok {
					if raw, err := os.ReadFile(os.Getenv("GESTIONE_CANALI_EMU_BARAPACK")); err == nil {
						if pk, err := baraPackParse(raw); err == nil {
							be.ext = newBaraEmuExt(pk.Build, pk.Length, pk.Lang)
						}
					}
				}
			}
		}
	}
	// firmware Baofeng: UV-5RM accesa (COM8, .BF) e 5RH Pro in modalità aggiornamento (COM9, .dat);
	// caricatori KDH più recenti, radio accese: UV-25 Plus (COM10), BJ-9000 (COM11), UV-9G (COM12).
	// Una radio simulata per porta, che resta la stessa tra una riapertura e l'altra
	// (cambi di velocità durante l'aggiornamento).
	kdhx, bj9k, k9g := newKdh2Emu(kdhxProto, nil, false), newKdh2Emu(bj9000Proto, nil, false), newK9gEmu(nil, false)
	spi950 := &spiEmu{mem: spiEmuMem(), badAt: -1, noSave: true, idleBack: 5 * time.Second}
	var kdh *kdhEmu
	var tdh *tdhEmu
	var rh5 *rh5Emu
	listPortsFunc = func() []PortInfo {
		l := []PortInfo{{"COM3", "USB-SERIAL CH340 (COM3) - K67 simulata"}, {"COM4", "Prolific USB-to-Serial (COM4) - Bajeton simulata"}, {"COM5", "Porta senza radio (COM5)"},
			{"COM6", "USB-SERIAL CH340 (COM6) - Bajeton simulata bloccata in modalità aggiornamento"}}
		if gen != nil {
			l = append(l, PortInfo{"COM7", "USB-SERIAL CH340 (COM7) - " + genName + " simulata"})
		}
		return append(l, PortInfo{"COM8", "USB-SERIAL CH340 (COM8) - UV-5RM simulata (firmware)"}, PortInfo{"COM9", "USB-SERIAL CH340 (COM9) - 5RH Pro simulata (firmware)"},
			PortInfo{"COM10", "USB-SERIAL CH340 (COM10) - UV-25 Plus simulata (firmware)"}, PortInfo{"COM11", "USB-SERIAL CH340 (COM11) - BJ-9000 simulata (firmware)"},
			PortInfo{"COM12", "USB-SERIAL CH340 (COM12) - UV-9G simulata (firmware)"}, PortInfo{"COM13", "USB-SERIAL CH340 (COM13) - RT-730 simulata nel caricatore (firmware)"},
			PortInfo{"COM14", "USB-SERIAL CH340 (COM14) - RA89 simulata in aggiornamento (firmware)"}, PortInfo{"COM15", "USB-SERIAL CH340 (COM15) - RA79 V3 simulata nel caricatore (firmware)"},
			PortInfo{"COM16", "USB-SERIAL CH340 (COM16) - RT85 5 W simulata in aggiornamento (firmware)"},
			PortInfo{"COM17", "USB-SERIAL CH340 (COM17) - RT-950 Pro simulata con il firmware di servizio"})
	}
	openPortFunc = func(name string, baud int) (Port, error) {
		a, b := newPipe()
		a.baud = baud
		switch name {
		case "COM3":
			go k67.serve(b)
		case "COM4":
			if baud == 57600 && ancOn.idle() {
				go bt.serve(b)
			} else {
				go ancOn.serve(b, baud)
			}
		case "COM6":
			go ancOff.serve(b, baud)
		case "COM7":
			if gen == nil {
				return nil, fmt.Errorf("impossibile aprire la porta %s: porta inesistente", name)
			}
			go gen.serve(b)
		case "COM8":
			// la radio simulata riceve il firmware scelto (si confronta con il file inviato)
			kdh = newKdhEmu(nil, false)
			go func(e *kdhEmu) { e.serve(b, baud) }(kdh)
		case "COM9":
			rh5 = newRh5Emu(nil, true)
			go func(e *rh5Emu) { e.serve(b, baud) }(rh5)
		case "COM10":
			go kdhx.serve(b, baud)
		case "COM11":
			go bj9k.serve(b, baud)
		case "COM12":
			go k9g.serve(b, baud)
		case "COM14":
			// 4.4: Retevis RA89 in modalità di aggiornamento
			go newThEmu(thHelloRA89).serve(b, baud)
		case "COM17":
			// 4.61: RT-950 Pro con il firmware di servizio «Backup & Restore», come quello
			// vero: niente «salva», e dopo 5 s di silenzio torna alla velocità di partenza
			go spi950.serve(b)
		case "COM16":
			// 4.5: Retevis RT85 (5 W) in modalità di aggiornamento
			go newThEmu(thHelloRT85_5W).serve(b, baud)
		case "COM15":
			// 4.4: Retevis RA79 V3 (caricatore 7.00.07) accesa con il PTT premuto
			go newK5v3BootEmu("7.00.07").serve(b)
		case "COM13":
			// 4.3: RT-730 / TD-H8 accesa con il PTT premuto (caricatore)
			tdh = &tdhEmu{hello: tdhHello, state: "wait", window: 500 * time.Millisecond}
			go tdh.serve(b, baud)
		case "COM5":
		default:
			return nil, fmt.Errorf("impossibile aprire la porta %s: porta inesistente", name)
		}
		return slowPort{a}, nil
	}
}
