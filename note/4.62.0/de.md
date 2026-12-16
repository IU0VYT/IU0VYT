# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0 für Microsoft Windows 10/11

### Neu
- **RT-950 Pro, alle Firmwares auch in der stabilen Version**: vollständige Speicherkopie und Wiederherstellung, der Wechsel zwischen Original-Firmware, nicFW950 und Ferrite sowie das Schreiben der Teile der .ffw-Datei sind keine Testfunktionen mehr: der Autor hat sie am 15.12.2026 an einem echten RT-950 Pro erprobt, alle gelangen beim ersten Versuch
- **Firmware-Fenster des RT-950 Pro**: Erklärung neben der Schaltfläche für die Teile von Ferrite (sie wird nach der Wahl der .ffw-Datei aktiv), Warnung zur Service-Firmware «Backup & Restore» (nicht ohne Bedarf laden, und wie man Abhilfe schafft), aktualisierte Hinweise zur .ffw-Datei
- **Von Ferrite abgeleitete Firmwares (zum Beispiel Hiram)**: das Funkgerät wird als «inoffizieller Build» erkannt und nur die Kanäle werden verwaltet; Einstellungen werden weder gelesen noch geschrieben, weil sie an anderen Stellen liegen können. Eine nicht vom Autor von Ferrite signierte .ffw-Datei wird nicht geladen
- **Sicherungskopien**: neue Schaltfläche «Sicherungskopie exportieren…» im Kabelfenster: sie speichert ein Duplikat einer Kopie an einem Ort deiner Wahl, zurückgelesen und verglichen; das Original bleibt in seinem Ordner
- **Übersetzungen und Lizenzen**: alle Texte des Firmware-Fensters des RT-950 Pro sind jetzt in die 12 Sprachen übersetzt; AUTOREN_UND_LIZENZEN sagt genau, was aus den Projekten nicFW950, Ferrite, Hiram und K5TOOL stammt (nur technische Fakten, kein Code) und dass Ferrite unter der Lizenz PolyForm Noncommercial steht. Quansheng: ein Funkgerät mit einem Bootloader der Serie 5 wird erkannt und das Programm hält mit einer klaren Meldung an
- Galerie: 812 Modelle von 64 Marken (762 mit Kanälen, 676 mit Einstellungen).

### Hinweise
- Die Funktionen des RT-950 Pro hat der Autor mit der 4.61.0 an einem echten Funkgerät erprobt (Original-Firmware V0.30, nicFW950, Ferrite 0.9.12). Die Neuerungen dieser Version (von Ferrite abgeleitete Firmwares, Export der Kopien, Bootloader der Serie 5) sind an simulierten Funkgeräten geprüft: Hiram wurde nicht an einem echten Funkgerät erprobt.
- Im Paket ist keine Firmware enthalten: die Dateien werden von den Seiten ihrer Autoren heruntergeladen und bleiben unter deren Lizenzen.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Vollständige Testreihe bestanden: allgemeiner Teil; 1217 Strukturvergleiche und 504 mit CHIRP identische Lese- / Schreibvorgänge.
