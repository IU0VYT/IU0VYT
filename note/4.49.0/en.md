# IU0VYT Flash 4.49.0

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

Release page on GitHub, with the download: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 for Microsoft Windows 10/11

### What's new
- **Radtel RT-950 Pro with the nicFW950 firmware (versions 4, 5 and 6)**: the tab now uses the data of this firmware (position of the channels, power levels, automatic bandwidth, connection) and has its own settings table. Before, the channels of these versions were not read correctly. The RT-880 with nicFW880 does not change.
- **Radtel RT-950 Pro with the Ferrite firmware**: new, experimental tab to read and write the channels (up to 4000). It is chosen by hand.
- **Radtel RT-950 Pro, full copy of the memory (4 MiB)**: new button in the firmware window, to be used with the «Backup & Restore» firmware by the author of nicFW. It saves a .950spi file. Read only: there is no restore yet.
- **Firmware by the author of nicFW for the RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» and the test firmware are recognised and described.
- **Retevis, 4 new models derived from the manufacturer's programs**: H777D in the FRS and PMR versions (16 channels with names), RT22MAX (14 channels, 7 settings and the programming password among the settings), RT7 (16 channels and 15 settings).
- **«Identify» pressed by hand with the radio's tab already open**: it no longer reads the whole memory again; it makes a short check and tells you the radio is already identified (seen and tested on the Bajeton BJ-9000). New button «Forget the radios already recognised».
- **Automatic identification**: when a radio has answered and the program is looking for the model, the notice «Radio detected: searching for the model. Please wait.» appears.
- Gallery: 710 models of 54 brands (660 with channels, 606 with settings).

### Notes
- The news for the RT-950 Pro (nicFW950, Ferrite, full copy) has not been tested on real hardware: read only first. The «Backup & Restore» firmware must be used only on the RT-950 Pro.
- None of the 4 Retevis models has been tested on real hardware: read only first. The H777D and the RT22MAX must be chosen by hand («Identify» cannot tell them apart).
- Independent program, not affiliated with the radio manufacturers.
- Full test suite passed: general part; 915 structure comparisons and 380 reads / writes identical to CHIRP.
