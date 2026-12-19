# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Halaman keluaran di GitHub (dalam bahasa Inggeris), dengan muat turun: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 untuk Microsoft Windows 10/11

### Baharu
- **Ferrite dan Hiram: modul SSB daripada fail sebenar Radtel**: membetulkan “Pasang modul SSB…”, yang menjawab “modul SSB tiada dalam fail ini” dengan semua fail .BTF asal (V0.27, V0.29, V0.30): fail Radtel berakhir dengan blok pendek dan program menolaknya sebelum mencari. Kini modul ditemui; fail yang bukan untuk RT-950 Pro mempunyai mesejnya sendiri. Pembetulan yang sama semasa kembali ke perisian tegar asal daripada Ferrite dan Hiram
- Galeri: 816 model daripada 64 jenama (766 dengan saluran, 680 dengan tetapan).

### Nota
- Berjaya diuji pada RT-950 Pro sebenar: dengan Hiram, pemasangan modul SSB, zon dan kembali ke perisian tegar asal V0.30; dengan Ferrite, pemasangan modul SSB.
- Program bebas, tidak bergabung dengan pengeluar radio.
- Rangkaian ujian penuh lulus: bahagian umum; 1225 perbandingan struktur dan 507 bacaan / penulisan yang sama dengan CHIRP.

---

Versi ini juga merangkumi perkara baharu versi 4.47.0 hingga 4.66.0, yang tidak mempunyai keluaran stabil sendiri. Inilah ia, bermula daripada yang terkini.

## IU0VYT Flash 4.66.0

### Baharu
- **Ferrite dan Hiram: zon**: lajur «Zon» dalam jadual saluran, tetingkap «Nama zon» yang menambah, menamakan semula dan membuang zon, butang «Tetapkan ke zon…» untuk beberapa saluran sekali gus; zon dibaca dan ditulis bersama saluran. Membetulkan saluran yang ditulis oleh program tetapi tidak muncul pada paparan radio sehingga diberi zon (diuji pada RT-950 Pro dengan Hiram)
- **Ferrite dan Hiram: modul SSB**: butang «Pasang modul SSB…» dalam tetingkap perisian tegar: program mengambilnya daripada fail .BTF asal Radtel anda dan menyerahkannya kepada radio yang dihidupkan, yang menyemak dan menyimpannya; tanpa modul itu radio hanya menerima AM dan FM
- **Tetingkap perisian tegar RT-950 Pro**: dengan Hiram, butang, amaran dan kata pengesahan menyebut Hiram dan bukan Ferrite; butang baharu untuk menyimpan salinan penuh memori dalam folder lain juga

### Nota
- Zon dan modul SSB belum diuji pada radio sebenar: baca radio dahulu dan simpan salinannya.

## IU0VYT Flash 4.65.0

### Baharu
- **Radtel RT-950 Pro dengan perisian tegar Hiram**: kad baharu "RT-950 Pro (perisian tegar Hiram)", dikenali secara automatik, dengan saluran, tetapan dan pengurusan perisian tegar (kemas kini, muat semula, ganti). Empat perisian tegar radio ini (asal Radtel, nicFW950, Ferrite, Hiram) boleh ditukar antara satu sama lain ke mana-mana arah dengan prosedur berpandu yang sama; dari kad perisian tegar lain radio tidak dibaca dan tidak ditulis
- **Ferrite dan Hiram: lebih banyak tetapan**: 45 butiran baharu, dibahagikan kepada kumpulan: tanda panggilan, kad pemilik, skrin, imbasan, kedudukan dan GPS, APRS, DTMF, penerima HF

### Nota
- Hiram belum dicuba pada radio sebenar: baca sahaja dahulu; untuk menukar perisian tegar, buat dahulu salinan penuh memori dan ikut prosedur berpandu.

## IU0VYT Flash 4.64.0

### Baharu
- **Tiga radio baharu dengan pemacu CHIRP**: radio kenderaan dwijalur Yaesu FT-8000R (50 + 50 saluran), radio kenderaan dwijalur Retevis MA1 (999 saluran) dan pengulang GMRS Retevis RT97S (16 saluran), dengan saluran dan tetapan
- **Semakan kemas kini**: kotak «Semak kemas kini setiap kali dimulakan» pada tab «Info» kini diingati selepas program ditutup; sebelum ini pilihan itu hilang setiap kali dimulakan semula
- **Privasi**: alamat e-mel seorang pengarang CHIRP telah dibuang daripada satu komen kod (nama dikekalkan)

### Nota
- Radio baharu disahkan pada radio simulasi dan dibandingkan bait demi bait dengan CHIRP; tiada satu pun dicuba pada radio sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.63.0

### Baharu
- **RT-950 Pro, pilihan baharu «Muat semula»**: dalam tetingkap perisian tegar, di sebelah «Kemas kini» dan «Ganti», «Muat semula» memasukkan semula perisian tegar tab (asal, nicFW950 atau Ferrite), walaupun versi yang sama: inilah cara keluar dari perisian tegar servis «Backup & Restore» yang termuat secara tidak sengaja atau membaiki pemuatan yang gagal
- **Tetingkap perisian tegar yang lebih ringkas**: penerangan dan kapsyen dipendekkan, nota teknikal dan ayat berulang dibuang, kotak perisian tegar servis dan pautan boleh dilipat
- **Hiram dan perisian tegar terbitan Ferrite**: selain saluran, tetapan yang dikongsi dengan Ferrite turut diurus; fail .ffw tanpa tandatangan (hiram-tx.ffw) boleh dimuatkan dari tab Ferrite, dengan amaran dan semakan cincangan serta kawasan memori yang sama
- **Quansheng UV-K5 dengan pemuat but siri 5**: kemas kini perisian tegar dengan pemindahan tersulit, mengikut protokol yang diterbitkan oleh program bebas K5TOOL (GNU GPL v3)
- **Privasi**: nota dalam tab «Info» dan fail PRIVACY.md: program tidak mengumpul data; semakan kemas kini semasa mula boleh dimatikan; nama pelapor kecacatan dibuang daripada komen kod

### Nota
- Ciri baharu disahkan pada radio simulasi. Fail Hiram sebenar telah disemak oleh program, tetapi Hiram dan pemuat but siri 5 belum dicuba pada radio sebenar: baca sahaja dahulu.
- Tiada perisian tegar disertakan dalam pakej: fail dimuat turun dari halaman pengarangnya dan kekal di bawah lesen mereka.

## IU0VYT Flash 4.62.0

### Baharu
- **RT-950 Pro, semua perisian tegar kini dalam versi stabil juga**: salinan penuh memori dan pemulihannya, peralihan antara perisian tegar asal, nicFW950 dan Ferrite, serta penulisan bahagian fail .ffw bukan lagi fungsi ujian: pengarang telah mencubanya pada RT-950 Pro sebenar pada 15/12/2026 dan semuanya berjaya pada percubaan pertama
- **Tetingkap perisian tegar RT-950 Pro**: penjelasan di sebelah butang bahagian Ferrite (ia aktif selepas memilih fail .ffw), amaran tentang perisian tegar servis «Backup & Restore» (jangan muatkan jika tidak perlu, dan cara mengatasinya), amaran fail .ffw dikemas kini
- **Perisian tegar terbitan Ferrite (contohnya Hiram)**: radio dikenali sebagai «binaan tidak rasmi» dan hanya saluran diurus; tetapan tidak dibaca dan tidak ditulis, kerana kedudukannya mungkin berbeza. Fail .ffw yang tidak ditandatangani oleh pengarang Ferrite tidak dimuatkan
- **Salinan sandaran**: butang baharu «Eksport salinan sandaran…» dalam tetingkap kabel: ia menyimpan pendua sesuatu salinan di mana-mana yang anda mahu, dibaca semula dan dibandingkan; yang asal kekal dalam foldernya
- **Terjemahan dan lesen**: semua teks tetingkap perisian tegar RT-950 Pro kini diterjemahkan ke 12 bahasa; AUTHORS_AND_LICENSES menyatakan dengan tepat apa yang diambil daripada projek nicFW950, Ferrite, Hiram dan K5TOOL (fakta teknikal sahaja, tiada kod) dan bahawa Ferrite berlesen PolyForm Noncommercial. Quansheng: radio dengan pemuat but siri 5 dikenali dan program berhenti dengan mesej yang jelas

### Nota
- Fungsi RT-950 Pro telah dicuba oleh pengarang pada radio sebenar (perisian tegar asal V0.30, nicFW950, Ferrite 0.9.12) dengan 4.61.0. Perkara baharu dalam versi ini (perisian tegar terbitan Ferrite, eksport salinan, pemuat but siri 5) disahkan pada radio simulasi: Hiram belum dicuba pada radio sebenar.
- Tiada perisian tegar disertakan dalam pakej: fail dimuat turun dari halaman pengarangnya dan kekal di bawah lesen mereka.

## IU0VYT Flash 4.61.0

### Baharu
- **RT-950 Pro, pemulihan salinan penuh memori**: berjaya pada percubaan pertama. Semakan akhir blok kini dibuat sejurus selepas penulisan: sebelum ini ia dibuat selepas satu tempoh menunggu, ketika itu firmware servis kembali ke kelajuan asal dan radio kelihatan tidak menjawab (fungsi versi ujian)
- **RT-950 Pro dengan Ferrite**: “Kenal pasti” dan pengecaman automatik mengenali radio; sebelum ini tab perlu dipilih secara manual dan notis “satu peranti menjawab tetapi tidak dapat dibaca” muncul
- **“Kenal pasti” dengan tab sudah terbuka**: bagi RT-950 Pro dengan nicFW950 atau Ferrite dan radio dengan nicFW, semakan ringkas sudah memadai tanpa membaca semula seluruh memori
- **Tetingkap firmware RT-950 Pro**: kotak tentang firmware servis “Backup & Restore” (bila diperlukan, cara menggunakannya, butang untuk memuat turun), pautan ke halaman untuk memuat turun versi terkini firmware asal, nicFW950, Ferrite dan firmware servis, butang “Salin log”; satu pemulihan sah untuk satu pertukaran firmware sahaja

### Nota
- Pemulihan salinan penuh dan langkah yang melibatkan Ferrite kekal sebagai fungsi ujian. Pengarang telah mencubanya pada RT-950 Pro sebenar dengan 4.60.0; pembetulan dalam versi ini disahkan pada radio simulasi yang berkelakuan seperti radio sebenar.
- Teks baharu tetingkap firmware adalah dalam bahasa Itali dan Inggeris.

## IU0VYT Flash 4.60.0

### Baharu
- **Radtel RT-950 Pro dengan Ferrite 0.9.12**: membetulkan ralat “versi radio tidak diketahui” yang muncul pada setiap sambungan daripada kad Ferrite (saluran, tetapan, bahagian fail .ffw)
- **RT-950 Pro, pemulihan salinan penuh memori**: tidak lagi berakhir dengan ralat pada percubaan pertama. Firmware servis tidak mengesahkan penyimpanan terakhir: kini program membaca semula dan menyemak semua blok yang ditulis lalu menamatkannya sendiri (fungsi versi ujian)
- **RT-950 Pro, pertukaran firmware dalam versi ujian**: firmware asal, nicFW950 dan Ferrite ke semua arah, dengan prosedur berpandu langkah demi langkah, butang “i” kecil yang membuka penerangan ringkas dan salinan penuh memori yang disemak oleh program sebelum setiap pertukaran yang melibatkan Ferrite. Versi stabil mengekalkan pertukaran antara firmware asal dan nicFW950

### Nota
- Pertukaran yang melibatkan Ferrite dan pemulihan salinan penuh ialah fungsi ujian: hanya muncul dalam versi ujian dan disahkan pada radio simulasi; ujian pada radio sebenar sedang dijalankan.
- Teks baharu bagi fungsi ujian adalah dalam bahasa Itali dan Inggeris.

## IU0VYT Flash 4.59.0

### Baharu
- **Radtel RT-950 Pro, penggantian perisian tegar berpandu**: dalam tetingkap perisian tegar, «Ganti» kini membimbing langkah demi langkah antara perisian tegar asal dan nicFW950: apa yang perlu dibuat sebelum pemuatan (simpan saluran dan tetapan, salinan penuh memori disyorkan, fail .BTF asal sedia di tangan) dan apa yang perlu dibuat selepasnya; pemuatan hanya bermula apabila semua baris ditandakan. Peralihan kepada Ferrite kekal dalam versi ujian sahaja; dari tab Ferrite perisian tegar hanya boleh dikemas kini, dan untuk kembali program ini merujuk kepada Ferrite Console pengarangnya
- **Senarai Alternatif daripada 5 kepada 10**: dalam arkib pengulang, alamat selain alamat IK2ANE yang boleh disimpan bertambah daripada 5 kepada 10, dalam tetingkap «Senarai Alternatif» dan dalam menu juntai bawah alamat; yang sudah disimpan kekal di tempatnya
- **Yaesu FT-70DR / FT-70DE diselaraskan dengan CHIRP Disember 2026**: saluran digital C4FM, nada silang (DCS semasa memancar sahaja, nada / DCS, DCS / nada), nama saluran ditulis semula hanya jika berubah, bank diurus seperti yang dilakukan oleh radio dan 13 tetapan tambahan (51 kesemuanya)

### Nota
- Penggantian perisian tegar berpandu untuk RT-950 Pro mengikut petunjuk pengarang perisian tegar, tetapi belum dicuba pada radio sebenar.
- Yaesu FT-70D: disahkan melalui perbandingan dengan CHIRP dan dengan radio simulasi, bukan pada radio sebenar: bacaan sahaja dahulu.

## IU0VYT Flash 4.58.0

### Baharu
- **Senarai alternatif dalam arkib pengulang**: dalam «Import pengulang ke dalam arkib» anda boleh menyimpan sehingga 5 alamat selain alamat IK2ANE, setiap satu dengan label pilihan (30 aksara) dan kedudukan bernombor; alamat disimpan hanya jika ia berfungsi dan kedudukan yang telah diisi ditulis ganti hanya selepas pengesahan. Alamat yang disimpan muncul dalam menu juntai bawah dan dalam tetingkap butang baharu «Senarai Alternatif»
- **Radtel RT-950 Pro, satu perisian tegar bagi setiap kad**: ketiga-tiga kad (perisian tegar asal, nicFW950, Ferrite) masing-masing mempunyai «Kemas kini perisian tegar»: perisian tegar kad dikemas kini atau digantikan dengan salah satu daripada dua yang lain, dan program memeriksa bahawa fail yang dipilih adalah yang betul
- **Lima radio genggam dan satu radio kenderaan dengan pemacu CHIRP**: Boristone BR-3, Weierwei VEV-V8 Plus dan VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) dan radio kenderaan BridgeCom BCM-220; tetapan untuk BR-3, KG-UV96G dan BCM-220
- **Penyelarasan dengan CHIRP Disember 2026**: Kenwood TM-D750 (jalur saluran ditulis seperti yang dikehendaki radio), Wouxun KG-WV50 (kedudukan saluran) dan keluarga KG-UV8D (saluran yang dipadam seperti pada radio kilang)

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.
- Yaesu FT-70D: belum diselaraskan dengan perubahan Disember pada pemacu CHIRP; ia berkelakuan seperti dalam versi 4.57.

## IU0VYT Flash 4.57.0

### Baharu
- **Lima radio kenderaan dengan pemacu CHIRP**: AnyTone AT-5888UV III (750 saluran), Retevis RA87 (GMRS, dua sisi dengan 100 saluran setiap satu), BTECH UV-50X3 (dua sisi dengan 500 saluran setiap satu), Yaesu FTM-300DR dan FTM-150E (999 saluran, salinan dimulakan dari radio)
- **Tetapan untuk kelima-limanya**: dengan item CHIRP; item yang sensitif (had jalur, sekatan radio, kata laluan semasa dihidupkan) tidak disertakan

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.56.0

### Baharu
- **Lapan radio kenderaan dengan pemacu CHIRP**: Luiton LT-725UV, Baojie BJ-218 (juga Zastone dan Hesenate) dan BJ-318 (128 saluran setiap jalur), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus dan KG-UV920P-A (999 saluran), Retevis RT98 (199 saluran, juga dalam versi PMR446 dan Freenet)
- **Tetapan untuk tujuh daripada radio ini**: semua kecuali Baojie BJ-318, dengan item CHIRP; item yang sensitif (had jalur, sekatan radio, data kilang) tidak disertakan

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.55.0

### Baharu
- **Lapan radio kenderaan dengan pemacu CHIRP**: TYT TH-7800 dan TH-9800 (800 saluran), Kenwood TM-D750 (1000 saluran, termasuk D-STAR), Yaesu FTM-350 (501 saluran setiap sisi), Alinco DR-735T / DR-735E (1000 saluran), Retevis RA86 (GMRS, 99 saluran), Baojie BJ-9900 (128 saluran setiap sisi) dan Zastone ZT-D9000 (512 saluran)
- **Tetapan untuk sepuluh radio lagi**: TYT TH-7800 dan TH-9800, Retevis RA86 dan RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 dan FTM-350 (tanda panggilan APRS), dengan pilihan CHIRP

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.54.0

### Baharu
- **Radio kenderaan Yaesu dengan pemacu CHIRP**: FT-2800M (200 saluran), FT-2900 / FT-1900 (200 saluran; satu kad sahaja untuk versi R, E dan versi pemancaran diperluas: program mengingati versi yang diisytiharkan oleh radio semasa membaca dan menggunakannya semasa menulis), FT-8100R (99 saluran VHF dan 99 UHF), FT-90R (180 saluran), FTM-3200D dan FTM-7250D (199 saluran, bahagian analog); klon dimulakan dari radio
- **Icom IC-2730A / IC-2730E dan Wouxun KG-WV50 dengan pemacu CHIRP**: saluran radio kenderaan dwijalur Icom dan radio genggam Wouxun (nama sehingga 12 aksara, juga dalam bahasa Cina)
- **Pembetulan**: dengan perisian tegar F4HWN Fusion 5.x (Quansheng UV-K1 dan UV-K5 V3) mengalihkan saluran tidak lagi menyebabkan ralat program (kecacatan wujud sejak 4.15)

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.53.0

### Baharu
- **Radio kenderaan Icom dengan pemacu CHIRP**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 dan ID-5100: saluran, serta tetapan IC-2300H dan senarai tanda panggilan D-STAR bagi IC-2200H, IC-2820H dan ID-800H; ketiga-tiga saiz memori ID-5100 (bergantung pada perisian tegar) boleh dibaca
- **Radio kenderaan Yaesu dengan pemacu CHIRP**: FT-1802M (200 saluran) dan FT-1500M (130 saluran); klon dimulakan dari radio
- **Pengenalpastian automatik**: jika port kabel tidak dapat dibuka (pemacu kabel tiada, port digunakan oleh program lain) carian tidak lagi bermula semula tanpa henti: status menyatakan bahawa port tidak dapat dibuka, log diagnostik tidak lagi penuh dan carian disambung semula dengan sendirinya apabila port tersedia semula

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.52.0

### Baharu
- **Radio kenderaan dengan pemacu CHIRP**: AnyTone AT-5888UV (juga Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E dan Jetstream JT270M / JT270MH (juga dua bank 99 saluran), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 dan TK-860 / TK-862 / TK-868, Yaesu FT-8800 (dwi-jalur, 1024 saluran), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: radio kenderaan GMRS yang tiada dalam CHIRP: saluran dan nama diambil daripada perisian pengilang
- **Kata laluan pengaturcaraan dari tetingkap kabel**: untuk Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo dan Baofeng DR-1801UV: pengguna menaipnya dan program menghantarnya ke radio seperti perisian pengilang; pada TD-M11 ia juga boleh dilihat, diubah dan dibuang dalam tetapan
- **Pembetulan**: mengalih saluran pada TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 dan Explorer QRZ-1 tidak lagi menyebabkan ralat program (kecacatan yang ada sejak versi 4.2)

### Nota
- Tiada satu pun radio baharu diuji pada perkakasan sebenar: baca sahaja dahulu.

## IU0VYT Flash 4.51.0

### Baharu
- **Radio mudah alih Kenwood**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (saluran dan 24 tetapan) serta TK-7102, TK-8102, TK-7108, TK-8108 (saluran dan 8 tetapan), dengan pemacu CHIRP
- **Radtel RT-950 Pro dengan Ferrite**: 34 tetapan dibaca dan ditulis (radio menyemaknya); fail kemas kini .ffw dibuka dari tetingkap perisian tegar, dengan tandatangan pengarang dan cap jari disemak
- **Kata laluan pengaturcaraan**: pada Baofeng DM-32UV ia tidak lagi menghalang bacaan atau penulisan; pada keluarga Radioddity GM-30 program cuba meneruskan dan berhenti hanya jika radio sendiri tidak meneruskan
- **Hanya dalam versi ujian**: untuk RT-950 Pro, pemulihan salinan penuh memori dan penulisan bahagian Ferrite: fungsi percubaan, belum dicuba pada radio sebenar

### Nota
- Tiada satu pun radio dan fungsi baharu telah dicuba pada perkakasan sebenar: baca sahaja dahulu.
- Fail .ffw belum dibuka dengan fail sebenar daripada pengarang Ferrite; teks fungsi percubaan RT-950 Pro hanya dalam bahasa Inggeris buat masa ini.

## IU0VYT Flash 4.50.0

### Baharu
- **"Kenal pasti" dengan port yang tidak dapat dibuka**: carian berhenti serta-merta dan menyatakan sebabnya. Sebelum ini ia melalui semua percubaan dalam sekelip mata dan berakhir dengan "Tiada radio dikenali selepas 175 percubaan (0 s)" (kabel pada hab USB, dilaporkan oleh pengguna). "Henti" kini turut menghentikan carian yang sedang menunggu port: sebelum ini ia menjawab bahawa penulisan tidak boleh dihentikan.
- **Teks yang kekal dalam bahasa Itali dalam bahasa lain**: mesej "Tiada radio dikenali…" yang separuhnya kekal dalam bahasa Itali telah dibetulkan (dilaporkan oleh pengguna).
- **Baofeng UV-5R5**: kini termasuk dalam model tab "UV-5RX (5RX)", yang digunakan oleh seorang pengguna untuk membaca dan menulisnya.
- **Radio kenderaan, 33 model baharu dengan pemacu CHIRP (saluran dan tetapan)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 dan GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 dan KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (termasuk versi VOX), Midland DBR2500 dan Yedro YC-M04VUS.
- **Kenwood, 6 radio kenderaan baharu**: TM-271, TM-281, TM-471, TM-V71, TM-D710 dan TM-D710G, diprogram satu saluran pada satu masa melalui port PC (saluran sahaja).

### Nota
- Tiada satu pun model baharu diuji pada radio sebenar: baca sahaja dahulu. Radio yang memperkenalkan dirinya sebagai model lain dalam keluarga yang sama dipilih secara manual.
- Kenwood TM-V71 / TM-D710: membaca 1000 saluran mengambil masa beberapa minit.

## IU0VYT Flash 4.49.0

### Baharu
- **Radtel RT-950 Pro dengan perisian tegar nicFW950 (versi 4, 5 dan 6)**: tab kini menggunakan data perisian tegar ini (kedudukan saluran, tahap kuasa, lebar jalur automatik, sambungan) dan mempunyai jadual tetapannya sendiri. Sebelum ini saluran versi-versi ini tidak dibaca dengan betul. RT-880 dengan nicFW880 tidak berubah.
- **Radtel RT-950 Pro dengan perisian tegar Ferrite**: tab baharu, percubaan, untuk membaca dan menulis saluran (sehingga 4000). Ia dipilih secara manual.
- **Radtel RT-950 Pro, salinan penuh memori (4 MiB)**: butang baharu dalam tetingkap perisian tegar, untuk digunakan dengan perisian tegar «Backup & Restore» oleh pengarang nicFW. Ia menyimpan fail .950spi. Baca sahaja: pemulihan belum ada.
- **Perisian tegar oleh pengarang nicFW untuk RT-950 Pro**: nicFW950 6.00.19d, «Backup & Restore», «recovery» dan perisian tegar ujian dikenali dan diterangkan.
- **Retevis, 4 model baharu yang diperoleh daripada program pengeluar**: H777D dalam versi FRS dan PMR (16 saluran dengan nama), RT22MAX (14 saluran, 7 tetapan dan kata laluan pengaturcaraan antara tetapan), RT7 (16 saluran dan 15 tetapan).
- **«Kenal pasti» ditekan secara manual semasa tab radio sudah terbuka**: program tidak lagi membaca semula seluruh memori: ia membuat semakan ringkas dan memaklumkan bahawa radio sudah dikenal pasti (dilihat dan diuji pada Bajeton BJ-9000). Butang baharu «Lupakan radio yang telah dikenali».
- **Pengenalpastian automatik**: apabila radio telah menjawab dan program sedang mencari model, notis «Radio dikesan: model sedang dicari. Sila tunggu.» dipaparkan.

### Nota
- Perkara baharu untuk RT-950 Pro (nicFW950, Ferrite, salinan penuh) belum diuji pada radio sebenar: baca sahaja dahulu. Perisian tegar «Backup & Restore» mesti digunakan pada RT-950 Pro sahaja.
- Tiada satu pun daripada 4 model Retevis telah diuji pada radio sebenar: baca sahaja dahulu. H777D dan RT22MAX dipilih secara manual («Kenal pasti» tidak dapat membezakannya).

## IU0VYT Flash 4.48.0

### Baharu
- **Penulisan selepas salinan sandaran**: dengan «baca radio dahulu dan simpan salinan sandaran», penulisan boleh tamat serta-merta dengan «radio tidak bertindak balas». Sesetengah radio dimulakan semula selepas setiap sambungan, walaupun selepas pembacaan sahaja (dilihat pada Baofeng UV-5R III dan UV-5R5, dilaporkan oleh dua pengguna). Kini program menunggu dan mencuba lagi sehingga radio bersedia semula (sehingga 45 saat). Pembetulan ini berkuat kuasa untuk semua radio.
- **Bahasa antara muka**: bahasa Itali yang tertinggal dalam 12 bahasa lain telah dibuang daripada mesej ralat, tajuk tetingkap baca dan tulis serta baris kemajuan («Membaca… 90%»).
- **Retevis, 8 model baharu yang diperoleh daripada program pengeluar**: RT17, RT617, RT67, RT667, RB635 dan RT618 (saluran dan tetapan); B3S dan B63S (saluran dan 9 tetapan).
- **Kata laluan pengaturcaraan**: tidak lagi menghalang pembacaan atau penulisan pada Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 dan keluarga Baofeng BF-T17 / BF-T18 / GT-18; kata laluan kekal seperti sedia ada.
- **Baofeng UV-5R5**: kini dalam senarai model, di bawah tab UV-5R.

### Nota
- Pembetulan penulisan selepas salinan sandaran telah diuji dengan radio simulasi, belum lagi pada radio sebenar.
- Tiada satu pun daripada 8 model Retevis diuji pada radio sebenar: baca sahaja dahulu. B3S dan B63S menjawab seperti Baofeng UV-5R: tab mesti dipilih sendiri.

## IU0VYT Flash 4.47.0

### Baharu
- **Retevis, 24 model baharu yang diperoleh daripada program pengeluar**: B3B, B63B, RT22P, RT622P, RB666, RB666P (memori saluran yang sama dengan versi baharu H777); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (keluarga T18); RB65, RB66, RB66P (satu frekuensi dan satu nada bagi setiap saluran). Sambungan, pembacaan dan penulisan ditulis semula dari awal dan disemak dengan fail data kilang program-program itu. RB66 dan RB66P, serta RB669, RT68H dan RT668H, menjawab dengan kod yang sama: kad yang betul mesti dipilih sendiri.
- **Tetapan bagi 24 model Retevis**: 241 item kesemuanya (squelch, had masa pemancaran, VOX, imbasan, panduan suara, penjimatan bateri, bip, kekunci sisi…). Hanya item yang dipaparkan oleh program model itu ditawarkan; nilai dalam 24 fail kilang semuanya pilihan yang dibenarkan.
- **Kata laluan pengaturcaraan**: pada 24 model Retevis dan pada versi baharu Retevis H777 ia tidak menghalang pembacaan atau penulisan, seperti dalam CHIRP (program pengeluar pula berhenti jika kata laluan bukan yang ditaip oleh pengguna). Ia ialah satu item tetapan, dipaparkan dengan jelas: ia boleh dilihat, ditukar dan dibuang. Panjang dan aksara adalah seperti program pengeluar: 6 aksara (3 bagi RB45, RB645, RB47 dan RB66; 4 bagi RB66P), digit dan huruf (digit sahaja bagi RB65 dan RB66). Bagi B3H, B63H, RB45, RB645, RB66 dan RB666, yang programnya tidak memaparkan kotak kata laluan, satu amaran mengingatkannya.
- **Tetapan untuk radio yang sebelum ini hanya mempunyai saluran**: keluarga AnyTone (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 dan DMR-6X2 PRO: 27 item, daripada huraian memori qdmr dan dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 dan MD-9600, Retevis RT3S dan RT82 (item Baofeng DM-1701); Radtel RT-880 dan RT-950 Pro dengan perisian tegar nicFW880 / nicFW950 (17 item, daripada dokumentasi pengarangnya); TID TD-UV68 (item TD-H8); Radtel RT-890 dengan perisian tegar M7OCM (53 item).
- **Versi percubaan**: salinan dengan nombor yang lebih tinggi daripada versi stabil terkini yang diterbitkan memaparkan bar amaran («Versi percubaan (ujian beta)…») dan, hanya salinan itu, menawarkan versi percubaan yang berikutnya, yang sentiasa dimuat turun dari GitHub. Pengguna versi stabil tidak melihat versi percubaan.

### Nota
- Tiada satu pun daripada 24 radio Retevis diuji pada peranti sebenar, sama ada saluran atau tetapan: baca sahaja dahulu, kemudian satu tetapan yang tidak berbahaya. Jika radio menjawab secara tidak dijangka, pembacaan berhenti dengan mesej dan tiada apa-apa ditulis ke radio.
- Dengan kata laluan pengaturcaraan yang sudah ada, program tetap cuba membaca dan menulis, seperti CHIRP: ini belum diuji pada radio sebenar.
- RB66 dan RB66P, serta RB669, RT68H dan RT668H, menjawab dengan kod yang sama: kad yang betul mesti dipilih sendiri.
