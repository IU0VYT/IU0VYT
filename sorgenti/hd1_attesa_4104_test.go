//go:build !windows

// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.

package main

// 4.104: una scrittura della HD1 non comincia prima che siano passati 10 secondi
// dall'ultimo riavvio chiesto dal programma

import (
	"context"
	"testing"
	"time"
)

// nelle altre prove l'attesa è spenta, altrimenti ogni scrittura dopo una lettura
// aspetterebbe dieci secondi
func init() { hd1SettleV = 0 }

func TestHd1Attesa4104(t *testing.T) {
	if hd1Settle != 10*time.Second {
		t.Fatalf("attesa di %v invece di 10 s", hd1Settle)
	}
	oldV, oldSleep := hd1SettleV, hd1SleepCtx
	defer func() { hd1SettleV, hd1SleepCtx = oldV, oldSleep }()
	var waits []time.Duration
	answer := true
	hd1SleepCtx = func(ctx context.Context, d time.Duration) bool {
		waits = append(waits, d)
		return answer
	}
	hd1SettleV = hd1Settle
	m := genByID["rt-hd1"]
	e := newHd1Emu()
	defer hd1WithEmu(t, e)()

	// 1) nessun riavvio prima: la scrittura parte subito
	hd1EndMu.Lock()
	hd1LastEnd = time.Time{}
	hd1EndMu.Unlock()
	img := e.image()
	img[7] = 1
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err != nil {
		t.Fatal(err)
	}
	if len(waits) != 0 {
		t.Fatalf("attesa senza riavvio: %v", waits)
	}
	// 2) la scrittura appena finita ha riavviato la radio: quella dopo aspetta quasi 10 secondi
	if hd1SettleLeft() <= 9*time.Second {
		t.Fatalf("dopo «END» restano %v", hd1SettleLeft())
	}
	img = hd1Read(t, e)
	n := len(e.log)
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err != nil {
		t.Fatal(err)
	}
	if len(waits) != 1 || waits[0] <= 9*time.Second || waits[0] > 10*time.Second {
		t.Fatalf("attesa dopo la lettura: %v", waits)
	}
	if len(e.log) == n {
		t.Fatal("dopo l'attesa la scrittura non è partita")
	}
	// 3) interrotta durante l'attesa: niente viene mandato alla radio
	answer = false
	n = len(e.log)
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err != errCancelled {
		t.Fatalf("interruzione durante l'attesa: %v", err)
	}
	if len(e.log) != n {
		t.Fatalf("la radio ha ricevuto qualcosa durante l'attesa interrotta: %v", e.log[n:])
	}
	// 4) riavvio vecchio di più di 10 secondi: nessuna attesa
	answer = true
	waits = nil
	hd1EndMu.Lock()
	hd1LastEnd = time.Now().Add(-11 * time.Second)
	hd1EndMu.Unlock()
	if _, err := m.Fam.Upload(context.Background(), m, "COM7", img, noProg); err != nil || len(waits) != 0 {
		t.Fatalf("riavvio vecchio: %v, attese %v", err, waits)
	}
	// 5) la HD2 ha la sua sequenza (riavvio, tre secondi, saluto): niente attesa in più
	m2 := genByID["rt-hd2"]
	e2 := newHd2Emu()
	defer hd2WithEmu(t, e2)()
	img2, _, err := m2.Fam.Download(context.Background(), m2, "COM7", noProg)
	if err != nil {
		t.Fatal(err)
	}
	waits = nil
	if _, err := m2.Fam.Upload(context.Background(), m2, "COM7", img2, noProg); err != nil || len(waits) != 0 {
		t.Fatalf("HD2: %v, attese %v", err, waits)
	}
}

// l'attesa vera si può interrompere
func TestHd1AttesaVera4104(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	t0 := time.Now()
	if hd1SleepCtx(ctx, 5*time.Second) || time.Since(t0) > 2*time.Second {
		t.Fatal("l'attesa non si è interrotta")
	}
	if !hd1SleepCtx(context.Background(), 20*time.Millisecond) {
		t.Fatal("attesa breve non finita")
	}
}
