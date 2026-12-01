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
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub><b>हिन्दी</b></sub></td>
</tr>
</table>
</div>

GitHub पर रिलीज़ पृष्ठ (अंग्रेज़ी में), डाउनलोड के साथ: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

Microsoft Windows 10/11 के लिए IU0VYT Flash V.4.49.0

### नया
- **nicFW950 फ़र्मवेयर (संस्करण 4, 5 और 6) वाला Radtel RT-950 Pro**: यह टैब अब इसी फ़र्मवेयर का डेटा (चैनलों की जगह, पावर के स्तर, स्वचालित बैंडविड्थ, संपर्क) उपयोग करता है और इसकी अपनी सेटिंग्स तालिका है। पहले इन संस्करणों के चैनल सही नहीं पढ़े जाते थे। nicFW880 वाला RT-880 नहीं बदला है।
- **Ferrite फ़र्मवेयर वाला Radtel RT-950 Pro**: चैनल (अधिकतम 4000) पढ़ने और लिखने के लिए नया, प्रायोगिक टैब। इसे ख़ुद चुनना होता है।
- **Radtel RT-950 Pro, मेमोरी की पूरी प्रति (4 MiB)**: फ़र्मवेयर की विंडो में नया बटन, nicFW के लेखक के «Backup & Restore» फ़र्मवेयर के साथ उपयोग के लिए। यह .950spi फ़ाइल सहेजता है। केवल पढ़ना: पुनर्स्थापना अभी नहीं है।
- **RT-950 Pro के लिए nicFW के लेखक के फ़र्मवेयर**: nicFW950 6.00.19d, «Backup & Restore», «recovery» और परीक्षण फ़र्मवेयर पहचाने जाते हैं और उनका विवरण दिखता है।
- **Retevis, निर्माता के प्रोग्रामों से निकाले गए 4 नए मॉडल**: H777D के FRS और PMR संस्करण (नाम वाले 16 चैनल), RT22MAX (14 चैनल, 7 सेटिंग्स और प्रोग्रामिंग पासवर्ड सेटिंग्स में), RT7 (16 चैनल और 15 सेटिंग्स)।
- **रेडियो का टैब पहले से खुला होने पर «पहचानें» हाथ से दबाना**: अब पूरी मेमोरी दोबारा नहीं पढ़ी जाती: प्रोग्राम एक छोटी जाँच करता है और बताता है कि रेडियो पहले ही पहचाना जा चुका है (Bajeton BJ-9000 पर देखा और परखा गया)। नया बटन «पहले पहचाने गए रेडियो भूल जाएँ»।
- **स्वचालित पहचान**: जब कोई रेडियो उत्तर दे चुका हो और प्रोग्राम मॉडल खोज रहा हो, तब सूचना «रेडियो मिला: मॉडल की खोज जारी है। कृपया प्रतीक्षा करें।» दिखती है।
- गैलरी: 54 ब्रांडों के 710 मॉडल (660 चैनल सहित, 606 सेटिंग्स सहित)।

### नोट
- RT-950 Pro की नई चीज़ें (nicFW950, Ferrite, पूरी प्रति) असली रेडियो पर परखी नहीं गईं: पहले केवल पढ़ें। «Backup & Restore» फ़र्मवेयर केवल RT-950 Pro पर ही उपयोग करें।
- Retevis के 4 मॉडलों में से कोई भी असली रेडियो पर परखा नहीं गया: पहले केवल पढ़ें। H777D और RT22MAX ख़ुद चुनने होते हैं («पहचानें» इन्हें अलग नहीं पहचान पाता)।
- स्वतंत्र प्रोग्राम, रेडियो निर्माताओं से संबद्ध नहीं।
- परीक्षणों का पूरा सेट पास: सामान्य हिस्सा; संरचना की 915 तुलनाएँ और CHIRP जैसे 380 पढ़ना / लिखना।
