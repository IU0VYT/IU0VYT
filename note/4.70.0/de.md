# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub><b>Deutsch</b></sub></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 für Microsoft Windows 10/11

### Neu
- **Quansheng UV-K5 / UV-K6 V3 mit der Firmware Dondji**: neue Registerkarte mit dem CHIRP-Treiber: 1024 Kanäle, Namen auch in chinesischen Schriftzeichen; es werden nur die Kanäle geschrieben, nie Einstellungen oder Kalibrierung
- **Kenwood TM-D710 und TM-D710G im «Clone-Modus»**: zwei neue Registerkarten «Vollkopie» mit dem CHIRP-Treiber, neben denen, die einen Kanal nach dem anderen lesen: der gesamte Speicher wird in einem Durchgang gelesen und geschrieben; 1000 Kanäle, Subtöne, DCS, getrennte Sendefrequenz; die aus dem Funkgerät gelesenen Einstellungen werden unverändert zurückgeschrieben
- **Registerkarte Home**: im Markenfeld ersetzen die zwei kleinen Funkgeräte der Website-Startseite die zwei Invaders
- **Sicherheit**: «eval» aus dem Prüfstand der Übersetzungen entfernt (CodeQL-Warnung Nr. 64)
- Galerie: 820 Modelle von 64 Marken (770 mit Kanälen, 684 mit Einstellungen).

### Hinweise
- Die drei neuen Registerkarten sind mit simulierten Funkgeräten geprüft und Byte für Byte mit CHIRP verglichen; keine wurde an einem echten Funkgerät getestet: zuerst nur lesen.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Bestandene Tests: vollständige Suite, einschließlich der Byte-für-Byte-Vergleiche mit CHIRP.
