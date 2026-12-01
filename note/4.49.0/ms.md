# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 untuk Microsoft Windows 10/11

### Baharu
- **Radtel RT-950 Pro dengan perisian tegar nicFW950 (versi 4, 5 dan 6)**: tab kini menggunakan data perisian tegar ini (kedudukan saluran, tahap kuasa, lebar jalur automatik, sambungan) dan mempunyai jadual tetapannya sendiri. Sebelum ini saluran versi-versi ini tidak dibaca dengan betul. RT-880 dengan nicFW880 tidak berubah.
- **Radtel RT-950 Pro dengan perisian tegar Ferrite**: tab baharu, percubaan, untuk membaca dan menulis saluran (sehingga 4000). Ia dipilih secara manual.
- **Radtel RT-950 Pro, salinan penuh memori (4 MiB)**: butang baharu dalam tetingkap perisian tegar, untuk digunakan dengan perisian tegar «Backup & Restore» oleh pengarang nicFW. Ia menyimpan fail .950spi. Baca sahaja: pemulihan belum ada.
- **Perisian tegar oleh pengarang nicFW untuk RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» dan perisian tegar ujian dikenali dan diterangkan.
- **Retevis, 4 model baharu yang diperoleh daripada program pengeluar**: H777D dalam versi FRS dan PMR (16 saluran dengan nama), RT22MAX (14 saluran, 7 tetapan dan kata laluan pengaturcaraan antara tetapan), RT7 (16 saluran dan 15 tetapan).
- **«Kenal pasti» ditekan secara manual semasa tab radio sudah terbuka**: program tidak lagi membaca semula seluruh memori: ia membuat semakan ringkas dan memaklumkan bahawa radio sudah dikenal pasti (dilihat dan diuji pada Bajeton BJ-9000). Butang baharu «Lupakan radio yang telah dikenali».
- **Pengenalpastian automatik**: apabila radio telah menjawab dan program sedang mencari model, notis «Radio dikesan: model sedang dicari. Sila tunggu.» dipaparkan.
- Galeri: 710 model daripada 54 jenama (660 dengan saluran, 606 dengan tetapan).

### Nota
- Perkara baharu untuk RT-950 Pro (nicFW950, Ferrite, salinan penuh) belum diuji pada radio sebenar: baca sahaja dahulu. Perisian tegar «Backup & Restore» mesti digunakan pada RT-950 Pro sahaja.
- Tiada satu pun daripada 4 model Retevis telah diuji pada radio sebenar: baca sahaja dahulu. H777D dan RT22MAX dipilih secara manual («Kenal pasti» tidak dapat membezakannya).
- Program bebas, tidak bergabung dengan pengeluar radio.
- Rangkaian ujian penuh lulus: bahagian umum; 915 perbandingan struktur dan 380 bacaan / penulisan yang sama dengan CHIRP.
