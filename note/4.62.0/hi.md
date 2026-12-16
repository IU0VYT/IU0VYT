# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub पर रिलीज़ पृष्ठ (अंग्रेज़ी में), डाउनलोड के साथ: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

Microsoft Windows 10/11 के लिए IU0VYT Flash V.4.62.0

### नया
- **RT-950 Pro, सभी फ़र्मवेयर अब स्थिर संस्करण में भी**: मेमोरी की पूरी प्रति और पुनर्स्थापना, मूल फ़र्मवेयर, nicFW950 और Ferrite के बीच बदलाव, और .ffw फ़ाइल के भागों का लेखन अब परीक्षण सुविधाएँ नहीं हैं: लेखक ने इन्हें 15/12/2026 को एक वास्तविक RT-950 Pro पर आज़माया और सभी पहले प्रयास में सफल रहे
- **RT-950 Pro की फ़र्मवेयर विंडो**: Ferrite के भागों वाले बटन के पास व्याख्या (.ffw फ़ाइल चुनने के बाद सक्रिय होता है), सेवा फ़र्मवेयर «Backup & Restore» के बारे में चेतावनी (ज़रूरत न हो तो लोड न करें, और उपाय), .ffw फ़ाइल की चेतावनियाँ अद्यतन
- **Ferrite से व्युत्पन्न फ़र्मवेयर (जैसे Hiram)**: रेडियो को «अनौपचारिक बिल्ड» के रूप में पहचाना जाता है और केवल चैनल संभाले जाते हैं; सेटिंग्स न पढ़ी जाती हैं न लिखी जाती हैं, क्योंकि वे अलग स्थानों पर हो सकती हैं। Ferrite के लेखक के हस्ताक्षर के बिना .ffw फ़ाइल लोड नहीं होती
- **बैकअप प्रतियाँ**: केबल विंडो में नया बटन «बैकअप प्रति निर्यात करें…»: यह किसी प्रति की नक़ल जहाँ चाहें वहाँ सहेजता है, दोबारा पढ़कर मिलाता है; मूल अपने फ़ोल्डर में रहता है
- **अनुवाद और लाइसेंस**: RT-950 Pro की फ़र्मवेयर विंडो के सभी पाठ अब 12 भाषाओं में अनूदित हैं; AUTHORS_AND_LICENSES ठीक-ठीक बताता है कि nicFW950, Ferrite, Hiram और K5TOOL परियोजनाओं से क्या लिया गया है (केवल तकनीकी तथ्य, कोई कोड नहीं) और यह कि Ferrite PolyForm Noncommercial लाइसेंस के अधीन है। Quansheng: श्रृंखला 5 के बूटलोडर वाला रेडियो पहचाना जाता है और प्रोग्राम स्पष्ट संदेश के साथ रुक जाता है
- गैलरी: 64 ब्रांडों के 812 मॉडल (762 चैनल सहित, 676 सेटिंग्स सहित)।

### नोट
- RT-950 Pro की सुविधाएँ लेखक ने 4.61.0 के साथ एक वास्तविक रेडियो पर आज़माईं (मूल फ़र्मवेयर V0.30, nicFW950, Ferrite 0.9.12)। इस संस्करण की नई बातें (Ferrite से व्युत्पन्न फ़र्मवेयर, प्रतियों का निर्यात, श्रृंखला 5 का बूटलोडर) सिम्युलेटेड रेडियो पर जाँची गई हैं: Hiram को वास्तविक रेडियो पर नहीं आज़माया गया।
- पैकेज में कोई फ़र्मवेयर शामिल नहीं है: फ़ाइलें उनके लेखकों के पृष्ठों से डाउनलोड होती हैं और उन्हीं के लाइसेंस के अधीन रहती हैं।
- स्वतंत्र प्रोग्राम, रेडियो निर्माताओं से संबद्ध नहीं।
- परीक्षणों का पूरा सेट पास: सामान्य हिस्सा; संरचना की 1217 तुलनाएँ और CHIRP जैसे 504 पढ़ना / लिखना।
