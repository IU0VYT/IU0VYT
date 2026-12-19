# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 für Microsoft Windows 10/11

### Neu
- **Ferrite und Hiram: SSB-Modul aus den echten Radtel-Dateien**: „SSB-Modul installieren…“ korrigiert: Mit allen Original-.BTF-Dateien (V0.27, V0.29, V0.30) kam die Meldung, das SSB-Modul sei nicht in der Datei. Die Dateien von Radtel enden mit einem kurzen Block, und das Programm verwarf sie vor der Suche. Jetzt wird das Modul gefunden; eine Datei, die nicht für das RT-950 Pro ist, hat eine eigene Meldung. Dieselbe Korrektur bei der Rückkehr zur Originalfirmware von Ferrite und Hiram
- Galerie: 816 Modelle von 64 Marken (766 mit Kanälen, 680 mit Einstellungen).

### Hinweise
- Erfolgreich an einem echten RT-950 Pro getestet: mit Hiram die Installation des SSB-Moduls, die Zonen und die Rückkehr zur Originalfirmware V0.30; mit Ferrite die Installation des SSB-Moduls.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Vollständige Testreihe bestanden: allgemeiner Teil; 1225 Strukturvergleiche und 507 mit CHIRP identische Lese- / Schreibvorgänge.

---

Diese Version enthält auch die Neuerungen der Versionen 4.47.0 bis 4.66.0, die keine eigene stabile Veröffentlichung hatten. Hier sind sie, von der neuesten an.

## IU0VYT Flash 4.66.0

### Neu
- **Ferrite und Hiram: Zonen**: Spalte „Zone“ in der Kanaltabelle, Fenster „Zonennamen“, das Zonen hinzufügt, umbenennt und entfernt, Schaltfläche „Zone zuweisen…“ für mehrere Kanäle auf einmal; die Zonen werden mit den Kanälen gelesen und geschrieben. Behebt, dass ein vom Programm geschriebener Kanal auf dem Display des Funkgeräts erst erschien, wenn man ihm eine Zone gab (getestet am RT-950 Pro mit Hiram)
- **Ferrite und Hiram: SSB-Modul**: Schaltfläche „SSB-Modul installieren…“ im Firmware-Fenster: Das Programm entnimmt es deiner eigenen Original-.BTF-Datei von Radtel und übergibt es dem eingeschalteten Funkgerät, das es prüft und aufbewahrt; ohne das Modul empfängt das Funkgerät nur AM und FM
- **Firmware-Fenster des RT-950 Pro**: mit Hiram nennen Schaltflächen, Hinweise und das Bestätigungswort Hiram statt Ferrite; neue Schaltfläche, um die vollständige Kopie des Speichers auch in einem anderen Ordner zu speichern

### Hinweise
- Zonen und SSB-Modul wurden noch nicht an einem echten Funkgerät getestet: Lies zuerst das Funkgerät aus und bewahre die Kopie auf.

## IU0VYT Flash 4.65.0

### Neu
- **Radtel RT-950 Pro mit der Hiram-Firmware**: neue Karte „RT-950 Pro (Firmware Hiram)“, automatisch erkannt, mit Kanälen, Einstellungen und Firmware-Verwaltung (Aktualisieren, Neu laden, Ersetzen). Die vier Firmwares des Funkgeräts (Radtel-Original, nicFW950, Ferrite, Hiram) lassen sich in jeder Richtung mit demselben geführten Ablauf gegeneinander tauschen; von der Karte einer anderen Firmware aus wird das Funkgerät weder gelesen noch beschrieben
- **Ferrite und Hiram: mehr Einstellungen**: 45 neue Einträge, in Gruppen geordnet: Rufzeichen, Besitzerkarte, Bildschirm, Suchlauf, Position und GPS, APRS, DTMF, KW-Empfänger

### Hinweise
- Hiram wurde nicht an einem echten Funkgerät erprobt: zuerst nur lesen; vor einem Firmware-Wechsel zuerst die vollständige Kopie des Speichers anlegen und dem geführten Ablauf folgen.

## IU0VYT Flash 4.64.0

### Neu
- **Drei neue Funkgeräte mit den CHIRP-Treibern**: Dualband-Mobilgerät Yaesu FT-8000R (50 + 50 Kanäle), Dualband-Mobilgerät Retevis MA1 (999 Kanäle) und GMRS-Repeater Retevis RT97S (16 Kanäle), mit Kanälen und Einstellungen
- **Update-Prüfung**: das Kästchen «Bei jedem Start nach Updates suchen» auf der Karte «Info» bleibt jetzt auch nach dem Schließen des Programms gespeichert; vorher ging die Wahl bei jedem Neustart verloren
- **Datenschutz**: die E-Mail-Adresse eines CHIRP-Autors wurde aus einem Codekommentar entfernt (der Name bleibt)

### Hinweise
- Neue Funkgeräte an simulierten Funkgeräten geprüft und Byte für Byte mit CHIRP verglichen; keines wurde an einem echten Funkgerät ausprobiert: zuerst nur auslesen.

## IU0VYT Flash 4.63.0

### Neu
- **RT-950 Pro, neue Auswahl «Neu laden»**: im Firmware-Fenster spielt «Neu laden», neben «Aktualisieren» und «Ersetzen», die Firmware des Reiters wieder ein (Original, nicFW950 oder Ferrite), auch in derselben Version: so verlässt man die versehentlich geladene Service-Firmware «Backup & Restore» oder behebt ein fehlgeschlagenes Laden
- **Einfachere Firmware-Fenster**: kürzere Erklärungen und Beschriftungen, technische Hinweise und wiederholte Sätze entfernt, einklappbare Kästen für Service-Firmware und Links
- **Hiram und von Ferrite abgeleitete Firmware**: neben den Kanälen werden die mit Ferrite gemeinsamen Einstellungen verwaltet; die unsignierte .ffw-Datei (hiram-tx.ffw) lässt sich über den Ferrite-Reiter laden, mit Warnung und denselben Prüfungen von Prüfsummen und Speicherbereichen
- **Quansheng UV-K5 mit dem Bootloader der Serie 5**: Firmware-Update mit verschlüsselter Übertragung, nach dem vom freien Programm K5TOOL (GNU GPL v3) veröffentlichten Protokoll
- **Datenschutz**: Hinweis im Reiter «Info» und Datei PRIVACY.md: das Programm sammelt keine Daten; die Update-Prüfung beim Start lässt sich abschalten; die Namen der Fehlermelder wurden aus den Code-Kommentaren entfernt

### Hinweise
- Neuerungen an simulierten Funkgeräten geprüft. Die echte Hiram-Datei wurde vom Programm geprüft, aber Hiram und der Bootloader der Serie 5 wurden nicht an einem echten Funkgerät erprobt: zuerst nur lesen.
- Im Paket ist keine Firmware enthalten: die Dateien werden von den Seiten ihrer Autoren heruntergeladen und bleiben unter deren Lizenzen.

## IU0VYT Flash 4.62.0

### Neu
- **RT-950 Pro, alle Firmwares auch in der stabilen Version**: vollständige Speicherkopie und Wiederherstellung, der Wechsel zwischen Original-Firmware, nicFW950 und Ferrite sowie das Schreiben der Teile der .ffw-Datei sind keine Testfunktionen mehr: der Autor hat sie am 15.12.2026 an einem echten RT-950 Pro erprobt, alle gelangen beim ersten Versuch
- **Firmware-Fenster des RT-950 Pro**: Erklärung neben der Schaltfläche für die Teile von Ferrite (sie wird nach der Wahl der .ffw-Datei aktiv), Warnung zur Service-Firmware «Backup & Restore» (nicht ohne Bedarf laden, und wie man Abhilfe schafft), aktualisierte Hinweise zur .ffw-Datei
- **Von Ferrite abgeleitete Firmwares (zum Beispiel Hiram)**: das Funkgerät wird als «inoffizieller Build» erkannt und nur die Kanäle werden verwaltet; Einstellungen werden weder gelesen noch geschrieben, weil sie an anderen Stellen liegen können. Eine nicht vom Autor von Ferrite signierte .ffw-Datei wird nicht geladen
- **Sicherungskopien**: neue Schaltfläche «Sicherungskopie exportieren…» im Kabelfenster: sie speichert ein Duplikat einer Kopie an einem Ort deiner Wahl, zurückgelesen und verglichen; das Original bleibt in seinem Ordner
- **Übersetzungen und Lizenzen**: alle Texte des Firmware-Fensters des RT-950 Pro sind jetzt in die 12 Sprachen übersetzt; AUTOREN_UND_LIZENZEN sagt genau, was aus den Projekten nicFW950, Ferrite, Hiram und K5TOOL stammt (nur technische Fakten, kein Code) und dass Ferrite unter der Lizenz PolyForm Noncommercial steht. Quansheng: ein Funkgerät mit einem Bootloader der Serie 5 wird erkannt und das Programm hält mit einer klaren Meldung an

### Hinweise
- Die Funktionen des RT-950 Pro hat der Autor mit der 4.61.0 an einem echten Funkgerät erprobt (Original-Firmware V0.30, nicFW950, Ferrite 0.9.12). Die Neuerungen dieser Version (von Ferrite abgeleitete Firmwares, Export der Kopien, Bootloader der Serie 5) sind an simulierten Funkgeräten geprüft: Hiram wurde nicht an einem echten Funkgerät erprobt.
- Im Paket ist keine Firmware enthalten: die Dateien werden von den Seiten ihrer Autoren heruntergeladen und bleiben unter deren Lizenzen.

## IU0VYT Flash 4.61.0

### Neu
- **RT-950 Pro, Wiederherstellung der vollständigen Speicherkopie**: sie gelingt beim ersten Versuch. Die Schlusskontrolle der Blöcke erfolgt jetzt direkt nach dem Schreiben: Vorher kam sie nach einer Wartezeit, in der die Service-Firmware auf ihre Anfangsgeschwindigkeit zurückfiel, und das Funkgerät schien nicht zu antworten (Funktion der Testversionen)
- **RT-950 Pro mit Ferrite**: „Identifizieren“ und die automatische Erkennung erkennen das Funkgerät; vorher musste der Reiter von Hand gewählt werden und es erschien der Hinweis „ein Gerät antwortet, lässt sich aber nicht lesen“
- **„Identifizieren“ bei bereits geöffnetem Reiter**: für das RT-950 Pro mit nicFW950 oder Ferrite und für Funkgeräte mit nicFW genügt eine kurze Prüfung, ohne den ganzen Speicher erneut zu lesen
- **Firmware-Fenster des RT-950 Pro**: Kasten zur Service-Firmware „Backup & Restore“ (wann sie nötig ist, wie man sie benutzt, Schaltfläche zum Herunterladen), Links zu den Seiten mit der neuesten Version der Original-Firmware, von nicFW950, Ferrite und der Service-Firmware, Schaltfläche „Protokoll kopieren“; eine Wiederherstellung gilt nur für einen Firmware-Wechsel

### Hinweise
- Die Wiederherstellung der vollständigen Kopie und die Schritte mit Ferrite bleiben Testfunktionen. Der Autor hat sie mit 4.60.0 an einem echten RT-950 Pro ausprobiert; die Korrekturen dieser Version sind an simulierten Funkgeräten geprüft, die sich wie das echte verhalten.
- Die neuen Texte des Firmware-Fensters sind auf Italienisch und Englisch.

## IU0VYT Flash 4.60.0

### Neu
- **Radtel RT-950 Pro mit Ferrite 0.9.12**: Fehler „unbekannte Version des Funkgeräts“ behoben, der bei jeder Verbindung von der Ferrite-Karte aus erschien (Kanäle, Einstellungen, Teile der .ffw-Datei)
- **RT-950 Pro, Wiederherstellung der vollständigen Speicherkopie**: sie endet nicht mehr beim ersten Versuch mit einem Fehler. Die Service-Firmware bestätigt das abschließende Speichern nicht: Das Programm liest jetzt alle geschriebenen Blöcke zurück, prüft sie und schließt selbst ab (Funktion der Testversionen)
- **RT-950 Pro, Firmware-Wechsel in den Testversionen**: Original-Firmware, nicFW950 und Ferrite in allen Richtungen, mit schrittweise geführtem Ablauf, kleinen „i“-Schaltflächen für eine kurze Erklärung und einer vom Programm geprüften vollständigen Speicherkopie vor jedem Wechsel, an dem Ferrite beteiligt ist. In den stabilen Versionen bleibt der Wechsel zwischen Original und nicFW950

### Hinweise
- Die Wechsel mit Ferrite und die Wiederherstellung der vollständigen Kopie sind Testfunktionen: Sie erscheinen nur in Testversionen und sind an simulierten Funkgeräten geprüft; die Tests am echten Funkgerät laufen.
- Die neuen Texte der Testfunktionen sind auf Italienisch und Englisch.

## IU0VYT Flash 4.59.0

### Neu
- **Radtel RT-950 Pro, geführter Firmware-Wechsel**: im Firmware-Fenster führt «Ersetzen» jetzt Schritt für Schritt zwischen Original-Firmware und nicFW950: was vor dem Laden zu tun ist (Kanäle und Einstellungen sichern, vollständige Speicherkopie empfohlen, Original-.BTF-Datei bereithalten) und was danach; der Ladevorgang startet erst, wenn alle Zeilen abgehakt sind. Der Wechsel zu Ferrite bleibt den Testversionen vorbehalten; über den Ferrite-Tab lässt sich die Firmware nur aktualisieren, und für den Rückweg verweist das Programm auf Ferrite Console des Autors
- **Alternative Listen von 5 auf 10**: im Relais-Archiv steigt die Zahl der speicherbaren Adressen neben der von IK2ANE von 5 auf 10, im Fenster «Alternative Listen» und im Auswahlmenü der Adresse; bereits gespeicherte bleiben an ihrem Platz
- **Yaesu FT-70DR / FT-70DE an CHIRP vom Dezember 2026 angeglichen**: digitale C4FM-Kanäle, gekreuzte Töne (DCS nur beim Senden, Ton / DCS, DCS / Ton), Kanalname wird nur bei Änderung neu geschrieben, Bänke werden wie vom Funkgerät behandelt und 13 Einstellungen mehr (insgesamt 51)

### Hinweise
- Der geführte Firmware-Wechsel der RT-950 Pro folgt den Angaben der Firmware-Autoren, wurde aber nicht an einem echten Funkgerät erprobt.
- Yaesu FT-70D: durch Vergleich mit CHIRP und mit einem simulierten Funkgerät geprüft, nicht an einem echten Gerät: zuerst nur auslesen.

## IU0VYT Flash 4.58.0

### Neu
- **Alternative Listen im Relaisarchiv**: in «Relais in das Archiv importieren» lassen sich bis zu 5 andere Adressen als die von IK2ANE speichern, jede mit einer freiwilligen Bezeichnung (30 Zeichen) und einem nummerierten Platz; eine Adresse wird nur gespeichert, wenn sie funktioniert, und ein belegter Platz wird erst nach Bestätigung überschrieben. Die gespeicherten Adressen erscheinen im Auswahlmenü und im Fenster der neuen Schaltfläche «Alternative Listen»
- **Radtel RT-950 Pro, eine Firmware pro Karte**: die drei Karten (Original-Firmware, nicFW950, Ferrite) haben jeweils «Firmware aktualisieren»: Man aktualisiert die Firmware der Karte oder ersetzt sie durch eine der beiden anderen, und das Programm prüft, ob die gewählte Datei die richtige ist
- **Fünf Handfunkgeräte und ein Mobilgerät mit den CHIRP-Treibern**: Boristone BR-3, Weierwei VEV-V8 Plus und VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) und das Mobilgerät BridgeCom BCM-220; Einstellungen für BR-3, KG-UV96G und BCM-220
- **Angleichung an CHIRP vom Dezember 2026**: Kenwood TM-D750 (Band des Kanals so geschrieben, wie das Funkgerät es erwartet), Wouxun KG-WV50 (Position der Kanäle) und KG-UV8D-Familie (gelöschte Kanäle wie bei Geräten ab Werk)

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.
- Yaesu FT-70D: noch nicht an die Dezember-Änderungen des CHIRP-Treibers angeglichen; verhält sich wie in Version 4.57.

## IU0VYT Flash 4.57.0

### Neu
- **Fünf Mobilgeräte mit den CHIRP-Treibern**: AnyTone AT-5888UV III (750 Kanäle), Retevis RA87 (GMRS, zwei Seiten mit je 100 Kanälen), BTECH UV-50X3 (zwei Seiten mit je 500 Kanälen), Yaesu FTM-300DR und FTM-150E (999 Kanäle, die Kopie wird am Funkgerät gestartet)
- **Einstellungen für alle fünf**: mit den Einträgen von CHIRP; die heiklen Einträge (Bandgrenzen, Sperren des Funkgeräts, Einschaltpasswort) bleiben außen vor

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.56.0

### Neu
- **Acht Mobilgeräte mit den CHIRP-Treibern**: Luiton LT-725UV, Baojie BJ-218 (auch Zastone und Hesenate) und BJ-318 (128 Kanäle pro Band), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus und KG-UV920P-A (999 Kanäle), Retevis RT98 (199 Kanäle, auch in den Versionen PMR446 und Freenet)
- **Einstellungen für sieben dieser Funkgeräte**: alle außer dem Baojie BJ-318, mit den Einträgen von CHIRP; die heiklen Einträge (Bandgrenzen, Sperren des Funkgeräts, Werksdaten) bleiben außen vor

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.55.0

### Neu
- **Acht Mobilgeräte mit den CHIRP-Treibern**: TYT TH-7800 und TH-9800 (800 Kanäle), Kenwood TM-D750 (1000 Kanäle, auch D-STAR), Yaesu FTM-350 (501 Kanäle pro Seite), Alinco DR-735T / DR-735E (1000 Kanäle), Retevis RA86 (GMRS, 99 Kanäle), Baojie BJ-9900 (128 Kanäle pro Seite) und Zastone ZT-D9000 (512 Kanäle)
- **Einstellungen für zehn weitere Funkgeräte**: TYT TH-7800 und TH-9800, Retevis RA86 und RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 und FTM-350 (APRS-Rufzeichen), mit den Einträgen von CHIRP

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.54.0

### Neu
- **Yaesu-Mobilgeräte mit den CHIRP-Treibern**: FT-2800M (200 Kanäle), FT-2900 / FT-1900 (200 Kanäle; eine einzige Karte für die Versionen R, E und mit erweitertem Sendebereich: das Programm merkt sich die beim Lesen vom Funkgerät gemeldete Version und verwendet sie beim Schreiben), FT-8100R (99 VHF- und 99 UHF-Kanäle), FT-90R (180 Kanäle), FTM-3200D und FTM-7250D (199 Kanäle, analoger Teil); das Klonen wird am Funkgerät gestartet
- **Icom IC-2730A / IC-2730E und Wouxun KG-WV50 mit den CHIRP-Treibern**: Kanäle des Icom-Dualband-Mobilgeräts und des Wouxun-Handfunkgeräts (Namen mit bis zu 12 Zeichen, auch auf Chinesisch)
- **Korrektur**: mit der Firmware F4HWN Fusion 5.x (Quansheng UV-K1 und UV-K5 V3) führt das Verschieben eines Kanals nicht mehr zu einem Programmfehler (Fehler seit 4.15 vorhanden)

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.53.0

### Neu
- **Icom-Mobilgeräte mit den CHIRP-Treibern**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 und ID-5100: Kanäle, dazu die Einstellungen des IC-2300H und die D-STAR-Rufzeichenlisten von IC-2200H, IC-2820H und ID-800H; alle drei Speichergrößen des ID-5100 (je nach Firmware) lassen sich auslesen
- **Yaesu-Mobilgeräte mit den CHIRP-Treibern**: FT-1802M (200 Kanäle) und FT-1500M (130 Kanäle); das Klonen wird am Funkgerät gestartet
- **Automatische Identifizierung**: lässt sich der Anschluss des Kabels nicht öffnen (fehlender Kabeltreiber, Anschluss von einem anderen Programm belegt), startet die Suche nicht mehr ständig neu: der Status meldet, dass sich der Anschluss nicht öffnen lässt, das Diagnoseprotokoll läuft nicht mehr voll und die Suche geht von selbst weiter, sobald der Anschluss wieder verfügbar ist

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.52.0

### Neu
- **Mobilgeräte mit den CHIRP-Treibern**: AnyTone AT-5888UV (auch Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E und Jetstream JT270M / JT270MH (auch mit zwei Bänken zu 99 Kanälen), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 und TK-860 / TK-862 / TK-868, Yaesu FT-8800 (Zweiband, 1024 Kanäle), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: GMRS-Mobilgerät, nicht in CHIRP: Kanäle und Namen aus der Hersteller-Software
- **Programmierpasswort aus dem Kabelfenster**: für Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo und Baofeng DR-1801UV: Der Benutzer gibt es ein und das Programm sendet es an das Funkgerät, wie es die Hersteller-Software tut; beim TD-M11 kann es auch in den Einstellungen gesehen, geändert und entfernt werden
- **Korrektur**: das Verschieben eines Kanals bei TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 und Explorer QRZ-1 verursacht keinen Programmfehler mehr (ein Fehler seit Version 4.2)

### Hinweise
- Keines der neuen Funkgeräte wurde an echter Hardware getestet: zuerst nur lesen.

## IU0VYT Flash 4.51.0

### Neu
- **Kenwood-Mobilgeräte**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (Kanäle und 24 Einstellungen) sowie TK-7102, TK-8102, TK-7108, TK-8108 (Kanäle und 8 Einstellungen), mit den CHIRP-Treibern
- **Radtel RT-950 Pro mit Ferrite**: 34 Einstellungen werden gelesen und geschrieben (das Funkgerät prüft sie); die Update-Datei .ffw lässt sich im Firmware-Fenster öffnen, Signatur des Autors und Prüfsummen werden kontrolliert
- **Programmierpasswort**: beim Baofeng DM-32UV hält es Lesen und Schreiben nicht mehr auf; bei der Radioddity-GM-30-Familie versucht das Programm fortzufahren und stoppt nur, wenn das Funkgerät selbst nicht weitermacht
- **Nur in Testversionen**: für das RT-950 Pro: Wiederherstellen der vollständigen Speicherkopie und Schreiben der Ferrite-Teile: experimentelle Funktionen, noch nicht an einem echten Funkgerät erprobt

### Hinweise
- Keines der neuen Funkgeräte und keine der neuen Funktionen wurde an echter Hardware erprobt: zuerst nur lesen.
- Die .ffw-Datei wurde noch nicht mit einer echten Datei des Ferrite-Autors geöffnet; die experimentellen Funktionen des RT-950 Pro haben ihre Texte nur auf Englisch.

## IU0VYT Flash 4.50.0

### Neu
- **„Identifizieren“ mit einem Anschluss, der sich nicht öffnen lässt**: die Suche bricht sofort ab und nennt den Grund. Bisher lief sie in einem Augenblick durch alle Versuche und endete mit „Kein Funkgerät erkannt nach 175 Versuchen (0 s)“ (Kabel an einem USB-Hub, von einem Benutzer gemeldet). „Abbrechen“ beendet jetzt auch eine Suche, die auf den Anschluss wartet: Bisher kam die Antwort, das Schreiben lasse sich nicht unterbrechen.
- **Italienische Texte in den anderen Sprachen**: die Meldung „Kein Funkgerät erkannt…“ blieb zur Hälfte italienisch und ist korrigiert (von einem Benutzer gemeldet).
- **Baofeng UV-5R5**: gehört jetzt zu den Modellen des Tabs „UV-5RX (5RX)“, mit dem ein Benutzer es ausgelesen und beschrieben hat.
- **Mobilfunkgeräte, 33 neue Modelle mit den CHIRP-Treibern (Kanäle und Einstellungen)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 und GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 und KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (auch die VOX-Versionen), Midland DBR2500 und Yedro YC-M04VUS.
- **Kenwood, 6 neue Mobilfunkgeräte**: TM-271, TM-281, TM-471, TM-V71, TM-D710 und TM-D710G, Kanal für Kanal über die PC-Buchse programmiert (nur Kanäle).

### Hinweise
- Keines der neuen Modelle wurde an einem echten Funkgerät getestet: zuerst nur auslesen. Funkgeräte, die sich wie ein anderes Modell derselben Familie melden, werden von Hand gewählt.
- Kenwood TM-V71 / TM-D710: Das Auslesen der 1000 Kanäle dauert einige Minuten.

## IU0VYT Flash 4.49.0

### Neu
- **Radtel RT-950 Pro mit der Firmware nicFW950 (Versionen 4, 5 und 6)**: die Karte verwendet jetzt die Daten dieser Firmware (Position der Kanäle, Leistungsstufen, automatische Bandbreite, Verbindung) und hat eine eigene Einstellungstabelle. Vorher wurden die Kanäle dieser Versionen nicht richtig gelesen. Das RT-880 mit nicFW880 ändert sich nicht.
- **Radtel RT-950 Pro mit der Firmware Ferrite**: neue, experimentelle Karte zum Lesen und Schreiben der Kanäle (bis zu 4000). Sie wird von Hand gewählt.
- **Radtel RT-950 Pro, vollständige Kopie des Speichers (4 MiB)**: neue Schaltfläche im Firmware-Fenster, zu verwenden mit der Firmware «Backup & Restore» des Autors von nicFW. Sie speichert eine .950spi-Datei. Nur Lesen: Das Zurückschreiben gibt es noch nicht.
- **Firmware des Autors von nicFW für das RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» und die Test-Firmware werden erkannt und beschrieben.
- **Retevis, 4 neue Modelle aus den Herstellerprogrammen**: H777D in den Versionen FRS und PMR (16 Kanäle mit Namen), RT22MAX (14 Kanäle, 7 Einstellungen und das Programmierpasswort bei den Einstellungen), RT7 (16 Kanäle und 15 Einstellungen).
- **«Identifizieren» von Hand gestartet, wenn die Karte des Funkgeräts schon offen ist**: das Programm liest nicht mehr den ganzen Speicher neu: Es macht eine kurze Prüfung und meldet, dass das Funkgerät bereits identifiziert ist (am Bajeton BJ-9000 gesehen und getestet). Neue Schaltfläche «Bereits erkannte Funkgeräte vergessen».
- **Automatische Identifizierung**: wenn ein Funkgerät geantwortet hat und das Programm das Modell sucht, erscheint der Hinweis «Funkgerät erkannt: Modell wird gesucht. Bitte warten.».

### Hinweise
- Die Neuerungen für das RT-950 Pro (nicFW950, Ferrite, vollständige Kopie) wurden nicht an einem echten Gerät getestet: zuerst nur lesen. Die Firmware «Backup & Restore» darf nur auf dem RT-950 Pro verwendet werden.
- Keines der 4 Retevis-Modelle wurde an einem echten Gerät getestet: zuerst nur lesen. H777D und RT22MAX werden von Hand gewählt («Identifizieren» kann sie nicht unterscheiden).

## IU0VYT Flash 4.48.0

### Neu
- **Schreiben nach der Sicherungskopie**: mit «zuerst das Funkgerät lesen und eine Sicherungskopie speichern» konnte das Schreiben sofort mit «das Funkgerät antwortet nicht» enden. Manche Funkgeräte starten nach jeder Verbindung neu, auch nach reinem Lesen (beobachtet beim Baofeng UV-5R III und UV-5R5, von zwei Benutzern gemeldet). Das Programm wartet jetzt und versucht es erneut, bis das Funkgerät wieder bereit ist (bis zu 45 Sekunden). Die Korrektur gilt für alle Funkgeräte.
- **Sprachen der Oberfläche**: das Italienische entfernt, das in den anderen 12 Sprachen in Fehlermeldungen, in den Titeln der Lese- und Schreibfenster und in der Fortschrittszeile («Lesen… 90%») stehen blieb.
- **Retevis, 8 neue Modelle aus den Herstellerprogrammen**: RT17, RT617, RT67, RT667, RB635 und RT618 (Kanäle und Einstellungen); B3S und B63S (Kanäle und 9 Einstellungen).
- **Programmierpasswort**: es verhindert das Lesen und Schreiben nicht mehr bei Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 und der Familie Baofeng BF-T17 / BF-T18 / GT-18; das Passwort bleibt unverändert.
- **Baofeng UV-5R5**: jetzt in der Modellliste, unter der Karte UV-5R.

### Hinweise
- Die Korrektur des Schreibens nach der Sicherungskopie wurde mit simulierten Funkgeräten getestet, noch nicht an einem echten Gerät.
- Keines der 8 Retevis-Modelle wurde an einem echten Gerät getestet: zuerst nur lesen. B3S und B63S antworten wie ein Baofeng UV-5R: die Karte muss von Hand gewählt werden.

## IU0VYT Flash 4.47.0

### Neu
- **Retevis, 24 neue Modelle, aus den Programmen des Herstellers ermittelt**: B3B, B63B, RT22P, RT622P, RB666, RB666P (gleicher Kanalspeicher wie die neue Version des H777); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (T18-Familie); RB65, RB66, RB66P (eine Frequenz und ein Ton pro Kanal). Verbindung, Lesen und Schreiben sind von Grund auf neu geschrieben und mit den Werksdatendateien der Programme geprüft. RB66 und RB66P sowie RB669, RT68H und RT668H antworten mit demselben Kürzel: Die richtige Karte muss von Hand gewählt werden.
- **Einstellungen der 24 Retevis-Modelle**: insgesamt 241 Einträge (Squelch, Sendezeitbegrenzung, VOX, Suchlauf, Sprachansage, Batteriesparfunktion, Tastenton, Seitentasten…). Angeboten werden nur die Einträge, die das Programm des Modells anzeigt; die Werte der 24 Werksdateien sind alle zulässige Auswahlen.
- **Programmierpasswort**: bei den 24 Retevis-Modellen und bei der neuen Version des Retevis H777 verhindert es weder das Lesen noch das Schreiben, wie in CHIRP (das Programm des Herstellers hält dagegen an, wenn das Passwort nicht das vom Benutzer eingegebene ist). Es ist ein Eintrag der Einstellungen, im Klartext: Man kann es sehen, ändern und entfernen. Länge und Zeichen entsprechen dem Programm des Herstellers: 6 Zeichen (3 bei RB45, RB645, RB47 und RB66; 4 bei RB66P), Ziffern und Buchstaben (nur Ziffern bei RB65 und RB66). Bei B3H, B63H, RB45, RB645, RB66 und RB666, deren Programm das Passwortfeld nicht anzeigt, weist ein Hinweis darauf hin.
- **Einstellungen für Funkgeräte, die bisher nur die Kanäle hatten**: AnyTone-Familie (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 und DMR-6X2 PRO: 27 Einträge, aus den Speicherbeschreibungen von qdmr und dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 und MD-9600, Retevis RT3S und RT82 (die Einträge des Baofeng DM-1701); Radtel RT-880 und RT-950 Pro mit der Firmware nicFW880 / nicFW950 (17 Einträge, aus der Dokumentation des Autors); TID TD-UV68 (die Einträge des TD-H8); Radtel RT-890 mit der M7OCM-Firmware (53 Einträge).
- **Testversionen**: Eine Kopie mit einer höheren Nummer als die letzte veröffentlichte stabile Version zeigt eine Warnleiste («Testversion (Betatest)…») und bietet – nur sie – die nächste Testversion an, die immer von GitHub heruntergeladen wird. Wer die stabile Version verwendet, sieht keine Testversionen.

### Hinweise
- Keines der 24 Retevis-Funkgeräte wurde an echter Hardware getestet, weder die Kanäle noch die Einstellungen: zuerst nur lesen, dann eine einzige harmlose Einstellung. Antwortet das Funkgerät unerwartet, bricht das Lesen mit einer Meldung ab und es wird nichts ins Funkgerät geschrieben.
- Ist bereits ein Programmierpasswort gesetzt, versucht das Programm trotzdem zu lesen und zu schreiben, wie CHIRP: An einem echten Funkgerät wurde das nicht getestet.
- RB66 und RB66P sowie RB669, RT68H und RT668H antworten mit demselben Kürzel: Die richtige Karte muss von Hand gewählt werden.
