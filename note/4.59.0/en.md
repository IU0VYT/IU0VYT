# IU0VYT Flash 4.59.0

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

Release page on GitHub, with the download: [V.4.59.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0)

IU0VYT Flash V.4.59.0 for Microsoft Windows 10/11

### What's new
- **Radtel RT-950 Pro, guided firmware replacement**: in the firmware window, «Replace» now guides you step by step between the original firmware and nicFW950: what to do before loading (save channels and settings, full memory copy recommended, original .BTF file at hand) and what to do afterwards; the load starts only when every line is ticked. Moving to Ferrite stays in the test versions only; from the Ferrite tab the firmware can only be updated, and to go back the program points to the author's Ferrite Console
- **Alternative Lists from 5 to 10**: in the repeater archive the addresses other than IK2ANE's that can be saved go from 5 to 10, in the «Alternative Lists» window and in the address drop-down menu; those already saved stay where they are
- **Yaesu FT-70DR / FT-70DE aligned with the December 2026 CHIRP**: C4FM digital channels, cross tones (DCS on transmit only, tone / DCS, DCS / tone), channel name rewritten only when it changes, banks handled as the radio does and 13 more settings (51 in all)
- Gallery: 812 models of 64 brands (762 with channels, 676 with settings).

### Notes
- The guided firmware replacement of the RT-950 Pro follows the indications of the firmware authors, but has not been tried on a real radio.
- Yaesu FT-70D: verified by comparison with CHIRP and with a simulated radio, not on a real radio: read only first.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1217 structure comparisons and 504 reads / writes identical to CHIRP.
