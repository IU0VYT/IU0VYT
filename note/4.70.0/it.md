# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 per Microsoft Windows 10/11

### Novità
- **Quansheng UV-K5 / UV-K6 V3 con il firmware Dondji**: scheda nuova con il driver di CHIRP: 1024 canali, nomi anche in caratteri cinesi; si scrivono solo i canali, mai le impostazioni e la taratura
- **Kenwood TM-D710 e TM-D710G in «modo clone»**: due schede nuove «copia intera» con il driver di CHIRP, accanto a quelle che leggono un canale alla volta: tutta la memoria letta e scritta in una volta sola; 1000 canali, subtoni, DCS, frequenza di trasmissione separata; le impostazioni lette dalla radio si riscrivono come sono
- **Scheda Home**: nel riquadro delle marche le due radioline della home del sito al posto dei due invasori
- **Sicurezza**: tolto «eval» dal banco di prova delle traduzioni (avviso n. 64 di CodeQL)
- Galleria: 820 modelli di 64 marche (770 con canali, 684 con impostazioni).

### Note
- Le tre schede nuove sono verificate su radio simulate e confrontate byte per byte con CHIRP; nessuna è stata provata su una radio vera: prima la sola lettura.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: suite completa, con i confronti byte per byte con CHIRP.
