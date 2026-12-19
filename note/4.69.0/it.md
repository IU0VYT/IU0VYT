# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub><b>Italiano</b></sub></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Pagina della release su GitHub (in inglese), con il download: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 per Microsoft Windows 10/11

### Novità
- **Sicurezza: avvisi di CodeQL corretti (5/6)**: il ripristino della copia intera della RT-950 Pro legge solo il file scelto dall'utente, mai un percorso arrivato con la richiesta; nella versione per le prove (Linux) gli indirizzi dei server simulati valgono solo se sono di questo computer; il banco di prova delle traduzioni non prende più cartella e lingua dalla riga di comando
- Galleria: 820 modelli di 64 marche (770 con canali, 684 con impostazioni).

### Note
- Nessun cambiamento nell'uso: la copia intera si ripristina come prima.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: parte generale della suite; i driver delle radio non sono cambiati rispetto alla 4.68.0 (confronti con CHIRP non ripetuti).

---

Questa versione comprende anche le novità della versione 4.68.0, che non ha avuto una release stabile propria. Eccole.

## IU0VYT Flash 4.68.0

### Novità
- **Quattro radio nuove con i driver di CHIRP**: veicolare per i 4 metri AnyTone AT-5189 (250 canali), Wouxun KG-989G (GMRS, 400 canali), Retevis RB48 Plus (GMRS, 30 canali a frequenza fissa) e WLN KD-C1T (PMR446, 16 canali), con canali e impostazioni
- **Allineamento al CHIRP di dicembre 2026**: Yaesu VX-6 (frequenze sul passo da 12,5 kHz), FTM-300DR e FTM-150 (canali da 8,33 kHz della banda aerea, scostamenti oltre 12,75 MHz, nomi con caratteri giapponesi; la FTM-150 vale anche per la versione R, con nomi di 8 caratteri e ricezione fino a 550 MHz), Kenwood TH-D74, TH-D75 e TM-D750 (sulla TM-D750 la FM stretta e il modo DR ora hanno i valori giusti)
- **Ferrite e Hiram: modulo SSB dopo un cambio di firmware**: la procedura guidata verso Ferrite e verso Hiram ricorda, come ultimo passo, di installare il modulo SSB: ogni ritorno al firmware originale lo toglie dalla radio (visto sulla RT-950 Pro)
- **Hiram provato su una radio vera**: tolto dalla scheda l'avviso «non provato»: canali, zone, modulo SSB e cambi di firmware sono stati provati dall'autore su una RT-950 Pro

### Note
- Le quattro radio nuove sono verificate su radio simulate e confrontate byte per byte con CHIRP; nessuna è stata provata su una radio vera: prima la sola lettura.
- Kenwood TM-D750: un canale in FM stretta o in modo DR scritto con una versione precedente va controllato e riscritto.
