# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 per Microsoft Windows 10/11

### Novità
- **Retevis, 11 radio nuove**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, le versioni europee di RT86S (PMR446) e RT86A, e la veicolare R1: canali e impostazioni, con protocollo e memoria ricavati dai programmi del costruttore.
- **Radtel e Baofeng, 7 radio nuove**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Canali e impostazioni, compresa la password di programmazione dove c'è.
- **Retevis RB68 e RB668**: ora ci sono anche le impostazioni (squelch, TOT, scansione, guida vocale, VOX, quattro funzioni dei tasti laterali) e la password di programmazione.
- **Correzioni per la famiglia Retevis RT21**: in RB626, RB89, RT86, RT86S, RT86A, RB28B e RB628B cancellare o spostare un canale cambiava alcune impostazioni della radio (squelch, TOT, guida vocale): non succede più. RT86A: scansione e potenza dei canali erano lette e scritte nel posto sbagliato (lo stesso errore è in CHIRP) e ora ci sono tre potenze. RT86S: livello e ritardo del VOX nel posto giusto.
- Galleria: 873 modelli di 64 marche (824 con canali, 737 con impostazioni).

### Note
- Le radio nuove sono provate con radio simulate e confrontate con i programmi dei costruttori: non ancora su radio vere. La prima volta fare solo la lettura.
- Chi ha programmato una RT86A con una versione precedente di questo programma la rilegga con il cavo prima di modificarla: scansione e potenza si vedranno in modo diverso.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: suite completa, con i confronti byte per byte con CHIRP.
