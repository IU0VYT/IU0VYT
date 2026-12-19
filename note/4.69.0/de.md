# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 für Microsoft Windows 10/11

### Neu
- **Sicherheit: CodeQL-Warnungen behoben (5/6)**: die Wiederherstellung der vollständigen Speicherkopie der RT-950 Pro liest nur die vom Benutzer gewählte Datei, nie einen mit der Anfrage gesendeten Pfad; in der Testversion (Linux) werden die Adressen der simulierten Server nur angenommen, wenn sie auf diesen Computer zeigen; der Prüfstand der Übersetzungen nimmt Ordner und Sprache nicht mehr von der Befehlszeile
- Galerie: 820 Modelle von 64 Marken (770 mit Kanälen, 684 mit Einstellungen).

### Hinweise
- In der Bedienung ändert sich nichts: die vollständige Speicherkopie wird wie bisher wiederhergestellt.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Tests bestanden: allgemeiner Teil der Testsuite; die Funkgerätetreiber sind gegenüber 4.68.0 unverändert (Vergleiche mit CHIRP nicht wiederholt).

---

Diese Version enthält auch die Neuerungen der Version 4.68.0, die keine eigene stabile Veröffentlichung hatte. Hier sind sie.

## IU0VYT Flash 4.68.0

### Neu
- **Vier neue Funkgeräte mit den CHIRP-Treibern**: Mobilfunkgerät für das 4-m-Band AnyTone AT-5189 (250 Kanäle), Wouxun KG-989G (GMRS, 400 Kanäle), Retevis RB48 Plus (GMRS, 30 Kanäle mit fester Frequenz) und WLN KD-C1T (PMR446, 16 Kanäle), mit Kanälen und Einstellungen
- **Angleichung an CHIRP vom Dezember 2026**: Yaesu VX-6 (Frequenzen im 12,5-kHz-Raster), FTM-300DR und FTM-150 (8,33-kHz-Kanäle des Flugfunkbands, Ablagen über 12,75 MHz, Namen mit japanischen Zeichen; das FTM-150 gilt jetzt auch für die R-Version, mit Namen aus 8 Zeichen und Empfang bis 550 MHz), Kenwood TH-D74, TH-D75 und TM-D750 (beim TM-D750 haben Schmalband-FM und DR-Modus jetzt die richtigen Werte)
- **Ferrite und Hiram: SSB-Modul nach einem Firmware-Wechsel**: der geführte Ablauf zu Ferrite und zu Hiram erinnert als letzten Schritt daran, das SSB-Modul zu installieren: Jede Rückkehr zur Original-Firmware entfernt es aus dem Funkgerät (am RT-950 Pro beobachtet)
- **Hiram an einem echten Funkgerät getestet**: der Hinweis «nicht getestet» wurde von der Karte entfernt: Kanäle, Zonen, SSB-Modul und Firmware-Wechsel hat der Autor an einem RT-950 Pro getestet

### Hinweise
- Die vier neuen Funkgeräte sind an simulierten Funkgeräten geprüft und Byte für Byte mit CHIRP verglichen; keines wurde an einem echten Funkgerät getestet: zuerst nur lesen.
- Kenwood TM-D750: Ein Kanal in Schmalband-FM oder im DR-Modus, der mit einer früheren Version geschrieben wurde, sollte geprüft und neu geschrieben werden.
