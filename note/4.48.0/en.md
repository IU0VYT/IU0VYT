# IU0VYT Flash 4.48.0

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

Release page on GitHub, with the download: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 for Microsoft Windows 10/11

### What's new
- **Writing after the backup**: with «first read the radio and save a backup» the write could end at once with «the radio does not respond». Some radios restart after every connection, even after a read only (seen on the Baofeng UV-5R III and UV-5R5, reported by two users). The program now waits and tries again until the radio is ready (up to 45 seconds). The fix applies to all radios.
- **Interface languages**: removed the Italian that was left in the other 12 languages in error messages, in the titles of the read and write windows and in the progress line («Reading… 90%»).
- **Retevis, 8 new models derived from the manufacturer's programs**: RT17, RT617, RT67, RT667, RB635 and RT618 (channels and settings); B3S and B63S (channels and 9 settings).
- **Programming password**: it no longer stops reading or writing on the Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, the Bajeton DM-5000 and the Baofeng BF-T17 / BF-T18 / GT-18 family; the password stays as it is.
- **Baofeng UV-5R5**: now in the list of models, under the UV-5R tab.
- Gallery: 705 models of 54 brands (655 with channels, 604 with settings).

### Notes
- The fix for writing after the backup has been tested with simulated radios, not yet on real hardware.
- None of the 8 Retevis models has been tested on real hardware: read only first. The B3S and B63S answer like a Baofeng UV-5R: the tab must be chosen by hand.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 915 structure comparisons and 380 reads / writes identical to CHIRP.
