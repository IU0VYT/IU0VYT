# IU0VYT Flash 4.63.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0 per Microsoft Windows 10/11

### Novità
- **RT-950 Pro, nuova scelta «Ricarica»**: nella finestra del firmware, accanto ad «Aggiorna» e «Sostituisci», «Ricarica» rimette il firmware della scheda (originale, nicFW950 o Ferrite), anche nella stessa versione: è il modo per uscire dal firmware di servizio «Backup & Restore» caricato per errore o per rimediare a un caricamento non riuscito
- **Finestre del firmware più semplici**: spiegazioni e didascalie accorciate, note tecniche e frasi ripetute tolte, riquadri del firmware di servizio e dei collegamenti richiudibili
- **Hiram e firmware derivati da Ferrite**: oltre ai canali si gestiscono le impostazioni in comune con Ferrite; il file .ffw senza firma (hiram-tx.ffw) si carica dalla scheda Ferrite, con un avviso e con gli stessi controlli su impronte e zone della memoria
- **Quansheng UV-K5 con il caricatore della serie 5**: aggiornamento del firmware con il trasferimento cifrato, secondo il protocollo pubblicato dal programma libero K5TOOL (GNU GPL v3)
- **Privacy**: nota nella scheda «Info» e file PRIVACY.md: il programma non raccoglie dati; il controllo degli aggiornamenti all'avvio si può spegnere; tolti dai commenti del codice i nominativi di chi ha segnalato difetti
- Galleria: 812 modelli di 64 marche (762 con canali, 676 con impostazioni).

### Note
- Novità verificate su radio simulate. Il file vero di Hiram è stato controllato dal programma, ma Hiram e il caricatore della serie 5 non sono stati provati su una radio vera: prima la sola lettura.
- Nessun firmware è incluso nel pacchetto: i file si scaricano dalle pagine dei loro autori e restano sotto le loro licenze.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Suite completa superata: parte generale; 1217 confronti di struttura e 504 letture / scritture identiche a CHIRP.
