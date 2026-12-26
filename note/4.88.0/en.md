# IU0VYT Flash 4.88.0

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

Release page on GitHub, with the download: [V.4.88.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.88.0)

IU0VYT Flash V.4.88.0 for Microsoft Windows 10/11

### What's new
- **Retevis RT83**: DMR and analog handheld (64 zones of 16 channels) with the protocol taken from the manufacturer's program: 1024 analog and DMR channels with 10-character names, zone names and 8 general settings (squelch, VOX, transmit time-out, battery saver and its delay, backlight, key lock, language). A channel put into a zone that does not exist yet creates the missing zones. Contacts, groups, keys, scan lists and passwords stay as they are on the radio.
- **Copying repeaters and channels**: to the Retevis RT68D, RT668D, P4 and P64, Kenwood NX-700 / NX-800 and Yaesu FT-7100M, repeaters from the Archive and channels taken from another radio were always discarded ("channel not copied"). Fixed.
- Gallery: 857 models of 64 brands (807 with channels, 718 with settings).

### Notes
- The RT83 is tested with a simulated radio and with the factory files of the manufacturer's program, not yet on a real radio: the first time, read only.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
