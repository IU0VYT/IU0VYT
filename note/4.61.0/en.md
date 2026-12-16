# IU0VYT Flash 4.61.0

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

Release page on GitHub, with the download: [V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

IU0VYT Flash V.4.61.0 for Microsoft Windows 10/11

### What's new
- **RT-950 Pro, restore of the full memory copy**: it succeeds at the first attempt. The final check of the blocks is now done right after writing: before, it came after a wait during which the service firmware went back to its starting speed, and the radio seemed not to answer (test-version function)
- **RT-950 Pro with Ferrite**: “Identify” and automatic identification recognise the radio; before, the tab had to be chosen by hand and the notice “a device answers but cannot be read” appeared
- **“Identify” with the tab already open**: for the RT-950 Pro with nicFW950 or Ferrite and for radios with nicFW a short check is enough, without reading the whole memory again
- **RT-950 Pro firmware window**: box about the “Backup & Restore” service firmware (when it is needed, how to use it, button to download it), links to the pages where the latest original firmware, nicFW950, Ferrite and service firmware can be downloaded, “Copy the log” button; a restore is valid for one firmware change only
- Gallery: 812 models of 64 brands (762 with channels, 676 with settings).

### Notes
- Restoring the full copy and the steps involving Ferrite remain test functions. The author tried them on a real RT-950 Pro with 4.60.0; the fixes in this version are verified on simulated radios that behave like the real one.
- The new texts of the firmware window are in Italian and English.
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 1217 structure comparisons and 504 reads / writes identical to CHIRP.
