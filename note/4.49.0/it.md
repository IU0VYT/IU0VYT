# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 per Microsoft Windows 10/11

### Novità
- **Radtel RT-950 Pro con il firmware nicFW950 (versioni 4, 5 e 6)**: la scheda ora usa i dati di questo firmware (posizione dei canali, livelli di potenza, larghezza automatica, collegamento) e ha la sua tabella delle impostazioni. Prima i canali di queste versioni non venivano letti nel modo giusto. La RT-880 con nicFW880 non cambia.
- **Radtel RT-950 Pro con il firmware Ferrite**: scheda nuova, sperimentale, per leggere e scrivere i canali (fino a 4000). Si sceglie a mano.
- **Radtel RT-950 Pro, copia intera della memoria (4 MiB)**: pulsante nuovo nella finestra del firmware, da usare con il firmware «Backup & Restore» dell'autore di nicFW. Salva un file .950spi. È sola lettura: il ripristino non c'è ancora.
- **Firmware dell'autore di nicFW per la RT-950 Pro**: riconosciuti e descritti nicFW950 6.00.19d, «Backup & Restore», «recovery» e i firmware di prova.
- **Retevis, 4 modelli nuovi ricavati dai programmi del costruttore**: H777D nelle versioni FRS e PMR (16 canali con i nomi), RT22MAX (14 canali, 7 impostazioni e la password di programmazione fra le impostazioni), RT7 (16 canali e 15 impostazioni).
- **«Identifica» premuto a mano con la scheda della radio già aperta**: non rilegge più tutta la memoria, fa un controllo breve e avvisa che la radio è già identificata (visto e provato sulla Bajeton BJ-9000). Pulsante nuovo «Dimentica le radio già riconosciute».
- **Identificazione automatica**: quando una radio ha risposto e il programma sta cercando il modello compare l'avviso «Radio rilevata: ricerca del modello in corso. Attendere prego.».
- Galleria: 710 modelli di 54 marche (660 con canali, 606 con impostazioni).

### Note
- Le novità per la RT-950 Pro (nicFW950, Ferrite, copia intera) non sono state provate su una radio vera: prima la sola lettura. Il firmware «Backup & Restore» va usato solo sulla RT-950 Pro.
- Nessuno dei 4 modelli Retevis è stato provato su una radio vera: prima la sola lettura. H777D e RT22MAX si scelgono a mano («Identifica» non le distingue).
- Programma indipendente, non affiliato ai costruttori delle radio.
- Suite completa superata: parte generale; 915 confronti di struttura e 380 letture / scritture identiche a CHIRP.
