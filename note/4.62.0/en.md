# IU0VYT Flash 4.62.0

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

Release page on GitHub, with the download: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0 for Microsoft Windows 10/11

### What's new
- **RT-950 Pro, all firmwares in the stable version too**: full memory copy and restore, switching between the original firmware, nicFW950 and Ferrite, and writing the parts of the .ffw file are no longer test functions: the author tried them on a real RT-950 Pro on 15 December 2026 and they all succeeded at the first attempt
- **RT-950 Pro firmware window**: explanation next to the Ferrite parts button (it is enabled after choosing the .ffw file), warning about the «Backup & Restore» service firmware (do not load it unless needed, and how to recover), updated .ffw file warnings
- **Firmwares derived from Ferrite (for example Hiram)**: the radio is recognised as an «unofficial build» and only the channels are handled; settings are neither read nor written, because they may be in different positions. A .ffw file not signed by the author of Ferrite is not loaded
- **Backup copies**: new «Export a backup copy…» button in the cable window: it saves a duplicate of a copy wherever you want, read back and compared; the original stays in its folder
- **Translations and licenses**: all the texts of the RT-950 Pro firmware window are now translated into the 12 languages; AUTHORS_AND_LICENSES states precisely what comes from the nicFW950, Ferrite, Hiram and K5TOOL projects (technical facts only, no code) and that Ferrite is under the PolyForm Noncommercial license. Quansheng: a radio with a series 5 bootloader is recognised and the program stops with a clear message
- Gallery: 812 models of 64 brands (762 with channels, 676 with settings).

### Notes
- The RT-950 Pro functions were tried by the author on a real radio (original firmware V0.30, nicFW950, Ferrite 0.9.12) with 4.61.0. What is new in this version (firmwares derived from Ferrite, export of the copies, series 5 bootloader) is verified on simulated radios: Hiram has not been tried on a real radio.
- No firmware is included in the package: the files are downloaded from their authors' pages and remain under their licenses.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1217 structure comparisons and 504 reads / writes identical to CHIRP.
