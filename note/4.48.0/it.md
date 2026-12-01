# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 per Microsoft Windows 10/11

### Novità
- **Scrittura dopo la copia di sicurezza**: con «prima leggi la radio e salva una copia di sicurezza» la scrittura poteva finire subito con «la radio non risponde». Alcune radio si riavviano dopo ogni collegamento, anche dopo la sola lettura (visto su Baofeng UV-5R III e UV-5R5, segnalato da due utenti). Ora il programma aspetta e riprova finché la radio è di nuovo pronta (fino a 45 secondi). La correzione vale per tutte le radio.
- **Lingue dell'interfaccia**: tolto l'italiano che restava nelle altre 12 lingue nei messaggi di errore, nei titoli delle finestre di lettura e scrittura e nell'avanzamento («Lettura… 90%»).
- **Retevis, 8 modelli nuovi ricavati dai programmi del costruttore**: RT17, RT617, RT67, RT667, RB635 e RT618 (canali e impostazioni); B3S e B63S (canali e 9 impostazioni).
- **Password di programmazione**: non ferma più la lettura né la scrittura su Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 e sulla famiglia Baofeng BF-T17 / BF-T18 / GT-18; la password resta com'è.
- **Baofeng UV-5R5**: ora è nell'elenco dei modelli, nella scheda UV-5R.
- Galleria: 705 modelli di 54 marche (655 con canali, 604 con impostazioni).

### Note
- La correzione della scrittura dopo la copia di sicurezza è provata con radio simulate, non ancora su una radio vera.
- Nessuno degli 8 modelli Retevis è stato provato su una radio vera: prima la sola lettura. B3S e B63S rispondono come una Baofeng UV-5R: la scheda va scelta a mano.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Suite completa superata: parte generale; 915 confronti di struttura e 380 letture / scritture identiche a CHIRP.
