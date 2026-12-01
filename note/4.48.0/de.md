# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 für Microsoft Windows 10/11

### Neu
- **Schreiben nach der Sicherungskopie**: mit «zuerst das Funkgerät lesen und eine Sicherungskopie speichern» konnte das Schreiben sofort mit «das Funkgerät antwortet nicht» enden. Manche Funkgeräte starten nach jeder Verbindung neu, auch nach reinem Lesen (beobachtet beim Baofeng UV-5R III und UV-5R5, von zwei Benutzern gemeldet). Das Programm wartet jetzt und versucht es erneut, bis das Funkgerät wieder bereit ist (bis zu 45 Sekunden). Die Korrektur gilt für alle Funkgeräte.
- **Sprachen der Oberfläche**: das Italienische entfernt, das in den anderen 12 Sprachen in Fehlermeldungen, in den Titeln der Lese- und Schreibfenster und in der Fortschrittszeile («Lesen… 90%») stehen blieb.
- **Retevis, 8 neue Modelle aus den Herstellerprogrammen**: RT17, RT617, RT67, RT667, RB635 und RT618 (Kanäle und Einstellungen); B3S und B63S (Kanäle und 9 Einstellungen).
- **Programmierpasswort**: es verhindert das Lesen und Schreiben nicht mehr bei Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 und der Familie Baofeng BF-T17 / BF-T18 / GT-18; das Passwort bleibt unverändert.
- **Baofeng UV-5R5**: jetzt in der Modellliste, unter der Karte UV-5R.
- Galerie: 705 Modelle von 54 Marken (655 mit Kanälen, 604 mit Einstellungen).

### Hinweise
- Die Korrektur des Schreibens nach der Sicherungskopie wurde mit simulierten Funkgeräten getestet, noch nicht an einem echten Gerät.
- Keines der 8 Retevis-Modelle wurde an einem echten Gerät getestet: zuerst nur lesen. B3S und B63S antworten wie ein Baofeng UV-5R: die Karte muss von Hand gewählt werden.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Vollständige Testreihe bestanden: allgemeiner Teil; 915 Strukturvergleiche und 380 mit CHIRP identische Lese- / Schreibvorgänge.
