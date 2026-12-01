# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 für Microsoft Windows 10/11

### Neu
- **Radtel RT-950 Pro mit der Firmware nicFW950 (Versionen 4, 5 und 6)**: die Karte verwendet jetzt die Daten dieser Firmware (Position der Kanäle, Leistungsstufen, automatische Bandbreite, Verbindung) und hat eine eigene Einstellungstabelle. Vorher wurden die Kanäle dieser Versionen nicht richtig gelesen. Das RT-880 mit nicFW880 ändert sich nicht.
- **Radtel RT-950 Pro mit der Firmware Ferrite**: neue, experimentelle Karte zum Lesen und Schreiben der Kanäle (bis zu 4000). Sie wird von Hand gewählt.
- **Radtel RT-950 Pro, vollständige Kopie des Speichers (4 MiB)**: neue Schaltfläche im Firmware-Fenster, zu verwenden mit der Firmware «Backup & Restore» des Autors von nicFW. Sie speichert eine .950spi-Datei. Nur Lesen: Das Zurückschreiben gibt es noch nicht.
- **Firmware des Autors von nicFW für das RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» und die Test-Firmware werden erkannt und beschrieben.
- **Retevis, 4 neue Modelle aus den Herstellerprogrammen**: H777D in den Versionen FRS und PMR (16 Kanäle mit Namen), RT22MAX (14 Kanäle, 7 Einstellungen und das Programmierpasswort bei den Einstellungen), RT7 (16 Kanäle und 15 Einstellungen).
- **«Identifizieren» von Hand gestartet, wenn die Karte des Funkgeräts schon offen ist**: das Programm liest nicht mehr den ganzen Speicher neu: Es macht eine kurze Prüfung und meldet, dass das Funkgerät bereits identifiziert ist (am Bajeton BJ-9000 gesehen und getestet). Neue Schaltfläche «Bereits erkannte Funkgeräte vergessen».
- **Automatische Identifizierung**: wenn ein Funkgerät geantwortet hat und das Programm das Modell sucht, erscheint der Hinweis «Funkgerät erkannt: Modell wird gesucht. Bitte warten.».
- Galerie: 710 Modelle von 54 Marken (660 mit Kanälen, 606 mit Einstellungen).

### Hinweise
- Die Neuerungen für das RT-950 Pro (nicFW950, Ferrite, vollständige Kopie) wurden nicht an einem echten Gerät getestet: zuerst nur lesen. Die Firmware «Backup & Restore» darf nur auf dem RT-950 Pro verwendet werden.
- Keines der 4 Retevis-Modelle wurde an einem echten Gerät getestet: zuerst nur lesen. H777D und RT22MAX werden von Hand gewählt («Identifizieren» kann sie nicht unterscheiden).
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Vollständige Testreihe bestanden: allgemeiner Teil; 915 Strukturvergleiche und 380 mit CHIRP identische Lese- / Schreibvorgänge.
