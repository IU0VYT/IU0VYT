# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Release-Seite auf GitHub (auf Englisch), mit dem Download: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 für Microsoft Windows 10/11

### Neu
- **Retevis RT80: neues Funkgerät, nur lesend**: Frequenzen, Töne und Kanalnamen werden gelesen, zum Speichern oder Kopieren auf ein anderes Funkgerät; das Schreiben bleibt aus. Protokoll aus dem Herstellerprogramm ermittelt.
- **DMR-Kanäle: Color Code, Slot und Kontakt für alle Familien**: die drei Spalten gibt es jetzt auch für Baofeng RD-5R, DM-1801, DR-1801UV und DM-32UV, OpenGD77 und OpenUV380, die AnyTone-Familie und BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 und P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Ein Kontakt, der im Funkgerät fehlt, wird hinzugefügt.
- **Neue Spalte «RX-Gruppen»**: die Gruppen, die ein DMR-Kanal hört, als durch Kommas getrennte Nummern, für TYT-Geräte und ihre Zwillinge (MD-UV380, MD-380 und die anderen), Baofeng RD-5R und DM-1801, Retevis HD1 und HD2; fehlende Listen und Kontakte werden hinzugefügt. Das Menü «Sortieren» sortiert auch nach Gruppen.
- **Retevis RT73 und Radioddity DB25-D**: Kontakt der DMR-Kanäle und Prüfsummen beim Lesen und Schreiben, an Speichern echter Funkgeräte überprüft.
- **Retevis HD1 und HD2**: unter den Einstellungen jetzt auch die weiteren DMR-IDs; bei der HD1 wartet das Schreiben 10 Sekunden nach dem Neustart des Funkgeräts.
- **Tabellenexport und DR-1801UV**: Excel- und CSV-Dateien enthalten jetzt auch die DMR-Spalten; bei der DR-1801UV entsteht ein neuer DMR-Kanal mit Slot 1.
- Galerie: 902 Modelle von 64 Marken (851 mit Kanälen, 771 mit Einstellungen).

### Hinweise
- Die neuen Spalten und die RT80 sind noch nicht an echten Funkgeräten getestet: zuerst nur lesen; nach dem ersten Schreiben Kanäle, Kontakte und Listen am Funkgerät prüfen.
- Unabhängiges Programm, nicht mit den Funkgeräteherstellern verbunden.
- Bestandene Tests: vollständige Suite, einschließlich der Byte-für-Byte-Vergleiche mit CHIRP.
