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
<td align="center"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub><b>العربية</b></sub></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

صفحة الإصدار على GitHub (بالإنجليزية)، مع رابط التنزيل: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

<div dir="rtl">

IU0VYT Flash V.4.69.0 لنظام Microsoft Windows 10/11

### الجديد
- **الأمان: تصحيح تنبيهات CodeQL (5/6)**: استعادة النسخة الكاملة من ذاكرة RT-950 Pro تقرأ فقط الملف الذي اختاره المستخدم، ولا تستخدم أبدًا مسارًا مرسلًا مع الطلب؛ وفي نسخة الاختبار (Linux) لا تُقبل عناوين الخوادم المحاكاة إلا إذا كانت تشير إلى هذا الحاسوب؛ ولم تعد منصة اختبار الترجمات تأخذ المجلد واللغة من سطر الأوامر
- المعرض: 820 طرازات من 64 علامة (770 بالقنوات، 684 بالإعدادات).

### ملاحظات
- لا شيء يتغير في الاستخدام: تُستعاد النسخة الكاملة كما في السابق.
- برنامج مستقل، غير تابع للشركات المصنعة للأجهزة.
- نجحت الاختبارات: الجزء العام من مجموعة الاختبارات؛ برامج تشغيل الأجهزة لم تتغير مقارنة بالإصدار 4.68.0 (لم تُكرَّر المقارنات مع CHIRP).

---

يتضمن هذا الإصدار أيضًا جديد الإصدار 4.68.0، الذي لم يكن له إصدار مستقر خاص به. وها هو.

## IU0VYT Flash 4.68.0

### الجديد
- **أربعة أجهزة جديدة ببرامج تشغيل CHIRP**: جهاز السيارة لنطاق 4 أمتار AnyTone AT-5189 (250 قناة)، و Wouxun KG-989G (GMRS، 400 قناة)، و Retevis RB48 Plus (GMRS، 30 قناة بتردد ثابت)، و WLN KD-C1T (PMR446، 16 قناة)، مع القنوات والإعدادات
- **المطابقة مع CHIRP لشهر ديسمبر 2026**: Yaesu VX-6 (الترددات على خطوة 12.5 كيلوهرتز)، و FTM-300DR و FTM-150 (قنوات 8.33 كيلوهرتز في نطاق الطيران، وإزاحات تتجاوز 12.75 ميغاهرتز، وأسماء بأحرف يابانية؛ و FTM-150 يصلح الآن للإصدار R أيضًا، بأسماء من 8 أحرف واستقبال حتى 550 ميغاهرتز)، و Kenwood TH-D74 و TH-D75 و TM-D750 (في TM-D750 صار FM الضيق ونمط DR يُكتبان بالقيم الصحيحة)
- **Ferrite و Hiram: وحدة SSB بعد تغيير البرنامج الثابت**: الإجراء الموجَّه نحو Ferrite ونحو Hiram يذكّر في خطوته الأخيرة بتثبيت وحدة SSB: كل عودة إلى البرنامج الثابت الأصلي تزيلها من الجهاز (لوحظ ذلك على RT-950 Pro)
- **تجربة Hiram على جهاز حقيقي**: أُزيل من بطاقته تنبيه «لم يُختبر»: القنوات والمناطق ووحدة SSB وتغييرات البرنامج الثابت جرّبها المؤلف على RT-950 Pro

### ملاحظات
- الأجهزة الأربعة الجديدة مُتحقَّق منها على أجهزة محاكاة ومقارَنة بايتًا ببايت مع CHIRP؛ لم يُختبر أيٌّ منها على جهاز حقيقي: ابدأ بالقراءة فقط.
- Kenwood TM-D750: القناة بنمط FM الضيق أو نمط DR المكتوبة بإصدار سابق ينبغي فحصها وكتابتها من جديد.

</div>
