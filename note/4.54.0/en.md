# IU0VYT Flash 4.54.0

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

Release page on GitHub, with the download: [V.4.54.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.54.0)

IU0VYT Flash V.4.54.0 for Microsoft Windows 10/11

### What's new
- **Yaesu mobile radios with the CHIRP drivers**: FT-2800M (200 channels), FT-2900 / FT-1900 (200 channels; a single card for the R, E and extended-transmit versions: the program remembers the version declared by the radio when reading and uses it when writing), FT-8100R (99 VHF and 99 UHF channels), FT-90R (180 channels), FTM-3200D and FTM-7250D (199 channels, analog part); the clone is started from the radio
- **Icom IC-2730A / IC-2730E and Wouxun KG-WV50 with the CHIRP drivers**: channels of the Icom dual-band mobile radio and of the Wouxun handheld (names of up to 12 characters, also in Chinese)
- **Fix**: with the F4HWN Fusion 5.x firmware (Quansheng UV-K1 and UV-K5 V3) moving a channel no longer causes a program error (defect present since 4.15)
- Gallery: 784 models of 62 brands (734 with channels, 650 with settings).

### Notes
- None of the new radios has been tried on real hardware: read only first.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1141 structure comparisons and 477 reads / writes identical to CHIRP.
