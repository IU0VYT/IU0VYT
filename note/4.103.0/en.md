# IU0VYT Flash 4.103.0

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

Release page on GitHub, with the download: [V.4.103.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.103.0)

IU0VYT Flash V.4.103.0 for Microsoft Windows 10/11

### What's new
- **Retevis (Ailunce) HD1 and HD2: new radios**: 3000 analog and DMR channels that can be created, edited and deleted; «Zones», «Color code», «Slot» and «Contact» columns; settings include DMR ID and radio name, squelch, voice prompts and zone names. Protocol and memory from a free source (qdmr).
- **Retevis RT73, Radioddity DB25-D and Retevis RB22 (Kydera family): new radios**: on the RT73 and DB25-D you can edit the channels the radio already has (name, frequencies, power, bandwidth, receive only, tones); the RB22 is read-only for now.
- **Retevis RA619 (PMR446): new radio**: frequencies, tones and scan of the 16 channels the radio already has, from the manufacturer's program.
- **DMR channels: color code, slot and contact in the tab**: three new columns also for TYT MD-UV380, MD-UV390, MD-2017, MD-9600, MD-380, MD-390, Baofeng DM-1701, Retevis RT84, RT3S, RT82, RT90, RT3, RT8, Zastone D900, DP880, Radtel RT-27D. In the «Contact» column type the group number, «P» and the number for a private call or «*» for the all call; a contact missing from the radio is added. The «Sort» menu sorts by these values too.
- Gallery: 901 models of 64 brands (850 with channels, 771 with settings).

### Notes
- The new radios and columns have not been tested on real radios yet: read only first; after the first write check channels, zones and contacts on the radio.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
