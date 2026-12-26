# IU0VYT Flash 4.90.0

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

Release page on GitHub, with the download: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 for Microsoft Windows 10/11

### What's new
- **Retevis, 11 new radios**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, the European versions of the RT86S (PMR446) and RT86A, and the R1 mobile: channels and settings, with protocol and memory worked out from the manufacturer's programs.
- **Radtel and Baofeng, 7 new radios**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Channels and settings, including the programming password where there is one.
- **Retevis RB68 and RB668**: the settings are now there too (squelch, TOT, scan, voice prompts, VOX, four side key functions), together with the programming password.
- **Fixes for the Retevis RT21 family**: on the RB626, RB89, RT86, RT86S, RT86A, RB28B and RB628B, deleting or moving a channel changed some radio settings (squelch, TOT, voice prompts): this no longer happens. RT86A: channel scan and power were read and written in the wrong place (CHIRP has the same error), and there are now three power levels. RT86S: VOX level and delay are now in the right place.
- Gallery: 873 models of 64 brands (824 with channels, 737 with settings).

### Notes
- The new radios have been tested with simulated radios and compared with the manufacturers' programs: not yet on real radios. The first time, only read.
- If you programmed an RT86A with an earlier version of this program, read it again with the cable before changing it: scan and power will look different.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
