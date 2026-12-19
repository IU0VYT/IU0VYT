# IU0VYT Flash 4.67.0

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

Release page on GitHub, with the download: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 for Microsoft Windows 10/11

### What's new
- **Ferrite and Hiram: SSB module from Radtel's real files**: fixed “Install the SSB module…”, which answered “the SSB module is not in this file” with every original .BTF file (V0.27, V0.29, V0.30): Radtel's files end with a short block and the program discarded them before searching. The module is now found; a file that is not for the RT-950 Pro has its own message. Same fix when going back to the original firmware from Ferrite and from Hiram
- Gallery: 816 models of 64 brands (766 with channels, 680 with settings).

### Notes
- The SSB module was found in Radtel's three real files (V0.27, V0.29, V0.30); sending it to the radio has not yet been tested on a real radio.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1225 structure comparisons and 507 reads / writes identical to CHIRP.
