# IU0VYT Flash 4.60.0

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

Release page on GitHub, with the download: [V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0 for Microsoft Windows 10/11

### What's new
- **Radtel RT-950 Pro with Ferrite 0.9.12**: fixed the “unknown radio version” error that appeared on every connection from the Ferrite card (channels, settings, parts of the .ffw file)
- **RT-950 Pro, restore of the full memory copy**: it no longer ends with an error at the first attempt. The service firmware does not confirm the final save: the program now reads back and checks every written block and completes by itself (test-version feature)
- **RT-950 Pro, firmware switches in test versions**: stock firmware, nicFW950 and Ferrite in every direction, with a step-by-step guided procedure, small “i” buttons that open a short explanation, and a full memory copy checked by the program before any switch involving Ferrite. Stable versions keep the switch between stock and nicFW950
- Gallery: 812 models of 64 brands (762 with channels, 676 with settings).

### Notes
- The switches involving Ferrite and the restore of the full copy are test features: they appear only in test versions and are verified on simulated radios; tests on the real radio are in progress.
- The new texts of the test features are in Italian and English.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1217 structure comparisons and 504 reads / writes identical to CHIRP.
