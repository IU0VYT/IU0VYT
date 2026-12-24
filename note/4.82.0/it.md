# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0 per Microsoft Windows 10/11

### Novità
- **Famiglia TYT MD-380**: schede nuove per TYT MD-380 (anche Retevis RT3 e RT8), TYT MD-390, Zastone D900, Zastone DP880 e Radtel RT-27D: radio DMR a una banda collegate via USB in modalità DFU. Si modificano i canali (frequenze, nomi, modo analogico / DMR, potenza, banda, toni); contatti, gruppi e impostazioni restano quelli della radio. Memoria e collegamento confrontati byte per byte con il programma libero dmrconfig
- **Retevis RT45P**: scheda nuova per il palmare senza licenza (PMR446 o FRS), con il protocollo ricavato dal programma del costruttore: canali con toni, potenza e banda; le impostazioni restano quelle della radio. Una password di programmazione, se c'è, si scrive nella finestra del cavo
- **Radtel RT-950 Pro con il firmware BARA**: provato dal vero su una RT-950 Pro a dicembre 2026: la scheda non porta più l'avviso «non provata su una radio vera»
- **Home**: nelle lingue diverse dall'italiano l'elenco delle marche non ha più spazi davanti alle virgole («Baofeng , Bajeton»: difetto presente dalla 4.80)
- **Sito**: i dati per i motori di ricerca e l'immagine di anteprima riportano la versione corrente
- Galleria: 846 modelli di 64 marche (796 con canali, 705 con impostazioni).

### Note
- Le radio nuove sono provate con radio simulate (la famiglia MD-380 anche con il confronto con dmrconfig, la RT45P anche con i file di fabbrica del costruttore), non ancora su radio vere: la prima volta fare solo la lettura.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: suite completa, con i confronti byte per byte con CHIRP.
