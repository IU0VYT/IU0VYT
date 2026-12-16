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
<td align="center"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub><b>العربية</b></sub></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

صفحة الإصدار على GitHub (بالإنجليزية)، مع رابط التنزيل: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

<div dir="rtl">

IU0VYT Flash V.4.62.0 لنظام Microsoft Windows 10/11

### الجديد
- **RT-950 Pro: كل البرامج الثابتة متاحة الآن في الإصدار المستقر أيضًا**: النسخة الكاملة من الذاكرة واستعادتها، والانتقال بين البرنامج الثابت الأصلي و nicFW950 و Ferrite، وكتابة أجزاء ملف .ffw لم تعد وظائف تجريبية: جرّبها المؤلف على RT-950 Pro حقيقي في 15/12/2026 ونجحت كلها من المحاولة الأولى
- **نافذة البرنامج الثابت لـ RT-950 Pro**: شرح بجانب زر أجزاء Ferrite (يُفعَّل بعد اختيار ملف .ffw)، وتنبيه بشأن البرنامج الثابت الخدمي «Backup & Restore» (لا تحمّله دون حاجة، وطريقة المعالجة)، وتحديث تنبيهات ملف .ffw
- **البرامج الثابتة المشتقة من Ferrite (مثل Hiram)**: يُتعرَّف على الجهاز بوصفه «بناء غير رسمي» وتُدار القنوات فقط؛ الإعدادات لا تُقرأ ولا تُكتب لأنها قد تكون في مواضع مختلفة. ملف .ffw غير الموقَّع من مؤلف Ferrite لا يُحمَّل
- **النسخ الاحتياطية**: زر جديد «تصدير نسخة احتياطية…» في نافذة الكبل: يحفظ نسخة مطابقة من أي نسخة احتياطية حيث تشاء، مع إعادة قراءتها ومقارنتها؛ ويبقى الأصل في مجلده
- **الترجمات والتراخيص**: كل نصوص نافذة البرنامج الثابت لـ RT-950 Pro مترجمة الآن إلى 12 لغة؛ يوضح ملف AUTHORS_AND_LICENSES بدقة ما أُخذ من مشاريع nicFW950 و Ferrite و Hiram و K5TOOL (حقائق تقنية فقط، دون أي شيفرة) وأن Ferrite بترخيص PolyForm Noncommercial. Quansheng: الجهاز ذو محمِّل الإقلاع من السلسلة 5 يُتعرَّف عليه ويتوقف البرنامج مع رسالة واضحة
- المعرض: 812 طرازات من 64 علامة (762 بالقنوات، 676 بالإعدادات).

### ملاحظات
- وظائف RT-950 Pro جرّبها المؤلف على جهاز حقيقي (البرنامج الثابت الأصلي V0.30، nicFW950، Ferrite 0.9.12) بالإصدار 4.61.0. جديد هذا الإصدار (البرامج الثابتة المشتقة من Ferrite، تصدير النسخ، محمِّل الإقلاع من السلسلة 5) تم التحقق منه على أجهزة محاكاة: لم يُجرَّب Hiram على جهاز حقيقي.
- لا تتضمن الحزمة أي برنامج ثابت: تُنزَّل الملفات من صفحات مؤلفيها وتبقى خاضعة لتراخيصهم.
- برنامج مستقل، غير تابع للشركات المصنعة للأجهزة.
- اجتياز مجموعة الاختبارات كاملة: الجزء العام؛ و1217 مقارنة للبنية و504 قراءة / كتابة مطابقة لـ CHIRP.

</div>
