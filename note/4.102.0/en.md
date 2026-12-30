# IU0VYT Flash 4.102.0

<div align="center">
<table>
<tr>
<td align="center"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub><b>English</b></sub></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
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

Release page on GitHub, with the download: [V.4.102.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0)

IU0VYT Flash V.4.102.0 for Microsoft Windows 10/11

### What's new
- **Firmware window**: when a job ends it stays open, with the «↩ Back to firmware management» and «Close» buttons: in multi-step procedures (for example towards Ferrite) you no longer have to reopen it after every step. The «📡 Install the SSB module…» button is also shown from the starting tab, when you choose to replace the firmware with Ferrite or Hiram.
- **Kenwood TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700: radio settings**: 31 items for the TH-F6A and TH-F7E, 13 for the TH-G71, 69 for the TH-D7, 92 for the TH-D7G and 115 for the TM-D700, read and written with PC commands. When writing, the program sends only the items that changed; if the radio does not answer the settings commands, the channels are read anyway.
- **Baojie BJ-UV55: radio settings**: 64 items.
- **Baofeng BF-T9 and Retevis H777D (PMR and FRS): radio settings**: 14 items for the BF-T9 and 20 for the H777D, worked out from the manufacturer's programs. On the H777D they are written only after reading the radio.
- Gallery: 895 models of 64 brands (844 with channels, 769 with settings).

### Notes
- The new settings have not been tested on real radios yet: first read only, then a single harmless item (for example the key beep).
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
