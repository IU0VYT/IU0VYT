# IU0VYT Flash 4.71.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.71.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0)

IU0VYT Flash V.4.71.0 für Microsoft Windows 10/11

### Neu
- **Radtel RT-950 Pro mit Ferrite und mit Hiram, „Local zone“**: neue Spalte „Locator“ in der Kanaltabelle: Die Position des Relais (Locator oder Breite und Länge) wird über das Kabel gelesen und geschrieben; daraus bildet das Funkgerät die Zone der nahen Relais. Relais, die aus dem Relais-Archiv übertragen werden, bringen den Locator der Liste mit (zum Beispiel die Spalte „QRA (L)oc“ der Liste von IK2ANE)
- **Einstellungen von Ferrite und Hiram**: neuer Eintrag „Feste Position“ (Locator oder Koordinaten), den das Funkgerät ohne GPS-Empfang verwendet; der Eintrag der „Local zone“ (Aus, 10, 20, 30, 50, 80 km) trägt jetzt diesen Namen
- **OpenGD77**: dieselbe Spalte „Locator“ für die Position des Relais, die die Firmware in jedem Kanal führt
- Galerie: 820 Modelle von 64 Marken (770 mit Kanälen, 684 mit Einstellungen).

### Hinweise
- Die Position der Kanäle ist an simulierten Funkgeräten geprüft und noch nicht an einem echten Funkgerät erprobt: zuerst nur lesen.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Bestandene Tests: vollständige Suite, einschließlich der Byte-für-Byte-Vergleiche mit CHIRP.
