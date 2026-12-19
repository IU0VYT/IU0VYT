// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// File di aggiornamento «.ffw» del firmware non ufficiale Ferrite per la Radtel
// RT-950 Pro (4.51).
//
// Scritto da zero dalla scheda APPOGGIO\ANALISI_Ferrite_RT950Pro_ffw_e_installazione_2026-12-02.md,
// che riporta solo i fatti del formato (nomi dei campi, indirizzi, regole di
// rifiuto) ricavati dalla documentazione e dal deposito pubblico dell'autore
// (Alex Harvey, ferritefw.dev). Ferrite ha licenza PolyForm Noncommercial:
// nessuna riga del suo codice è stata copiata. Il firmware non entra nel
// pacchetto del programma: il file lo sceglie l'utente.
//
// Il file è un archivio ZIP. «manifest.json» elenca i file con dimensione e
// impronta SHA-256; «manifest.minisig» è la firma (minisign) del manifesto;
// «firmware.btf» è il firmware per il caricatore della radio; le parti «spi/»
// vanno nella memoria esterna. Qui il file si controlla TUTTO prima di offrire
// qualunque cosa: un file non firmato, con la firma di un'altra chiave, con
// un'impronta diversa o con una parte diretta a una zona vietata si rifiuta.

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
)

const (
	ffwFormat   = "ferrite-update-1"
	ffwModel    = "RT-950" // sigla che controlla anche il caricatore della radio
	ffwLayout   = 3        // disposizione della memoria esterna che il programma conosce
	ffwBTFMax   = 0xFD000 + 0x400
	ffwSector   = 0x1000
	ffwPartHead = 32
	ffwMaxEntry = 2 << 20
	// chiave pubblica di rilascio dell'autore (file «minisign.pub» del suo deposito)
	ffwPubKey = "RWQbhRdY9EcsW+Has6GdiIJMPCVPZltho1Lv4lkOpBYls0fxgxZ6Tvai"
)

// zone della memoria esterna mai scritte, qualunque cosa dica il manifesto
var ffwForbidden = []struct {
	name   string
	lo, hi int
}{
	{"la taratura di fabbrica", 0x00F000, 0x010000},
	{"la zona dell'aggiornamento", 0x300000, 0x400000},
	{"l'intestazione della disposizione", 0x000000, 0x001000},
	{"il segno di migrazione", 0x00E000, 0x00F000},
}

// zone in cui una parte può andare (disposizione 3): testi, parole, tabella
// delle compagnie aeree, lingue, schermate di avvio, caratteri
var ffwRegions = [][2]int{
	{0x090000, 0x0A0000}, {0x0B0000, 0x0C0000}, {0x0C0000, 0x0C8000},
	{0x210000, 0x240000}, {0x240000, 0x280000}, {0x280000, 0x2C0000},
}

var ffwAirlines = [2]int{0x0C0000, 0x0C8000}

type ffwPart struct {
	Name string
	Addr int
	Data []byte
}

type ffwFile struct {
	Build, Version, Kind string
	BTF                  []byte
	Parts                []ffwPart
	// 4.63: file senza la firma dell'autore di Ferrite (firmware derivati come
	// Hiram, che pubblica il suo .ffw senza firma, o compilazioni proprie)
	Unsigned bool
}

type ffwManifest struct {
	Format  string `json:"format"`
	Build   string `json:"build"`
	Version string `json:"version"`
	Model   string `json:"model"`
	Kind    string `json:"kind"`
	Layout  int    `json:"layout"`
	Files   []struct {
		File   string `json:"file"`
		Target string `json:"target"`
		Addr   *int   `json:"addr"`
		Max    int    `json:"max"`
		Size   int    `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

// ffwTargetProblem: perché una parte non può essere scritta lì ("" = può).
// Il controllo usa solo gli intervalli fissi qui sopra, mai quelli del file.
func ffwTargetProblem(name string, addr, size, most int) string {
	if addr < 0 || size <= 0 || most < 0 {
		return fmt.Sprintf("%s: indirizzo o dimensione non validi", name)
	}
	if size > most {
		return fmt.Sprintf("%s: %d byte, più dei %d ammessi", name, size, most)
	}
	end := addr + max(size, most)
	for _, f := range ffwForbidden {
		if addr < f.hi && end > f.lo {
			return fmt.Sprintf("%s: diretta a una zona che non si scrive mai (%s)", name, f.name)
		}
	}
	if addr%ffwSector != 0 {
		return fmt.Sprintf("%s: l'indirizzo 0x%06X non è l'inizio di un settore", name, addr)
	}
	for _, r := range ffwRegions {
		if r[0] <= addr && end <= r[1] {
			return ""
		}
	}
	return fmt.Sprintf("%s: 0x%06X-0x%06X è fuori dalle zone ammesse", name, addr, end-1)
}

// ffwVerifySig: firma minisign del manifesto con la chiave di rilascio.
func ffwVerifySig(pubKey string, manifest, sig []byte) error {
	pk, err := base64.StdEncoding.DecodeString(pubKey)
	if err != nil || len(pk) != 42 || pk[0] != 'E' || pk[1] != 'd' {
		return fmt.Errorf("chiave di controllo della firma non valida")
	}
	lines := strings.Split(strings.ReplaceAll(string(sig), "\r\n", "\n"), "\n")
	const tc = "trusted comment: "
	if len(lines) < 4 || !strings.HasPrefix(lines[0], "untrusted comment:") || !strings.HasPrefix(lines[2], tc) {
		return fmt.Errorf("la firma del file non è nel formato atteso")
	}
	raw, err1 := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	glob, err2 := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[3]))
	if err1 != nil || err2 != nil || len(raw) != 74 || len(glob) != 64 {
		return fmt.Errorf("la firma del file non è nel formato atteso")
	}
	if !bytes.Equal(raw[2:10], pk[2:10]) {
		return fmt.Errorf("il file è firmato con una chiave diversa da quella di rilascio dell'autore di Ferrite: è un firmware derivato (per esempio Hiram) o una compilazione fatta in proprio, e da qui non si carica")
	}
	msg := manifest
	switch string(raw[:2]) {
	case "ED":
		h := blake2b512(manifest)
		msg = h[:]
	case "Ed":
	default:
		return fmt.Errorf("la firma del file non è nel formato atteso")
	}
	key := ed25519.PublicKey(pk[10:])
	if !ed25519.Verify(key, msg, raw[10:]) {
		return fmt.Errorf("la firma non corrisponde al contenuto: file modificato o rovinato")
	}
	if !ed25519.Verify(key, append(append([]byte{}, raw[10:]...), lines[2][len(tc):]...), glob) {
		return fmt.Errorf("la firma non corrisponde al contenuto: file modificato o rovinato")
	}
	return nil
}

// ffwIs: l'archivio è un file di aggiornamento di Ferrite?
func ffwIs(zr *zip.Reader) bool {
	for _, f := range zr.File {
		if f.Name == "manifest.json" && f.UncompressedSize64 <= 1<<20 {
			b, err := ffwEntry(f)
			if err != nil {
				return false
			}
			var m struct {
				Format string `json:"format"`
			}
			return json.Unmarshal(b, &m) == nil && strings.HasPrefix(m.Format, "ferrite-update")
		}
	}
	return false
}

func ffwEntry(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > ffwMaxEntry || f.Flags&1 != 0 {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", f.Name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", f.Name)
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, ffwMaxEntry+1))
	if err != nil || len(b) > ffwMaxEntry {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", f.Name)
	}
	return b, nil
}

// ffwParse controlla tutto il file; pubKey "" = chiave di rilascio dell'autore.
func ffwParse(data []byte, pubKey string) (*ffwFile, error) {
	if pubKey == "" {
		pubKey = ffwPubKey
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", "zip")
	}
	ent := map[string][]byte{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if _, dup := ent[f.Name]; dup {
			return nil, fmt.Errorf("file di aggiornamento non valido (%s)", f.Name)
		}
		b, err := ffwEntry(f)
		if err != nil {
			return nil, err
		}
		ent[f.Name] = b
	}
	mb, ok := ent["manifest.json"]
	if !ok {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", "manifest.json")
	}
	var m ffwManifest
	if err := json.Unmarshal(mb, &m); err != nil {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", "manifest.json")
	}
	if m.Format != ffwFormat {
		return nil, fmt.Errorf("file di aggiornamento di un formato più nuovo, che questa versione del programma non conosce (%s)", m.Format)
	}
	// 4.63: un file senza firma si accetta come firmware derivato, con un avviso
	// e gli stessi controlli (impronte, zone della memoria); una firma presente
	// ma non valida resta un rifiuto
	sig, signed := ent["manifest.minisig"]
	if signed {
		if err := ffwVerifySig(pubKey, mb, sig); err != nil {
			return nil, err
		}
	}
	if m.Model != ffwModel {
		return nil, fmt.Errorf("il file di aggiornamento è per un'altra radio (%s)", ferText([]byte(m.Model)))
	}
	if m.Layout != ffwLayout {
		return nil, fmt.Errorf("il file di aggiornamento chiede una disposizione della memoria che questa versione del programma non conosce (%d)", m.Layout)
	}
	out := &ffwFile{Build: ferText([]byte(m.Build)), Version: ferText([]byte(m.Version)), Kind: ferText([]byte(m.Kind)), Unsigned: !signed}
	seen := map[string]bool{}
	for _, f := range m.Files {
		b, ok := ent[f.File]
		if !ok || seen[f.File] {
			return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
		}
		seen[f.File] = true
		sum := sha256.Sum256(b)
		if len(b) != f.Size || !strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA256) {
			return nil, fmt.Errorf("file di aggiornamento rovinato: l'impronta di «%s» non corrisponde", ferText([]byte(f.File)))
		}
		switch f.Target {
		case "mcu":
			if f.File != "firmware.btf" || len(b) > f.Max || len(b) > ffwBTFMax || out.BTF != nil {
				return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
			}
			out.BTF = b
		case "spi":
			if !strings.HasPrefix(f.File, "spi/") || f.Addr == nil {
				return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
			}
			if why := ffwTargetProblem(ferText([]byte(f.File)), *f.Addr, len(b), f.Max); why != "" {
				return nil, fmt.Errorf("file di aggiornamento rifiutato: %s", why)
			}
			if *f.Addr >= ffwAirlines[0] && *f.Addr < ffwAirlines[1] {
				// la tabella delle compagnie aeree ha un'intestazione sua (sigla, versione 1, numero
				// delle righe, CRC-32 delle righe) e non porta l'identificativo di compilazione
				if len(b) < 16 || string(b[:4]) != "FAIR" || binary.LittleEndian.Uint16(b[4:]) != 1 ||
					binary.LittleEndian.Uint32(b[8:]) != crc32.ChecksumIEEE(b[16:]) {
					return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
				}
			} else if !ffwPartOK(b, m.Build) {
				return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
			}
			out.Parts = append(out.Parts, ffwPart{Name: strings.TrimPrefix(f.File, "spi/"), Addr: *f.Addr, Data: b})
		default:
			return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(f.File)))
		}
	}
	for name := range ent {
		if name != "manifest.json" && name != "manifest.minisig" && !seen[name] {
			return nil, fmt.Errorf("file di aggiornamento non valido (%s)", ferText([]byte(name)))
		}
	}
	if out.BTF == nil {
		return nil, fmt.Errorf("file di aggiornamento non valido (%s)", "firmware.btf")
	}
	return out, nil
}

// ffwPartOK: intestazione di una parte (sigla, formato 1, identificativo di
// compilazione uguale a quello del manifesto, lunghezza e CRC-32 del corpo).
func ffwPartOK(b []byte, build string) bool {
	if len(b) < ffwPartHead || binary.LittleEndian.Uint16(b[4:]) != 1 {
		return false
	}
	if strings.TrimRight(string(b[8:24]), "\x00") != build {
		return false
	}
	if int(binary.LittleEndian.Uint32(b[24:]))+ffwPartHead != len(b) {
		return false
	}
	return binary.LittleEndian.Uint32(b[28:]) == crc32.ChecksumIEEE(b[ffwPartHead:])
}

// ffwDescribe aggiunge alla scheda del firmware quello che l'utente deve sapere
// prima di caricare Ferrite: i controlli superati e i tre avvisi dell'autore.
func ffwDescribe(info *fwInfo, f *ffwFile) {
	add := func(level, text string, a ...interface{}) {
		info.Checks = append(info.Checks, fwCheck{Level: level, Text: fmt.Sprintf(text, a...)})
	}
	info.Known = fmt.Sprintf("RT-950 Pro, firmware non ufficiale Ferrite %s (%s), dal file di aggiornamento .ffw dell'autore", f.Version, f.Build)
	info.Flavor = "ferrite"
	if info.Version == "" {
		info.Version = f.Version
	}
	if f.Unsigned {
		// 4.65: un file senza la firma dell'autore di Ferrite è della scheda Hiram
		// (firmware derivati); la radio che lo esegue si presenta come «non ufficiale»
		info.Flavor = "hiram"
		info.Known = fmt.Sprintf("RT-950 Pro, firmware derivato da Ferrite e senza firma (per esempio Hiram), base %s (%s), dal file di aggiornamento .ffw", f.Version, f.Build)
		add("ok", "File di aggiornamento controllato: impronte SHA-256 di tutti i file uguali a quelle del manifesto")
		add("warn", "Il file non ha la firma dell'autore di Ferrite: è un firmware derivato (per esempio Hiram) o compilato in proprio, e il programma non può verificare chi l'ha fatto. Usalo solo se l'hai scaricato dal sito del suo autore")
	} else {
		add("ok", "File di aggiornamento di Ferrite controllato per intero: firma dell'autore valida, impronte SHA-256 di tutti i file uguali a quelle del manifesto")
	}
	// 4.66: con un file di Hiram gli avvisi nominano Hiram (prove di Daniele con la 4.65, passo A6)
	if f.Unsigned {
		add("warn", "Hiram non è il firmware di Radtel: al primo avvio cancella canali e impostazioni del firmware di Radtel (la taratura di fabbrica resta). Prima di caricarlo fai la «Copia intera della memoria (4 MiB)» da questa finestra: senza quella copia non si torna al firmware di Radtel")
		add("warn", "Solo per la Radtel RT-950 Pro: l'autore non lo ha fatto per la Bajeton BJ-9000 né per la RT-950 senza «Pro»")
		if len(f.Parts) > 0 {
			// 4.62: dopo le prove dal vero del 15/12/2026 le parti e il ritorno da Hiram si fanno da questa finestra
			add("warn", "Il firmware si carica con «Avvia aggiornamento»; le %d parti della memoria esterna (testi, logo, caratteri) si scrivono dopo, quando Hiram è partito, con il pulsante «Hiram: scrivi le parti del file .ffw…» del passo 2. Senza le parti Hiram funziona con i testi di riserva", len(f.Parts))
		}
	} else {
		add("warn", "Ferrite non è il firmware di Radtel: al primo avvio cancella canali e impostazioni del firmware di Radtel (la taratura di fabbrica resta). Prima di caricarlo fai la «Copia intera della memoria (4 MiB)» da questa finestra: senza quella copia non si torna al firmware di Radtel")
		add("warn", "Solo per la Radtel RT-950 Pro: l'autore non lo ha fatto per la Bajeton BJ-9000 né per la RT-950 senza «Pro»")
		if len(f.Parts) > 0 {
			// 4.62: dopo le prove dal vero del 15/12/2026 le parti e il ritorno da Ferrite si fanno da questa finestra
			add("warn", "Il firmware si carica con «Avvia aggiornamento»; le %d parti della memoria esterna (testi, logo, caratteri) si scrivono dopo, quando Ferrite è partito, con il pulsante «Ferrite: scrivi le parti del file .ffw…» del passo 2. Senza le parti Ferrite funziona con i testi di riserva", len(f.Parts))
		}
	}
	info.FfwParts = len(f.Parts)
	info.Warnings, info.Typed = true, true
}
