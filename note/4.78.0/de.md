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

---

Diese Version enthält auch die Neuerungen der Versionen 4.71.0 bis 4.77.0, die keine eigene stabile Veröffentlichung hatten. Hier sind sie, von der neuesten an.

## IU0VYT Flash 4.77.0

### Neu
- **Radtel RT-950 Pro mit BARA, Sprachwahl**: Fehler «404 Not Found» der Schaltfläche «Sprache wählen…» behoben (die Sprachliste wurde von der Seite des Autors mit einem falschen Dateinamen angefordert); der Kasten sagt jetzt, dass die Wahl Firmware und Texte der Sprache selbst lädt und installiert, und der Weg von Hand mit den beiden bereits geladenen Dateien bleibt
- **Radtel RT-950 Pro, vollständige Speicherkopie**: die Abläufe zum Firmware-Wechsel sagen jetzt, dass die Kopie gebraucht wird, die mit der Original-Firmware von Radtel gemacht wurde: auf der Originalkarte macht man sie vor dem Wechsel, auf den Karten der anderen Firmware (nicFW950, Ferrite, Hiram, BARA) gibt man diese an, ohne dass eine neue verlangt wird
- **Bajeton BJ-8300, Firmware-Fenster**: es sagt jetzt, dass die Firmware aktualisiert, vollständig durch die nicht originale Firmware TEMPRA ersetzt und auf das Original zurückgebracht werden kann, mit den Links zum Herunterladen beider Firmware-Dateien
- **Icom ID-31A, ID-51, ID-51 Plus und ID-51 Plus2**: unter den Einstellungen die D-STAR-Rufzeichenlisten (MYCALL, URCALL, Repeater), nur lesbar wie in CHIRP

### Hinweise
- Die Sprachwahl von BARA wurde mit der echten Seite des Autors (BARA 2.2.9, Italienisch: Liste, Download und Prüfsummenkontrolle) und mit einem simulierten Funkgerät geprüft, noch nicht an einem echten Funkgerät. Die D-STAR-Listen sind mit CHIRP verglichen.

## IU0VYT Flash 4.76.0

### Neu
- **Radtel RT-950 Pro mit BARA, Sprachwahl**: im Firmware-Fenster zeigt der neue Kasten «BARA-Sprache» die vom Autor veröffentlichten Sprachen, lädt von dessen Seite die Firmware der gewählten Sprache und ihre Textdatei, prüft sie mit den SHA-256-Prüfsummen des Autors und lässt das Funkgerät nach der Aktualisierung die Sprachtexte schreiben; auch eine bereits geladene .ext.bin-Datei lässt sich verwenden
- **Firmware der RT-950 Pro**: die Links «Wo man die Firmware herunterlädt» aller Karten (Original, nicFW950, Ferrite, Hiram, BARA) enthalten jetzt auch die BARA-Seite
- **Einstellungen**: neu für Kenwood TH-D74, TH-D75 und TM-D750 sowie für Radioddity DB40-G

### Hinweise
- Die BARA-Sprachwahl ist mit einem simulierten Funkgerät und mit den echten Dateien des Autors (BARA 2.2.7, Englisch und Italienisch) geprüft, noch nicht an einem echten Funkgerät. Das Programm enthält keine BARA-Dateien und verbreitet sie nicht weiter: Es lädt sie auf deinen Wunsch von der Seite des Autors. Die neuen Einstellungen sind mit CHIRP verglichen.

## IU0VYT Flash 4.75.0

### Neu
- **Radtel RT-950 Pro mit der Firmware BARA**: neue Registerkarte «RT-950 Pro (Firmware BARA)»: Kanäle 1 bis 960, Einstellungen (einschließlich der Zonennamen), automatische Erkennung mit «Identifizieren» und Firmware; BARA wird mit ihrer .btf-Datei aktualisiert und nach denselben Regeln wie bei den anderen Registerkarten gegen die Original-Firmware, nicFW950, Ferrite und Hiram getauscht; vom eingeschalteten Gerät mit BARA bringt das Programm es selbst in den Bootloader
- **Relaisarchiv**: das seitliche Bearbeitungsfeld wird mit der neuen Schaltfläche «✕ Feld schließen», die unten im Feld immer sichtbar ist, oder mit der Esc-Taste geschlossen; es öffnet sich wieder mit einem Klick auf ein Relais der Liste

### Hinweise
- Die Registerkarte BARA ist mit einem simulierten Funkgerät und mit den echten Firmware-Dateien (BARA 2.2.7) geprüft, noch nicht an einem echten Funkgerät: zuerst nur lesen. Die Texte von BARA in anderen Sprachen als Englisch werden weiterhin mit dem Programm BARA App des Autors geladen.

## IU0VYT Flash 4.74.0

### Neu
- **Bajeton BJ-8300, Firmware**: das Update, das in 4.73.0 nicht startete («das Funkgerät hat sich nicht im Aktualisierungsmodus gemeldet»), ist korrigiert: Ist das Funkgerät von Hand im Aktualisierungsmodus (Einschalten mit gedrückten beiden seitlichen PTT-Tasten), sendet das Programm ihm jetzt den Startbefehl, wie das Programm des Herstellers; das gilt zum Aktualisieren, zum Installieren von TEMPRA und zur Rückkehr zur Original-Firmware

### Hinweise
- Die Korrektur ist an einem simulierten Funkgerät und mit den beiden echten Firmware-Dateien (Original V0.12 und TEMPRA V4.6T) geprüft, noch nicht am echten Gerät.

## IU0VYT Flash 4.73.0

### Neu
- **Bajeton BJ-8300 mit TEMPRA, «Identifizieren»**: ein Funkgerät mit der TEMPRA-Firmware wird jetzt automatisch erkannt, bei jeder Kabelgeschwindigkeit (460800, 115200, 57600 Baud), und seine Registerkarte öffnet sich; mit der Registerkarte der Original-Firmware wird ein TEMPRA-Gerät nicht mehr versehentlich gelesen: Das Programm nennt die richtige Registerkarte
- **Bajeton BJ-8300, Firmware**: das Funkgerät gelangt nur von Hand in den Aktualisierungsmodus (Einschalten mit gedrückten beiden seitlichen PTT-Tasten): Das Fenster führt jetzt nur noch durch dieses Verfahren, zum Aktualisieren, zum Installieren von TEMPRA und zur Rückkehr zur Original-Firmware
- **TEMPRA**: zu den Einstellungen gehören jetzt auch APRS-Rufzeichen, Empfänger und letzte Nachricht, die letzte Morse-Nachricht, der Kanal von C und der VFO von C
- **Quansheng UV-K1 / UV-K5 V3 mit der deltafw-Firmware**: neue Registerkarte: Kanäle, Grundeinstellungen, automatische Erkennung und Laden der .bin-Datei von deltafw; die Rückkehr zum Original oder zu einer anderen Firmware funktioniert wie in den anderen Registerkarten
- **Relaisarchiv**: die Spalte «Locator» bleibt sichtbar, wird aber nicht mehr in der Zeile bearbeitet: Der Locator wird im Seitenbereich des Relais korrigiert

### Hinweise
- Die Neuerungen sind an simulierten Funkgeräten geprüft (TEMPRA auch mit dem CHIRP-Modul seines Autors, deltafw anhand der Firmware-Quellen), noch nicht an echten Geräten: zuerst nur lesen.

## IU0VYT Flash 4.72.0

### Neu
- **Relais-Archiv**: neue Spalte «Locator» in der Tabelle des Archivs und im Fenster «Relais in das Archiv importieren»; der Locator lässt sich per Doppelklick von Hand korrigieren, auch vor dem Import
- **Bajeton BJ-8300 mit der Firmware TEMPRA**: neue Registerkarte für die nicht originale Firmware von tempraturbo (V3.8T bis V4.6T): Kanäle, 16 Bänke (Spalte «Bänke»: ein Kanal kann in mehreren Bänken sein), Namen der Bänke und Einstellungen; Aktualisierung von TEMPRA und Rückkehr zur Original-Firmware mit den .anc-Dateien
- **Eine Registerkarte für jede nicht originale Firmware**: Quansheng UV-K5 / UV-K6 / UV-5R Plus mit F4HWN, mit egzumer und mit IJV V3, UV-K1 / UV-K5 V3 mit F4HWN Fusion und mit IJV V4, V5, V6, TIDRADIO TD-H8 mit der Modifikation von nicsure: jede Registerkarte verwaltet Kanäle, Einstellungen und Firmware ihrer eigenen Firmware
- **Kenwood TM-D710 und TM-D710G im «Clone-Modus»**: Einstellungen des Funkgeräts (66 Einträge)

### Hinweise
- Die Registerkarte TEMPRA ist an einem simulierten Funkgerät und mit dem Modul ihres Autors für CHIRP geprüft (dieselben Bytes über das Kabel), noch nicht an einem echten Funkgerät: zuerst nur lesen.

## IU0VYT Flash 4.71.0

### Neu
- **Radtel RT-950 Pro mit Ferrite und mit Hiram, „Local zone“**: neue Spalte „Locator“ in der Kanaltabelle: Die Position des Relais (Locator oder Breite und Länge) wird über das Kabel gelesen und geschrieben; daraus bildet das Funkgerät die Zone der nahen Relais. Relais, die aus dem Relais-Archiv übertragen werden, bringen den Locator der Liste mit (zum Beispiel die Spalte „QRA (L)oc“ der Liste von IK2ANE)
- **Einstellungen von Ferrite und Hiram**: neuer Eintrag „Feste Position“ (Locator oder Koordinaten), den das Funkgerät ohne GPS-Empfang verwendet; der Eintrag der „Local zone“ (Aus, 10, 20, 30, 50, 80 km) trägt jetzt diesen Namen
- **OpenGD77**: dieselbe Spalte „Locator“ für die Position des Relais, die die Firmware in jedem Kanal führt

### Hinweise
- Die Position der Kanäle ist an simulierten Funkgeräten geprüft und noch nicht an einem echten Funkgerät erprobt: zuerst nur lesen.
