# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 untuk Microsoft Windows 10/11

### Baharu
- **Keselamatan: amaran CodeQL dibetulkan (5/6)**: pemulihan salinan penuh memori RT-950 Pro hanya membaca fail yang dipilih oleh pengguna, tidak sekali-kali laluan yang dihantar bersama permintaan; dalam binaan ujian (Linux) alamat pelayan simulasi hanya diterima jika menunjuk ke komputer ini; bangku ujian terjemahan tidak lagi mengambil folder dan bahasa daripada baris arahan
- Galeri: 820 model daripada 64 jenama (770 dengan saluran, 684 dengan tetapan).

### Nota
- Tiada perubahan dalam penggunaan: salinan penuh dipulihkan seperti sebelum ini.
- Program bebas, tidak bergabung dengan pengeluar radio.
- Ujian lulus: bahagian umum suite ujian; pemacu radio tidak berubah berbanding 4.68.0 (perbandingan dengan CHIRP tidak diulang).

---

Versi ini juga merangkumi perkara baharu versi 4.68.0, yang tidak mempunyai keluaran stabil sendiri. Inilah ia.

## IU0VYT Flash 4.68.0

### Baharu
- **Empat radio baharu dengan pemacu CHIRP**: radio kenderaan untuk jalur 4 m AnyTone AT-5189 (250 saluran), Wouxun KG-989G (GMRS, 400 saluran), Retevis RB48 Plus (GMRS, 30 saluran frekuensi tetap) dan WLN KD-C1T (PMR446, 16 saluran), dengan saluran dan tetapan
- **Penyelarasan dengan CHIRP Disember 2026**: Yaesu VX-6 (frekuensi pada langkah 12.5 kHz), FTM-300DR dan FTM-150 (saluran 8.33 kHz jalur penerbangan, ofset melebihi 12.75 MHz, nama dengan aksara Jepun; FTM-150 kini turut terpakai untuk versi R, dengan nama 8 aksara dan penerimaan hingga 550 MHz), Kenwood TH-D74, TH-D75 dan TM-D750 (pada TM-D750, FM sempit dan mod DR kini ditulis dengan nilai yang betul)
- **Ferrite dan Hiram: modul SSB selepas pertukaran perisian tegar**: prosedur berpandu ke Ferrite dan ke Hiram mengingatkan, sebagai langkah terakhir, supaya memasang modul SSB: setiap kali kembali ke perisian tegar asal, modul itu dibuang daripada radio (dilihat pada RT-950 Pro)
- **Hiram dicuba pada radio sebenar**: amaran «belum diuji» telah dibuang daripada kadnya: saluran, zon, modul SSB dan pertukaran perisian tegar telah dicuba oleh pengarang pada RT-950 Pro

### Nota
- Empat radio baharu disahkan pada radio simulasi dan dibandingkan bait demi bait dengan CHIRP; tiada satu pun diuji pada radio sebenar: baca sahaja dahulu.
- Kenwood TM-D750: saluran FM sempit atau mod DR yang ditulis dengan versi terdahulu perlu disemak dan ditulis semula.
