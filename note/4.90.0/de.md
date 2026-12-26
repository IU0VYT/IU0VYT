# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 für Microsoft Windows 10/11

### Neu
- **Retevis, 11 neue Geräte**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, die europäischen Versionen von RT86S (PMR446) und RT86A sowie das Mobilgerät R1: Kanäle und Einstellungen, Protokoll und Speicher aus den Herstellerprogrammen ermittelt.
- **Radtel und Baofeng, 7 neue Geräte**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Kanäle und Einstellungen, einschließlich Programmierpasswort, wo vorhanden.
- **Retevis RB68 und RB668**: jetzt auch mit Einstellungen (Squelch, TOT, Suchlauf, Sprachansage, VOX, vier Funktionen der Seitentasten) und Programmierpasswort.
- **Korrekturen für die Retevis-RT21-Familie**: bei RB626, RB89, RT86, RT86S, RT86A, RB28B und RB628B änderte das Löschen oder Verschieben eines Kanals einige Geräteeinstellungen (Squelch, TOT, Sprachansage): Das passiert nicht mehr. RT86A: Suchlauf und Leistung der Kanäle wurden an der falschen Stelle gelesen und geschrieben (CHIRP hat denselben Fehler), jetzt gibt es drei Leistungsstufen. RT86S: VOX-Pegel und -Verzögerung an der richtigen Stelle.
- Galerie: 873 Modelle von 64 Marken (824 mit Kanälen, 737 mit Einstellungen).

### Hinweise
- Die neuen Geräte wurden mit simulierten Funkgeräten getestet und mit den Herstellerprogrammen verglichen: noch nicht an echten Geräten. Beim ersten Mal nur lesen.
- Wer ein RT86A mit einer früheren Version dieses Programms programmiert hat, sollte es vor Änderungen erneut per Kabel auslesen: Suchlauf und Leistung werden anders angezeigt.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Bestandene Tests: vollständige Suite, einschließlich der Byte-für-Byte-Vergleiche mit CHIRP.
