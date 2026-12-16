# IU0VYT Flash 4.63.0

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

Release page on GitHub, with the download: [V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0 for Microsoft Windows 10/11

### What's new
- **RT-950 Pro, new “Reload” choice**: in the firmware window, next to “Update” and “Replace”, “Reload” puts the tab's firmware back (original, nicFW950 or Ferrite), even in the same version: it is the way out of the “Backup & Restore” service firmware loaded by mistake, or the remedy after a failed load
- **Simpler firmware windows**: shorter explanations and captions, technical notes and repeated sentences removed, collapsible boxes for the service firmware and the download links
- **Hiram and firmware derived from Ferrite**: besides the channels, the settings shared with Ferrite are handled; the unsigned .ffw file (hiram-tx.ffw) can be loaded from the Ferrite tab, with a warning and the same checks on hashes and memory areas
- **Quansheng UV-K5 with the series 5 bootloader**: firmware update with the encrypted transfer, following the protocol published by the free program K5TOOL (GNU GPL v3)
- **Privacy**: note in the “Info” tab and PRIVACY.md file: the program collects no data; the update check at start-up can be turned off; the names of people who reported bugs were removed from code comments
- Gallery: 812 models of 64 brands (762 with channels, 676 with settings).

### Notes
- New features verified on simulated radios. The real Hiram file was checked by the program, but Hiram and the series 5 bootloader have not been tried on a real radio: read only first.
- No firmware is included in the package: the files are downloaded from their authors' pages and remain under their licenses.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1217 structure comparisons and 504 reads / writes identical to CHIRP.
