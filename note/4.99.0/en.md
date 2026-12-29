# IU0VYT Flash 4.99.0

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

Release page on GitHub, with the download: [V.4.99.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0)

IU0VYT Flash V.4.99.0 for Microsoft Windows 10/11

### What's new
- **Retevis RT27 (PMR446)**: new card, worked out from the manufacturer's program: 16 channels with power, bandwidth, tones and scan. The last three bytes of every channel depend on the factory calibration of the radio and are computed the way the manufacturer's program does: for this reason a file can be written only to the radio it was read from. The other settings and the calibration are not touched.
- **Passwords among the settings, as in CHIRP**: Kenwood TM-D710 and TM-D710G in clone mode: power-on password and its switch, which turns itself off when the password is empty. Baofeng K6 / K63 and Radtel RT-880G: power-on password (the switch was already there).
- Gallery: 892 models of 64 brands (843 with channels, 757 with settings).

### Notes
- The RT27 card and the new items have not been tested on real radios yet: read only at first.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
