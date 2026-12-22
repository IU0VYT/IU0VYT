# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 für Microsoft Windows 10/11

### Neu
- **Radtel RT-950 Pro mit BARA, Sprachtexte nach der Firmware**: Fehler „Die BARA-Firmware im Funkgerät verwendet die Sprachdatei nicht“ behoben, der erschien, wenn die Texte direkt nach dem Laden der Firmware von selbst starteten (zum Beispiel beim Wechsel von Ferrite zu BARA): Eine beliebige Fehlerzeile des gerade neu gestarteten Funkgeräts wurde für eine zu alte Firmware gehalten; das Programm wartet jetzt, versucht es erneut und schreibt ins Protokoll, was das Funkgerät geantwortet hat
- **Radtel RT-950 Pro, Herkunft der vollständigen Kopie**: das Programm merkt sich, mit welcher Firmware im Funkgerät jede vollständige Kopie erstellt wurde (der Tab, aus dem sie erstellt wurde; bei einer von Hand angegebenen Kopie fragt es nach) und warnt vor dem Verwenden oder Wiederherstellen, wenn es nicht die mit der Original-Firmware von Radtel erstellte ist
- **Kenwood TM-G707 und TM-V7**: neue Tabs für die beiden Mobilgeräte (Kanäle werden einzeln bei eingeschaltetem Funkgerät gelesen und geschrieben; das TM-V7 hat einen Tab pro Band), die Relaisablage wird ins Funkgerät geschrieben
- Galerie: 831 Modelle von 64 Marken (781 mit Kanälen, 701 mit Einstellungen).

### Hinweise
- Die Korrektur der BARA-Texte und die beiden Kenwood-Geräte sind mit simulierten Funkgeräten getestet, noch nicht mit echten.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Tests bestanden: allgemeiner Teil und Firmware-Tests; Vergleiche mit CHIRP nicht wiederholt (Treiber unverändert).
