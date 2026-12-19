# IU0VYT Flash 4.70.0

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

Release page on GitHub, with the download: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 for Microsoft Windows 10/11

### What's new
- **Quansheng UV-K5 / UV-K6 V3 with the Dondji firmware**: new card with the CHIRP driver: 1024 channels, names also in Chinese characters; only the channels are written, never settings or calibration
- **Kenwood TM-D710 and TM-D710G in «clone mode»**: two new «full copy» cards with the CHIRP driver, next to the ones that read one channel at a time: the whole memory is read and written in one go; 1000 channels, tones, DCS, separate transmit frequency; the settings read from the radio are written back unchanged
- **Home tab**: in the brands box the two little radios of the website home page replace the two invaders
- **Security**: «eval» removed from the translation test bench (CodeQL alert no. 64)
- Gallery: 820 models of 64 brands (770 with channels, 684 with settings).

### Notes
- The three new cards are verified on simulated radios and compared byte for byte with CHIRP; none has been tested on a real radio: read only first.
- Independent program, not affiliated with the radio manufacturers.
- Tests passed: full suite, including the byte-for-byte comparisons with CHIRP.
