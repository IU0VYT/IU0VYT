# IU0VYT Flash 4.85.0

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

Release page on GitHub, with the download: [V.4.85.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.85.0)

IU0VYT Flash V.4.85.0 for Microsoft Windows 10/11

### What's new
- **Icom IC-F621-2**: professional UHF mobile radio (440-490 MHz) with the CHIRP driver: 256 channels with 10-character names, independent transmit and receive tones and 68 settings (keys, display, beep, squelch, timers, scrambler). As in CHIRP, the radio's banks are merged into a single bank of 256 channels.
- **Retevis RB68 / RB668**: channels (16, without names) with the protocol taken from the manufacturer's program. A programming password already set does not stop reading or writing. No settings for now.
- **Fix**: in the settings, a text of several words padded with spaces was read only up to the first space (comment of the Icom IC-T10); it is now read in full.
- Gallery: 850 models of 64 brands (800 with channels, 709 with settings).

### Notes
- IC-F621-2, RB68 and RB668 are tested with simulated radios (the IC-F621-2 also with the byte-by-byte comparisons with CHIRP, the RB68 / RB668 with the manufacturer's factory files), not yet on real radios: the first time, only read.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
