# IU0VYT Flash 4.78.0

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

Release page on GitHub, with the download: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 for Microsoft Windows 10/11

### What's new
- **Radtel RT-950 Pro with BARA, language texts after the firmware**: fixed the error “the BARA firmware in the radio does not use the language file” that appeared when the texts started by themselves right after the firmware was loaded (for example going from Ferrite to BARA): any error line from the radio that had just restarted was taken for a firmware that was too old; the program now waits, retries and writes in the log what the radio answered
- **Radtel RT-950 Pro, origin of the full copy**: the program remembers which firmware was in the radio when each full copy was made (the tab it was made from; for a copy pointed to by hand it asks) and warns, before using or restoring it, if it is not the one made with the original Radtel firmware
- **Kenwood TM-G707 and TM-V7**: new tabs for the two mobile radios (channels read and written one at a time with the radio switched on; the TM-V7 has one tab per band), with the repeater offset written to the radio
- Gallery: 831 models of 64 brands (781 with channels, 701 with settings).

### Notes
- The fix for the BARA texts and the two Kenwood radios are tested with simulated radios, not yet on real radios.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: general part and firmware tests; comparisons with CHIRP not repeated (drivers unchanged).
