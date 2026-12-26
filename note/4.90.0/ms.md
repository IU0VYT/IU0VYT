# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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
<td align="center"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub><b>Bahasa Melayu</b></sub></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 untuk Microsoft Windows 10/11

### Baharu
- **Retevis, 11 radio baharu**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, versi Eropah RT86S (PMR446) dan RT86A, serta radio kenderaan R1: saluran dan tetapan, dengan protokol dan memori yang diperoleh daripada perisian pengeluar.
- **Radtel dan Baofeng, 7 radio baharu**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Saluran dan tetapan, termasuk kata laluan pengaturcaraan jika ada.
- **Retevis RB68 dan RB668**: kini tetapan juga tersedia (squelch, TOT, imbasan, panduan suara, VOX, empat fungsi kekunci sisi) serta kata laluan pengaturcaraan.
- **Pembetulan untuk keluarga Retevis RT21**: pada RB626, RB89, RT86, RT86S, RT86A, RB28B dan RB628B, memadam atau memindahkan saluran mengubah beberapa tetapan radio (squelch, TOT, panduan suara): ini tidak berlaku lagi. RT86A: imbasan dan kuasa saluran dibaca dan ditulis di tempat yang salah (CHIRP mempunyai ralat yang sama), dan kini ada tiga aras kuasa. RT86S: aras dan lengah VOX di tempat yang betul.
- Galeri: 873 model daripada 64 jenama (824 dengan saluran, 737 dengan tetapan).

### Nota
- Radio baharu telah diuji dengan radio simulasi dan dibandingkan dengan perisian pengeluar: belum pada radio sebenar. Kali pertama, baca sahaja.
- Jika anda memprogram RT86A dengan versi terdahulu program ini, baca semula dengan kabel sebelum mengubahnya: imbasan dan kuasa akan kelihatan berbeza.
- Program bebas, tidak bergabung dengan pengeluar radio.
- Ujian lulus: suite penuh, termasuk perbandingan bait demi bait dengan CHIRP.
