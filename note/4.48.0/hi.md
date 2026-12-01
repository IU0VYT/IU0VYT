# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub पर रिलीज़ पृष्ठ (अंग्रेज़ी में), डाउनलोड के साथ: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

Microsoft Windows 10/11 के लिए IU0VYT Flash V.4.48.0

### नया
- **बैकअप के बाद लिखना**: «पहले रेडियो पढ़ें और बैकअप सहेजें» चुनने पर लिखना तुरंत «रेडियो जवाब नहीं दे रहा» के साथ रुक सकता था। कुछ रेडियो हर कनेक्शन के बाद, केवल पढ़ने के बाद भी, दोबारा शुरू होते हैं (Baofeng UV-5R III और UV-5R5 पर देखा गया, दो उपयोगकर्ताओं ने बताया)। अब प्रोग्राम रेडियो के फिर तैयार होने तक प्रतीक्षा करके दोबारा प्रयास करता है (अधिकतम 45 सेकंड)। यह सुधार सभी रेडियो पर लागू है।
- **इंटरफ़ेस की भाषाएँ**: बाक़ी 12 भाषाओं में बची हुई इतालवी हटाई गई: त्रुटि संदेशों, पढ़ने और लिखने की विंडो के शीर्षकों और प्रगति पंक्ति («पढ़ा जा रहा है… 90%») में।
- **Retevis, निर्माता के प्रोग्रामों से निकाले गए 8 नए मॉडल**: RT17, RT617, RT67, RT667, RB635 और RT618 (चैनल और सेटिंग्स); B3S और B63S (चैनल और 9 सेटिंग्स)।
- **प्रोग्रामिंग पासवर्ड**: अब Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 और Baofeng BF-T17 / BF-T18 / GT-18 परिवार पर पढ़ने या लिखने को नहीं रोकता; पासवर्ड जैसा है वैसा ही रहता है।
- **Baofeng UV-5R5**: अब मॉडल सूची में है, UV-5R टैब के अंतर्गत।
- गैलरी: 54 ब्रांडों के 705 मॉडल (655 चैनल सहित, 604 सेटिंग्स सहित)।

### नोट
- बैकअप के बाद लिखने का सुधार सिम्युलेटेड रेडियो से परखा गया है, असली रेडियो पर अभी नहीं।
- Retevis के 8 मॉडलों में से कोई भी असली रेडियो पर परखा नहीं गया: पहले केवल पढ़ें। B3S और B63S, Baofeng UV-5R की तरह जवाब देते हैं: टैब हाथ से चुनना होगा।
- स्वतंत्र प्रोग्राम, रेडियो निर्माताओं से संबद्ध नहीं।
- परीक्षणों का पूरा सेट पास: सामान्य हिस्सा; संरचना की 915 तुलनाएँ और CHIRP जैसे 380 पढ़ना / लिखना।
