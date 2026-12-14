package main

import "testing"

// 4.59: passaggi di firmware della RT-950 Pro ammessi da una scheda
func TestRT950SwapCheck459(t *testing.T) {
	type c struct {
		card, file string
		exp, ok    bool
	}
	for _, x := range []c{
		{"orig", "orig", false, true}, {"nicfw", "nicfw", false, true}, {"ferrite", "ferrite", false, true},
		{"orig", "nicfw", false, true}, {"nicfw", "orig", false, true},
		{"orig", "ferrite", false, false}, {"nicfw", "ferrite", false, false},
		{"orig", "ferrite", true, false}, {"nicfw", "ferrite", true, false}, // 4.60: senza copia controllata no
		{"ferrite", "orig", false, false}, {"ferrite", "nicfw", false, false},
		{"ferrite", "orig", true, false}, {"ferrite", "nicfw", true, false},
		// firmware di servizio, file non riconosciuto, finestra senza scheda: come prima
		{"orig", "service", false, true}, {"ferrite", "service", false, true}, {"nicfw", "", false, true},
		{"", "ferrite", false, true}, {"", "orig", false, true}, {"boh", "ferrite", false, true},
	} {
		err := rt950SwapCheck(x.card, x.file, x.exp, nil)
		if (err == nil) != x.ok {
			t.Errorf("scheda %q, file %q, prova %v: %v", x.card, x.file, x.exp, err)
		}
	}
}
