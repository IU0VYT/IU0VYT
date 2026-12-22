# IU0VYT Flash 4.73.0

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

Release page on GitHub, with the download: [V.4.73.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.73.0)

IU0VYT Flash V.4.73.0 for Microsoft Windows 10/11

### What's new
- **Bajeton BJ-8300 with TEMPRA, «Identify»**: a radio with the TEMPRA firmware is now recognised automatically, at every cable speed (460800, 115200, 57600 baud), and its tab opens; with the original-firmware tab a TEMPRA radio is no longer read by mistake: the program points to the right tab
- **Bajeton BJ-8300, firmware**: the radio enters update mode only by hand (switched on while holding down both side PTT keys): the window now guides only this procedure, for updating, installing TEMPRA and going back to the original firmware
- **TEMPRA**: the settings now include the APRS callsign, recipient and last message, the last Morse message, the C channel and VFO C
- **Quansheng UV-K1 / UV-K5 V3 with the deltafw firmware**: new tab: channels, basic settings, automatic recognition and loading of the deltafw .bin file; going back to the original or to another firmware works as in the other tabs
- **Repeater archive**: the «Locator» column stays visible but is no longer edited in the row: the locator is corrected in the side panel of the repeater
- Gallery: 828 models of 64 brands (778 with channels, 693 with settings).

### Notes
- The new features are verified on simulated radios (TEMPRA also with its author's module for CHIRP, deltafw against the firmware sources), not yet on real radios: read only first.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
