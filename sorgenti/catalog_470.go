// IU0VYT Flash - gestione canali, ponti e firmware di radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
//
// Questo programma è software libero: puoi ridistribuirlo e/o modificarlo secondo
// i termini della GNU General Public License pubblicata dalla Free Software
// Foundation, versione 3 della licenza o (a tua scelta) qualsiasi versione
// successiva. È distribuito SENZA ALCUNA GARANZIA: vedi il file LICENSE.

package main

// 4.70: modelli nuovi di CHIRP (12/2026): dondji.py (UV-K5 V3 con il firmware
// Dondji) e tmd710.py (Kenwood TM-D710 / TM-D710G in modo clone).

// schede «copia intera» dei TM-D710 accanto a quelle «dal vivo» della 4.50
const kwD710CloneNote = " Dalla 4.70 c'è anche la scheda «copia intera» (modo clone, driver di CHIRP), che legge e scrive tutta la memoria in una volta."
