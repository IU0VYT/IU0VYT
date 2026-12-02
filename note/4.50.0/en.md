# IU0VYT Flash 4.50.0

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

Release page on GitHub, with the download: [V.4.50.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0)

IU0VYT Flash V.4.50.0 for Microsoft Windows 10/11

### What's new
- **"Identify" with a port that does not open**: the search now stops at once and says why. Before, it ran through all the attempts in an instant and ended with "No radio recognised after 175 attempts (0 s)" (cable on a USB hub, reported by a user). "Stop" now also stops a search that is waiting for the port: before, it answered that writing cannot be interrupted.
- **Texts left in Italian in the other languages**: fixed the message "No radio recognised…", which in English and in the other languages stayed half in Italian (reported by a user).
- **Baofeng UV-5R5**: it is now among the models of the "UV-5RX (5RX)" tab, with which a user read and wrote it.
- **Mobile radios, 33 new models with the CHIRP drivers (channels and settings)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 and GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 and KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (also the VOX versions), Midland DBR2500 and Yedro YC-M04VUS.
- **Kenwood, 6 new mobile radios**: TM-271, TM-281, TM-471, TM-V71, TM-D710 and TM-D710G, programmed one channel at a time through the PC port (channels only).
- Gallery: 744 models of 58 brands (694 with channels, 633 with settings).

### Notes
- None of the new models has been tested on a real radio: read only at first. Radios that identify themselves as another model of the same family are chosen by hand.
- Kenwood TM-V71 / TM-D710: reading the 1000 channels takes a few minutes.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 986 structure comparisons and 413 reads / writes identical to CHIRP.
