# IU0VYT Flash 4.53.0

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

Release page on GitHub, with the download: [V.4.53.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.53.0)

IU0VYT Flash V.4.53.0 for Microsoft Windows 10/11

### What's new
- **Icom mobile radios with the CHIRP drivers**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 and ID-5100: channels, plus the settings of the IC-2300H and the D-STAR call sign lists of the IC-2200H, IC-2820H and ID-800H; all three memory sizes of the ID-5100 (they depend on the firmware) can be read
- **Yaesu mobile radios with the CHIRP drivers**: FT-1802M (200 channels) and FT-1500M (130 channels); the clone is started from the radio
- **Automatic identification**: if the cable port cannot be opened (missing cable driver, port in use by another program) the search no longer restarts continuously: the status says that the port cannot be opened, the diagnostic log no longer fills up and the search resumes by itself when the port becomes available again
- Gallery: 776 models of 62 brands (726 with channels, 650 with settings).

### Notes
- None of the new radios has been tried on real hardware: read only first.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1109 structure comparisons and 465 reads / writes identical to CHIRP.
