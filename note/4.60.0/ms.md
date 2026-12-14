# IU0VYT Flash 4.60.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0 untuk Microsoft Windows 10/11

### Baharu
- **Radtel RT-950 Pro dengan Ferrite 0.9.12**: membetulkan ralat “versi radio tidak diketahui” yang muncul pada setiap sambungan daripada kad Ferrite (saluran, tetapan, bahagian fail .ffw)
- **RT-950 Pro, pemulihan salinan penuh memori**: tidak lagi berakhir dengan ralat pada percubaan pertama. Firmware servis tidak mengesahkan penyimpanan terakhir: kini program membaca semula dan menyemak semua blok yang ditulis lalu menamatkannya sendiri (fungsi versi ujian)
- **RT-950 Pro, pertukaran firmware dalam versi ujian**: firmware asal, nicFW950 dan Ferrite ke semua arah, dengan prosedur berpandu langkah demi langkah, butang “i” kecil yang membuka penerangan ringkas dan salinan penuh memori yang disemak oleh program sebelum setiap pertukaran yang melibatkan Ferrite. Versi stabil mengekalkan pertukaran antara firmware asal dan nicFW950
- Galeri: 812 model daripada 64 jenama (762 dengan saluran, 676 dengan tetapan).

### Nota
- Pertukaran yang melibatkan Ferrite dan pemulihan salinan penuh ialah fungsi ujian: hanya muncul dalam versi ujian dan disahkan pada radio simulasi; ujian pada radio sebenar sedang dijalankan.
- Teks baharu bagi fungsi ujian adalah dalam bahasa Itali dan Inggeris.
- Program bebas, tidak bergabung dengan pengeluar radio.
- Rangkaian ujian penuh lulus: bahagian umum; 1217 perbandingan struktur dan 504 bacaan / penulisan yang sama dengan CHIRP.
