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
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub><b>हिन्दी</b></sub></td>
</tr>
</table>
</div>

GitHub पर रिलीज़ पृष्ठ (अंग्रेज़ी में), डाउनलोड के साथ: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

Microsoft Windows 10/11 के लिए IU0VYT Flash V.4.69.0

### नया
- **सुरक्षा: CodeQL की चेतावनियाँ ठीक की गईं (5/6)**: RT-950 Pro की मेमोरी की पूरी प्रति की पुनर्स्थापना अब केवल उपयोगकर्ता द्वारा चुनी गई फ़ाइल पढ़ती है, अनुरोध के साथ भेजा गया पथ कभी नहीं; परीक्षण बिल्ड (Linux) में सिम्युलेटेड सर्वरों के पते तभी स्वीकार होते हैं जब वे इसी कंप्यूटर की ओर हों; अनुवादों का परीक्षण उपकरण अब फ़ोल्डर और भाषा कमांड लाइन से नहीं लेता
- गैलरी: 64 ब्रांडों के 820 मॉडल (770 चैनल सहित, 684 सेटिंग्स सहित)।

### नोट
- उपयोग में कुछ नहीं बदलता: पूरी प्रति पहले की तरह पुनर्स्थापित होती है।
- स्वतंत्र प्रोग्राम, रेडियो निर्माताओं से संबद्ध नहीं।
- परीक्षण सफल: परीक्षण सूट का सामान्य भाग; रेडियो ड्राइवर 4.68.0 की तुलना में नहीं बदले (CHIRP से तुलना दोहराई नहीं गई)।

---

इस संस्करण में 4.68.0 की नई बातें भी शामिल हैं, जिसकी अपनी कोई स्थिर रिलीज़ नहीं थी। ये रहीं।

## IU0VYT Flash 4.68.0

### नया
- **CHIRP ड्राइवरों के साथ चार नए रेडियो**: 4 मीटर बैंड का मोबाइल रेडियो AnyTone AT-5189 (250 चैनल), Wouxun KG-989G (GMRS, 400 चैनल), Retevis RB48 Plus (GMRS, स्थिर आवृत्ति वाले 30 चैनल) और WLN KD-C1T (PMR446, 16 चैनल), चैनलों और सेटिंग्स के साथ
- **दिसंबर 2026 के CHIRP के अनुरूप**: Yaesu VX-6 (12.5 kHz स्टेप की आवृत्तियाँ), FTM-300DR और FTM-150 (एयर बैंड के 8.33 kHz चैनल, 12.75 MHz से अधिक के ऑफ़सेट, जापानी अक्षरों वाले नाम; FTM-150 अब R संस्करण के लिए भी है, 8 अक्षरों के नाम और 550 MHz तक रिसेप्शन के साथ), Kenwood TH-D74, TH-D75 और TM-D750 (TM-D750 पर नैरो FM और DR मोड अब सही मानों से लिखे जाते हैं)
- **Ferrite और Hiram: फ़र्मवेयर बदलने के बाद SSB मॉड्यूल**: Ferrite और Hiram की ओर की निर्देशित प्रक्रिया अंतिम चरण में SSB मॉड्यूल इंस्टॉल करने की याद दिलाती है: मूल फ़र्मवेयर पर हर वापसी इसे रेडियो से हटा देती है (RT-950 Pro पर देखा गया)
- **Hiram असली रेडियो पर परखा गया**: उसके कार्ड से «परखा नहीं गया» चेतावनी हटा दी गई: चैनल, ज़ोन, SSB मॉड्यूल और फ़र्मवेयर बदलाव लेखक ने RT-950 Pro पर परखे हैं

### नोट
- चारों नए रेडियो सिम्युलेटेड रेडियो पर जाँचे गए हैं और CHIRP से बाइट-दर-बाइट मिलाए गए हैं; किसी को भी असली रेडियो पर परखा नहीं गया: पहले केवल पढ़ें।
- Kenwood TM-D750: पिछले संस्करण से लिखा गया नैरो FM या DR मोड का चैनल जाँचकर दोबारा लिखा जाना चाहिए।
