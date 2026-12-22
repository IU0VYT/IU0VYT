# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 untuk Microsoft Windows 10/11

### Baharu
- **Radtel RT-950 Pro dengan BARA, teks bahasa selepas perisian tegar**: membetulkan ralat “perisian tegar BARA dalam radio tidak menggunakan fail bahasa” yang muncul apabila teks bermula sendiri sejurus selepas perisian tegar dimuatkan (contohnya bertukar daripada Ferrite kepada BARA): sebarang baris ralat daripada radio yang baru dimulakan semula dianggap perisian tegar terlalu lama; kini program menunggu, mencuba semula dan menulis dalam log apa yang dijawab oleh radio
- **Radtel RT-950 Pro, asal salinan penuh**: program mengingati dengan perisian tegar manakah dalam radio setiap salinan penuh dibuat (tab tempat ia dibuat; bagi salinan yang ditunjukkan secara manual ia bertanya) dan memberi amaran, sebelum menggunakan atau memulihkannya, jika ia bukan salinan yang dibuat dengan perisian tegar asal Radtel
- **Kenwood TM-G707 dan TM-V7**: tab baharu untuk dua radio kenderaan ini (saluran dibaca dan ditulis satu demi satu dengan radio dihidupkan; TM-V7 mempunyai satu tab bagi setiap jalur), dengan ofset pengulang ditulis ke radio
- Galeri: 831 model daripada 64 jenama (781 dengan saluran, 701 dengan tetapan).

### Nota
- Pembetulan teks BARA dan dua radio Kenwood diuji dengan radio simulasi, belum lagi pada radio sebenar.
- Program bebas, tidak bergabung dengan pengeluar radio.
- Ujian lulus: bahagian umum dan ujian perisian tegar; perbandingan dengan CHIRP tidak diulang (pemacu tidak berubah).

---

Versi ini juga merangkumi perkara baharu versi 4.71.0 hingga 4.77.0, yang tidak mempunyai keluaran stabil sendiri. Inilah ia, bermula daripada yang terkini.

## IU0VYT Flash 4.77.0

### Baharu
- **Radtel RT-950 Pro dengan BARA, pilihan bahasa**: ralat «404 Not Found» pada butang «Pilih bahasa…» dibetulkan (senarai bahasa diminta daripada halaman pengarang dengan nama fail yang salah); kotak itu kini menyatakan bahawa pilihan bahasa memuat turun dan memasang sendiri perisian tegar serta teks bahasa itu, dan cara manual dengan dua fail yang sudah dimuat turun masih ada
- **Radtel RT-950 Pro, salinan penuh memori**: prosedur pertukaran perisian tegar kini menyatakan bahawa salinan yang diperlukan ialah salinan yang dibuat dengan perisian tegar asal Radtel: dari tab asal ia dibuat sebelum menukar perisian tegar, dari tab perisian tegar lain (nicFW950, Ferrite, Hiram, BARA) salinan itulah yang ditunjukkan, tanpa meminta salinan baharu
- **Bajeton BJ-8300, tetingkap perisian tegar**: kini menyatakan bahawa perisian tegar boleh dikemas kini, digantikan sepenuhnya dengan perisian tegar bukan asal TEMPRA dan dikembalikan kepada yang asal, dengan pautan untuk memuat turun kedua-dua perisian tegar
- **Icom ID-31A, ID-51, ID-51 Plus dan ID-51 Plus2**: antara tetapan, senarai tanda panggilan D-STAR (MYCALL, URCALL, pengulang), baca sahaja seperti dalam CHIRP

### Nota
- Pilihan bahasa BARA telah diuji dengan halaman sebenar pengarang (BARA 2.2.9, bahasa Itali: senarai, muat turun dan semakan cap jari) dan dengan radio simulasi, belum lagi pada radio sebenar. Senarai D-STAR dibandingkan dengan CHIRP.

## IU0VYT Flash 4.76.0

### Baharu
- **Radtel RT-950 Pro dengan BARA, pilihan bahasa**: dalam tetingkap perisian tegar, kotak baharu «Bahasa BARA» menyenaraikan bahasa yang diterbitkan pengarang, memuat turun dari halamannya perisian tegar bahasa yang dipilih dan fail teksnya, menyemaknya dengan cap jari SHA-256 pengarang dan, selepas kemas kini, menyuruh radio menulis teks bahasa; fail .ext.bin yang sudah dimuat turun juga boleh digunakan
- **Perisian tegar RT-950 Pro**: pautan «Tempat memuat turun perisian tegar» pada semua kad (asal, nicFW950, Ferrite, Hiram, BARA) kini turut mengandungi halaman BARA
- **Tetapan**: ditambah untuk Kenwood TH-D74, TH-D75 dan TM-D750 serta Radioddity DB40-G

### Nota
- Pilihan bahasa BARA disahkan dengan radio simulasi dan dengan fail sebenar pengarang (BARA 2.2.7, Inggeris dan Itali), belum lagi pada radio sebenar. Program tidak mengandungi dan tidak mengedarkan semula fail BARA: ia memuat turunnya, atas pilihan anda, dari halaman pengarang. Tetapan baharu dibandingkan dengan CHIRP.

## IU0VYT Flash 4.75.0

### Baharu
- **Radtel RT-950 Pro dengan perisian tegar BARA**: tab baharu «RT-950 Pro (perisian tegar BARA)»: saluran 1 hingga 960, tetapan (termasuk nama zon), pengecaman automatik dengan «Kenal pasti» dan perisian tegar; BARA dikemas kini dengan fail .btf miliknya dan ditukar dengan perisian tegar asal, nicFW950, Ferrite dan Hiram mengikut peraturan yang sama seperti tab lain; daripada radio yang hidup dengan BARA, program membawanya sendiri ke pemuat but
- **Arkib pengulang**: panel suntingan sisi ditutup dengan butang baharu «✕ Tutup panel», yang sentiasa kelihatan di bahagian bawah panel, atau dengan kekunci Esc; ia dibuka semula dengan satu klik pada pengulang dalam senarai

### Nota
- Tab BARA disahkan dengan radio simulasi dan dengan fail perisian tegar sebenar (BARA 2.2.7), belum lagi pada radio sebenar: mulakan dengan bacaan sahaja. Teks BARA dalam bahasa selain Inggeris masih dimuatkan dengan program BARA App pengarang.

## IU0VYT Flash 4.74.0

### Baharu
- **Bajeton BJ-8300, perisian tegar**: kemas kini yang tidak bermula dalam 4.73.0 («radio tidak muncul dalam mod kemas kini») telah dibetulkan: apabila radio dimasukkan secara manual ke mod kemas kini (dihidupkan sambil menahan kedua-dua kekunci PTT sisi), atur cara kini menghantar arahan mula kepadanya, seperti atur cara pengeluar; ini terpakai untuk mengemas kini, memasang TEMPRA dan kembali kepada perisian tegar asal

### Nota
- Pembetulan ini disahkan pada radio simulasi dan dengan dua fail perisian tegar sebenar (asal V0.12 dan TEMPRA V4.6T), belum lagi pada radio sebenar.

## IU0VYT Flash 4.73.0

### Baharu
- **Bajeton BJ-8300 dengan TEMPRA, «Kenal pasti»**: radio dengan perisian tegar TEMPRA kini dikenali secara automatik, pada setiap kelajuan kabel (460800, 115200, 57600 baud), dan tabnya dibuka; dengan tab perisian tegar asal, radio TEMPRA tidak lagi dibaca secara tersilap: program menunjukkan tab yang betul
- **Bajeton BJ-8300, perisian tegar**: radio hanya memasuki mod kemas kini secara manual (dihidupkan sambil menahan kedua-dua kekunci PTT sisi): tetingkap kini hanya membimbing prosedur ini, untuk mengemas kini, memasang TEMPRA dan kembali kepada perisian tegar asal
- **TEMPRA**: tetapan kini merangkumi tanda panggilan, penerima dan mesej terakhir APRS, mesej Morse terakhir, saluran C dan VFO C
- **Quansheng UV-K1 / UV-K5 V3 dengan perisian tegar deltafw**: tab baharu: saluran, tetapan asas, pengecaman automatik dan pemuatan fail .bin deltafw; kembali kepada yang asal atau perisian tegar lain adalah seperti dalam tab lain
- **Arkib pengulang**: lajur «Lokator» kekal kelihatan tetapi tidak lagi disunting dalam baris: lokator dibetulkan dalam panel sisi pengulang

### Nota
- Ciri baharu disahkan pada radio simulasi (TEMPRA juga dengan modul pengarangnya untuk CHIRP, deltafw berdasarkan sumber perisian tegar), belum lagi pada radio sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.72.0

### Baharu
- **Arkib pengulang**: lajur baharu «Lokator» dalam jadual arkib dan dalam tetingkap «Import pengulang ke dalam arkib»; lokator boleh dibetulkan dengan tangan melalui klik dua kali, juga sebelum mengimport
- **Bajeton BJ-8300 dengan perisian tegar TEMPRA**: tab baharu untuk perisian tegar bukan asal tempraturbo (V3.8T hingga V4.6T): saluran, 16 bank (lajur «Bank»: satu saluran boleh berada dalam lebih daripada satu bank), nama bank dan tetapan; kemas kini TEMPRA dan kembali kepada perisian tegar asal dengan fail .anc
- **Satu tab untuk setiap perisian tegar bukan asal**: Quansheng UV-K5 / UV-K6 / UV-5R Plus dengan F4HWN, dengan egzumer dan dengan IJV V3, UV-K1 / UV-K5 V3 dengan F4HWN Fusion dan dengan IJV V4, V5, V6, TIDRADIO TD-H8 dengan pengubahsuaian nicsure: setiap tab mengurus saluran, tetapan dan perisian tegar bagi perisian tegarnya sendiri
- **Kenwood TM-D710 dan TM-D710G dalam «mod klon»**: tetapan radio (66 butiran)

### Nota
- Tab TEMPRA disahkan pada radio simulasi dan dengan modul pengarangnya untuk CHIRP (bait yang sama melalui kabel), belum lagi pada radio sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.71.0

### Baharu
- **Radtel RT-950 Pro dengan Ferrite dan dengan Hiram, “Local zone”**: lajur baharu “Lokator” dalam jadual saluran: kedudukan pengulang (lokator, atau latitud dan longitud) dibaca dan ditulis melalui kabel, dan daripadanya radio membina zon pengulang berdekatan; pengulang yang dihantar daripada Arkib pengulang membawa bersama lokator daripada senarai (contohnya lajur “QRA (L)oc” dalam senarai IK2ANE)
- **Tetapan Ferrite dan Hiram**: entri baharu “Kedudukan tetap” (lokator atau koordinat), yang digunakan radio apabila tiada GPS; entri “Local zone” (Mati, 10, 20, 30, 50, 80 km) kini membawa nama ini
- **OpenGD77**: lajur “Lokator” yang sama untuk kedudukan pengulang yang disimpan oleh perisian tegar dalam setiap saluran

### Nota
- Kedudukan saluran disahkan pada radio simulasi dan belum dicuba pada radio sebenar: baca sahaja dahulu.
