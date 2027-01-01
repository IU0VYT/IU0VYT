# IU0VYT Flash 4.104.0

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

Release page on GitHub, with the download: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 for Microsoft Windows 10/11

### What's new
- **Retevis RT80: new radio, read-only**: frequencies, tones and channel names are read, to be saved or copied to another radio; writing stays off. Protocol worked out from the manufacturer's program.
- **DMR channels: color code, slot and contact for all families**: the three columns now also cover Baofeng RD-5R, DM-1801, DR-1801UV and DM-32UV, OpenGD77 and OpenUV380, the AnyTone family and BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 and P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. A contact missing from the radio is added.
- **New «RX groups» column**: the groups a DMR channel listens to, typed as numbers separated by commas, for TYT radios and their twins (MD-UV380, MD-380 and the others), Baofeng RD-5R and DM-1801, Retevis HD1 and HD2; missing lists and contacts are added. The «Sort» menu sorts by groups too.
- **Retevis RT73 and Radioddity DB25-D**: contact of the DMR channels and checksums on reading and writing, verified on memories of real radios.
- **Retevis HD1 and HD2**: the other DMR IDs are now among the settings; on the HD1 writing waits 10 seconds after the radio restarts.
- **Table export and DR-1801UV**: Excel and CSV files now include the DMR columns; on the DR-1801UV a new DMR channel starts with slot 1.
- Gallery: 902 models of 64 brands (851 with channels, 771 with settings).

### Notes
- The new columns and the RT80 have not been tested on real radios yet: read only first; after the first write check channels, contacts and lists on the radio.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
