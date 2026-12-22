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
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub><b>हिन्दी</b></sub></td>
</tr>
</table>
</div>

GitHub पर रिलीज़ पृष्ठ (अंग्रेज़ी में), डाउनलोड के साथ: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

Microsoft Windows 10/11 के लिए IU0VYT Flash V.4.78.0

### नया
- **BARA वाला Radtel RT-950 Pro, फ़र्मवेयर के बाद भाषा के टेक्स्ट**: त्रुटि “रेडियो का BARA फ़र्मवेयर भाषा फ़ाइल का उपयोग नहीं करता” ठीक की गई, जो तब आती थी जब फ़र्मवेयर लोड होने के तुरंत बाद टेक्स्ट अपने-आप लिखे जाने लगते थे (जैसे Ferrite से BARA पर जाते समय): अभी-अभी दोबारा चालू हुए रेडियो की किसी भी त्रुटि-पंक्ति को बहुत पुराना फ़र्मवेयर मान लिया जाता था; अब प्रोग्राम प्रतीक्षा करता है, दोबारा कोशिश करता है और लॉग में लिखता है कि रेडियो ने क्या जवाब दिया
- **Radtel RT-950 Pro, पूरी प्रति का स्रोत**: प्रोग्राम याद रखता है कि हर पूरी प्रति रेडियो में किस फ़र्मवेयर के साथ बनाई गई थी (जिस टैब से बनाई गई; हाथ से चुनी गई प्रति के लिए पूछता है) और उसे इस्तेमाल या बहाल करने से पहले चेतावनी देता है यदि वह Radtel के मूल फ़र्मवेयर के साथ बनाई गई प्रति नहीं है
- **Kenwood TM-G707 और TM-V7**: दोनों मोबाइल रेडियो के लिए नए टैब (रेडियो चालू रखकर चैनल एक-एक करके पढ़े और लिखे जाते हैं; TM-V7 में हर बैंड का एक टैब), रिपीटर ऑफ़सेट रेडियो में लिखा जाता है
- गैलरी: 64 ब्रांडों के 831 मॉडल (781 चैनल सहित, 701 सेटिंग्स सहित)।

### नोट
- BARA के टेक्स्ट का सुधार और दोनों Kenwood रेडियो सिम्युलेटेड रेडियो से परखे गए हैं, असली रेडियो पर अभी नहीं।
- स्वतंत्र प्रोग्राम, रेडियो निर्माताओं से संबद्ध नहीं।
- परीक्षण सफल: सामान्य भाग और फ़र्मवेयर परीक्षण; CHIRP से तुलनाएँ दोहराई नहीं गईं (ड्राइवर अपरिवर्तित)।
