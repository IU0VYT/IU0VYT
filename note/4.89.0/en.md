# IU0VYT Flash 4.89.0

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

Release page on GitHub, with the download: [V.4.89.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.89.0)

IU0VYT Flash V.4.89.0 for Microsoft Windows 10/11

### What's new
- **Retevis RT83**: 29 new settings (37 in all): function of the yellow, blue, black, P1 and P2 keys with short and long press, long press duration, sounds (profile, messages, calls, key beep and low battery alert with their volume), hang times after calls, radio name, power-on screen and text, read and write passwords of the manufacturer's program.
- **Retevis RT68D, RT668D, P4 and P64**: the programming password is now among the settings: you can see it, change it or remove it (up to 8 digits). It is a check made only by the manufacturer's program: from here the radio is read and written anyway.
- **AnyTone AT-D168UV**: new card for the 4000-channel DMR handheld (memory and protocol of the free program qdmr): channels, zones and scan lists; of the settings ID, name and power-on text.
- Gallery: 858 models of 64 brands (808 with channels, 719 with settings).

### Notes
- The new RT83 and RT68D settings are tested with simulated radios and with the factory files of the manufacturers' programs, the AT-D168UV with a simulated radio: not yet on real radios. The first time, read only.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
