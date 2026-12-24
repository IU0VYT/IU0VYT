# IU0VYT Flash 4.82.0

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

Release page on GitHub, with the download: [V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0 for Microsoft Windows 10/11

### What's new
- **TYT MD-380 family**: new tabs for the TYT MD-380 (also Retevis RT3 and RT8), TYT MD-390, Zastone D900, Zastone DP880 and Radtel RT-27D: single-band DMR radios connected by USB in DFU mode. You can edit the channels (frequencies, names, analog / DMR mode, power, bandwidth, tones); contacts, groups and settings stay as they are on the radio. Memory and connection compared byte for byte with the free program dmrconfig
- **Retevis RT45P**: new tab for the licence-free handheld (PMR446 or FRS), with the protocol derived from the manufacturer's software: channels with tones, power and bandwidth; the settings stay as they are on the radio. A programming password, if set, is typed in the cable window
- **Radtel RT-950 Pro with the BARA firmware**: tried on a real RT-950 Pro in December 2026: the tab no longer carries the “not tested on a real radio” warning
- **Home**: in languages other than Italian the list of brands no longer has spaces before the commas (“Baofeng , Bajeton”: a defect present since 4.80)
- **Website**: the data for search engines and the preview image now show the current version
- Gallery: 846 models of 64 brands (796 with channels, 705 with settings).

### Notes
- The new radios are tested with simulated radios (the MD-380 family also by comparison with dmrconfig, the RT45P also with the manufacturer's factory files), not yet on real radios: the first time, only read from the radio.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
