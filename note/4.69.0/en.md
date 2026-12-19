# IU0VYT Flash 4.69.0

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

Release page on GitHub, with the download: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 for Microsoft Windows 10/11

### What's new
- **Security: CodeQL alerts fixed (5/6)**: restoring the RT-950 Pro full memory copy reads only the file chosen by the user, never a path sent with the request; in the test build (Linux) the addresses of the simulated servers are accepted only if they point to this computer; the translation test bench no longer takes folder and language from the command line
- Gallery: 820 models of 64 brands (770 with channels, 684 with settings).

### Notes
- Nothing changes in use: the full memory copy is restored as before.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: general part of the suite; the radio drivers are unchanged from 4.68.0 (comparisons with CHIRP not repeated).

---

This version also includes the news of version 4.68.0, which did not have a stable release of its own. Here it is.

## IU0VYT Flash 4.68.0

### What's new
- **Four new radios with the CHIRP drivers**: AnyTone AT-5189 mobile for the 4 m band (250 channels), Wouxun KG-989G (GMRS, 400 channels), Retevis RB48 Plus (GMRS, 30 fixed-frequency channels) and WLN KD-C1T (PMR446, 16 channels), with channels and settings
- **Aligned with CHIRP of December 2026**: Yaesu VX-6 (frequencies on the 12.5 kHz step), FTM-300DR and FTM-150 (8.33 kHz air-band channels, offsets above 12.75 MHz, names with Japanese characters; the FTM-150 now also covers the R version, with 8-character names and reception up to 550 MHz), Kenwood TH-D74, TH-D75 and TM-D750 (on the TM-D750 narrow FM and DR mode now have the right values)
- **Ferrite and Hiram: SSB module after a firmware change**: the guided procedure towards Ferrite and towards Hiram now reminds you, as its last step, to install the SSB module: every return to the original firmware removes it from the radio (seen on the RT-950 Pro)
- **Hiram tried on a real radio**: the “not tested” warning has been removed from its tab: channels, zones, SSB module and firmware changes were tried by the author on an RT-950 Pro

### Notes
- The four new radios are verified on simulated radios and compared byte by byte with CHIRP; none has been tried on a real radio: read only at first.
- Kenwood TM-D750: a channel in narrow FM or DR mode written with an earlier version should be checked and written again.
