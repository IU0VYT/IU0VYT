# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 per Microsoft Windows 10/11

### Novità
- **Radtel RT-950 Pro con BARA, testi della lingua dopo il firmware**: corretto l'errore «il firmware BARA nella radio non usa il file della lingua» che compariva quando i testi partivano da soli subito dopo il caricamento del firmware (per esempio passando da Ferrite a BARA): una riga di errore qualsiasi della radio appena ripartita veniva presa per un firmware troppo vecchio; ora il programma aspetta, riprova e scrive nel registro che cosa ha risposto la radio
- **Radtel RT-950 Pro, origine della copia intera**: il programma ricorda con quale firmware nella radio è stata fatta ogni copia intera (la scheda da cui è stata fatta; per una copia indicata a mano lo chiede) e avvisa, prima di usarla o di ripristinarla, se non è quella fatta con il firmware originale di Radtel
- **Kenwood TM-G707 e TM-V7**: schede nuove per i due veicolari (canali letti e scritti uno per volta con la radio accesa; la TM-V7 ha una scheda per banda), con lo scostamento del ponte scritto nella radio
- Galleria: 831 modelli di 64 marche (781 con canali, 701 con impostazioni).

### Note
- La correzione dei testi di BARA e le due Kenwood sono provate con radio simulate, non ancora su radio vere.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: parte generale e prove del firmware; confronti con CHIRP non ripetuti (driver invariati).
